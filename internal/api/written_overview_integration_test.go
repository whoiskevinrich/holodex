//go:build integration

package api_test

import (
	"context"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"holodex/internal/api"
	"holodex/internal/cache"
	"holodex/internal/db"
	"holodex/internal/mapping"
	"holodex/internal/metadata"
	"holodex/internal/model"
	"holodex/internal/refresh"
	"holodex/internal/repo"
	"holodex/internal/scanner"
	"holodex/internal/writeback"
	"holodex/internal/writequeue"
)

// HOLODEX-705, with real media tools: a provider's multi-line overview is written, read back
// through the scan path, and the file becomes the decision.
func TestWrittenOverview_RealFile(t *testing.T) {
	const text = "First paragraph.\n\nSecond paragraph; it's \"quoted\".\nThird line."
	for _, tc := range []struct {
		container, name string
		tools           []string
	}{
		{"MP4", "clip.mp4", []string{"ffmpeg", "exiftool"}},
		{"Matroska", "clip.mkv", []string{"ffmpeg", "exiftool", "mkvpropedit", "mkvextract", "mkvmerge"}},
	} {
		t.Run(tc.container, func(t *testing.T) {
			for _, tool := range tc.tools {
				if _, err := exec.LookPath(tool); err != nil {
					t.Skipf("%s not on PATH", tool)
				}
			}
			dir := t.TempDir()
			clip := filepath.Join(dir, tc.name)
			if out, err := exec.Command("ffmpeg", "-y", "-loglevel", "error", "-f", "lavfi", "-i",
				"testsrc=duration=1:size=64x64:rate=5", "-pix_fmt", "yuv420p", clip).CombinedOutput(); err != nil {
				t.Fatalf("ffmpeg: %v: %s", err, out)
			}
			database, err := db.Open(filepath.Join(dir, "test.db"))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { database.Close() })
			mpath := filepath.Join(dir, "metadata-mappings.yaml")
			if err := os.WriteFile(mpath, []byte(overviewMapping), 0o644); err != nil {
				t.Fatal(err)
			}
			store, err := mapping.NewStore(mpath)
			if err != nil {
				t.Fatal(err)
			}

			ctx, cancel := context.WithCancel(context.Background())
			t.Cleanup(cancel)
			r := repo.New(database)
			log := slog.New(slog.NewTextHandler(io.Discard, nil))
			h := api.NewHandlers(r, log, nil, dir, nil, nil)
			h.SetMetadataFields(store, cache.Noop{})
			svc := refresh.NewService(scanner.New(scanner.Config{MediaPath: dir}, log, r, metadata.NewExtractor()), r, nil, log)
			id, err := r.UpsertVideo(ctx, &model.Video{FilePath: clip, FileSize: 1, Title: "t", Container: tc.container,
				FileMtime: time.Now().UTC().Truncate(time.Second)}, nil)
			if err != nil {
				t.Fatal(err)
			}
			if err := r.SetDecision(ctx, model.EnrichEntityVideo, id, repo.OverviewField, "provider:provider-1", ""); err != nil {
				t.Fatal(err)
			}

			q := writequeue.New(r, writeback.WriteBatch, log, 1, "")
			q.SetPostWrite(func(ctx context.Context, id int64, _ string, _ *repo.WrittenPoster) {
				if err := svc.ReExtract(ctx, id); err != nil {
					t.Errorf("read back: %v", err)
				}
			})
			q.SetOverviewWritten(h.OverviewWritten)
			if _, err := q.Enqueue(ctx, id, []writequeue.JobField{{Field: repo.OverviewField, Values: []string{text},
				Source: "provider-1:overview", Decided: "provider:provider-1"}}); err != nil {
				t.Fatal(err)
			}
			q.Start(ctx)
			waitQueueDrained(t, r)
			if got, _ := r.VideoDecision(ctx, id, repo.OverviewField); got != "file" {
				_, extra, _ := r.GetVideo(ctx, id)
				t.Fatalf("decision = %q, want file; file layer %+v", got, extra)
			}
		})
	}
}
