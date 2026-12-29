package repo_test

import (
	"context"
	"path/filepath"
	"testing"

	"holodex/internal/fieldsource"
	"holodex/internal/model"
	"holodex/internal/repo"
)

// HOLODEX-700: a poster in the file makes the file the decision, unless the owner chose
// again after asking for the write.
func TestDecideWrittenPoster(t *testing.T) {
	const url = "https://img.provider-1.example/poster.jpg"
	for _, tc := range []struct {
		name, now string // now: the decision when the write lands
		held      string // the upload slot's hash when the write lands
		w         repo.WrittenPoster
		want      string
	}{
		{"provider", "provider:provider-1", "", repo.WrittenPoster{Decided: "provider:provider-1", Value: url}, "file"},
		{"upload", "local:upload", "old", repo.WrittenPoster{Decided: "local:upload", Value: "local:upload#old"}, "file"},
		{"undecided", "", "", repo.WrittenPoster{Value: url}, "file"},
		{"chose another source", "local:upload", "old", repo.WrittenPoster{Decided: "provider:provider-1", Value: url}, "local:upload"},
		{"newer upload", "local:upload", "new", repo.WrittenPoster{Decided: "local:upload", Value: "local:upload#old"}, "local:upload"},
		{"cleared the choice", "", "", repo.WrittenPoster{Decided: "provider:provider-1", Value: url}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newRepo(t)
			ctx := context.Background()
			id, err := r.UpsertVideo(ctx, sampleVideo(filepath.Join(t.TempDir(), "v.mp4"), "A", nil, nil), nil)
			if err != nil {
				t.Fatal(err)
			}
			if tc.held != "" {
				if err := r.SetPosterSource(ctx, id, fieldsource.LocalUpload, tc.held, nil, false); err != nil {
					t.Fatal(err)
				}
			}
			if tc.now != "" {
				if err := r.SetDecision(ctx, model.EnrichEntityVideo, id, fieldsource.LocalField, tc.now, ""); err != nil {
					t.Fatal(err)
				}
			}
			if err := r.DecideWrittenPoster(ctx, id, tc.w); err != nil {
				t.Fatal(err)
			}
			if got, _ := r.PosterDecision(ctx, id); got != tc.want {
				t.Fatalf("decision = %q, want %q", got, tc.want)
			}
		})
	}
}
