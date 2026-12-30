package db_test

import (
	"database/sql"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// dumpRows reads a query as one string per row.
func dumpRows(t *testing.T, db *sql.DB, q string) []string {
	t.Helper()
	rows, err := db.Query(q)
	if err != nil {
		t.Fatalf("%s: %v", q, err)
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		t.Fatal(err)
	}
	out := []string{}
	for rows.Next() {
		vals, ptrs := make([]any, len(cols)), make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			t.Fatal(err)
		}
		out = append(out, strings.TrimSuffix(fmt.Sprintln(vals...), "\n"))
	}
	return out
}

// TestMigration0087MappingTags (HOLODEX-709): mappings, matches and waits made with one tag
// per mapping come through as they were, both ways, and the down keeps one tag of several.
func TestMigration0087MappingTags(t *testing.T) {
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
	migrate(86)
	mustExec(t, db, `INSERT INTO people (id, name) VALUES (1, 'Has'), (2, 'Waits'), (3, 'Swaps'), (4, 'Removed')`)
	mustExec(t, db, `INSERT INTO tags (id, name) VALUES (1, 'british'), (2, 'uk'), (3, 'comedian'), (4, 'european'), (5, 'islander')`)
	mustExec(t, db, `INSERT INTO tag_mappings (id, field_key, match_kind, norm_value, value, tag_id) VALUES
		(5, 'nationality', 'whole', 'british', 'British', 1), (6, 'nationality', 'whole', 'welsh', 'Welsh', 2)`)
	mustExec(t, db, `INSERT INTO person_mapped_tags (person_id, mapping_id, tag_id) VALUES (1, 5, 1), (2, 5, NULL), (3, 6, 1), (4, 6, 2)`)
	mustExec(t, db, `INSERT INTO person_tags (person_id, tag_id, source) VALUES (1, 1, 'mapping'), (1, 3, 'manual'), (3, 1, 'mapping')`)
	mustExec(t, db, `INSERT INTO person_tag_removals (person_id, tag_id) VALUES (4, 2)`)

	const (
		links    = `SELECT person_id, tag_id, source FROM person_tags ORDER BY 1, 2`
		removals = `SELECT person_id, tag_id FROM person_tag_removals`
		mappings = `SELECT id, field_key, match_kind, norm_value, value FROM tag_mappings ORDER BY id`
		ledger   = `SELECT person_id, mapping_id, tag_id FROM person_mapped_tags ORDER BY 1, 2, 3`
	)
	linksBefore, removalsBefore := dumpRows(t, db, links), dumpRows(t, db, removals)
	mappingsBefore, ledgerBefore := dumpRows(t, db, mappings), dumpRows(t, db, ledger)

	migrate(87)
	want("links, up", links, linksBefore...)
	want("removals, up", removals, removalsBefore...)
	want("mappings, up", mappings, mappingsBefore...)
	want("mapping tags", `SELECT mapping_id, tag_id FROM tag_mapping_tags ORDER BY 1, 2`, "5 1", "6 2")
	want("ledger", `SELECT person_id, mapping_id, tag_id, given FROM person_mapped_tags ORDER BY 1, 2, 3`,
		"1 5 1 1", // has it
		"2 5 1 0", // waits for a new mapping
		"3 6 1 1", // keeps the old tag of a swap
		"3 6 2 0", // and waits for the new one
		"4 6 2 1")

	migrate(86)
	want("links, down", links, linksBefore...)
	want("removals, down", removals, removalsBefore...)
	want("ledger, down", ledger, ledgerBefore...)
	want("mappings, down", `SELECT id, tag_id FROM tag_mappings ORDER BY 1`, "5 1", "6 2")

	// Several tags: the lowest id stays, and nobody keeps a tag only another one's row gave.
	migrate(87)
	mustExec(t, db, `INSERT INTO tag_mapping_tags (mapping_id, tag_id) VALUES (5, 4)`)
	mustExec(t, db, `INSERT INTO person_mapped_tags (person_id, mapping_id, tag_id, given) VALUES
		(1, 5, 4, 1), (2, 5, 4, 1), (3, 6, 5, 1), (4, 5, 4, 1)`)
	mustExec(t, db, `INSERT INTO person_tags (person_id, tag_id, source) VALUES
		(1, 4, 'mapping'), (2, 4, 'manual'), (3, 5, 'mapping'), (4, 4, 'mapping')`)
	migrate(86)
	want("mappings, several", `SELECT id, tag_id FROM tag_mappings ORDER BY 1`, "5 1", "6 2")
	want("ledger, several", ledger, "1 5 1", "2 5 <nil>", "3 6 1", "4 6 2")
	want("links, several", links, "1 1 mapping", "1 3 manual", "2 4 manual", "3 1 mapping")
	want("removals, several", removals, removalsBefore...)

	// The rebuilt tables still cascade, and take the next id.
	mustExec(t, db, `DELETE FROM tags WHERE id = 1`)
	want("a tag deleted after the down", ledger, "3 6 <nil>", "4 6 2")
	migrate(87)
	want("no broken references", `PRAGMA foreign_key_check`)
	mustExec(t, db, `INSERT INTO tag_mappings (field_key, match_kind, norm_value, value) VALUES ('nationality', 'whole', 'irish', 'Irish')`)
	want("ids go on", `SELECT MAX(id) FROM tag_mappings`, "7")
	if _, err := db.Exec(`INSERT INTO tag_mappings (field_key, match_kind, norm_value, value) VALUES ('nationality', 'whole', 'irish', 'IRISH')`); err == nil {
		t.Error("one match took a second mapping")
	}
	mustExec(t, db, `DELETE FROM tag_mappings WHERE id = 6`)
	want("a mapping deleted", `SELECT COUNT(*) FROM person_mapped_tags WHERE mapping_id = 6`, "0")
}
