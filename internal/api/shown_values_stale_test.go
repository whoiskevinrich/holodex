package api_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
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

// HOLODEX-729: the owner replaced, removed, promoted or attached a provider's values on a
// person, studio, film or video, and a table that says so can't be read. Every replaced value
// starts with "Old".
func TestVisitorReads_EntityFieldReadFails(t *testing.T) {
	ctx := context.Background()
	for _, entity := range []string{"person", "studio", "film", "video"} {
		tables := []string{"entity_enrichment", "metadata_curation", "field_source_decisions"}
		if entity != "film" { // a film has neither
			tables = append(tables, "field_promotions", "field_claims")
		}
		if entity == "video" { // TestVisitorReads_TitleReadFails has the others
			tables = tables[3:]
		}
		for _, table := range tables {
			t.Run(entity+"/"+table, func(t *testing.T) {
				e := newRVEnv(t)
				v := e.video(t, "/m/1.mkv")
				var id int64
				var paths []string
				replaced, removed := "country", "description"
				switch entity {
				case "person":
					linkPeople(t, e.repo, v, "Person One")
					id = personByName(t, e.repo, "Person One")
					replaced, removed = "nationality", "bio"
					paths = []string{"/people/" + itoa(id), "/people/" + itoa(id) + "/card"}
				case "studio":
					if err := e.repo.ReconcileVideoStudios(ctx, v, []string{"Studio One"}, nil); err != nil {
						t.Fatal(err)
					}
					if err := e.db.QueryRow(`SELECT id FROM studios WHERE name = 'Studio One'`).Scan(&id); err != nil {
						t.Fatal(err)
					}
					paths = []string{"/studios/" + itoa(id), "/studios/" + itoa(id) + "/card"}
				case "video":
					id, replaced, removed = v, "title", "director"
					paths = []string{"/media/" + itoa(id)}
				case "film":
					var err error
					if id, err = e.repo.CreateFilm(ctx, "Film One", 2024); err != nil {
						t.Fatal(err)
					}
					replaced = "release_date"
					paths = []string{"/films/" + itoa(id)}
				}
				e.enrich(t, entity, id, "fake", map[string][]string{
					replaced: {"Old one"}, removed: {"Old two"}, "stage_note": {"Old three"}, "other_name": {"Old four"}})
				must := func(err error) {
					t.Helper()
					if err != nil {
						t.Fatal(err)
					}
				}
				must(e.repo.SetDecision(ctx, entity, id, replaced, "manual", "New one"))
				must(e.repo.SetCuration(ctx, entity, id, removed, "Old two", "suppress"))
				if entity == "film" {
					must(e.repo.UpsertEnrichment(ctx, entity, id, "fake", "x", map[string][]string{replaced: {"Old one"}, removed: {"Old two"}}))
				} else {
					must(e.repo.SetPromotion(ctx, entity, "stage_note", "Stage note", "", "", 0))
					must(e.repo.SetDecision(ctx, entity, id, "stage_note", "manual", "New three"))
					must(e.repo.SetClaim(ctx, entity, "fake", "other_name", replaced))
				}

				read := func(path, token string) (int, string) {
					t.Helper()
					code, body := getTok(t, e.srv.URL+"/api/v1"+path, token)
					b, _ := json.Marshal(body)
					return code, string(b)
				}
				if table != "field_promotions" && table != "field_claims" { // a good read would cache those two
					for _, path := range paths {
						if code, body := read(path, ""); code != http.StatusOK || strings.Contains(body, "Old") {
							t.Fatalf("before: %s = %d %s", path, code, body)
						}
					}
				}
				e.exec(t, `ALTER TABLE `+table+` RENAME TO gone`)
				for _, path := range paths {
					if code, body := read(path, ""); code != http.StatusInternalServerError || strings.Contains(body, "Old") {
						t.Errorf("a visitor's %s = %d %s", path, code, body)
					}
					// The owner's person page needs these tables for its tag mappings too.
					if code, body := read(path, "s3cret"); code != http.StatusOK && path != "/people/"+itoa(id) {
						t.Errorf("the owner's %s = %d %s", path, code, body)
					}
				}
			})
		}
	}
}

// HOLODEX-729: a film's year is stored from its release date, once, so it is never taken
// from a date the owner replaced.
func TestFilmYear_NotFilledWhenChoicesUnreadable(t *testing.T) {
	ctx := context.Background()
	e := newRVEnv(t)
	id, err := e.repo.CreateFilm(ctx, "Film One", 0)
	if err != nil {
		t.Fatal(err)
	}
	e.enrich(t, "film", id, "fake", map[string][]string{"release_date": {"1990-01-01"}})
	if err := e.repo.SetDecision(ctx, "film", id, "release_date", "manual", "2001-01-01"); err != nil {
		t.Fatal(err)
	}
	year := func() (y int) {
		t.Helper()
		if err := e.db.QueryRow(`SELECT COALESCE(year, 0) FROM films WHERE id = ?`, id).Scan(&y); err != nil {
			t.Fatal(err)
		}
		return y
	}
	e.exec(t, `ALTER TABLE field_source_decisions RENAME TO gone`)
	e.h.SyncFilmYear(ctx, id)
	if y := year(); y != 0 {
		t.Errorf("year = %d, filled from the replaced date", y)
	}
	e.exec(t, `ALTER TABLE gone RENAME TO field_source_decisions`)
	e.h.SyncFilmYear(ctx, id)
	if y := year(); y != 2001 {
		t.Errorf("year = %d, want 2001", y)
	}
}

// hiddenTags is a video whose file names two genres the owner hid: "Old one" is a later alias
// of a tag taken off it, so the removal's own spellings don't have it, and "Old two" is denied.
func (e *rvEnv) hiddenTags(t *testing.T) int64 {
	t.Helper()
	ctx := context.Background()
	if err := os.WriteFile(e.mpath, []byte(rvMappings+
		"  - canonical: genres\n    label: Genres\n    merge: true\n    sources: [file:Genre]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := e.store.Reload(); err != nil {
		t.Fatal(err)
	}
	v := e.video(t, "/m/1.mkv", tag("Genre", "Old one"), tag("Genre", "Old two"))
	removed, err := e.repo.AttachTagToVideo(ctx, v, "First tag")
	if err != nil {
		t.Fatal(err)
	}
	if err := e.repo.DetachTagFromVideo(ctx, v, removed.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.repo.AddEntityAlias(ctx, "tag", removed.ID, "Old one"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.repo.DenyTag(ctx, "Old two"); err != nil {
		t.Fatal(err)
	}
	return v
}

// HOLODEX-729: the tags the owner took off a video or denied are left out of its genres when
// the page is built, so a visitor doesn't get them while either list can't be read.
func TestVisitorReads_RemovedTagsReadFails(t *testing.T) {
	for _, table := range []string{"video_tag_removals", "denied_tags"} {
		t.Run(table, func(t *testing.T) {
			e := newRVEnv(t)
			v := e.hiddenTags(t)
			read := func(token string) (int, string) {
				t.Helper()
				code, body := getTok(t, e.srv.URL+"/api/v1/media/"+itoa(v), token)
				b, _ := json.Marshal(body)
				return code, string(b)
			}
			if code, body := read(""); code != http.StatusOK || strings.Contains(body, "Old") {
				t.Fatalf("before: %d %s", code, body)
			}
			e.exec(t, `ALTER TABLE `+table+` RENAME TO gone`)
			if code, body := read(""); code != http.StatusInternalServerError || strings.Contains(body, "Old") {
				t.Errorf("a visitor's page = %d %s", code, body)
			}
			if code, body := read("s3cret"); code != http.StatusOK {
				t.Errorf("the owner's page = %d %s", code, body)
			}
		})
	}
}

// HOLODEX-731: a table behind the shown values can't be read while the index is brought up to
// date. The entity keeps waiting, so visitors' filters leave it out (SEC-8), and no hidden
// value, each starting with "Old", is stored. It recovers once the table can be read.
func TestDrain_StopsWhenShownValuesUnreadable(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct{ entity, table string }{
		{"video", "video_tag_removals"}, {"video", "denied_tags"},
		{"video", "field_promotions"}, {"video", "field_claims"},
		{"person", "field_promotions"}, {"person", "field_claims"},
		{"studio", "field_promotions"}, {"studio", "field_claims"},
	} {
		t.Run(tc.entity+"/"+tc.table, func(t *testing.T) {
			e := newRVEnv(t)
			id := e.hiddenTags(t)
			must := func(err error) {
				t.Helper()
				if err != nil {
					t.Fatal(err)
				}
			}
			target := "title"
			switch tc.entity {
			case "person":
				linkPeople(t, e.repo, id, "Person One")
				id, target = personByName(t, e.repo, "Person One"), "nationality"
			case "studio":
				must(e.repo.ReconcileVideoStudios(ctx, id, []string{"Studio One"}, nil))
				must(e.db.QueryRow(`SELECT id FROM studios WHERE name = 'Studio One'`).Scan(&id))
				target = "country"
			}
			e.enrich(t, tc.entity, id, "fake", map[string][]string{"stage_note": {"Old three"}, "other_name": {"Old four"}})
			must(e.repo.SetPromotion(ctx, tc.entity, "stage_note", "Stage note", "", "", 0))
			must(e.repo.SetDecision(ctx, tc.entity, id, "stage_note", "manual", "New three"))
			must(e.repo.SetClaim(ctx, tc.entity, "fake", "other_name", target))
			must(e.repo.SetDecision(ctx, tc.entity, id, target, "manual", "New four"))

			drain := func() (waiting bool, old string) {
				t.Helper()
				<-e.h.DrainCompletenessInBackground(ctx)
				must(e.db.QueryRow(`SELECT EXISTS (SELECT 1 FROM completeness_dirty WHERE entity_type = ? AND entity_id = ?)`,
					tc.entity, id).Scan(&waiting))
				must(e.db.QueryRow(`SELECT COALESCE(group_concat(f || value), '') FROM (SELECT field_key || '=' AS f, value FROM resolved_values
					UNION ALL SELECT field_key || '=', value FROM person_resolved_values) WHERE value LIKE 'Old%'`).Scan(&old))
				return waiting, old
			}
			e.exec(t, `ALTER TABLE `+tc.table+` RENAME TO gone`)
			if waiting, old := drain(); !waiting || old != "" {
				t.Errorf("unreadable: waiting = %v, stored %q", waiting, old)
			}
			e.exec(t, `ALTER TABLE gone RENAME TO `+tc.table)
			if waiting, old := drain(); waiting || old != "" {
				t.Errorf("readable again: waiting = %v, stored %q", waiting, old)
			}
		})
	}
}
