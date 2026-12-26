package db_test

import "testing"

// TestMigration0083PersonTags (HOLODEX-39): the up leaves existing orphan stamps alone, and
// the down restores 0059's video-only rule, stamping a tag that only people used.
func TestMigration0083PersonTags(t *testing.T) {
	db, m := openAt(t)
	if err := m.Migrate(82); err != nil {
		t.Fatalf("migrate to 82: %v", err)
	}
	mustExec(t, db, `INSERT INTO people (id, name) VALUES (1, 'Ana')`)
	mustExec(t, db, `INSERT INTO tags (id, name) VALUES (1, 'comedian'), (2, 'unused')`)
	mustExec(t, db, `UPDATE tags SET orphaned_at = '2025-01-01T00:00:00Z' WHERE id = 2`)
	if err := m.Migrate(83); err != nil {
		t.Fatalf("migrate to 83: %v", err)
	}
	mustExec(t, db, `INSERT INTO person_tags (person_id, tag_id) VALUES (1, 1)`)
	if n := count(t, db, `SELECT COUNT(*) FROM tags WHERE id = 1 AND orphaned_at IS NULL`); n != 1 {
		t.Error("a person's tag is still stamped as unused")
	}

	if err := m.Migrate(82); err != nil {
		t.Fatalf("migrate down to 82: %v", err)
	}
	if n := count(t, db, `SELECT COUNT(*) FROM tags WHERE id = 1 AND orphaned_at IS NOT NULL`); n != 1 {
		t.Error("the down left a tag with no links unstamped")
	}
	if n := count(t, db, `SELECT COUNT(*) FROM tags WHERE id = 2 AND orphaned_at = '2025-01-01T00:00:00Z'`); n != 1 {
		t.Error("the migration reset an unused tag's clock")
	}
	if n := count(t, db, `SELECT COUNT(*) FROM sqlite_master WHERE name LIKE '%person_tags%'`); n != 0 {
		t.Errorf("%d person_tags objects survived the down", n)
	}
	if n := count(t, db, `SELECT COUNT(*) FROM sqlite_master WHERE name = 'video_tags_ad_orphan' AND sql NOT LIKE '%person_tags%'`); n != 1 {
		t.Error("video_tags_ad_orphan was not restored")
	}
}

// TestMigration0084PersonTagWriteback (HOLODEX-690): no tag's switch changes, the actor switch
// starts off, and the down removes every column.
func TestMigration0084PersonTagWriteback(t *testing.T) {
	db, m := openAt(t)
	if err := m.Migrate(83); err != nil {
		t.Fatalf("migrate to 83: %v", err)
	}
	mustExec(t, db, `INSERT INTO tags (id, name, writeback_enabled) VALUES (1, 'british', 1), (2, 'blonde', 0)`)
	if err := m.Migrate(84); err != nil {
		t.Fatalf("migrate to 84: %v", err)
	}
	if n := count(t, db, `SELECT COUNT(*) FROM tags WHERE writeback_from_people = 0 AND writeback_enabled = (id = 1)`); n != 2 {
		t.Errorf("%d of 2 tags kept their switch with the actor switch off", n)
	}
	if err := m.Migrate(83); err != nil {
		t.Fatalf("migrate down to 83: %v", err)
	}
	if n := count(t, db, `SELECT COUNT(*) FROM sqlite_master WHERE sql LIKE '%writeback_from_people%' OR sql LIKE '%person_file_tags%'`); n != 0 {
		t.Errorf("%d objects still name the new columns after the down", n)
	}
}
