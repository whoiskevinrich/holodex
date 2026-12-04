//go:build integration

// Integration test for the cast set row round trip (F72 P0-9, HOLODEX-650) against the
// real ffmpeg + exiftool binaries. Run with:
//
//	go test -tags integration ./internal/writeback/
//
// The file cast is read from metadata.CastTagKey whatever the owner's mapping reads, so a
// cast written to the container's actors target must come back under that key, and an
// emptied cast must leave no cast tag behind.
package writeback_test

import (
	"context"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"holodex/internal/metadata"
	"holodex/internal/writeback"
)

func TestCastRoundTrip_WriteThenClear(t *testing.T) {
	requireTools(t)
	want := []string{"Person One", "Person Three"}
	for _, tc := range []struct{ container, ext string }{
		{"Matroska", "mkv"},
		{"MP4", "mp4"},
	} {
		t.Run(tc.container, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "clip."+tc.ext)
			// Seed a prior cast, so the write is proven to replace it.
			gen := exec.Command("ffmpeg", "-y", "-f", "lavfi",
				"-i", "testsrc=duration=1:size=64x64:rate=5",
				"-metadata", "artist=Person One, Person Two", "-loglevel", "error", path)
			if out, err := gen.CombinedOutput(); err != nil {
				t.Skipf("could not synthesize clip: %v: %s", err, out)
			}
			ctx := context.Background()
			if got := fileCast(t, path); !slices.Equal(got, []string{"Person One", "Person Two"}) {
				t.Fatalf("seeded cast reads back as %q", got)
			}

			tag, ok := writeback.TagForField("actors", tc.container)
			if !ok {
				t.Fatalf("no actors write target for %s", tc.container)
			}
			if err := writeback.WriteBatch(ctx, path, []writeback.FieldWrite{{TagName: tag, Values: want}}); err != nil {
				t.Fatalf("write %s=%q: %v", tag, want, err)
			}
			if got := fileCast(t, path); !slices.Equal(got, want) {
				t.Errorf("after write, file cast = %q, want %q", got, want)
			}

			if err := writeback.WriteBatch(ctx, path, []writeback.FieldWrite{{TagName: tag, Delete: true}}); err != nil {
				t.Fatalf("delete %s: %v", tag, err)
			}
			if got := fileCast(t, path); len(got) != 0 {
				t.Errorf("after clear, file cast = %q, want none", got)
			}
		})
	}
}

func fileCast(t *testing.T, path string) []string {
	t.Helper()
	ex, err := metadata.NewExtractor().Extract(context.Background(), path)
	if err != nil {
		t.Fatalf("extract: %v", err)
	}
	return metadata.CastFromExtra(ex.Extra)
}
