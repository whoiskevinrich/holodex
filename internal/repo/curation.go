package repo

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// Curation action kinds (F30, ADR-048).
const (
	CurationAdd      = "add"      // owner-added manual value
	CurationSuppress = "suppress" // tombstone: hidden + never written
	CurationNoWrite  = "nowrite"  // shown but excluded from file writeback
)

// CurationRow is one stored value-level curation decision for an entity (F30).
type CurationRow struct {
	FieldKey  string
	NormValue string
	Value     string
	Action    string
}

// curationNorm is the dedup/match key. Must match resolver.normKey (trim + lower).
func curationNorm(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

// tagNorm is how a tag name or tag alias is stored (F43 RD12): curationNorm plus each
// internal run of whitespace collapsed to one space. The tag nameKey already ignores
// spaces, so this changes the spelling only, never which tag a name resolves to.
func tagNorm(s string) string { return strings.Join(strings.Fields(curationNorm(s)), " ") }

// CurationForEntity returns all curation rows for one entity, ordered by field then
// value for stable display (F30.2).
func (r *Repo) CurationForEntity(ctx context.Context, entityType string, entityID int64) ([]CurationRow, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT field_key, norm_value, value, action
		FROM metadata_curation
		WHERE entity_type = ? AND entity_id = ?
		ORDER BY field_key, norm_value`, entityType, entityID)
	if err != nil {
		return nil, fmt.Errorf("curation for entity: %w", err)
	}
	defer rows.Close()

	var out []CurationRow
	for rows.Next() {
		var cr CurationRow
		if err := rows.Scan(&cr.FieldKey, &cr.NormValue, &cr.Value, &cr.Action); err != nil {
			return nil, err
		}
		out = append(out, cr)
	}
	return out, rows.Err()
}

// CurationForVideos returns curation rows for a batch of video IDs, grouped by id —
// a single query so list pages avoid N+1 (mirrors EnrichmentForVideos). Missing keys
// mean no curation.
func (r *Repo) CurationForVideos(ctx context.Context, ids []int64) (map[int64][]CurationRow, error) {
	return r.CurationForEntities(ctx, "video", ids)
}

// CurationForEntities is CurationForVideos generalized to any entity type — the F55
// list-wide completeness resolve (ADR-081 D4) needs the same batch shape for
// person/studio.
func (r *Repo) CurationForEntities(ctx context.Context, entityType string, ids []int64) (map[int64][]CurationRow, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	args := append([]any{entityType}, toAnySlice(ids)...)
	rows, err := r.db.QueryContext(ctx, `
		SELECT entity_id, field_key, norm_value, value, action
		FROM metadata_curation
		WHERE entity_type = ? AND entity_id IN (`+placeholders(len(ids))+`)
		ORDER BY entity_id, field_key, norm_value`, args...)
	if err != nil {
		return nil, fmt.Errorf("curation for entities: %w", err)
	}
	defer rows.Close()

	out := make(map[int64][]CurationRow, len(ids))
	for rows.Next() {
		var (
			eid int64
			cr  CurationRow
		)
		if err := rows.Scan(&eid, &cr.FieldKey, &cr.NormValue, &cr.Value, &cr.Action); err != nil {
			return nil, err
		}
		out[eid] = append(out[eid], cr)
	}
	return out, rows.Err()
}

// SetCuration records one value-level decision (idempotent by the unique key). For
// action=add the value's display form is stored; for suppress/nowrite the value is
// the value being acted on (its norm key is what matches at resolution). Returns
// nil for an empty value.
func (r *Repo) SetCuration(ctx context.Context, entityType string, entityID int64, fieldKey, value, action string) error {
	r.writeMu.Lock()
	defer r.writeMu.Unlock()
	return r.setCurationLocked(ctx, r.db, entityType, entityID, fieldKey, value, action)
}

// SetCurationChecked runs check() and, absent a collision, the curation write, as one
// writeMu-locked operation — mirrors SetDecisionChecked's atomicity guarantee
// (decisions.go), needed for People (HOLODEX-272): a person-typed field add/suppress
// changes video_people's composite key exactly as a Title/Studio decision changes
// their own dimension, so two concurrent edits must not both pass their collision
// check before either commits. A nil check skips straight to the write (the override
// path, which must commit regardless of what a collision check would report).
//
// commit, if non-nil, runs after the curation write succeeds, still under the same
// lock (ADR-084) — so a caller's relink write can no longer race a concurrent
// request's own check-write-relink cycle the way HOLODEX-277 found. commit takes no
// error return: like the People relink it exists for, a relink failure must never
// fail the owner's curation write, so the callback is expected to log its own
// failures and swallow them (see relinkPeopleWithContext's commit closure,
// internal/api/curation.go). commit must only call other "Locked"-suffixed methods
// that assume writeMu is already held — see ReconcileVideoPeopleLocked
// (person_links.go) for that contract and why it's doc-comment- rather than
// compiler-enforced.
//
// values holds every spelling the one decision covers — more than one when a person's
// suppress reaches their aliases too (HOLODEX-555) — written in one transaction, so a
// failure leaves none of them behind.
//
// lift names spellings whose suppress rows the same transaction deletes: adding a
// person back lifts the removal an earlier suppress left on every spelling of them,
// or the suppress would still beat the add at resolve time (HOLODEX-661).
func (r *Repo) SetCurationChecked(ctx context.Context, entityType string, entityID int64, fieldKey string, values []string, action string, lift []string, check func() (*VideoCollision, error), commit func()) (*VideoCollision, error) {
	r.writeMu.Lock()
	defer r.writeMu.Unlock()
	if check != nil {
		if collision, err := check(); err != nil || collision != nil {
			return collision, err
		}
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("set curation: begin: %w", err)
	}
	defer tx.Rollback()
	for _, value := range values {
		if err := r.setCurationLocked(ctx, tx, entityType, entityID, fieldKey, value, action); err != nil {
			return nil, err
		}
	}
	if _, err := clearCurationsLocked(ctx, tx, entityType, entityID, fieldKey, lift, CurationSuppress); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("set curation: commit: %w", err)
	}
	if commit != nil {
		commit()
	}
	return nil, nil
}

// setCurationLocked is SetCuration's implementation, assuming the caller already
// holds writeMu — shared by SetCuration and SetCurationChecked.
func (r *Repo) setCurationLocked(ctx context.Context, ex execer, entityType string, entityID int64, fieldKey, value, action string) error {
	value = strings.TrimSpace(value)
	if value == "" {
		return fmt.Errorf("curation: empty value")
	}
	_, err := ex.ExecContext(ctx, `
		INSERT INTO metadata_curation (entity_type, entity_id, field_key, norm_value, value, action, source, created_at)
		VALUES (?, ?, ?, ?, ?, ?, 'manual', ?)
		ON CONFLICT(entity_type, entity_id, field_key, norm_value, action) DO UPDATE SET
			value = excluded.value`,
		entityType, entityID, fieldKey, curationNorm(value), value, action,
		time.Now().UTC().Format(timeLayout))
	if err != nil {
		return fmt.Errorf("set curation: %w", err)
	}
	return nil
}

// ClearCuration removes one decision so the underlying source value is restored
// (F30.2e). Matching is by normalized value + action. Returns rows removed.
func (r *Repo) ClearCuration(ctx context.Context, entityType string, entityID int64, fieldKey, value, action string) (int64, error) {
	return r.ClearCurations(ctx, entityType, entityID, fieldKey, []string{value}, action)
}

// ClearCurations is ClearCuration over several spellings of one decision, under one
// lock (HOLODEX-555: clearing a person's suppress restores every spelling it covered).
func (r *Repo) ClearCurations(ctx context.Context, entityType string, entityID int64, fieldKey string, values []string, action string) (int64, error) {
	r.writeMu.Lock()
	defer r.writeMu.Unlock()
	return clearCurationsLocked(ctx, r.db, entityType, entityID, fieldKey, values, action)
}

// clearCurationsLocked is ClearCurations' implementation, assuming the caller already
// holds writeMu — shared with AttachTagToVideo's in-transaction suppress lift.
func clearCurationsLocked(ctx context.Context, ex execer, entityType string, entityID int64, fieldKey string, values []string, action string) (int64, error) {
	if len(values) == 0 {
		return 0, nil
	}
	args := []any{entityType, entityID, fieldKey, action}
	for _, v := range values {
		args = append(args, curationNorm(v))
	}
	res, err := ex.ExecContext(ctx, `
		DELETE FROM metadata_curation
		WHERE entity_type = ? AND entity_id = ? AND field_key = ? AND action = ?
		  AND norm_value IN (?`+strings.Repeat(",?", len(values)-1)+`)`, args...)
	if err != nil {
		return 0, fmt.Errorf("clear curation: %w", err)
	}
	return res.RowsAffected()
}
