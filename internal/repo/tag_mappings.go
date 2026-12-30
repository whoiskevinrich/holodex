package repo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"

	"holodex/internal/model"
)

// Tags from provider values (F100, HOLODEX-707; entity-relationships.md "Mapped tags keep
// their reasons in a ledger beside the tag links" and "Mapped tags settle where a value can
// move"). person_mapped_tags holds why a mapping tags a person, person_tags stays the one
// answer to "is this tag on them", and settling makes both follow the values shown.

// The two values of person_tags.source: the owner's own tag, and one only mappings want.
const (
	personTagManual  = "manual"
	personTagMapping = "mapping"
)

// PersonValuesFunc resolves the values people's pages show, for people the person index
// can't answer for. It runs under writeMu, so it must only read.
type PersonValuesFunc func(ctx context.Context, ids []int64) (map[int64][]ResolvedValue, error)

// SetPersonValues wires the resolver settling reads. Called once, before serving.
func (r *Repo) SetPersonValues(fn PersonValuesFunc) { r.personValues = fn }

// TagMappingCounts is what saving a mapping would do (P0-2). ToTag is Matches less Already
// less Removed; when the match is mapped to another tag, those are the people who would move.
type TagMappingCounts struct {
	Matches      int
	Already      int
	MoreSpecific int
	Removed      int
	ToTag        int
	SavedToFiles bool
	NearMiss     *model.EntityRef
}

// TagMappingLoss is what deleting a mapping would do (P0-3). KeepManual means the owner
// added the tag to everyone who keeps it.
type TagMappingLoss struct {
	Lose, Keep int
	KeepManual bool
}

// TagMappings lists every mapping with how many people it tags, in no particular order.
func (r *Repo) TagMappings(ctx context.Context) ([]TagMapping, error) {
	return tagMappings(ctx, r.db)
}

func tagMappings(ctx context.Context, q carryQuerier) ([]TagMapping, error) {
	rows, err := q.QueryContext(ctx, `
		SELECT m.id, m.field_key, m.match_kind, m.norm_value, m.value, m.tag_id, t.name,
		       EXISTS (SELECT 1 FROM denied_tags d WHERE d.term_key = `+nameKeyExpr(model.EntityTag, "t.name")+`),
		       (SELECT COUNT(*) FROM person_mapped_tags pm
		          JOIN person_tags pt ON pt.person_id = pm.person_id AND pt.tag_id = pm.tag_id
		         WHERE pm.mapping_id = m.id AND pm.tag_id = m.tag_id)
		  FROM tag_mappings m JOIN tags t ON t.id = m.tag_id`)
	if err != nil {
		return nil, fmt.Errorf("tag mappings: %w", err)
	}
	defer rows.Close()
	var out []TagMapping
	for rows.Next() {
		var m TagMapping
		if err := rows.Scan(&m.ID, &m.FieldKey, &m.MatchKind, &m.norm, &m.Value, &m.TagID, &m.TagName, &m.Blocked, &m.Tagged); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// CountTagMappings is how many mappings point at a tag.
func (r *Repo) CountTagMappings(ctx context.Context, tagID int64) (int, error) {
	var n int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM tag_mappings WHERE tag_id = ?`, tagID).Scan(&n); err != nil {
		return 0, fmt.Errorf("count tag mappings: %w", err)
	}
	return n, nil
}

// TagReasons is why a mapped tag is on a person: the matches of the mappings that give it,
// and whether the owner added it too.
type TagReasons struct {
	Matches []TagMatch
	Manual  bool
}

// MappedTagReasons returns the reasons for each tag of a person's that a mapping gives.
func (r *Repo) MappedTagReasons(ctx context.Context, personID int64) (map[int64]TagReasons, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT pm.tag_id, pt.source = '`+personTagManual+`', m.field_key, m.match_kind, m.value
		  FROM person_mapped_tags pm JOIN tag_mappings m ON m.id = pm.mapping_id
		  JOIN person_tags pt ON pt.person_id = pm.person_id AND pt.tag_id = pm.tag_id
		 WHERE pm.person_id = ?
		 ORDER BY m.field_key, m.norm_value, m.match_kind`, personID)
	if err != nil {
		return nil, fmt.Errorf("mapped tag reasons: %w", err)
	}
	defer rows.Close()
	out := map[int64]TagReasons{}
	for rows.Next() {
		var tagID int64
		var manual bool
		var m TagMatch
		if err := rows.Scan(&tagID, &manual, &m.FieldKey, &m.MatchKind, &m.Value); err != nil {
			return nil, err
		}
		out[tagID] = TagReasons{Matches: append(out[tagID].Matches, m), Manual: manual}
	}
	return out, rows.Err()
}

// PreviewTagMapping counts what saving a mapping would do. It runs the save's own steps and
// rolls them back, so the two can't disagree; nothing is written and no tag is created.
func (r *Repo) PreviewTagMapping(ctx context.Context, match TagMatch, tagName string) (TagMappingCounts, error) {
	_, _, counts, err := r.saveTagMapping(ctx, match, tagName, false, true)
	if err != nil {
		return counts, err
	}
	name := tagNorm(tagName)
	if _, known, err := r.LookupEntityIDByName(ctx, model.EntityTag, name); err != nil || known {
		return counts, err
	}
	counts.NearMiss, err = r.NearMiss(ctx, model.EntityTag, 0, name)
	return counts, err
}

// SaveTagMapping makes a mapping, or points the one with that match at another tag. With
// wait, current matches keep what they have until they are next refreshed; otherwise they
// get the tag now. Returns the mapping and how many people gained the tag. Tag names are
// refused as AttachTagToPerson refuses them.
func (r *Repo) SaveTagMapping(ctx context.Context, match TagMatch, tagName string, wait bool) (TagMapping, int, error) {
	m, tagged, _, err := r.saveTagMapping(ctx, match, tagName, wait, false)
	return m, tagged, err
}

func (r *Repo) saveTagMapping(ctx context.Context, match TagMatch, tagName string, wait, dry bool) (saved TagMapping, tagged int, counts TagMappingCounts, err error) {
	r.writeMu.Lock()
	defer r.writeMu.Unlock()

	fields := []string{match.FieldKey}
	values, err := r.shownValuesLocked(ctx, fields)
	if err != nil {
		return saved, 0, counts, err
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return saved, 0, counts, err
	}
	defer tx.Rollback() //nolint:errcheck // no-op after Commit

	tagID, name, err := resolveOrCreateTagName(ctx, tx, tagName)
	if err != nil {
		return saved, 0, counts, err
	}
	// The name may be an alias of a tag that is itself denied: that mapping could tag nobody.
	if denied, err := isTagDenied(ctx, tx, name); err != nil {
		return saved, 0, counts, err
	} else if denied {
		return saved, 0, counts, ErrTagDenied
	}
	var id int64
	if err := tx.QueryRowContext(ctx, `
		INSERT INTO tag_mappings (field_key, match_kind, norm_value, value, tag_id) VALUES (?, ?, ?, ?, ?)
		ON CONFLICT (field_key, match_kind, norm_value) DO UPDATE SET value = excluded.value, tag_id = excluded.tag_id
		RETURNING id`,
		match.FieldKey, match.MatchKind, normMatch(match.MatchKind, match.Value), match.Value, tagID).Scan(&id); err != nil {
		return saved, 0, counts, fmt.Errorf("save tag mapping: %w", err)
	}
	matcher, err := loadTagMatcher(ctx, tx)
	if err != nil {
		return saved, 0, counts, err
	}

	before, err := peopleWithTag(ctx, tx, "person_tags", tagID)
	if err != nil {
		return saved, 0, counts, err
	}
	removed, err := peopleWithTag(ctx, tx, "person_tag_removals", tagID)
	if err != nil {
		return saved, 0, counts, err
	}
	// A closer mapping that still waits for someone hasn't taken them yet: this one has a
	// ledger row there, and goes on applying.
	holds, err := queryIDs(ctx, tx, `SELECT person_id FROM person_mapped_tags WHERE mapping_id = ?`, id)
	if err != nil {
		return saved, 0, counts, err
	}
	var matches []int64
	for person, vals := range values {
		applies, fits := false, false
		for _, v := range vals {
			for i, tm := range matcher.fits(v.FieldKey, v.Value) {
				if tm.ID == id {
					fits = true
					applies = applies || i == 0 || slices.Contains(holds, person)
				}
			}
		}
		switch {
		case applies:
			matches = append(matches, person)
			if before[person] {
				counts.Already++
			} else if removed[person] {
				counts.Removed++
			}
		case fits:
			counts.MoreSpecific++
		}
	}
	counts.Matches = len(matches)
	counts.ToTag = counts.Matches - counts.Already - counts.Removed
	if err := tx.QueryRowContext(ctx, `SELECT writeback_from_people = 1 FROM tags WHERE id = ?`, tagID).Scan(&counts.SavedToFiles); err != nil {
		return saved, 0, counts, fmt.Errorf("save tag mapping: actor switch: %w", err)
	}
	if dry {
		return saved, 0, counts, nil
	}

	scope := settleScope{fields: fields}
	if wait {
		scope.hold = id
	} else {
		scope.endWait = func(m *TagMapping) bool { return m.ID == id }
	}
	if err := settleMappedTags(ctx, tx, matcher, matches, values, scope); err != nil {
		return saved, 0, counts, err
	}
	after, err := peopleWithTag(ctx, tx, "person_tags", tagID)
	if err != nil {
		return saved, 0, counts, err
	}
	for person := range after {
		if !before[person] {
			tagged++
		}
	}
	all, err := tagMappings(ctx, tx)
	if err != nil {
		return saved, 0, counts, err
	}
	saved = all[slices.IndexFunc(all, func(m TagMapping) bool { return m.ID == id })]
	if err := tx.Commit(); err != nil {
		return saved, 0, counts, fmt.Errorf("commit tag mapping: %w", err)
	}
	return saved, tagged, counts, nil
}

// PreviewDeleteTagMapping counts what deleting a mapping would do: the delete itself,
// rolled back.
func (r *Repo) PreviewDeleteTagMapping(ctx context.Context, id int64) (TagMappingLoss, error) {
	return r.deleteTagMapping(ctx, id, true)
}

// DeleteTagMapping deletes a mapping and the tags only it gave. A less specific mapping
// takes over at once. ErrNotFound when it's gone.
func (r *Repo) DeleteTagMapping(ctx context.Context, id int64) (TagMappingLoss, error) {
	return r.deleteTagMapping(ctx, id, false)
}

func (r *Repo) deleteTagMapping(ctx context.Context, id int64, dry bool) (loss TagMappingLoss, err error) {
	r.writeMu.Lock()
	defer r.writeMu.Unlock()

	var field string
	switch err := r.db.QueryRowContext(ctx, `SELECT field_key FROM tag_mappings WHERE id = ?`, id).Scan(&field); {
	case errors.Is(err, sql.ErrNoRows):
		return loss, ErrNotFound
	case err != nil:
		return loss, fmt.Errorf("delete tag mapping: %w", err)
	}
	values, err := r.shownValuesLocked(ctx, []string{field})
	if err != nil {
		return loss, err
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return loss, err
	}
	defer tx.Rollback() //nolint:errcheck // no-op after Commit

	people, err := queryIDs(ctx, tx, `SELECT person_id FROM person_mapped_tags WHERE mapping_id = ?`, id)
	if err != nil {
		return loss, err
	}
	// Who has the tag this mapping gives them, by tag: a waiting match has its old one.
	had := map[int64][]int64{}
	rows, err := tx.QueryContext(ctx, `
		SELECT pm.tag_id, pm.person_id FROM person_mapped_tags pm
		  JOIN person_tags pt ON pt.person_id = pm.person_id AND pt.tag_id = pm.tag_id
		 WHERE pm.mapping_id = ?`, id)
	if err != nil {
		return loss, fmt.Errorf("delete tag mapping: tagged people: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var tagID, person int64
		if err := rows.Scan(&tagID, &person); err != nil {
			return loss, err
		}
		had[tagID] = append(had[tagID], person)
	}
	if err := rows.Err(); err != nil {
		return loss, err
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM tag_mappings WHERE id = ?`, id); err != nil {
		return loss, fmt.Errorf("delete tag mapping: %w", err)
	}
	matcher, err := loadTagMatcher(ctx, tx)
	if err != nil {
		return loss, err
	}
	if err := settleMappedTags(ctx, tx, matcher, people, values, settleScope{fields: []string{field}}); err != nil {
		return loss, err
	}

	loss.KeepManual = true
	for tagID, had := range had {
		keep, err := peopleWithTag(ctx, tx, "person_tags", tagID)
		if err != nil {
			return loss, err
		}
		manual, err := peopleWithTag(ctx, tx, "person_tags", tagID, personTagManual)
		if err != nil {
			return loss, err
		}
		for _, person := range had {
			if !keep[person] {
				loss.Lose++
				continue
			}
			loss.Keep++
			loss.KeepManual = loss.KeepManual && manual[person]
		}
	}
	if dry {
		return loss, nil
	}
	if err := tx.Commit(); err != nil {
		return loss, fmt.Errorf("commit delete tag mapping: %w", err)
	}
	return loss, nil
}

// SettlePerson makes one person's mapped tags follow the values their page shows now.
// endWait picks the mappings whose waiting match this counts as a refresh for; nil ends none.
func (r *Repo) SettlePerson(ctx context.Context, personID int64, endWait func(TagMatch) bool) error {
	r.writeMu.Lock()
	defer r.writeMu.Unlock()

	var any bool
	if err := r.db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM tag_mappings)`).Scan(&any); err != nil {
		return fmt.Errorf("settle person: %w", err)
	}
	if !any {
		return nil
	}
	ids := []int64{personID}
	values, err := r.resolvePersonValues(ctx, ids)
	if err != nil {
		return err
	}
	scope := settleScope{}
	if endWait != nil {
		scope.endWait = func(m *TagMapping) bool { return endWait(m.TagMatch) }
	}
	return r.settleTx(ctx, ids, values, scope)
}

// SettleTag gives a tag's mappings the matches they skipped while it was denied. It ends no
// wait. For after the denial is lifted, or a rename or merge led to a name that isn't denied.
func (r *Repo) SettleTag(ctx context.Context, tagID int64) error {
	r.writeMu.Lock()
	defer r.writeMu.Unlock()

	fields, err := r.mappedFieldsOfTag(ctx, tagID)
	if err != nil || len(fields) == 0 {
		return err
	}
	mappings, err := tagMappings(ctx, r.db)
	if err != nil {
		return err
	}
	scope := settleScope{fields: fields}
	values, err := r.shownValuesLocked(ctx, scope.fields)
	if err != nil {
		return err
	}
	matcher := NewTagMatcher(mappings)
	var ids []int64
	for person, vals := range values {
		if slices.ContainsFunc(vals, func(v ResolvedValue) bool {
			m := matcher.InForce(v.FieldKey, v.Value)
			return m != nil && m.TagID == tagID
		}) {
			ids = append(ids, person)
		}
	}
	return r.settleTx(ctx, ids, values, scope)
}

// mappedFieldsOfTag lists the fields that a tag's mappings match.
func (r *Repo) mappedFieldsOfTag(ctx context.Context, tagID int64) ([]string, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT DISTINCT field_key FROM tag_mappings WHERE tag_id = ?`, tagID)
	if err != nil {
		return nil, fmt.Errorf("mapped fields: %w", err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var f string
		if err := rows.Scan(&f); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

// settleScored is the drain's backstop: it settles the people just scored, from the values
// it resolved. It never ends a wait, since a boot or reload drain covers the whole library.
// Someone the drain has no row for, with no watchable video, stays as they are.
func settleScored(ctx context.Context, tx *sql.Tx, rows []CompletenessRow) error {
	matcher, err := loadTagMatcher(ctx, tx)
	if err != nil || len(matcher.byKey) == 0 {
		return err
	}
	ids := make([]int64, len(rows))
	values := make(map[int64][]ResolvedValue, len(rows))
	for i, row := range rows {
		ids[i] = row.EntityID
		values[row.EntityID] = row.Values
	}
	return settleMappedTags(ctx, tx, matcher, ids, values, settleScope{})
}

// restoreMergedLinks restores the links of everyone a merge touched: the surviving person,
// or everyone with the surviving tag.
func restoreMergedLinks(ctx context.Context, tx *sql.Tx, entityType string, survivor int64) error {
	switch entityType {
	case model.EnrichEntityPerson:
		return restoreMappedLinks(ctx, tx, []int64{survivor})
	case model.EntityTag:
		ids, err := queryIDs(ctx, tx, `
			SELECT person_id FROM person_mapped_tags WHERE tag_id = ?1
			UNION SELECT person_id FROM person_tag_removals WHERE tag_id = ?1
			UNION SELECT person_id FROM person_tags WHERE tag_id = ?1 AND source = 'mapping'`, survivor)
		if err != nil {
			return err
		}
		for chunk := range slices.Chunk(ids, drainChunk) {
			if err := restoreMappedLinks(ctx, tx, chunk); err != nil {
				return err
			}
		}
	}
	return nil
}

// settleTx is settleMappedTags in a transaction of its own. Caller holds writeMu.
func (r *Repo) settleTx(ctx context.Context, ids []int64, values map[int64][]ResolvedValue, scope settleScope) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck // no-op after Commit
	matcher, err := loadTagMatcher(ctx, tx)
	if err != nil {
		return err
	}
	if err := settleMappedTags(ctx, tx, matcher, ids, values, scope); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit settle: %w", err)
	}
	return nil
}

func loadTagMatcher(ctx context.Context, tx *sql.Tx) (*TagMatcher, error) {
	mappings, err := tagMappings(ctx, tx)
	if err != nil {
		return nil, err
	}
	return NewTagMatcher(mappings), nil
}

// settleScope narrows one settle.
type settleScope struct {
	// fields are the fields values covers; ledger rows of any other are left alone. nil is all.
	fields []string
	// endWait reports whether a waiting match of m gets its tag now. nil ends no wait.
	endWait func(m *TagMapping) bool
	// hold is a mapping whose new matches wait instead of getting the tag; 0 is none.
	hold int64
}

// settleMappedTags is the one settle: it rewrites the ledger rows of ids to fit values and
// then restores their links. A person absent from values shows none. Caller holds writeMu.
func settleMappedTags(ctx context.Context, tx *sql.Tx, matcher *TagMatcher, ids []int64, values map[int64][]ResolvedValue, scope settleScope) error {
	for chunk := range slices.Chunk(ids, drainChunk) {
		ledger, err := ledgerRows(ctx, tx, chunk, scope.fields)
		if err != nil {
			return err
		}
		for _, person := range chunk {
			have := ledger[person]
			want := wantedRows(matcher, values[person], have, scope)
			for mapping := range have {
				if _, ok := want[mapping]; ok {
					continue
				}
				if _, err := tx.ExecContext(ctx, `DELETE FROM person_mapped_tags WHERE person_id = ? AND mapping_id = ?`, person, mapping); err != nil {
					return fmt.Errorf("settle: drop match: %w", err)
				}
			}
			for mapping, tag := range want {
				if old, ok := have[mapping]; ok && old == tag {
					continue
				}
				if _, err := tx.ExecContext(ctx, `
					INSERT INTO person_mapped_tags (person_id, mapping_id, tag_id) VALUES (?, ?, ?)
					ON CONFLICT (person_id, mapping_id) DO UPDATE SET tag_id = excluded.tag_id`, person, mapping, tag); err != nil {
					return fmt.Errorf("settle: record match: %w", err)
				}
			}
		}
		if err := restoreMappedLinks(ctx, tx, chunk); err != nil {
			return err
		}
	}
	return nil
}

// wantedRows works out one person's ledger rows, mapping id to the tag it gives. Per value
// only the most specific mapping applies. While that one waits, the mappings it outranks
// keep the rows they have, down to the one that applied before. A denied tag ends no wait
// and gets no new row.
func wantedRows(matcher *TagMatcher, values []ResolvedValue, have map[int64]sql.NullInt64, scope settleScope) map[int64]sql.NullInt64 {
	want := map[int64]sql.NullInt64{}
	endWait := func(m *TagMapping) bool { return !m.Blocked && scope.endWait != nil && scope.endWait(m) }
	for _, v := range values {
		for i, m := range matcher.fits(v.FieldKey, v.Value) {
			tag, has := have[m.ID]
			if i == 0 && !has && m.ID == scope.hold {
				has = true // a new match that waits, with nothing yet
			}
			waiting := has && (!tag.Valid || tag.Int64 != m.TagID)
			if waiting && endWait(m) {
				waiting = false
			}
			if !waiting {
				tag = sql.NullInt64{Int64: m.TagID, Valid: true}
			}
			if i == 0 {
				if has || !m.Blocked {
					want[m.ID] = tag
				}
				if !waiting {
					break
				}
				continue
			}
			if !has {
				continue
			}
			if _, set := want[m.ID]; !set {
				want[m.ID] = tag
			}
			if !waiting {
				break
			}
		}
	}
	return want
}

// ledgerRows reads people's ledger rows, person to mapping to tag, for fields (nil: all).
func ledgerRows(ctx context.Context, tx *sql.Tx, ids []int64, fields []string) (map[int64]map[int64]sql.NullInt64, error) {
	q := `SELECT pm.person_id, pm.mapping_id, pm.tag_id FROM person_mapped_tags pm
		JOIN tag_mappings m ON m.id = pm.mapping_id WHERE pm.person_id IN (` + placeholders(len(ids)) + `)`
	args := toAnySlice(ids)
	if fields != nil {
		q += ` AND m.field_key IN (` + placeholders(len(fields)) + `)`
		args = append(args, toAnySlice(fields)...)
	}
	rows, err := tx.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("mapped tag ledger: %w", err)
	}
	defer rows.Close()
	out := map[int64]map[int64]sql.NullInt64{}
	for rows.Next() {
		var person, mapping int64
		var tag sql.NullInt64
		if err := rows.Scan(&person, &mapping, &tag); err != nil {
			return nil, err
		}
		if out[person] == nil {
			out[person] = map[int64]sql.NullInt64{}
		}
		out[person][mapping] = tag
	}
	return out, rows.Err()
}

// restoreMappedLinks makes people's links follow the ledger, at the end of every
// transaction that touches a link, a removal or the ledger: a tag the owner has on a person
// is no longer removed, a mapping link nothing wants goes, and a ledger tag with neither a
// link nor a removal gets one. At most drainChunk ids.
func restoreMappedLinks(ctx context.Context, tx *sql.Tx, ids []int64) error {
	in := ` IN (` + placeholders(len(ids)) + `)`
	for _, step := range []identityStep{
		{desc: "lift removals", sql: `
			DELETE FROM person_tag_removals WHERE person_id` + in + ` AND EXISTS (
				SELECT 1 FROM person_tags pt WHERE pt.person_id = person_tag_removals.person_id
				   AND pt.tag_id = person_tag_removals.tag_id AND pt.source = '` + personTagManual + `')`},
		{desc: "drop links", sql: `
			DELETE FROM person_tags WHERE person_id` + in + ` AND source = '` + personTagMapping + `' AND (
				NOT EXISTS (SELECT 1 FROM person_mapped_tags pm
				             WHERE pm.person_id = person_tags.person_id AND pm.tag_id = person_tags.tag_id)
				OR EXISTS (SELECT 1 FROM person_tag_removals x
				            WHERE x.person_id = person_tags.person_id AND x.tag_id = person_tags.tag_id))`},
		{desc: "add links", sql: `
			INSERT INTO person_tags (person_id, tag_id, source)
			SELECT DISTINCT pm.person_id, pm.tag_id, '` + personTagMapping + `' FROM person_mapped_tags pm
			 WHERE pm.person_id` + in + ` AND pm.tag_id IS NOT NULL
			   AND NOT EXISTS (SELECT 1 FROM person_tags pt WHERE pt.person_id = pm.person_id AND pt.tag_id = pm.tag_id)
			   AND NOT EXISTS (SELECT 1 FROM person_tag_removals x WHERE x.person_id = pm.person_id AND x.tag_id = pm.tag_id)`},
	} {
		if _, err := tx.ExecContext(ctx, step.sql, toAnySlice(ids)...); err != nil {
			return fmt.Errorf("restore mapped tags (%s): %w", step.desc, err)
		}
	}
	return nil
}

// shownValuesLocked returns everyone's shown values of fields: from the person index, and
// resolved directly for those the index can't answer for, who have no watchable video or
// are waiting for the drain. Callers drain first, so few are. Caller holds writeMu.
func (r *Repo) shownValuesLocked(ctx context.Context, fields []string) (map[int64][]ResolvedValue, error) {
	const (
		dirty    = `EXISTS (SELECT 1 FROM completeness_dirty d WHERE d.entity_type = 'person' AND d.entity_id = `
		credited = `EXISTS (SELECT 1 FROM video_people vp JOIN videos v ON v.id = vp.video_id
			WHERE v.active = 1 AND v.deleted_at IS NULL AND vp.person_id = `
	)
	// A person with none of these has only a name, which can't be mapped.
	direct, err := queryIDs(ctx, r.db, `
		SELECT p.id FROM people p
		 WHERE (`+dirty+`p.id) OR NOT `+credited+`p.id))
		   AND (EXISTS (SELECT 1 FROM entity_enrichment e WHERE e.entity_type = 'person' AND e.entity_id = p.id)
		     OR EXISTS (SELECT 1 FROM field_source_decisions s WHERE s.entity_type = 'person' AND s.entity_id = p.id)
		     OR EXISTS (SELECT 1 FROM metadata_curation c WHERE c.entity_type = 'person' AND c.entity_id = p.id))`)
	if err != nil {
		return nil, err
	}
	out := map[int64][]ResolvedValue{}
	for chunk := range slices.Chunk(direct, drainChunk) {
		resolved, err := r.resolvePersonValues(ctx, chunk)
		if err != nil {
			return nil, err
		}
		for person, vals := range resolved {
			for _, v := range vals {
				if slices.Contains(fields, v.FieldKey) {
					out[person] = append(out[person], v)
				}
			}
		}
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT rv.person_id, rv.field_key, rv.norm_value, rv.value FROM person_resolved_values rv
		 WHERE rv.field_key IN (`+placeholders(len(fields))+`)
		   AND NOT `+dirty+`rv.person_id) AND `+credited+`rv.person_id)`, toAnySlice(fields)...)
	if err != nil {
		return nil, fmt.Errorf("shown values: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var person int64
		var v ResolvedValue
		if err := rows.Scan(&person, &v.FieldKey, &v.Norm, &v.Value); err != nil {
			return nil, err
		}
		out[person] = append(out[person], v)
	}
	return out, rows.Err()
}

func (r *Repo) resolvePersonValues(ctx context.Context, ids []int64) (map[int64][]ResolvedValue, error) {
	if r.personValues == nil {
		return nil, errors.New("person values: no resolver is wired")
	}
	values, err := r.personValues(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("person values: %w", err)
	}
	return values, nil
}

// peopleWithTag is the set of people table (person_tags or person_tag_removals) links to a
// tag, optionally only those with a given source.
func peopleWithTag(ctx context.Context, tx *sql.Tx, table string, tagID int64, source ...string) (map[int64]bool, error) {
	q, args := `SELECT person_id FROM `+table+` WHERE tag_id = ?`, []any{tagID}
	if len(source) > 0 {
		q, args = q+` AND source = ?`, append(args, source[0])
	}
	ids, err := queryIDs(ctx, tx, q, args...)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]bool, len(ids))
	for _, id := range ids {
		out[id] = true
	}
	return out, nil
}

func queryIDs(ctx context.Context, q carryQuerier, query string, args ...any) ([]int64, error) {
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query ids: %w", err)
	}
	defer rows.Close()
	var out []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}
