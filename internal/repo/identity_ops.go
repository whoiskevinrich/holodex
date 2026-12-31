package repo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"holodex/internal/fieldsource"
	"holodex/internal/model"
)

// Entity-generic name-identity mutations (F43 S2, ADR-061): owner-curated alias
// add/delete, merge, rename, and the keep-separate store — one implementation shared
// by person, studio, and tag over the polymorphic entity_aliases spine. The person
// wrappers in aliases.go delegate here so all three entities route through one code
// path (the ADR-052 "zero core divergence" property, held for identity). Every
// normalized key is computed in SQL via nameKeyExpr — never in Go — so the alias_key
// generated column, the canonical unique index, and every predicate agree byte-for-byte.
//
// Reads are lock-free (WAL); writes take writeMu like the rest of the write path.

// entityIdentity describes the per-type tables a merge repoints. The alias /
// keep-separate / rename machinery is identical across types (it operates on
// entity_aliases keyed by entity_type); only the canonical table, its association
// junction, and any extra FK-to-entity tables (studio external ids) vary.
type entityIdentity struct {
	table   string   // canonical table (people | studios | tags)
	assoc   string   // association junction table
	assocFK string   // junction column referencing the entity
	idMoves []idMove // extra tables whose entity FK is repointed on merge

	// moveAssocSQL overrides step 1's generic two-column de-duped-union INSERT (below)
	// when the association table carries more than (video_id, assocFK) — e.g. a
	// provenance or role column that must be copied across, and factored into the
	// de-dupe key, instead of falling back to that column's default. Binds
	// (canonicalID, mergedID) in that order, same as the generic form. Empty uses the
	// generic form.
	moveAssocSQL string
}

// idMove names a table + column whose reference to the merged entity is repointed
// onto the survivor (tags.parent_tag_id; provider ids ride the polymorphic
// entity_external_ids step below instead, ADR-096 D2). excludeSelf
// skips the row whose id equals the survivor itself — needed for a self-referential
// FK (tags.parent_tag_id, F50 P0-11): otherwise a survivor that was itself a child
// of the loser would have its own parent_tag_id set to canonicalID = canonicalID.
// Left excluded, that stale reference falls to the column's own ON DELETE SET NULL
// when the loser's row is deleted below, promoting the survivor to root instead.
type idMove struct {
	table, fk   string
	excludeSelf bool
}

// identityStep is one ordered, described SQL statement in a merge/rename transaction
// (the desc names the step in any wrapped error).
type identityStep struct {
	desc string
	sql  string
	args []any
}

var entityIdentityByType = map[string]entityIdentity{
	model.EnrichEntityPerson: {
		table: "people", assoc: "video_people", assocFK: "person_id",
		// video_people's PK is (video_id, person_id, role) since migration 0037 (F40,
		// ADR-072): carry the loser's role across so the de-duped union collides with a
		// survivor's existing link in the *same* role, instead of defaulting role to ''
		// and creating a second row alongside an 'actor'/'director' link that's already
		// there.
		moveAssocSQL: `INSERT OR IGNORE INTO video_people (video_id, person_id, role)
			SELECT video_id, ?, role FROM video_people WHERE person_id = ?`,
		// A tag both people have stays once: the loser's row cascades away (F97). A similar
		// link moves from both ends (F99); one the survivor already has, or the one between
		// the two (the table's CHECK), is skipped and cascades away. Removals of mapped tags
		// move too (F100); the ledger rows don't, the caller settles the survivor.
		idMoves: []idMove{{"person_tags", "person_id", false}, {"person_tag_removals", "person_id", false}, {"similar_people", "person_id", false}, {"similar_people", "similar_id", false}},
	},
	model.EnrichEntityStudio: {
		table: "studios", assoc: "video_studios", assocFK: "studio_id",
		// The loser's icon/logo/poster fill the survivor's empty slots (HOLODEX-607):
		// UNIQUE(studio_id, role) makes OR IGNORE keep a slot the survivor already fills,
		// and that loser row cascades away. The api layer moves the files to match.
		idMoves: []idMove{{"studio_images", "studio_id", false}},
	},
	model.EntityTag: {
		table: "tags", assoc: "video_tags", assocFK: "tag_id",
		// video_tags carries a provenance column (source, F50 ADR-075 D3) the other two
		// association tables don't have: copy it across instead of letting a newly
		// created link fall back to the column's 'file' default, and only ever upgrade a
		// survivor's existing link away from 'file' (never downgrade a more durable
		// source already there).
		moveAssocSQL: `INSERT INTO video_tags (video_id, tag_id, source)
			SELECT video_id, ?, source FROM video_tags WHERE tag_id = ?
			ON CONFLICT (video_id, tag_id) DO UPDATE SET source = excluded.source
			WHERE video_tags.source = '` + fieldsource.File + `'`,
		// The loser's poster image follows the survivor only when the survivor has none
		// (F82 P0-10): tag_images.tag_id is UNIQUE, so OR IGNORE keeps the survivor's own
		// and the loser's row goes with the loser (ON DELETE CASCADE). The api layer moves
		// or removes the file to match.
		// The people move too, once each (F97), and so do all that mappings hold (F100) and the
		// videos either tag was taken off (F102).
		idMoves: []idMove{{"tags", "parent_tag_id", true}, {"tag_images", "tag_id", false}, {"person_tags", "tag_id", false},
			{"tag_mapping_tags", "tag_id", false}, {"person_mapped_tags", "tag_id", false}, {"person_tag_removals", "tag_id", false},
			{"video_tag_removals", "tag_id", false}},
	},
	model.EnrichEntityFilm: {
		table: "films", assoc: "film_videos", assocFK: "film_id",
		// film_videos is an owner assertion with a scene number (F56, ADR-085):
		// PK (film_id, video_id) de-dupes the union, but UNIQUE(film_id, scene_number)
		// would make OR IGNORE silently drop a loser's link whose number the survivor
		// already uses. Keep the link and let the number fall to NULL (an unnumbered
		// scene) instead — the owner re-numbers; a lost membership is not recoverable.
		moveAssocSQL: `INSERT OR IGNORE INTO film_videos (film_id, video_id, scene_number, is_full_film, created_at)
			SELECT ?1, fv.video_id,
			       CASE WHEN fv.scene_number IS NOT NULL AND EXISTS (
			                SELECT 1 FROM film_videos w WHERE w.film_id = ?1 AND w.scene_number = fv.scene_number)
			            THEN NULL ELSE fv.scene_number END,
			       fv.is_full_film, fv.created_at
			FROM film_videos fv WHERE fv.film_id = ?2`,
		// Cast/crew and images follow the survivor; a role the survivor already has is
		// left to cascade away with the loser (PK (film_id, person_id, role)).
		idMoves: []idMove{{"film_people_roles", "film_id", false}, {"film_images", "film_id", false}},
	},
}

// entityAliasKeyByType holds, per entity type, the SQL predicate matching an alias by
// its normalized key: `entity_type = ? AND alias_key = <nameKeyExpr>`. `?` binds the
// entity type, then the raw (trimmed) name. Precomputed so nameKeyExpr's per-entity
// rule (tag also folds internal whitespace) has one source of truth.
var entityAliasKeyByType = func() map[string]string {
	m := make(map[string]string, 4)
	for _, et := range []string{model.EnrichEntityPerson, model.EnrichEntityStudio, model.EntityTag, model.EnrichEntityFilm} {
		m[et] = `entity_type = ? AND alias_key = ` + nameKeyExpr(et, "?")
	}
	return m
}()

// EntityExists reports that an entity id is present (ErrNotFound otherwise), skipping
// the count/alias fetches the typed getters do — a cheap existence check on the write
// path (e.g. before adding an alias). entityType is a trusted internal literal.
func (r *Repo) EntityExists(ctx context.Context, entityType string, id int64) error {
	table := canonicalTable(entityType)
	if table == "" {
		return fmt.Errorf("entity exists: unknown entity type %q", entityType)
	}
	q := `SELECT 1 FROM ` + table + ` WHERE id = ?`
	if entityType == model.EnrichEntityFilm {
		q += ` AND deleted_at IS NULL` // a film in Trash takes no identity ops (F78 RD5)
	}
	var x int
	err := r.db.QueryRowContext(ctx, q, id).Scan(&x)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

// entityAliasCols is the one select list every alias read shares, so a new column
// can't be added to the scan order in one query and forgotten in another — the same
// guard jobRunColumns and filmSelectCols give their reads. Pair it with
// scanEntityAlias; the two are adjacent so a change to either is visibly a change to
// both.
const entityAliasCols = `id, alias, source`

// scanEntityAlias reads one entityAliasCols row from a *sql.Row- or *sql.Rows-shaped
// scanner, so the single-row resolve and the two list reads share one scan order.
func scanEntityAlias(scan func(...any) error) (model.EntityAlias, error) {
	var a model.EntityAlias
	err := scan(&a.ID, &a.Alias, &a.Source)
	return a, err
}

// AliasesForEntity returns an entity's aliases ordered case-insensitively by name.
// Always returns a non-nil slice on success so the JSON serializes as [] not null.
func (r *Repo) AliasesForEntity(ctx context.Context, entityType string, id int64) ([]model.EntityAlias, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+entityAliasCols+` FROM entity_aliases WHERE entity_type = ? AND entity_id = ?
		 ORDER BY alias COLLATE NOCASE`, entityType, id)
	if err != nil {
		return nil, fmt.Errorf("aliases for %s: %w", entityType, err)
	}
	defer rows.Close()
	out := []model.EntityAlias{}
	for rows.Next() {
		a, err := scanEntityAlias(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// AliasesForEntities returns aliases for many entities of one type in a single query,
// keyed by entity id (for list reads that show aliases inline, e.g. /tags). Entities
// with no alias are simply absent from the map.
func (r *Repo) AliasesForEntities(ctx context.Context, entityType string, ids []int64) (map[int64][]model.EntityAlias, error) {
	out := make(map[int64][]model.EntityAlias, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT entity_id, `+entityAliasCols+` FROM entity_aliases
		WHERE entity_type = ? AND entity_id IN (`+placeholders(len(ids))+`)
		ORDER BY alias COLLATE NOCASE`, append([]any{entityType}, toAnySlice(ids)...)...)
	if err != nil {
		return nil, fmt.Errorf("aliases for %ss: %w", entityType, err)
	}
	defer rows.Close()
	for rows.Next() {
		// This read prefixes one grouping column onto the shared list; the closure keeps
		// the alias columns themselves on scanEntityAlias's single scan order.
		var entityID int64
		a, err := scanEntityAlias(func(dest ...any) error {
			return rows.Scan(append([]any{&entityID}, dest...)...)
		})
		if err != nil {
			return nil, err
		}
		out[entityID] = append(out[entityID], a)
	}
	return out, rows.Err()
}

// AddEntityAlias adds an alias to an entity and returns the stored row. Re-adding an
// alias the entity already has (case/whitespace-folded) is idempotent: the existing
// row is returned, no duplicate, no error. The caller validates/trims the alias,
// confirms the entity exists, and runs EntityConflict first so the alias key isn't
// already owned by another entity of this type (P0-5); an empty alias is rejected here
// as a guard. The unique (entity_type, alias_key) constraint dedupes.
func (r *Repo) AddEntityAlias(ctx context.Context, entityType string, id int64, alias string) (model.EntityAlias, error) {
	// Tag alias text is lowercase, like tag names (F43 RD12, HOLODEX-507). Merge and
	// rename store an already-lowercase tag name, so this is the one free-text path.
	// Normalized before the empty guard so a whitespace-only tag alias is refused.
	if entityType == model.EntityTag {
		alias = tagNorm(alias)
	}
	if alias == "" {
		return model.EntityAlias{}, errors.New("empty alias")
	}
	r.writeMu.Lock()
	defer r.writeMu.Unlock()

	if _, err := r.db.ExecContext(ctx,
		`INSERT OR IGNORE INTO entity_aliases (entity_type, entity_id, alias) VALUES (?, ?, ?)`,
		entityType, id, alias); err != nil {
		return model.EntityAlias{}, fmt.Errorf("add %s alias: %w", entityType, err)
	}
	// Resolve the row (inserted or pre-existing) by the normalized key — folding
	// means "rob" returns this entity's existing "Rob".
	a, err := scanEntityAlias(r.db.QueryRowContext(ctx,
		`SELECT `+entityAliasCols+` FROM entity_aliases WHERE entity_id = ? AND `+entityAliasKeyByType[entityType],
		id, entityType, alias).Scan)
	if err != nil {
		return model.EntityAlias{}, fmt.Errorf("resolve %s alias: %w", entityType, err)
	}
	// Check the new alias against the fleet immediately (real-time near-miss
	// flagging, the fast-follow to the staleness/match-kind fix): otherwise this alias
	// only ever gets checked at the next full boot-time SeedIdentityReviewQueue pass.
	if err := flagNearMissForName(ctx, r.db, entityType, id, a.Alias); err != nil {
		return model.EntityAlias{}, err
	}
	return a, nil
}

// DeleteEntityAlias removes one alias, scoped to its (entity_type, entity_id) so a
// mismatched triple can't delete another entity's alias. ErrNotFound when no such
// alias belongs to the entity.
func (r *Repo) DeleteEntityAlias(ctx context.Context, entityType string, id, aliasID int64) error {
	r.writeMu.Lock()
	defer r.writeMu.Unlock()

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("delete %s alias: %w", entityType, err)
	}
	defer tx.Rollback() //nolint:errcheck // no-op after Commit

	// Read the row first: whether it was provider-sourced decides if the delete also
	// records a suppression, and the scoped SELECT doubles as the ErrNotFound check.
	var alias, source string
	switch err := tx.QueryRowContext(ctx,
		`SELECT alias, source FROM entity_aliases WHERE id = ? AND entity_type = ? AND entity_id = ?`,
		aliasID, entityType, id).Scan(&alias, &source); {
	case errors.Is(err, sql.ErrNoRows):
		return ErrNotFound
	case err != nil:
		return fmt.Errorf("delete %s alias: %w", entityType, err)
	}

	if _, err := tx.ExecContext(ctx,
		`DELETE FROM entity_aliases WHERE id = ? AND entity_type = ? AND entity_id = ?`,
		aliasID, entityType, id); err != nil {
		return fmt.Errorf("delete %s alias: %w", entityType, err)
	}

	// A provider-sourced alias would come straight back on the next enrich, so removing
	// it has to be durable to mean anything (ADR-088 D4). An owner-authored one records
	// nothing — no path would re-add it, and a suppression there would only get in the
	// owner's way later. A tag's own dashed alias is the exception: the backfill would
	// re-add it (F43 P0-12), so removing it is recorded too.
	suppress := source != ""
	if !suppress && entityType == model.EntityTag {
		var name string
		switch err := tx.QueryRowContext(ctx, `SELECT name FROM tags WHERE id = ?`, id).Scan(&name); {
		case err == nil:
			suppress = alias == dashedTagAlias(name)
		case !errors.Is(err, sql.ErrNoRows): // a stray alias of a gone tag just deletes
			return fmt.Errorf("delete %s alias: %w", entityType, err)
		}
	}
	if suppress {
		if _, err := tx.ExecContext(ctx, `
			INSERT OR IGNORE INTO entity_alias_suppressions (entity_type, entity_id, alias_key)
			VALUES (?, ?, `+nameKeyExpr(entityType, "?")+`)`,
			entityType, id, alias); err != nil {
			return fmt.Errorf("suppress %s alias: %w", entityType, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("delete %s alias: %w", entityType, err)
	}
	return nil
}

// EntityConflict returns the id of the OTHER entity of entityType that `name` already
// resolves to — by canonical nameKey or by being another entity's alias — with
// found=false when the name is free. Used to refuse a silent merge of possibly-distinct
// same-named entities (the homonym rule, F23/RD4): the caller surfaces it for the owner
// to confirm. selfID is the entity the name is being attached to (excluded). A tag name
// is checked in its stored spelling (tagNorm), the key AddEntityAlias will write.
func (r *Repo) EntityConflict(ctx context.Context, entityType string, selfID int64, name string) (int64, bool, error) {
	if entityType == model.EntityTag {
		name = tagNorm(name)
	}
	return entityConflict(ctx, r.db, entityType, selfID, name)
}

// entityConflict is EntityConflict's query over the queryRower read slice, so the
// provider-alias apply path can ask the same question inside its own transaction
// (HOLODEX-306) instead of re-implementing the UNION. Both routes a name can already be
// taken — another entity's canonical nameKey, or another entity's alias — in one read.
func entityConflict(ctx context.Context, qr queryRower, entityType string, selfID int64, name string) (int64, bool, error) {
	table := canonicalTable(entityType)
	if table == "" {
		return 0, false, fmt.Errorf("entity conflict: unknown entity type %q", entityType)
	}
	var id int64
	err := qr.QueryRowContext(ctx, `
		SELECT id FROM `+table+` WHERE `+nameKeyExpr(entityType, "name")+` = `+nameKeyExpr(entityType, "?")+` AND id <> ?
		UNION
		SELECT entity_id FROM entity_aliases WHERE `+entityAliasKeyByType[entityType]+` AND entity_id <> ?
		LIMIT 1`, name, selfID, entityType, name, selfID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, fmt.Errorf("%s conflict: %w", entityType, err)
	}
	return id, true, nil
}

// MergeEntities folds `mergedID` into `canonicalID` for person / studio / tag (F43
// P0-3/P0-4, ADR-061 D6): it moves the merged entity's associations (de-duped union)
// and any extra id references (studio external ids) onto the survivor, re-points the
// merged entity's aliases, registers the merged entity's name as an alias of the
// survivor, carries over its enrichment from each provider the survivor has none from
// and its images in slots the survivor leaves empty (HOLODEX-607), drops the rest of
// its shadow enrichment and its decisions/curation (the survivor keeps its own), and
// deletes it. For tags, it also repoints the merged tag's children onto the survivor
// (F50 P0-11, ADR-075 D1 RD-M) so a merge doesn't orphan a subtree. Registering the
// loser's name as an alias is load-bearing: for studios it makes the merge survive
// RelinkVideoStudios re-derivation; for people/tags it makes it survive a re-scan
// (both route the old name through the alias table). One transaction under the write
// lock. ErrNotFound if either id is missing; an error on a self-merge.
func (r *Repo) MergeEntities(ctx context.Context, entityType string, canonicalID, mergedID int64) error {
	_, err := r.mergeEntities(ctx, entityType, canonicalID, mergedID, false)
	return err
}

// MergeEntitiesWithAffectedVideos merges exactly as MergeEntities does, and
// additionally returns every video that was linked to the merged-away entity
// — captured inside the same transaction, before the merge repoints those
// links onto the survivor. Merge-writeback propagation (F48.8, ADR-067) needs
// that affected-video list to be atomic with the merge it describes: a
// separate pre-read outside this transaction would race a concurrent write
// (e.g. a scan) that changes the loser's associations between the read and
// the merge.
func (r *Repo) MergeEntitiesWithAffectedVideos(ctx context.Context, entityType string, canonicalID, mergedID int64) ([]int64, error) {
	return r.mergeEntities(ctx, entityType, canonicalID, mergedID, false)
}

// MergeEntitiesShowingMerged is MergeEntitiesWithAffectedVideos followed, in the same
// transaction, by RenameEntity of the survivor to the merged entity's name — Show as
// (F70 P0-11, RD14): the survivor keeps its identity and takes the other spelling, and
// its former name stays as an alias, so no name either entity had is lost. All or
// nothing: a failed rename leaves no merge behind.
func (r *Repo) MergeEntitiesShowingMerged(ctx context.Context, entityType string, canonicalID, mergedID int64) ([]int64, error) {
	return r.mergeEntities(ctx, entityType, canonicalID, mergedID, true)
}

func (r *Repo) mergeEntities(ctx context.Context, entityType string, canonicalID, mergedID int64, showMerged bool) ([]int64, error) {
	if canonicalID == mergedID {
		return nil, errors.New("cannot merge an entity into itself")
	}
	cfg, ok := entityIdentityByType[entityType]
	if !ok {
		return nil, fmt.Errorf("merge: unknown entity type %q", entityType)
	}
	r.writeMu.Lock()
	defer r.writeMu.Unlock()

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback() //nolint:errcheck // no-op after Commit

	// Both must exist; capture the merged name (becomes the new alias) and the
	// canonical name (to tidy a degenerate self-alias at the end).
	var canonicalName, mergedName string
	if err := tx.QueryRowContext(ctx, `SELECT name FROM `+cfg.table+` WHERE id = ?`, canonicalID).Scan(&canonicalName); err != nil {
		return nil, mergeEntityLookupErr(entityType, err)
	}
	if err := tx.QueryRowContext(ctx, `SELECT name FROM `+cfg.table+` WHERE id = ?`, mergedID).Scan(&mergedName); err != nil {
		return nil, mergeEntityLookupErr(entityType, err)
	}

	// The videos currently linked to the loser — read before step 1 below
	// repoints them onto the survivor, so this is the merge's own ground
	// truth for "what changed" (F48.8), not a value reconstructed outside
	// the transaction that computes it.
	affectedRows, err := tx.QueryContext(ctx, `SELECT video_id FROM `+cfg.assoc+` WHERE `+cfg.assocFK+` = ?`, mergedID)
	if err != nil {
		return nil, fmt.Errorf("merge: affected videos: %w", err)
	}
	var affected []int64
	for affectedRows.Next() {
		var videoID int64
		if err := affectedRows.Scan(&videoID); err != nil {
			affectedRows.Close()
			return nil, fmt.Errorf("merge: affected videos: %w", err)
		}
		affected = append(affected, videoID)
	}
	if err := affectedRows.Err(); err != nil {
		affectedRows.Close()
		return nil, fmt.Errorf("merge: affected videos: %w", err)
	}
	affectedRows.Close()

	// 1. Move associations as a de-duped union (composite PK + OR IGNORE), or the
	//    type's own moveAssocSQL when its association table needs more than that.
	moveAssocSQL := cfg.moveAssocSQL
	if moveAssocSQL == "" {
		moveAssocSQL = `INSERT OR IGNORE INTO ` + cfg.assoc + ` (video_id, ` + cfg.assocFK + `)
			SELECT video_id, ? FROM ` + cfg.assoc + ` WHERE ` + cfg.assocFK + ` = ?`
	}
	steps := []identityStep{
		{"move associations", moveAssocSQL, []any{canonicalID, mergedID}},
		{"clear merged associations", `DELETE FROM ` + cfg.assoc + ` WHERE ` + cfg.assocFK + ` = ?`, []any{mergedID}},
	}
	// 1a. The person_tags move keeps the survivor's row, so a tag the owner added to the
	//     loser must first make that row the owner's (F100), and one that is Always on the
	//     loser must make it Always (F102 P0-8).
	switch entityType {
	case model.EnrichEntityPerson:
		steps = append(steps, identityStep{"keep manual tags", `UPDATE person_tags SET source = 'manual' WHERE person_id = ?
			AND tag_id IN (SELECT tag_id FROM person_tags WHERE person_id = ? AND source = 'manual')`, []any{canonicalID, mergedID}},
			identityStep{"keep always tags", `UPDATE person_tags SET always = 1 WHERE person_id = ?
			AND tag_id IN (SELECT tag_id FROM person_tags WHERE person_id = ? AND always = 1)`, []any{canonicalID, mergedID}},
			// A mapped link with no ledger row is dropped, and its setting with it. So the rows
			// behind the loser's Always tags come along, and the caller's settle then drops the
			// ones whose value the survivor doesn't show.
			identityStep{"keep given always tags", `INSERT INTO person_mapped_tags (person_id, mapping_id, tag_id, given)
				SELECT ?1, pm.mapping_id, pm.tag_id, 1 FROM person_mapped_tags pm
				  JOIN person_tags pt ON pt.person_id = pm.person_id AND pt.tag_id = pm.tag_id AND pt.always = 1
				 WHERE pm.person_id = ?2 AND pm.given = 1
				ON CONFLICT DO UPDATE SET given = 1`, []any{canonicalID, mergedID}})
	case model.EntityTag:
		steps = append(steps, identityStep{"keep manual tags", `UPDATE person_tags SET source = 'manual' WHERE tag_id = ?
			AND person_id IN (SELECT person_id FROM person_tags WHERE tag_id = ? AND source = 'manual')`, []any{canonicalID, mergedID}},
			identityStep{"keep always tags", `UPDATE person_tags SET always = 1 WHERE tag_id = ?
			AND person_id IN (SELECT person_id FROM person_tags WHERE tag_id = ? AND always = 1)`, []any{canonicalID, mergedID}},
			// One mapping can give both tags. Its rows for the loser are then skipped by the
			// move, so whoever it gives the loser must first be given the survivor.
			identityStep{"keep given tags", `UPDATE person_mapped_tags SET given = 1 WHERE tag_id = ?1 AND EXISTS (
				SELECT 1 FROM person_mapped_tags l WHERE l.person_id = person_mapped_tags.person_id
				   AND l.mapping_id = person_mapped_tags.mapping_id AND l.tag_id = ?2 AND l.given = 1)`, []any{canonicalID, mergedID}})
	}
	// 1b. Repoint any extra id references (tags.parent_tag_id) onto the survivor.
	for _, mv := range cfg.idMoves {
		stmt := `UPDATE OR IGNORE ` + mv.table + ` SET ` + mv.fk + ` = ? WHERE ` + mv.fk + ` = ?`
		args := []any{canonicalID, mergedID}
		if mv.excludeSelf {
			excludeIDs := []int64{canonicalID}
			if mv.table == cfg.table {
				// Self-referential FK (tags.parent_tag_id): excluding only canonicalID
				// itself guards a survivor that's a *direct* child of the loser, but not
				// a deeper descendant — repointing a node on the survivor's own ancestor
				// path would create a cycle (F50 P0-11 follow-up). Exclude the survivor's
				// whole ancestor chain; at most one of those ids is ever a direct child
				// of the loser, so this is a strict superset of the excludeSelf-only
				// exclusion and a no-op when the survivor isn't the loser's descendant.
				ancestorIDs, err := selfRefAncestorIDs(ctx, tx, mv.table, mv.fk, canonicalID)
				if err != nil {
					return nil, err
				}
				excludeIDs = append(excludeIDs, ancestorIDs...)
			}
			stmt += ` AND id NOT IN (` + placeholders(len(excludeIDs)) + `)`
			args = append(args, toAnySlice(excludeIDs)...)
		}
		steps = append(steps, identityStep{"move " + mv.table, stmt, args})
	}
	if entityType == model.EntityTag {
		// Either tag taken off a video keeps the survivor off it, unless it is the video's own.
		steps = append(steps, identityStep{"own tags stay on", dropOwnTagRemovals + ` AND tag_id = ?`, []any{canonicalID}})
	}
	steps = append(steps, []identityStep{
		// 1c. Provider identity follows the survivor (ADR-054/055, one table for every
		//     kind since ADR-096 D2) so a re-enrich / rescan still id-matches there; OR
		//     IGNORE leaves an id the survivor already owns, and the loser's leftover is
		//     cleared by the *_ad_external_ids trigger on delete.
		{"repoint external ids", `UPDATE OR IGNORE entity_external_ids SET entity_id = ? WHERE entity_type = ? AND entity_id = ?`, []any{canonicalID, entityType, mergedID}},
		// 2. Preserve a prior merge chain: re-point merged's aliases, drop collisions.
		{"repoint aliases", `UPDATE OR IGNORE entity_aliases SET entity_id = ? WHERE entity_type = ? AND entity_id = ?`, []any{canonicalID, entityType, mergedID}},
		{"drop collided aliases", `DELETE FROM entity_aliases WHERE entity_type = ? AND entity_id = ?`, []any{entityType, mergedID}},
		// 3. The merged entity's name becomes an alias of the survivor (load-bearing —
		//    routes the old name to the survivor on re-derivation / re-scan).
		{"name → alias", `INSERT OR IGNORE INTO entity_aliases (entity_type, entity_id, alias) VALUES (?, ?, ?)`, []any{entityType, canonicalID, mergedName}},
		// 4. The merged entity's enrichment from each provider the survivor has none from
		//    follows it (HOLODEX-607); where both hold one provider's data the survivor's
		//    wins whole, so two provider records never mix field by field. A provider the
		//    survivor dismissed (no candidate matched, F47) counts as the survivor's own
		//    verdict for it. The IN lists are non-correlated subqueries, evaluated once
		//    before any row moves.
		{"carry enrichment", `UPDATE entity_enrichment SET entity_id = ? WHERE entity_type = ? AND entity_id = ?
			AND provider NOT IN (SELECT provider FROM entity_enrichment WHERE entity_type = ? AND entity_id = ?)
			AND provider NOT IN (SELECT provider FROM enrichment_dismissals WHERE entity_type = ? AND entity_id = ?)`,
			[]any{canonicalID, entityType, mergedID, entityType, canonicalID, entityType, canonicalID}},
		//    Then drop what is left of its enrichment, and its decisions / curation (the
		//    survivor keeps its own — F37 RD5; no-op for tags, which have none).
		{"drop enrichment", `DELETE FROM entity_enrichment WHERE entity_type = ? AND entity_id = ?`, []any{entityType, mergedID}},
		{"drop decisions", `DELETE FROM field_source_decisions WHERE entity_type = ? AND entity_id = ?`, []any{entityType, mergedID}},
		{"drop curation", `DELETE FROM metadata_curation WHERE entity_type = ? AND entity_id = ?`, []any{entityType, mergedID}},
		// 5. Remove the now-empty duplicate (FK cascade + the *_ad_aliases / FTS
		//    triggers clean up its junction / image / external-id / alias / FTS rows).
		{"delete entity", `DELETE FROM ` + cfg.table + ` WHERE id = ?`, []any{mergedID}},
		// 6. Tidy a degenerate self-alias (the survivor's own name routed in via step 2
		//    of a prior merge, or a name→alias collision).
		{"drop self-alias", `DELETE FROM entity_aliases WHERE entity_type = ? AND entity_id = ? AND alias = ?`, []any{entityType, canonicalID, canonicalName}},
	}...)

	// A person's photos fill the survivor's empty slots and gallery before the loser's
	// delete cascades the rest away (HOLODEX-607). The gallery cap and photo dedup make
	// this more than an idMove.
	if entityType == model.EnrichEntityPerson {
		if err := carryMergedPersonImages(ctx, tx, canonicalID, mergedID, r.GalleryCapValue()); err != nil {
			return nil, err
		}
	}
	for _, step := range steps {
		if _, err := tx.ExecContext(ctx, step.sql, step.args...); err != nil {
			return nil, fmt.Errorf("merge (%s): %w", step.desc, err)
		}
	}
	if err := restoreMergedLinks(ctx, tx, entityType, canonicalID); err != nil {
		return nil, err
	}
	// The merge resolves any review-queue pair touching the loser (F43 S5) — drop it so
	// a merged-away duplicate leaves no stale row (covers person/studio/tag).
	if err := dropReviewPairsFor(ctx, tx, entityType, mergedID); err != nil {
		return nil, err
	}
	// Check the merged-away name (now an alias of the survivor, step 3 above) against
	// the fleet immediately, rather than leaving it for the next boot-time
	// SeedIdentityReviewQueue pass — real-time near-miss flagging, the fast-follow to
	// the staleness/match-kind fix.
	if err := flagNearMissForName(ctx, tx, entityType, canonicalID, mergedName); err != nil {
		return nil, err
	}
	// Smart playlists naming the loser follow it to the survivor (ADR-121 D5) — in this
	// transaction, so no read can see the entity gone and the query still naming it.
	if err := rewriteSmartPlaylistRefs(ctx, tx, entityType, canonicalID, mergedID); err != nil {
		return nil, err
	}
	// Show as (MergeEntitiesShowingMerged): the merged name is now one of the survivor's
	// own aliases and its holder is gone, so for a single-column name key (studio) the
	// rename cannot collide. A film's composite key could, which is why the API offers
	// Show as for studios only; any collision here still rolls the merge back.
	if showMerged {
		if _, err := renameEntityTx(ctx, tx, entityType, cfg.table, canonicalID, mergedName); err != nil {
			return nil, fmt.Errorf("merge (show as): %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit merge: %w", err)
	}
	return affected, nil
}

// RenameEntity sets an entity's name and keeps the previous name as an alias in one
// transaction (F43, mirrors F37 RenamePerson), so search and scan/derivation routing
// still match the old spelling. The canonical *_fts UPDATE trigger and entity_aliases_ai
// keep both FTS mirrors correct. When newName's nameKey already belongs to another
// entity of this type (case/whitespace-folded, RD2) it returns that entity's id with
// ErrNameTaken and mutates nothing. Renaming to the current exact name is a no-op
// success; a pure-case self-rename ("Fox"→"fox") proceeds and keeps the old spelling as
// an alias. The caller validates/trims newName.
func (r *Repo) RenameEntity(ctx context.Context, entityType string, id int64, newName string) (conflictID int64, err error) {
	if newName == "" {
		return 0, errors.New("empty name")
	}
	if entityType == model.EntityTag {
		newName = tagNorm(newName)
	}
	table := canonicalTable(entityType)
	if table == "" {
		return 0, fmt.Errorf("rename: unknown entity type %q", entityType)
	}
	r.writeMu.Lock()
	defer r.writeMu.Unlock()

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback() //nolint:errcheck // no-op after Commit

	if cid, err := renameEntityTx(ctx, tx, entityType, table, id, newName); err != nil {
		return cid, err
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit rename: %w", err)
	}
	return 0, nil
}

// renameEntityTx is RenameEntity's body inside the caller's transaction (already under
// writeMu), so a merge can rename its survivor atomically (MergeEntitiesShowingMerged).
// newName is already normalized for the entity type.
func renameEntityTx(ctx context.Context, tx *sql.Tx, entityType, table string, id int64, newName string) (conflictID int64, err error) {
	var oldName string
	switch err := tx.QueryRowContext(ctx, `SELECT name FROM `+table+` WHERE id = ?`, id).Scan(&oldName); {
	case errors.Is(err, sql.ErrNoRows):
		return 0, ErrNotFound
	case err != nil:
		return 0, fmt.Errorf("rename: load %s: %w", entityType, err)
	}
	if oldName == newName {
		return 0, nil // no-op: nothing to rename, nothing to alias
	}
	// The film key is composite (ADR-096 D3): a rename only collides with a film of the
	// same title AND the same year — the year itself stays untouched here (RD5; it has
	// its own control, SetFilmYear).
	conflictSQL := `SELECT id FROM ` + table + ` WHERE ` + nameKeyExpr(entityType, "name") + ` = ` + nameKeyExpr(entityType, "?") + ` AND id <> ?`
	if entityType == model.EnrichEntityFilm {
		conflictSQL += ` AND year IS (SELECT year FROM films WHERE id = ?)`
	}
	conflictArgs := []any{newName, id}
	if entityType == model.EnrichEntityFilm {
		conflictArgs = append(conflictArgs, id)
	}
	var cid int64
	switch err := tx.QueryRowContext(ctx, conflictSQL, conflictArgs...).Scan(&cid); {
	case err == nil:
		return cid, ErrNameTaken
	case !errors.Is(err, sql.ErrNoRows):
		return 0, fmt.Errorf("rename: conflict check: %w", err)
	}

	for _, step := range []identityStep{
		// 1. The rename itself; the <table>_au trigger refreshes the canonical FTS.
		{"set name", `UPDATE ` + table + ` SET name = ? WHERE id = ?`, []any{newName, id}},
		// 2. Keep the old name reachable for search + routing (idempotent per the
		//    (entity_type, alias_key) key, matching AddEntityAlias).
		{"old name → alias", `INSERT OR IGNORE INTO entity_aliases (entity_type, entity_id, alias) VALUES (?, ?, ?)`, []any{entityType, id, oldName}},
		// 3. Tidy a degenerate self-alias — renaming to one of the entity's own aliases
		//    leaves that alias equal to the canonical name (exact-name comparison).
		{"drop self-alias", `DELETE FROM entity_aliases WHERE entity_type = ? AND entity_id = ? AND alias = ?`, []any{entityType, id, newName}},
	} {
		if _, err := tx.ExecContext(ctx, step.sql, step.args...); err != nil {
			return 0, fmt.Errorf("rename (%s): %w", step.desc, err)
		}
	}
	// 4. A tag's new multi-word name carries its dashed spelling too (F43 P0-12); the
	//    old name's aliases stay. A rename is the owner's act, so it re-adds a dashed
	//    alias they once removed — only the backfill honors that suppression.
	if entityType == model.EntityTag {
		if _, err := addDashedTagAliasTx(ctx, tx, id, newName); err != nil {
			return 0, fmt.Errorf("rename (dashed alias): %w", err)
		}
	}
	// Check both the new canonical name and the old name (now an alias, step 2 above)
	// against the fleet immediately — real-time near-miss flagging, the fast-follow to
	// the staleness/match-kind fix. Without this, a rename's new name sits unchecked
	// until the next boot-time SeedIdentityReviewQueue pass, same gap as a fresh
	// AddEntityAlias.
	if err := flagNearMissForName(ctx, tx, entityType, id, newName); err != nil {
		return 0, err
	}
	if err := flagNearMissForName(ctx, tx, entityType, id, oldName); err != nil {
		return 0, err
	}
	// A film renamed onto a title another film already holds under a different year
	// is legal (composite key) but never silent: queue the pair (RD4), as create does.
	if entityType == model.EnrichEntityFilm {
		if err := queueFilmSameTitle(ctx, tx, id, newName); err != nil {
			return 0, err
		}
	}
	return 0, nil
}

// entityImageTables names each entity type's image table and its entity column, for
// EntityImageIDs. Tags are absent: a tag merge settles its one image itself.
var entityImageTables = map[string]struct{ table, fk string }{
	model.EnrichEntityPerson: {"person_images", "person_id"},
	model.EnrichEntityStudio: {"studio_images", "studio_id"},
	model.EnrichEntityFilm:   {"film_images", "film_id"},
}

// EntityImageIDs returns the ids of every image row an entity holds. After a merge the
// api layer uses it to find the image files the merge carried over (HOLODEX-607): their
// rows now name the survivor while their files still sit under the merged id.
func (r *Repo) EntityImageIDs(ctx context.Context, entityType string, id int64) ([]int64, error) {
	t, ok := entityImageTables[entityType]
	if !ok {
		return nil, fmt.Errorf("image ids: unknown entity type %q", entityType)
	}
	rows, err := r.db.QueryContext(ctx, `SELECT id FROM `+t.table+` WHERE `+t.fk+` = ?`, id)
	if err != nil {
		return nil, fmt.Errorf("image ids: %w", err)
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var imageID int64
		if err := rows.Scan(&imageID); err != nil {
			return nil, err
		}
		ids = append(ids, imageID)
	}
	return ids, rows.Err()
}

func mergeEntityLookupErr(entityType string, err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return fmt.Errorf("merge: load %s: %w", entityType, err)
}

// selfRefAncestorIDs walks up a self-referential FK (table.fk -> table.id) from id,
// returning every ancestor id (excluding id itself). table and fk are trusted
// internal literals (an idMove entry), never user input. Used by mergeEntities
// (F50 P0-11) to find which of a merged-away entity's direct children lies on the
// survivor's own ancestor path, so repointing it wouldn't create a cycle.
func selfRefAncestorIDs(ctx context.Context, tx *sql.Tx, table, fk string, id int64) ([]int64, error) {
	rows, err := tx.QueryContext(ctx, `
		WITH RECURSIVE ancestors(id) AS (
			SELECT `+fk+` FROM `+table+` WHERE id = ?
			UNION ALL
			SELECT t.`+fk+` FROM `+table+` t JOIN ancestors a ON t.id = a.id
			WHERE t.`+fk+` IS NOT NULL
		)
		SELECT id FROM ancestors WHERE id IS NOT NULL`, id)
	if err != nil {
		return nil, fmt.Errorf("self-ref ancestor ids: %w", err)
	}
	defer rows.Close()
	var out []int64
	for rows.Next() {
		var aid int64
		if err := rows.Scan(&aid); err != nil {
			return nil, err
		}
		out = append(out, aid)
	}
	return out, rows.Err()
}

// AddKeepSeparate records that two entities of one type are deliberately distinct
// (RD5): the durable negative of an alias, consulted by the near-miss detector and the
// duplicates queue so a kept-separate pair is never re-proposed. Idempotent; ids are
// ordered (id_lo/id_hi) so a pair is stored once regardless of argument order.
func (r *Repo) AddKeepSeparate(ctx context.Context, entityType string, idA, idB int64) error {
	lo, hi := orderPair(idA, idB)
	if lo == hi {
		return errors.New("cannot keep an entity separate from itself")
	}
	r.writeMu.Lock()
	defer r.writeMu.Unlock()
	if _, err := r.db.ExecContext(ctx,
		`INSERT OR IGNORE INTO entity_keep_separate (entity_type, id_lo, id_hi) VALUES (?, ?, ?)`,
		entityType, lo, hi); err != nil {
		return fmt.Errorf("keep separate: %w", err)
	}
	return nil
}

// IsKeptSeparate reports whether the pair has been marked deliberately distinct (RD5).
func (r *Repo) IsKeptSeparate(ctx context.Context, entityType string, idA, idB int64) (bool, error) {
	lo, hi := orderPair(idA, idB)
	var x int
	err := r.db.QueryRowContext(ctx,
		`SELECT 1 FROM entity_keep_separate WHERE entity_type = ? AND id_lo = ? AND id_hi = ?`,
		entityType, lo, hi).Scan(&x)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("is kept separate: %w", err)
	}
	return true, nil
}

// orderPair returns the two ids as (min, max) so a keep-separate pair is stored and
// looked up under one canonical ordering.
func orderPair(a, b int64) (int64, int64) {
	if a <= b {
		return a, b
	}
	return b, a
}
