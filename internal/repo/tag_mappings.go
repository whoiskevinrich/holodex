package repo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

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

// ErrMappingNeedsTag refuses a save that would leave a mapping with no tag (P0-11).
var ErrMappingNeedsTag = errors.New("a mapping needs at least one tag")

// TagNameError is a refused tag name, for a save that sends several.
type TagNameError struct {
	Name string
	Err  error
}

func (e *TagNameError) Error() string { return e.Name + ": " + e.Err.Error() }
func (e *TagNameError) Unwrap() error { return e.Err }

// TagMappingChange is one save of a mapping: only what it adds and takes off (P0-11). A tag
// in both, one it already gives and one it doesn't give are no change.
type TagMappingChange struct {
	Match  TagMatch
	Add    []string // names or aliases
	Remove []int64
}

// TagMappingCounts is what a save would do if it changed everyone now (P0-2).
type TagMappingCounts struct {
	Matches      int
	MoreSpecific int
	People       int       // who would gain or lose any tag
	Add          []TagGain // one per name in the change, in its order
	Remove       []TagLoss // the tags that would leave the mapping
	Outranked    []TagLoss // tags a less specific mapping would stop giving
}

// TagGain is what adding one tag would do. Gain is the matches less Already less Removed.
type TagGain struct {
	Sent         string // the name as it was sent
	ID           int64  // 0 for a new tag
	Name         string
	Gain         int
	Already      int
	Removed      int // the owner took it off them
	SavedToFiles bool
	NearMiss     *model.EntityRef
}

// TagLoss is what a tag leaving people would do. KeepManual means the owner added it to
// everyone who keeps it.
type TagLoss struct {
	ID         int64
	Name       string
	Lose, Keep int
	KeepManual bool
}

// TagMappingLoss is what deleting a mapping would do (P0-3): to People in all, and by tag,
// those only waiting to come off included.
type TagMappingLoss struct {
	People int
	Tags   []TagLoss
}

// TagMappings lists every mapping with how many people it tags, in no particular order.
func (r *Repo) TagMappings(ctx context.Context) ([]TagMapping, error) {
	return tagMappings(ctx, r.db)
}

func tagMappings(ctx context.Context, q carryQuerier) ([]TagMapping, error) {
	const given = `SELECT %s FROM person_mapped_tags pm
		JOIN person_tags pt ON pt.person_id = pm.person_id AND pt.tag_id = pm.tag_id`
	rows, err := q.QueryContext(ctx, `
		SELECT m.id, m.field_key, m.match_kind, m.norm_value, m.value,
		       (`+fmt.Sprintf(given, "COUNT(DISTINCT pm.person_id)")+`
		          JOIN tag_mapping_tags mt ON mt.mapping_id = pm.mapping_id AND mt.tag_id = pm.tag_id
		         WHERE pm.mapping_id = m.id AND pm.given = 1)
		  FROM tag_mappings m`)
	if err != nil {
		return nil, fmt.Errorf("tag mappings: %w", err)
	}
	defer rows.Close()
	var out []TagMapping
	at := map[int64]int{}
	for rows.Next() {
		var m TagMapping
		if err := rows.Scan(&m.ID, &m.FieldKey, &m.MatchKind, &m.norm, &m.Value, &m.Tagged); err != nil {
			return nil, err
		}
		at[m.ID] = len(out)
		out = append(out, m)
	}
	if err := rows.Err(); err != nil || len(out) == 0 {
		return out, err
	}
	rows.Close() // before the next query: a transaction has one connection

	tags, err := q.QueryContext(ctx, `
		SELECT mt.mapping_id, t.id, t.name,
		       EXISTS (SELECT 1 FROM denied_tags d WHERE d.term_key = `+nameKeyExpr(model.EntityTag, "t.name")+`),
		       (`+fmt.Sprintf(given, "COUNT(*)")+`
		         WHERE pm.mapping_id = mt.mapping_id AND pm.tag_id = mt.tag_id AND pm.given = 1)
		  FROM tag_mapping_tags mt JOIN tags t ON t.id = mt.tag_id
		 ORDER BY t.name COLLATE NOCASE`)
	if err != nil {
		return nil, fmt.Errorf("tag mappings: tags: %w", err)
	}
	defer tags.Close()
	for tags.Next() {
		var mapping int64
		var t MappedTag
		if err := tags.Scan(&mapping, &t.ID, &t.Name, &t.Blocked, &t.Tagged); err != nil {
			return nil, err
		}
		if i, ok := at[mapping]; ok { // outside a transaction, one made since the first query
			out[i].Tags = append(out[i].Tags, t)
		}
	}
	return out, tags.Err()
}

// CountTagMappings is how many mappings give a tag, and how many of those give no other.
func (r *Repo) CountTagMappings(ctx context.Context, tagID int64) (all, only int, err error) {
	if err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*), COUNT(*) FILTER (WHERE NOT EXISTS (
			SELECT 1 FROM tag_mapping_tags o WHERE o.mapping_id = mt.mapping_id AND o.tag_id <> mt.tag_id))
		  FROM tag_mapping_tags mt WHERE mt.tag_id = ?`, tagID).Scan(&all, &only); err != nil {
		return 0, 0, fmt.Errorf("count tag mappings: %w", err)
	}
	return all, only, nil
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
		 WHERE pm.person_id = ? AND pm.given = 1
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

// PreviewTagMapping counts what a save would do if it changed everyone now. It runs the
// save's own steps and rolls them back, so the two can't disagree; nothing is written and no
// tag is created.
func (r *Repo) PreviewTagMapping(ctx context.Context, change TagMappingChange) (TagMappingCounts, error) {
	_, counts, err := r.saveTagMapping(ctx, change, false, true)
	if err != nil {
		return counts, err
	}
	for i := range counts.Add {
		a := &counts.Add[i]
		_, known, err := r.LookupEntityIDByName(ctx, model.EntityTag, a.Name)
		if err != nil {
			return counts, err
		}
		if known {
			continue
		}
		a.ID = 0 // rolled back with the rest
		if a.NearMiss, err = r.NearMiss(ctx, model.EntityTag, 0, a.Name); err != nil {
			return counts, err
		}
	}
	return counts, nil
}

// SaveTagMapping makes a mapping, or changes the tags of the one with that match. With wait,
// current matches keep the changed tags as they are until they are next refreshed; otherwise
// they change now. The mapping's other tags, and their waits, stay as they are. Returns the
// mapping and what changed. A refused name is a *TagNameError, for the reasons
// AttachTagToPerson refuses one.
func (r *Repo) SaveTagMapping(ctx context.Context, change TagMappingChange, wait bool) (TagMapping, TagMappingCounts, error) {
	return r.saveTagMapping(ctx, change, wait, false)
}

func (r *Repo) saveTagMapping(ctx context.Context, change TagMappingChange, wait, dry bool) (saved TagMapping, counts TagMappingCounts, err error) {
	r.writeMu.Lock()
	defer r.writeMu.Unlock()

	match := change.Match
	fields := []string{match.FieldKey}
	values, err := r.shownValuesLocked(ctx, fields)
	if err != nil {
		return saved, counts, err
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return saved, counts, err
	}
	defer tx.Rollback() //nolint:errcheck // no-op after Commit

	id, delta, err := writeMappingTags(ctx, tx, change, &counts)
	if err != nil {
		return saved, counts, err
	}
	matcher, err := loadTagMatcher(ctx, tx)
	if err != nil {
		return saved, counts, err
	}

	// A closer mapping that still waits for someone hasn't taken them yet: this one has
	// ledger rows there, and goes on applying.
	holds, err := queryIDs(ctx, tx, `SELECT DISTINCT person_id FROM person_mapped_tags WHERE mapping_id = ?`, id)
	if err != nil {
		return saved, counts, err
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
		case fits:
			counts.MoreSpecific++
		}
	}
	counts.Matches = len(matches)

	before, err := linksOf(ctx, tx, matches)
	if err != nil {
		return saved, counts, err
	}
	gives := map[int64]map[int64]bool{} // tag to the people this mapping gives a leaving one
	for tagID := range delta.removed {
		ids, err := queryIDs(ctx, tx, `SELECT person_id FROM person_mapped_tags WHERE mapping_id = ? AND tag_id = ? AND given = 1`, id, tagID)
		if err != nil {
			return saved, counts, err
		}
		gives[tagID] = idSet(ids)
	}
	delta.wait = wait
	if err := settleMappedTags(ctx, tx, matcher, matches, values, settleScope{fields: fields, save: &delta}); err != nil {
		return saved, counts, err
	}
	after, err := linksOf(ctx, tx, matches)
	if err != nil {
		return saved, counts, err
	}
	if err := counts.compare(ctx, tx, matches, before, after, gives); err != nil {
		return saved, counts, err
	}
	if dry {
		return saved, counts, nil
	}
	all, err := tagMappings(ctx, tx)
	if err != nil {
		return saved, counts, err
	}
	saved = all[slices.IndexFunc(all, func(m TagMapping) bool { return m.ID == id })]
	if err := tx.Commit(); err != nil {
		return saved, counts, fmt.Errorf("commit tag mapping: %w", err)
	}
	return saved, counts, nil
}

// writeMappingTags makes or finds the change's mapping and gives it its new set of tags. It
// starts counts.Add and counts.Remove, and returns the mapping's id and what really changed.
func writeMappingTags(ctx context.Context, tx *sql.Tx, change TagMappingChange, counts *TagMappingCounts) (id int64, delta mappingDelta, err error) {
	match := change.Match
	delta = mappingDelta{added: map[int64]bool{}, removed: map[int64]bool{}}
	if err := tx.QueryRowContext(ctx, `
		INSERT INTO tag_mappings (field_key, match_kind, norm_value, value) VALUES (?, ?, ?, ?)
		ON CONFLICT (field_key, match_kind, norm_value) DO UPDATE SET value = excluded.value
		RETURNING id`,
		match.FieldKey, match.MatchKind, normMatch(match.MatchKind, match.Value), match.Value).Scan(&id); err != nil {
		return 0, delta, fmt.Errorf("save tag mapping: %w", err)
	}
	delta.mapping = id
	ids, err := queryIDs(ctx, tx, `SELECT tag_id FROM tag_mapping_tags WHERE mapping_id = ?`, id)
	if err != nil {
		return 0, delta, err
	}
	had := idSet(ids)
	named := map[int64]bool{}
	for _, sent := range change.Add {
		a := TagGain{Sent: sent}
		if a.ID, a.Name, err = resolveOrCreateTagName(ctx, tx, sent); err != nil {
			return 0, delta, &TagNameError{Name: sent, Err: err}
		}
		// The name may be an alias of a tag that is itself denied: that would tag nobody.
		if denied, err := isTagDenied(ctx, tx, a.Name); err != nil {
			return 0, delta, err
		} else if denied {
			return 0, delta, &TagNameError{Name: sent, Err: ErrTagDenied}
		}
		if err := tx.QueryRowContext(ctx, `SELECT writeback_from_people = 1 FROM tags WHERE id = ?`, a.ID).Scan(&a.SavedToFiles); err != nil {
			return 0, delta, fmt.Errorf("save tag mapping: actor switch: %w", err)
		}
		counts.Add = append(counts.Add, a)
		named[a.ID] = true
		if !had[a.ID] {
			delta.added[a.ID] = true
		}
	}
	for _, tagID := range change.Remove {
		if had[tagID] && !named[tagID] {
			delta.removed[tagID] = true
		}
	}
	if len(had)+len(delta.added) == len(delta.removed) {
		return 0, delta, ErrMappingNeedsTag
	}
	for tagID := range delta.removed {
		loss := TagLoss{ID: tagID}
		if err := tx.QueryRowContext(ctx, `SELECT name FROM tags WHERE id = ?`, tagID).Scan(&loss.Name); err != nil {
			return 0, delta, fmt.Errorf("save tag mapping: tag name: %w", err)
		}
		counts.Remove = append(counts.Remove, loss)
		if _, err := tx.ExecContext(ctx, `DELETE FROM tag_mapping_tags WHERE mapping_id = ? AND tag_id = ?`, id, tagID); err != nil {
			return 0, delta, fmt.Errorf("save tag mapping: take off: %w", err)
		}
	}
	sortLosses(counts.Remove)
	for tagID := range delta.added {
		if _, err := tx.ExecContext(ctx, `INSERT INTO tag_mapping_tags (mapping_id, tag_id) VALUES (?, ?)`, id, tagID); err != nil {
			return 0, delta, fmt.Errorf("save tag mapping: add: %w", err)
		}
	}
	return id, delta, nil
}

// personLinks is a person's tags, each with whether the owner added it.
type personLinks map[int64]bool

// linksOf reads the tags of people.
func linksOf(ctx context.Context, tx *sql.Tx, ids []int64) (map[int64]personLinks, error) {
	out := make(map[int64]personLinks, len(ids))
	for chunk := range slices.Chunk(ids, drainChunk) {
		rows, err := tx.QueryContext(ctx, `SELECT person_id, tag_id, source = '`+personTagManual+`' FROM person_tags
			WHERE person_id IN (`+placeholders(len(chunk))+`)`, toAnySlice(chunk)...)
		if err != nil {
			return nil, fmt.Errorf("links of people: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var person, tagID int64
			var manual bool
			if err := rows.Scan(&person, &tagID, &manual); err != nil {
				return nil, err
			}
			if out[person] == nil {
				out[person] = personLinks{}
			}
			out[person][tagID] = manual
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// compare fills in who gains and loses what, from the matches' tags before and after the
// save. gives is who had each leaving tag from this mapping; any other tag that goes came from
// one it now outranks.
func (c *TagMappingCounts) compare(ctx context.Context, tx *sql.Tx, matches []int64, before, after map[int64]personLinks, gives map[int64]map[int64]bool) error {
	for i := range c.Add {
		a := &c.Add[i]
		removed, err := queryIDs(ctx, tx, `SELECT person_id FROM person_tag_removals WHERE tag_id = ?`, a.ID)
		if err != nil {
			return err
		}
		offThem := idSet(removed)
		for _, person := range matches {
			_, had := before[person][a.ID]
			_, has := after[person][a.ID]
			switch {
			case had:
				a.Already++
			case has:
				a.Gain++
			case offThem[person]:
				a.Removed++
			}
		}
	}
	// A name sent twice, or two names of one tag, gain once.
	for i, a := range c.Add {
		if slices.ContainsFunc(c.Add[:i], func(b TagGain) bool { return b.ID == a.ID }) {
			c.Add[i].Gain = 0
		}
	}
	for i := range c.Remove {
		l := &c.Remove[i]
		for person := range gives[l.ID] {
			if _, had := before[person][l.ID]; had {
				l.count(after[person])
			}
		}
	}
	outranked := map[int64]int{}
	for _, person := range matches {
		changed := false
		for tagID := range before[person] {
			if _, has := after[person][tagID]; has {
				continue
			}
			changed = true
			if !gives[tagID][person] {
				outranked[tagID]++
			}
		}
		for tagID := range after[person] {
			if _, had := before[person][tagID]; !had {
				changed = true
			}
		}
		if changed {
			c.People++
		}
	}
	for tagID, lose := range outranked {
		l := TagLoss{ID: tagID, Lose: lose}
		if err := tx.QueryRowContext(ctx, `SELECT name FROM tags WHERE id = ?`, tagID).Scan(&l.Name); err != nil {
			return fmt.Errorf("outranked tag: %w", err)
		}
		c.Outranked = append(c.Outranked, l)
	}
	sortLosses(c.Outranked)
	return nil
}

// count adds one person who had the tag, by the tags they have after.
func (l *TagLoss) count(after personLinks) {
	manual, has := after[l.ID]
	if !has {
		l.Lose++
		return
	}
	l.KeepManual = manual && (l.Keep == 0 || l.KeepManual)
	l.Keep++
}

func sortLosses(losses []TagLoss) {
	slices.SortFunc(losses, func(a, b TagLoss) int { return strings.Compare(a.Name, b.Name) })
}

// union is the ids in either list, once each.
func union(a, b []int64) []int64 {
	return slices.Sorted(maps.Keys(idSet(slices.Concat(a, b))))
}

func idSet(ids []int64) map[int64]bool {
	out := make(map[int64]bool, len(ids))
	for _, id := range ids {
		out[id] = true
	}
	return out
}

// PreviewDeleteTagMapping counts what deleting a mapping would do: the delete itself,
// rolled back.
func (r *Repo) PreviewDeleteTagMapping(ctx context.Context, id int64) (TagMappingLoss, error) {
	return r.deleteTagMapping(ctx, id, true)
}

// DeleteTagMapping deletes a mapping and the tags only it gave, whoever was waiting. A less
// specific mapping takes over at once. ErrNotFound when it's gone.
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

	matcher, err := loadTagMatcher(ctx, tx)
	if err != nil {
		return loss, err
	}
	people, err := queryIDs(ctx, tx, `SELECT DISTINCT person_id FROM person_mapped_tags WHERE mapping_id = ?`, id)
	if err != nil {
		return loss, err
	}
	people = union(people, matcher.peopleFitting(values, func(m *TagMapping) bool { return m.ID == id }))
	// The mapping's tags, and any it gave before that still wait to come off, with who has
	// each from it.
	rows, err := tx.QueryContext(ctx, `
		SELECT t.id, t.name, pt.person_id FROM (
			SELECT tag_id FROM tag_mapping_tags WHERE mapping_id = ?1
			UNION SELECT tag_id FROM person_mapped_tags WHERE mapping_id = ?1) mt
		  JOIN tags t ON t.id = mt.tag_id
		  LEFT JOIN person_mapped_tags pm ON pm.mapping_id = ?1 AND pm.tag_id = t.id AND pm.given = 1
		  LEFT JOIN person_tags pt ON pt.person_id = pm.person_id AND pt.tag_id = t.id
		 ORDER BY t.name COLLATE NOCASE, t.id`, id)
	if err != nil {
		return loss, fmt.Errorf("delete tag mapping: tagged people: %w", err)
	}
	defer rows.Close()
	had := map[int64][]int64{}
	for rows.Next() {
		var l TagLoss
		var person sql.NullInt64
		if err := rows.Scan(&l.ID, &l.Name, &person); err != nil {
			return loss, err
		}
		if n := len(loss.Tags); n == 0 || loss.Tags[n-1].ID != l.ID {
			loss.Tags = append(loss.Tags, l)
		}
		if person.Valid {
			had[l.ID] = append(had[l.ID], person.Int64)
		}
	}
	if err := rows.Err(); err != nil {
		return loss, err
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM tag_mappings WHERE id = ?`, id); err != nil {
		return loss, fmt.Errorf("delete tag mapping: %w", err)
	}
	if matcher, err = loadTagMatcher(ctx, tx); err != nil {
		return loss, err
	}
	if err := settleMappedTags(ctx, tx, matcher, people, values, settleScope{fields: []string{field}}); err != nil {
		return loss, err
	}
	after, err := linksOf(ctx, tx, people)
	if err != nil {
		return loss, err
	}
	losers := map[int64]bool{}
	for i := range loss.Tags {
		l := &loss.Tags[i]
		for _, person := range had[l.ID] {
			l.count(after[person])
			if _, has := after[person][l.ID]; !has {
				losers[person] = true
			}
		}
	}
	loss.People = len(losers)
	if dry {
		return loss, nil
	}
	if err := tx.Commit(); err != nil {
		return loss, fmt.Errorf("commit delete tag mapping: %w", err)
	}
	return loss, nil
}

// SettlePerson makes one person's mapped tags follow the values their page shows now.
// endWait picks the mappings this counts as a refresh for, which ends their waits; nil ends none.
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
	scope := settleScope{refreshed: endWait}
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
	ids := matcher.peopleFitting(values, func(m *TagMapping) bool { return m.has(tagID) })
	return r.settleTx(ctx, ids, values, scope)
}

// peopleFitting is everyone who shows a value that one of the picked mappings fits, whether
// or not it applies to them. Unlike the ledger, it has the matches a denied tag skipped.
func (t *TagMatcher) peopleFitting(values map[int64][]ResolvedValue, pick func(*TagMapping) bool) (ids []int64) {
	for person, vals := range values {
		if slices.ContainsFunc(vals, func(v ResolvedValue) bool {
			return slices.ContainsFunc(t.fits(v.FieldKey, v.Value), pick)
		}) {
			ids = append(ids, person)
		}
	}
	return ids
}

// mappedFieldsOfTag lists the fields that a tag's mappings match.
func (r *Repo) mappedFieldsOfTag(ctx context.Context, tagID int64) ([]string, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT DISTINCT m.field_key FROM tag_mappings m
		JOIN tag_mapping_tags mt ON mt.mapping_id = m.id WHERE mt.tag_id = ?`, tagID)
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
	// refreshed reports whether this counts as a refresh for a mapping, which ends its waits.
	// nil is none.
	refreshed func(TagMatch) bool
	// save is the save being settled, if any.
	save *mappingDelta
}

// mappingDelta is what one save changes: the tags a mapping starts and stops giving, and
// whether its matches wait for that.
type mappingDelta struct {
	mapping        int64
	added, removed map[int64]bool
	wait           bool
}

// ledger is one person's rows: mapping to tag to whether the mapping gives it now. A tag it
// doesn't give yet waits for a refresh, and one the mapping no longer has waits to come off.
type ledger map[int64]map[int64]bool

// settleMappedTags is the one settle: it rewrites the ledger rows of ids to fit values and
// then restores their links. A person absent from values shows none. Caller holds writeMu.
func settleMappedTags(ctx context.Context, tx *sql.Tx, matcher *TagMatcher, ids []int64, values map[int64][]ResolvedValue, scope settleScope) error {
	for chunk := range slices.Chunk(ids, drainChunk) {
		rows, err := ledgerRows(ctx, tx, chunk, scope.fields)
		if err != nil {
			return err
		}
		for _, person := range chunk {
			have := rows[person]
			want := wantedRows(matcher, values[person], have, scope)
			for mapping, tags := range have {
				for tag := range tags {
					if _, ok := want[mapping][tag]; ok {
						continue
					}
					if _, err := tx.ExecContext(ctx, `DELETE FROM person_mapped_tags WHERE person_id = ? AND mapping_id = ? AND tag_id = ?`, person, mapping, tag); err != nil {
						return fmt.Errorf("settle: drop match: %w", err)
					}
				}
			}
			for mapping, tags := range want {
				for tag, given := range tags {
					if old, ok := have[mapping][tag]; ok && old == given {
						continue
					}
					if _, err := tx.ExecContext(ctx, `
						INSERT INTO person_mapped_tags (person_id, mapping_id, tag_id, given) VALUES (?, ?, ?, ?)
						ON CONFLICT (person_id, mapping_id, tag_id) DO UPDATE SET given = excluded.given`, person, mapping, tag, given); err != nil {
						return fmt.Errorf("settle: record match: %w", err)
					}
				}
			}
		}
		if err := restoreMappedLinks(ctx, tx, chunk); err != nil {
			return err
		}
	}
	return nil
}

// wantedRows works out one person's ledger rows. Per value only the most specific mapping
// applies. While that one waits, the mappings it outranks go on applying where they have
// rows, down to the one that applied before. One with no rows never starts to.
func wantedRows(matcher *TagMatcher, values []ResolvedValue, have ledger, scope settleScope) ledger {
	want := ledger{}
	for _, v := range values {
		for i, m := range matcher.fits(v.FieldKey, v.Value) {
			if i > 0 && len(have[m.ID]) == 0 {
				continue
			}
			tags, waits := mappingRows(m, have[m.ID], scope)
			if len(tags) > 0 {
				want[m.ID] = tags
			}
			if !waits {
				break
			}
		}
	}
	return want
}

// mappingRows works out the rows of one mapping that applies to a person, and whether it
// still waits there. A denied tag gets no new row, and no refresh gives it. A refresh that
// would leave the mapping giving none of its tags changes nothing, so a swap to a denied tag
// never leaves the person with neither.
func mappingRows(m *TagMapping, have map[int64]bool, scope settleScope) (want map[int64]bool, waits bool) {
	refreshed := scope.refreshed != nil && scope.refreshed(m.TagMatch)
	var save mappingDelta
	if scope.save != nil && scope.save.mapping == m.ID {
		save = *scope.save
	}
	want = map[int64]bool{}
	gives := false
	for _, t := range m.Tags {
		given, has := have[t.ID]
		switch {
		case !has && save.wait && save.added[t.ID]:
			given = false
		case !has && t.Blocked:
			continue
		case !has, refreshed && !t.Blocked:
			given = true
		}
		want[t.ID] = given
		gives = gives || given
		waits = waits || !given
	}
	for tag, given := range have {
		if _, own := want[tag]; own || !given {
			continue
		}
		if refreshed && gives || save.removed[tag] && !save.wait {
			continue
		}
		want[tag] = true
	}
	return want, waits && !(refreshed && gives)
}

// ledgerRows reads people's ledger rows for fields (nil: all).
func ledgerRows(ctx context.Context, tx *sql.Tx, ids []int64, fields []string) (map[int64]ledger, error) {
	q := `SELECT pm.person_id, pm.mapping_id, pm.tag_id, pm.given FROM person_mapped_tags pm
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
	out := map[int64]ledger{}
	for rows.Next() {
		var person, mapping, tag int64
		var given bool
		if err := rows.Scan(&person, &mapping, &tag, &given); err != nil {
			return nil, err
		}
		if out[person] == nil {
			out[person] = ledger{}
		}
		if out[person][mapping] == nil {
			out[person][mapping] = map[int64]bool{}
		}
		out[person][mapping][tag] = given
	}
	return out, rows.Err()
}

// restoreMappedLinks makes people's links follow the ledger, at the end of every
// transaction that touches a link, a removal or the ledger: a tag the owner has on a person
// is no longer removed, a mapping link nothing gives goes, and a given tag with neither a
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
				             WHERE pm.person_id = person_tags.person_id AND pm.tag_id = person_tags.tag_id AND pm.given = 1)
				OR EXISTS (SELECT 1 FROM person_tag_removals x
				            WHERE x.person_id = person_tags.person_id AND x.tag_id = person_tags.tag_id))`},
		{desc: "add links", sql: `
			INSERT INTO person_tags (person_id, tag_id, source)
			SELECT DISTINCT pm.person_id, pm.tag_id, '` + personTagMapping + `' FROM person_mapped_tags pm
			 WHERE pm.person_id` + in + ` AND pm.given = 1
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
