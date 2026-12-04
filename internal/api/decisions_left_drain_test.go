package api_test

import (
	"context"
	"net/http"
	"net/url"
	"slices"
	"testing"

	"holodex/internal/model"
	"holodex/internal/query"
	"holodex/internal/repo"
)

// undecidedFields reads one video's entity_field_state rows that carry F91's undecided flag.
func (e *rvEnv) undecidedFields(t *testing.T, id int64) map[string]bool {
	t.Helper()
	rows, err := e.db.Query(`SELECT field_key FROM entity_field_state WHERE entity_type = 'video' AND entity_id = ? AND undecided = 1`, id)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			t.Fatal(err)
		}
		out[k] = true
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// fileTitle reads the file candidate the detail page offers for a video's title.
func (e *rvEnv) fileTitle(t *testing.T, id int64) string {
	t.Helper()
	for _, r := range e.detail(t, "media/"+itoa(id))["resolved"].([]any) {
		m := r.(map[string]any)
		if m["canonical"] != "title" {
			continue
		}
		for _, c := range m["candidates"].([]any) {
			if c := c.(map[string]any); c["source"] == "file" {
				return c["value"].(string)
			}
		}
	}
	t.Fatalf("video %d: no file title candidate", id)
	return ""
}

// TestDrainWritesUndecided (F91 P0-1, P0-2): through the real drain, a provider title that
// differs from the file's sets undecided; a standing decision, an agreeing provider and no
// provider leave it clear; and deciding the field clears it on the next drain.
func TestDrainWritesUndecided(t *testing.T) {
	e := newWritePathEnv(t)
	e.h.SetFilmsEnabled(true) // Film values are offered only with Films on
	ctx := context.Background()

	differs := e.video(t, "/m/differs.mkv")
	decided := e.video(t, "/m/decided.mkv")
	removed := e.video(t, "/m/removed.mkv")
	agrees := e.video(t, "/m/agrees.mkv")
	unlinked := e.video(t, "/m/unlinked.mkv")

	// RD10: removing the file's title is the owner's decision, though no source was chosen.
	if err := e.repo.SetCuration(ctx, "video", removed, "title", e.fileTitle(t, removed), repo.CurationSuppress); err != nil {
		t.Fatal(err)
	}
	for _, v := range []int64{differs, decided, removed} {
		if err := e.repo.UpsertEnrichment(ctx, "video", v, "fake", "x", map[string][]string{"title": {"Provider Title"}}); err != nil {
			t.Fatal(err)
		}
	}
	if err := e.repo.UpsertEnrichment(ctx, "video", agrees, "fake", "x", map[string][]string{"title": {e.fileTitle(t, agrees)}}); err != nil {
		t.Fatal(err)
	}
	if err := e.repo.SetDecision(ctx, "video", decided, "title", "file", ""); err != nil {
		t.Fatal(err)
	}
	// RD7: a Film's value counts on a video with no provider link of its own.
	viaFilm := e.video(t, "/m/viafilm.mkv")
	film, err := e.repo.CreateFilm(ctx, "Film Name", 2020)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.repo.AttachFilmVideo(ctx, film, viaFilm, nil, true); err != nil { // a full film offers its title
		t.Fatal(err)
	}

	e.ids(t, `has:title`, "s3cret") // drains every dirty video

	want := map[int64]bool{differs: true, decided: false, removed: false, agrees: false, unlinked: false, viaFilm: true}
	names := map[int64]string{differs: "differs", decided: "decided", removed: "file value removed", agrees: "agrees", unlinked: "unlinked", viaFilm: "via film"}
	for v, w := range want {
		if got := e.undecidedFields(t, v)["title"]; got != w {
			t.Errorf("%s: title undecided = %v, want %v", names[v], got, w)
		}
	}

	// Deciding the field is a decision change, so the trigger re-dirties it and the next read clears it.
	if err := e.repo.SetDecision(ctx, "video", differs, "title", "provider:fake", ""); err != nil {
		t.Fatal(err)
	}
	e.ids(t, `has:title`, "s3cret")
	if e.undecidedFields(t, differs)["title"] {
		t.Error("differs: title still undecided after the owner chose a source")
	}
}

// TestDecisionsCondition (F91 P0-4): `decisions:` compares the count, drains first, composes
// with NOT, and is owner-only. A video with nothing offered reads as 0, linked or not.
func TestDecisionsCondition(t *testing.T) {
	e := newWritePathEnv(t)
	ctx := context.Background()

	// Title is the one field in this mapping a provider and the file can both offer, so 1 is the most.
	two := e.video(t, "/m/two.mkv")
	one := e.video(t, "/m/one.mkv")
	settled := e.video(t, "/m/settled.mkv")
	plain := e.video(t, "/m/plain.mkv")
	for _, v := range []int64{two, one, settled} {
		if err := e.repo.UpsertEnrichment(ctx, "video", v, "fake", "x", map[string][]string{"title": {"Provider Title"}}); err != nil {
			t.Fatal(err)
		}
	}
	if err := e.repo.SetDecision(ctx, "video", settled, "title", "file", ""); err != nil {
		t.Fatal(err)
	}

	if n := len(e.undecidedFields(t, two)); n != 0 {
		t.Fatalf("the cache was filled before any read: %d rows", n)
	}
	e.want(t, `decisions:>0`, sortedIDs(two, one)...) // the first read drains
	e.want(t, `decisions:>=2`)
	e.want(t, `decisions:0`, sortedIDs(settled, plain)...)
	e.want(t, `-decisions:>0`, sortedIDs(settled, plain)...)
	e.want(t, `decisions:1..3 -title:one`, two)

	if code, _ := getJSONTok(t, e.srv.URL+"/api/v1/media/ids?expr="+url.QueryEscape(`decisions:>0`), ""); code != http.StatusUnauthorized {
		t.Errorf("visitor decisions: = %d, want 401", code)
	}
}

func sortedIDs(ids ...int64) []int64 { slices.Sort(ids); return ids }

// TestPlaylistReadShowsCurrentDecisions (F91 P0-2): a playlist read drains before it stamps
// the count, so a card there is current even when nothing else has read since a decision.
func TestPlaylistReadShowsCurrentDecisions(t *testing.T) {
	e := newWritePathEnv(t)
	ctx := context.Background()
	v := e.video(t, "/m/v.mkv")
	if err := e.repo.UpsertEnrichment(ctx, "video", v, "fake", "x", map[string][]string{"title": {"Provider Title"}}); err != nil {
		t.Fatal(err)
	}
	p, err := e.repo.CreatePlaylist(ctx, "Mine", "", "private", nil, []int64{v})
	if err != nil {
		t.Fatal(err)
	}
	left := func() int {
		t.Helper()
		code, body := getJSONTok(t, e.srv.URL+"/api/v1/playlists/"+itoa(p.ID), "s3cret")
		if code != http.StatusOK {
			t.Fatalf("playlist read: %d %v", code, body)
		}
		d := body["items"].([]any)[0].(map[string]any)["decisions"].(map[string]any)
		return int(d["left"].(float64))
	}
	if n := left(); n != 1 {
		t.Errorf("before the decision: left = %d, want 1", n)
	}
	if err := e.repo.SetDecision(ctx, "video", v, "title", "file", ""); err != nil {
		t.Fatal(err)
	}
	if n := left(); n != 0 {
		t.Errorf("after the decision: left = %d, want 0", n)
	}
}

// TestVisitorDecisionsRefusedAtEveryEntryPoint (F91 P0-7, §45 A5/A6): `decisions:` and Most to
// decide are refused for a visitor wherever F90's has: is: /media, /query/parse, and a smart
// playlist, which can't be made public while it uses either, and which reads as owner_only if
// it was forced public anyway.
func TestVisitorDecisionsRefusedAtEveryEntryPoint(t *testing.T) {
	e := newFSEnv(t)
	base := e.srv.URL + "/api/v1"
	expr := url.QueryEscape("decisions:>0")
	if code, _ := getJSONTok(t, base+"/media?expr="+expr, ""); code != http.StatusUnauthorized {
		t.Errorf("visitor /media decisions: = %d, want 401", code)
	}
	code, body := getJSONTok(t, base+"/query/parse?expr="+expr, "")
	if qe, _ := body["query_error"].(map[string]any); code != http.StatusUnauthorized || qe["code"] != query.CodeOwnerOnly {
		t.Errorf("visitor /query/parse decisions: = %d %v, want 401 %s", code, body, query.CodeOwnerOnly)
	}
	if code, body := getJSONTok(t, base+"/query/parse?expr="+expr, "s3cret"); code != http.StatusOK {
		t.Errorf("owner /query/parse decisions: = %d %v", code, body)
	}

	byCond := namedSmart(t, base, "To decide", "decisions:>0", nil)
	bySort := namedSmart(t, base, "Sorted", "title:a", map[string]any{"sort": repo.SortDecisionsDesc})
	for _, id := range []int64{byCond, bySort} {
		setVisibility(t, base, id, "public", http.StatusBadRequest)
	}

	public := model.PlaylistPublic
	for _, id := range []int64{byCond, bySort} {
		if err := e.repo.UpdatePlaylist(context.Background(), id, repo.PlaylistPatch{Visibility: &public}); err != nil {
			t.Fatal(err)
		}
		code, body := getJSONTok(t, base+"/playlists/"+itoa(id), "")
		if kinds := staleKinds(body); code != http.StatusOK || len(kinds) != 1 || kinds[0] != "owner_only" || len(body["items"].([]any)) != 0 {
			t.Errorf("visitor on forced-public playlist %d: %d stale %v items %v", id, code, body["stale_refs"], body["items"])
		}
	}
}

// TestRelatedShelvesCarryDecisions (F91 P0-6, P0-7): the media page's related shelves carry
// the summary for the owner, as the grid does, and never for a visitor. (The Film page's
// scenes take the same lookup; its routes mount only with Films on at startup.)
func TestRelatedShelvesCarryDecisions(t *testing.T) {
	e := newWritePathEnv(t)
	ctx := context.Background()
	scene := e.video(t, "/m/scene.mkv")
	if err := e.repo.UpsertEnrichment(ctx, "video", scene, "fake", "x", map[string][]string{"title": {"Provider Title"}}); err != nil {
		t.Fatal(err)
	}
	other := e.video(t, "/m/other.mkv")
	name := "Shared Tag"
	for _, v := range []int64{scene, other} {
		if _, err := e.db.Exec(`INSERT INTO tags (name) VALUES (?) ON CONFLICT DO NOTHING`, name); err != nil {
			t.Fatal(err)
		}
		if _, err := e.db.Exec(`INSERT INTO video_tags (video_id, tag_id, source) SELECT ?, id, 'manual' FROM tags WHERE name = ?`, v, name); err != nil {
			t.Fatal(err)
		}
	}

	relatedItem := func(token string) map[string]any {
		t.Helper()
		code, body := getJSONTok(t, e.srv.URL+"/api/v1/media/"+itoa(other)+"/related", token)
		if code != http.StatusOK {
			t.Fatalf("related read: %d %v", code, body)
		}
		items := body["tag"].(map[string]any)["items"].([]any)
		if len(items) == 0 {
			t.Fatal("related tag shelf is empty: the fixture doesn't exercise it")
		}
		return items[0].(map[string]any)
	}
	if d, _ := relatedItem("s3cret")["decisions"].(map[string]any); d == nil || d["left"].(float64) != 1 {
		t.Errorf("owner related item decisions = %v, want 1 left", d)
	}
	if _, ok := relatedItem("")["decisions"]; ok {
		t.Error("visitor related item carries decisions")
	}
}

// TestMostToDecideSortAndPayload (F91 P0-3, P0-5, P0-7): Most to decide puts every video with
// decisions left first, ties in the default newest-first order whatever the link state; each
// owner item carries its count and link state; a visitor is refused the sort and never sees
// the summary.
func TestMostToDecideSortAndPayload(t *testing.T) {
	e := newWritePathEnv(t)
	ctx := context.Background()

	oldLinked := e.video(t, "/m/a.mkv")
	settled := e.video(t, "/m/b.mkv") // linked, 0 left
	plain := e.video(t, "/m/d.mkv")   // unlinked, 0 left: ties with settled whatever the link
	newLinked := e.video(t, "/m/e.mkv")
	for _, v := range []int64{oldLinked, settled, newLinked} {
		if err := e.repo.UpsertEnrichment(ctx, "video", v, "fake", "x", map[string][]string{"title": {"Provider Title"}}); err != nil {
			t.Fatal(err)
		}
	}
	if err := e.repo.SetDecision(ctx, "video", settled, "title", "file", ""); err != nil {
		t.Fatal(err)
	}

	code, body := getJSONTok(t, e.srv.URL+"/api/v1/media?sort=decisions_desc", "s3cret")
	if code != 200 {
		t.Fatalf("owner media: %d %v", code, body)
	}
	type summary struct {
		left int
		link string
	}
	var order []int64
	got := map[int64]summary{}
	for _, it := range body["items"].([]any) {
		m := it.(map[string]any)
		id := int64(m["id"].(float64))
		order = append(order, id)
		d, _ := m["decisions"].(map[string]any)
		if d == nil {
			t.Fatalf("owner item %d has no decisions summary", id)
		}
		got[id] = summary{int(d["left"].(float64)), d["link"].(string)}
	}
	// The two with 1 left newest first, then the two with 0 newest first, linked or not.
	if want := []int64{newLinked, oldLinked, plain, settled}; !slices.Equal(order, want) {
		t.Errorf("decisions_desc order = %v, want %v", order, want)
	}
	want := map[int64]summary{
		oldLinked: {1, "linked"}, newLinked: {1, "linked"}, settled: {0, "linked"}, plain: {0, "unlinked"},
	}
	for id, w := range want {
		if got[id] != w {
			t.Errorf("video %d summary = %+v, want %+v", id, got[id], w)
		}
	}

	if code, _ := getJSONTok(t, e.srv.URL+"/api/v1/media?sort=decisions_desc", ""); code != http.StatusUnauthorized {
		t.Errorf("visitor decisions_desc: %d, want 401", code)
	}
	code, body = getJSONTok(t, e.srv.URL+"/api/v1/media", "")
	if code != 200 {
		t.Fatalf("visitor media: %d", code)
	}
	for _, it := range body["items"].([]any) {
		if _, ok := it.(map[string]any)["decisions"]; ok {
			t.Errorf("visitor item carries decisions: %v", it)
		}
	}
}
