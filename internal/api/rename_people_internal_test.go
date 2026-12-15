package api

import (
	"slices"
	"testing"

	"holodex/internal/model"
	"holodex/internal/repo"
)

// HOLODEX-664: the rename's people token names a credit by its provider person id
// first, as the relink links it, so a credit spelled like an unlinked person's alias
// still names the linked person holding the id.
func TestCanonicalPeople_ProviderPersonIDFirst(t *testing.T) {
	linked := []model.Person{{ID: 1, Name: "Person One"}}
	ids := linkedPersonIDs{
		ext:    repo.NewExtIDIndex(map[string]string{"P. One": "provider-1:7"}),
		owners: map[string]int64{"provider-1:7": 1},
	}
	got := canonicalPeople([]string{"Person One", "p. one", "Person Three"}, linked, nil, ids)
	if want := []string{"Person One", "Person Three"}; !slices.Equal(got, want) {
		t.Fatalf("canonicalPeople = %v, want %v", got, want)
	}

	// Without the id the credit passes through under its own spelling.
	if got := canonicalPeople([]string{"Person One", "P. One"}, linked, nil, linkedPersonIDs{}); !slices.Equal(got, []string{"Person One", "P. One"}) {
		t.Fatalf("canonicalPeople without ids = %v", got)
	}
}
