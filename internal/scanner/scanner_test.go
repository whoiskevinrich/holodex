package scanner

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"holodex/internal/metadata"
	"holodex/internal/model"
	"holodex/internal/repo"
)

// fakeRepo is an in-memory Repository keyed by canonical path.
type fakeRepo struct {
	mu       sync.Mutex
	nextID   int64
	byPath   map[string]repo.VideoStat
	active   map[int64]bool
	deleted  map[int64]bool   // soft-deleted ids (F24)
	fps      map[int64]string // stored content fingerprints (F79)
	uparts   int              // upsert call count
	repoints int              // repoint call count (F79)
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{byPath: map[string]repo.VideoStat{}, active: map[int64]bool{}, deleted: map[int64]bool{},
		fps: map[int64]string{}}
}

func (f *fakeRepo) fp(id int64) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.fps[id]
}

func (f *fakeRepo) HasSizeTwin(_ context.Context, size int64) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, st := range f.byPath {
		if st.Size == size && !f.deleted[st.ID] {
			return true, nil
		}
	}
	return false, nil
}

// MoveCandidates matches on the fingerprint only; the legacy exact-facts rule
// is covered against real SQLite in internal/repo.
func (f *fakeRepo) MoveCandidates(_ context.Context, v *model.Video) ([]repo.MoveCandidate, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []repo.MoveCandidate
	for p, st := range f.byPath {
		if st.Size == v.FileSize && !f.deleted[st.ID] && v.ContentFP != "" && f.fps[st.ID] == v.ContentFP {
			out = append(out, repo.MoveCandidate{ID: st.ID, FilePath: p, Active: f.active[st.ID]})
		}
	}
	return out, nil
}

func (f *fakeRepo) RepointVideo(_ context.Context, id int64, v *model.Video, _ []model.ExtraMetadata) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.deleted[id] {
		return fmt.Errorf("repoint %d: deleted", id)
	}
	for p, st := range f.byPath {
		if st.ID == id {
			delete(f.byPath, p)
			st.Size, st.Mtime = v.FileSize, v.FileMtime
			st.FingerprintKnown = v.ContentFP != ""
			f.byPath[v.FilePath] = st
			f.fps[id] = v.ContentFP
			f.active[id] = true
			f.repoints++
			return nil
		}
	}
	return fmt.Errorf("repoint %d: no row", id)
}

// The fold is exercised against real SQLite (internal/repo, move_integration_test).
func (f *fakeRepo) FoldPairs(context.Context) ([]repo.FoldPair, []int64, error) { return nil, nil, nil }

func (f *fakeRepo) FoldMovedVideo(context.Context, int64, int64) error { return nil }
func (f *fakeRepo) PendingRenameTarget(context.Context, string) (int64, bool, error) {
	return 0, false, nil
}
func (f *fakeRepo) NoteRepointed(context.Context, int64, string, string) error { return nil }
func (f *fakeRepo) PathByID(context.Context, int64) (string, error)            { return "", nil }

func (f *fakeRepo) SetContentFingerprint(_ context.Context, id int64, fp string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.fps[id] = fp
	for p, st := range f.byPath {
		if st.ID == id {
			st.FingerprintKnown = true
			f.byPath[p] = st
		}
	}
	return nil
}

func (f *fakeRepo) StatByPath(_ context.Context, path string) (repo.VideoStat, bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	st, ok := f.byPath[path]
	if ok {
		st.Active = f.active[st.ID]
		st.Deleted = f.deleted[st.ID]
	}
	return st, ok, nil
}

// markDeleted simulates an owner soft-delete on an already-indexed row (F24).
func (f *fakeRepo) markDeleted(id int64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.deleted[id] = true
}

func (f *fakeRepo) UpsertVideo(_ context.Context, v *model.Video, _ []model.ExtraMetadata) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.uparts++
	st, ok := f.byPath[v.FilePath]
	if !ok {
		f.nextID++
		st = repo.VideoStat{ID: f.nextID}
	}
	st.Size, st.Mtime = v.FileSize, v.FileMtime
	st.FileTagsKnown = true // UpsertVideo always records file_tags (ADR-111 D1)
	st.FingerprintKnown = v.ContentFP != ""
	f.fps[st.ID] = v.ContentFP
	f.byPath[v.FilePath] = st
	f.active[st.ID] = true
	return st.ID, nil
}

func (f *fakeRepo) Reactivate(_ context.Context, id int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.active[id] = true
	return nil
}

func (f *fakeRepo) DeactivateExcept(_ context.Context, seen []int64, spare []string) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	keep := map[int64]bool{}
	for _, id := range seen {
		keep[id] = true
	}
	for path, st := range f.byPath {
		for _, dir := range spare {
			if strings.HasPrefix(path, dir) {
				keep[st.ID] = true
			}
		}
	}
	var n int64
	for id, isActive := range f.active {
		if isActive && !keep[id] {
			f.active[id] = false
			n++
		}
	}
	return n, nil
}

func (f *fakeRepo) LibraryCounts(context.Context) (repo.LibraryCounts, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var c repo.LibraryCounts
	for _, isActive := range f.active {
		if isActive {
			c.VideosActive++
		}
	}
	return c, nil
}

// stubExtractor returns fixed metadata without external binaries.
type stubExtractor struct{}

func (stubExtractor) Extract(_ context.Context, path string) (metadata.Extracted, error) {
	return metadata.Extracted{Title: filepath.Base(path), Width: 1920, Height: 1080, DurationSec: 60}, nil
}

// failingExtractor fails every file whose name starts with "bad", quoting the
// absolute path the way an os/exec error would.
type failingExtractor struct{}

func (failingExtractor) Extract(ctx context.Context, path string) (metadata.Extracted, error) {
	if strings.HasPrefix(filepath.Base(path), "bad") {
		return metadata.Extracted{}, fmt.Errorf("exiftool %s: File is empty", path)
	}
	return stubExtractor{}.Extract(ctx, path)
}

// artExtractor reports a configurable embedded-cover-art flag.
type artExtractor struct{ hasArt bool }

func (a artExtractor) Extract(_ context.Context, path string) (metadata.Extracted, error) {
	return metadata.Extracted{
		Title: filepath.Base(path), Width: 1920, Height: 1080, DurationSec: 60,
		HasCoverArt: a.hasArt,
	}, nil
}

// fakeThumbnailer records pipeline calls.
type fakeThumbnailer struct {
	mu        sync.Mutex
	extracted []int64
	enqueued  []int64
	extractOK bool
}

func (f *fakeThumbnailer) ExtractEmbedded(_ context.Context, id int64, _ string) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.extracted = append(f.extracted, id)
	return f.extractOK, nil
}

func (f *fakeThumbnailer) Enqueue(id int64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.enqueued = append(f.enqueued, id)
}

// fakeRecorder captures job-history records for the status/recording test.
type fakeRecorder struct {
	mu   sync.Mutex
	runs []model.JobRun
}

func (f *fakeRecorder) RecordJobRun(_ context.Context, run model.JobRun) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.runs = append(f.runs, run)
	return nil
}

func TestScanStatusAndRecord(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "a.mkv"), 100)
	s := newTestScanner(dir, newFakeRepo())
	rec := &fakeRecorder{}
	s.SetJobRecorder(rec)

	// Idle, no history before the first pass.
	if st := s.Status(); st.State != "idle" || st.LastRun != nil {
		t.Fatalf("pre-scan status = %+v, want idle with no last run", st)
	}

	if err := s.ScanOnce(context.Background()); err != nil {
		t.Fatalf("scan: %v", err)
	}

	st := s.Status()
	if st.State != "idle" {
		t.Errorf("state = %q, want idle after completion", st.State)
	}
	if st.LastRun == nil {
		t.Fatal("last run nil after a completed scan")
	}
	if st.LastRun.Trigger != model.TriggerPeriodic {
		t.Errorf("last-run trigger = %q, want periodic", st.LastRun.Trigger)
	}
	if st.LastRun.Added != 1 {
		t.Errorf("last-run added = %d, want 1", st.LastRun.Added)
	}

	rec.mu.Lock()
	defer rec.mu.Unlock()
	if len(rec.runs) != 1 {
		t.Fatalf("recorded runs = %d, want 1", len(rec.runs))
	}
	if rec.runs[0].Kind != model.JobKindScan || rec.runs[0].Status != model.JobStatusOK {
		t.Errorf("recorded run = %+v, want scan/success", rec.runs[0])
	}
}

// With no media path there is nothing to scan: TriggerRescan says so rather than
// reporting a scan as already running (HOLODEX-563), and a held scanMu still
// reads as already running.
func TestTriggerRescanNoMediaPath(t *testing.T) {
	s := newTestScanner("", newFakeRepo())
	if started, err := s.TriggerRescan(); started || err != ErrNoMediaPath {
		t.Errorf("TriggerRescan() = %v, %v; want false, ErrNoMediaPath", started, err)
	}

	s = newTestScanner(t.TempDir(), newFakeRepo())
	s.scanMu.Lock()
	defer s.scanMu.Unlock()
	if started, err := s.TriggerRescan(); started || err != nil {
		t.Errorf("TriggerRescan() while running = %v, %v; want false, nil", started, err)
	}
}

func TestThumbnailHook(t *testing.T) {
	cases := []struct {
		name          string
		hasArt        bool
		extractOK     bool
		wantExtracted bool
		wantEnqueued  bool
	}{
		{"embedded art extracted", true, true, true, false},
		{"art flagged but extract fails -> generate", true, false, true, true},
		{"no art -> generate", false, false, false, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			writeFile(t, filepath.Join(dir, "a.mkv"), 100)
			fr := newFakeRepo()
			s := New(Config{MediaPath: dir, FollowSymlinks: true, MaxDepth: 64, MinAge: time.Minute, Workers: 1},
				slog.New(slog.NewTextHandler(io.Discard, nil)), fr, artExtractor{hasArt: c.hasArt})
			ft := &fakeThumbnailer{extractOK: c.extractOK}
			s.SetThumbnailer(ft)

			if err := s.ScanOnce(context.Background()); err != nil {
				t.Fatal(err)
			}
			if got := len(ft.extracted) > 0; got != c.wantExtracted {
				t.Errorf("extracted=%v, want %v", got, c.wantExtracted)
			}
			if got := len(ft.enqueued) > 0; got != c.wantEnqueued {
				t.Errorf("enqueued=%v, want %v", got, c.wantEnqueued)
			}
		})
	}
}

func writeFile(t *testing.T, path string, size int) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, make([]byte, size), 0o644); err != nil {
		t.Fatal(err)
	}
	// Backdate mtime so the MinAge guard never skips fixtures.
	old := time.Now().Add(-time.Hour)
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatal(err)
	}
}

func newTestScanner(media string, r Repository) *Scanner {
	return New(Config{MediaPath: media, FollowSymlinks: true, MaxDepth: 64, MinAge: time.Minute, Workers: 2},
		slog.New(slog.NewTextHandler(io.Discard, nil)), r, stubExtractor{})
}

func TestScanAddsSkipsAndRemoves(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "a.mkv"), 100)
	writeFile(t, filepath.Join(dir, "sub", "b.mp4"), 200)
	writeFile(t, filepath.Join(dir, "notes.txt"), 10) // ignored (non-media)

	fr := newFakeRepo()
	s := newTestScanner(dir, fr)
	ctx := context.Background()

	// First scan: both media files indexed.
	if err := s.ScanOnce(ctx); err != nil {
		t.Fatalf("scan 1: %v", err)
	}
	if fr.uparts != 2 {
		t.Errorf("first scan upserts = %d, want 2", fr.uparts)
	}

	// Second scan, unchanged: no new extraction/upsert.
	if err := s.ScanOnce(ctx); err != nil {
		t.Fatalf("scan 2: %v", err)
	}
	if fr.uparts != 2 {
		t.Errorf("unchanged rescan upserts = %d, want still 2", fr.uparts)
	}

	// Remove one file: reconciliation deactivates it.
	if err := os.Remove(filepath.Join(dir, "a.mkv")); err != nil {
		t.Fatal(err)
	}
	if err := s.ScanOnce(ctx); err != nil {
		t.Fatalf("scan 3: %v", err)
	}
	if n := activeCount(fr); n != 1 {
		t.Errorf("active after removal = %d, want 1", n)
	}
}

func TestWatcherIndexesNewFile(t *testing.T) {
	dir := t.TempDir()
	fr := newFakeRepo()
	// MinAge 0 so a freshly created file isn't held by the mid-copy guard.
	s := New(Config{MediaPath: dir, FollowSymlinks: true, MaxDepth: 64, MinAge: 0, Workers: 2},
		slog.New(slog.NewTextHandler(io.Discard, nil)), fr, stubExtractor{})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go s.Run(ctx, time.Hour) // long interval → only the fs-watcher can trigger a re-scan

	time.Sleep(300 * time.Millisecond) // let the watcher attach
	writeFile(t, filepath.Join(dir, "new.mkv"), 100)

	// Watcher debounces ~2s before scanning; poll for the resulting upsert.
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		fr.mu.Lock()
		n := fr.uparts
		fr.mu.Unlock()
		if n >= 1 {
			return
		}
		time.Sleep(150 * time.Millisecond)
	}
	t.Fatal("fs-watcher did not index the new file within 8s")
}

func TestChangedFileIsReindexed(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.mkv")
	writeFile(t, path, 100)

	fr := newFakeRepo()
	s := newTestScanner(dir, fr)
	ctx := context.Background()
	_ = s.ScanOnce(ctx)

	// Grow the file and backdate again -> (size,mtime) differ -> re-extract.
	writeFile(t, path, 500)
	_ = s.ScanOnce(ctx)
	if fr.uparts != 2 {
		t.Errorf("upserts after change = %d, want 2", fr.uparts)
	}
}

// HOLODEX-468: a row indexed before migration 0054 has file_tags NULL. An
// unchanged file with such a row is re-extracted once — filling file_tags —
// and skipped on every scan after that.
func TestUnknownFileTagsReextractedOnce(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.mkv")
	writeFile(t, path, 100)

	fr := newFakeRepo()
	s := newTestScanner(dir, fr)
	ft := &fakeThumbnailer{}
	s.SetThumbnailer(ft)
	extracts := 0
	s.SetExtractionRunner(func(context.Context, int64) error { extracts++; return nil })
	ctx := context.Background()
	if err := s.ScanOnce(ctx); err != nil {
		t.Fatalf("scan 1: %v", err)
	}

	// Simulate the pre-0054 row: file_tags never recorded.
	fr.mu.Lock()
	st := fr.byPath[path]
	st.FileTagsKnown = false
	fr.byPath[path] = st
	fr.mu.Unlock()

	if err := s.ScanOnce(ctx); err != nil {
		t.Fatalf("scan 2: %v", err)
	}
	if fr.uparts != 2 {
		t.Errorf("upserts after unknown-file-tags rescan = %d, want 2 (one re-extract)", fr.uparts)
	}
	if last := s.Status().LastRun; last == nil || last.Updated != 1 {
		t.Errorf("re-extract should count as 1 updated; last run = %+v", last)
	}
	// The file is unchanged: no second thumbnail or filename-extraction pass.
	if extracts != 1 || len(ft.enqueued) != 1 {
		t.Errorf("post-upsert hooks after fill: extracts=%d thumbs=%d, want 1/1 (first scan only)", extracts, len(ft.enqueued))
	}

	if err := s.ScanOnce(ctx); err != nil {
		t.Fatalf("scan 3: %v", err)
	}
	if fr.uparts != 2 {
		t.Errorf("upserts after file_tags filled = %d, want still 2 (fast-path)", fr.uparts)
	}
}

func activeCount(fr *fakeRepo) int {
	fr.mu.Lock()
	defer fr.mu.Unlock()
	n := 0
	for _, a := range fr.active {
		if a {
			n++
		}
	}
	return n
}

// Issue #26: a row deactivated by a transient empty walk must be reactivated when
// the file reappears unchanged — without re-extraction (no new upsert).
func TestReactivatesUnchangedFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.mkv")
	writeFile(t, path, 100)

	fr := newFakeRepo()
	s := newTestScanner(dir, fr)
	ctx := context.Background()

	if err := s.ScanOnce(ctx); err != nil {
		t.Fatalf("scan 1: %v", err)
	}
	if activeCount(fr) != 1 {
		t.Fatalf("active after first scan = %d, want 1", activeCount(fr))
	}

	// Simulate a prior pass having deactivated the row (e.g. a one-off empty walk).
	if _, err := fr.DeactivateExcept(ctx, nil, nil); err != nil {
		t.Fatal(err)
	}
	if activeCount(fr) != 0 {
		t.Fatalf("active after forced deactivation = %d, want 0", activeCount(fr))
	}

	// Next scan sees the file unchanged: it must reactivate without re-extracting.
	if err := s.ScanOnce(ctx); err != nil {
		t.Fatalf("scan 2: %v", err)
	}
	if activeCount(fr) != 1 {
		t.Errorf("active after reactivation scan = %d, want 1", activeCount(fr))
	}
	if fr.uparts != 1 {
		t.Errorf("upserts after reactivation = %d, want still 1 (no re-extract)", fr.uparts)
	}
	if st := s.Status(); st.LastRun == nil || st.LastRun.Updated != 1 {
		t.Errorf("reactivation should count as 1 updated; last run = %+v", st.LastRun)
	}
}

// F24.3 (the cardinal invariant): a soft-deleted row whose file is still on disk
// must survive a re-scan untouched — never reactivated, never re-extracted, never
// deactivated (it's recorded as seen). This is what storing the delete in `active`
// could not guarantee: the #26 reactivation fast-path would otherwise resurrect it.
func TestSoftDeletedRowSurvivesRescan(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.mkv")
	writeFile(t, path, 100)

	fr := newFakeRepo()
	s := newTestScanner(dir, fr)
	ctx := context.Background()

	if err := s.ScanOnce(ctx); err != nil {
		t.Fatalf("scan 1: %v", err)
	}
	if fr.uparts != 1 || activeCount(fr) != 1 {
		t.Fatalf("after first scan: upserts=%d active=%d", fr.uparts, activeCount(fr))
	}

	// Owner soft-deletes the row; its file remains on disk, unchanged.
	fr.markDeleted(1)

	if err := s.ScanOnce(ctx); err != nil {
		t.Fatalf("scan 2: %v", err)
	}
	// No re-extract (upserts unchanged) and not deactivated by end-of-scan
	// reconciliation (recorded as seen → still "active" on the disk-presence axis).
	if fr.uparts != 1 {
		t.Errorf("upserts after rescan of soft-deleted file = %d, want still 1 (no re-extract)", fr.uparts)
	}
	if !fr.active[1] {
		t.Errorf("soft-deleted row was deactivated by the rescan; it should be left as-is")
	}
	if !fr.deleted[1] {
		t.Errorf("soft-delete flag was cleared by the rescan")
	}
	// The pass counts it as skipped, not added/updated.
	if st := s.Status(); st.LastRun == nil || st.LastRun.Added != 0 || st.LastRun.Updated != 0 {
		t.Errorf("soft-deleted file should not count as added/updated; last run = %+v", st.LastRun)
	}
}

// Issue #26: a walk that sees zero media files (a transiently empty/unreadable
// media root) must NOT mass-deactivate the existing library.
func TestZeroFileWalkSkipsDeactivation(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "a.mkv"), 100)
	writeFile(t, filepath.Join(dir, "b.mp4"), 200)

	fr := newFakeRepo()
	s := newTestScanner(dir, fr)
	ctx := context.Background()

	if err := s.ScanOnce(ctx); err != nil {
		t.Fatalf("scan 1: %v", err)
	}
	if activeCount(fr) != 2 {
		t.Fatalf("active after first scan = %d, want 2", activeCount(fr))
	}

	// Media root goes momentarily empty (mount glitch): remove every file.
	for _, name := range []string{"a.mkv", "b.mp4"} {
		if err := os.Remove(filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.ScanOnce(ctx); err != nil {
		t.Fatalf("scan 2: %v", err)
	}

	// The library must remain intact rather than being mass-hidden.
	if activeCount(fr) != 2 {
		t.Errorf("active after zero-file walk = %d, want 2 (deactivation skipped)", activeCount(fr))
	}
	if st := s.Status(); st.LastRun == nil || st.LastRun.Removed != 0 {
		t.Errorf("zero-file walk should remove nothing; last run = %+v", st.LastRun)
	}
}

// lastRun returns the most recent recorded job run.
func lastRun(t *testing.T, rec *fakeRecorder) model.JobRun {
	t.Helper()
	rec.mu.Lock()
	defer rec.mu.Unlock()
	if len(rec.runs) == 0 {
		t.Fatal("no job run recorded")
	}
	return rec.runs[len(rec.runs)-1]
}

// A per-file failure never aborts the pass, but the scan's row is a failure
// naming the file relative to the media root (HOLODEX-560).
func TestPerFileErrorRecordsFailedRun(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "a.mkv"), 100)
	writeFile(t, filepath.Join(dir, "sub", "bad.mp4"), 100)
	s := New(Config{MediaPath: dir, FollowSymlinks: true, MaxDepth: 64, MinAge: time.Minute, Workers: 2},
		slog.New(slog.NewTextHandler(io.Discard, nil)), newFakeRepo(), failingExtractor{})
	rec := &fakeRecorder{}
	s.SetJobRecorder(rec)

	if err := s.ScanOnce(context.Background()); err != nil {
		t.Fatalf("scan: %v", err)
	}
	run := lastRun(t, rec)
	if run.Status != model.JobStatusErr || run.Errors != 1 || run.Added != 1 {
		t.Fatalf("run = %+v, want error status, errors=1, the good file still added", run)
	}
	if want := "1 file failed: sub/bad.mp4: exiftool sub/bad.mp4: File is empty"; run.ErrorMessage != want {
		t.Errorf("message = %q, want %q", run.ErrorMessage, want)
	}
}

func TestPerFileErrorsCapNamedFiles(t *testing.T) {
	dir := t.TempDir()
	for i := range 5 {
		writeFile(t, filepath.Join(dir, fmt.Sprintf("bad%d.mp4", i)), 100)
	}
	s := New(Config{MediaPath: dir, FollowSymlinks: true, MaxDepth: 64, MinAge: time.Minute, Workers: 1},
		slog.New(slog.NewTextHandler(io.Discard, nil)), newFakeRepo(), failingExtractor{})
	rec := &fakeRecorder{}
	s.SetJobRecorder(rec)

	if err := s.ScanOnce(context.Background()); err != nil {
		t.Fatalf("scan: %v", err)
	}
	msg := lastRun(t, rec).ErrorMessage
	if !strings.HasPrefix(msg, "5 files failed: ") || !strings.HasSuffix(msg, "; +2 more") ||
		strings.Count(msg, "File is empty") != maxReportedFailures {
		t.Errorf("message = %q, want 5 counted, %d named, +2 more", msg, maxReportedFailures)
	}
}

// A media root that can't be resolved or read fails the pass with the OS reason,
// without the configured path (HOLODEX-560).
func TestUnreadableMediaRootRecordsError(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "unmounted")
	for _, follow := range []bool{true, false} {
		s := New(Config{MediaPath: missing, FollowSymlinks: follow, MaxDepth: 64, Workers: 1},
			slog.New(slog.NewTextHandler(io.Discard, nil)), newFakeRepo(), stubExtractor{})
		rec := &fakeRecorder{}
		s.SetJobRecorder(rec)

		if err := s.ScanOnce(context.Background()); err == nil {
			t.Errorf("follow=%v: scan of a missing root returned nil", follow)
		}
		run := lastRun(t, rec)
		if run.Status != model.JobStatusErr || !strings.Contains(run.ErrorMessage, "media root: ") ||
			strings.Contains(run.ErrorMessage, missing) {
			t.Errorf("follow=%v: run = %+v, want an error naming the media root without its path", follow, run)
		}
	}
}

// An empty walk over a library with active videos (an unmounted share) is a
// failed run; an empty walk over an empty library is not (HOLODEX-560).
func TestEmptyRootWithActiveVideosRecordsError(t *testing.T) {
	dir := t.TempDir()
	rec := &fakeRecorder{}
	s := newTestScanner(dir, newFakeRepo())
	s.SetJobRecorder(rec)
	ctx := context.Background()

	if err := s.ScanOnce(ctx); err != nil {
		t.Fatalf("scan of empty library: %v", err)
	}
	if run := lastRun(t, rec); run.Status != model.JobStatusOK {
		t.Errorf("empty library run = %+v, want success", run)
	}

	writeFile(t, filepath.Join(dir, "a.mkv"), 100)
	if err := s.ScanOnce(ctx); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := os.Remove(filepath.Join(dir, "a.mkv")); err != nil {
		t.Fatal(err)
	}
	if err := s.ScanOnce(ctx); err != nil {
		t.Fatalf("scan after emptying: %v", err)
	}
	if run := lastRun(t, rec); run.Status != model.JobStatusErr ||
		!strings.Contains(run.ErrorMessage, "while 1 video is active") {
		t.Errorf("empty-root run = %+v, want an error counting the active videos", run)
	}
}
