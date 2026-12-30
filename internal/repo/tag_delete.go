package repo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"holodex/internal/model"
)

// DeleteTag deletes a tag outright, the owner's manual delete (HOLODEX-657). With deny,
// the tag's name joins the deny-list in the same transaction, so a rescan of a file
// that carries it can't re-create it.
//
// The polymorphic rows with no trigger go explicitly, as a merge drops the loser's:
// enrichment, decisions, curation, review pairs and keep-separate pairs. The FK
// cascades and the tags_ad_* triggers take the rest: video, person and category links, the
// image row, aliases, alias suppressions, external ids and the FTS entry. Children
// move to the top level (parent_tag_id ON DELETE SET NULL). The image file on disk is
// the caller's to remove. The tag leaves its mappings, and one that gave no other goes too.
// The people they matched are settled in the same transaction, so a less specific mapping
// takes over at once (F100). Returns
// ErrNotFound for an unknown id.
func (r *Repo) DeleteTag(ctx context.Context, id int64, deny bool) error {
	r.writeMu.Lock()
	defer r.writeMu.Unlock()

	fields, err := r.mappedFieldsOfTag(ctx, id)
	if err != nil {
		return err
	}
	var values map[int64][]ResolvedValue
	if len(fields) > 0 {
		if values, err = r.shownValuesLocked(ctx, fields); err != nil {
			return err
		}
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck // no-op after Commit

	var name string
	switch err := tx.QueryRowContext(ctx, `SELECT name FROM tags WHERE id = ?`, id).Scan(&name); {
	case errors.Is(err, sql.ErrNoRows):
		return ErrNotFound
	case err != nil:
		return fmt.Errorf("delete tag: %w", err)
	}

	mapped, err := queryIDs(ctx, tx, `SELECT DISTINCT person_id FROM person_mapped_tags
		WHERE mapping_id IN (SELECT mapping_id FROM tag_mapping_tags WHERE tag_id = ?)`, id)
	if err != nil {
		return err
	}
	if len(fields) > 0 {
		matcher, err := loadTagMatcher(ctx, tx)
		if err != nil {
			return err
		}
		mapped = union(mapped, matcher.peopleFitting(values, func(m *TagMapping) bool { return m.has(id) }))
	}

	steps := []identityStep{
		{"drop enrichment", `DELETE FROM entity_enrichment WHERE entity_type = ? AND entity_id = ?`, []any{model.EntityTag, id}},
		{"drop decisions", `DELETE FROM field_source_decisions WHERE entity_type = ? AND entity_id = ?`, []any{model.EntityTag, id}},
		{"drop curation", `DELETE FROM metadata_curation WHERE entity_type = ? AND entity_id = ?`, []any{model.EntityTag, id}},
		{"drop review pairs", `DELETE FROM identity_review_queue WHERE entity_type = ? AND ? IN (id_lo, id_hi)`, []any{model.EntityTag, id}},
		{"drop keep-separate", `DELETE FROM entity_keep_separate WHERE entity_type = ? AND ? IN (id_lo, id_hi)`, []any{model.EntityTag, id}},
		{"delete tag", `DELETE FROM tags WHERE id = ?`, []any{id}},
		{"delete emptied mappings", `DELETE FROM tag_mappings WHERE NOT EXISTS (
			SELECT 1 FROM tag_mapping_tags mt WHERE mt.mapping_id = tag_mappings.id)`, nil},
	}
	if deny {
		steps = append([]identityStep{{"deny name",
			`INSERT OR IGNORE INTO denied_tags (term_key, term, created_at) VALUES (` + nameKeyExpr(model.EntityTag, "?") + `, ?, ?)`,
			[]any{name, name, time.Now().UTC().Format(timeLayout)}}}, steps...)
	}
	for _, step := range steps {
		if _, err := tx.ExecContext(ctx, step.sql, step.args...); err != nil {
			return fmt.Errorf("delete tag (%s): %w", step.desc, err)
		}
	}
	if len(mapped) > 0 {
		matcher, err := loadTagMatcher(ctx, tx)
		if err != nil {
			return err
		}
		if err := settleMappedTags(ctx, tx, matcher, mapped, values, settleScope{fields: fields}); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit delete tag: %w", err)
	}
	return nil
}
