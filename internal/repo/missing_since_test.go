package repo_test

import (
	"context"
	"database/sql"
	"testing"
)

func missingSince(t *testing.T, db *sql.DB, id int64) sql.NullString {
	t.Helper()
	var s sql.NullString
	if err := db.QueryRow(`SELECT missing_since FROM videos WHERE id = ?`, id).Scan(&s); err != nil {
		t.Fatalf("read missing_since %d: %v", id, err)
	}
	return s
}

// TestDeactivateExceptSparesUnreadableDirs covers F95 P0-3 (§48.3 R4): rows under a spared
// directory, nested or not, stay active with no clock; a sibling whose name only shares the
// prefix is reconciled as usual, and is stamped.
func TestDeactivateExceptSparesUnreadableDirs(t *testing.T) {
	r, db := newRepoDB(t)
	ctx := context.Background()
	inDir, _ := r.UpsertVideo(ctx, sampleVideo("/m/show/a.mkv", "A", nil, nil), nil)
	nested, _ := r.UpsertVideo(ctx, sampleVideo("/m/show/s1/b.mkv", "B", nil, nil), nil)
	sibling, _ := r.UpsertVideo(ctx, sampleVideo("/m/showcase/c.mkv", "C", nil, nil), nil)

	n, err := r.DeactivateExcept(ctx, nil, []string{"/m/show/"})
	if err != nil {
		t.Fatalf("deactivate: %v", err)
	}
	if n != 1 {
		t.Errorf("deactivated %d, want 1 (only the sibling)", n)
	}
	for _, id := range []int64{inDir, nested} {
		if s := missingSince(t, db, id); s.Valid {
			t.Errorf("spared row %d stamped %q", id, s.String)
		}
	}
	if s := missingSince(t, db, sibling); !s.Valid {
		t.Errorf("deactivated sibling has no clock")
	}
}

// TestRestoreRestartsMissingClock covers F95 P0-7 (§48.3 R7): restoring a video trashed while
// missing starts its clock again now; restoring one trashed while present leaves it NULL.
func TestRestoreRestartsMissingClock(t *testing.T) {
	r, db := newRepoDB(t)
	ctx := context.Background()
	missing, _ := r.UpsertVideo(ctx, sampleVideo("/m/gone.mkv", "Gone", nil, nil), nil)
	present, _ := r.UpsertVideo(ctx, sampleVideo("/m/here.mkv", "Here", nil, nil), nil)
	if _, err := r.DeactivateExcept(ctx, []int64{present}, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE videos SET missing_since = '2025-01-01T00:00:00Z' WHERE id = ?`, missing); err != nil {
		t.Fatal(err)
	}
	for _, id := range []int64{missing, present} {
		if err := r.SoftDelete(ctx, id); err != nil {
			t.Fatalf("soft delete %d: %v", id, err)
		}
		if err := r.Restore(ctx, id); err != nil {
			t.Fatalf("restore %d: %v", id, err)
		}
	}
	if s := missingSince(t, db, missing); !s.Valid || s.String <= "2025-01-01T00:00:00Z" {
		t.Errorf("restored missing video clock = %v, want restarted now", s)
	}
	if s := missingSince(t, db, present); s.Valid {
		t.Errorf("restored present video clock = %q, want NULL", s.String)
	}
}

// TestDeactivateExceptLeavesTrashedRows: a row the owner trashed while present keeps
// active = 1 when its file isn't walked, so purge still removes the file (F95 P0-8,
// code review 2026-12-07).
func TestDeactivateExceptLeavesTrashedRows(t *testing.T) {
	r, db := newRepoDB(t)
	ctx := context.Background()
	id, _ := r.UpsertVideo(ctx, sampleVideo("/m/trashed.mkv", "T", nil, nil), nil)
	if err := r.SoftDelete(ctx, id); err != nil {
		t.Fatal(err)
	}
	if _, err := r.DeactivateExcept(ctx, nil, nil); err != nil {
		t.Fatal(err)
	}
	if _, missing, err := r.PurgePath(ctx, id); err != nil || missing {
		t.Errorf("trashed row reads missing=%v (err %v), want present so purge unlinks", missing, err)
	}
	if s := missingSince(t, db, id); s.Valid {
		t.Errorf("trashed row stamped %q", s.String)
	}
}
