package api_test

import (
	"context"
	"net/http"
	"slices"
	"testing"
	"time"

	"holodex/internal/model"
)

// toDecideFields reads the fields a video's detail marks to_decide (HOLODEX-675).
func toDecideFields(t *testing.T, body map[string]any) map[string]bool {
	t.Helper()
	out := map[string]bool{}
	for _, r := range body["resolved"].([]any) {
		m := r.(map[string]any)
		if m["to_decide"] == true {
			out[m["canonical"].(string)] = true
		}
	}
	return out
}

// TestDetailMarksTheCountedFields (HOLODEX-675, F91 P0-8, testing-strategy §45 A6): the owner's
// media detail marks to_decide on exactly the fields the drain counts, so the writeback dialog's
// To decide group equals the list's count. A provider-only poster and a director the file has no
// value for are offered but never counted; a decided title isn't either. A visitor sees no mark.
func TestDetailMarksTheCountedFields(t *testing.T) {
	e := newWritePathEnv(t)
	ctx := context.Background()

	differs := e.video(t, "/m/differs.mkv")
	decided := e.video(t, "/m/decided.mkv")
	agrees := e.video(t, "/m/agrees.mkv")
	plain := e.video(t, "/m/plain.mkv")
	offer := map[string][]string{
		"title":      {"Provider Title"},
		"director":   {"Jane Roe"},                         // the file has no Director: a fill, not a conflict
		"poster_url": {"http://fake:9100/poster/one.jpg"}, // an image never counts (RD9)
	}
	for _, v := range []int64{differs, decided} {
		if err := e.repo.UpsertEnrichment(ctx, "video", v, "fake", "x", offer); err != nil {
			t.Fatal(err)
		}
	}
	if err := e.repo.UpsertEnrichment(ctx, "video", agrees, "fake", "x", map[string][]string{"title": {e.fileTitle(t, agrees)}}); err != nil {
		t.Fatal(err)
	}
	if err := e.repo.SetDecision(ctx, "video", decided, "title", "file", ""); err != nil {
		t.Fatal(err)
	}
	e.ids(t, `has:title`, "s3cret") // drains every dirty video

	names := map[int64]string{differs: "differs", decided: "decided", agrees: "agrees", plain: "plain"}
	for v, name := range names {
		marked := toDecideFields(t, e.detail(t, "media/"+itoa(v)))
		if counted := e.undecidedFields(t, v); !mapsEqual(marked, counted) {
			t.Errorf("%s: detail marks %v, drain counts %v", name, marked, counted)
		}
	}
	// Pin the oracle so it can't pass with both sides empty.
	if got := toDecideFields(t, e.detail(t, "media/"+itoa(differs))); !mapsEqual(got, map[string]bool{"title": true}) {
		t.Errorf("differs: marked %v, want only title", got)
	}
	if got := toDecideFields(t, e.detail(t, "media/"+itoa(decided))); len(got) != 0 {
		t.Errorf("decided: marked %v, want none", got)
	}

	code, body := getJSONTok(t, e.srv.URL+"/api/v1/media/"+itoa(differs), "")
	if code != http.StatusOK {
		t.Fatalf("visitor detail: %d", code)
	}
	if got := toDecideFields(t, body); len(got) != 0 {
		t.Errorf("visitor detail marks %v, want none", got)
	}
}

// TestBothDirectionSorts (HOLODEX-675, F91 RD12, F82 RD7, testing-strategy §45 A7): Least to
// decide puts settled videos first, ties newest first; Size orders by file size both ways,
// ties newest first; a visitor is refused all three.
func TestBothDirectionSorts(t *testing.T) {
	e := newWritePathEnv(t)
	ctx := context.Background()

	sized := func(path string, size int64) int64 {
		id, err := e.repo.UpsertVideo(ctx, &model.Video{
			FilePath: path, FileSize: size, Title: path, Duration: 60,
			FileMtime: time.Unix(1_700_000_000, 0).UTC(),
		}, nil)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	big := sized("/m/big.mkv", 300)
	small := sized("/m/small.mkv", 100)
	mid := sized("/m/mid.mkv", 200)
	tie := sized("/m/tie.mkv", 200)
	if err := e.repo.UpsertEnrichment(ctx, "video", small, "fake", "x", map[string][]string{"title": {"Provider Title"}}); err != nil {
		t.Fatal(err)
	}

	order := func(sort string) []int64 {
		t.Helper()
		code, body := getJSONTok(t, e.srv.URL+"/api/v1/media?sort="+sort, "s3cret")
		if code != http.StatusOK {
			t.Fatalf("owner %s: %d %v", sort, code, body)
		}
		var ids []int64
		for _, it := range body["items"].([]any) {
			ids = append(ids, int64(it.(map[string]any)["id"].(float64)))
		}
		return ids
	}
	for sort, want := range map[string][]int64{
		"decisions_asc": {tie, mid, big, small}, // three settled newest first, then small's 1
		"size_desc":     {big, tie, mid, small}, // tie and mid share 200: newest first
		"size_asc":      {small, tie, mid, big},
	} {
		if got := order(sort); !slices.Equal(got, want) {
			t.Errorf("%s order = %v, want %v", sort, got, want)
		}
	}

	for _, sort := range []string{"decisions_asc", "size_desc", "size_asc"} {
		if code, _ := getJSONTok(t, e.srv.URL+"/api/v1/media?sort="+sort, ""); code != http.StatusUnauthorized {
			t.Errorf("visitor %s: %d, want 401", sort, code)
		}
	}
}

func mapsEqual(a, b map[string]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for k := range a {
		if !b[k] {
			return false
		}
	}
	return true
}
