package thumbnail

import (
	"context"
	"os"
	"testing"

	"holodex/internal/fieldsource"
	"holodex/internal/repo"
)

// HOLODEX-700: the file becomes the poster decision only once a poster was written and its
// art was read back, and the page then shows the file's art.
func TestReadBackCover(t *testing.T) {
	upload := &repo.WrittenPoster{Decided: "local:upload"}
	for _, tc := range []struct {
		name     string
		written  *repo.WrittenPoster
		art      bool
		decision string
		served   string
	}{
		{"poster written", upload, true, fieldsource.File, "COVER"},
		{"no art read back", upload, false, "local:upload", "UPLOAD"},
		{"no poster in the write", nil, true, "local:upload", "UPLOAD"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			fr := newFakeRepo()
			m := testManager(t, fr)
			m.art = func(_ context.Context, _, _, dst string) (bool, error) {
				if !tc.art {
					return false, nil
				}
				return true, os.WriteFile(dst, []byte("COVER"), 0o644)
			}
			if err := m.SetOwnerImage(ctx, 9, fieldsource.LocalUpload, []byte("UPLOAD"), nil); err != nil {
				t.Fatal(err)
			}
			if err := m.ReadBackCover(ctx, 9, "/m/art.mkv", tc.written); err != nil {
				t.Fatal(err)
			}
			if d, _ := fr.PosterDecision(ctx, 9); d != tc.decision {
				t.Fatalf("decision = %q, want %q", d, tc.decision)
			}
			if got := readString(t, m.posterPath(9)); got != tc.served {
				t.Fatalf("served poster = %q, want %q", got, tc.served)
			}
		})
	}
}
