//go:build integration

// Integration test for writing and clearing a collection (HOLODEX-660) against the
// real binaries — the proof collection needs before it joins the clearable
// allowlist, as part_clear_integration_test.go was for part. Run with
// `make test-image`, or locally with
//
//	go test -tags integration ./internal/writeback/ -run CollectionClear
//
// Collection writes Matroska/WebM ALBUM and the MP4 iTunes `©alb` atom; both read
// back as Album. Clearing deletes the write target plus the live mapping's file
// sources, which must remove the value and leave every other tag alone.
package writeback

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The example mapping reads collection from Album and Collection; a name with no
// writable tag on a container must not fail the batch.
var collectionClearSources = []string{"Album", "Collection"}

func TestCollectionClear_RealFiles(t *testing.T) {
	requireStudioClearTools(t)
	backends := []struct {
		name, container, ext string
		write                func(context.Context, string, []FieldWrite) error
		needs                []string
	}{
		{"MP4/exiftool", "MP4", "mp4", WriteBatch, nil},
		{"Matroska/mkvpropedit", "Matroska", "mkv", writeMKVWithMkvpropedit, []string{"mkvpropedit", "mkvextract", "mkvmerge"}},
		{"Matroska/ffmpeg", "Matroska", "mkv", writeMKVWithFFmpeg, nil},
	}
	for _, b := range backends {
		t.Run(b.name, func(t *testing.T) {
			for _, tool := range b.needs {
				if _, err := exec.LookPath(tool); err != nil {
					t.Skipf("%s not on PATH", tool)
				}
			}
			path := seedCollectionClip(t, b.ext, b.container, b.write)
			names, rejected := ClearTagNames(b.container, "collection", collectionClearSources)
			if len(names) == 0 {
				t.Fatalf("clear names on %s = %v, rejected %v", b.container, names, rejected)
			}
			batch := make([]FieldWrite, len(names))
			for i, n := range names {
				batch[i] = FieldWrite{TagName: n, Delete: true}
			}
			if err := b.write(context.Background(), path, batch); err != nil {
				t.Fatalf("clear %v: %v", names, err)
			}
			if v := exifValue(t, path, "Album"); v != "" {
				t.Errorf("Album still on file after clearing %v (rejected %v): %q", names, rejected, v)
			}
			if v := exifValue(t, path, "Title"); v != "Keep Me" {
				t.Errorf("Title = %q after clear, want it untouched", v)
			}
			out, _ := exec.Command("exiftool", "-a", "-G1", "-s", path).Output()
			for _, bad := range []string{": none", ": —", `: ""`} {
				if strings.Contains(string(out), bad) {
					t.Errorf("a placeholder %q reached the file:\n%s", bad, out)
				}
			}
		})
	}
}

// seedCollectionClip makes a 1 s clip titled "Keep Me" carrying a collection,
// written through the backend under test, and checks it reads back as Album — the
// write half of the proof.
func seedCollectionClip(t *testing.T, ext, container string, write func(context.Context, string, []FieldWrite) error) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "clip."+ext)
	gen := exec.Command("ffmpeg", "-y", "-loglevel", "error", "-f", "lavfi",
		"-i", "testsrc=duration=1:size=64x64:rate=5", "-metadata", "title=Keep Me", path)
	if out, err := gen.CombinedOutput(); err != nil {
		t.Skipf("could not synthesize clip: %v: %s", err, out)
	}
	tag, ok := TagForField("collection", container)
	if !ok {
		t.Fatalf("no collection write target for %s", container)
	}
	if err := write(context.Background(), path, []FieldWrite{{TagName: tag, Values: []string{"Night Shift"}}}); err != nil {
		t.Fatalf("seed %s: %v", tag, err)
	}
	if v := exifValue(t, path, "Album"); v != "Night Shift" {
		t.Fatalf("seed: Album = %q after writing %s, want Night Shift", v, tag)
	}
	return path
}
