package repo_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"holodex/internal/model"
	"holodex/internal/repo"
)

// TestFileCast_RecordedAtUpsert covers F72 P0-6 (HOLODEX-650): every UpsertVideo records
// the names in the cast write tag (Artist), split and deduped in file order, whatever other
// person tags the file has. A file with no Artist records an empty cast, and a row never read
// since 0079 reports unknown rather than "no cast".
func TestFileCast_RecordedAtUpsert(t *testing.T) {
	r, db := newRepoDB(t)
	ctx := context.Background()
	v := &model.Video{FilePath: "/m/a.mp4", FileSize: 1, Title: "A", FileMtime: time.Now().UTC().Truncate(time.Second)}
	extra := []model.ExtraMetadata{
		{SourceKey: "Cast", Value: "Someone Else"},
		{SourceKey: "Artist", Value: "Person One, Person Two; person one"},
	}
	id, err := r.UpsertVideo(ctx, v, extra)
	if err != nil {
		t.Fatal(err)
	}
	names, known, err := r.FileCast(ctx, id)
	if err != nil || !known || !slices.Equal(names, []string{"Person One", "Person Two"}) {
		t.Fatalf("FileCast = %v known=%v err=%v, want [Person One Person Two] known", names, known, err)
	}

	if _, err := r.UpsertVideo(ctx, v, []model.ExtraMetadata{{SourceKey: "Cast", Value: "Someone Else"}}); err != nil {
		t.Fatal(err)
	}
	if names, known, _ := r.FileCast(ctx, id); !known || len(names) != 0 {
		t.Errorf("no Artist tag: FileCast = %v known=%v, want [] known", names, known)
	}

	if _, err := db.Exec(`UPDATE videos SET file_cast = NULL WHERE id = ?`, id); err != nil {
		t.Fatal(err)
	}
	if _, known, err := r.FileCast(ctx, id); known || err != nil {
		t.Errorf("pre-0079 row: known=%v err=%v, want unknown", known, err)
	}
	if st, ok, err := r.StatByPath(ctx, v.FilePath); err != nil || !ok || st.FileTagsKnown {
		t.Errorf("StatByPath with unknown cast: FileTagsKnown=%v ok=%v err=%v, want false so the scan re-reads it", st.FileTagsKnown, ok, err)
	}
}

// TestPersonIdentityKeys: a person's canonical name, a case variant and an alias share one
// identity; an unknown name falls back to its name key (F72 "same person").
func TestPersonIdentityKeys(t *testing.T) {
	r, _ := newRepoDB(t)
	ctx := context.Background()
	vid, err := r.UpsertVideo(ctx, &model.Video{FilePath: "/m/b.mp4", FileSize: 1, Title: "B", FileMtime: time.Now().UTC()}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.ReconcileVideoPeople(ctx, vid, []repo.PersonRoleName{{Name: "Person One", Role: "actor"}}, nil); err != nil {
		t.Fatal(err)
	}
	pid, _, err := r.PersonIDByName(ctx, "Person One")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.AddEntityAlias(ctx, model.EnrichEntityPerson, pid, "P. One"); err != nil {
		t.Fatal(err)
	}
	keys, err := r.PersonIdentityKeys(ctx, []string{"Person One", "person one ", "P. One", "Unheard Of"})
	if err != nil {
		t.Fatal(err)
	}
	one := keys[repo.PersonNameKey("Person One")]
	if one == "" || keys[repo.PersonNameKey("P. One")] != one {
		t.Errorf("alias and canonical differ: %v", keys)
	}
	if got := keys[repo.PersonNameKey("Unheard Of")]; got != "key:unheard of" {
		t.Errorf("unknown name identity = %q, want key:unheard of", got)
	}
}
