package repo_test

import (
	"context"
	"slices"
	"testing"
)

// HOLODEX-658 (migration 0081): a tag delete and a deny-list add mark only the videos
// whose resolve they can change, never the whole library, and no mark ever takes a
// missing or trashed video.
func TestTagCompletenessMarks_NarrowedToAffectedActiveVideos(t *testing.T) {
	r, database := newRepoDB(t)
	ctx := context.Background()

	upsert := func(path string, tags []string) int64 {
		t.Helper()
		id, err := r.UpsertVideo(ctx, sampleVideo(path, path, nil, tags), nil)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := database.Exec(q, args...); err != nil {
			t.Fatal(err)
		}
	}
	// genres stands in for a drained video's indexed genre union.
	genres := func(videoID int64, value string) {
		exec(`INSERT INTO resolved_values (video_id, field_key, norm_value, value) VALUES (?, 'genres', ?, ?)`, videoID, value, value)
	}
	tagID := func(name string) int64 {
		t.Helper()
		id, ok, err := r.TagIDByName(ctx, name)
		if err != nil || !ok {
			t.Fatalf("tag %q: ok=%v err=%v", name, ok, err)
		}
		return id
	}
	clean := func() { exec(`DELETE FROM completeness_dirty`) }
	dirtyVideos := func() []int64 {
		t.Helper()
		d, err := r.DirtyCompleteness(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return d["video"]
	}

	linked := upsert("/m/linked.mkv", []string{"noir", "drama"})
	rawNamer := upsert("/m/raw.mkv", []string{"drama"}) // its genres name noir without a link
	genres(rawNamer, "noir")
	termCarrier := upsert("/m/term.mkv", []string{"drama"})
	genres(termCarrier, "slow burn")
	genres(termCarrier, "slowburn") // two spellings of one key: marked once, not a PK conflict
	bystander := upsert("/m/other.mkv", []string{"drama"})
	missing := upsert("/m/missing.mkv", []string{"solo"}) // linked to nothing the subtests delete
	genres(missing, "noir")
	genres(missing, "slow burn")
	exec(`UPDATE videos SET active = 0 WHERE id = ?`, missing)
	trashed := upsert("/m/trashed.mkv", []string{"solo"})
	exec(`UPDATE videos SET deleted_at = '2026-12-01T00:00:00Z' WHERE id = ?`, trashed)
	dwarfCarrier := upsert("/m/dwarf.mkv", []string{"dwarf"})
	if _, err := r.AddEntityAlias(ctx, "tag", tagID("dwarf"), "Gnome"); err != nil {
		t.Fatal(err)
	}
	aliasNamer := upsert("/m/alias.mkv", []string{"drama"}) // a raw "gnome" sits in its union as "dwarf"
	genres(aliasNamer, "dwarf")
	active := []int64{linked, rawNamer, termCarrier, bystander, dwarfCarrier, aliasNamer}

	t.Run("tag delete marks linked and naming videos", func(t *testing.T) {
		clean()
		if err := r.DeleteTag(ctx, tagID("noir"), false); err != nil {
			t.Fatal(err)
		}
		if got, want := dirtyVideos(), []int64{linked, rawNamer}; !slices.Equal(got, want) {
			t.Errorf("dirty = %v, want %v (linked by cascade, naming by resolved value)", got, want)
		}
	})

	t.Run("deny add marks the videos whose genres hold the term", func(t *testing.T) {
		clean()
		// The deny-list key drops spaces, so a differently spaced term still matches.
		if _, err := r.DenyTag(ctx, "Slow  Burn"); err != nil {
			t.Fatal(err)
		}
		if got, want := dirtyVideos(), []int64{termCarrier}; !slices.Equal(got, want) {
			t.Errorf("dirty = %v, want %v", got, want)
		}
	})

	t.Run("denying a tag's alias marks the videos whose genres hold the tag's name", func(t *testing.T) {
		clean()
		if _, err := r.DenyTag(ctx, "gnome"); err != nil {
			t.Fatal(err)
		}
		if got, want := dirtyVideos(), []int64{aliasNamer}; !slices.Equal(got, want) {
			t.Errorf("dirty = %v, want %v", got, want)
		}
	})

	t.Run("un-deny marks every active video", func(t *testing.T) {
		clean()
		if err := r.RemoveDeniedTag(ctx, "slow burn"); err != nil {
			t.Fatal(err)
		}
		if got := dirtyVideos(); !slices.Equal(got, active) {
			t.Errorf("dirty = %v, want every active video %v", got, active)
		}
	})

	t.Run("deleting an ignored tag marks every active video", func(t *testing.T) {
		if _, err := r.SetTagWritebackEnabled(ctx, tagID("drama"), false); err != nil {
			t.Fatal(err)
		}
		clean()
		if err := r.DeleteTag(ctx, tagID("drama"), false); err != nil {
			t.Fatal(err)
		}
		if got := dirtyVideos(); !slices.Equal(got, active) {
			t.Errorf("dirty = %v, want every active video %v", got, active)
		}
	})

	t.Run("a tag edit marks every active video, not missing or trashed ones", func(t *testing.T) {
		upsert("/m/late.mkv", []string{"western"})
		clean()
		if _, err := r.SetTagWritebackEnabled(ctx, tagID("western"), false); err != nil {
			t.Fatal(err)
		}
		got := dirtyVideos()
		if slices.Contains(got, missing) || slices.Contains(got, trashed) {
			t.Errorf("dirty = %v, includes a missing (%d) or trashed (%d) video", got, missing, trashed)
		}
		if len(got) != len(active)+1 {
			t.Errorf("dirty = %v, want every active video", got)
		}
	})
}

