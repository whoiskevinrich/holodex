package api_test

import (
	"context"
	"net/http"
	"slices"
	"testing"
	"time"

	"holodex/internal/model"
)

// Removing a part (HOLODEX-659, media-parts.md RD8a): part joins the clear
// allowlist, so a clear stores a standing empty decision that survives a
// re-scan, and writing it deletes the write target plus every file source.
func TestPartClear_Lifecycle(t *testing.T) {
	env := clearServer(t, "fields:\n"+
		"  - canonical: title\n    label: Title\n    sources: [file:title]\n"+
		"  - canonical: part\n    label: Part\n    sources: [file:PartNumber, file:DiskNumber, filename:part]\n")
	seed := func() int64 {
		id, err := env.r.UpsertVideo(context.Background(), &model.Video{
			FilePath: "/m/p.mkv", FileSize: 1, Title: "P", Container: "Matroska",
			FileMtime: time.Now().UTC().Truncate(time.Second),
		}, []model.ExtraMetadata{{SourceKey: "PartNumber", Value: "2"}})
		if err != nil {
			t.Fatalf("seed: %v", err)
		}
		return id
	}
	id := seed()
	dec := env.srv.URL + "/api/v1/media/" + itoa(id) + "/fields/part/decision"
	wb := env.srv.URL + "/api/v1/media/" + itoa(id) + "/writeback"

	if code := sendDecision(t, http.MethodPut, dec, "", map[string]any{"source": "manual", "clear": true}); code != http.StatusNoContent {
		t.Fatalf("clear part: want 204, got %d", code)
	}
	f := resolvedField(t, env.srv, id, "part")
	if vals, _ := f["values"].([]any); len(vals) != 0 {
		t.Fatalf("values = %v, want none", vals)
	}
	if d, _ := f["decision"].(map[string]any); d["source"] != "manual" || d["standing"] != true {
		t.Fatalf("decision = %v, want a standing manual clear", d)
	}
	if f["write_target"] != "PART_NUMBER" {
		t.Fatalf("write_target = %v, want PART_NUMBER", f["write_target"])
	}

	// A re-scan of the same file keeps it removed.
	seed()
	if vals, _ := resolvedField(t, env.srv, id, "part")["values"].([]any); len(vals) != 0 {
		t.Fatalf("re-scan brought the part back: %v", vals)
	}

	if code, _ := rawRequest(t, http.MethodPost, wb, map[string]any{"fields": []map[string]any{{"field": "part", "clear": true}}}); code != http.StatusAccepted {
		t.Fatalf("clear write: want 202, got %d", code)
	}
	env.drain(t)
	var got []string
	for _, w := range env.writes("/m/p.mkv") {
		if !w.Delete {
			t.Fatalf("clear wrote a value: %+v", w)
		}
		got = append(got, w.TagName)
	}
	if want := []string{"PART_NUMBER", "PartNumber", "DiskNumber"}; !slices.Equal(got, want) {
		t.Fatalf("deleted tags = %v, want %v", got, want)
	}
}
