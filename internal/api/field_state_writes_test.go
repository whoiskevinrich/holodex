package api_test

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"holodex/internal/api"
	"holodex/internal/cache"
	"holodex/internal/db"
	"holodex/internal/enrich"
	"holodex/internal/mapping"
	"holodex/internal/model"
	"holodex/internal/repo"
	"holodex/internal/thumbnail"
)

// newWritePathEnv is newFSEnv with every writer §44 R2 drives wired as production wires it: a
// (generation-disabled) thumbnail pipeline for poster uploads, person and studio image
// storage, and an enrichment service whose one declared provider is "fake".
func newWritePathEnv(t *testing.T) *rvEnv {
	t.Helper()
	dir := t.TempDir()
	database, err := db.Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	r := repo.New(database)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	thumbDir := filepath.Join(dir, "thumbnails")
	if err := os.MkdirAll(thumbDir, 0o755); err != nil {
		t.Fatal(err)
	}
	h := api.NewHandlers(r, log, thumbnail.New(thumbnail.Config{Dir: thumbDir}, log, r), thumbDir, nil, nil)
	h.SetAuth(api.NewAuth("s3cret"), false)
	h.SetPersonImages(filepath.Join(dir, "person-images"), 10<<20, 2000)
	h.SetStudioImages(filepath.Join(dir, "studio-images"), 5<<20, 1000)
	mpath := filepath.Join(dir, "metadata-mappings.yaml")
	if err := os.WriteFile(mpath, []byte(fsMappings), 0o644); err != nil {
		t.Fatal(err)
	}
	store, err := mapping.NewStore(mpath)
	if err != nil {
		t.Fatalf("load mappings: %v", err)
	}
	h.SetMetadataFields(store, cache.Noop{})
	sp := filepath.Join(dir, "metadata-sources.yaml")
	if err := os.WriteFile(sp, []byte("sources:\n  - name: fake\n    base_url: http://fake:9100\n    entity_types: [video, person, studio]\n    enabled: true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sources, err := enrich.NewStore(sp, log)
	if err != nil {
		t.Fatal(err)
	}
	h.SetEnrichment(enrich.NewServiceWithClient(sources, r, log, func(enrich.Source) enrich.ProviderClient { return enrich.NewFake("fake") }))
	r.SetDeclaredProviders(sources.Current().Names())
	srv := httptest.NewServer(api.Router(log, api.NewHealth(), h, nil))
	t.Cleanup(srv.Close)
	return &rvEnv{srv: srv, h: h, repo: r, db: database, store: store, mpath: mpath}
}

// §44 R2, P0-5: every write path that moves a has:, linked or enriched answer shows in the very
// next read, with no explicit drain. It extends §40's TestStaleReadAfterEachWrite to the
// poster, the images and the providers. The ffmpeg half of a cover extract and of a regenerate
// can't run here, so those rows make the repo and slot writes the pipeline makes, which are
// what has to dirty the video.
func TestFieldStateFreshAfterEachWrite(t *testing.T) {
	e := newWritePathEnv(t)
	n := &namedEnv{rvEnv: e}
	ctx := context.Background()
	base := e.srv.URL + "/api/v1"
	v := e.video(t, "/m/v.mkv", tag("Year", "2001"), tag("Cast", "Gil Tan"))
	other := e.video(t, "/m/o.mkv")
	if err := e.repo.UpsertEnrichment(ctx, "video", other, "fake", "x", map[string][]string{"title": {"Other"}}); err != nil {
		t.Fatal(err)
	}
	var person, studio int64
	if err := e.db.QueryRow(`INSERT INTO people (name) VALUES ('Ann Lee') RETURNING id`).Scan(&person); err != nil {
		t.Fatal(err)
	}
	if err := e.db.QueryRow(`INSERT INTO studios (name) VALUES ('Acme') RETURNING id`).Scan(&studio); err != nil {
		t.Fatal(err)
	}
	// Credited on the other video: clearing v's provider re-links v's people and studios.
	if _, err := e.db.Exec(`INSERT INTO video_people (video_id, person_id, role) VALUES (?, ?, 'actor')`, other, person); err != nil {
		t.Fatal(err)
	}
	if _, err := e.db.Exec(`INSERT INTO video_studios (video_id, studio_id) VALUES (?, ?)`, other, studio); err != nil {
		t.Fatal(err)
	}
	if err := e.repo.UpsertEnrichment(ctx, model.EnrichEntityPerson, person, "fake", "p1", map[string][]string{"bio": {"An actor."}}); err != nil {
		t.Fatal(err)
	}
	// Already embedded with no art in the slot: the cover row below then sets the state to
	// the value it already has, as a re-extract into an embedded video does.
	if err := e.repo.SetThumbnailState(ctx, v, model.ThumbnailEmbedded); err != nil {
		t.Fatal(err)
	}
	e.want(t, `-has:poster`, v, other) // the first read drains everything
	coverSlot := thumbnail.SlotPath(filepath.Join(filepath.Dir(e.mpath), "thumbnails"), v, thumbnail.SlotFile)

	ok := func(what string, code int, body map[string]any) error {
		if code/100 != 2 {
			return fmt.Errorf("%s: %d %v", what, code, body)
		}
		return nil
	}
	enrichedOrder := func() []int64 {
		t.Helper()
		code, body := getJSONTok(t, base+"/media/ids?sort=enriched_desc", "s3cret")
		if code != http.StatusOK {
			t.Fatalf("enriched sort: %d %v", code, body)
		}
		return numIDs(body["ids"])
	}
	personEnriched := func() any {
		t.Helper()
		_, body := getJSONTok(t, base+"/people", "s3cret")
		return body["items"].([]any)[0].(map[string]any)["enriched"]
	}
	var headshot int64

	steps := []struct {
		name  string
		write func() error
		read  func()
	}{
		{"a file cover arrives on a rescan", func() error {
			if err := os.MkdirAll(filepath.Dir(coverSlot), 0o755); err != nil {
				return err
			}
			if err := os.WriteFile(coverSlot, []byte("jpeg-cover"), 0o644); err != nil {
				return err
			}
			return e.repo.SetThumbnailState(ctx, v, model.ThumbnailEmbedded)
		}, func() { e.want(t, `has:poster`, v) }},
		{"a regenerate after the cover left the file", func() error {
			if err := os.Remove(coverSlot); err != nil {
				return err
			}
			return e.repo.ResetThumbnailState(ctx, v)
		}, func() { e.want(t, `has:poster`) }},
		{"upload a poster", func() error {
			code, body := uploadImageForm(t, base+"/media/"+itoa(v)+"/poster", "s3cret", "", pngUpload(t, 40, 40), nil)
			return ok("upload", code, body)
		}, func() { e.want(t, `has:poster`, v) }},
		{"remove the poster", func() error {
			code, body := reqTokBody(t, http.MethodDelete, base+"/media/"+itoa(v)+"/poster", "s3cret", nil)
			return ok("remove", code, body)
		}, func() { e.want(t, `-has:poster`, v, other) }},
		{"a source decision clears the field", func() error {
			return e.repo.SetDecision(ctx, "video", v, "release_date", "manual", "")
		}, func() { e.want(t, `has:released`) }},
		{"the decision is cleared", func() error {
			_, err := e.repo.ClearDecision(ctx, "video", v, "release_date")
			return err
		}, func() { e.want(t, `has:released`, v) }},
		{"curation removes the only value", func() error {
			return e.repo.SetCuration(ctx, "video", v, "actors", "Gil Tan", repo.CurationSuppress)
		}, func() { e.want(t, `-has:actors`, v, other) }},
		{"a provider stores two fields", func() error {
			return e.repo.UpsertEnrichment(ctx, "video", v, "fake", "x", map[string][]string{"title": {"Vee"}, "director": {"Ann Lee"}})
		}, func() {
			if got := enrichedOrder(); !slices.Equal(got, []int64{v, other}) {
				t.Errorf("enriched_desc = %v, want [%d %d]", got, v, other)
			}
		}},
		{"clear the video's provider", func() error {
			code, body := reqTokBody(t, http.MethodDelete, base+"/media/"+itoa(v)+"/enrich/fake", "s3cret", nil)
			return ok("clear", code, body)
		}, func() {
			e.want(t, `matched:any`, other)
			if got := enrichedOrder(); !slices.Equal(got, []int64{other, v}) {
				t.Errorf("enriched_desc = %v, want [%d %d]", got, other, v)
			}
		}},
		{"set a headshot", func() error {
			code, body := uploadImage(t, base+"/people/"+itoa(person)+"/image", "s3cret", "headshot", pngUpload(t, 64, 64))
			if id, _ := body["id"].(float64); id != 0 {
				headshot = int64(id)
			}
			return ok("headshot", code, body)
		}, func() { n.wantNames(t, "people?has=photo", "Ann Lee") }},
		{"clear the headshot", func() error {
			code, body := reqTokBody(t, http.MethodDelete, base+"/people/"+itoa(person)+"/images/"+itoa(headshot), "s3cret", nil)
			return ok("clear headshot", code, body)
		}, func() { n.wantNames(t, "people?missing=photo", "Ann Lee") }},
		{"set a studio image role", func() error {
			return ok("studio image", uploadStudioImage(t, e.srv, "s3cret", studio, model.StudioImageLogo, tinyJPEG(t)), nil)
		}, func() { n.wantNames(t, "studios?has=branding", "Acme") }},
		{"clear the person's provider", func() error {
			if got := personEnriched(); got != float64(1) {
				t.Errorf("person enriched before the clear = %v, want 1", got)
			}
			code, body := reqTokBody(t, http.MethodDelete, base+"/people/"+itoa(person)+"/enrich/fake", "s3cret", nil)
			return ok("clear person", code, body)
		}, func() {
			n.wantNames(t, "people?link=unlinked", "Ann Lee")
			if got := personEnriched(); got != float64(0) {
				t.Errorf("person enriched after the clear = %v, want 0", got)
			}
		}},
	}
	for _, s := range steps {
		if err := s.write(); err != nil {
			t.Fatalf("%s: %v", s.name, err)
		}
		s.read()
		if t.Failed() {
			t.Fatalf("stale after %s", s.name)
		}
	}
}
