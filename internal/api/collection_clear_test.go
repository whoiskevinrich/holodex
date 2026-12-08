package api_test

import (
	"context"
	"net/http"
	"slices"
	"testing"
	"time"

	"holodex/internal/model"
)

// Writing and removing a collection (HOLODEX-660, films-entity.md P0-7):
// collection now has a file write target, and it joins the clear allowlist, so a
// clear stores a standing empty decision that survives a re-scan, and writing it
// deletes the write target plus every file source.
func TestCollectionClear_Lifecycle(t *testing.T) {
	env := clearServer(t, "fields:\n"+
		"  - canonical: title\n    label: Title\n    sources: [file:title]\n"+
		"  - canonical: collection\n    label: Collection\n    sources: [file:Album, file:Collection]\n")
	seed := func() int64 {
		id, err := env.r.UpsertVideo(context.Background(), &model.Video{
			FilePath: "/m/c.mp4", FileSize: 1, Title: "C", Container: "MP4",
			FileMtime: time.Now().UTC().Truncate(time.Second),
		}, []model.ExtraMetadata{{SourceKey: "Album", Value: "Night Shift"}})
		if err != nil {
			t.Fatalf("seed: %v", err)
		}
		return id
	}
	id := seed()
	dec := env.srv.URL + "/api/v1/media/" + itoa(id) + "/fields/collection/decision"
	wb := env.srv.URL + "/api/v1/media/" + itoa(id) + "/writeback"

	if f := resolvedField(t, env.srv, id, "collection"); f["write_target"] != "QuickTime:Album" {
		t.Fatalf("write_target before clear = %v, want QuickTime:Album", f["write_target"])
	}
	if code := sendDecision(t, http.MethodPut, dec, "", map[string]any{"source": "manual", "clear": true}); code != http.StatusNoContent {
		t.Fatalf("clear collection: want 204, got %d", code)
	}
	f := resolvedField(t, env.srv, id, "collection")
	if vals, _ := f["values"].([]any); len(vals) != 0 {
		t.Fatalf("values = %v, want none", vals)
	}
	if d, _ := f["decision"].(map[string]any); d["source"] != "manual" || d["standing"] != true {
		t.Fatalf("decision = %v, want a standing manual clear", d)
	}
	if f["write_target"] != "QuickTime:Album" {
		t.Fatalf("write_target = %v, want QuickTime:Album", f["write_target"])
	}

	// A re-scan of the same file keeps it removed.
	seed()
	if vals, _ := resolvedField(t, env.srv, id, "collection")["values"].([]any); len(vals) != 0 {
		t.Fatalf("re-scan brought the collection back: %v", vals)
	}

	if code, _ := rawRequest(t, http.MethodPost, wb, map[string]any{"fields": []map[string]any{{"field": "collection", "clear": true}}}); code != http.StatusAccepted {
		t.Fatalf("clear write: want 202, got %d", code)
	}
	env.drain(t)
	var got []string
	for _, w := range env.writes("/m/c.mp4") {
		if !w.Delete {
			t.Fatalf("clear wrote a value: %+v", w)
		}
		got = append(got, w.TagName)
	}
	if want := []string{"Album", "Collection"}; !slices.Equal(got, want) {
		t.Fatalf("deleted tags = %v, want %v", got, want)
	}
}

// A removal beats an attached film without detaching it (films-entity.md P0-7,
// HOLODEX-660): the clear is a standing decision, and the film stays a candidate
// the owner can re-pick.
func TestCollectionClear_BeatsAttachedFilm(t *testing.T) {
	srv, videoID, filmID := filmDecisionServer(t)
	base := srv.URL + "/api/v1/media/" + itoa(videoID) + "/fields/collection/decision"

	if vals, _ := resolvedField(t, srv, videoID, "collection")["values"].([]any); len(vals) != 1 || vals[0] != "Dune" {
		t.Fatalf("film default = %v, want [Dune]", vals)
	}
	if code := sendDecision(t, http.MethodPut, base, "", map[string]any{"source": "manual", "clear": true}); code != http.StatusNoContent {
		t.Fatalf("clear collection: want 204, got %d", code)
	}
	f := resolvedField(t, srv, videoID, "collection")
	if vals, _ := f["values"].([]any); len(vals) != 0 {
		t.Fatalf("values after clear = %v, want none", vals)
	}
	film := "provider:film:" + itoa(filmID)
	found := false
	cands, _ := f["candidates"].([]any)
	for _, c := range cands {
		if m, _ := c.(map[string]any); m["source"] == film {
			found = true
		}
	}
	if !found {
		t.Fatalf("film candidate gone after clear: %v", cands)
	}
	if code := sendDecision(t, http.MethodPut, base, "", map[string]string{"source": film}); code != http.StatusNoContent {
		t.Fatalf("re-pick film: want 204, got %d", code)
	}
	if vals, _ := resolvedField(t, srv, videoID, "collection")["values"].([]any); len(vals) != 1 || vals[0] != "Dune" {
		t.Fatalf("re-picking the film = %v, want [Dune]", vals)
	}
}
