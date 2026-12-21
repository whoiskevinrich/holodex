package repo

import (
	"context"
	"database/sql"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"holodex/internal/db"
	"holodex/internal/model"
	"holodex/internal/query"
)

// Star patterns (F87 P0-14; testing-strategy §53 L3 to L5), against a real database. The
// conditions are built by hand, as the parser's own tests cover the text.

type patternFixture struct {
	t  *testing.T
	r  *Repo
	db *sql.DB
}

func newPatternFixture(t *testing.T) patternFixture {
	t.Helper()
	database, err := db.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })
	return patternFixture{t, New(database), database}
}

// video adds a video whose title is its name in the results.
func (f patternFixture) video(title string, people, tags []string) int64 {
	f.t.Helper()
	v := &model.Video{FilePath: "/m/" + title, Title: title, FileMtime: time.Unix(0, 0)}
	for _, tag := range tags {
		v.Tags = append(v.Tags, model.Tag{Name: tag})
	}
	id, err := f.r.UpsertVideo(context.Background(), v, nil)
	if err != nil {
		f.t.Fatal(err)
	}
	for _, p := range people {
		f.exec(`INSERT INTO people (name) VALUES (?)`, p)
		f.exec(`INSERT INTO video_people (video_id, person_id) SELECT ?, id FROM people WHERE name = ?`, id, p)
	}
	return id
}

func (f patternFixture) exec(q string, args ...any) {
	f.t.Helper()
	if _, err := f.db.Exec(q, args...); err != nil {
		f.t.Fatalf("%s: %v", q, err)
	}
}

func (f patternFixture) id(q string, args ...any) int64 {
	f.t.Helper()
	var id int64
	if err := f.db.QueryRow(q, args...).Scan(&id); err != nil {
		f.t.Fatalf("%s: %v", q, err)
	}
	return id
}

// index stores a winning value in the form the drain writes.
func (f patternFixture) index(table, idCol string, id int64, field, value string) {
	f.t.Helper()
	norm, _ := query.NormValue(query.KindText, value)
	f.exec(`INSERT INTO `+table+` (`+idCol+`, field_key, norm_value, value) VALUES (?, ?, ?, ?)`, id, field, norm, value)
}

// titles returns the matching videos' titles, sorted.
func (f patternFixture) titles(n query.Node) []string {
	f.t.Helper()
	vs, _, err := f.r.ListVideos(context.Background(), VideoFilter{Expr: n, Limit: 100})
	if err != nil {
		f.t.Fatal(err)
	}
	out := []string{}
	for _, v := range vs {
		out = append(out, v.Title)
	}
	slices.Sort(out)
	return out
}

// check asserts what a pattern matches, and that its negation matches every other video.
func (f patternFixture) check(n query.Node, name string, want ...string) {
	f.t.Helper()
	slices.Sort(want)
	if got := f.titles(n); !slices.Equal(got, want) {
		f.t.Errorf("%s = %q, want %q", name, got, want)
	}
	rest := slices.DeleteFunc(f.titles(nil), func(s string) bool { return slices.Contains(want, s) })
	if got := f.titles(&query.Not{X: n}); !slices.Equal(got, rest) {
		f.t.Errorf("-%s = %q, want %q", name, got, rest)
	}
}

func pattern(field, kind string, parts ...string) *query.Cond {
	return &query.Cond{Field: field, Kind: kind, Op: query.OpPattern, Value: strings.Join(parts, "*"), Parts: parts}
}

func (f patternFixture) checkCond(c *query.Cond, want ...string) {
	f.t.Helper()
	f.check(c, c.Field+":"+c.Value, want...)
}

// L3, text: every title row of the spec's table, and the space rules.
func TestPatternTextField(t *testing.T) {
	f := newPatternFixture(t)
	for _, title := range []string{"Star Wars", "Starship", "A Star Is Born", "Wars of the Roses",
		"Star Wars: A New Hope", "The Matrix", "Theory of Everything", "M*A*S*H", "Mash", "École"} {
		f.index("resolved_values", "video_id", f.video(title, nil, nil), "title", title)
	}
	f.video("Unindexed", nil, nil) // no winning title: only a negation finds it

	title := func(parts ...string) *query.Cond { return pattern("title", query.KindText, parts...) }
	f.checkCond(title("star", ""), "Star Wars", "Starship", "Star Wars: A New Hope")
	f.checkCond(title("", "wars"), "Star Wars")
	f.checkCond(title("", "star", ""), "Star Wars", "Starship", "Star Wars: A New Hope", "A Star Is Born")
	f.checkCond(title("star wars", ""), "Star Wars", "Star Wars: A New Hope")
	f.checkCond(title("star", "hope"), "Star Wars: A New Hope")
	f.checkCond(title("the", ""), "The Matrix", "Theory of Everything")
	f.checkCond(title("the ", ""), "The Matrix")
	f.checkCond(title("The \t ", ""), "The Matrix")
	f.checkCond(title("STAR   wars", ""), "Star Wars", "Star Wars: A New Hope")
	f.checkCond(title("", " wars"), "Star Wars")
	f.checkCond(title("m*a", ""), "M*A*S*H")
	f.checkCond(title("ÉC", ""), "École")
	f.checkCond(title("s", "w", "hope"), "Star Wars: A New Hope")
	f.checkCond(title("nothing", ""))
}

// L3, list and Person fields: a list matches per item, never across two of them.
func TestPatternListAndPersonFields(t *testing.T) {
	f := newPatternFixture(t)
	a := f.video("a", []string{"Pat"}, nil)
	b := f.video("b", []string{"Sam"}, nil)
	f.video("c", nil, nil)
	for _, v := range []string{"Christopher Nolan", "Emma Thomas"} {
		f.index("resolved_values", "video_id", a, "director", v)
	}
	f.index("resolved_values", "video_id", b, "director", "Nolan Ryan")

	director := func(parts ...string) *query.Cond { return pattern("director", query.KindList, parts...) }
	f.checkCond(director("", "nolan"), "a")
	f.checkCond(director("nolan", ""), "b")
	f.checkCond(director("christopher", "thomas"))
	f.checkCond(pattern("title", query.KindList, "", "nolan")) // another field's values

	person := func(name string) int64 { return f.id(`SELECT id FROM people WHERE name = ?`, name) }
	f.index("person_resolved_values", "person_id", person("Pat"), "birthplace", "West Iceland")
	f.index("person_resolved_values", "person_id", person("Sam"), "birthplace", "Iceland")
	place := func(parts ...string) query.Node {
		return &query.Person{X: pattern("birthplace", query.KindText, parts...)}
	}
	f.check(place("ice", ""), "person:(birthplace:ice*)", "b")
	f.check(place("", "iceland"), "person:(birthplace:*iceland)", "a", "b")
	f.check(place("west ", ""), `person:(birthplace:"west "*)`, "a")
	f.check(place("x", ""), "person:(birthplace:x*)")
}

// L4: LIKE's own wildcards and its escape character match only themselves, for a field
// and for a name.
func TestPatternEscapesWildcards(t *testing.T) {
	f := newPatternFixture(t)
	for _, name := range []string{"100% Wolf", "100 Wolves", "a_b", "axb", `c\d`, "cd"} {
		f.index("resolved_values", "video_id", f.video(name, []string{name}, nil), "title", name)
	}
	for _, c := range []struct{ field, kind string }{{"title", query.KindText}, {query.FieldPerson, ""}} {
		p := func(parts ...string) *query.Cond { return pattern(c.field, c.kind, parts...) }
		f.checkCond(p("100%", ""), "100% Wolf")
		f.checkCond(p("%", ""))
		f.checkCond(p("a_", ""), "a_b")
		f.checkCond(p("_", ""))
		f.checkCond(p(`c\`, ""), `c\d`)
		f.checkCond(p("", `\d`), `c\d`)
		f.checkCond(p(`' OR 1=1 --`, ""))
	}
}

// L5: names and aliases, a Tag's descendants, a category's member Tags.
func TestPatternNames(t *testing.T) {
	ctx := context.Background()
	f := newPatternFixture(t)
	f.video("scifi", []string{"Harrison Ford"}, []string{"science fiction"})
	f.video("child", []string{"The Rock"}, []string{"space opera"})
	f.video("other", []string{"Theodora", "École"}, []string{"drama"})
	f.video("bare", nil, []string{"École"})

	tagID := func(name string) int64 { return f.id(`SELECT id FROM tags WHERE name = ?`, name) }
	sf, opera := tagID("science fiction"), tagID("space opera")
	if _, err := f.r.SetTagParent(ctx, opera, &sf); err != nil {
		t.Fatal(err)
	}
	if _, err := f.r.AddEntityAlias(ctx, model.EntityTag, sf, "speculative"); err != nil {
		t.Fatal(err)
	}
	ford := f.id(`SELECT id FROM people WHERE name = 'Harrison Ford'`)
	if _, err := f.r.AddEntityAlias(ctx, model.EnrichEntityPerson, ford, "Indy"); err != nil {
		t.Fatal(err)
	}

	tag := func(parts ...string) *query.Cond { return pattern(query.FieldTag, "", parts...) }
	f.checkCond(tag("sci", ""), "scifi", "child")
	f.checkCond(tag("SPEC", ""), "scifi", "child") // alias
	f.checkCond(tag("", "opera"), "child")
	f.checkCond(tag("science f", ""), "scifi", "child")
	f.checkCond(tag("sciencef", "ion"), "scifi", "child")
	f.checkCond(tag("dra ", ""), "other")
	f.checkCond(tag("ÉC", ""), "bare") // stored lower-cased, accents too
	f.checkCond(tag("indy", ""))       // a person's alias, not a Tag's
	f.checkCond(tag("zzz", ""))
	f.checkCond(tag(" ", "")) // a Tag key has no spaces, so no text is left

	person := func(parts ...string) *query.Cond { return pattern(query.FieldPerson, "", parts...) }
	f.checkCond(person("har", ""), "scifi")
	f.checkCond(person("", "ford"), "scifi")
	f.checkCond(person("ind", ""), "scifi") // alias
	f.checkCond(person("harrison   f", ""), "scifi")
	f.checkCond(person("harrisonf", "")) // a person's key keeps its spaces
	f.checkCond(person("the", ""), "child", "other")
	f.checkCond(person("the ", ""), "child")
	f.checkCond(person("Éc", ""), "other")
	f.checkCond(person("zzz", ""))

	f.exec(`INSERT INTO studios (id, name) VALUES (1, 'Paramount'), (2, 'Acme')`)
	f.exec(`INSERT INTO video_studios (video_id, studio_id) SELECT id, 1 FROM videos WHERE title = 'scifi'`)
	f.exec(`INSERT INTO video_studios (video_id, studio_id) SELECT id, 2 FROM videos WHERE title = 'other'`)
	if _, err := f.r.AddEntityAlias(ctx, model.EnrichEntityStudio, 2, "Parable"); err != nil {
		t.Fatal(err)
	}
	studio := func(parts ...string) *query.Cond { return pattern(query.FieldStudio, "", parts...) }
	f.checkCond(studio("param", ""), "scifi")
	f.checkCond(studio("para", ""), "scifi", "other") // a name and an alias
	f.checkCond(studio("zzz", ""))
	f.check(&query.And{Items: []query.Node{person("har", ""), studio("para", "")}}, "person:har* studio:para*", "scifi")

	f.exec(`INSERT INTO categories (id, name) VALUES (1, 'Mood Board')`)
	f.exec(`INSERT INTO category_tags (category_id, tag_id) VALUES (1, ?)`, tagID("drama"))
	category := func(parts ...string) *query.Cond { return pattern(query.FieldCategory, "", parts...) }
	f.checkCond(category("mood b", ""), "other")
	f.checkCond(category("", "dboard"), "other")
	f.checkCond(category("zzz", ""))
}

// Every value is bound, never in the SQL text, and a pattern on a field that takes none
// matches nothing.
func TestPatternBindsValues(t *testing.T) {
	for _, c := range []*query.Cond{
		pattern("title", query.KindText, "typed", "text"), pattern("director", query.KindList, "typed", "text"),
		pattern(query.FieldTag, "", "typed", "text"), pattern(query.FieldPerson, "", "typed", "text"),
		pattern(query.FieldStudio, "", "typed", "text"), pattern(query.FieldCategory, "", "typed", "text"),
	} {
		sql, args := compileExpr(c)
		if strings.Contains(sql, "typed") || strings.Contains(sql, "text") {
			t.Errorf("%s: SQL contains the typed text:\n%s", c.Field, sql)
		}
		if n := strings.Count(sql, "?"); n != len(args) || !slices.Contains(args, any("typed%text")) {
			t.Errorf("%s: %d placeholders, args %v", c.Field, n, args)
		}
	}
	for _, c := range []*query.Cond{
		pattern("title", query.KindGone, "a", ""), pattern("shot", query.KindDate, "a", ""), pattern("rating", query.KindNumber, "a", ""),
		pattern(query.FieldPlaylist, "", "a", ""), pattern(query.FieldYear, "", "a", ""), pattern(query.FieldDuration, "", "a", ""),
	} {
		if sql, args := compileExpr(c); sql != "0" || args != nil {
			t.Errorf("%s (%s) = %s %v, want 0", c.Field, c.Kind, sql, args)
		}
	}
}
