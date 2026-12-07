package db_test

import (
	"database/sql"
	"testing"
	"time"
)

// TestMigration0080MissingSince covers F95 P0-1 and P0-5 (testing-strategy §48.3 R1–R3 at the
// schema level): the up stamps only rows that are missing and not trashed, with the upgrade time;
// the triggers stamp on the 1 -> 0 edge only and clear on any reactivation; the down drops it all.
func TestMigration0080MissingSince(t *testing.T) {
	db, m := openAt(t)
	if err := m.Migrate(79); err != nil {
		t.Fatalf("migrate to 79: %v", err)
	}
	mustExec(t, db, `INSERT INTO videos (id, file_path, file_size, title, file_mtime, indexed_at, active, deleted_at) VALUES
		(1, '/m/live.mkv',    1, 'Live',    '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z', 1, NULL),
		(2, '/m/missing.mkv', 1, 'Missing', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z', 0, NULL),
		(3, '/m/trashed.mkv', 1, 'Trashed', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z', 0, '2026-01-02T00:00:00Z'),
		(4, '/m/later.mkv',   1, 'Later',   '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z', 1, NULL)`)

	before := time.Now().UTC().Add(-time.Second)
	if err := m.Migrate(80); err != nil {
		t.Fatalf("migrate to 80: %v", err)
	}
	after := time.Now().UTC().Add(time.Second)

	stamp := func(id int) sql.NullString {
		t.Helper()
		var s sql.NullString
		if err := db.QueryRow(`SELECT missing_since FROM videos WHERE id = ?`, id).Scan(&s); err != nil {
			t.Fatalf("read missing_since %d: %v", id, err)
		}
		return s
	}
	within := func(s sql.NullString) bool {
		ts, err := time.Parse(time.RFC3339, s.String)
		return s.Valid && err == nil && !ts.Before(before.Truncate(time.Second)) && !ts.After(after)
	}

	// Up: only the missing, untrashed row is stamped, and with the upgrade time (not backdated).
	if s := stamp(2); !within(s) {
		t.Errorf("missing row stamp = %v, want the upgrade time", s)
	}
	for _, id := range []int{1, 3, 4} {
		if s := stamp(id); s.Valid {
			t.Errorf("row %d stamped %q, want NULL", id, s.String)
		}
	}

	// Stamp trigger: a live row going missing is stamped.
	mustExec(t, db, `UPDATE videos SET active = 0 WHERE id = 4`)
	if s := stamp(4); !within(s) {
		t.Errorf("deactivated row stamp = %v, want now", s)
	}
	// Re-deactivating an already-missing row never resets its older stamp.
	mustExec(t, db, `UPDATE videos SET missing_since = '2025-01-01T00:00:00Z' WHERE id = 2`)
	mustExec(t, db, `UPDATE videos SET active = 0 WHERE id = 2`)
	if s := stamp(2); s.String != "2025-01-01T00:00:00Z" {
		t.Errorf("re-deactivation reset the stamp to %q", s.String)
	}

	// Clear trigger: any path setting active = 1 clears it, including an upsert's DO UPDATE.
	mustExec(t, db, `UPDATE videos SET active = 1 WHERE id = 2`)
	if s := stamp(2); s.Valid {
		t.Errorf("reactivated row still stamped %q", s.String)
	}
	mustExec(t, db, `INSERT INTO videos (file_path, file_size, title, file_mtime, indexed_at) VALUES
		('/m/later.mkv', 2, 'Later', '2026-01-03T00:00:00Z', '2026-01-03T00:00:00Z')
		ON CONFLICT(file_path) DO UPDATE SET active = 1`)
	if s := stamp(4); s.Valid {
		t.Errorf("upserted row still stamped %q", s.String)
	}
	// A write that doesn't touch active leaves the clock alone.
	mustExec(t, db, `UPDATE videos SET active = 0 WHERE id = 1`)
	was := stamp(1)
	mustExec(t, db, `UPDATE videos SET title = 'Renamed' WHERE id = 1`)
	if s := stamp(1); s != was {
		t.Errorf("unrelated write changed the stamp: %v -> %v", was, s)
	}

	// Down drops the column and both triggers.
	if err := m.Migrate(79); err != nil {
		t.Fatalf("migrate down to 79: %v", err)
	}
	if c := count(t, db, `SELECT COUNT(*) FROM pragma_table_info('videos') WHERE name = 'missing_since'`); c != 0 {
		t.Errorf("missing_since column survived the down")
	}
	if c := count(t, db, `SELECT COUNT(*) FROM sqlite_master WHERE name LIKE 'videos_missing_since_%'`); c != 0 {
		t.Errorf("%d triggers survived the down", c)
	}
}
