package db_test

import (
	"context"
	"fmt"
	"slices"
	"testing"

	"holodex/internal/repo"
)

// savedBefore0088 is what an actor's tags saved to a video's file before migration 0088:
// repo.SavedPersonTags' query as it was then.
const savedBefore0088 = `
	WITH RECURSIVE held(person_id, tag_id) AS (
		SELECT vp.person_id, pt.tag_id FROM video_people vp
		  JOIN person_tags pt ON pt.person_id = vp.person_id
		 WHERE vp.video_id = %d AND vp.role = 'actor'
		UNION
		SELECT h.person_id, t.parent_tag_id FROM held h JOIN tags t ON t.id = h.tag_id
		 WHERE t.parent_tag_id IS NOT NULL)
	SELECT DISTINCT t.name FROM held h JOIN tags t ON t.id = h.tag_id
	 WHERE t.writeback_from_people = 1 ORDER BY t.name COLLATE NOCASE`

// TestMigration0088AlwaysTags (HOLODEX-685, F102 P0-9): what was saved to files becomes
// Always and the rest Suggested, so every video's next write is the same; and back down.
func TestMigration0088AlwaysTags(t *testing.T) {
	db, m := openAt(t)
	migrate := func(v uint) {
		t.Helper()
		if err := m.Migrate(v); err != nil {
			t.Fatalf("migrate to %d: %v", v, err)
		}
	}
	want := func(when, q string, rows ...string) {
		t.Helper()
		if got := dumpRows(t, db, q); !slices.Equal(got, rows) {
			t.Errorf("%s: %q\nwant %q", when, got, rows)
		}
	}
	migrate(87)
	mustExec(t, db, `INSERT INTO people (id, name) VALUES (1, 'Ana'), (2, 'Bo'), (3, 'Dee')`)
	// european (on) > british (off) > welsh (off); comic is on by itself; singer and its
	// parent performer are off.
	mustExec(t, db, `INSERT INTO tags (id, name, parent_tag_id, writeback_from_people) VALUES
		(1, 'european', NULL, 1), (2, 'british', 1, 0), (3, 'welsh', 2, 0),
		(4, 'comic', NULL, 1), (5, 'performer', NULL, 0), (6, 'singer', 5, 0)`)
	mustExec(t, db, `INSERT INTO person_tags (person_id, tag_id, source) VALUES
		(1, 2, 'manual'), (1, 6, 'manual'), (2, 3, 'mapping'), (2, 4, 'mapping'), (3, 4, 'manual')`)
	const videos = 5
	for i := 1; i <= videos; i++ {
		mustExec(t, db, fmt.Sprintf(`INSERT INTO videos (id, file_path, file_size, file_mtime, title, indexed_at)
			VALUES (%d, '/m/%d.mkv', 1, 'x', 'V', 'x')`, i, i))
	}
	// 1 Ana; 2 Bo; 3 both; 4 Dee directs; 5 nobody.
	mustExec(t, db, `INSERT INTO video_people (video_id, person_id, role) VALUES
		(1, 1, 'actor'), (2, 2, 'actor'), (3, 1, 'actor'), (3, 2, 'actor'), (4, 3, 'director')`)
	mustExec(t, db, `INSERT INTO video_tags (video_id, tag_id, source) VALUES (1, 4, 'file'), (4, 2, 'manual')`)
	const links = `SELECT person_id, tag_id, source FROM person_tags ORDER BY 1, 2`
	linksBefore := dumpRows(t, db, links)
	var before [videos + 1][]string
	for i := 1; i <= videos; i++ {
		before[i] = dumpRows(t, db, fmt.Sprintf(savedBefore0088, i))
	}
	if !slices.Equal(before[1], []string{"european"}) || !slices.Equal(before[2], []string{"comic", "european"}) {
		t.Fatalf("the library saves %v before the upgrade: the test proves nothing", before)
	}

	migrate(88)
	want("always, up", `SELECT person_id, tag_id, always FROM person_tags ORDER BY 1, 2`,
		"1 2 1", // british: off, but european above it is on
		"1 6 0",
		"2 3 1", // welsh: two levels below
		"2 4 1",
		"3 4 1")
	want("links, up", links, linksBefore...)
	want("nothing is taken off", `SELECT COUNT(*) FROM video_tag_removals`, "0")
	r := repo.New(db)
	for i := 1; i <= videos; i++ {
		saved, err := r.SavedPersonTags(context.Background(), int64(i))
		if err != nil {
			t.Fatal(err)
		}
		names := []string{}
		for _, s := range saved {
			names = append(names, s.Name)
		}
		if !slices.Equal(names, before[i]) {
			t.Errorf("video %d: the next write saves %v for its actors, was %v", i, names, before[i])
		}
	}
	want("every tag of a video", `SELECT video_id, tag_id FROM video_all_tags ORDER BY 1, 2`,
		"1 2", "1 4", "2 3", "2 4", "3 2", "3 3", "3 4", "4 2")

	mustExec(t, db, `INSERT INTO video_tag_removals (video_id, tag_id) VALUES (1, 2)`)
	want("a removal", `SELECT tag_id FROM video_all_tags WHERE video_id = 1`, "4")
	migrate(87)
	want("links, down", links, linksBefore...)
	want("gone, down", `SELECT name FROM sqlite_master WHERE name LIKE '%video_all_tags%' OR name LIKE '%video_tag_removals%' OR name LIKE '%person_tags_always%'`)
	migrate(88)
	want("always, up again", `SELECT COUNT(*) FROM person_tags WHERE always = 1`, "4")
	want("no broken references", `PRAGMA foreign_key_check`)
}
