package repo_test

import (
	"context"
	"database/sql"
	"testing"

	"holodex/internal/model"
	"holodex/internal/repo"
)

// Duplicate videos by matching file facts (F76 RD10/RD11, HOLODEX-645): the same duration
// to the second, resolution and video codec, and sizes within 0.25% of the larger file.

type facts struct {
	dur, w, h int
	codec     string
	size      int64
}

// fhd is a 21:05 1080p HEVC file of 44 MB, the shape of the owner's reported copy.
var fhd = facts{dur: 1265, w: 1920, h: 1080, codec: "hevc", size: 44_000_000}

func setFacts(t *testing.T, d *sql.DB, id int64, f facts) {
	t.Helper()
	mustExec(t, d, `UPDATE videos SET duration_sec = ?, width = ?, height = ?, video_codec = ?, file_size = ? WHERE id = ?`,
		f.dur, f.w, f.h, f.codec, f.size, id)
}

func TestVideoPairs_SameFactsRule(t *testing.T) {
	with := func(f facts, edit func(*facts)) facts { edit(&f); return f }
	cases := []struct {
		name  string
		b     facts
		pairs bool
	}{
		{"sizes 0.2% apart", with(fhd, func(f *facts) { f.size = 43_912_000 }), true},
		{"sizes exactly 0.25% apart", with(fhd, func(f *facts) { f.size = 43_890_000 }), true},
		{"sizes 0.3% apart", with(fhd, func(f *facts) { f.size = 43_868_000 }), false},
		{"durations one second apart", with(fhd, func(f *facts) { f.dur++ }), false},
		{"different resolution", with(fhd, func(f *facts) { f.w, f.h = 1280, 720 }), false},
		{"different codec", with(fhd, func(f *facts) { f.codec = "h264" }), false},
		{"codec never read", with(fhd, func(f *facts) { f.codec = "" }), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r, d := newRepoDB(t)
			a := seedVideo(t, r, "/m/a.mkv")
			b := seedVideo(t, r, "/m/b.mkv")
			af := fhd
			if c.b.codec == "" {
				af.codec = "" // both unread: still never a pair
			}
			setFacts(t, d, a, af)
			setFacts(t, d, b, c.b)
			got := pairsOf(t, r)
			if !c.pairs {
				if len(got) != 0 {
					t.Fatalf("pairs = %+v, want none", got)
				}
				return
			}
			if len(got) != 1 || got[0].A != a || got[0].B != b {
				t.Fatalf("pairs = %+v, want {%d %d}", got, a, b)
			}
			if !got[0].SameFacts || got[0].SharedMatch || got[0].Title != "" {
				t.Fatalf("pair = %+v, want same facts only, no shared title", got[0])
			}
		})
	}
}

// Files whose facts were never read (the scanner's zero values) never pair by facts.
func TestVideoPairs_UnreadFactsNeverPair(t *testing.T) {
	r := newRepo(t)
	seedVideo(t, r, "/m/a.mkv")
	seedVideo(t, r, "/m/b.mkv")
	if got := pairsOf(t, r); len(got) != 0 {
		t.Fatalf("unread files paired: %+v", got)
	}
}

// RD11: matching facts pair even when the provider matches disagree; a pair found by both
// signals is listed once, carrying both.
func TestVideoPairs_SameFactsAcrossSignals(t *testing.T) {
	r, d := newRepoDB(t)
	a := seedVideo(t, r, "/m/a.mkv")
	b := seedVideo(t, r, "/m/b.mkv")
	c := seedVideo(t, r, "/m/c.mkv")
	for _, id := range []int64{a, b, c} {
		setFacts(t, d, id, fhd)
	}
	matchVideo(t, r, a, "tmdb", "tmdb:1")
	matchVideo(t, r, b, "tmdb", "tmdb:1")
	matchVideo(t, r, c, "tmdb", "tmdb:2") // a wrong match on the same encode

	got := pairsOf(t, r)
	if len(got) != 3 {
		t.Fatalf("pairs = %+v, want 3 (every combination, each once)", got)
	}
	byKey := map[[2]int64]repo.VideoPair{}
	for _, p := range got {
		byKey[[2]int64{p.A, p.B}] = p
	}
	if p := byKey[[2]int64{a, b}]; !p.SharedMatch || !p.SameFacts || p.Title != "Harbor Lights" {
		t.Fatalf("a/b = %+v, want both signals and the shared title", p)
	}
	if p := byKey[[2]int64{a, c}]; p.SharedMatch || !p.SameFacts {
		t.Fatalf("a/c = %+v, want same facts despite different matches", p)
	}
}

// Keep both resolves a facts-only pair for good, and keep one works on it like any pair.
func TestVideoPairs_SameFactsVerbs(t *testing.T) {
	ctx := context.Background()
	r, d := newRepoDB(t)
	a := seedVideo(t, r, "/m/a.mkv")
	b := seedVideo(t, r, "/m/b.mkv")
	c := seedVideo(t, r, "/m/c.mkv")
	for _, id := range []int64{a, b, c} {
		setFacts(t, d, id, fhd)
	}
	if err := r.DismissVideoPair(ctx, b, a); err != nil {
		t.Fatal(err)
	}
	if live, err := r.VideoPairLive(ctx, a, b); err != nil || live {
		t.Fatalf("kept-both facts pair live = %v, %v", live, err)
	}
	if _, err := r.KeepOneVideo(ctx, a, c); err != nil {
		t.Fatalf("keep one on a facts pair: %v", err)
	}
	if got := pairsOf(t, r); len(got) != 0 {
		t.Fatalf("pairs after keep one = %+v, want none", got)
	}
}

// P0-5 (owner decision 2026-12-03): on a facts pair whose matches disagree, a decision pinned
// to that provider stays behind — on the kept copy it would resolve to a different item's
// value. One pinned to a provider both copies match to the same item still carries.
func TestVideoPairs_KeepOneSkipsDecisionsAcrossDisagreeingMatches(t *testing.T) {
	ctx := context.Background()
	r, d := newRepoDB(t)
	k := seedVideo(t, r, "/m/k.mkv")
	tr := seedVideo(t, r, "/m/t.mkv")
	setFacts(t, d, k, fhd)
	setFacts(t, d, tr, fhd)
	matchVideo(t, r, k, "tmdb", "tmdb:2")
	matchVideo(t, r, tr, "tmdb", "tmdb:1")
	matchVideo(t, r, k, "otherdb", "otherdb:7")
	matchVideo(t, r, tr, "otherdb", "otherdb:7")
	for field, src := range map[string]string{
		"title":   "provider:tmdb",    // different items: stays behind
		"tagline": "provider:otherdb", // same item: carries
	} {
		if err := r.SetDecision(ctx, model.EnrichEntityVideo, tr, field, src, ""); err != nil {
			t.Fatal(err)
		}
	}
	preview, err := r.PreviewCarry(ctx, k, tr)
	if err != nil {
		t.Fatal(err)
	}
	if preview.Edits != 1 {
		t.Fatalf("preview edits = %d, want 1 (tagline)", preview.Edits)
	}
	if _, err := r.KeepOneVideo(ctx, k, tr); err != nil {
		t.Fatal(err)
	}
	if n := countT(t, d, `SELECT count(*) FROM field_source_decisions WHERE entity_type='video' AND entity_id=? AND field_key='title'`, k); n != 0 {
		t.Fatal("a decision pinned to a provider that matched the copies to different items carried")
	}
	if n := countT(t, d, `SELECT count(*) FROM field_source_decisions WHERE entity_type='video' AND entity_id=? AND field_key='tagline'`, k); n != 1 {
		t.Fatal("a decision pinned to a provider both copies share did not carry")
	}
}

// A file re-encoded so its facts no longer match leaves the queue.
func TestVideoPairs_SameFactsLeaveOnChange(t *testing.T) {
	r, d := newRepoDB(t)
	a := seedVideo(t, r, "/m/a.mkv")
	b := seedVideo(t, r, "/m/b.mkv")
	setFacts(t, d, a, fhd)
	setFacts(t, d, b, fhd)
	if len(pairsOf(t, r)) != 1 {
		t.Fatal("want the facts pair before the re-encode")
	}
	setFacts(t, d, b, facts{dur: 1265, w: 3840, h: 2160, codec: "hevc", size: 120_000_000})
	if got := pairsOf(t, r); len(got) != 0 {
		t.Fatalf("re-encoded side still pairs: %+v", got)
	}
}

func TestVideoMatches(t *testing.T) {
	ctx := context.Background()
	r := newRepo(t)
	a := seedVideo(t, r, "/m/a.mkv")
	b := seedVideo(t, r, "/m/b.mkv")
	matchVideo(t, r, a, "tmdb", "tmdb:1")
	got, err := r.VideoMatches(ctx, []int64{a, b})
	if err != nil {
		t.Fatal(err)
	}
	want := repo.VideoMatch{Provider: "tmdb", ExternalID: "tmdb:1", Title: "Harbor Lights"}
	if len(got[a]) != 1 || got[a][0] != want {
		t.Fatalf("matches[a] = %+v, want [%+v]", got[a], want)
	}
	if len(got[b]) != 0 {
		t.Fatalf("matches[b] = %+v, want none", got[b])
	}
}
