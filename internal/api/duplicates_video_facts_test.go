package api_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"holodex/internal/model"
)

// Duplicate videos by matching file facts (F76 RD10/RD11, HOLODEX-645): the row says which
// signal found the pair, and the compare view names each side's match and whether they differ.
func TestVideoDuplicates_SameFactsReasonAndMatches(t *testing.T) {
	srv, r := videoDupServer(t)
	ctx := context.Background()
	var ids [2]int64
	for i, c := range []struct {
		size        int64
		ext, ptitle string
	}{{44_000_000, "fake:1", "Harbor Lights"}, {43_912_000, "fake:2", "Lakeside"}} {
		id, err := r.UpsertVideo(ctx, &model.Video{
			FilePath: fmt.Sprintf("/m/facts/%d.mkv", i), FileSize: c.size, Title: "file title",
			Duration: 1265, Width: 1920, Height: 1080, VideoCodec: "hevc",
			FileMtime: time.Now().UTC().Truncate(time.Second),
		}, nil)
		if err != nil {
			t.Fatal(err)
		}
		if err := r.UpsertEnrichment(ctx, model.EnrichEntityVideo, id, "fake", c.ext,
			map[string][]string{"title": {c.ptitle}}); err != nil {
			t.Fatal(err)
		}
		ids[i] = id
	}
	a, b := ids[0], ids[1]
	// A second, shared-match pair whose facts differ (3840 vs 1920 wide).
	sa, sb := seedMatchedPair(t, r, "shared")
	base := srv.URL + "/api/v1/owner/duplicates/videos"

	_, body := getJSONTok(t, base, "tok")
	rows := map[[2]int64]map[string]any{}
	for _, it := range body["items"].([]any) {
		row := it.(map[string]any)
		key := [2]int64{int64(row["a"].(map[string]any)["id"].(float64)), int64(row["b"].(map[string]any)["id"].(float64))}
		rows[key] = row
	}
	if len(rows) != 2 {
		t.Fatalf("rows = %v, want the facts pair and the shared pair", body["items"])
	}
	facts := rows[[2]int64{a, b}]
	if facts["same_facts"] != true || facts["shared_match"] != false {
		t.Errorf("facts row signals = %v/%v, want same_facts only", facts["same_facts"], facts["shared_match"])
	}
	// No shared item, so no shared title: the row falls back to the first file's resolved
	// title, which here is its own (no decision pins the provider's).
	if facts["title"] != "file title" {
		t.Errorf("facts row title = %v, want the first file's resolved title", facts["title"])
	}
	shared := rows[[2]int64{sa, sb}]
	if shared["shared_match"] != true || shared["same_facts"] != false {
		t.Errorf("shared row signals = %v/%v, want shared_match only", shared["shared_match"], shared["same_facts"])
	}
	if counts := body["counts"].(map[string]any); counts["video"] != float64(2) {
		t.Errorf("video lane count = %v, want 2", counts["video"])
	}

	code, cmp := getJSONTok(t, fmt.Sprintf("%s/%d/%d", base, a, b), "tok")
	if code != http.StatusOK || cmp["matches_differ"] != true {
		t.Fatalf("compare = %d, matches_differ = %v, want 200 and true", code, cmp["matches_differ"])
	}
	for side, want := range map[string]string{"a": "Harbor Lights", "b": "Lakeside"} {
		ms := cmp[side].(map[string]any)["matches"].([]any)
		if len(ms) != 1 || ms[0].(map[string]any)["title"] != want || ms[0].(map[string]any)["provider"] == "" {
			t.Errorf("side %s matches = %v, want one labelled match titled %q", side, ms, want)
		}
	}
	// The shared pair also disagrees on a second provider: it still shares a match, so the
	// panel must not contradict its "same provider match" row.
	for i, id := range []int64{sa, sb} {
		if err := r.UpsertEnrichment(ctx, model.EnrichEntityVideo, id, "other", fmt.Sprintf("other:%d", i),
			map[string][]string{"title": {"x"}}); err != nil {
			t.Fatal(err)
		}
	}
	_, cmp = getJSONTok(t, fmt.Sprintf("%s/%d/%d", base, sa, sb), "tok")
	if cmp["matches_differ"] != false {
		t.Errorf("shared pair matches_differ = %v, want false", cmp["matches_differ"])
	}

	// Keep one works on a pair found only by its facts.
	if code, _ := postTok(t, base+"/keep", "tok", map[string]any{"keep_id": a, "trash_id": b}); code != http.StatusOK {
		t.Fatalf("keep one on a facts pair = %d, want 200", code)
	}
}
