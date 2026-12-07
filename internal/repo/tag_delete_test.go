package repo_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"holodex/internal/model"
	"holodex/internal/repo"
)

// HOLODEX-657: a tag's hidden counts (missing from disk, in Trash) and the owner's
// manual delete.

// threeWayTag tags three file videos "noir": one watchable, one missing from disk and
// one in Trash. Returns the repo, its db, the tag id and the three video ids.
func threeWayTag(t *testing.T) (*repo.Repo, *sql.DB, int64, [3]int64) {
	t.Helper()
	r, db := newRepoDB(t)
	ctx := context.Background()
	var vids [3]int64
	for i, p := range []string{"/m/live.mkv", "/m/gone.mkv", "/m/trash.mkv"} {
		id, err := r.UpsertVideo(ctx, sampleVideo(p, p, nil, []string{"noir"}), nil)
		if err != nil {
			t.Fatalf("seed %s: %v", p, err)
		}
		vids[i] = id
	}
	if _, err := db.Exec(`UPDATE videos SET active = 0 WHERE id = ?`, vids[1]); err != nil {
		t.Fatalf("mark missing: %v", err)
	}
	if err := r.SoftDelete(ctx, vids[2]); err != nil {
		t.Fatalf("trash: %v", err)
	}
	id, ok, err := r.TagIDByName(ctx, "noir")
	if err != nil || !ok {
		t.Fatalf("tag id: ok=%v err=%v", ok, err)
	}
	return r, db, id, vids
}

func TestTagHiddenCounts(t *testing.T) {
	r, _, id, _ := threeWayTag(t)
	ctx := context.Background()

	tag, err := r.GetTag(ctx, id)
	if err != nil {
		t.Fatalf("get tag: %v", err)
	}
	if tag.VideoCount != 1 || tag.MissingCount != 1 || tag.TrashedCount != 1 {
		t.Errorf("detail counts = (%d visible, %d missing, %d trashed), want (1, 1, 1)",
			tag.VideoCount, tag.MissingCount, tag.TrashedCount)
	}
	if tag.FileTaggedCount != 3 {
		t.Errorf("file-tagged = %d, want 3 (every link came from a file)", tag.FileTaggedCount)
	}

	tags, err := r.ListTags(ctx, false)
	if err != nil {
		t.Fatalf("list tags: %v", err)
	}
	if len(tags) != 1 || tags[0].MissingCount != 1 || tags[0].TrashedCount != 1 {
		t.Errorf("list = %+v, want one tag with 1 missing and 1 trashed", tags)
	}
}

func TestTagHiddenCounts_NoneForWatchableOnly(t *testing.T) {
	r := newRepo(t)
	ctx := context.Background()
	if _, err := r.UpsertVideo(ctx, sampleVideo("/m/a.mkv", "a", nil, []string{"drama"}), nil); err != nil {
		t.Fatalf("seed: %v", err)
	}
	tags, err := r.ListTags(ctx, false)
	if err != nil {
		t.Fatalf("list tags: %v", err)
	}
	if tags[0].MissingCount != 0 || tags[0].TrashedCount != 0 {
		t.Errorf("hidden = (%d, %d), want (0, 0)", tags[0].MissingCount, tags[0].TrashedCount)
	}
}

func TestDeleteTag_RemovesLinksAndOwnerData(t *testing.T) {
	r, db, id, _ := threeWayTag(t)
	ctx := context.Background()

	child, err := r.ResolveOrCreateTag(ctx, "neo-noir")
	if err != nil {
		t.Fatalf("child: %v", err)
	}
	if _, err := r.SetTagParent(ctx, child.ID, &id); err != nil {
		t.Fatalf("set parent: %v", err)
	}
	if _, err := r.AddEntityAlias(ctx, model.EntityTag, id, "film noir"); err != nil {
		t.Fatalf("alias: %v", err)
	}
	cat, err := r.CreateCategory(ctx, "genre")
	if err != nil {
		t.Fatalf("category: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO category_tags (category_id, tag_id) VALUES (?, ?)`, cat.ID, id); err != nil {
		t.Fatalf("category link: %v", err)
	}

	if err := r.DeleteTag(ctx, id, false); err != nil {
		t.Fatalf("delete: %v", err)
	}

	if exists(t, db, "tags", id) {
		t.Fatal("tag survived delete")
	}
	for _, q := range []string{
		`SELECT COUNT(*) FROM video_tags WHERE tag_id = ?`,
		`SELECT COUNT(*) FROM entity_aliases WHERE entity_type = 'tag' AND entity_id = ?`,
		`SELECT COUNT(*) FROM category_tags WHERE tag_id = ?`,
	} {
		var n int
		if err := db.QueryRow(q, id).Scan(&n); err != nil || n != 0 {
			t.Errorf("%s = %d (err %v), want 0", q, n, err)
		}
	}
	var parent sql.NullInt64
	if err := db.QueryRow(`SELECT parent_tag_id FROM tags WHERE id = ?`, child.ID).Scan(&parent); err != nil || parent.Valid {
		t.Errorf("child parent = %v (err %v), want NULL (top level)", parent, err)
	}
	if denied, _ := r.IsTagDenied(ctx, "noir"); denied {
		t.Error("deleted without deny, but the name is denied")
	}
	if err := r.DeleteTag(ctx, id, false); !errors.Is(err, repo.ErrNotFound) {
		t.Errorf("second delete = %v, want ErrNotFound", err)
	}
}

func TestDeleteTag_DenyStopsRescanRecreating(t *testing.T) {
	r, _, id, _ := threeWayTag(t)
	ctx := context.Background()

	if err := r.DeleteTag(ctx, id, true); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if denied, err := r.IsTagDenied(ctx, "noir"); err != nil || !denied {
		t.Fatalf("denied = %v (err %v), want true", denied, err)
	}
	// A rescan of the watchable file, which still carries the tag.
	if _, err := r.UpsertVideo(ctx, sampleVideo("/m/live.mkv", "/m/live.mkv", nil, []string{"noir"}), nil); err != nil {
		t.Fatalf("rescan: %v", err)
	}
	if _, ok, _ := r.TagIDByName(ctx, "noir"); ok {
		t.Error("rescan re-created a denied, deleted tag")
	}
}

func TestDeleteTag_WithoutDenyRescanRecreates(t *testing.T) {
	r, _, id, _ := threeWayTag(t)
	ctx := context.Background()
	if err := r.DeleteTag(ctx, id, false); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := r.UpsertVideo(ctx, sampleVideo("/m/live.mkv", "/m/live.mkv", nil, []string{"noir"}), nil); err != nil {
		t.Fatalf("rescan: %v", err)
	}
	if _, ok, _ := r.TagIDByName(ctx, "noir"); !ok {
		t.Error("rescan did not re-create the tag; the dialog's deny default rests on it does")
	}
}
