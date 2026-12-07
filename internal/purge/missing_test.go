package purge

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"holodex/internal/db"
	"holodex/internal/model"
	"holodex/internal/repo"
)

// F95 trash step and disk rule, through the real repo (testing-strategy §48.3 R5–R6, §48.5).

type missingEnv struct {
	t    *testing.T
	r    *repo.Repo
	db   *sql.DB
	dir  string
	runs []model.JobRun
}

func newMissingEnv(t *testing.T) *missingEnv {
	t.Helper()
	database, err := db.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	return &missingEnv{t: t, r: repo.New(database), db: database, dir: t.TempDir()}
}

func (e *missingEnv) exec(q string, args ...any) {
	e.t.Helper()
	if _, err := e.db.Exec(q, args...); err != nil {
		e.t.Fatalf("exec %q: %v", q, err)
	}
}

// video inserts a row whose file path is under the env's dir (no file on disk), missing for
// the given number of days; days < 0 leaves it present.
func (e *missingEnv) video(name string, days int) int64 {
	e.t.Helper()
	path := filepath.Join(e.dir, name)
	id, err := e.r.UpsertVideo(context.Background(), &model.Video{
		FilePath: path, Title: name, FileSize: 1, FileMtime: time.Now(), IndexedAt: time.Now(),
	}, nil)
	if err != nil {
		e.t.Fatalf("upsert %s: %v", name, err)
	}
	if days >= 0 {
		e.exec(`UPDATE videos SET active = 0 WHERE id = ?`, id)
		e.exec(`UPDATE videos SET missing_since = ? WHERE id = ?`,
			time.Now().Add(-time.Duration(days)*24*time.Hour).UTC().Format(time.RFC3339), id)
	}
	return id
}

func (e *missingEnv) trashed(id int64) bool {
	e.t.Helper()
	var del sql.NullString
	if err := e.db.QueryRow(`SELECT deleted_at FROM videos WHERE id = ?`, id).Scan(&del); err != nil {
		e.t.Fatalf("read %d: %v", id, err)
	}
	return del.Valid
}

func (e *missingEnv) purger(days int, grace time.Duration) *Purger {
	return New(&recordingRepo{Repo: e.r, env: e},
		Config{Grace: grace, RemoveFiles: true, MissingAfterDays: func() int { return days }}, nil)
}

// recordingRepo is the real repo with job runs captured instead of written.
type recordingRepo struct {
	*repo.Repo
	env *missingEnv
}

func (r *recordingRepo) RecordJobRun(_ context.Context, run model.JobRun) error {
	r.env.runs = append(r.env.runs, run)
	return nil
}

// workFamilies attaches one kind of owner work to a video each (P0-4).
var workFamilies = map[string]func(e *missingEnv, id int64){
	"decision": func(e *missingEnv, id int64) {
		e.exec(`INSERT INTO field_source_decisions (entity_type, entity_id, field_key, source, created_at)
			VALUES ('video', ?, 'title', 'manual', '2026-01-01T00:00:00Z')`, id)
	},
	"curation": func(e *missingEnv, id int64) {
		e.exec(`INSERT INTO metadata_curation (entity_type, entity_id, field_key, norm_value, value, action, created_at)
			VALUES ('video', ?, 'actors', 'ada', 'Ada', 'add', '2026-01-01T00:00:00Z')`, id)
	},
	"not-applicable": func(e *missingEnv, id int64) {
		e.exec(`INSERT INTO facet_not_applicable (entity_type, entity_id, canonical_field, created_at)
			VALUES ('video', ?, 'director', '2026-01-01T00:00:00Z')`, id)
	},
	"manual tag": func(e *missingEnv, id int64) {
		e.exec(`INSERT OR IGNORE INTO tags (name) VALUES ('kept')`)
		e.exec(`INSERT INTO video_tags (video_id, tag_id, source) SELECT ?, id, 'manual' FROM tags WHERE name = 'kept'`, id)
	},
	"playlist": func(e *missingEnv, id int64) {
		e.exec(`INSERT OR IGNORE INTO playlists (id, name) VALUES (1, 'Mine')`)
		e.exec(`INSERT INTO playlist_videos (playlist_id, video_id, position) VALUES (1, ?, ?)`, id, id)
	},
	"film": func(e *missingEnv, id int64) {
		e.exec(`INSERT OR IGNORE INTO films (id, name) VALUES (1, 'Film')`)
		e.exec(`INSERT INTO film_videos (film_id, video_id, created_at) VALUES (1, ?, '2026-01-01T00:00:00Z')`, id)
	},
}

// TestTrashStepHoldsBackOwnerWork: every work family holds a video back, provider data alone
// doesn't, and the due list and the held-back list split the past-limit rows exactly (R5, P1).
func TestTrashStepHoldsBackOwnerWork(t *testing.T) {
	e := newMissingEnv(t)
	held := map[int64]string{}
	for name, attach := range workFamilies {
		id := e.video(name+".mkv", 40)
		attach(e, id)
		held[id] = name
	}
	plain := e.video("plain.mkv", 40)
	provider := e.video("provider.mkv", 40)
	e.exec(`INSERT INTO entity_enrichment (entity_type, entity_id, provider, field_key, value, fetched_at)
		VALUES ('video', ?, 'provider-1', 'title', 'X', '2026-01-01T00:00:00Z')`, provider)

	ctx := context.Background()
	cutoff := time.Now().Add(-30 * 24 * time.Hour)
	due, err := e.r.MissingDue(ctx, cutoff)
	if err != nil {
		t.Fatal(err)
	}
	backs, total, err := e.r.MissingHeldBack(ctx, cutoff, 100, 0)
	if err != nil {
		t.Fatal(err)
	}
	var dueIDs, heldIDs []int64
	for _, m := range due {
		dueIDs = append(dueIDs, m.ID)
	}
	for _, m := range backs {
		heldIDs = append(heldIDs, m.ID)
	}
	slices.Sort(dueIDs)
	if !slices.Equal(dueIDs, []int64{plain, provider}) {
		t.Errorf("due = %v, want plain and provider-only %v", dueIDs, []int64{plain, provider})
	}
	if total != len(held) || len(heldIDs) != len(held) {
		t.Errorf("held back = %v (total %d), want one per work family %v", heldIDs, total, held)
	}
	for _, id := range heldIDs {
		if _, ok := held[id]; !ok {
			t.Errorf("held back %d carries no work", id)
		}
	}

	e.purger(30, 0).Sweep(ctx)
	for id, name := range held {
		if e.trashed(id) {
			t.Errorf("video with a %s was trashed", name)
		}
	}
	if !e.trashed(plain) || !e.trashed(provider) {
		t.Errorf("work-free missing videos not trashed")
	}
	if len(e.runs) != 1 || e.runs[0].Detail != "2 missing videos sent to Trash; 6 held back" {
		t.Errorf("runs = %+v, want one run with the trash detail", e.runs)
	}
}

// TestTrashStepCutoffAndSetting: one day short stays; present and already-trashed rows are
// never candidates; 0 turns the step off; lowering the limit takes effect on the next pass
// (R6, P3).
func TestTrashStepCutoffAndSetting(t *testing.T) {
	e := newMissingEnv(t)
	ctx := context.Background()
	short := e.video("short.mkv", 29)
	long := e.video("long.mkv", 10)
	present := e.video("present.mkv", -1)

	e.purger(0, 0).Sweep(ctx)
	if e.trashed(short) || e.trashed(long) || len(e.runs) != 0 {
		t.Fatalf("limit 0 trashed something (runs %d)", len(e.runs))
	}
	e.purger(30, 0).Sweep(ctx)
	if e.trashed(short) || e.trashed(long) || e.trashed(present) {
		t.Errorf("rows under the 30-day limit were trashed")
	}
	e.purger(5, 0).Sweep(ctx)
	if !e.trashed(short) || !e.trashed(long) {
		t.Errorf("lowering the limit to 5 didn't trash the 10- and 29-day rows")
	}
	if e.trashed(present) {
		t.Errorf("a present video was trashed")
	}
}

// TestTrashStepNeedsNotFound: a missing row whose path now holds a file, or whose stat fails
// with anything but "not found", stays out of Trash (P2).
func TestTrashStepNeedsNotFound(t *testing.T) {
	e := newMissingEnv(t)
	ctx := context.Background()
	back := e.video("back.mkv", 40)
	if err := os.WriteFile(filepath.Join(e.dir, "back.mkv"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	blocked := e.video("blocked.mkv", 40)
	gone := e.video("gone.mkv", 40)
	stat = func(p string) (os.FileInfo, error) {
		if filepath.Base(p) == "blocked.mkv" {
			return nil, os.ErrPermission
		}
		return os.Stat(p)
	}
	t.Cleanup(func() { stat = os.Stat })

	e.purger(30, 0).Sweep(ctx)
	if e.trashed(back) {
		t.Errorf("a missing row whose file is back was trashed")
	}
	if e.trashed(blocked) {
		t.Errorf("a row whose path couldn't be checked was trashed")
	}
	if !e.trashed(gone) {
		t.Errorf("a row whose file is really gone wasn't trashed")
	}
}

// TestPurgeNeverDeletesAMissingVideosPath: a video trashed while missing is purged from the
// library while a file that reappeared at its path survives, by the sweep and by purge-now;
// an owner-trashed present video's file is still removed (P4, P5).
func TestPurgeNeverDeletesAMissingVideosPath(t *testing.T) {
	e := newMissingEnv(t)
	ctx := context.Background()
	sweepID := e.video("sweep.mkv", 40)
	nowID := e.video("now.mkv", 40)
	ownerPath := filepath.Join(e.dir, "owner.mkv")
	ownerID := e.video("owner.mkv", -1)
	for _, n := range []string{"owner.mkv"} {
		if err := os.WriteFile(filepath.Join(e.dir, n), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// P5: trashed by this sweep, not purged by the same sweep, even with a short grace.
	e.purger(30, time.Hour).Sweep(ctx)
	if !e.trashed(sweepID) || !e.trashed(nowID) {
		t.Fatalf("missing rows not trashed")
	}
	if _, _, err := e.r.PurgePath(ctx, sweepID); err != nil {
		t.Fatalf("row trashed this pass was purged by the same pass: %v", err)
	}

	// The files come back while the rows sit in Trash.
	for _, n := range []string{"sweep.mkv", "now.mkv"} {
		if err := os.WriteFile(filepath.Join(e.dir, n), []byte("back"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := e.r.SoftDelete(ctx, ownerID); err != nil {
		t.Fatal(err)
	}
	e.exec(`UPDATE videos SET deleted_at = '2020-01-01T00:00:00Z' WHERE id IN (?, ?)`, sweepID, ownerID)

	p := e.purger(30, time.Hour)
	p.Sweep(ctx)
	if err := p.PurgeNow(ctx, nowID); err != nil {
		t.Fatalf("purge now: %v", err)
	}
	for _, id := range []int64{sweepID, nowID, ownerID} {
		if _, _, err := e.r.PurgePath(ctx, id); !errors.Is(err, repo.ErrNotFound) {
			t.Errorf("row %d not purged: %v", id, err)
		}
	}
	for _, n := range []string{"sweep.mkv", "now.mkv"} {
		if b, err := os.ReadFile(filepath.Join(e.dir, n)); err != nil || string(b) != "back" {
			t.Errorf("purging a missing video touched %s: %q, %v", n, b, err)
		}
	}
	if _, err := os.Stat(ownerPath); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("owner-trashed present video's file survived purge: %v", err)
	}
}
