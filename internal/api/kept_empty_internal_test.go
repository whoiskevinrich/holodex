package api

import (
	"testing"

	"holodex/internal/resolver"
)

// HOLODEX-694: a file choice names its tag only when the file is known to be empty. An unknown
// or out-of-sync row keeps no target, and neither does a provider pin whose value is gone.
func TestMarkWriteTargets_KeptEmpty(t *testing.T) {
	yes, no := true, false
	for _, c := range []struct {
		name, source string
		inSync       *bool
		want         string
	}{
		{"known empty", "file", &yes, "Publisher"},
		{"not read back", "file", nil, ""},
		{"ledger differs", "file", &no, ""},
		{"provider value gone", "provider:provider-1", &yes, ""},
	} {
		rows := []resolver.ResolvedField{{
			Canonical: "studio", InSync: c.inSync,
			Decision: &resolver.FieldDecision{Source: c.source, Standing: true},
		}}
		(&Handlers{}).markWriteTargets(rows, "Matroska")
		if rows[0].WriteTarget != c.want {
			t.Errorf("%s: write_target = %q, want %q", c.name, rows[0].WriteTarget, c.want)
		}
	}
}
