package api_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"holodex/internal/enrich"
)

// onWarn runs fn at each warning logged.
type onWarn struct {
	slog.Handler
	fn func()
}

func (h onWarn) Handle(context.Context, slog.Record) error { h.fn(); return nil }

// A drain that lands inside a config reload, before the new provider list is in place,
// scores people by the old order. The reload must leave them dirty, or the index keeps
// values that people's pages no longer show, with nothing to say so (SEC-17).
func TestReloadConfig_ADrainInsideItDoesNotKeepTheOldProviderOrder(t *testing.T) {
	e := newRVEnv(t)
	path := filepath.Join(t.TempDir(), "sources.yaml")
	write := func(first, second, more string) {
		t.Helper()
		yaml := "sources:\n"
		for _, name := range []string{first, second} {
			yaml += "  - name: " + name + "\n    base_url: http://" + name + ":9100\n    entity_types: [person]\n    enabled: true\n"
		}
		if err := os.WriteFile(path, []byte(yaml+more), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("provider-1", "provider-2", "")
	inside := func() {}
	store, err := enrich.NewStore(path, slog.New(onWarn{slog.NewTextHandler(io.Discard, nil), func() { inside() }}))
	if err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	e.h.SetEnrichment(enrich.NewServiceWithClient(store, e.repo, log, func(enrich.Source) enrich.ProviderClient { return enrich.NewFake("x") }))

	ann := e.person(t, "Ann")
	e.enrich(t, "person", ann, "provider-1", map[string][]string{"nationality": {"British"}})
	e.enrich(t, "person", ann, "provider-2", map[string][]string{"nationality": {"French"}})
	british, french := attrQuery("nationality", "British"), attrQuery("nationality", "French")
	e.wantPeople(t, "provider-1 first", british, "Ann")

	// The bad search pattern logs a warning while the new file is read, before it is in use.
	write("provider-2", "provider-1", "    search_pattern: '{nonsense}'\n")
	drained := false
	inside = func() {
		if !drained {
			drained = true
			e.drainPeople(t)
		}
	}
	if code, body := postTok(t, e.srv.URL+"/api/v1/admin/reload-config", "s3cret", nil); code != http.StatusOK || !drained {
		t.Fatalf("reload = %d %v, drained inside it = %v", code, body, drained)
	}
	if page := e.filterable(t, ann, "")["nationality"]; len(page) != 1 || page[0] != "French" {
		t.Fatalf("the page shows %v, want provider-2's French", page)
	}
	e.wantPeople(t, "provider-2 first", french, "Ann")
	e.wantPeople(t, "no longer shown", british)
}
