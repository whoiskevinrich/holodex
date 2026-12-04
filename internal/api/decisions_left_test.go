package api

import (
	"testing"

	"holodex/internal/fieldsource"
	"holodex/internal/repo"
	"holodex/internal/resolver"
)

// TestMarkUndecided pins F91 P0-1's count rules on one field each: a field is undecided only
// when a provider or film value differs from a non-empty file value and no standing decision
// exists (RD1, RD7, RD8).
func TestMarkUndecided(t *testing.T) {
	file := func(v string) resolver.FieldCandidate {
		return resolver.FieldCandidate{Source: fieldsource.File, Value: v}
	}
	prov := func(name, v string) resolver.FieldCandidate {
		return resolver.FieldCandidate{Source: fieldsource.ForProvider(name), Provider: name, Value: v}
	}
	undecidedDefault := &resolver.FieldDecision{Source: fieldsource.File}
	standing := &resolver.FieldDecision{Source: fieldsource.ForProvider("provider-1"), Standing: true}

	cases := []struct {
		name    string
		dec     *resolver.FieldDecision
		cand    []resolver.FieldCandidate
		removed string // a value the owner removed from the field
		want    bool
	}{
		{"file value removed (RD10)", undecidedDefault, []resolver.FieldCandidate{file("title_one_final_v2"), prov("provider-1", "Title One")}, "Title_One_Final_v2", false},
		{"a provider value removed, file kept", undecidedDefault, []resolver.FieldCandidate{file("title_one_final_v2"), prov("provider-1", "Title One")}, "Title One", true},
		{"provider differs, no decision", undecidedDefault, []resolver.FieldCandidate{file("Title one"), prov("provider-1", "Title One")}, "", true},
		{"standing decision settles it", standing, []resolver.FieldCandidate{file("Title one"), prov("provider-1", "Title One")}, "", false},
		{"provider agrees", undecidedDefault, []resolver.FieldCandidate{file("Title one"), prov("provider-1", "Title one")}, "", false},
		{"file empty, provider fills", undecidedDefault, []resolver.FieldCandidate{file(""), prov("provider-1", "Title one")}, "", false},
		{"two providers differ, counted once", undecidedDefault, []resolver.FieldCandidate{file("a"), prov("provider-1", "b"), prov("provider-2", "c")}, "", true},
		{"film value differs", undecidedDefault, []resolver.FieldCandidate{file("a"), prov("film:7", "b")}, "", true},
		{"one provider agrees, another differs", undecidedDefault, []resolver.FieldCandidate{file("a"), prov("provider-1", "a"), prov("provider-2", "b")}, "", true},
		{"no candidates (merge field)", nil, nil, "", false},
		{"file only", undecidedDefault, []resolver.FieldCandidate{file("a")}, "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			states := []repo.FieldState{{Key: "title", Shown: true}}
			var cur resolver.Curation
			if c.removed != "" {
				cur = resolver.Curation{"title": {Suppress: map[string]bool{resolver.NormKey(c.removed): true}}}
			}
			markUndecided(states, []resolver.ResolvedField{{Canonical: "title", Decision: c.dec, Candidates: c.cand}}, cur)
			if states[0].Undecided != c.want {
				t.Errorf("undecided = %v, want %v", states[0].Undecided, c.want)
			}
		})
	}
}

// TestMarkUndecidedSkipsFieldsTheCacheDoesNotHold: a resolved field with no cache row (an
// image, a computed field) never gains one from the flag (RD9).
func TestMarkUndecidedSkipsFieldsTheCacheDoesNotHold(t *testing.T) {
	states := []repo.FieldState{{Key: "title", Shown: true}}
	markUndecided(states, []resolver.ResolvedField{{
		Canonical:  "poster_url",
		Decision:   &resolver.FieldDecision{Source: fieldsource.File},
		Candidates: []resolver.FieldCandidate{{Source: fieldsource.File, Value: "a"}, {Source: fieldsource.ForProvider("provider-1"), Value: "b"}},
	}}, nil)
	if len(states) != 1 || states[0].Undecided {
		t.Errorf("states = %+v, want title alone and not undecided", states)
	}
}
