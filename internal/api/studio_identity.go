package api

import (
	"context"
	"maps"
	"slices"
	"strings"

	"holodex/internal/fieldsource"
	"holodex/internal/mapping"
	"holodex/internal/model"
	"holodex/internal/registry"
	"holodex/internal/repo"
	"holodex/internal/resolver"
)

// studioNamer returns a function giving the canonical name of the studio a value names,
// so writeback never carries an alias (HOLODEX-680). It resolves in the relink's order:
// the provider studio id in rows (the video's enrichment), then canonical name and alias.
// A value naming no studio is returned unchanged.
func (h *Handlers) studioNamer(ctx context.Context, rows []repo.EnrichmentRow) (func(string) (string, error), error) {
	byName := studioExternalIDsFromRows(rows)
	owners, err := h.repo.OwnersOfExternalIDs(ctx, model.EnrichEntityStudio, slices.Collect(maps.Values(byName)))
	if err != nil {
		return nil, err
	}
	ext := repo.NewExtIDIndex(byName)
	return func(name string) (string, error) {
		id, ok := owners[ext.For(name)]
		if !ok {
			var err error
			if id, ok, err = h.repo.LookupEntityIDByName(ctx, model.EnrichEntityStudio, name); err != nil || !ok {
				return name, err
			}
		}
		s, err := h.repo.GetStudio(ctx, id)
		if err != nil {
			return name, err
		}
		return s.Name, nil
	}, nil
}

// libraryStudioNamer is studioNamer for a pass over many videos (the rename plan), in the
// same order: studio names and provider ids are read once, and each spelling is looked up
// once. The returned function takes the video's enrichment rows beside the value.
func (h *Handlers) libraryStudioNamer(ctx context.Context) (func([]repo.EnrichmentRow, string) (string, error), error) {
	names, err := h.repo.EntityNames(ctx, model.EnrichEntityStudio)
	if err != nil {
		return nil, err
	}
	owners, err := h.repo.ExternalIDOwners(ctx, model.EnrichEntityStudio, slices.Collect(maps.Keys(names)))
	if err != nil {
		return nil, err
	}
	bySpelling := map[string]string{}
	return func(rows []repo.EnrichmentRow, name string) (string, error) {
		ext := repo.NewExtIDIndex(studioExternalIDsFromRows(rows)).For(name)
		if n := names[owners[ext]]; n != "" {
			return n, nil
		}
		if n, ok := bySpelling[name]; ok {
			return n, nil
		}
		id, _, err := h.repo.LookupEntityIDByName(ctx, model.EnrichEntityStudio, name)
		if err != nil {
			return "", err
		}
		n := names[id]
		if n == "" { // names no studio
			n = name
		}
		bySpelling[name] = n
		return n, nil
	}, nil
}

// canonicalStudioNames names each of videoID's studio values by its canonical name.
func (h *Handlers) canonicalStudioNames(ctx context.Context, videoID int64, names []string) ([]string, error) {
	rows, err := h.repo.EnrichmentForEntity(ctx, model.EnrichEntityVideo, videoID)
	if err != nil {
		return nil, err
	}
	canonical, err := h.studioNamer(ctx, rows)
	if err != nil {
		return nil, err
	}
	out := make([]string, len(names))
	for i, n := range names {
		if out[i], err = canonical(n); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// canonicalizeStudio shows a studio row's provider and custom values as canonical names,
// the spelling writeback writes, and re-judges a decided row's sync on that spelling. The
// file's own value stays as the file spells it: it is what the row is compared against.
// fields and opts are what resolved was resolved with.
func (h *Handlers) canonicalizeStudio(ctx context.Context, rows []repo.EnrichmentRow, fields []mapping.Field, opts resolver.Options, resolved []resolver.ResolvedField) error {
	for i := range resolved {
		rf := &resolved[i]
		if rf.EntityKind != registry.EntityKindStudio || rf.Decision == nil {
			continue
		}
		canonical, err := h.studioNamer(ctx, rows)
		if err != nil {
			return err
		}
		fileVal := ""
		for j := range rf.Candidates {
			c := &rf.Candidates[j]
			if c.Source == fieldsource.File {
				fileVal = c.Value
				continue
			}
			if c.Value, err = canonical(c.Value); err != nil {
				return err
			}
		}
		if rf.Decision.Source == fieldsource.File || len(rf.Values) == 0 {
			continue
		}
		for j := range rf.Values {
			if rf.Values[j], err = canonical(rf.Values[j]); err != nil {
				return err
			}
		}
		for j := range rf.Items {
			if rf.Items[j].Value, err = canonical(rf.Items[j].Value); err != nil {
				return err
			}
		}
		if rf.Decision.ManualValue != "" {
			rf.Decision.ManualValue = rf.Values[0]
		}
		if rf.Decision.Standing && rf.InSync != nil {
			// The resolver's own witness: the write ledger for a tag the mapping can't
			// read back (ADR-119), else the file.
			onFile := fileVal
			if opts.ReadbackGaps[rf.Canonical] {
				onFile = opts.LastWritten[rf.Canonical]
			}
			// A casing rule recased fileVal but not the canonical name, so only a
			// case-blind comparison can match then.
			f, _ := fieldByCanonical(fields, rf.Canonical)
			inSync := rf.Values[0] == onFile || (f.Casing != "" && strings.EqualFold(rf.Values[0], onFile))
			rf.InSync = &inSync
		}
	}
	return nil
}
