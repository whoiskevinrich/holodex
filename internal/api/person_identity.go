package api

import (
	"context"
	"maps"
	"slices"
	"strings"

	"holodex/internal/model"
	"holodex/internal/registry"
	"holodex/internal/repo"
	"holodex/internal/resolver"
)

// curationSpellings returns the values a curation decision on field covers
// (HOLODEX-555). collapsePersonAliases shows a person once, under one spelling, so a
// suppress or no-write on a person-typed field must reach every spelling of that
// person — canonical name and aliases — or an uncovered spelling still resolves and
// the person comes back. Anything else (an add, a non-person field, a value naming no
// one) covers just the value itself, which is always first.
//
// The spellings also include each of videoID's provider credits whose provider person id
// that person holds (HOLODEX-665): the relink resolves such a credit by id, so leaving it
// uncovered linked the removed person again, whatever the credit's spelling.
func (h *Handlers) curationSpellings(ctx context.Context, videoID int64, field, value, action string) ([]string, error) {
	out := []string{value}
	if registry.Lookup(field).EntityKind != registry.EntityKindPerson ||
		(action != repo.CurationSuppress && action != repo.CurationNoWrite) {
		return out, nil
	}
	credits, err := h.personCredits(ctx, videoID)
	if err != nil {
		return nil, err
	}
	id, ok, err := credits.person(ctx, h.repo, value)
	if err != nil || !ok {
		return out, err
	}
	p, err := h.repo.GetPerson(ctx, id)
	if err != nil {
		return nil, err
	}
	aliases, err := h.repo.AliasesForPerson(ctx, id)
	if err != nil {
		return nil, err
	}
	add := func(s string) {
		if !slices.ContainsFunc(out, func(o string) bool { return strings.EqualFold(strings.TrimSpace(o), strings.TrimSpace(s)) }) {
			out = append(out, s)
		}
	}
	add(p.Name)
	for _, a := range aliases {
		add(a.Alias)
	}
	for _, s := range credits.spellingsOf(id) {
		add(s)
	}
	return out, nil
}

// collapsePersonAliases dedups each person-typed row (registry.EntityKindPerson) by
// person identity, not spelling (HOLODEX-554): the resolver's merge keys values by
// normalized spelling, so a file credit that is an alias of a person ("Johnny D")
// survived beside that person's canonical name ("John Doe") and both reached the
// writeback dialog. A value naming a person (canonical name, then alias —
// LookupEntityIDByName) folds into the first value naming the same person, and any
// value naming a person linked to the video shows their canonical name — the spelling
// the rename/merge propagation writes too. The person analog of genreWritebackItemsFrom's
// tag-identity dedup; like it, API-layer only, since the resolver stays entity-agnostic.
//
// A credit whose provider person id a person holds names that person before any spelling
// is consulted (HOLODEX-664): the relink links by id first, so a credit spelled like
// another person's name or alias still reached the file as that other person while the
// page linked the id's owner.
func (h *Handlers) collapsePersonAliases(ctx context.Context, videoID int64, resolved []resolver.ResolvedField) error {
	var linked map[int64]string // person id → canonical name; loaded on first person row
	var credits *personCredits  // loaded on first person row
	for i := range resolved {
		rf := &resolved[i]
		if rf.EntityKind != registry.EntityKindPerson {
			continue
		}
		if len(rf.Items) == 0 && len(rf.Removed) == 0 {
			continue
		}
		if credits == nil {
			c, err := h.personCredits(ctx, videoID)
			if err != nil {
				return err
			}
			credits = &c
		}
		if err := h.collapseRemovedPeople(ctx, rf, *credits); err != nil {
			return err
		}
		if len(rf.Items) == 0 {
			continue
		}
		if linked == nil {
			people, err := h.repo.PeopleForVideos(ctx, []int64{videoID})
			if err != nil {
				return err
			}
			linked = make(map[int64]string, len(people[videoID]))
			for _, p := range people[videoID] {
				linked[p.ID] = p.Name
			}
		}
		at := map[int64]int{} // person id → index of its kept item
		items := make([]resolver.ResolvedValue, 0, len(rf.Items))
		changed := false
		for _, it := range rf.Items {
			id, ok, err := credits.person(ctx, h.repo, it.Value)
			if err != nil {
				return err
			}
			if !ok {
				items = append(items, it)
				continue
			}
			if name, isLinked := linked[id]; isLinked && name != it.Value {
				it.Value, changed = name, true
			}
			j, seen := at[id]
			if !seen {
				at[id] = len(items)
				items = append(items, it)
				continue
			}
			changed = true
			kept := &items[j]
			for _, s := range it.Sources {
				if !slices.Contains(kept.Sources, s) {
					kept.Sources = append(kept.Sources, s)
				}
			}
			kept.Manual = kept.Manual || it.Manual
			// An owner's no-write on any spelling holds for the person.
			kept.NoWrite = kept.NoWrite || it.NoWrite
		}
		if !changed {
			continue
		}
		rf.Items = items
		rf.Values = make([]string, len(items))
		for k, it := range items {
			rf.Values[k] = it.Value
		}
	}
	return nil
}

// personCredits names a video's provider credits by provider person id (HOLODEX-664,
// HOLODEX-665): a credit whose id a person holds is that person, whatever its spelling,
// as the relink resolves it (resolveOrCreateByName's external-id step).
type personCredits struct {
	byName map[string]string // credit name → provider person id
	ext    repo.ExtIDIndex
	owners map[string]int64 // provider person id → the person holding it
}

func newPersonCredits(byName map[string]string, owners map[string]int64) personCredits {
	return personCredits{byName: byName, ext: repo.NewExtIDIndex(byName), owners: owners}
}

// owner returns the person holding name's provider person id.
func (c personCredits) owner(name string) (int64, bool) {
	ext := c.ext.For(name)
	if ext == "" {
		return 0, false
	}
	id, ok := c.owners[ext]
	return id, ok
}

// person names name's person in the relink's order: provider person id, then canonical
// name and alias (LookupEntityIDByName).
func (c personCredits) person(ctx context.Context, r *repo.Repo, name string) (int64, bool, error) {
	if id, ok := c.owner(name); ok {
		return id, true, nil
	}
	return r.LookupEntityIDByName(ctx, model.EnrichEntityPerson, name)
}

// spellingsOf returns the credit names whose provider person id person id holds.
func (c personCredits) spellingsOf(id int64) []string {
	var out []string
	for name, ext := range c.byName {
		if c.owners[ext] == id {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return out
}

// personCredits loads videoID's provider credits and the people holding their ids.
func (h *Handlers) personCredits(ctx context.Context, videoID int64) (personCredits, error) {
	rows, err := h.repo.EnrichmentForEntity(ctx, model.EnrichEntityVideo, videoID)
	if err != nil {
		return personCredits{}, err
	}
	byName := personExternalIDsFromRows(rows)
	if len(byName) == 0 {
		return personCredits{}, nil
	}
	owners, err := h.repo.OwnersOfExternalIDs(ctx, model.EnrichEntityPerson, slices.Collect(maps.Values(byName)))
	if err != nil {
		return personCredits{}, err
	}
	return newPersonCredits(byName, owners), nil
}

// collapseRemovedPeople shows a removed person once in a person-typed row's Removed
// list (F30.3g). Removing a person suppresses every spelling of them
// (curationSpellings), so the resolver lists one removal per spelling. Spellings
// naming one person fold into a single entry under their canonical name, which is
// still not sent only when no spelling is sent. Restore clears every spelling again
// through curationSpellings. A spelling that names a person only through its provider
// person id folds into them too (HOLODEX-665).
func (h *Handlers) collapseRemovedPeople(ctx context.Context, rf *resolver.ResolvedField, credits personCredits) error {
	if len(rf.Removed) == 0 {
		return nil
	}
	at := map[int64]int{} // person id → index of its kept removal
	out := make([]resolver.RemovedValue, 0, len(rf.Removed))
	for _, rv := range rf.Removed {
		id, ok, err := credits.person(ctx, h.repo, rv.Value)
		if err != nil {
			return err
		}
		if !ok {
			out = append(out, rv)
			continue
		}
		if j, seen := at[id]; seen {
			out[j].NotSent = out[j].NotSent && rv.NotSent
			continue
		}
		p, err := h.repo.GetPerson(ctx, id)
		if err != nil {
			return err
		}
		rv.Value = p.Name
		at[id] = len(out)
		out = append(out, rv)
	}
	rf.Removed = out
	return nil
}
