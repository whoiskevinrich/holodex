package api_test

import (
	"context"
	"net/http"
	"slices"
	"testing"

	"holodex/internal/model"
)

// HOLODEX-665: removing a person from the cast also covers a provider credit that names
// them only through its provider person id. The relink resolves that credit by id, so
// leaving it unsuppressed brought the removed person back, and it reached writeback
// under its own spelling.
func TestCuration_SuppressPersonCoversProviderIDSpellings(t *testing.T) {
	srv, r, vid := personAliasServer(t)
	ctx := context.Background()

	doeID, _, err := r.LookupEntityIDByName(ctx, model.EnrichEntityPerson, "John Doe")
	if err != nil {
		t.Fatal(err)
	}
	if err := r.AttachExternalID(ctx, model.EnrichEntityPerson, doeID, "provider-1:7"); err != nil {
		t.Fatal(err)
	}
	// tvdb also credits John Doe as "P. One", under his id: no name or alias of his.
	if err := r.UpsertEnrichment(ctx, model.EnrichEntityVideo, vid, "tvdb", "ext-1", map[string][]string{
		"actors":                     {"Johnny D", "Jane Roe", "P. One"},
		model.PersonExternalIDsField: {"provider-1:7 P. One"},
	}); err != nil {
		t.Fatal(err)
	}
	values, items, _ := fetchActors(t, srv, vid)
	if !slices.Equal(values, []string{"John Doe", "Jane Roe"}) {
		t.Fatalf("actors before removal = %v, want [John Doe Jane Roe]", values)
	}
	if !slices.Contains(items[0].Sources, "tvdb") || len(items) != 2 {
		t.Fatalf("actors items before removal = %v — P. One should fold into John Doe", items)
	}

	curation := srv.URL + "/api/v1/media/" + itoa(vid) + "/curation"
	suppress := map[string]any{"field": "actors", "value": "John Doe", "action": "suppress"}
	if code := sendDecision(t, http.MethodPost, curation, "", suppress); code != http.StatusNoContent {
		t.Fatalf("suppress: want 204, got %d", code)
	}
	// A clear of a decision that doesn't exist is a no-op that runs a full relink.
	noop := map[string]any{"field": "actors", "value": "Nobody", "action": "add"}
	if code := sendDecision(t, http.MethodPost, curation+"/clear", "", noop); code != http.StatusNoContent {
		t.Fatalf("no-op clear: want 204, got %d", code)
	}

	if values, _, _ := fetchActors(t, srv, vid); !slices.Equal(values, []string{"Jane Roe"}) {
		t.Fatalf("actors after removing John Doe = %v, want [Jane Roe] — his provider-id credit brought him back", values)
	}
	people, err := r.PeopleForVideos(ctx, []int64{vid})
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range people[vid] {
		if p.ID == doeID {
			t.Fatalf("John Doe relinked after removal: %v", people[vid])
		}
	}

	if code := sendDecision(t, http.MethodPost, curation+"/clear", "", suppress); code != http.StatusNoContent {
		t.Fatalf("clear: want 204, got %d", code)
	}
	if values, _, _ := fetchActors(t, srv, vid); !slices.Equal(values, []string{"John Doe", "Jane Roe"}) {
		t.Fatalf("actors after undoing the removal = %v, want [John Doe Jane Roe]", values)
	}
}
