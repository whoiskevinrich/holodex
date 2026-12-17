package db_test

import (
	"database/sql"
	"testing"
)

// TestMigration0082MultiValueUnitSeparator covers HOLODEX-668: stored multi-values
// move from a newline separator to the unit separator (char 31), so a line break can
// be content in a long-text field. A snapshot of a long-text field keeps its line
// break; every other stored newline was a separator and converts. The down restores
// newline-joined values.
func TestMigration0082MultiValueUnitSeparator(t *testing.T) {
	db, m := openAt(t)
	if err := m.Migrate(81); err != nil {
		t.Fatalf("migrate to 81: %v", err)
	}
	mustExec(t, db, `INSERT INTO videos (id, file_path, file_size, title, file_mtime, indexed_at) VALUES
		(1, '/m/a.mkv', 1, 'A', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`)
	mustExec(t, db, `INSERT INTO entity_enrichment (entity_type, entity_id, provider, field_key, value, external_id, fetched_at) VALUES
		('video', 1, 'provider-1', 'actors', 'Ann'||char(10)||'Bo', 'x:1', '2026-01-01T00:00:00Z'),
		('video', 1, 'provider-1', 'title', 'A', 'x:1', '2026-01-01T00:00:00Z')`)
	mustExec(t, db, `INSERT INTO file_writebacks (video_id, field_key, tag_name, value, source, written_at) VALUES
		(1, 'actors', 'Artist', 'Ann'||char(10)||'Bo', 'manual', '2026-01-01T00:00:00Z')`)
	mustExec(t, db, `INSERT INTO file_writeback_snapshots (video_id, batch_id, field_key, prior_value, written_at) VALUES
		(1, '1', 'actors', 'Ann'||char(10)||'Bo', '2026-01-01T00:00:00Z'),
		(1, '1', 'overview', 'One'||char(10)||'Two', '2026-01-01T00:00:00Z')`)

	if err := m.Migrate(82); err != nil {
		t.Fatalf("migrate to 82: %v", err)
	}
	us := "Ann\x1fBo"
	want := map[string]string{
		`SELECT value FROM entity_enrichment WHERE field_key = 'actors'`:                us,
		`SELECT value FROM entity_enrichment WHERE field_key = 'title'`:                 "A",
		`SELECT value FROM file_writebacks WHERE field_key = 'actors'`:                  us,
		`SELECT prior_value FROM file_writeback_snapshots WHERE field_key = 'actors'`:   us,
		`SELECT prior_value FROM file_writeback_snapshots WHERE field_key = 'overview'`: "One\nTwo",
	}
	for q, w := range want {
		if got := queryString(t, db, q); got != w {
			t.Errorf("after up: %s = %q, want %q", q, got, w)
		}
	}

	// A long-text value stored after the up holds a real line break; the down turns
	// it into a space so every newline is a separator again.
	mustExec(t, db, `INSERT INTO entity_enrichment (entity_type, entity_id, provider, field_key, value, external_id, fetched_at) VALUES
		('video', 1, 'provider-1', 'overview', 'One'||char(10)||'Two', 'x:1', '2026-01-01T00:00:00Z')`)
	if err := m.Migrate(81); err != nil {
		t.Fatalf("migrate down to 81: %v", err)
	}
	down := map[string]string{
		`SELECT value FROM entity_enrichment WHERE field_key = 'actors'`:              "Ann\nBo",
		`SELECT value FROM entity_enrichment WHERE field_key = 'overview'`:            "One Two",
		`SELECT value FROM file_writebacks WHERE field_key = 'actors'`:                "Ann\nBo",
		`SELECT prior_value FROM file_writeback_snapshots WHERE field_key = 'actors'`: "Ann\nBo",
	}
	for q, w := range down {
		if got := queryString(t, db, q); got != w {
			t.Errorf("after down: %s = %q, want %q", q, got, w)
		}
	}
}

func queryString(t *testing.T, db *sql.DB, q string) string {
	t.Helper()
	var v string
	if err := db.QueryRow(q).Scan(&v); err != nil {
		t.Fatalf("%s: %v", q, err)
	}
	return v
}
