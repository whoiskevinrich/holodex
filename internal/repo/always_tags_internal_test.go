package repo

import (
	"path/filepath"
	"strings"
	"testing"

	"holodex/internal/db"
)

// F102 P0-12: a filter on tags starts from the tags, never from every credit or every tag
// link. testing-strategy §71.
func TestAlwaysTags_TagFilterUsesIndexes(t *testing.T) {
	d, err := db.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	byTag, tagArgs := tagClause(1)
	byCategory, categoryArgs := categoryClause(1)
	for name, q := range map[string]struct {
		where string
		args  []any
	}{
		"tag":      {byTag, tagArgs},
		"category": {byCategory, categoryArgs},
		"tags":     {taggedClause("?, ?"), []any{1, 2}},
	} {
		rows, err := d.Query(`EXPLAIN QUERY PLAN SELECT v.id FROM videos v WHERE v.active = 1 AND `+q.where, q.args...)
		if err != nil {
			t.Fatal(err)
		}
		var plan []string
		for rows.Next() {
			var id, parent, unused int
			var step string
			if err := rows.Scan(&id, &parent, &unused, &step); err != nil {
				t.Fatal(err)
			}
			plan = append(plan, step)
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		rows.Close()
		all := strings.Join(plan, "\n")
		for _, scan := range []string{"SCAN vp", "SCAN pt", "SCAN video_tags", "SCAN r"} {
			if strings.Contains(all+"\n", scan+"\n") || strings.Contains(all, scan+" ") {
				t.Errorf("%s filter reads a whole table (%s):\n%s", name, scan, all)
			}
		}
		if !strings.Contains(all, "SEARCH vp") {
			t.Errorf("%s filter: the plan doesn't name the credits, so the check proves nothing:\n%s", name, all)
		}
	}
}
