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
	"holodex/internal/mapping"
	"holodex/internal/model"
	"holodex/internal/repo"
)

// HOLODEX-662: a person or studio that reaches a video only through a provider key the
// owner attached to Actors / Studio (a field claim) is linked, as writeback and rename
// already resolve it — the People grid and the file must agree.
func TestRelinkVideoEntity_HonorsFieldClaims(t *testing.T) {
	dir := t.TempDir()
	database, err := db.Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })
	r := repo.New(database)
	ctx := context.Background()

	mpath := filepath.Join(dir, "metadata-mappings.yaml")
	yaml := "fields:\n" +
		"  - canonical: actors\n    label: Actors\n    multi: true\n    sources: [file:Cast]\n" +
		"  - canonical: studio\n    label: Studio\n    sources: [file:Studio]\n"
	if err := os.WriteFile(mpath, []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	store, err := mapping.NewStore(mpath)
	if err != nil {
		t.Fatal(err)
	}
	h := api.NewHandlers(r, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, filepath.Join(dir, "thumbnails"), nil, nil)
	h.SetMetadataFields(store, cache.Noop{})

	vid, err := r.UpsertVideo(ctx, &model.Video{FilePath: "/m/a.mp4", FileSize: 1, Title: "A", Container: "MP4",
		FileMtime: time.Now().UTC().Truncate(time.Second)}, []model.ExtraMetadata{{SourceKey: "Cast", Value: "Person One"}})
	if err != nil {
		t.Fatal(err)
	}
	if err := r.UpsertEnrichment(ctx, model.EnrichEntityVideo, vid, "provider-1", "ext-1", map[string][]string{
		"credited": {"Person Two"}, "label": {"Studio One"},
	}); err != nil {
		t.Fatal(err)
	}
	if err := r.SetClaim(ctx, model.EnrichEntityVideo, "provider-1", "credited", "actors"); err != nil {
		t.Fatal(err)
	}
	if err := r.SetClaim(ctx, model.EnrichEntityVideo, "provider-1", "label", "studio"); err != nil {
		t.Fatal(err)
	}

	if err := h.RelinkVideoEntity(ctx, vid); err != nil {
		t.Fatal(err)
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
		t.Errorf("linked people = %v, want [Person One Person Two] — the claimed key's person is missing", names)
	}

	linked, err := r.StudiosForVideos(ctx, []int64{vid})
	if err != nil {
		t.Fatal(err)
	}
	var studios []string
	for _, s := range linked[vid] {
		studios = append(studios, s.Name)
	}
	if !slices.Equal(studios, []string{"Studio One"}) {
		t.Errorf("linked studios = %v, want [Studio One] — the claimed key's studio is missing", studios)
	}

	// Picking the claimed provider's studio as the source relinks through the decision
	// fast path, which must resolve the same claimed field and keep the link.
	srv := httptest.NewServer(api.Router(slog.New(slog.NewTextHandler(io.Discard, nil)), api.NewHealth(), h, nil))
	t.Cleanup(srv.Close)
	decision := srv.URL + "/api/v1/media/" + itoa(vid) + "/fields/studio/decision"
	if code := sendDecision(t, http.MethodPut, decision, "", map[string]string{"source": "provider:provider-1"}); code != http.StatusNoContent {
		t.Fatalf("studio decision: want 204, got %d", code)
	}
	linked, err = r.StudiosForVideos(ctx, []int64{vid})
	if err != nil {
		t.Fatal(err)
	}
	if len(linked[vid]) != 1 || linked[vid][0].Name != "Studio One" {
		t.Errorf("linked studios after the decision = %v, want [Studio One]", linked[vid])
	}
}
