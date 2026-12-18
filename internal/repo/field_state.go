package repo

import (
	"context"
	"database/sql"
	"fmt"

	"holodex/internal/model"
)

// FieldState is one cached field of an entity (F90, field-resolution.md "Field presence and
// provider contribution are cached in entity_field_state"): Shown when the entity's page
// displays a value for it, Enriched when a declared provider stored data that maps to it,
// Undecided (F91, videos only) when a provider or film value differs from the file's and the
// owner has no standing decision. The drain writes a row only when one of the three holds.
type FieldState struct {
	Key       string
	Shown     bool
	Enriched  bool
	Undecided bool
}

// cachesFieldState reports whether the drain keeps entity_field_state for an entity type.
func cachesFieldState(entityType string) bool {
	switch entityType {
	case model.EnrichEntityVideo, model.EnrichEntityPerson, model.EnrichEntityStudio:
		return true
	}
	return false
}

// writeFieldState replaces the cached field rows of ids with rows' Fields, in the drain's
// transaction. An id absent from rows (inactive, a person with no active video) is left with
// no rows, so it reads as missing every field.
func writeFieldState(ctx context.Context, tx *sql.Tx, entityType string, ids []int64, rows []CompletenessRow) error {
	args := append([]any{entityType}, toAnySlice(ids)...)
	if _, err := tx.ExecContext(ctx, `DELETE FROM entity_field_state WHERE entity_type = ? AND entity_id IN (`+placeholders(len(ids))+`)`, args...); err != nil {
		return fmt.Errorf("write field state: clear %s: %w", entityType, err)
	}
	stmt, err := tx.PrepareContext(ctx, `INSERT INTO entity_field_state (entity_type, entity_id, field_key, shown, enriched, undecided) VALUES (?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return fmt.Errorf("write field state: prepare: %w", err)
	}
	defer stmt.Close()
	for _, row := range rows {
		for _, f := range row.Fields {
			if !f.Shown && !f.Enriched && !f.Undecided {
				continue
			}
			if _, err := stmt.ExecContext(ctx, entityType, row.EntityID, f.Key, f.Shown, f.Enriched, f.Undecided); err != nil {
				return fmt.Errorf("write field state: insert %s/%d/%s: %w", entityType, row.EntityID, f.Key, err)
			}
		}
	}
	return nil
}

// The People and Studios Provider link filter (F90 P0-3): linked or not linked. Empty is any.
const (
	LinkLinked   = "linked"
	LinkUnlinked = "unlinked"
)

// The enriched sorts (F90 P0-4) on Media, People and Studios.
const (
	SortEnrichedDesc = "enriched_desc"
	SortEnrichedAsc  = "enriched_asc"
)

// Media's To decide sorts (F91 P0-3): Most to decide and, since HOLODEX-675 (RD12), Least to
// decide.
const (
	SortDecisionsDesc = "decisions_desc"
	SortDecisionsAsc  = "decisions_asc"
)

// Media's Size sorts (F82 RD7, HOLODEX-675). Owner-only: a visitor never sees a file's size.
const (
	SortSizeDesc = "size_desc"
	SortSizeAsc  = "size_asc"
)

// A video's provider link state on its decisions-left chip (F91 P0-6).
const (
	LinkStateLinked    = "linked"
	LinkStateUnlinked  = "unlinked"
	LinkStateDismissed = "dismissed" // every provider that supports videos was dismissed
)

// linkedClause is "a declared provider has data for this entity itself" (F90 P0-1), the one
// meaning of linked: `matched:any` on Media, the Provider link filter on People and Studios.
// With no declared provider nothing is linked. entityType and idCol are trusted constants.
func linkedClause(entityType, idCol string, declared []string) (string, []any) {
	if len(declared) == 0 {
		return "0", nil
	}
	return "EXISTS (SELECT 1 FROM entity_enrichment ee WHERE ee.entity_type = '" + entityType + "' AND ee.entity_id = " + idCol +
		" AND ee.provider IN (" + placeholders(len(declared)) + "))", toAnySlice(declared)
}

// shownClause is "the entity's page shows a value for field ?" over the drain's cache
// (field-resolution.md, "Reads"): an entity not yet drained reads as missing the field.
func shownClause(entityType, idCol string) string {
	return "EXISTS (SELECT 1 FROM entity_field_state efs WHERE efs.entity_type = '" + entityType + "' AND efs.entity_id = " + idCol +
		" AND efs.field_key = ? AND efs.shown = 1)"
}

// enrichedOrder orders by the enriched count (F90 P0-4): how many fields a declared
// provider contributed to. The caller appends the list's default order as the tiebreak.
func enrichedOrder(entityType, idCol, dir string) string {
	return "(SELECT COUNT(*) FROM entity_field_state efs WHERE efs.entity_type = '" + entityType + "' AND efs.entity_id = " + idCol +
		" AND efs.enriched = 1) " + dir
}

// decisionsOrder orders videos by decisions left (F91 P0-3): how many of a video's fields
// are undecided. Link state plays no part (RD6). dir is a trusted "ASC" or "DESC"; the caller
// appends the default order.
func decisionsOrder(idCol, dir string) string {
	return "(SELECT COUNT(*) FROM entity_field_state efs WHERE efs.entity_type = '" + model.EnrichEntityVideo + "' AND efs.entity_id = " + idCol +
		" AND efs.undecided = 1) " + dir
}

// EnrichedCounts is the enriched count (F90 P0-4) of each of ids that has one. An entity
// with no provider-contributed field, or not yet drained, is absent: its count is 0.
func (r *Repo) EnrichedCounts(ctx context.Context, entityType string, ids []int64) (map[int64]int, error) {
	return r.fieldStateCounts(ctx, entityType, "enriched", ids)
}

// DecisionsLeft is each of the video ids' decisions-left count (F91), absent when 0.
func (r *Repo) DecisionsLeft(ctx context.Context, ids []int64) (map[int64]int, error) {
	return r.fieldStateCounts(ctx, model.EnrichEntityVideo, "undecided", ids)
}

// fieldStateCounts counts each of ids' cached rows with flag set. flag is a trusted
// column name, never request text.
func (r *Repo) fieldStateCounts(ctx context.Context, entityType, flag string, ids []int64) (map[int64]int, error) {
	out := make(map[int64]int, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := r.db.QueryContext(ctx, `SELECT entity_id, COUNT(*) FROM entity_field_state
		WHERE entity_type = ? AND `+flag+` = 1 AND entity_id IN (`+placeholders(len(ids))+`) GROUP BY entity_id`,
		append([]any{entityType}, toAnySlice(ids)...)...)
	if err != nil {
		return nil, fmt.Errorf("%s counts: %w", flag, err)
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var n int
		if err := rows.Scan(&id, &n); err != nil {
			return nil, err
		}
		out[id] = n
	}
	return out, rows.Err()
}

// VideoLinkStates is each of ids' link state for the decisions-left chip (F91 P0-6). Linked
// means F90's linked: a declared provider has data for the video. Dismissed means not linked,
// with every provider in supporting (those that support videos) dismissed for it. Anything
// else is unlinked. Read from the live tables, not the cache: the resolver never reads
// dismissals, so the drain can't carry them.
func (r *Repo) VideoLinkStates(ctx context.Context, ids []int64, declared, supporting []string) (map[int64]string, error) {
	out := make(map[int64]string, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	linked := map[int64]bool{}
	if len(declared) > 0 {
		rows, err := r.db.QueryContext(ctx, `SELECT DISTINCT entity_id FROM entity_enrichment
			WHERE entity_type = 'video' AND provider IN (`+placeholders(len(declared))+`) AND entity_id IN (`+placeholders(len(ids))+`)`,
			append(toAnySlice(declared), toAnySlice(ids)...)...)
		if err != nil {
			return nil, fmt.Errorf("video link states: linked: %w", err)
		}
		for rows.Next() {
			var id int64
			if err := rows.Scan(&id); err != nil {
				rows.Close()
				return nil, err
			}
			linked[id] = true
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}
	dismissed := map[int64]int{}
	if len(supporting) > 0 {
		rows, err := r.db.QueryContext(ctx, `SELECT entity_id, COUNT(DISTINCT provider) FROM enrichment_dismissals
			WHERE entity_type = 'video' AND provider IN (`+placeholders(len(supporting))+`) AND entity_id IN (`+placeholders(len(ids))+`)
			GROUP BY entity_id`,
			append(toAnySlice(supporting), toAnySlice(ids)...)...)
		if err != nil {
			return nil, fmt.Errorf("video link states: dismissed: %w", err)
		}
		for rows.Next() {
			var id int64
			var n int
			if err := rows.Scan(&id, &n); err != nil {
				rows.Close()
				return nil, err
			}
			dismissed[id] = n
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}
	for _, id := range ids {
		switch {
		case linked[id]:
			out[id] = LinkStateLinked
		case len(supporting) > 0 && dismissed[id] == len(supporting):
			out[id] = LinkStateDismissed
		default:
			out[id] = LinkStateUnlinked
		}
	}
	return out, nil
}
