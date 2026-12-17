//go:build integration

// Integration test for a multi-line overview's writeback round trip (HOLODEX-668)
// against the real ffmpeg + exiftool binaries (and mkvpropedit when present). Run with:
//
//	go test -tags integration ./internal/writeback/
//
// A long-text value keeps its line breaks (metadata-curation spec F30.6d): the
// write hands them to the tool as one argument, and the read the undo snapshot
// takes returns them unchanged.
package writeback_test

import (
	"context"
	"testing"

	"holodex/internal/writeback"
)

func TestOverviewRoundTrip_KeepsLineBreaks(t *testing.T) {
	requireTools(t)
	want := "First paragraph.\n\nSecond paragraph.\nThird line."
	for _, tc := range []struct{ container, ext string }{
		{"Matroska", "mkv"},
		{"MP4", "mp4"},
	} {
		t.Run(tc.container, func(t *testing.T) {
			path := seedTaggedClip(t, tc.ext)
			tag, ok := writeback.TagForField("overview", tc.container)
			if !ok {
				t.Fatalf("no overview write target for %s", tc.container)
			}
			if err := writeback.Write(context.Background(), path, tag, []string{want}); err != nil {
				t.Fatalf("write %s: %v", tag, err)
			}
			got, err := writeback.ReadCurrentValues(context.Background(), path,
				[]writeback.Mapped{{Field: "overview", TagName: tag}})
			if err != nil {
				t.Fatalf("read back: %v", err)
			}
			if got["overview"] != want {
				t.Errorf("read back %q, want %q", got["overview"], want)
			}
		})
	}
}
