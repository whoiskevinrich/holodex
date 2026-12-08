//go:build integration

// Integration test for clearing a part (HOLODEX-659) against the real binaries —
// the proof part needs before it joins the clearable allowlist, as
// edition_clear_integration_test.go was for edition. Run with `make test-image`,
// or locally with
//
//	go test -tags integration ./internal/writeback/ -run PartClear
//
// Part writes Matroska/WebM PART_NUMBER (read back as PartNumber) and the MP4
// iTunes `disk` atom (read back as DiskNumber). Clearing deletes the write target
// plus the live mapping's file sources, which must remove the part from either
// place and leave every other tag alone.
package writeback

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var partClearSources = []string{"PartNumber", "DiskNumber"}

func TestPartClear_RealFiles(t *testing.T) {
	requireStudioClearTools(t)
	backends := []struct {
		name, container, ext, readKey string
		write                         func(context.Context, string, []FieldWrite) error
		needs                         []string
	}{
		{"MP4/exiftool", "MP4", "mp4", "DiskNumber", WriteBatch, nil},
		{"Matroska/mkvpropedit", "Matroska", "mkv", "PartNumber", writeMKVWithMkvpropedit, []string{"mkvpropedit", "mkvextract", "mkvmerge"}},
		{"Matroska/ffmpeg", "Matroska", "mkv", "PartNumber", writeMKVWithFFmpeg, nil},
	}
	for _, b := range backends {
		t.Run(b.name, func(t *testing.T) {
			for _, tool := range b.needs {
				if _, err := exec.LookPath(tool); err != nil {
					t.Skipf("%s not on PATH", tool)
				}
			}
			path := seedPartClip(t, b.ext, b.container, b.readKey)
			names, rejected := ClearTagNames(b.container, "part", partClearSources)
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
			if v := exifValue(t, path, b.readKey); v != "" {
				t.Errorf("%s still on file after clearing %v (rejected %v): %q", b.readKey, names, rejected, v)
			}
			if v := exifValue(t, path, "Title"); v != "Keep Me" {
				t.Errorf("Title = %q after clear, want it untouched", v)
			}
			out, _ := exec.Command("exiftool", "-a", "-G1", "-s", path).Output()
			for _, bad := range []string{": none", ": —", `: ""`, ": 0 of 0"} {
				if strings.Contains(string(out), bad) {
					t.Errorf("a placeholder %q reached the file:\n%s", bad, out)
				}
			}
		})
	}
}

// seedPartClip makes a 1 s clip titled "Keep Me" carrying part 2, written through
// the part writeback itself, so the file holds exactly the tag a Holodex-written
// part leaves behind.
func seedPartClip(t *testing.T, ext, container, readKey string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "clip."+ext)
	gen := exec.Command("ffmpeg", "-y", "-loglevel", "error", "-f", "lavfi",
		"-i", "testsrc=duration=1:size=64x64:rate=5", "-metadata", "title=Keep Me", path)
	if out, err := gen.CombinedOutput(); err != nil {
		t.Skipf("could not synthesize clip: %v: %s", err, out)
	}
	tag, ok := TagForField("part", container)
	if !ok {
		t.Fatalf("no part write target for %s", container)
	}
	if err := Write(context.Background(), path, tag, []string{"2"}); err != nil {
		t.Fatalf("seed %s=2: %v", tag, err)
	}
	if exifValue(t, path, readKey) == "" {
		t.Fatalf("seed: %s not on file after writing %s", readKey, tag)
	}
	return path
}
