package repo_test

import (
	"context"
	"testing"

	"holodex/internal/repo"
)

// TestVideoLinkStates (F91 P0-6): linked when a declared provider has data for the video;
// dismissed only when every provider that supports videos was dismissed for it; unlinked
// otherwise, including a partial dismissal and data from an undeclared provider.
func TestVideoLinkStates(t *testing.T) {
	r := newRepo(t)
	ctx := context.Background()
	linked := seedVideo(t, r, "/m/linked.mkv")
	dismissed := seedVideo(t, r, "/m/dismissed.mkv")
	partial := seedVideo(t, r, "/m/partial.mkv")
	undeclared := seedVideo(t, r, "/m/undeclared.mkv")
	none := seedVideo(t, r, "/m/none.mkv")

	if err := r.UpsertEnrichment(ctx, "video", linked, "provider-1", "x", map[string][]string{"title": {"T"}}); err != nil {
		t.Fatal(err)
	}
	if err := r.UpsertEnrichment(ctx, "video", undeclared, "gone", "x", map[string][]string{"title": {"T"}}); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"provider-1", "provider-2"} {
		if err := r.DismissEnrichment(ctx, "video", dismissed, p); err != nil {
			t.Fatal(err)
		}
	}
	if err := r.DismissEnrichment(ctx, "video", partial, "provider-1"); err != nil {
		t.Fatal(err)
	}

	ids := []int64{linked, dismissed, partial, undeclared, none}
	got, err := r.VideoLinkStates(ctx, ids, []string{"provider-1", "provider-2"}, []string{"provider-1", "provider-2"})
	if err != nil {
		t.Fatal(err)
	}
	want := map[int64]string{
		linked: repo.LinkStateLinked, dismissed: repo.LinkStateDismissed, partial: repo.LinkStateUnlinked,
		undeclared: repo.LinkStateUnlinked, none: repo.LinkStateUnlinked,
	}
	for id, w := range want {
		if got[id] != w {
			t.Errorf("video %d: link state %q, want %q", id, got[id], w)
		}
	}

	// With no provider that supports videos, nothing can be dismissed.
	got, err = r.VideoLinkStates(ctx, []int64{dismissed}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got[dismissed] != repo.LinkStateUnlinked {
		t.Errorf("no providers: link state %q, want unlinked", got[dismissed])
	}
}
