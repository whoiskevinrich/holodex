//go:build integration

package writequeue_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"holodex/internal/fieldsource"
	"holodex/internal/model"
	"holodex/internal/repo"
	"holodex/internal/thumbnail"
	"holodex/internal/writeback"
	"holodex/internal/writequeue"
)

// HOLODEX-700, with real media tools: writing an upload into a file embeds it, then makes the
// file the poster decision. MP4 is written by exiftool, MKV by mkvpropedit.
func TestWrittenPosterBecomesTheFileChoice(t *testing.T) {
	t.Run("MP4", func(t *testing.T) {
		writtenPosterBecomesTheFileChoice(t, "MP4", "clip.mp4", "ffmpeg", "exiftool")
	})
	t.Run("Matroska", func(t *testing.T) {
		writtenPosterBecomesTheFileChoice(t, "Matroska", "clip.mkv", "ffmpeg", "exiftool", "mkvpropedit", "mkvextract", "mkvmerge")
	})
}

func writtenPosterBecomesTheFileChoice(t *testing.T, container, name string, tools ...string) {
	for _, tool := range tools {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s not on PATH", tool)
		}
	}
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		if out, err := exec.Command("ffmpeg", append([]string{"-y", "-loglevel", "error"}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("ffmpeg: %v: %s", err, out)
		}
	}
	cover, clip := filepath.Join(dir, "cover.jpg"), filepath.Join(dir, name)
	run("-f", "lavfi", "-i", "color=c=red:size=32x48", "-frames:v", "1", cover)
	run("-f", "lavfi", "-i", "testsrc=duration=1:size=64x64:rate=5", "-pix_fmt", "yuv420p", clip)
	art, err := os.ReadFile(cover)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	r := newRepo(t)
	id, err := r.UpsertVideo(ctx, &model.Video{FilePath: clip, FileSize: 1, Title: "t", Container: container,
		FileMtime: time.Now().UTC().Truncate(time.Second)}, nil)
	if err != nil {
		t.Fatal(err)
	}
	thumbDir := filepath.Join(dir, "thumbs")
	m := thumbnail.New(thumbnail.Config{Enabled: true, Width: 400, PosterWidth: 1200, Dir: thumbDir}, testLogger(), r)
	if err := m.SetOwnerImage(ctx, id, fieldsource.LocalUpload, art, nil); err != nil {
		t.Fatal(err)
	}
	writeback.SetLocalPosterDir(thumbDir)
	t.Cleanup(func() { writeback.SetLocalPosterDir("") })

	q := writequeue.New(r, writeback.WriteBatch, testLogger(), 1, "")
	q.SetPostWrite(func(ctx context.Context, id int64, path string, poster *repo.WrittenPoster) {
		if err := m.ReadBackCover(ctx, id, path, poster); err != nil {
			t.Errorf("read back: %v", err)
		}
	})
	if _, err := q.Enqueue(ctx, id, []writequeue.JobField{{
		Field:   fieldsource.LocalField,
		Values:  []string{fieldsource.LocalToken(fieldsource.LocalUpload, thumbnail.ContentHash(art))},
		Source:  "local:upload:poster_url",
		Decided: "local:upload",
	}}); err != nil {
		t.Fatal(err)
	}
	q.Start(ctx)
	for deadline := time.Now().Add(30 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		if n, _ := r.PendingWritebackCount(ctx); n == 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the write did not finish")
		}
	}

	if d, _ := r.PosterDecision(ctx, id); d != fieldsource.File {
		t.Fatalf("decision = %q, want file", d)
	}
	got, err := os.ReadFile(thumbnail.SlotPath(thumbDir, id, thumbnail.SlotFile))
	if err != nil || thumbnail.ContentHash(got) != thumbnail.ContentHash(art) {
		t.Fatalf("file slot does not hold the written upload (err %v)", err)
	}
}
