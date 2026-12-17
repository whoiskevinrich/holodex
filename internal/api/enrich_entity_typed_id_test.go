package api_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"holodex/internal/api"
	"holodex/internal/db"
	"holodex/internal/enrich"
	"holodex/internal/model"
	"holodex/internal/repo"
)

// F96 RD1/P0-3, HOLODEX-667 (testing-strategy §51 I5): the person, studio and film
// pickers read owner-typed text as a provider ID, return searched naming it, and never
// read the entity's own name (the seeded search) as one — even an all-digit name.
func TestEnrichEntityResolve_TypedID(t *testing.T) {
	dir := t.TempDir()
	database, err := db.Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	r := repo.New(database)
	ctx := context.Background()

	sp := filepath.Join(dir, "sources.yaml")
	if err := os.WriteFile(sp, []byte("sources:\n  - name: fake\n    base_url: http://fake:9100\n    entity_types: [person, studio, film]\n    enabled: true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	store, err := enrich.NewStore(sp, log)
	if err != nil {
		t.Fatal(err)
	}
	fake := enrich.NewFake("fake")
	svc := enrich.NewServiceWithClient(store, r, log, func(enrich.Source) enrich.ProviderClient { return fake })
	h := api.NewHandlers(r, log, nil, filepath.Join(dir, "thumbnails"), nil, nil)
	h.SetEnrichment(svc)
	h.SetAuth(api.NewAuth(""), false)
	h.SetFilmsEnabled(true)
	srv := httptest.NewServer(api.Router(log, api.NewHealth(), h, nil))
	t.Cleanup(srv.Close)

	vid, err := r.UpsertVideo(ctx, &model.Video{FilePath: "/m/a.mkv", FileSize: 1, Title: "A"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	linkPeopleAs(t, r, vid, "actor", "Ada Lovelace")
	pid, ok, err := r.PersonIDByName(ctx, "Ada Lovelace")
	if err != nil || !ok {
		t.Fatalf("person id: %v ok=%v", err, ok)
	}
	if err := r.ReconcileVideoStudios(ctx, vid, []string{"Acme Pictures"}, nil); err != nil {
		t.Fatal(err)
	}
	studios, err := r.ListStudios(ctx, false)
	if err != nil || len(studios) != 1 {
		t.Fatalf("list studios: %v (%d)", err, len(studios))
	}
	fid, err := r.CreateFilm(ctx, "1917", 2019) // a title that is a number
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		kind, base, name string
	}{
		{"person", "/api/v1/people/" + itoa(pid), "Ada Lovelace"},
		{"studio", "/api/v1/studios/" + itoa(studios[0].ID), "Acme Pictures"},
		{"film", "/api/v1/films/" + itoa(fid), "1917"},
	}
	for _, c := range cases {
		t.Run(c.kind, func(t *testing.T) {
			url := srv.URL + c.base + "/enrich/resolve"
			code, body := postTok(t, url, "", map[string]any{"provider": "fake", "query": "603"})
			if code != http.StatusOK {
				t.Fatalf("typed resolve = %d %v", code, body)
			}
			if h := fake.LastHint; h.Query != "tmdb:603" || len(h.ExternalIDs) != 1 || h.ExternalIDs[0] != "tmdb:603" {
				t.Errorf("typed 603: query %q, external_ids %v; want query tmdb:603 and [tmdb:603]", h.Query, h.ExternalIDs)
			}
			if s, _ := body["searched"].([]any); len(s) != 1 || s[0] != "tmdb:603" {
				t.Errorf("searched = %v, want [tmdb:603]", body["searched"])
			}

			if code, _ := postTok(t, url, "", map[string]any{"provider": "fake", "query": " " + c.name + " "}); code != http.StatusOK {
				t.Fatalf("seeded resolve = %d", code)
			}
			if h := fake.LastHint; h.ParseID || len(h.ExternalIDs) != 0 || h.Query != " "+c.name+" " {
				t.Errorf("own name: ParseID %v, external_ids %v, query %q; want words", h.ParseID, h.ExternalIDs, h.Query)
			}
		})
	}
}
