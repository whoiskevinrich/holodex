package resolver_test

import (
	"testing"

	"holodex/internal/mapping"
	"holodex/internal/model"
	"holodex/internal/resolver"
)

// An attached key (F49) is a source of its own, even when its provider also supplies the
// field under the field's own name (HOLODEX-706).
func TestResolveFields_AttachedKeyIsItsOwnSource(t *testing.T) {
	own := mapping.Source{Namespace: "provider-1", Key: "bio"}
	attached := mapping.Source{Namespace: "provider-1", Key: "story", Attached: true}
	other := mapping.Source{Namespace: "provider-2", Key: "bio"}
	both := resolver.Enrichment{
		"provider-1": {"bio": {"Own bio."}, "story": {"Story text."}},
		"provider-2": {"bio": {"Other bio."}},
	}
	storyOnly := resolver.Enrichment{"provider-1": {"story": {"Story text."}}}

	resolve := func(enr resolver.Enrichment, decided string, srcs ...mapping.Source) *resolver.ResolvedField {
		opts := resolver.Options{}
		if decided != "" {
			opts.Decisions = resolver.Decisions{"bio": {Source: decided}}
		}
		out := resolver.ResolveFields(resolver.NewPersonBaseline(&model.Person{Name: "June"}), enr, nil,
			[]mapping.Field{{Canonical: "bio", ParsedSources: srcs}}, opts)
		if len(out) == 0 {
			return nil
		}
		return &out[0]
	}

	for _, tc := range []struct {
		name         string
		enr          resolver.Enrichment
		decided      string
		srcs         []mapping.Source
		value        string
		marker       string
		wantStanding bool
	}{
		{"attaching never moves the winner", both, "", []mapping.Source{own, attached}, "Own bio.", "provider:provider-1", false},
		{"picking the attached key shows it", both, "provider:provider-1#story", []mapping.Source{own, attached}, "Story text.", "provider:provider-1#story", true},
		{"picking the provider keeps its own value", both, "provider:provider-1", []mapping.Source{own, attached}, "Own bio.", "provider:provider-1", true},
		{"a lone attached key wins and is named", storyOnly, "", []mapping.Source{own, attached}, "Story text.", "provider:provider-1#story", false},
		{"an older provider choice names the attached key it shows", storyOnly, "provider:provider-1", []mapping.Source{own, attached}, "Story text.", "provider:provider-1#story", true},
		{"a restored key falls back to the next source", both, "provider:provider-1#story", []mapping.Source{own, other}, "Own bio.", "provider:provider-1", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rf := resolve(tc.enr, tc.decided, tc.srcs...)
			if rf == nil {
				t.Fatal("bio did not resolve")
			}
			if len(rf.Values) != 1 || rf.Values[0] != tc.value {
				t.Errorf("values = %v, want %q", rf.Values, tc.value)
			}
			if rf.Decision.Source != tc.marker || rf.Decision.Standing != tc.wantStanding {
				t.Errorf("decision = %+v, want %q standing=%v", *rf.Decision, tc.marker, tc.wantStanding)
			}
		})
	}

	rf := resolve(both, "", own, attached, other)
	want := []resolver.FieldCandidate{
		{Source: "file"},
		{Source: "provider:provider-1", Provider: "provider-1", Value: "Own bio."},
		{Source: "provider:provider-1#story", Provider: "provider-1", AttachedKey: "story", Value: "Story text."},
		{Source: "provider:provider-2", Provider: "provider-2", Value: "Other bio."},
	}
	if len(rf.Candidates) != len(want) {
		t.Fatalf("candidates = %+v, want %+v", rf.Candidates, want)
	}
	for i := range want {
		if rf.Candidates[i] != want[i] {
			t.Errorf("candidate %d = %+v, want %+v", i, rf.Candidates[i], want[i])
		}
	}

	// A restored key that was the field's only source leaves an ordinary empty field, not a pin.
	if rf := resolve(storyOnly, "provider:provider-1#story", own); rf != nil {
		t.Errorf("restored lone key left %+v, want no field", rf)
	}
}
