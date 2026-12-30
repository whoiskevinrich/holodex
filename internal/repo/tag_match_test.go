package repo

import (
	"slices"
	"testing"
)

// F100 (HOLODEX-707), testing-strategy §66.1 M2: which mapping applies to a value.
func TestTagMatcher(t *testing.T) {
	mappings := []TagMapping{
		{TagMatch: TagMatch{"nationality", MatchWhole, "British"}, Tags: []MappedTag{{Name: "british"}}},
		{TagMatch: TagMatch{"nationality", MatchEnding, "Guinea"}, Tags: []MappedTag{{Name: "guinea"}}},
		{TagMatch: TagMatch{"nationality", MatchEnding, "United Kingdom"}, Tags: []MappedTag{{Name: "uk"}}},
		{TagMatch: TagMatch{"nationality", MatchEnding, "England,United  Kingdom"}, Tags: []MappedTag{{Name: "english"}}},
		{TagMatch: TagMatch{"nationality", MatchWhole, "London, England, United Kingdom"}, Tags: []MappedTag{{Name: "londoner"}}},
	}
	for i := range mappings {
		mappings[i].ID = int64(i + 1)
		mappings[i].norm = normMatch(mappings[i].MatchKind, mappings[i].Value)
	}
	m := NewTagMatcher(mappings)
	for _, c := range []struct{ field, value, want string }{
		{"nationality", "British", "british"},
		{"nationality", "  bRITISH ", "british"},
		{"nationality", "British Columbia", ""},
		{"accent", "British", ""},
		{"nationality", "Conakry, Guinea", "guinea"},
		{"nationality", "Conakry,guinea ", "guinea"},
		{"nationality", "Guinea", "guinea"},
		{"nationality", "Port Moresby, Papua New Guinea", ""},
		{"nationality", "Guinea, Conakry", ""},
		{"nationality", "Belfast, United Kingdom", "uk"},
		{"nationality", "Leeds, England, United Kingdom", "english"},
		{"nationality", "London, England, United Kingdom", "londoner"},
		{"nationality", "", ""},
		{"nationality", " , ", ""},
	} {
		got := ""
		if tm := m.InForce(c.field, c.value); tm != nil {
			got = tm.Tags[0].Name
		}
		if got != c.want {
			t.Errorf("%s %q gives %q, want %q", c.field, c.value, got, c.want)
		}
	}

	options := func(value string) (out []string) {
		for _, o := range m.Options("nationality", value) {
			s := o.MatchKind + ":" + o.Value
			if o.Mapping != nil {
				s += "=" + o.Mapping.Tags[0].Name
			}
			out = append(out, s)
		}
		return out
	}
	for value, want := range map[string][]string{
		"British":                        {"whole:British=british"},
		"Leeds, England, United Kingdom": {"whole:Leeds, England, United Kingdom", "ending:England, United Kingdom=english", "ending:United Kingdom=uk"},
		// The mapping in force must be among the options, though the ending is the entire value.
		"United Kingdom": {"whole:United Kingdom", "ending:United Kingdom=uk"},
	} {
		if got := options(value); !slices.Equal(got, want) {
			t.Errorf("options for %q = %v, want %v", value, got, want)
		}
	}
}
