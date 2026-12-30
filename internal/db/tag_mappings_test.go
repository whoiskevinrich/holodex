package db_test

import "testing"

// TestMigration0086TagMappings (HOLODEX-707): existing person tags become the owner's, one
// match has one mapping, the cascades clear what they should, and the down leaves only the
// owner's tags. testing-strategy §66.1 M1.
func TestMigration0086TagMappings(t *testing.T) {
	db, m := openAt(t)
	if err := m.Migrate(85); err != nil {
		t.Fatalf("migrate to 85: %v", err)
	}
	mustExec(t, db, `INSERT INTO people (id, name) VALUES (1, 'Ana'), (2, 'Ben')`)
	mustExec(t, db, `INSERT INTO tags (id, name) VALUES (1, 'british'), (2, 'english'), (3, 'comedian')`)
	mustExec(t, db, `INSERT INTO person_tags (person_id, tag_id) VALUES (1, 3)`)
	if err := m.Migrate(86); err != nil {
		t.Fatalf("migrate to 86: %v", err)
	}
	if n := count(t, db, `SELECT COUNT(*) FROM person_tags WHERE source = 'manual'`); n != 1 {
		t.Error("an existing tag did not become the owner's")
	}

	const add = `INSERT INTO tag_mappings (id, field_key, match_kind, norm_value, value, tag_id) VALUES `
	mustExec(t, db, add+`(1, 'nationality', 'whole', 'british', 'British', 1), (2, 'nationality', 'ending', 'british', 'British', 2)`)
	if _, err := db.Exec(add + `(3, 'nationality', 'whole', 'british', 'BRITISH', 2)`); err == nil {
		t.Error("one match took a second mapping")
	}
	if _, err := db.Exec(add + `(3, 'nationality', 'start', 'x', 'x', 2)`); err == nil {
		t.Error("an unknown kind of match was accepted")
	}
	mustExec(t, db, `INSERT INTO person_tags (person_id, tag_id, source) VALUES (1, 1, 'mapping'), (2, 2, 'mapping')`)
	mustExec(t, db, `INSERT INTO person_mapped_tags (person_id, mapping_id, tag_id) VALUES (1, 1, 1), (1, 2, 1), (2, 2, 2)`)
	mustExec(t, db, `INSERT INTO person_tag_removals (person_id, tag_id) VALUES (2, 1)`)

	mustExec(t, db, `DELETE FROM tags WHERE id = 1`)
	if n := count(t, db, `SELECT COUNT(*) FROM tag_mappings`); n != 1 {
		t.Errorf("%d mappings after deleting a tag, want the other tag's", n)
	}
	if n := count(t, db, `SELECT COUNT(*) FROM person_mapped_tags WHERE person_id = 1 AND mapping_id = 2 AND tag_id IS NULL`); n != 1 {
		t.Error("the other mapping's match still names the deleted tag")
	}
	if n := count(t, db, `SELECT COUNT(*) FROM person_mapped_tags`); n != 2 {
		t.Errorf("%d ledger rows, want the deleted mapping's gone", n)
	}
	if n := count(t, db, `SELECT COUNT(*) FROM person_tag_removals`); n != 0 {
		t.Error("a removal of a deleted tag stayed")
	}

	if err := m.Migrate(85); err != nil {
		t.Fatalf("migrate down to 85: %v", err)
	}
	if n := count(t, db, `SELECT COUNT(*) FROM person_tags WHERE tag_id = 3`); n != 1 {
		t.Error("the down lost the owner's tag")
	}
	if n := count(t, db, `SELECT COUNT(*) FROM person_tags`); n != 1 {
		t.Errorf("%d person tags after the down, want only the owner's", n)
	}
	if n := count(t, db, `SELECT COUNT(*) FROM sqlite_master WHERE name LIKE '%mapped_tags%' OR name LIKE '%tag_mappings%' OR name LIKE '%tag_removals%'`); n != 0 {
		t.Errorf("%d objects survived the down", n)
	}
	if err := m.Migrate(86); err != nil {
		t.Fatalf("migrate up again: %v", err)
	}
}
