package api_test

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"holodex/internal/fieldsource"
	"holodex/internal/model"
	"holodex/internal/repo"
	"holodex/internal/thumbnail"
)

// fieldState is one entity_field_state row.
type fieldState struct{ shown, enriched bool }

func (e *rvEnv) fieldStates(t *testing.T, entityType string, id int64) map[string]fieldState {
	t.Helper()
	rows, err := e.db.Query(`SELECT field_key, shown, enriched FROM entity_field_state WHERE entity_type = ? AND entity_id = ?`, entityType, id)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := map[string]fieldState{}
	for rows.Next() {
		var k string
		var s fieldState
		if err := rows.Scan(&k, &s.shown, &s.enriched); err != nil {
			t.Fatal(err)
		}
		out[k] = s
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// pageShows reads, from a detail response's resolved[] rows, the fields the page displays a
// value for: a row with at least one non-empty value. Auto-registered and computed rows are
// display-only extras the cache never covers (F90 caches mapped value fields), so they're left
// out. The Poster row is keyed as the cache keys it, and the automatic thumbnail is not a
// poster (F90 P0-2): the page presents it as the video's frame, not as a chosen poster.
func pageShows(t *testing.T, body map[string]any) map[string]bool {
	t.Helper()
	rows, _ := body["resolved"].([]any)
	out := map[string]bool{}
	for _, r := range rows {
		m := r.(map[string]any)
		if m["auto_registered"] == true || m["computed"] == true {
			continue
		}
		vals, _ := m["values"].([]any)
		if !slices.ContainsFunc(vals, func(v any) bool { s, _ := v.(string); return s != "" }) {
			continue
		}
		key := m["canonical"].(string)
		if key == fieldsource.LocalField {
			ws, _ := m["winning_source"].(string) // "local:automatic:poster_url"
			if fieldsource.Local(strings.TrimSuffix(ws, ":"+key)) == fieldsource.LocalAutomatic {
				continue
			}
			key = "poster"
		}
		out[key] = true
	}
	return out
}

// detail GETs one entity's detail response as the owner, the read the page makes.
func (e *rvEnv) detail(t *testing.T, path string) map[string]any {
	t.Helper()
	code, body := getJSONTok(t, e.srv.URL+"/api/v1/"+path, "s3cret")
	if code != http.StatusOK {
		t.Fatalf("GET %s: %d %v", path, code, body)
	}
	return body
}

// checkCacheEqualsPage is the oracle: over every field either side names, the cache's shown
// equals whether the page displays it. The cache stores a row only for a field that is shown,
// enriched or undecided (F91), so a missing row reads as not shown. The caller pins a few cases of what the page
// shows, which keeps the oracle from passing vacuously.
func (e *rvEnv) checkCacheEqualsPage(t *testing.T, entityType string, id int64, page map[string]bool) {
	t.Helper()
	cache := e.fieldStates(t, entityType, id)
	keys := map[string]bool{}
	for k := range cache {
		keys[k] = true
	}
	for k := range page {
		keys[k] = true
	}
	for k := range keys {
		if cache[k].shown != page[k] {
			t.Errorf("%s %d %s: cache shown=%v, page shows=%v", entityType, id, k, cache[k].shown, page[k])
		}
	}
}

// §44.4 R1, P0-2/P0-4: the cache equals the page. After one drain, for every fixture video,
// person and studio and every field the cache covers, shown is what that entity's detail
// response displays. The fixture is §44's V1–V10 (V6, linked only through its Film, is a
// matched: case with no shown field of its own and is covered by A2), P1–P3 and S1–S3, plus
// a removed value, a cleared field and an owner's upload.
//
// V3's decision is on title: director is person-linked, which the mapping always makes a
// merged list whose sources union and take no decision, so a replace field carries the case.
func TestFieldStateCacheEqualsThePage(t *testing.T) {
	e := newWritePathEnv(t)
	ctx := context.Background()
	base := e.srv.URL + "/api/v1"
	enrich := func(entityType string, id int64, fields map[string][]string) {
		t.Helper()
		if err := e.repo.UpsertEnrichment(ctx, entityType, id, "fake", "x", fields); err != nil {
			t.Fatal(err)
		}
	}

	v1 := e.video(t, "/m/v1.mkv", tag("Director", "Ann Lee"))
	v2 := e.video(t, "/m/v2.mkv")
	enrich("video", v2, map[string][]string{"director": {"Bo Chan"}})
	v3 := e.video(t, "/m/v3.mkv", tag("Director", "Ann Lee"))
	enrich("video", v3, map[string][]string{"director": {"Cy Dunn"}, "title": {"Provider Title"}})
	if err := e.repo.SetDecision(ctx, "video", v3, "title", "file", ""); err != nil {
		t.Fatal(err)
	}
	v4 := e.video(t, "/m/v4.mkv", tag("Cast", "Gil Tan"))
	v5 := e.video(t, "/m/v5.mkv")
	v7 := e.video(t, "/m/v7.mkv")
	e.holdSlot(t, v7, "automatic")
	v8 := e.video(t, "/m/v8.mkv")
	cover := thumbnail.SlotPath(filepath.Join(filepath.Dir(e.mpath), "thumbnails"), v8, thumbnail.SlotFile)
	if err := os.MkdirAll(filepath.Dir(cover), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cover, []byte("jpeg-cover"), 0o644); err != nil {
		t.Fatal(err)
	}
	v9 := e.video(t, "/m/v9.mkv", tag("Year", "sometime"))
	v10 := e.video(t, "/m/v10.mkv", tag("Publisher", "Acme"))
	if _, err := e.db.Exec(`INSERT INTO facet_not_applicable (entity_type, entity_id, canonical_field, created_at) VALUES ('video', ?, 'director', '2026-11-11T00:00:00Z')`, v10); err != nil {
		t.Fatal(err)
	}
	removed := e.video(t, "/m/rm.mkv", tag("Cast", "Hal Roy"), tag("Year", "2001"))
	if err := e.repo.SetCuration(ctx, "video", removed, "actors", "Hal Roy", repo.CurationSuppress); err != nil {
		t.Fatal(err)
	}
	cleared := e.video(t, "/m/cl.mkv", tag("Year", "1999"))
	if err := e.repo.SetDecision(ctx, "video", cleared, "release_date", "manual", ""); err != nil {
		t.Fatal(err)
	}
	uploaded := e.video(t, "/m/up.mkv")
	e.holdSlot(t, uploaded, "automatic")
	e.holdSlot(t, uploaded, "upload")
	videos := []int64{v1, v2, v3, v4, v5, v7, v8, v9, v10, removed, cleared, uploaded}

	// People and studios are drained only while credited on an active video.
	named := func(table, name string) int64 {
		t.Helper()
		var id int64
		if err := e.db.QueryRow(`INSERT INTO `+table+` (name) VALUES (?) RETURNING id`, name).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	p1, p2, p3 := named("people", "Ann Lee"), named("people", "Bo Chan"), named("people", "Cy Dunn")
	for p, v := range map[int64]int64{p1: v1, p2: v2, p3: v3} {
		if _, err := e.db.Exec(`INSERT INTO video_people (video_id, person_id, role) VALUES (?, ?, 'director')`, v, p); err != nil {
			t.Fatal(err)
		}
	}
	enrich(model.EnrichEntityPerson, p1, map[string][]string{"birthdate": {"1970-01-02"}})
	if code, body := uploadImage(t, base+"/people/"+itoa(p3)+"/image", "s3cret", "headshot", pngUpload(t, 64, 64)); code/100 != 2 {
		t.Fatalf("headshot: %d %v", code, body)
	}
	s1, s2, s3 := named("studios", "Acme"), named("studios", "Bolt"), named("studios", "Crest")
	for s, v := range map[int64]int64{s1: v10, s2: v4, s3: v5} {
		if _, err := e.db.Exec(`INSERT INTO video_studios (video_id, studio_id) VALUES (?, ?)`, v, s); err != nil {
			t.Fatal(err)
		}
	}
	enrich(model.EnrichEntityStudio, s1, map[string][]string{"description": {"A studio."}})
	if code := uploadStudioImage(t, e.srv, "s3cret", s3, model.StudioImageLogo, tinyJPEG(t)); code/100 != 2 {
		t.Fatalf("studio logo: %d", code)
	}

	e.ids(t, `has:director`, "s3cret") // drains every dirty entity

	shows := map[string]map[int64]map[string]bool{"video": {}, "person": {}, "studio": {}}
	for _, v := range videos {
		page := pageShows(t, e.detail(t, "media/"+itoa(v)))
		e.checkCacheEqualsPage(t, "video", v, page)
		shows["video"][v] = page
	}
	for _, p := range []int64{p1, p2, p3} {
		body := e.detail(t, "people/"+itoa(p))
		page := pageShows(t, body)
		// The headshot is an asset, not a field value: the page shows it when its role is present.
		if roles, _ := body["images"].(map[string]any)["roles"].(map[string]any); roles != nil {
			if hs, _ := roles[model.PersonImageHeadshot].(map[string]any); hs["present"] == true {
				page["photo"] = true
			}
		}
		e.checkCacheEqualsPage(t, "person", p, page)
		shows["person"][p] = page
	}
	for _, s := range []int64{s1, s2, s3} {
		body := e.detail(t, "studios/"+itoa(s))
		page := pageShows(t, body)
		// Branding is any of the studio's image roles the page renders.
		st := body["studio"].(map[string]any)
		for _, k := range []string{"icon_url", "logo_url", "poster_url"} {
			if u, _ := st[k].(string); u != "" {
				page["branding"] = true
			}
		}
		e.checkCacheEqualsPage(t, "studio", s, page)
		shows["studio"][s] = page
	}

	// The oracle isn't vacuous: the cases §44 names read as the strategy says.
	pin := func(entityType string, id int64, key string, want bool) {
		t.Helper()
		if got := shows[entityType][id][key]; got != want {
			t.Errorf("%s %d: page shows %s = %v, want %v", entityType, id, key, got, want)
		}
	}
	pin("video", v1, "director", true)
	pin("video", v2, "director", true)
	pin("video", v4, "director", false)
	pin("video", v5, "director", false)
	pin("video", v7, "poster", false) // V7: only the automatic thumbnail
	pin("video", v8, "poster", true)  // V8: the file's cover art
	pin("video", uploaded, "poster", true)
	pin("video", v9, "release_date", true) // V9: malformed, but it displays
	pin("video", v10, "director", false)   // V10: not applicable, no value
	pin("video", removed, "actors", false)
	pin("video", cleared, "release_date", false)
	pin("person", p1, "birthdate", true)
	pin("person", p2, "birthdate", false)
	pin("person", p3, "photo", true) // P3: headshot only
	pin("person", p3, "birthdate", false)
	pin("person", p2, "photo", false)
	pin("studio", s1, "description", true)
	pin("studio", s2, "description", false)
	pin("studio", s3, "branding", true) // S3: a branding image
	pin("studio", s1, "branding", false)

	// V3: provider-1's title is stored, so enriched, but the owner's decision shows the file's.
	if got := e.fieldStates(t, "video", v3)["title"]; got != (fieldState{shown: true, enriched: true}) {
		t.Errorf("v3 title state = %+v, want shown and enriched", got)
	}
	for _, r := range e.detail(t, "media/"+itoa(v3))["resolved"].([]any) {
		if m := r.(map[string]any); m["canonical"] == "title" {
			if vals := m["values"].([]any); len(vals) != 1 || vals[0] != "v3.mkv" {
				t.Errorf("v3 shows title %v, want the file's", vals)
			}
		}
	}
	// S1 is linked and S2 not: a declared provider's data is enriched, absence is not.
	if got := e.fieldStates(t, "studio", s1)["description"]; !got.enriched {
		t.Errorf("s1 description state = %+v, want enriched", got)
	}
	if got := e.fieldStates(t, "studio", s2)["description"]; got.enriched {
		t.Errorf("s2 description state = %+v, want not enriched", got)
	}
}
