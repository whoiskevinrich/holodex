package api_test

import (
	"context"
	"net/http"
	"testing"

	"holodex/internal/repo"
)

// trashOne moves the video at path to Trash.
func trashOne(t *testing.T, r *repo.Repo, path string) {
	t.Helper()
	ctx := context.Background()
	st, ok, err := r.StatByPath(ctx, path)
	if err != nil || !ok {
		t.Fatalf("stat %s: ok=%v err=%v", path, ok, err)
	}
	if err := r.SoftDelete(ctx, st.ID); err != nil {
		t.Fatalf("trash %s: %v", path, err)
	}
}

// TestTagHiddenCountsOwnerOnly: the hidden counts (HOLODEX-657) reach the owner on the
// tag detail and the /tags list, and never a visitor.
func TestTagHiddenCountsOwnerOnly(t *testing.T) {
	srv, r := identityServer(t, "s3cret")
	seedTagVideo(t, r, "/m/a.mkv", "Noir")
	seedTagVideo(t, r, "/m/b.mkv", "Noir")
	noir := tagID(t, r, "Noir")
	trashOne(t, r, "/m/b.mkv")

	detail := srv.URL + "/api/v1/tags/" + itoa(noir)
	_, body := getTok(t, detail, "s3cret")
	tag, _ := body["tag"].(map[string]any)
	if n, _ := tag["trashed_count"].(float64); n != 1 {
		t.Errorf("owner trashed_count = %v, want 1", tag["trashed_count"])
	}
	if n, _ := tag["file_tagged_count"].(float64); n != 2 {
		t.Errorf("owner file_tagged_count = %v, want 2", tag["file_tagged_count"])
	}

	_, body = getTok(t, detail, "")
	tag, _ = body["tag"].(map[string]any)
	for _, k := range []string{"missing_count", "trashed_count", "file_tagged_count"} {
		if _, present := tag[k]; present {
			t.Errorf("visitor detail carries %s = %v", k, tag[k])
		}
	}

	_, body = getTok(t, srv.URL+"/api/v1/tags", "")
	items, _ := body["items"].([]any)
	for _, it := range items {
		if m, _ := it.(map[string]any); m["trashed_count"] != nil {
			t.Errorf("visitor list carries trashed_count = %v", m["trashed_count"])
		}
	}
	_, body = getTok(t, srv.URL+"/api/v1/tags", "s3cret")
	items, _ = body["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("owner list items = %d, want 1 (body %v)", len(items), body)
	}
	if m, _ := items[0].(map[string]any); m["trashed_count"] != float64(1) {
		t.Errorf("owner list trashed_count = %v, want 1", m["trashed_count"])
	}
}

// TestTagDeleteEndpoint covers DELETE /tags/{id} (HOLODEX-657): gating, not-found,
// delete, and ?deny=1.
func TestTagDeleteEndpoint(t *testing.T) {
	srv, r := identityServer(t, "s3cret")
	seedTagVideo(t, r, "/m/a.mkv", "Noir", "Heist")
	noir := tagID(t, r, "Noir")
	heist := tagID(t, r, "Heist")
	url := func(id int64) string { return srv.URL + "/api/v1/tags/" + itoa(id) }
	ctx := context.Background()

	if code := sendTok(t, http.MethodDelete, url(noir), ""); code != http.StatusUnauthorized {
		t.Errorf("no-token = %d, want 401", code)
	}
	if code := sendTok(t, http.MethodDelete, url(999999), "s3cret"); code != http.StatusNotFound {
		t.Errorf("unknown tag = %d, want 404", code)
	}
	if code := sendTok(t, http.MethodDelete, url(noir), "s3cret"); code != http.StatusNoContent {
		t.Fatalf("delete = %d, want 204", code)
	}
	if code, _ := getTok(t, url(noir), "s3cret"); code != http.StatusNotFound {
		t.Errorf("deleted tag GET = %d, want 404", code)
	}
	if denied, _ := r.IsTagDenied(ctx, "Noir"); denied {
		t.Error("plain delete denied the name")
	}

	if code := sendTok(t, http.MethodDelete, url(heist)+"?deny=1", "s3cret"); code != http.StatusNoContent {
		t.Fatalf("delete+deny = %d, want 204", code)
	}
	if denied, err := r.IsTagDenied(ctx, "Heist"); err != nil || !denied {
		t.Errorf("deny=1 left the name undenied (err %v)", err)
	}
}
