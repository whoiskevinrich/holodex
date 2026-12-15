package api_test

import (
	"context"
	"slices"
	"testing"

	"holodex/internal/model"
	"holodex/internal/repo"
)

// HOLODEX-664: a provider credit whose person id belongs to the person linked to the
// video names that person, even when the credit's spelling is another person's alias.
// The relink resolves by id first, so the detail's actors row (what the writeback
// dialog shows and writes) must too; otherwise the file gets a person the page never
// linked.
func TestGetMedia_ProviderPersonIDBeatsAnotherPersonsAlias(t *testing.T) {
	srv, r, vid := personAliasServer(t)
	ctx := context.Background()

	// Person Two exists elsewhere in the library and carries "P. One" as an alias.
	other, err := r.UpsertVideo(ctx, &model.Video{FilePath: "/m/b.mkv", FileSize: 1, Title: "B", Container: "Matroska"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.ReconcileVideoPeople(ctx, other, []repo.PersonRoleName{{Name: "Person Two", Role: "actor"}}, nil); err != nil {
		t.Fatal(err)
	}
	twoID, ok, err := r.LookupEntityIDByName(ctx, model.EnrichEntityPerson, "Person Two")
	if err != nil || !ok {
		t.Fatalf("lookup Person Two: ok=%v err=%v", ok, err)
	}
	if _, err := r.AddPersonAlias(ctx, twoID, "P. One"); err != nil {
		t.Fatal(err)
	}

	// The video's linked person, John Doe, holds provider-1's id 7.
	doeID, _, err := r.LookupEntityIDByName(ctx, model.EnrichEntityPerson, "John Doe")
	if err != nil {
		t.Fatal(err)
	}
	if err := r.AttachExternalID(ctx, model.EnrichEntityPerson, doeID, "provider-1:7"); err != nil {
		t.Fatal(err)
	}
	// provider-1 credits "P. One" under id 7: by id, that is John Doe.
	if err := r.UpsertEnrichment(ctx, model.EnrichEntityVideo, vid, "tvdb", "ext-1", map[string][]string{
		"actors":                     {"P. One", "Jane Roe"},
		model.PersonExternalIDsField: {"provider-1:7 P. One"},
	}); err != nil {
		t.Fatal(err)
	}

	values, _, ok := fetchActors(t, srv, vid)
	if !ok {
		t.Fatalf("actors row missing")
	}
	if !slices.Equal(values, []string{"John Doe", "Jane Roe"}) {
		t.Fatalf("actors values = %v, want [John Doe Jane Roe] — the credit's person id names John Doe, not the alias's owner", values)
	}
}
