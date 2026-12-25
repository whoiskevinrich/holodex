package api_test

import (
	"context"
	"net/http"
	"net/url"
	"slices"
	"testing"

	"holodex/internal/model"
	"holodex/internal/query"
)

// F87 P0-15 (testing-strategy §56): `tag` inside `person:( … )` end to end, over
// newPersonFixture's people. P One (36) is a stand-up, a child of comedian; P Older (45) is
// a comedian; P Three (59) is a musician. v5, which credits nobody, has comedian as a video.

type personTagFixture struct {
	*personFixture
	tag map[string]int64
}

func newPersonTagFixture(t *testing.T) *personTagFixture {
	t.Helper()
	f := &personTagFixture{newPersonFixture(t), map[string]int64{}}
	ctx := context.Background()
	for _, name := range []string{"comedian", "stand-up", "musician", "comet"} {
		res, err := f.e.db.Exec(`INSERT INTO tags (name) VALUES (?)`, name)
		if err != nil {
			t.Fatal(err)
		}
		f.tag[name], _ = res.LastInsertId()
	}
	parent := f.tag["comedian"]
	if _, err := f.e.repo.SetTagParent(ctx, f.tag["stand-up"], &parent); err != nil {
		t.Fatal(err)
	}
	if _, err := f.e.repo.AddEntityAlias(ctx, model.EntityTag, parent, "funny person"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.e.db.Exec(`INSERT INTO video_tags (video_id, tag_id) VALUES (?, ?)`, f.v5, parent); err != nil {
		t.Fatal(err)
	}
	return f
}

func (f *personTagFixture) tagPeople(t *testing.T) {
	t.Helper()
	for person, tag := range map[string]string{"P One": "stand-up", "P Older": "comedian", "P Three": "musician"} {
		f.tagPerson(t, person, tag)
	}
}

func (f *personTagFixture) tagPerson(t *testing.T, person, tag string) {
	t.Helper()
	if _, err := f.e.repo.AttachTagToPerson(context.Background(), personByName(t, f.e.repo, person), tag); err != nil {
		t.Fatal(err)
	}
}

// A plain `tag:`, in every spelling a query has, answers the same before and after a person
// is given that Tag.
func TestPersonTagLeavesVideoTagAlone(t *testing.T) {
	f := newPersonTagFixture(t)
	exprs := []string{`tag:comedian`, `tag:"funny person"`, `tag:com*`, `comedian`, `-tag:comedian`, `person:"P Older" tag:comedian`}
	var before [][]int64
	for _, x := range exprs {
		before = append(before, f.e.ids(t, x, ""))
	}
	if !slices.Equal(before[0], []int64{f.v5}) {
		t.Fatalf("tag:comedian = %v, want the one tagged video", before[0])
	}
	f.tagPeople(t)
	for i, x := range exprs {
		if got := f.e.ids(t, x, ""); !slices.Equal(got, before[i]) {
			t.Errorf("%s = %v after tagging people, was %v", x, got, before[i])
		}
	}
}

// Every way of naming the Tag, for the owner and a visitor alike: a descendant counts, and
// the video's own Tag (v5) never does.
func TestPersonTagMatches(t *testing.T) {
	f := newPersonTagFixture(t)
	f.tagPeople(t)
	comedians := []int64{f.v1, f.v2, f.v4, f.v8}
	for _, tc := range []struct {
		expr string
		want []int64
	}{
		{`person:(tag:comedian)`, comedians},
		{`person:(tag:` + itoa(f.tag["comedian"]) + `)`, comedians},
		{`person:(tag:"Funny Person")`, comedians},
		{`person:(tag:stand-up)`, []int64{f.v1, f.v2, f.v4}},
		{`person:(tag:come*)`, comedians},
		{`person:(tag:funny*)`, comedians},
		{`person:(tag:*up)`, []int64{f.v1, f.v2, f.v4}},
		{`person:(tag:zzz*)`, nil},
		{`person:(tag:" "*x)`, nil},
		{`person:(tag:comet)`, nil},

		// One bracket is one person; two may be two people.
		{`person:(tag:comedian age:<40)`, []int64{f.v1, f.v2, f.v4}},
		{`person:(tag:comedian) person:(age:<40)`, comedians},
		{`person:(tag:comedian tag:musician)`, nil},
		{`person:(tag:comedian) person:(tag:musician)`, []int64{f.v1, f.v4}},
		{`person:(tag:musician OR tag:stand-up)`, []int64{f.v1, f.v2, f.v4}},

		// Nobody has it, against somebody doesn't.
		{`-person:(tag:comedian)`, []int64{f.v3, f.v5, f.v6, f.v7}},
		{`person:(-tag:comedian)`, []int64{f.v1, f.v3, f.v4, f.v6, f.v7, f.v8}},

		{`tag:comedian OR person:(tag:musician)`, []int64{f.v1, f.v4, f.v5}},
		{`tag:comedian person:(tag:comedian)`, nil},
	} {
		for _, token := range []string{"s3cret", ""} {
			if got := f.e.ids(t, tc.expr, token); !slices.Equal(got, tc.want) && len(got)+len(tc.want) > 0 {
				t.Errorf("token %q: %s = %v, want %v", token, tc.expr, got, tc.want)
			}
		}
	}
}

// The parse names the Tag for the chip, and an unknown name is refused at its offset with
// fixes only from the Tags people have.
func TestPersonTagParse(t *testing.T) {
	f := newPersonTagFixture(t)
	f.tagPeople(t)
	parse := func(expr string) (int, map[string]any) {
		t.Helper()
		return getJSONTok(t, f.e.srv.URL+"/api/v1/query/parse?expr="+url.QueryEscape(expr), "")
	}
	code, body := parse(`person:(tag:"funny person")`)
	id := itoa(f.tag["comedian"])
	if code != http.StatusOK || body["canonical"] != "person:(tag:"+id+")" {
		t.Fatalf("parse = %d %v", code, body)
	}
	inner := body["tree"].(map[string]any)["items"].([]any)[0].(map[string]any)
	if inner["label"] != "comedian" || inner["field"] != "tag" || inner["owner_only"] != nil {
		t.Errorf("chip = %v, want the Tag's name and no key", inner)
	}

	for expr, want := range map[string][]any{`person:(tag:comed)`: {"comedian"}, `person:(tag:come)`: {"comedian"}, `tag:come`: {"comedian", "comet"}} {
		code, body = parse(expr)
		qe, _ := body["query_error"].(map[string]any)
		if code != http.StatusBadRequest || qe["code"] != query.CodeUnknownName {
			t.Fatalf("%s = %d %v, want an unknown name", expr, code, body)
		}
		got, _ := qe["suggestions"].([]any)
		if len(got) != len(want) {
			t.Errorf("%s suggests %v, want %v", expr, got, want)
			continue
		}
		for _, w := range want {
			if !slices.Contains(got, w) {
				t.Errorf("%s suggests %v, want %v", expr, got, want)
			}
		}
	}
}

// A public smart playlist holds the condition by id, so a rename and a merge both keep it
// matching for a visitor; deleting the Tag makes it out of date rather than empty.
func TestPersonTagSmartPlaylist(t *testing.T) {
	f := newPersonTagFixture(t)
	f.tagPeople(t)
	ctx := context.Background()
	comedian, musician := f.tag["comedian"], f.tag["musician"]
	plURL, id := smartAs(t, f.e.srv.URL+"/api/v1", "s3cret", "expr="+url.QueryEscape(`person:(tag:musician)`), map[string]any{"visibility": "public"})
	check := func(when, wantExpr string, want ...int64) {
		t.Helper()
		if got := storedQuery(t, f.e.db, id).String; got != "expr="+url.QueryEscape(wantExpr) {
			t.Errorf("%s: stored %q, want %q", when, got, wantExpr)
		}
		_, body := getJSONTok(t, plURL, "")
		got := numIDs(body["ids"])
		slices.Sort(got)
		if !slices.Equal(got, want) || len(staleKinds(body)) != 0 {
			t.Errorf("%s: ids %v stale %v, want %v", when, got, body["stale_refs"], want)
		}
	}
	check("saved", "person:(tag:"+itoa(musician)+")", f.v1, f.v4)

	if _, err := f.e.repo.RenameEntity(ctx, model.EntityTag, musician, "singer"); err != nil {
		t.Fatal(err)
	}
	check("renamed", "person:(tag:"+itoa(musician)+")", f.v1, f.v4)

	if _, err := f.e.repo.MergeEntitiesWithAffectedVideos(ctx, model.EntityTag, comedian, musician); err != nil {
		t.Fatal(err)
	}
	check("merged", "person:(tag:"+itoa(comedian)+")", f.v1, f.v2, f.v4, f.v8)

	if _, err := f.e.db.Exec(`DELETE FROM tags WHERE id = ?`, comedian); err != nil {
		t.Fatal(err)
	}
	_, body := getJSONTok(t, plURL, "s3cret")
	if refs, _ := body["stale_refs"].([]any); len(refs) != 1 || len(numIDs(body["ids"])) != 0 {
		t.Errorf("deleted Tag: stale %v ids %v", body["stale_refs"], body["ids"])
	}
}

// Suggestions are the Tags people have, each with how many, and nothing about anyone the
// People list hides.
func TestPersonTagSuggestions(t *testing.T) {
	f := newPersonTagFixture(t)
	f.tagPeople(t)
	f.tagPerson(t, "P Young", "comedian")
	f.tagPerson(t, "P Four", "secret")
	if _, err := f.e.db.Exec(`UPDATE videos SET deleted_at = '2026-01-01T00:00:00Z' WHERE id = ?`, f.v3); err != nil {
		t.Fatal(err)
	}
	// More than a search's worth of Tags nobody has, sorting first.
	for _, c := range "abcdefghijklmnopqrstuvwxyz" {
		if _, err := f.e.db.Exec(`INSERT INTO tags (name) VALUES (?)`, "com a"+string(c)); err != nil {
			t.Fatal(err)
		}
	}
	type row struct {
		name   string
		people float64
	}
	suggest := func(q string) []row {
		t.Helper()
		code, body := getJSONTok(t, f.e.srv.URL+"/api/v1/query/person-tags?q="+url.QueryEscape(q), "")
		if code != http.StatusOK {
			t.Fatalf("person-tags %q = %d %v", q, code, body)
		}
		out := []row{}
		for _, raw := range body["tags"].([]any) {
			m := raw.(map[string]any)
			n, _ := m["people_count"].(float64)
			out = append(out, row{m["name"].(string), n})
		}
		return out
	}
	for q, want := range map[string][]row{
		"":         {{"comedian", 2}, {"musician", 1}, {"stand-up", 1}},
		"com":      {{"comedian", 2}},
		"funny pe": {{"comedian", 2}}, // the alias
		"comet":    {},
		"secret":   {}, // only a hidden person has it
		`"`:        {},
	} {
		if got := suggest(q); !slices.Equal(got, want) {
			t.Errorf("suggestions for %q = %v, want %v", q, got, want)
		}
	}

	// A name match comes before an alias match.
	if _, err := f.e.repo.AddEntityAlias(context.Background(), model.EntityTag, f.tag["comedian"], "stage act"); err != nil {
		t.Fatal(err)
	}
	if got := suggest("sta"); len(got) != 2 || got[0].name != "stand-up" || got[1].name != "comedian" {
		t.Errorf("suggestions for sta = %v, want stand-up then comedian", got)
	}
}

// The help lists `tag` once with the Person fields, with the share of people who have a Tag,
// even when a provider's own `tag` key is promoted on people.
func TestPersonTagInHelp(t *testing.T) {
	f := newPersonTagFixture(t)
	f.tagPeople(t)
	f.tagPerson(t, "P One", "musician") // two Tags, one person
	if err := f.e.repo.SetPromotion(context.Background(), model.EnrichEntityPerson, "tag", "Provider tag", "", "", 0); err != nil {
		t.Fatal(err)
	}
	for _, token := range []string{"s3cret", ""} {
		got := f.e.helpFields(t, token)["person:tag"]
		if !got.hasCoverage || got.known != 3 || got.of != 7 || got.ownerOnly {
			t.Errorf("token %q: person tag = %+v, want known for 3 of 7", token, got)
		}
	}
	f.e.want(t, `person:(tag:comedian)`, f.v1, f.v2, f.v4, f.v8)
}
