package api

import (
	"context"
	"slices"
	"strconv"

	"holodex/internal/mapping"
	"holodex/internal/model"
	"holodex/internal/repo"
	"holodex/internal/resolver"
)

// The tags a video's actors save to its file (F98, HOLODEX-690): what a genres write adds
// for them, and what the owner's media detail shows. The mechanism is in writeback.md,
// "Tags written because of an actor".

// sourcePerson marks a genres value that is written only because of an actor.
const sourcePerson = "person"

// personFileTag is one tag on (or going onto, or coming off) a video's file only because of
// an actor, for the owner's video page. ID is absent when the tag no longer exists. Saved is
// false for one the next write removes. OnFile is absent while the file's tags are unknown.
type personFileTag struct {
	ID     int64             `json:"id,omitempty"`
	Name   string            `json:"name"`
	People []model.EntityRef `json:"people"`
	Saved  bool              `json:"saved"`
	OnFile *bool             `json:"on_file,omitempty"`
}

func tagIdentity(id int64) string { return "id:" + strconv.FormatInt(id, 10) }

// personOnlyTags is saved minus the tags already written as the video's own (own holds those
// names): a tag that is both is written once, as the video's.
func (h *Handlers) personOnlyTags(ctx context.Context, saved []repo.SavedPersonTag, own []string) ([]repo.SavedPersonTag, error) {
	if len(saved) == 0 {
		return nil, nil
	}
	ident, err := h.repo.TagIdentityKeys(ctx, own)
	if err != nil {
		return nil, err
	}
	ownIDs := identitySet(own, ident, repo.TagNameKey)
	var out []repo.SavedPersonTag
	for _, t := range saved {
		if !ownIDs[tagIdentity(t.ID)] {
			out = append(out, t)
		}
	}
	return out, nil
}

// withoutPersonOnly drops the recorded names from fileTags, keeping one that is also a tag of
// the video's own or in its own write set.
func withoutPersonOnly(fileTags, recorded []string, own []model.Tag, items []resolver.ResolvedValue, ident map[string]string) []string {
	if len(recorded) == 0 {
		return fileTags
	}
	keep := make(map[string]bool, len(own)+len(items))
	for _, t := range own {
		keep[tagIdentity(t.ID)] = true
	}
	for _, it := range items {
		keep[ident[repo.TagNameKey(it.Value)]] = true
	}
	rec := repo.PersonFileTagKeys(recorded)
	return slices.DeleteFunc(slices.Clone(fileTags), func(n string) bool {
		k := repo.TagNameKey(n)
		return rec[k] && !keep[ident[k]]
	})
}

// addPersonFileTags turns the video's own genres row into the one a write produces, for the
// owner: it adds the tags written because of an actor, compares the whole set with the file
// again, and names the actors on each of the video's own tags that an actor also saves. The
// returned list is the tags that aren't the video's own. On an error resolved is unchanged.
func (h *Handlers) addPersonFileTags(ctx context.Context, resolved []resolver.ResolvedField, field mapping.Field, v *model.Video) ([]resolver.ResolvedField, []personFileTag, error) {
	saved, err := h.repo.SavedPersonTags(ctx, v.ID)
	if err != nil {
		return resolved, nil, err
	}
	recorded, err := h.repo.PersonFileTags(ctx, v.ID)
	if err != nil {
		return resolved, nil, err
	}
	if len(saved) == 0 && len(recorded) == 0 {
		return resolved, nil, nil
	}
	fileTags, known, err := h.repo.FileTags(ctx, v.ID)
	if err != nil {
		return resolved, nil, err
	}
	row, _ := resolvedByCanonical(resolved, field.Canonical)
	own := make([]string, len(row.Items))
	for i, it := range row.Items {
		own[i] = it.Value
	}
	added, err := h.personOnlyTags(ctx, saved, own)
	if err != nil {
		return resolved, nil, err
	}
	names := slices.Concat(own, fileTags, recorded)
	for _, t := range added {
		names = append(names, t.Name)
	}
	ident, err := h.repo.TagIdentityKeys(ctx, names)
	if err != nil {
		return resolved, nil, err
	}

	items := slices.Clone(row.Items)
	for _, t := range added {
		items = append(items, resolver.ResolvedValue{Value: t.Name, Sources: []string{sourcePerson}})
	}
	if len(added) > 0 {
		resolved = applyGenreWriteback(resolved, field, items)
	}
	resolved = applyTagSetSync(resolved, field, fileTags, known, ident)
	h.markWriteTargets(resolved, v.Container)
	stampTagMembership(v.Tags, items, fileTags, known, ident)

	attached := make(map[string]bool, len(v.Tags))
	for i := range v.Tags {
		attached[tagIdentity(v.Tags[i].ID)] = true
		if j := slices.IndexFunc(saved, func(t repo.SavedPersonTag) bool { return t.ID == v.Tags[i].ID }); j >= 0 {
			v.Tags[i].FromPeople = saved[j].People
		}
	}

	onFile := identitySet(fileTags, ident, repo.TagNameKey)
	var out []personFileTag
	listed := attached
	for _, it := range items[:len(row.Items)] {
		listed[ident[repo.TagNameKey(it.Value)]] = true
	}
	for _, t := range added {
		id := tagIdentity(t.ID)
		if listed[id] {
			continue
		}
		listed[id] = true
		pt := personFileTag{ID: t.ID, Name: t.Name, People: t.People, Saved: true}
		if known {
			on := onFile[id]
			pt.OnFile = &on
		}
		out = append(out, pt)
	}
	for _, n := range recorded {
		id := ident[repo.TagNameKey(n)]
		if listed[id] || !onFile[id] {
			continue
		}
		listed[id] = true
		on := true
		pt := personFileTag{Name: n, People: []model.EntityRef{}, OnFile: &on}
		if tagID, ok, err := h.repo.LookupEntityIDByName(ctx, model.EntityTag, n); err != nil {
			return resolved, out, err
		} else if ok {
			pt.ID = tagID
		}
		out = append(out, pt)
	}
	return resolved, out, nil
}
