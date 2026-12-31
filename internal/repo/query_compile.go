package repo

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"holodex/internal/metadata"
	"holodex/internal/model"
	"holodex/internal/query"
)

// Per-condition clause fragments. VideoFilter.build() and the F87 expression compiler
// both call these, so `tag:12` and `?tag=12` are the same SQL and cannot drift
// (browse-and-list-state.md, "Boolean queries"). Each returns one predicate over `v`
// and its bound args; no input is ever interpolated.

func titleClause(text string) (string, []any) {
	return "v.id IN (SELECT rowid FROM videos_fts WHERE videos_fts MATCH ?)", []any{ftsPrefixQuery(text)}
}

func personClause(id int64) (string, []any) {
	return "EXISTS (SELECT 1 FROM video_people vp WHERE vp.video_id = v.id AND vp.person_id = ?)", []any{id}
}

// taggedClause is "the video has one of the tags that ids selects", its actors' Always tags
// included (F102, entity-relationships.md "A video's full tag set is a view"). The subquery
// stands alone, so it runs once and starts from the tag indexes; a correlated EXISTS over the
// view would build the whole view for every video. ids is SQL built here, never input.
func taggedClause(ids string) string {
	return "v.id IN (SELECT video_id FROM video_all_tags WHERE tag_id IN (" + ids + "))"
}

// tagClause is descendant-inclusive (F50, ADR-075 D1/P0-6): a video tagged only with a
// descendant of id still matches.
func tagClause(id int64) (string, []any) {
	return taggedClause(tagSubtreeQuery), []any{id}
}

func studioClause(id int64) (string, []any) {
	return "EXISTS (SELECT 1 FROM video_studios vs WHERE vs.video_id = v.id AND vs.studio_id = ?)", []any{id}
}

// categoryClause expands a category to its member tags (ADR-078 D2).
func categoryClause(id int64) (string, []any) {
	return taggedClause("SELECT tag_id FROM category_tags WHERE category_id = ?"), []any{id}
}

// durationClause compares v.duration_sec; op is one of the query package's operators.
func durationClause(op string, sec int64) (string, []any) {
	return "v.duration_sec " + sqlOp(op) + " ?", []any{sec}
}

// widthClause is a resolution bucket's width range (ADR-012); a zero bound is open.
func widthClause(min, max int) (string, []any) {
	var parts []string
	var args []any
	if min > 0 {
		parts, args = append(parts, "v.width >= ?"), append(args, min)
	}
	if max > 0 {
		parts, args = append(parts, "v.width < ?"), append(args, max)
	}
	if len(parts) == 0 {
		return "1", nil
	}
	return strings.Join(parts, " AND "), args
}

func yearStart(y int64) string { return fmt.Sprintf("%04d-01-01T00:00:00Z", y) }
func yearEnd(y int64) string   { return fmt.Sprintf("%04d-12-31T23:59:59Z", y) }

// yearMinClause / yearMaxClause are the flat keys' inclusive year bounds over the
// RFC3339 recorded_at.
func yearMinClause(y int64) (string, []any) { return "v.recorded_at >= ?", []any{yearStart(y)} }
func yearMaxClause(y int64) (string, []any) { return "v.recorded_at <= ?", []any{yearEnd(y)} }

// sqlOp maps a comparison operator to SQL from a fixed set, never from input.
func sqlOp(op string) string {
	switch op {
	case query.OpLt:
		return "<"
	case query.OpLe:
		return "<="
	case query.OpGt:
		return ">"
	case query.OpGe:
		return ">="
	}
	return "="
}

// queryWordTagSeed selects the Tag whose name or alias is exactly the bound word (RD1),
// by the same name key the identity lookup uses (entity-identity.md). Two args: the word twice.
var queryWordTagSeed = fmt.Sprintf(
	`SELECT id FROM tags WHERE %s = %s UNION SELECT entity_id FROM entity_aliases WHERE entity_type = '%s' AND alias_key = %s`,
	nameKeyExpr(model.EntityTag, "name"), nameKeyExpr(model.EntityTag, "?"), model.EntityTag, nameKeyExpr(model.EntityTag, "?"))

// wordClause is a bare word (RD1): the title matches it, or the video has the Tag whose
// name or alias is exactly it, descendants included. A Tag created later widens it.
func wordClause(text string) (string, []any) {
	title, args := titleClause(text)
	return "(" + title + " OR " + seededTagClause(queryWordTagSeed) + ")", append(args, text, text)
}

// seededTagClause is tagClause for every Tag the seed query selects. The seed is SQL built
// here, never input.
func seededTagClause(seed string) string {
	return taggedClause(seededSubtree(seed))
}

// seededSubtree is tagSubtreeQuery for every Tag the seed query selects.
func seededSubtree(seed string) string {
	return `
		WITH RECURSIVE tag_subtree(id) AS (
			` + seed + `
			UNION
			SELECT t.id FROM tags t JOIN tag_subtree s ON t.parent_tag_id = s.id
		)
		SELECT id FROM tag_subtree`
}

// personTagClause is `tag:` on a person (P0-15, P0-16): the person whose id is personCol, a
// column named here and never input, has the Tag on them, descendants included. It reads
// person_tags and never the video's own Tags.
func personTagClause(c *query.Cond, personCol string) (string, []any) {
	tags, args := tagSubtreeQuery, []any{c.ID}
	if c.Op == query.OpPattern {
		ids, a, ok := namePatternIDs(c)
		if !ok {
			return "0", nil
		}
		tags, args = seededSubtree(ids), a
	}
	return "EXISTS (SELECT 1 FROM person_tags pt WHERE pt.person_id = " + personCol + " AND pt.tag_id IN (" + tags + "))", args
}

// namePatternIDs selects the entities a star pattern on `tag`, `person`, `studio` or
// `category` names (P0-14): those whose name key, or an alias's, matches it. Except for
// Tags, case is left to LIKE, which folds ASCII only, exactly as the key does; lower-casing
// here would lose a person called "École". ok is false for any other field, and for a
// pattern with no text left, which match nothing.
func namePatternIDs(c *query.Cond) (ids string, args []any, ok bool) {
	table, entityType, keyType, err := queryKind(c.Field)
	if err != nil {
		return "", nil, false
	}
	pattern, ok := likePattern(c.Parts, func(part string) string {
		part = collapseSpaces(part)
		if keyType == model.EntityTag { // the key drops spaces
			part = strings.ReplaceAll(part, " ", "")
		}
		if entityType == model.EntityTag { // stored lower-cased, accents too (tagNorm)
			part = strings.ToLower(part)
		}
		return part
	})
	if !ok {
		return "", nil, false
	}
	ids = `SELECT id FROM ` + table + ` WHERE ` + nameKeyExpr(keyType, "name") + ` LIKE ? ESCAPE '\'`
	args = []any{pattern}
	if entityType != "" {
		ids += ` UNION SELECT entity_id FROM entity_aliases WHERE entity_type = ? AND alias_key LIKE ? ESCAPE '\'`
		args = append(args, entityType, pattern)
	}
	return ids, args, true
}

// namePatternClause is a star pattern on a video's `tag`, `person`, `studio` or `category`:
// each matches as its own clause above does, for every entity the pattern names.
func namePatternClause(c *query.Cond) (string, []any) {
	ids, args, ok := namePatternIDs(c)
	if !ok {
		return "0", nil
	}
	switch c.Field {
	case query.FieldTag:
		return seededTagClause(ids), args
	case query.FieldPerson:
		return "EXISTS (SELECT 1 FROM video_people vp WHERE vp.video_id = v.id AND vp.person_id IN (" + ids + "))", args
	case query.FieldStudio:
		return "EXISTS (SELECT 1 FROM video_studios vs WHERE vs.video_id = v.id AND vs.studio_id IN (" + ids + "))", args
	case query.FieldCategory:
		return taggedClause("SELECT tag_id FROM category_tags WHERE category_id IN (" + ids + ")"), args
	}
	return "0", nil
}

// matchedClause is `matched:` (F87 P0-3, F90 P0-1): the video has enrichment rows in the
// shadow store (metadata-providers.md) from a declared provider, any or the named one.
// Rows under any other name, such as filename parsing's, never count, so with no
// declared provider nothing is matched.
func matchedClause(provider string, declared []string) (string, []any) {
	if provider != query.MatchedAny {
		if !slices.Contains(declared, provider) {
			return "0", nil
		}
		declared = []string{provider}
	}
	return linkedClause(model.EnrichEntityVideo, "v.id", declared)
}

// hasClause is `has:` (F90 P0-2) over the drain's field-state cache (field-resolution.md,
// "Reads"). A video not yet drained has no rows, so it reads as missing every field, never
// as having one. `released` reads the release-date field it stands for, so every video
// `released:` matches also has it. A field gone from the mapping matches nothing.
func hasClause(c *query.Cond) (string, []any) {
	if c.Kind == query.KindGone {
		return "0", nil
	}
	key := c.Value
	if key == query.FieldReleased {
		key = query.ReleaseDateKey
	}
	return shownClause(model.EnrichEntityVideo, "v.id"), []any{key}
}

// instantClause is `added:` or `updated:` (F89 P0-1) over a video column of RFC3339 UTC
// text, so the bounds compare as strings. A video with no value (a row written by a path
// other than the scanner) matches no date, and so its negation includes it. col is a
// literal from the compiler, never input.
func instantClause(col string, c *query.Cond, now time.Time) (string, []any) {
	lo, hi, ok := query.Bounds(c, now, time.Local)
	if !ok {
		return "0", nil
	}
	s, args := col+" IS NOT NULL", []any(nil)
	if !lo.IsZero() {
		s, args = s+" AND "+col+" >= ?", append(args, lo.UTC().Format(timeLayout))
	}
	if !hi.IsZero() {
		s, args = s+" AND "+col+" < ?", append(args, hi.UTC().Format(timeLayout))
	}
	return s, args
}

// watchedClause is `watched:` (P0-8). A video with no summary row is unwatched.
func watchedClause(value string) (string, []any) {
	s := "EXISTS (SELECT 1 FROM video_watch w WHERE w.video_id = v.id AND " + watchedExpr + ")"
	if value == query.WatchedNo {
		s = "NOT " + s
	}
	return s, nil
}

// playsClause is `plays:` (P0-8), where a video with no summary row has no plays.
func playsClause(c *query.Cond) (string, []any) {
	const count = "COALESCE((SELECT w.play_count FROM video_watch w WHERE w.video_id = v.id), 0)"
	if c.Op == query.OpRange {
		return count + " >= ? AND " + count + " <= ?", []any{c.Lo, c.Hi}
	}
	return count + " " + sqlOp(c.Op) + " ?", []any{c.Lo}
}

// decisionsClause compares a video's decisions left (F91 P0-4), the count of its undecided
// field-state rows, which the drain keeps current (NeedsIndex).
func decisionsClause(c *query.Cond) (string, []any) {
	const count = "(SELECT COUNT(*) FROM entity_field_state efs WHERE efs.entity_type = 'video' AND efs.entity_id = v.id AND efs.undecided = 1)"
	if c.Op == query.OpRange {
		return count + " >= ? AND " + count + " <= ?", []any{c.Lo, c.Hi}
	}
	return count + " " + sqlOp(c.Op) + " ?", []any{c.Lo}
}

// PlaylistRef is one referenced playlist a `playlist:` condition compiles against (F89
// P0-3): a snapshot's membership rows, or a smart playlist's own filter, cap included.
// The api layer builds these (it owns the loop, depth and visibility checks, SEC-5/6);
// a condition naming a playlist with no ref matches nothing, so a gap never widens.
type PlaylistRef struct {
	ID       int64
	Snapshot bool
	Filter   VideoFilter // a smart playlist's; unused for a snapshot
}

// compileEnv is what an expression compiles against beyond the tree: the clock relative
// dates count from, and the referenced playlists.
type compileEnv struct {
	now       time.Time
	refs      map[int64]*PlaylistRef
	providers []string // declared provider names, for matched:
	// personCol is the column holding the person's id while compiling conditions on a person:
	// the credited one inside `person:( … )`, or the People list's row. Empty elsewhere.
	personCol string
}

// compileExpr compiles a canonical F87 tree to one predicate: AND / OR / NOT nest as
// parenthesised SQL, and each condition is the flat keys' own fragment. The tree is
// bounded by the parser's caps, so the SQL is too.
func compileExpr(n query.Node) (string, []any) {
	return compileEnv{now: time.Now()}.expr(n)
}

func (e compileEnv) expr(n query.Node) (string, []any) {
	switch t := n.(type) {
	case *query.And:
		return e.list(t.Items, " AND ")
	case *query.Or:
		return e.list(t.Items, " OR ")
	case *query.Not:
		s, args := e.expr(t.X)
		return "NOT (" + s + ")", args
	case *query.Word:
		return wordClause(t.Text)
	case *query.Cond:
		if e.personCol != "" {
			return e.personCond(t)
		}
		return e.cond(t)
	case *query.Person:
		return e.person(t)
	}
	return "0", nil
}

// person is `person:( … )` (P0-11): one EXISTS over the video's credits, any role, so
// every condition inside tests the same person. A bracket on `age` joins the person's
// birthdate and deathdate rows once, for ageExpr to read as columns.
func (e compileEnv) person(p *query.Person) (string, []any) {
	in := e
	in.personCol = "vp.person_id"
	inner, innerArgs := in.expr(p.X)
	from, args := "video_people vp", []any(nil)
	if usesAge(p.X) {
		from += " LEFT JOIN person_resolved_values pb ON pb.person_id = vp.person_id AND pb.field_key = ?" +
			" LEFT JOIN person_resolved_values pd ON pd.person_id = vp.person_id AND pd.field_key = ?"
		args = []any{AgeInputs[0], AgeInputs[1]}
	}
	return "EXISTS (SELECT 1 FROM " + from + " WHERE vp.video_id = v.id AND (" + inner + "))", append(args, innerArgs...)
}

func usesAge(n query.Node) bool {
	for _, c := range query.Conds(n) {
		if c.Field == query.FieldAge && c.Kind == query.KindNumber {
			return true
		}
	}
	return false
}

// personCond is one condition on a person, their Tags or winning values. A
// person with no value never meets it, so its negation includes them: `age` is COALESCEd
// to false rather than left NULL, as a missing index row is.
func (e compileEnv) personCond(c *query.Cond) (string, []any) {
	if c.Field == query.FieldTag && c.Kind == "" {
		return personTagClause(c, e.personCol)
	}
	if c.Field == query.FieldAge && c.Kind == query.KindNumber {
		age, args := ageExpr("pb.value", "pd.value", e.now)
		if c.Op == query.OpRange {
			return "COALESCE(" + age + " BETWEEN ? AND ?, 0)", append(args, c.Lo, c.Hi)
		}
		return "COALESCE(" + age + " " + sqlOp(c.Op) + " ?, 0)", append(args, c.Lo)
	}
	test, args := resolvedTest(c.Kind, c, e.now)
	if test == "" {
		return "0", nil
	}
	return "EXISTS (SELECT 1 FROM person_resolved_values rv WHERE rv.person_id = " + e.personCol + " AND rv.field_key = ? AND " + test + ")",
		append([]any{c.Field}, args...)
}

func (e compileEnv) list(items []query.Node, sep string) (string, []any) {
	parts := make([]string, len(items))
	var args []any
	for i, it := range items {
		s, a := e.expr(it)
		parts[i] = "(" + s + ")"
		args = append(args, a...)
	}
	return strings.Join(parts, sep), args
}

func (e compileEnv) cond(c *query.Cond) (string, []any) {
	switch c.Field {
	case query.FieldAdded:
		return instantClause("v.added_at", c, e.now)
	case query.FieldUpdated:
		return instantClause("v.changed_at", c, e.now)
	case query.FieldReleased:
		return resolvedClause(query.ReleaseDateKey, query.KindDate, c, e.now)
	case query.FieldPlaylist:
		return e.playlistClause(e.refs[c.ID])
	case query.FieldMatched:
		return matchedClause(c.Value, e.providers)
	case query.FieldHas:
		return hasClause(c)
	case query.FieldWatched:
		return watchedClause(c.Value)
	case query.FieldPlays:
		return playsClause(c)
	case query.FieldDecisions:
		return decisionsClause(c)
	case query.FieldPlayed:
		// A video never played has no row, so matches no date, and its negation includes it.
		s, args := instantClause("w.last_played_at", c, e.now)
		return "EXISTS (SELECT 1 FROM video_watch w WHERE w.video_id = v.id AND " + s + ")", args
	}
	if c.Kind != "" {
		return resolvedClause(c.Field, c.Kind, c, e.now)
	}
	return compileCond(c)
}

// playlistClause is membership in a referenced playlist as it is now. A smart one is
// its own filter as a subquery, in its sort and cut at its cap when it has one, so the
// referencing playlist sees exactly what the referenced one shows. It counts relative
// dates from the same clock as the outer query.
func (e compileEnv) playlistClause(ref *PlaylistRef) (string, []any) {
	if ref == nil {
		return "0", nil
	}
	if ref.Snapshot {
		return "v.id IN (SELECT pv.video_id FROM playlist_videos pv WHERE pv.playlist_id = ?)", []any{ref.ID}
	}
	inner := ref.Filter
	inner.Now = e.now
	where, args := inner.build(e.providers)
	sub := "SELECT v.id FROM videos v " + where
	if ref.Filter.Cap > 0 {
		order, orderArgs := ref.Filter.orderBy()
		sub += " ORDER BY " + order + " LIMIT ?"
		args = append(append(args, orderArgs...), ref.Filter.Cap)
	}
	return "v.id IN (" + sub + ")", args
}

func compileCond(c *query.Cond) (string, []any) {
	if c.Op == query.OpPattern {
		return namePatternClause(c)
	}
	switch c.Field {
	case query.FieldTag:
		return tagClause(c.ID)
	case query.FieldPerson:
		return personClause(c.ID)
	case query.FieldStudio:
		return studioClause(c.ID)
	case query.FieldCategory:
		return categoryClause(c.ID)
	case query.FieldResolution:
		b, _ := metadata.ParseResolutionBucket(c.Value)
		return widthClause(metadata.ResolutionWidthRange(b))
	case query.FieldDuration:
		if c.Op == query.OpRange {
			lo, a := durationClause(query.OpGe, c.Lo)
			hi, b := durationClause(query.OpLe, c.Hi)
			return lo + " AND " + hi, append(a, b...)
		}
		return durationClause(c.Op, c.Lo)
	case query.FieldYear:
		return yearCond(c)
	}
	return "0", nil
}

// yearCond compares whole years over recorded_at. A video with no recorded date has no
// year, so it matches no year condition — and so `-year:…` includes it, rather than
// a NULL comparison dropping it from both sides.
func yearCond(c *query.Cond) (string, []any) {
	var s string
	var args []any
	switch c.Op {
	case query.OpLt:
		s, args = "v.recorded_at < ?", []any{yearStart(c.Lo)}
	case query.OpLe:
		s, args = yearMaxClause(c.Lo)
	case query.OpGt:
		s, args = "v.recorded_at > ?", []any{yearEnd(c.Lo)}
	case query.OpGe:
		s, args = yearMinClause(c.Lo)
	default:
		hi := c.Lo
		if c.Op == query.OpRange {
			hi = c.Hi
		}
		lo, a := yearMinClause(c.Lo)
		up, b := yearMaxClause(hi)
		s, args = lo+" AND "+up, append(a, b...)
	}
	return "v.recorded_at IS NOT NULL AND " + s, args
}
