package repo

import (
	"context"
	"fmt"
	"slices"
	"time"

	"holodex/internal/model"
)

// Materialized completeness store (F65, ADR-099 D3/D4). entity_completeness_missing caches
// resolver.Complete's missing facets per entity so the list surfaces can filter and count
// in SQL (the score table was dropped in 0077, F90 P0-6); completeness_dirty is the
// trigger-fed set of entities whose inputs changed since they were last scored
// (migration 0049 owns the trigger list). The API layer drains the dirty set on
// owner reads through DrainCompleteness, supplying the resolve + Complete pass.

// CompletenessRow is the scored facets one entity is missing — what the drain writes and
// the detail self-heal compares against — plus the drain's derived rows. The score itself
// was retired (F90 P0-6, migration 0077).
type CompletenessRow struct {
	EntityType string
	EntityID   int64
	Missing    []MissingFacet
	// Values is a video's resolved-value index rows, written by the drain only.
	Values []ResolvedValue
	// Fields is the entity's cached field presence and provider contribution (F90), written
	// by the drain only.
	Fields []FieldState
}

// MissingFacet is one absent scored facet: its canonical name and the band
// (registry criticality) it belongs to.
type MissingFacet struct {
	Canonical string
	Band      string
}

// MissingFacetCount is the "Missing facet" chip's per-facet count for one
// entity type (F55.6, F65.7): a GROUP BY over entity_completeness_missing.
type MissingFacetCount struct {
	Canonical string
	Band      string
	Count     int
}

// DirtyCompleteness returns every entity awaiting a recompute, grouped by
// entity type. A stray row for an entity type nobody scores is returned too,
// so the drain clears it rather than re-reading it forever.
func (r *Repo) DirtyCompleteness(ctx context.Context) (map[string][]int64, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT entity_type, entity_id FROM completeness_dirty ORDER BY entity_type, entity_id`)
	if err != nil {
		return nil, fmt.Errorf("dirty completeness: %w", err)
	}
	defer rows.Close()
	out := make(map[string][]int64)
	for rows.Next() {
		var t string
		var id int64
		if err := rows.Scan(&t, &id); err != nil {
			return nil, err
		}
		out[t] = append(out[t], id)
	}
	return out, rows.Err()
}

// PeopleDirty reports whether any person awaits a recompute, so person_resolved_values may
// hold a value their page no longer shows.
func (r *Repo) PeopleDirty(ctx context.Context) (dirty bool, err error) {
	if err := r.db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM completeness_dirty WHERE entity_type = ?)`,
		model.EnrichEntityPerson).Scan(&dirty); err != nil {
		return true, fmt.Errorf("people dirty: %w", err)
	}
	return dirty, nil
}

// DrainCompleteness runs one drain of the dirty set (ADR-099 D4). It snapshots the
// dirty (entity_type, ids), then works through them in chunks, so the "everything is
// dirty" case (boot, reload, a tag delete) never binds more ids into one IN (...)
// than SQLite allows. Each chunk is one writeMu hold: it keeps the ids still dirty,
// asks compute for their fresh rows, stores them and deletes their dirty flags, one
// transaction. Holding writeMu across a chunk's read, compute and clear means no
// input write can slip between them and be lost. Releasing it between chunks
// (HOLODEX-658) means a write waits for one chunk, never the whole drain: a
// whole-library drain held it for ~30 s on a 7,676-video library. A write that lands
// between chunks re-dirties its ids, which a later chunk or the next drain picks up.
// A concurrent drain's chunk finds its ids already cleared and skips them, so two
// drains in flight (the SPA fires /media and /completeness/facets together) never
// score an id twice.
//
// compute must only read (WAL reads never take writeMu); an id it does not return
// (soft-deleted, inactive, a person with no active video, an entity type nothing
// scores) ends up with no store rows, the correct "nothing to badge" state.
//
// An empty set returns before taking writeMu, so a read that drains first (a visitor's
// included, F89) waits on no writer when there's nothing to do.
//
// only names the entity types to drain; none means every type.
func (r *Repo) DrainCompleteness(ctx context.Context, compute func(entityType string, ids []int64) ([]CompletenessRow, error), only ...string) error {
	dirty, err := r.DirtyCompleteness(ctx)
	if err != nil {
		return err
	}
	for entityType, ids := range dirty {
		if len(only) > 0 && !slices.Contains(only, entityType) {
			continue
		}
		for len(ids) > 0 {
			n := min(len(ids), drainChunk)
			if err := r.drainBatch(ctx, entityType, ids[:n], compute); err != nil {
				return err
			}
			ids = ids[n:]
		}
	}
	return nil
}

// drainBatch is one DrainCompleteness chunk under one writeMu hold: ids still dirty
// are computed, stored and cleared; ids a concurrent drain already cleared are
// skipped.
func (r *Repo) drainBatch(ctx context.Context, entityType string, ids []int64, compute func(entityType string, ids []int64) ([]CompletenessRow, error)) error {
	r.writeMu.Lock()
	defer r.writeMu.Unlock()
	rows, err := r.db.QueryContext(ctx, `SELECT entity_id FROM completeness_dirty WHERE entity_type = ? AND entity_id IN (`+placeholders(len(ids))+`) ORDER BY entity_id`,
		append([]any{entityType}, toAnySlice(ids)...)...)
	if err != nil {
		return fmt.Errorf("drain completeness: %w", err)
	}
	var still []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		still = append(still, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	if len(still) == 0 {
		return nil
	}
	scored, err := compute(entityType, still)
	if err != nil {
		return err
	}
	return r.writeCompleteness(ctx, entityType, still, scored, true)
}

const drainChunk = 500

// StoreCompleteness writes one entity's row — the detail page's self-heal
// (ADR-099 D3). It deliberately leaves completeness_dirty alone: the page's
// live result was computed outside writeMu, so a concurrent input write may
// already have re-dirtied the entity, and a pending recompute is always
// correct to keep.
func (r *Repo) StoreCompleteness(ctx context.Context, row CompletenessRow) error {
	r.writeMu.Lock()
	defer r.writeMu.Unlock()
	return r.writeCompleteness(ctx, row.EntityType, []int64{row.EntityID}, []CompletenessRow{row}, false)
}

// writeCompleteness replaces the store rows for ids with rows (an id absent
// from rows is simply cleared) and, when clearDirty, drops the ids from the
// dirty set — one transaction. Caller holds writeMu.
func (r *Repo) writeCompleteness(ctx context.Context, entityType string, ids []int64, rows []CompletenessRow, clearDirty bool) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("write completeness: begin: %w", err)
	}
	defer tx.Rollback()

	// One statement per table for the whole chunk, not per id — the boot /
	// reload drain clears thousands of ids under writeMu.
	in := " WHERE entity_type = ? AND entity_id IN (" + placeholders(len(ids)) + ")"
	args := append([]any{entityType}, toAnySlice(ids)...)
	clears := []string{`DELETE FROM entity_completeness_missing` + in}
	if clearDirty {
		clears = append(clears, `DELETE FROM completeness_dirty`+in)
	}
	for _, q := range clears {
		if _, err := tx.ExecContext(ctx, q, args...); err != nil {
			return fmt.Errorf("write completeness: clear %s: %w", entityType, err)
		}
	}
	now := time.Now().UTC().Format(timeLayout)
	for _, row := range rows {
		for _, m := range row.Missing {
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO entity_completeness_missing (entity_type, entity_id, canonical, band)
				VALUES (?, ?, ?, ?)`,
				entityType, row.EntityID, m.Canonical, m.Band); err != nil {
				return fmt.Errorf("write completeness: insert missing %s/%d/%s: %w", entityType, row.EntityID, m.Canonical, err)
			}
		}
	}
	if clearDirty && entityType == model.EnrichEntityVideo {
		if err := writeResolvedValues(ctx, tx, ids, rows, now); err != nil {
			return err
		}
	}
	if clearDirty && entityType == model.EnrichEntityPerson {
		if err := writePersonResolvedValues(ctx, tx, ids, rows); err != nil {
			return err
		}
		if err := settleScored(ctx, tx, rows); err != nil {
			return err
		}
	}
	if clearDirty && cachesFieldState(entityType) {
		if err := writeFieldState(ctx, tx, entityType, ids, rows); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// MarkAllCompletenessDirty flags every video, person and studio for recompute
// — the denominator-change hook (ADR-099 D4): boot (registry criticality is
// compiled in) and metadata-mapping reload (the field list changed).
func (r *Repo) MarkAllCompletenessDirty(ctx context.Context) error {
	r.writeMu.Lock()
	defer r.writeMu.Unlock()
	for _, q := range []string{
		`INSERT OR IGNORE INTO completeness_dirty (entity_type, entity_id) SELECT 'video', id FROM videos`,
		`INSERT OR IGNORE INTO completeness_dirty (entity_type, entity_id) SELECT 'person', id FROM people`,
		`INSERT OR IGNORE INTO completeness_dirty (entity_type, entity_id) SELECT 'studio', id FROM studios`,
	} {
		if _, err := r.db.ExecContext(ctx, q); err != nil {
			return fmt.Errorf("mark all completeness dirty: %w", err)
		}
	}
	return nil
}

// StoredMissing reads one entity's stored missing facets, ordered by canonical — what the
// detail page compares its live result against before self-healing (ADR-099 D3). An entity
// never drained, or missing nothing, has none.
func (r *Repo) StoredMissing(ctx context.Context, entityType string, entityID int64) ([]MissingFacet, error) {
	var out []MissingFacet
	rows, err := r.db.QueryContext(ctx, `
		SELECT canonical, band FROM entity_completeness_missing
		WHERE entity_type = ? AND entity_id = ? ORDER BY canonical`, entityType, entityID)
	if err != nil {
		return nil, fmt.Errorf("stored completeness missing: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var m MissingFacet
		if err := rows.Scan(&m.Canonical, &m.Band); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// MissingFacetCounts returns, per scored facet, how many entities of the type
// are currently missing it (F55.6 via the store, F65.7). A facet nobody is
// missing has no row — the chip has nothing to filter to for it anyway.
func (r *Repo) MissingFacetCounts(ctx context.Context, entityType string) ([]MissingFacetCount, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT canonical, band, COUNT(*) FROM entity_completeness_missing
		WHERE entity_type = ?
		GROUP BY canonical, band
		ORDER BY canonical`, entityType)
	if err != nil {
		return nil, fmt.Errorf("missing facet counts: %w", err)
	}
	defer rows.Close()
	var out []MissingFacetCount
	for rows.Next() {
		var c MissingFacetCount
		if err := rows.Scan(&c.Canonical, &c.Band, &c.Count); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// MissingFacetCountsForVideos is MissingFacetCounts for videos composed with
// the caller's browse filters (tags / person / studio / query / ...), so the
// chip's counts reflect the subset the owner is looking at (F55.6). Limit,
// Offset and Sort are ignored.
func (r *Repo) MissingFacetCountsForVideos(ctx context.Context, f VideoFilter) ([]MissingFacetCount, error) {
	where, args := f.build(r.DeclaredProviders())
	rows, err := r.db.QueryContext(ctx, `
		SELECT m.canonical, m.band, COUNT(*)
		FROM entity_completeness_missing m
		JOIN videos v ON v.id = m.entity_id
		`+where+` AND m.entity_type = 'video'
		GROUP BY m.canonical, m.band
		ORDER BY m.canonical`, args...)
	if err != nil {
		return nil, fmt.Errorf("missing facet counts for videos: %w", err)
	}
	defer rows.Close()
	var out []MissingFacetCount
	for rows.Next() {
		var c MissingFacetCount
		if err := rows.Scan(&c.Canonical, &c.Band, &c.Count); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
