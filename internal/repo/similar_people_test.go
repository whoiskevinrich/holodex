package repo_test

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"testing"

	"holodex/internal/model"
	"holodex/internal/repo"
)

// F99 (HOLODEX-696): the owner's links between similar people. testing-strategy §60.

func linkSimilar(t *testing.T, r *repo.Repo, a, b int64) {
	t.Helper()
	if err := r.LinkSimilarPeople(context.Background(), a, b); err != nil {
		t.Fatalf("link %d and %d: %v", a, b, err)
	}
}

// similarNames reads a person's similar people as the detail read gives them.
func similarNames(t *testing.T, r *repo.Repo, id int64) []string {
	t.Helper()
	people, err := r.SimilarPeople(context.Background(), id)
	if err != nil {
		t.Fatalf("similar people: %v", err)
	}
	if people == nil {
		t.Fatal("similar people is nil, want an empty list")
	}
	out := make([]string, len(people))
	for i, p := range people {
		out[i] = p.Name
	}
	return out
}

// similarRows counts the stored rows: two per link.
func similarRows(t *testing.T, db *sql.DB) int {
	t.Helper()
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM similar_people`).Scan(&n); err != nil {
		t.Fatalf("count similar rows: %v", err)
	}
	return n
}

func TestSimilarPeople_LinkAndUnlink(t *testing.T) {
	r, db := newRepoDB(t)
	ctx := context.Background()
	ana, bo, cy := seedPerson(t, r, "Ana"), seedPerson(t, r, "bo"), seedPerson(t, r, "Cy")

	linkSimilar(t, r, ana, cy)
	linkSimilar(t, r, ana, bo)
	// Again, from either end, changes nothing.
	linkSimilar(t, r, ana, bo)
	linkSimilar(t, r, bo, ana)
	if n := similarRows(t, db); n != 4 {
		t.Errorf("rows = %d, want two per link", n)
	}
	if got := similarNames(t, r, ana); !slices.Equal(got, []string{"bo", "Cy"}) {
		t.Errorf("Ana's = %v, want bo then Cy (case ignored)", got)
	}
	// Both directions, and links don't chain.
	for _, id := range []int64{bo, cy} {
		if got := similarNames(t, r, id); !slices.Equal(got, []string{"Ana"}) {
			t.Errorf("person %d's = %v, want Ana alone", id, got)
		}
	}

	if err := r.LinkSimilarPeople(ctx, ana, ana); !errors.Is(err, repo.ErrSelfLink) {
		t.Errorf("self link = %v, want ErrSelfLink", err)
	}
	for _, pair := range [][2]int64{{ana, 999999}, {999999, ana}} {
		if err := r.LinkSimilarPeople(ctx, pair[0], pair[1]); !errors.Is(err, repo.ErrNotFound) {
			t.Errorf("link %v = %v, want ErrNotFound", pair, err)
		}
	}

	// Removed from the other end, it goes from both.
	if err := r.UnlinkSimilarPeople(ctx, bo, ana); err != nil {
		t.Fatalf("unlink: %v", err)
	}
	if got := similarNames(t, r, ana); !slices.Equal(got, []string{"Cy"}) {
		t.Errorf("Ana's after unlink = %v, want Cy", got)
	}
	if got := similarNames(t, r, bo); len(got) != 0 {
		t.Errorf("bo's after unlink = %v, want none", got)
	}
	if err := r.UnlinkSimilarPeople(ctx, ana, bo); !errors.Is(err, repo.ErrNotFound) {
		t.Errorf("second unlink = %v, want ErrNotFound", err)
	}
}

func TestSimilarPeople_ShownNameSetsOrder(t *testing.T) {
	r, _ := newRepoDB(t)
	ana, bo, cy := seedPerson(t, r, "Ana"), seedPerson(t, r, "Bo"), seedPerson(t, r, "Cy")
	linkSimilar(t, r, ana, bo)
	linkSimilar(t, r, ana, cy)
	if err := r.SetDecision(context.Background(), model.EnrichEntityPerson, cy, "name", "manual", "Al"); err != nil {
		t.Fatalf("display as: %v", err)
	}
	people, err := r.SimilarPeople(context.Background(), ana)
	if err != nil {
		t.Fatal(err)
	}
	if len(people) != 2 || people[0].DisplayName != "Al" || people[1].Name != "Bo" {
		t.Errorf("people = %+v, want Cy (shown as Al) then Bo", people)
	}
}

func TestSimilarPeople_HiddenPersonKeptAndReturns(t *testing.T) {
	r, db := newRepoDB(t)
	ana, bo := seedPerson(t, r, "Ana"), seedPerson(t, r, "Bo")
	linkSimilar(t, r, ana, bo)

	setActive := func(active int) {
		t.Helper()
		if _, err := db.Exec(`UPDATE videos SET active = ? WHERE id IN
			(SELECT video_id FROM video_people WHERE person_id = ?)`, active, bo); err != nil {
			t.Fatal(err)
		}
	}
	setActive(0)
	if got := similarNames(t, r, ana); len(got) != 0 {
		t.Errorf("Ana's = %v, want the hidden person left out", got)
	}
	if n := similarRows(t, db); n != 2 {
		t.Errorf("rows = %d, want the link kept", n)
	}
	setActive(1)
	if got := similarNames(t, r, ana); !slices.Equal(got, []string{"Bo"}) {
		t.Errorf("Ana's = %v, want Bo back", got)
	}
}

func TestSimilarPeople_RescanAndRenameKeepThem(t *testing.T) {
	r, db := newRepoDB(t)
	ctx := context.Background()
	ana, bo := seedPerson(t, r, "Ana"), seedPerson(t, r, "Bo")
	linkSimilar(t, r, ana, bo)
	// Bo's only file is rescanned without them, then with them again.
	rescan := func(cast ...repo.PersonRoleName) {
		t.Helper()
		vid, err := r.UpsertVideo(ctx, sampleVideo("/m/Bo.mkv", "T2", nil, nil), nil)
		if err != nil {
			t.Fatalf("rescan: %v", err)
		}
		if err := r.ReconcileVideoPeople(ctx, vid, cast, nil); err != nil {
			t.Fatalf("rescan people: %v", err)
		}
	}
	rescan()
	if got := similarNames(t, r, ana); len(got) != 0 || similarRows(t, db) != 2 {
		t.Errorf("Ana's = %v, want Bo hidden and the link kept", got)
	}
	rescan(repo.PersonRoleName{Name: "Bo", Role: "actor"})
	if _, err := r.RenameEntity(ctx, model.EnrichEntityPerson, bo, "Robert"); err != nil {
		t.Fatalf("rename: %v", err)
	}
	if got := similarNames(t, r, ana); !slices.Equal(got, []string{"Robert"}) || similarRows(t, db) != 2 {
		t.Errorf("Ana's = %v, want Robert", got)
	}
}

// Merging keeps the links of both, once each, and drops the one between the two.
func TestSimilarPeople_Merge(t *testing.T) {
	r, db := newRepoDB(t)
	ana, anna := seedPerson(t, r, "Ana"), seedPerson(t, r, "Anna")
	shared, mine, theirs := seedPerson(t, r, "Bo"), seedPerson(t, r, "Cy"), seedPerson(t, r, "Di")
	linkSimilar(t, r, ana, anna)
	linkSimilar(t, r, ana, shared)
	linkSimilar(t, r, ana, mine)
	linkSimilar(t, r, anna, shared)
	linkSimilar(t, r, anna, theirs)

	if err := r.MergeEntities(context.Background(), model.EnrichEntityPerson, ana, anna); err != nil {
		t.Fatalf("merge: %v", err)
	}
	if got := similarNames(t, r, ana); !slices.Equal(got, []string{"Bo", "Cy", "Di"}) {
		t.Errorf("survivor's = %v, want Bo, Cy, Di", got)
	}
	for _, id := range []int64{shared, mine, theirs} {
		if got := similarNames(t, r, id); !slices.Equal(got, []string{"Ana"}) {
			t.Errorf("person %d's = %v, want the survivor", id, got)
		}
	}
	if n := similarRows(t, db); n != 6 {
		t.Errorf("rows = %d, want 6", n)
	}
}

// A linked person with no videos is never swept; deleting them takes their links.
func TestSimilarPeople_SweepAndDelete(t *testing.T) {
	r, db := newRepoDB(t)
	ana, bo, cy := seedPerson(t, r, "Ana"), seedPerson(t, r, "Bo"), seedPerson(t, r, "Cy")
	linkSimilar(t, r, ana, bo)
	dropVideos(t, db)
	for _, id := range []int64{ana, bo, cy} {
		ageOrphan(t, db, "people", id)
	}
	if _, _, err := r.SweepOrphans(context.Background(), 30); err != nil {
		t.Fatalf("sweep: %v", err)
	}
	if !exists(t, db, "people", ana) || !exists(t, db, "people", bo) || exists(t, db, "people", cy) {
		t.Error("want the linked pair kept and the unlinked person swept")
	}
	if _, err := db.Exec(`DELETE FROM people WHERE id = ?`, bo); err != nil {
		t.Fatal(err)
	}
	if n := similarRows(t, db); n != 0 {
		t.Errorf("rows after deleting a person = %d, want 0", n)
	}
}
