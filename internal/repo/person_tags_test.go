package repo_test

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"
	"testing"

	"holodex/internal/model"
	"holodex/internal/repo"
)

// F97 (HOLODEX-39): a person's own tags. testing-strategy §55.

// tagPerson attaches name to a person and returns the tag's id.
func tagPerson(t *testing.T, r *repo.Repo, personID int64, name string) int64 {
	t.Helper()
	tag, err := r.AttachTagToPerson(context.Background(), personID, name)
	if err != nil {
		t.Fatalf("tag person %d %q: %v", personID, name, err)
	}
	return tag.ID
}

// personTagNames reads a person's tags as the detail read gives them.
func personTagNames(t *testing.T, r *repo.Repo, personID int64) []string {
	t.Helper()
	p, err := r.GetPerson(context.Background(), personID)
	if err != nil {
		t.Fatalf("get person: %v", err)
	}
	out := make([]string, len(p.Tags))
	for i, tag := range p.Tags {
		out[i] = tag.Name
	}
	return out
}

// dropVideos removes every video, so people and tags lose their video links.
func dropVideos(t *testing.T, db *sql.DB) {
	t.Helper()
	if _, err := db.Exec(`DELETE FROM videos`); err != nil {
		t.Fatalf("drop videos: %v", err)
	}
}

func TestPersonTags_AttachAndDetach(t *testing.T) {
	r, _ := newRepoDB(t)
	ctx := context.Background()
	ana := seedPerson(t, r, "Ana")

	id := tagPerson(t, r, ana, "  Stage   Actor ")
	tagPerson(t, r, ana, "comedian")
	if got := personTagNames(t, r, ana); !slices.Equal(got, []string{"comedian", "stage actor"}) {
		t.Fatalf("tags = %v, want the normalized names in name order", got)
	}
	// The same tag again, by another spelling and by an alias, changes nothing.
	if _, err := r.AddEntityAlias(ctx, model.EntityTag, id, "thespian"); err != nil {
		t.Fatalf("alias: %v", err)
	}
	for _, name := range []string{"STAGE ACTOR", "thespian"} {
		if got := tagPerson(t, r, ana, name); got != id {
			t.Errorf("attach %q = tag %d, want %d", name, got, id)
		}
	}
	if got := personTagNames(t, r, ana); len(got) != 2 {
		t.Errorf("tags after re-adding = %v, want two", got)
	}

	if err := r.DetachTagFromPerson(ctx, ana, id); err != nil {
		t.Fatalf("detach: %v", err)
	}
	if got := personTagNames(t, r, ana); !slices.Equal(got, []string{"comedian"}) {
		t.Errorf("tags after detach = %v, want comedian", got)
	}
	if _, err := r.GetTag(ctx, id); err != nil {
		t.Errorf("detaching deleted the tag: %v", err)
	}
	if err := r.DetachTagFromPerson(ctx, ana, id); !errors.Is(err, repo.ErrNotFound) {
		t.Errorf("second detach = %v, want ErrNotFound", err)
	}
}

func TestPersonTags_AttachRefusals(t *testing.T) {
	r, _ := newRepoDB(t)
	ctx := context.Background()
	ana := seedPerson(t, r, "Ana")
	if _, err := r.DenyTag(ctx, "gnome"); err != nil {
		t.Fatalf("deny: %v", err)
	}
	if _, err := r.CreateCategory(ctx, "genre"); err != nil {
		t.Fatalf("category: %v", err)
	}
	for _, c := range []struct {
		person int64
		name   string
		want   error
	}{
		{ana, "Gnome", repo.ErrTagDenied},
		{ana, "genre", repo.ErrTagNameCollidesWithCategory},
		{ana, strings.Repeat("a", 201), repo.ErrTagNameTooLong},
		{999999, "comedian", repo.ErrNotFound},
	} {
		if _, err := r.AttachTagToPerson(ctx, c.person, c.name); !errors.Is(err, c.want) {
			t.Errorf("attach %.12q to %d = %v, want %v", c.name, c.person, err, c.want)
		}
	}
	if got := personTagNames(t, r, ana); len(got) != 0 {
		t.Errorf("refused names landed: %v", got)
	}
}

// Tagging a person is invisible to videos: counts, the genres written to files, and the
// completeness queue (P0-6). Search and playlists are covered over HTTP in internal/api.
func TestPersonTags_VideosUntouched(t *testing.T) {
	r, db := newRepoDB(t)
	ctx := context.Background()
	vid, err := r.UpsertVideo(ctx, sampleVideo("/m/a.mkv", "A", []string{"Ana"}, []string{"drama"}), nil)
	if err != nil {
		t.Fatalf("seed: %v", err)
	}
	if err := r.ReconcileVideoPeople(ctx, vid, []repo.PersonRoleName{{Name: "Ana", Role: "actor"}}, nil); err != nil {
		t.Fatal(err)
	}
	ana := personID(t, r, "Ana")
	if _, err := db.Exec(`DELETE FROM completeness_dirty`); err != nil {
		t.Fatal(err)
	}
	check := func(when string) {
		t.Helper()
		if n, _ := r.TagNamesForVideo(ctx, vid); !slices.Equal(n, []string{"drama"}) {
			t.Errorf("%s: names written to the file = %v, want drama", when, n)
		}
		tags, err := r.ListTags(ctx, true)
		if err != nil {
			t.Fatal(err)
		}
		if tags[0].Name != "drama" || tags[0].VideoCount != 1 {
			t.Errorf("%s: first tag by count = %+v, want drama with 1 video", when, tags[0])
		}
		for _, tag := range tags[1:] {
			if tag.VideoCount != 0 {
				t.Errorf("%s: %q counts %d videos, want 0", when, tag.Name, tag.VideoCount)
			}
		}
		dirty, err := r.DirtyCompleteness(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if len(dirty) != 0 {
			t.Errorf("%s: queued for a re-score: %v", when, dirty)
		}
	}
	created := tagPerson(t, r, ana, "comedian")
	shared := tagPerson(t, r, ana, "drama")
	check("after adding")
	for _, id := range []int64{created, shared} {
		if err := r.DetachTagFromPerson(ctx, ana, id); err != nil {
			t.Fatal(err)
		}
	}
	check("after removing")
}

func TestPersonTags_RescanKeepsThem(t *testing.T) {
	r, _ := newRepoDB(t)
	ctx := context.Background()
	ana := seedPerson(t, r, "Ana")
	tagPerson(t, r, ana, "comedian")
	if _, err := r.UpsertVideo(ctx, sampleVideo("/m/Ana.mkv", "T", []string{"Ana"}, []string{"noir"}), nil); err != nil {
		t.Fatalf("rescan: %v", err)
	}
	if got := personTagNames(t, r, ana); !slices.Equal(got, []string{"comedian"}) {
		t.Errorf("tags after a rescan = %v, want comedian", got)
	}
}

// A tag's 30 days start only when its last video and last person are both gone, whichever
// goes last (P0-7).
func TestPersonTags_KeepTagAlive(t *testing.T) {
	for _, lastOut := range []string{"person", "video"} {
		t.Run(lastOut+" goes last", func(t *testing.T) {
			r, db := newRepoDB(t)
			ctx := context.Background()
			vid, err := r.UpsertVideo(ctx, sampleVideo("/m/a.mkv", "A", []string{"Ana"}, []string{"drama"}), nil)
			if err != nil {
				t.Fatal(err)
			}
			if err := r.ReconcileVideoPeople(ctx, vid, []repo.PersonRoleName{{Name: "Ana", Role: "actor"}}, nil); err != nil {
				t.Fatal(err)
			}
			ana := personID(t, r, "Ana")
			drama := tagPerson(t, r, ana, "drama")
			drops := map[string]func() error{
				"video":  func() error { return r.DetachTagFromVideo(ctx, vid, drama) },
				"person": func() error { return r.DetachTagFromPerson(ctx, ana, drama) },
			}
			first := "video"
			if lastOut == "video" {
				first = "person"
			}
			if err := drops[first](); err != nil {
				t.Fatal(err)
			}
			if got := orphanedAt(t, db, "tags", drama); got != "" {
				t.Fatalf("stamped %q while a %s still has it", got, lastOut)
			}
			if err := drops[lastOut](); err != nil {
				t.Fatal(err)
			}
			if got := orphanedAt(t, db, "tags", drama); got == "" || got == longAgo {
				t.Fatalf("stamp after the last use = %q, want now", got)
			}
			if d, _ := sweep(t, r); d != 0 {
				t.Error("swept inside the 30 days")
			}
			// Using it on a person again stops the clock.
			tagPerson(t, r, ana, "drama")
			if got := orphanedAt(t, db, "tags", drama); got != "" {
				t.Errorf("still stamped %q after a person got it", got)
			}
		})
	}
}

func TestPersonTags_SweepSparesTagAndPerson(t *testing.T) {
	r, db := newRepoDB(t)
	ana := seedPerson(t, r, "Ana")
	comedian := tagPerson(t, r, ana, "comedian")
	dropVideos(t, db)
	// Even a stale stamp on a used tag is harmless: the sweep re-checks the links.
	ageOrphan(t, db, "tags", comedian)
	ageOrphan(t, db, "people", ana)
	if d, s := sweep(t, r); d != 0 || s != 1 {
		t.Fatalf("sweep = (%d deleted, %d skipped), want (0, 1): the person is owner data", d, s)
	}
	if !exists(t, db, "tags", comedian) || !exists(t, db, "people", ana) {
		t.Fatal("a tagged person or their tag was swept")
	}

	if err := r.DetachTagFromPerson(context.Background(), ana, comedian); err != nil {
		t.Fatal(err)
	}
	ageOrphan(t, db, "tags", comedian)
	if d, _ := sweep(t, r); d != 2 {
		t.Fatalf("deleted = %d, want both once the tag is off", d)
	}
}

func TestPersonTags_MergePeopleKeepsBothSides(t *testing.T) {
	r, db := newRepoDB(t)
	ana, anna := seedPerson(t, r, "Ana"), seedPerson(t, r, "Anna")
	shared := tagPerson(t, r, ana, "comedian")
	tagPerson(t, r, ana, "singer")
	tagPerson(t, r, anna, "comedian")
	moved := tagPerson(t, r, anna, "dancer")
	if err := r.MergeEntities(context.Background(), model.EnrichEntityPerson, ana, anna); err != nil {
		t.Fatalf("merge: %v", err)
	}
	if got := personTagNames(t, r, ana); !slices.Equal(got, []string{"comedian", "dancer", "singer"}) {
		t.Errorf("survivor's tags = %v, want both sides once each", got)
	}
	for _, id := range []int64{shared, moved} {
		if got := orphanedAt(t, db, "tags", id); got != "" {
			t.Errorf("tag %d stamped %q by the merge", id, got)
		}
	}
}

func TestPersonTags_MergeTagsMovesPeople(t *testing.T) {
	r, db := newRepoDB(t)
	ctx := context.Background()
	ana, bo := seedPerson(t, r, "Ana"), seedPerson(t, r, "Bo")
	loser := tagPerson(t, r, ana, "comic")
	tagPerson(t, r, bo, "comic")
	survivor := tagPerson(t, r, ana, "comedian")
	if err := r.MergeEntities(ctx, model.EntityTag, survivor, loser); err != nil {
		t.Fatalf("merge: %v", err)
	}
	for _, p := range []int64{ana, bo} {
		if got := personTagNames(t, r, p); !slices.Equal(got, []string{"comedian"}) {
			t.Errorf("person %d tags = %v, want comedian once", p, got)
		}
	}

	// An unused survivor stops its clock when the merge gives it people, so the 30 days
	// start afresh when they go.
	bare, err := r.ResolveOrCreateTag(ctx, "performer")
	if err != nil {
		t.Fatal(err)
	}
	ageOrphan(t, db, "tags", bare.ID)
	if err := r.MergeEntities(ctx, model.EntityTag, bare.ID, survivor); err != nil {
		t.Fatalf("merge into unused: %v", err)
	}
	if got := orphanedAt(t, db, "tags", bare.ID); got != "" {
		t.Errorf("survivor still stamped %q", got)
	}
}

func TestPersonTags_CountsAndPeopleOfATag(t *testing.T) {
	r, db := newRepoDB(t)
	ctx := context.Background()
	zoe, ana, gone := seedPerson(t, r, "Zoe"), seedPerson(t, r, "Ana"), seedPerson(t, r, "Gone")
	parent := tagPerson(t, r, zoe, "performer")
	tagPerson(t, r, gone, "performer")
	child := tagPerson(t, r, ana, "comedian")
	tagPerson(t, r, zoe, "comedian") // both tags: listed once under the parent
	if _, err := r.SetTagParent(ctx, child, &parent); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE videos SET active = 0 WHERE file_path = '/m/Gone.mkv'`); err != nil {
		t.Fatal(err)
	}

	names := func(tagID int64) []string {
		t.Helper()
		people, err := r.ListPeopleFiltered(ctx, repo.NamedListFilter{TagID: tagID})
		if err != nil {
			t.Fatal(err)
		}
		out := []string{}
		for _, p := range people {
			out = append(out, p.Name)
		}
		return out
	}
	if got := names(parent); !slices.Equal(got, []string{"Ana", "Zoe"}) {
		t.Errorf("parent's people = %v, want Ana (child tag) and Zoe, without the hidden Gone", got)
	}
	if got := names(child); !slices.Equal(got, []string{"Ana", "Zoe"}) {
		t.Errorf("child's people = %v, want Ana and Zoe", got)
	}

	// Counts are for the exact tag; the delete's count adds the hidden person.
	tag, err := r.GetTag(ctx, parent)
	if err != nil {
		t.Fatal(err)
	}
	if tag.PeopleCount != 1 || tag.TaggedPeopleCount != 2 {
		t.Errorf("performer = %d people, %d tagged; want 1 and 2", tag.PeopleCount, tag.TaggedPeopleCount)
	}
	tags, err := r.ListTags(ctx, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(tags) != 2 || tags[0].PeopleCount != 2 || tags[1].PeopleCount != 1 {
		t.Errorf("list = %+v, want comedian 2 and performer 1", tags)
	}
	res, err := r.Search(ctx, "comedian", 10, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Tags) != 1 || res.Tags[0].PeopleCount != 2 {
		t.Errorf("search tags = %+v, want comedian with 2 people", res.Tags)
	}
	if len(res.Videos) != 0 {
		t.Errorf("searching a person's tag found videos: %+v", res.Videos)
	}
}

// The merge prompts name a tag's people: the near-miss offer and the Duplicates pair.
func TestPersonTags_CountedOnMergePrompts(t *testing.T) {
	r, _ := newRepoDB(t)
	ctx := context.Background()
	ana := seedPerson(t, r, "Ana")
	tagPerson(t, r, ana, "stand up")
	added := tagPerson(t, r, ana, "stand.up")
	near, err := r.NearMiss(ctx, model.EntityTag, added, "stand.up")
	if err != nil || near == nil {
		t.Fatalf("near miss = %v, %v", near, err)
	}
	if near.VideoCount != 0 || near.PeopleCount != 1 {
		t.Errorf("near miss = %+v, want 0 videos and 1 person", near)
	}
	pairs, err := r.ListReviewPairsPage(ctx, model.EntityTag, 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(pairs) != 1 || pairs[0].A.PeopleCount != 1 || pairs[0].B.PeopleCount != 1 {
		t.Errorf("pairs = %+v, want one pair with 1 person each side", pairs)
	}
}

func TestPersonTags_DeleteTagTakesItOffPeople(t *testing.T) {
	r, _ := newRepoDB(t)
	ana := seedPerson(t, r, "Ana")
	id := tagPerson(t, r, ana, "comedian")
	if err := r.DeleteTag(context.Background(), id, false); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if got := personTagNames(t, r, ana); len(got) != 0 {
		t.Errorf("tags after the delete = %v, want none", got)
	}
}
