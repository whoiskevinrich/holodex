package scanner

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"holodex/internal/model"
)

// TestUnreadableSubdirKeepsItsVideos covers F95 P0-3 (testing-strategy §48.4 S3): a folder
// below the root that the walk can't read keeps its videos active and starts no clock,
// a sibling whose name only shares the prefix is still reconciled, and the pass records
// an error. The read failure is injected, so the rule holds on every OS.
func TestUnreadableSubdirKeepsItsVideos(t *testing.T) {
	root := t.TempDir()
	blocked := filepath.Join(root, "show")
	sibling := filepath.Join(root, "showcase")
	writeFile(t, filepath.Join(blocked, "a.mkv"), 100)
	writeFile(t, filepath.Join(sibling, "b.mkv"), 200)
	writeFile(t, filepath.Join(root, "c.mkv"), 300) // keeps the walk non-empty, so deactivation runs

	fr := newFakeRepo()
	s := New(Config{MediaPath: root, FollowSymlinks: true, MaxDepth: 64, Workers: 1},
		slog.New(slog.NewTextHandler(io.Discard, nil)), fr, stubExtractor{})
	rec := &fakeRecorder{}
	s.SetJobRecorder(rec)
	ctx := context.Background()
	if err := s.ScanOnce(ctx); err != nil {
		t.Fatalf("scan 1: %v", err)
	}
	if activeCount(fr) != 3 {
		t.Fatalf("active after scan 1 = %d, want 3", activeCount(fr))
	}

	// The sibling's file is really gone; the blocked folder only can't be read.
	if err := os.Remove(filepath.Join(sibling, "b.mkv")); err != nil {
		t.Fatal(err)
	}
	canonBlocked, _ := filepath.EvalSymlinks(blocked)
	readDir = func(dir string) ([]os.DirEntry, error) {
		if c, _ := filepath.EvalSymlinks(dir); c == canonBlocked {
			return nil, os.ErrPermission
		}
		return os.ReadDir(dir)
	}
	t.Cleanup(func() { readDir = os.ReadDir })

	if err := s.ScanOnce(ctx); err != nil {
		t.Fatalf("scan 2: %v", err)
	}
	if !fr.isActive(t, filepath.Join(blocked, "a.mkv")) {
		t.Errorf("video in an unreadable folder was made missing")
	}
	if fr.isActive(t, filepath.Join(sibling, "b.mkv")) {
		t.Errorf("deleted file in a prefix-sharing sibling folder stayed active")
	}
	run := lastRun(t, rec)
	if run.Status != model.JobStatusErr || !strings.Contains(run.ErrorMessage, "1 folder couldn't be read") {
		t.Errorf("run = %+v, want an error naming the unreadable folder count", run)
	}
}

// TestUnreadableRootStillFailsThePass: at depth 0 a read error is the existing root
// failure, never a spare (§48.4 S3, second half).
func TestUnreadableRootStillFailsThePass(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "a.mkv"), 100)
	readDir = func(string) ([]os.DirEntry, error) { return nil, os.ErrPermission }
	t.Cleanup(func() { readDir = os.ReadDir })

	s := newTestScanner(root, newFakeRepo())
	if err := s.ScanOnce(context.Background()); err == nil || !errors.Is(err, os.ErrPermission) && !strings.Contains(err.Error(), "media root") {
		t.Errorf("scan of an unreadable root = %v, want the root failure", err)
	}
}

func (f *fakeRepo) isActive(t *testing.T, path string) bool {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	canon, err := filepath.EvalSymlinks(filepath.Dir(path))
	if err == nil {
		path = filepath.Join(canon, filepath.Base(path))
	}
	st, ok := f.byPath[path]
	if !ok {
		t.Fatalf("no row for %s", path)
	}
	return f.active[st.ID]
}

// TestUnresolvedPrefixesAreCanonical: a subdirectory that can't be resolved is spared by
// its canonical path (the resolved parent plus its name), never the walk's own path.
func TestUnresolvedPrefixesAreCanonical(t *testing.T) {
	root := t.TempDir()
	canonRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	s := newTestScanner(root, newFakeRepo())
	got := s.unresolvedPrefixes(filepath.Join(root, "show"))
	want := filepath.Join(canonRoot, "show") + string(filepath.Separator)
	if len(got) == 0 || got[0] != want {
		t.Errorf("prefixes = %v, want first %q", got, want)
	}
}
