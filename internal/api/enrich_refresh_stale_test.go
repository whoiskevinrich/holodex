package api_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"holodex/internal/api"
	"holodex/internal/db"
	"holodex/internal/enrich"
	"holodex/internal/model"
	"holodex/internal/repo"
)

// staleProvider counts the two upstream calls separately, and can hold an Enrich open.
type staleProvider struct {
	*enrich.Fake
	enriches, resolves atomic.Int32
	entered, release   chan struct{} // both nil unless a test holds the fetch
}

func (p *staleProvider) Resolve(ctx context.Context, et string, hint enrich.Hint) (enrich.ResolveResult, error) {
	p.resolves.Add(1)
	return p.Fake.Resolve(ctx, et, hint)
}

func (p *staleProvider) Enrich(ctx context.Context, et, id string) (enrich.EnrichResult, error) {
	p.enriches.Add(1)
	if p.release != nil {
		close(p.entered)
		<-p.release
		if err := ctx.Err(); err != nil {
			return enrich.EnrichResult{}, err
		}
	}
	return p.Fake.Enrich(ctx, et, id)
}

// staleEnv is one person and two person providers, a and b, both able to match them.
type staleEnv struct {
	repo   *repo.Repo
	base   string // the person's API URL
	pid    int64
	a, b   *staleProvider
	expire func(provider string, age time.Duration)
}

func newStaleEnv(t *testing.T, token string) *staleEnv {
	t.Helper()
	ctx := context.Background()
	dir := t.TempDir()
	database, err := db.Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	r := repo.New(database)

	sp := filepath.Join(dir, "sources.yaml")
	yaml := "sources:\n" +
		"  - name: a\n    base_url: http://a:9100\n    entity_types: [person]\n    enabled: true\n" +
		"  - name: b\n    base_url: http://b:9100\n    entity_types: [person]\n    enabled: true\n"
	if err := os.WriteFile(sp, []byte(yaml), 0o644); err != nil {
		t.Fatalf("write sources: %v", err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	store, err := enrich.NewStore(sp, log)
	if err != nil {
		t.Fatalf("sources store: %v", err)
	}
	env := &staleEnv{repo: r, a: &staleProvider{Fake: enrich.NewFake("a")}, b: &staleProvider{Fake: enrich.NewFake("b")}}
	svc := enrich.NewServiceWithClient(store, r, log, func(src enrich.Source) enrich.ProviderClient {
		if src.Name == "a" {
			return env.a
		}
		return env.b
	})
	h := api.NewHandlers(r, log, nil, filepath.Join(dir, "thumbnails"), nil, nil)
	h.SetEnrichment(svc)
	h.SetAuth(api.NewAuth(token), false)
	srv := httptest.NewServer(api.Router(log, api.NewHealth(), h, nil))
	t.Cleanup(srv.Close)

	vid := seedVideo(t, r, "/m/stale.mkv", "Clip")
	linkPeopleAs(t, r, vid, "director", "Hayao Miyazaki")
	env.pid, _, err = r.PersonIDByName(ctx, "Hayao Miyazaki")
	if err != nil {
		t.Fatalf("person id: %v", err)
	}
	env.base = srv.URL + "/api/v1/people/" + itoa(env.pid)
	env.expire = func(provider string, age time.Duration) {
		t.Helper()
		if _, err := database.ExecContext(ctx,
			`UPDATE entity_enrichment SET fetched_at = ? WHERE entity_type = 'person' AND entity_id = ? AND provider = ?`,
			time.Now().UTC().Add(-age).Format(time.RFC3339), env.pid, provider); err != nil {
			t.Fatalf("age rows: %v", err)
		}
	}
	return env
}

// link stores a provider's rows as if fetched `age` ago.
func (e *staleEnv) link(t *testing.T, provider string, age time.Duration) {
	t.Helper()
	if err := e.repo.UpsertEnrichment(context.Background(), model.EnrichEntityPerson, e.pid, provider, "tmdb:608",
		map[string][]string{"bio": {"Saved bio."}}); err != nil {
		t.Fatalf("link: %v", err)
	}
	e.expire(provider, age)
}

func (e *staleEnv) bio(t *testing.T, provider string) string {
	t.Helper()
	rows, err := e.repo.EnrichmentForEntity(context.Background(), model.EnrichEntityPerson, e.pid)
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		if row.Provider == provider && row.FieldKey == "bio" {
			return row.Values[0]
		}
	}
	return ""
}

func (e *staleEnv) open(t *testing.T) []string {
	t.Helper()
	code, body := postTok(t, e.base+"/enrich/refresh-stale", "", nil)
	if code != http.StatusOK {
		t.Fatalf("refresh-stale = %d %v, want 200", code, body)
	}
	raw, ok := body["refreshed"].([]any)
	if !ok {
		t.Fatalf("refreshed = %v, want a list", body["refreshed"])
	}
	out := []string{}
	for _, v := range raw {
		out = append(out, v.(string))
	}
	return out
}

const day = 24 * time.Hour

// F22.6c: only a link older than 30 days is fetched. An unlinked provider is never
// searched, though both fakes would return one strong match, and a dismissed one is
// never called.
func TestEnrichRefreshStale_WhoIsCalled(t *testing.T) {
	cases := []struct {
		name       string
		setup      func(t *testing.T, e *staleEnv)
		want       []string
		aCalls     int32
		bCalls     int32
		againCalls int32 // a's total after a second open
	}{
		{name: "nothing linked", setup: func(*testing.T, *staleEnv) {}},
		{name: "fresh", setup: func(t *testing.T, e *staleEnv) { e.link(t, "a", 29*day) }},
		{name: "stale beside unlinked", setup: func(t *testing.T, e *staleEnv) { e.link(t, "a", 31*day) },
			want: []string{"a"}, aCalls: 1, againCalls: 1},
		{name: "stale beside fresh", setup: func(t *testing.T, e *staleEnv) { e.link(t, "a", 31*day); e.link(t, "b", day) },
			want: []string{"a"}, aCalls: 1, againCalls: 1},
		{name: "both stale", setup: func(t *testing.T, e *staleEnv) { e.link(t, "a", 31*day); e.link(t, "b", 90*day) },
			want: []string{"a", "b"}, aCalls: 1, bCalls: 1, againCalls: 1},
		{name: "unlinked and dismissed", setup: func(t *testing.T, e *staleEnv) { e.dismiss(t, "a") }},
		{name: "stale, then dismissed", setup: func(t *testing.T, e *staleEnv) { e.link(t, "a", 31*day); e.dismiss(t, "a") }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newStaleEnv(t, "")
			tc.setup(t, e)
			if got := e.open(t); !slices.Equal(got, append([]string{}, tc.want...)) {
				t.Errorf("refreshed = %v, want %v", got, tc.want)
			}
			if a, b := e.a.enriches.Load(), e.b.enriches.Load(); a != tc.aCalls || b != tc.bCalls {
				t.Errorf("fetches a=%d b=%d, want %d/%d", a, b, tc.aCalls, tc.bCalls)
			}
			// The fetch reset the window, so the next open has nothing to do.
			if got := e.open(t); len(got) != 0 || e.a.enriches.Load() != tc.againCalls {
				t.Errorf("second open refreshed %v (a fetches %d), want none", got, e.a.enriches.Load())
			}
			if n := e.a.resolves.Load() + e.b.resolves.Load(); n != 0 {
				t.Errorf("searches = %d, want 0: opening a page must never look for a match", n)
			}
		})
	}
}

func (e *staleEnv) dismiss(t *testing.T, provider string) {
	t.Helper()
	if err := e.repo.DismissEnrichment(context.Background(), model.EnrichEntityPerson, e.pid, provider); err != nil {
		t.Fatalf("dismiss: %v", err)
	}
}

func TestEnrichRefreshStale_OwnerOnly(t *testing.T) {
	e := newStaleEnv(t, "s3cret")
	e.link(t, "a", 31*day)
	url := e.base + "/enrich/refresh-stale"

	if code := sendTok(t, http.MethodPost, url, ""); code != http.StatusUnauthorized {
		t.Errorf("visitor = %d, want 401", code)
	}
	if code := sendTok(t, http.MethodPost, url, "wrong"); code != http.StatusUnauthorized {
		t.Errorf("wrong token = %d, want 401", code)
	}
	// Reading the page never calls a provider, not even for the owner.
	if code := sendTok(t, http.MethodGet, e.base, "s3cret"); code != http.StatusOK {
		t.Errorf("GET person = %d, want 200", code)
	}
	if n := e.a.enriches.Load(); n != 0 {
		t.Fatalf("fetches = %d, want 0 before the owner asks", n)
	}
	if code := sendTok(t, http.MethodPost, url, "s3cret"); code != http.StatusOK {
		t.Errorf("owner = %d, want 200", code)
	}
	if n := e.a.enriches.Load(); n != 1 {
		t.Errorf("owner fetches = %d, want 1", n)
	}

	// People only, and a person who exists.
	root := e.base[:len(e.base)-len("/people/"+itoa(e.pid))]
	for _, path := range []string{"/studios/1", "/films/1", "/media/1", "/people/99999"} {
		if code := sendTok(t, http.MethodPost, root+path+"/enrich/refresh-stale", "s3cret"); code != http.StatusNotFound && code != http.StatusMethodNotAllowed {
			t.Errorf("%s = %d, want no such route", path, code)
		}
	}
}

// A failure is not the owner's to act on: 200, saved values kept, still due next time,
// and the other provider's refresh lands.
func TestEnrichRefreshStale_FailureKeepsData(t *testing.T) {
	for name, breakIt := range map[string]func(*enrich.Fake){
		"provider down": func(f *enrich.Fake) { f.EnrichErr = errors.New("boom") },
		"rate-limited":  func(f *enrich.Fake) { f.RateLimited = 42 * time.Second },
	} {
		t.Run(name, func(t *testing.T) {
			e := newStaleEnv(t, "")
			e.link(t, "a", 31*day)
			e.link(t, "b", 31*day)
			breakIt(e.a.Fake)

			if got := e.open(t); !slices.Equal(got, []string{"b"}) {
				t.Fatalf("refreshed = %v, want [b]", got)
			}
			if n := e.a.enriches.Load(); n != 1 {
				t.Errorf("failed provider fetched %d times, want 1 (no retry)", n)
			}
			if got := e.bio(t, "a"); got != "Saved bio." {
				t.Errorf("a's bio = %q, want the saved one", got)
			}
			if got := e.bio(t, "b"); got == "Saved bio." {
				t.Error("b's bio was not refreshed")
			}
			runs, err := e.repo.ListJobRuns(context.Background(), 1)
			if err != nil {
				t.Fatal(err)
			}
			failed := 0
			for _, run := range runs {
				if run.Kind == model.JobKindEnrich && run.ErrorMessage != "" {
					failed++
				}
			}
			if failed != 1 {
				t.Errorf("failed activity rows = %d, want 1", failed)
			}
			// Still due: the next open tries it again unless its pause still holds.
			e.a.EnrichErr = nil
			if name == "provider down" {
				if got := e.open(t); !slices.Equal(got, []string{"a"}) {
					t.Errorf("next open refreshed %v, want [a]", got)
				}
			}
		})
	}
}

// The owner can't see the refresh running, so what they do meanwhile must stand.
func TestEnrichRefreshStale_OwnerChangeWins(t *testing.T) {
	ctx := context.Background()
	for name, tc := range map[string]struct {
		change func(t *testing.T, e *staleEnv)
		want   string // a's external id afterwards; "" = no link
	}{
		"cleared": {func(t *testing.T, e *staleEnv) {
			if code := sendTok(t, http.MethodDelete, e.base+"/enrich/a", ""); code != http.StatusNoContent {
				t.Errorf("clear = %d", code)
			}
		}, ""},
		"re-matched": {func(t *testing.T, e *staleEnv) {
			if _, err := e.repo.DeleteEnrichmentByProvider(ctx, model.EnrichEntityPerson, e.pid, "a"); err != nil {
				t.Error(err)
			}
			if err := e.repo.UpsertEnrichment(ctx, model.EnrichEntityPerson, e.pid, "a", "tmdb:999",
				map[string][]string{"bio": {"The right person."}}); err != nil {
				t.Error(err)
			}
		}, "tmdb:999"},
	} {
		t.Run(name, func(t *testing.T) {
			e := newStaleEnv(t, "")
			e.link(t, "a", 31*day)
			e.a.entered, e.a.release = make(chan struct{}), make(chan struct{})
			got := make(chan []any)
			go func() {
				_, body := postTok(t, e.base+"/enrich/refresh-stale", "", nil)
				list, _ := body["refreshed"].([]any)
				got <- list
			}()
			<-e.a.entered
			tc.change(t, e)
			close(e.a.release)
			if list := <-got; len(list) != 0 {
				t.Errorf("refreshed = %v, want none", list)
			}
			id, _, err := e.repo.MatchExternalID(ctx, model.EnrichEntityPerson, e.pid, "a")
			if err != nil || id != tc.want {
				t.Errorf("link = %q (%v), want %q", id, err, tc.want)
			}
		})
	}
}

// Closing the tab mid-fetch must not waste the call (or store fields without images).
func TestEnrichRefreshStale_SurvivesLeaving(t *testing.T) {
	e := newStaleEnv(t, "")
	e.link(t, "a", 31*day)
	e.a.entered, e.a.release = make(chan struct{}), make(chan struct{})

	ctx, leave := context.WithCancel(context.Background())
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, e.base+"/enrich/refresh-stale", nil)
	done := make(chan struct{})
	go func() {
		defer close(done)
		if resp, err := http.DefaultClient.Do(req); err == nil {
			resp.Body.Close()
		}
	}()
	<-e.a.entered
	leave()
	<-done
	time.Sleep(100 * time.Millisecond) // let the server notice the dropped connection
	close(e.a.release)

	deadline := time.Now().Add(5 * time.Second)
	for e.bio(t, "a") == "Saved bio." {
		if time.Now().After(deadline) {
			t.Fatal("the refresh was lost when the owner left the page")
		}
		time.Sleep(10 * time.Millisecond)
	}
}
