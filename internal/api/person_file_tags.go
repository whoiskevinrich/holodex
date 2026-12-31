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
const sourcePerson = model.TagSourcePerson

// actorTagView is a tag on some of a video's actors that the video doesn't have, for the
// owner's video page: a suggestion, or a tag taken off it (F102). OnFile is absent while the
// file's tags are unknown.
type actorTagView struct {
	ID     int64             `json:"id"`
	Name   string            `json:"name"`
	People []model.EntityRef `json:"people"`
	OnFile *bool             `json:"on_file,omitempty"`
}

// actorTagLists returns the owner's two lists of actors' tags that v doesn't have, and names
// on each tag it does have the actors who have it as Always. The lists are never nil.
func (h *Handlers) actorTagLists(ctx context.Context, v *model.Video) (suggested, off []actorTagView, err error) {
	suggested, off = []actorTagView{}, []actorTagView{}
	tags, err := h.repo.VideoActorTags(ctx, v.ID)
	if err != nil {
		return suggested, off, err
	}
	for i := range v.Tags {
		v.Tags[i].FromPeople = tags.Always[v.Tags[i].ID]
	}
	if len(tags.Suggested) == 0 && len(tags.Off) == 0 {
		return suggested, off, nil
	}
	fileTags, known, err := h.repo.FileTags(ctx, v.ID)
	if err != nil {
		return suggested, off, err
	}
	ident, err := h.repo.TagIdentityKeys(ctx, fileTags)
	if err != nil {
		return suggested, off, err
	}
	onFile := identitySet(fileTags, ident, repo.TagNameKey)
	view := func(t repo.ActorTag) actorTagView {
		out := actorTagView{ID: t.ID, Name: t.Name, People: t.People}
		if known {
			on := onFile[tagIdentity(t.ID)]
			out.OnFile = &on
		}
		return out
	}
	for _, t := range tags.Suggested {
		suggested = append(suggested, view(t))
	}
	for _, t := range tags.Off {
		off = append(off, view(t))
	}
	return suggested, off, nil
}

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
// the video's own (among tags, all it has) or in its own write set.
func withoutPersonOnly(fileTags, recorded []string, tags []model.Tag, items []resolver.ResolvedValue, ident map[string]string) []string {
	if len(recorded) == 0 {
		return fileTags
	}
	keep := make(map[string]bool, len(tags)+len(items))
	for _, t := range tags {
		if t.Source != sourcePerson {
			keep[tagIdentity(t.ID)] = true
		}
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
// owner: it adds the tags written because of an actor and compares the whole set with the
// file again. The returned list is the names the page shows nowhere else: not among the
// video's tags, nor in shown. On an error resolved is unchanged.
func (h *Handlers) addPersonFileTags(ctx context.Context, resolved []resolver.ResolvedField, field mapping.Field, v *model.Video, shown []actorTagView) ([]resolver.ResolvedField, []personFileTag, error) {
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

	onFile := identitySet(fileTags, ident, repo.TagNameKey)
	var out []personFileTag
	listed := make(map[string]bool, len(v.Tags)+len(shown))
	for _, t := range v.Tags {
		listed[tagIdentity(t.ID)] = true
	}
	for _, t := range shown {
		listed[tagIdentity(t.ID)] = true
	}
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
