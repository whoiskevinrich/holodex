package rename

import (
	"context"
	"path/filepath"
	"slices"
	"strings"

	"holodex/internal/extract"
	"holodex/internal/model"
	"holodex/internal/repo"
)

// tokenField maps a template token to the field a pattern match keys it by. Identity tokens are
// hints, never filename values, so they have none.
var tokenField = map[string]string{TokTitle: "title", TokStudio: "studio", TokPeople: "people",
	TokYear: "release_date", TokEdition: "edition", TokPart: "part"}

func byField(tokens map[string][]string) map[string][]string {
	out := map[string][]string{}
	for tok, vals := range tokens {
		if f, ok := tokenField[tok]; ok && len(vals) > 0 {
			out[f] = vals
		}
	}
	return out
}

// Templates gives the current compiled list, the people delimiter and the providers.
type Templates func() (list []*Template, delimiter string, providers []string)

// NameReader is extract.NameReader over the journal and the current templates (P0-11).
type NameReader struct {
	Repo    *repo.Repo
	Current Templates
	// Characters is the owner's character table, and TagValues a file's token values as its own tags
	// spell them, with title standing in for a missing title tag. A nil TagValues finds no echoes.
	Characters func() Characters
	TagValues  func(ctx context.Context, v *model.Video, extra []model.ExtraMetadata) func(title string) Values
}

func stem(path string) string {
	base := filepath.Base(path)
	return strings.TrimSuffix(base, filepath.Ext(base))
}

// Recorded reads a name with the template that wrote it, then the current list; recorded is the
// value per field Holodex last wrote, the echo baseline.
func (n *NameReader) Recorded(ctx context.Context, videoID int64, path string) (fields, recorded map[string][]string, ok bool, err error) {
	last, err := n.Repo.LatestDoneRename(ctx, videoID)
	if err != nil || last == nil || last.Template == "" {
		return nil, nil, false, err
	}
	list, delim, providers := n.Current()
	if wrote, err := ParseTemplate(last.Template, providers); err == nil {
		list = append([]*Template{wrote}, list...)
	}
	vals, _, ok := ReadBack(list, stem(path), delim)
	if !ok {
		return nil, nil, false, nil
	}
	return byField(vals), byField(last.TokenValues), true, nil
}

// Templates reads a name none of the owner's patterns fits, so a rebuilt library still reads its
// Holodex-written names.
func (n *NameReader) Templates(path string) (map[string][]string, bool) {
	list, delim, _ := n.Current()
	vals, _, ok := ReadBack(list, stem(path), delim)
	if !ok {
		return nil, false
	}
	return byField(vals), true
}

// LibraryNames gives a file's studio and people their canonical names, each person once, as they
// will be linked once the file is in the library.
func LibraryNames(ctx context.Context, r *repo.Repo, v Values) (Values, error) {
	// A name renders only the first studio.
	if studios := v[TokStudio]; len(studios) > 0 {
		name, err := r.CanonicalName(ctx, model.EnrichEntityStudio, studios[0])
		if err != nil {
			return nil, err
		}
		v[TokStudio] = []string{name}
	}
	// A cast of more names than a file name has bytes is too long whatever they are called.
	if cast := v[TokPeople]; len(cast) > 0 && len(cast) <= MaxNameBytes {
		var out []string
		seen := map[string]bool{}
		for _, c := range cast {
			name, err := r.CanonicalName(ctx, model.EnrichEntityPerson, c)
			if err != nil {
				return nil, err
			}
			if key := strings.ToLower(strings.TrimSpace(name)); !seen[key] {
				seen[key] = true
				out = append(out, name)
			}
		}
		v[TokPeople] = out
	}
	return v, nil
}

// TitleFromFileName reports that a video's title is only its file's name, which is what the scanner
// gives a file with no title tag. A title tag spelled exactly like the file name can't be told apart.
func TitleFromFileName(v *model.Video) bool { return v.Title == stem(v.FilePath) }

// DropTagEchoes removes from the values read out of a file's name each one its own tags would have
// put there, spelled as the tag has it or as a name writes it: by the character table and by the
// canonical name (P0-11). Case doesn't count, as in extraction's own comparison. It is for a file
// with no rename record; one with a record is compared with that instead (Recorded).
func (n *NameReader) DropTagEchoes(ctx context.Context, v *model.Video, extra []model.ExtraMetadata, fields map[string][]string) (extract.NameFields, error) {
	out := extract.NameFields{Values: fields}
	if n.TagValues == nil {
		return out, nil
	}
	if last, err := n.Repo.LatestDoneRename(ctx, v.ID); err != nil || last != nil {
		return out, err
	}
	untitled := TitleFromFileName(v)
	tagged := n.TagValues(ctx, v, extra)
	ownTitle := v.Title
	if untitled {
		ownTitle = ""
	}
	tags, chars := tagged(ownTitle), n.Characters()

	list, delim, _ := n.Current()
	base := StripDisambiguator(stem(v.FilePath)) + filepath.Ext(v.FilePath)
	name, err := NameFile(list, delim, chars, base, func(title string) (Values, error) {
		if title == "" {
			title = ownTitle
		}
		return LibraryNames(ctx, n.Repo, tagged(title))
	})
	if err != nil {
		return out, err
	}
	named := name.Reason == ReasonAlreadyNamed

	kept := map[string][]string{}
	for tok, field := range tokenField {
		vals := fields[field]
		if len(vals) == 0 {
			continue
		}
		// The whole name is what the tags give, so nothing in it is new, however a pattern reads it. A
		// marker no tag has is the exception: a name keeps it.
		if named && !untitled && (len(tags[tok]) > 0 || tok != TokEdition && tok != TokPart) {
			continue
		}
		spelled, err := n.tagSpellings(ctx, tok, tags[tok], chars)
		if err != nil {
			return out, err
		}
		// A new person beside echoes keeps the whole cast, each echo as its tag spells it.
		isNew := false
		var cast []string
		for _, val := range vals {
			tag, echo := spelled[FoldKey(val)]
			if !echo {
				tag, isNew = val, true
			}
			if !slices.Contains(cast, tag) {
				cast = append(cast, tag)
			}
		}
		if isNew {
			kept[field] = cast
		}
	}
	out.Values = kept
	// The title the templates read in an untitled file's name is that name again, not a new title. It
	// stays a candidate for the title, but there is nothing to review or write.
	title := kept[tokenField[TokTitle]]
	out.QuietTitle = named && untitled && len(title) > 0 && title[0] != v.Title && onlyTitleAndMarkers(kept)
	return out, nil
}

func onlyTitleAndMarkers(fields map[string][]string) bool {
	for _, tok := range []string{TokStudio, TokPeople, TokYear} {
		if len(fields[tokenField[tok]]) > 0 {
			return false
		}
	}
	return true
}

// tagSpellings maps each form a tag value can take in a file name to the tag's own spelling.
func (n *NameReader) tagSpellings(ctx context.Context, tok string, tags []string, chars Characters) (map[string]string, error) {
	out := map[string]string{}
	entity := map[string]string{TokStudio: model.EnrichEntityStudio, TokPeople: model.EnrichEntityPerson}[tok]
	for _, tag := range tokenValues(tok, tags) {
		forms := []string{tag}
		if entity != "" {
			canonical, err := n.Repo.CanonicalName(ctx, entity, tag)
			if err != nil {
				return nil, err
			}
			forms = append(forms, canonical)
		}
		for _, f := range forms {
			out[FoldKey(f)] = tag
			if clean, err := SanitizeValue(f, chars); err == nil && clean != "" {
				out[FoldKey(clean)] = tag
			}
		}
	}
	return out, nil
}
