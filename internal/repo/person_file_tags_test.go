package repo_test

import (
	"context"
	"slices"
	"testing"

	"holodex/internal/model"
	"holodex/internal/repo"
)

// F98 (HOLODEX-690): the record of tags written only because of an actor, through every way a
// video's row is moved, joined or copied. testing-strategy §58.

func wantRecord(t *testing.T, r *repo.Repo, id int64, want ...string) {
	t.Helper()
	got, err := r.PersonFileTags(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("record of %d = %v, want %v", id, got, want)
	}
}

func wantVideoTags(t *testing.T, r *repo.Repo, id int64, want ...string) {
	t.Helper()
	v, _, err := r.GetVideo(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, tag := range v.Tags {
		got = append(got, tag.Name)
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("own tags of %d = %v, want %v", id, got, want)
	}
}

func TestPersonFileTags_MoveKeepsTheRecord(t *testing.T) {
	r, _ := newRepoDB(t)
	ctx := context.Background()
	v := legacyVideo("/m/a.mp4")
	id, err := r.UpsertVideo(ctx, v, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.SettlePersonFileTags(ctx, id, []string{"british"}); err != nil {
		t.Fatal(err)
	}
	v.FilePath, v.Tags = "/m/b.mp4", []model.Tag{{Name: "heist"}, {Name: "British"}}
	if err := r.RepointVideo(ctx, id, v, nil); err != nil {
		t.Fatal(err)
	}
	wantVideoTags(t, r, id, "heist")
	wantRecord(t, r, id, "british")
}

func TestPersonFileTags_FoldJoinsTheRecords(t *testing.T) {
	r, database := newRepoDB(t)
	ctx := context.Background()
	older, newer := seedMovePair(t, r, database, "/m/a.mp4", "/m/b.mp4", "fp")
	if err := r.SettlePersonFileTags(ctx, older, []string{"british", "dancer"}); err != nil {
		t.Fatal(err)
	}
	if err := r.SettlePersonFileTags(ctx, newer, []string{"dancer", "singer"}); err != nil {
		t.Fatal(err)
	}
	if err := r.FoldMovedVideo(ctx, older, newer); err != nil {
		t.Fatal(err)
	}
	wantRecord(t, r, older, "british", "dancer", "singer")
}

func TestPersonFileTags_EditionCopiesTheRecord(t *testing.T) {
	for _, scannedFirst := range []bool{false, true} {
		r, _ := newRepoDB(t)
		ctx := context.Background()
		src, err := r.UpsertVideo(ctx, legacyVideo("/m/a.mp4"), nil)
		if err != nil {
			t.Fatal(err)
		}
		if err := r.SettlePersonFileTags(ctx, src, []string{"british"}); err != nil {
			t.Fatal(err)
		}
		edition := legacyVideo("/m/b.mp4")
		edition.Tags = []model.Tag{{Name: "british"}, {Name: "heist"}}
		if scannedFirst {
			if _, err := r.UpsertVideo(ctx, edition, nil); err != nil {
				t.Fatal(err)
			}
		}
		id, err := r.CloneVideoAsEdition(ctx, src, "/m/b.mp4", "Trimmed")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := r.UpsertVideo(ctx, edition, nil); err != nil { // the first read of the new file
			t.Fatal(err)
		}
		wantRecord(t, r, id, "british")
		wantVideoTags(t, r, id, "heist")
	}
}

// The record is matched by the spelling written, so merging the person's tag into one the
// video has itself doesn't take the video's own tag away.
func TestPersonFileTags_MergeLeavesTheVideosOwnTag(t *testing.T) {
	r, _ := newRepoDB(t)
	ctx := context.Background()
	v := legacyVideo("/m/a.mp4")
	v.Tags = []model.Tag{{Name: "british"}, {Name: "brit"}}
	id, err := r.UpsertVideo(ctx, v, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.SettlePersonFileTags(ctx, id, []string{"brit"}); err != nil {
		t.Fatal(err)
	}
	survivor, _, _ := r.LookupEntityIDByName(ctx, model.EntityTag, "british")
	loser, _, _ := r.LookupEntityIDByName(ctx, model.EntityTag, "brit")
	if _, err := r.SetTagWritebackFromPeople(ctx, loser, true); err != nil {
		t.Fatal(err)
	}
	if err := r.MergeEntities(ctx, model.EntityTag, survivor, loser); err != nil {
		t.Fatal(err)
	}
	if _, err := r.UpsertVideo(ctx, v, nil); err != nil {
		t.Fatal(err)
	}
	wantVideoTags(t, r, id, "british")
	tag, err := r.GetTag(ctx, survivor)
	if err != nil {
		t.Fatal(err)
	}
	if !tag.WritebackEnabled || *tag.WritebackFromPeople {
		t.Errorf("the merge changed the surviving tag's switches: %+v", tag)
	}
}
