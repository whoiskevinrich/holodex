package query

import (
	"errors"
	"testing"
)

// §45 Q1: decisions: parses its number comparisons, prints them canonically, and refuses a
// value that isn't a number.
func TestDecisionsParsesAndPrints(t *testing.T) {
	for src, want := range map[string]string{
		`decisions:>0`:   `decisions:>0`,
		`decisions:0`:    `decisions:0`,
		`decisions:>=2`:  `decisions:>=2`,
		`decisions:1..3`: `decisions:1..3`,
		`-decisions:>0`:  `-decisions:>0`,
	} {
		q, err := Parse(src)
		if err != nil {
			t.Fatalf("%s: %v", src, err)
		}
		if got := Print(q.Root); got != want {
			t.Errorf("%s prints %q, want %q", src, got, want)
		}
		if !NeedsIndex(q.Root) {
			t.Errorf("%s doesn't drain first", src)
		}
	}
	for _, src := range []string{`decisions:many`, `decisions:"2"`} {
		var e *Error
		if _, err := Parse(src); !errors.As(err, &e) || e.Code != CodeBadValue {
			t.Errorf("%s: %v, want %s", src, err, CodeBadValue)
		}
	}
}

// §45 Q2: decisions: is owner-only alone, under NOT and inside an OR group.
func TestDecisionsIsOwnerOnly(t *testing.T) {
	for _, src := range []string{`decisions:>0`, `-decisions:>0`, `a OR decisions:0`, `-(a OR decisions:>2)`} {
		q, err := Parse(src)
		if err != nil {
			t.Fatal(err)
		}
		if !OwnerOnly(q.Root) {
			t.Errorf("%s is not owner-only", src)
		}
		var e *Error
		if err := q.CheckOwner(false); !errors.As(err, &e) || e.Code != CodeOwnerOnly {
			t.Errorf("%s: visitor check = %v", src, err)
		}
	}
}
