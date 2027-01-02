package api_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
)

// HOLODEX-726 / testing-strategy §74: what a visitor gets when the value a page shows is
// missing, can't be read, or hasn't reached the stored index yet.

func (e *rvEnv) suppress(t *testing.T, id int64, field, value string) {
	t.Helper()
	if code, _ := postTok(t, e.srv.URL+"/api/v1/media/"+itoa(id)+"/curation", "s3cret",
		map[string]string{"field": field, "value": value, "action": "suppress"}); code != http.StatusNoContent {
		t.Fatalf("suppress %s = %d", field, code)
	}
}

// While a changed video waits to be indexed again, a visitor is neither offered its old
// value nor finds it by one, and the other videos still answer.
func TestMappedFilters_VisitorSkipsOutOfDate(t *testing.T) {
	e := newShownEnv(t, "")
	v1 := e.titled(t, "/m/1.mkv", "One", tag("Album", "Old Film"), tag("Director", "Removed One"))
	e.titled(t, "/m/2.mkv", "Two", tag("Album", "Kept Film"), tag("Director", "Kept One"))
	e.facets(t, "s3cret") // both are indexed
	// A public playlist that leaves out another's videos must not let the old value back in.
	playlist := func(query string) int64 {
		t.Helper()
		code, body := postTok(t, e.srv.URL+"/api/v1/playlists", "s3cret", map[string]any{"name": query, "query": query, "visibility": "public"})
		if code >= 300 {
			t.Fatalf("playlist %s = %d %v", query, code, body)
		}
		return int64(body["playlist"].(map[string]any)["id"].(float64))
	}
	changed := playlist("collection=" + url.QueryEscape("New Film"))
	others := playlist("expr=" + url.QueryEscape(fmt.Sprintf("-playlist:%d", changed)))
	found := func(id int64, token string) int {
		t.Helper()
		code, body := getJSONTok(t, e.srv.URL+"/api/v1/playlists/"+itoa(id), token)
		if code != http.StatusOK {
			t.Fatalf("playlist %d = %d %v", id, code, body)
		}
		return int(body["total"].(float64))
	}

	check := func(when string) {
		t.Helper()
		got := e.facets(t, "")
		if got["collection"] != "Kept Film=1" || got["director"] != "Kept One=1" {
			t.Errorf("%s: a visitor is offered %v", when, got)
		}
		for _, tc := range []struct {
			param, value string
			want         int
		}{
			{"collection", "Old Film", 0}, {"director", "Removed One", 0}, {"collection", "Kept Film", 1},
			{"expr", `collection:"Old Film"`, 0}, {"expr", `collection:"Kept Film"`, 1},
		} {
			if n := e.filtered(t, tc.param, tc.value, ""); n != tc.want {
				t.Errorf("%s: a visitor's %s=%s found %d, want %d", when, tc.param, tc.value, n, tc.want)
			}
		}
		if n := found(others, ""); n != 1 {
			t.Errorf("%s: a visitor's playlist without New Film has %d, want 1", when, n)
		}
		// The owner's reads leave nothing out, so a list saved from one is complete.
		if n := e.filtered(t, "collection", "Old Film", "s3cret"); n != 1 {
			t.Errorf("%s: the owner's Old Film found %d, want 1", when, n)
		}
		if n := found(others, "s3cret"); n != 2 {
			t.Errorf("%s: the owner's playlist without New Film has %d, want 2", when, n)
		}
		if n := len(e.ids(t, "updated:>2000-01-01", "")); n != 2 {
			t.Errorf("%s: a query that reads no shown value found %d, want 2", when, n)
		}
	}

	e.h.SetBootDrain(true)
	e.replace(t, v1, "collection", "New Film")
	e.suppress(t, v1, "director", "Removed One")
	check("the boot re-score is running")
	e.h.SetBootDrain(false)

	e.exec(t, `CREATE TRIGGER stuck BEFORE DELETE ON completeness_dirty BEGIN SELECT RAISE(ABORT, 'stuck'); END`)
	check("the drain fails")
	e.exec(t, `DROP TRIGGER stuck`)
	if n := e.filtered(t, "collection", "New Film", ""); n != 1 {
		t.Errorf("recovered: New Film found %d, want 1", n)
	}
}

// visitorTitleReads are the reads that give a visitor v1's title.
func (e *rvEnv) visitorTitleReads(t *testing.T) (v1 int64, paths []string) {
	t.Helper()
	ctx := context.Background()
	v1 = e.titled(t, "/m/1.mkv", "Original alpha")
	v2 := e.titled(t, "/m/2.mkv", "Beta")
	for _, id := range []int64{v1, v2} {
		linkPeople(t, e.repo, id, "Person One")
	}
	fid, err := e.repo.CreateFilm(ctx, "Film One", 2024)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.repo.AttachFilmVideo(ctx, fid, v1, nil, false); err != nil {
		t.Fatal(err)
	}
	return v1, []string{"/media/" + itoa(v1), "/media/" + itoa(v2) + "/related", "/media", "/search?q=original", "/films/" + itoa(fid)}
}

func (e *rvEnv) wantNoOriginal(t *testing.T, when string, paths []string) {
	t.Helper()
	for _, p := range paths {
		code, body := getTok(t, e.srv.URL+"/api/v1"+p, "")
		b, _ := json.Marshal(body)
		if strings.Contains(string(b), "Original") {
			t.Errorf("%s: %s = %d sends the file's title: %s", when, p, code, b)
		}
	}
}

// With no title to show, a visitor gets the file's, as the page draws it: the owner's choice
// (SEC-21). The owner removed the title, or chose a source that has none now.
func TestVisitorReads_NoTitleToShow(t *testing.T) {
	for when, change := range map[string]func(*testing.T, *rvEnv, int64){
		"removed": func(t *testing.T, e *rvEnv, id int64) { e.suppress(t, id, "title", "Original alpha") },
		"chosen source is empty": func(t *testing.T, e *rvEnv, id int64) {
			if err := e.repo.SetDecision(context.Background(), "video", id, "title", "provider:fake", ""); err != nil {
				t.Fatal(err)
			}
		},
	} {
		t.Run(when, func(t *testing.T) {
			e := newShownEnv(t, "")
			v1, paths := e.visitorTitleReads(t)
			change(t, e, v1)
			for _, p := range paths {
				code, body := getTok(t, e.srv.URL+"/api/v1"+p, "")
				if b, _ := json.Marshal(body); code != http.StatusOK || !strings.Contains(string(b), "Original alpha") {
					t.Errorf("%s = %d, want the file's title: %s", p, code, b)
				}
			}
		})
	}
}

// The owner replaced the title, and a table that says so can't be read.
func TestVisitorReads_TitleReadFails(t *testing.T) {
	for _, table := range []string{"entity_enrichment", "metadata_curation", "field_source_decisions", "film_videos"} {
		t.Run(table, func(t *testing.T) {
			e := newShownEnv(t, "")
			v1, paths := e.visitorTitleReads(t)
			if table != "film_videos" { // then it's whether a film gives the title that can't be read
				e.replace(t, v1, "title", "Shown alpha")
			}
			e.exec(t, `ALTER TABLE `+table+` RENAME TO gone`)
			e.wantNoOriginal(t, table+" unreadable", paths)
			code, body := postTok(t, e.srv.URL+"/api/v1/media/brief", "", map[string]any{"ids": []int64{v1}})
			if strings.Contains(fmt.Sprint(body), "Original") {
				t.Errorf("/media/brief = %d sends the file's title: %v", code, body)
			}
		})
	}
}

// HOLODEX-728: the values offered after `director:` come from the same index, and this read
// never drains it, so a value removed a moment ago is still there.
func TestQueryValues_VisitorSkipsOutOfDate(t *testing.T) {
	e := newShownEnv(t, "")
	v1 := e.titled(t, "/m/1.mkv", "One", tag("Director", "Removed One"))
	e.titled(t, "/m/2.mkv", "Two", tag("Director", "Kept One"))
	e.facets(t, "s3cret") // both are indexed
	offered := func(token string) string {
		t.Helper()
		code, body := getJSONTok(t, e.srv.URL+"/api/v1/query/values?field=director&q=one", token)
		if code != http.StatusOK {
			t.Fatalf("values = %d %v", code, body)
		}
		return fmt.Sprint(body["values"])
	}
	if got := offered(""); got != "[Kept One Removed One]" {
		t.Fatalf("before the removal a visitor is offered %s", got)
	}
	e.suppress(t, v1, "director", "Removed One")
	if got := offered(""); got != "[Kept One]" {
		t.Errorf("after the removal a visitor is offered %s", got)
	}
	if got := offered("s3cret"); got != "[Kept One Removed One]" {
		t.Errorf("after the removal the owner is offered %s", got)
	}
}

// HOLODEX-728: `person:( … )` reads the people's index. While a credited person waits to be
// indexed again, a visitor doesn't find their videos by the old value, nor through a NOT.
func TestPersonCondition_VisitorSkipsOutOfDate(t *testing.T) {
	f := newPersonFixture(t)
	e := f.e
	all := []int64{f.v1, f.v2, f.v3, f.v4, f.v5, f.v6, f.v7, f.v8}
	withOne := []int64{f.v1, f.v2, f.v4} // P One's videos
	rest := []int64{f.v3, f.v5, f.v6, f.v7, f.v8}
	e.want(t, `person:(nationality:iceland)`, withOne...) // everyone is indexed
	playlist := func(query string) int64 {
		t.Helper()
		code, body := postTok(t, e.srv.URL+"/api/v1/playlists", "s3cret", map[string]any{"name": query, "query": query, "visibility": "public"})
		if code >= 300 {
			t.Fatalf("playlist %s = %d %v", query, code, body)
		}
		return int64(body["playlist"].(map[string]any)["id"].(float64))
	}
	french := playlist("expr=" + url.QueryEscape("person:(nationality:france)"))

	check := func(when string) {
		t.Helper()
		for _, tc := range []struct {
			expr           string
			visitor, owner []int64
		}{
			{`person:(nationality:iceland)`, nil, withOne},
			{`-person:(nationality:iceland)`, rest, rest},
			{`-person:(nationality:france)`, rest, all},
			{fmt.Sprintf(`-playlist:%d`, french), rest, all},
			{`person:(age:25)`, []int64{f.v8}, []int64{f.v8}},
			{`-person:(tag:zzz*)`, all, all}, // a person's Tags aren't in the index
		} {
			if got := e.ids(t, tc.expr, ""); !slices.Equal(got, tc.visitor) {
				t.Errorf("%s: a visitor's %s = %v, want %v", when, tc.expr, got, tc.visitor)
			}
			if got := e.ids(t, tc.expr, "s3cret"); !slices.Equal(got, tc.owner) {
				t.Errorf("%s: the owner's %s = %v, want %v", when, tc.expr, got, tc.owner)
			}
		}
	}

	e.h.SetBootDrain(true)
	e.enrich(t, "person", personByName(t, e.repo, "P One"), "fake", map[string][]string{"nationality": {"France"}})
	check("the boot re-score is running")
	e.h.SetBootDrain(false)

	e.exec(t, `CREATE TRIGGER stuck BEFORE DELETE ON completeness_dirty BEGIN SELECT RAISE(ABORT, 'stuck'); END`)
	check("the drain fails")
	e.exec(t, `DROP TRIGGER stuck`)
	if got := e.ids(t, `person:(nationality:france)`, ""); !slices.Equal(got, withOne) {
		t.Errorf("recovered: France = %v, want %v", got, withOne)
	}
}
