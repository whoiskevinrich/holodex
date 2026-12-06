package writeback

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"holodex/internal/workname"
)

// N25 (spec R2.1b): a name over the limit is refused before any working file is made.
func TestWriteBatchRefusesTooLongName(t *testing.T) {
	for _, ext := range []string{".mp4", ".mkv"} {
		dir := t.TempDir()
		path := filepath.Join(dir, strings.Repeat("a", workname.MaxName+1-len(ext))+ext)
		if err := os.WriteFile(path, []byte("not a real video"), 0o600); err != nil {
			t.Fatal(err)
		}
		err := WriteBatch(context.Background(), path, []FieldWrite{{TagName: "Title", Values: []string{"x"}}})
		if !errors.Is(err, ErrNameTooLong) {
			t.Errorf("%s: err = %v, want ErrNameTooLong", ext, err)
		}
		if strings.Contains(err.Error(), dir) {
			t.Errorf("%s: message names a path: %v", ext, err)
		}
		entries, _ := os.ReadDir(dir)
		if len(entries) != 1 {
			t.Errorf("%s: %d entries beside the file, want only the file", ext, len(entries))
		}
	}
}

// N25: a name exactly at the limit still writes, so the limit is not one byte short.
func TestWriteBatchWritesNameAtLimit(t *testing.T) {
	for _, tool := range []string{"ffmpeg", "exiftool"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s not installed", tool)
		}
	}
	path := filepath.Join(t.TempDir(), strings.Repeat("a", workname.MaxName-len(".mp4"))+".mp4")
	if out, err := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "color=c=black:s=16x16:d=0.1",
		"-c:v", "mpeg4", "-f", "mp4", "-y", path).CombinedOutput(); err != nil {
		t.Fatalf("ffmpeg: %v %s", err, out)
	}
	if err := WriteBatch(context.Background(), path, []FieldWrite{{TagName: "Title", Values: []string{"x"}}}); err != nil {
		t.Fatalf("WriteBatch at %d bytes: %v", workname.MaxName, err)
	}
}
