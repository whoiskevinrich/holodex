package api

import (
	"context"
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
func (h *Handlers) curationSpellings(ctx context.Context, field, value, action string) ([]string, error) {
	out := []string{value}
	if registry.Lookup(field).EntityKind != registry.EntityKindPerson ||
		(action != repo.CurationSuppress && action != repo.CurationNoWrite) {
		return out, nil
	}
	id, ok, err := h.repo.LookupEntityIDByName(ctx, model.EnrichEntityPerson, value)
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
// A credit whose provider person id belongs to a linked person names that person before
// any spelling is consulted (HOLODEX-664): the relink links by id first, so a credit
// spelled like another person's name or alias still reached the file as that other
// person while the page linked the id's owner.
func (h *Handlers) collapsePersonAliases(ctx context.Context, videoID int64, resolved []resolver.ResolvedField) error {
	var linked map[int64]string // person id → canonical name; loaded on first person row
	var ids linkedPersonIDs
	for i := range resolved {
		rf := &resolved[i]
		if rf.EntityKind != registry.EntityKindPerson {
			continue
		}
		if err := h.collapseRemovedPeople(ctx, rf); err != nil {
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
			if ids, err = h.linkedPersonIDs(ctx, videoID, people[videoID]); err != nil {
				return err
			}
		}
		at := map[int64]int{} // person id → index of its kept item
		items := make([]resolver.ResolvedValue, 0, len(rf.Items))
		changed := false
		for _, it := range rf.Items {
			id, ok := ids.owner(it.Value)
			if !ok {
				var err error
				if id, ok, err = h.repo.LookupEntityIDByName(ctx, model.EnrichEntityPerson, it.Value); err != nil {
					return err
				}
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

// linkedPersonIDs names a video's credits by provider person id, limited to the people
// linked to it (HOLODEX-664): a credit's id held by a linked person is that person,
// whatever the credit's spelling. Only linked owners count, since the relink has already
// linked the owner of every resolved credit's id.
type linkedPersonIDs struct {
	ext    repo.ExtIDIndex
	owners map[string]int64 // external id → linked person id
}

// owner returns the linked person holding name's provider person id.
func (l linkedPersonIDs) owner(name string) (int64, bool) {
	ext := l.ext.For(name)
	if ext == "" {
		return 0, false
	}
	id, ok := l.owners[ext]
	return id, ok
}

func (h *Handlers) linkedPersonIDs(ctx context.Context, videoID int64, people []model.Person) (linkedPersonIDs, error) {
	if len(people) == 0 {
		return linkedPersonIDs{}, nil
	}
	rows, err := h.repo.EnrichmentForEntity(ctx, model.EnrichEntityVideo, videoID)
	if err != nil {
		return linkedPersonIDs{}, err
	}
	byName := personExternalIDsFromRows(rows)
	if len(byName) == 0 {
		return linkedPersonIDs{}, nil
	}
	pids := make([]int64, len(people))
	for i, p := range people {
		pids[i] = p.ID
	}
	owners, err := h.repo.ExternalIDOwners(ctx, model.EnrichEntityPerson, pids)
	if err != nil {
		return linkedPersonIDs{}, err
	}
	return linkedPersonIDs{ext: repo.NewExtIDIndex(byName), owners: owners}, nil
}

// collapseRemovedPeople shows a removed person once in a person-typed row's Removed
// list (F30.3g). Removing a person suppresses every spelling of them
// (curationSpellings), so the resolver lists one removal per spelling. Spellings
// naming one person fold into a single entry under their canonical name, which is
// still not sent only when no spelling is sent. Restore clears every spelling again
// through curationSpellings.
func (h *Handlers) collapseRemovedPeople(ctx context.Context, rf *resolver.ResolvedField) error {
	if len(rf.Removed) == 0 {
		return nil
	}
	at := map[int64]int{} // person id → index of its kept removal
	out := make([]resolver.RemovedValue, 0, len(rf.Removed))
	for _, rv := range rf.Removed {
		id, ok, err := h.repo.LookupEntityIDByName(ctx, model.EnrichEntityPerson, rv.Value)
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
