package api_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"holodex/internal/api"
	"holodex/internal/cache"
	"holodex/internal/db"
	"holodex/internal/extract"
	"holodex/internal/mapping"
	"holodex/internal/model"
	"holodex/internal/repo"
)

// HOLODEX-663: a person or studio that reaches a video only through its filename
// (a mapping that reads a `filename:` source) is linked as soon as Extract runs, as
// writeback and rename already resolve it — the People grid and the file must agree.
func TestExtractMedia_RelinksPeopleAndStudios(t *testing.T) {
	dir := t.TempDir()
	database, err := db.Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })
	r := repo.New(database)
	ctx := context.Background()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))

	mpath := filepath.Join(dir, "metadata-mappings.yaml")
	yaml := "fields:\n" +
		"  - canonical: title\n    label: Title\n    sources: [file:Title]\n" +
		"  - canonical: actors\n    label: Actors\n    multi: true\n    sources: [file:Cast, filename:people]\n" +
		"  - canonical: studio\n    label: Studio\n    sources: [file:Studio, filename:studio]\n"
	if err := os.WriteFile(mpath, []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	mappings, err := mapping.NewStore(mpath)
	if err != nil {
		t.Fatal(err)
	}
	ppath := filepath.Join(dir, "metadata-patterns.yaml")
	if err := os.WriteFile(ppath, []byte("patterns:\n  - \"[{studio}] {title} ({people})\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	patterns, err := extract.NewPatternStore(ppath)
	if err != nil {
		t.Fatal(err)
	}

	h := api.NewHandlers(r, log, nil, filepath.Join(dir, "thumbnails"), nil, nil)
	h.SetMetadataFields(mappings, cache.Noop{})
	orch := &extract.Orchestrator{Videos: r, Mappings: mappings, Patterns: patterns, Store: r,
		Deps: extract.Deps{Resolver: r, ManualSource: r, Reviews: r, Log: log}}
	h.SetExtraction(orch, &extract.BatchRunner{Orchestrator: orch, Videos: r, Recorder: r, Log: log})
	srv := httptest.NewServer(api.Router(log, api.NewHealth(), h, nil))
	t.Cleanup(srv.Close)

	vid, err := r.UpsertVideo(ctx, &model.Video{FilePath: "/m/[Studio One] Big Movie (Person Two).mkv", FileSize: 1,
		Title: "Big Movie", Container: "MKV", FileMtime: time.Now().UTC().Truncate(time.Second)},
		[]model.ExtraMetadata{{SourceKey: "Cast", Value: "Person One"}})
	if err != nil {
		t.Fatal(err)
	}
	if err := h.RelinkVideoEntity(ctx, vid); err != nil { // the scan's link, before extraction
		t.Fatal(err)
	}

	if code, body := extractPOST(t, srv.URL+"/api/v1/media/"+itoa(vid)+"/extract", ""); code != http.StatusOK {
		t.Fatalf("extract: want 200, got %d: %v", code, body)
	}

	people, err := r.PeopleForVideos(ctx, []int64{vid})
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, p := range people[vid] {
		names = append(names, p.Name)
	}
	slices.Sort(names)
	if !slices.Equal(names, []string{"Person One", "Person Two"}) {
		t.Errorf("linked people = %v, want [Person One Person Two] — the filename's person is missing", names)
	}
	studios, err := r.StudiosForVideos(ctx, []int64{vid})
	if err != nil {
		t.Fatal(err)
	}
	if len(studios[vid]) != 1 || studios[vid][0].Name != "Studio One" {
		t.Errorf("linked studios = %v, want [Studio One] — the filename's studio is missing", studios[vid])
	}
}
