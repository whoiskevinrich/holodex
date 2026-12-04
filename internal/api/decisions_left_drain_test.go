package api_test

import (
	"context"
	"testing"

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
