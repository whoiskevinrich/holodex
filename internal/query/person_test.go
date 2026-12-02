package query

import (
	"strings"
	"testing"
)

// F87 P0-11, testing-strategy §42.4: `person:( … )` brackets.

// personTestFields is a video catalogue plus Person fields: name and nationality stand in
// for the file-tag and provider fields every library has, `hidden` for a Person field the
// mapping hides from visitors.
var personTestFields = func() Fields {
	f := Fields{"director": {Kind: KindText, Label: "Director"}}
	f[PersonFieldPrefix+"name"] = FieldSpec{Kind: KindText, Label: "Name"}
	f[PersonFieldPrefix+"nationality"] = FieldSpec{Kind: KindText, Label: "Nationality"}
	f[PersonFieldPrefix+"hidden"] = FieldSpec{Kind: KindText, Label: "Hidden", OwnerOnly: true}
	f[PersonFieldPrefix+FieldAge] = FieldSpec{Kind: KindNumber, Label: "Age"}
	return f
}()

// Q1: brackets parse, print canonically and round-trip; `person:Name` keeps its meaning.
func TestPersonBracketParses(t *testing.T) {
	for src, want := range map[string]string{
		`person:(age:<30)`:                        `(person age:<30)`,
		`person:(age:>30 age:<40)`:                `(person (and age:>30 age:<40))`,
		`person:(nationality:iceland OR age:<30)`: `(person (or nationality:iceland age:<30))`,
		`-person:(age:<30)`:                       `(not (person age:<30))`,
		`person:(-age:<30)`:                       `(person (not age:<30))`,
		`person:(age:20..30) director:x`:          `(and (person age:20..30) director:x)`,
		`person:(age:<30) person:(age:>60)`:       `(and (person age:<30) (person age:>60))`,
		`PERSON:(age:<30)`:                        `(person age:<30)`,
	} {
		q, err := ParseWith(src, personTestFields)
		if err != nil {
			t.Fatalf("%s: %v", src, err)
		}
		if got := sexp(q.Root); got != want {
			t.Errorf("%s = %s, want %s", src, got, want)
		}
		printed := q.String()
		again, err := ParseWith(printed, personTestFields)
		if err != nil {
			t.Fatalf("%s printed as %s, which doesn't parse: %v", src, printed, err)
		}
		if sexp(again.Root) != want || again.String() != printed {
			t.Errorf("%s: round trip through %s", src, printed)
		}
	}
	for _, src := range []string{`person:Ann`, `person:"Ann Lee"`, `person:12`} {
		q, err := ParseWith(src, personTestFields)
		if err != nil {
			t.Fatalf("%s: %v", src, err)
		}
		if _, ok := q.Root.(*Cond); !ok {
			t.Errorf("%s parsed as %s, want a person condition", src, sexp(q.Root))
		}
	}
	// `person: (…)` with a space is the name condition with no value, not a bracket.
	if _, err := ParseWith(`person: (age:<30)`, personTestFields); !isCode(err, CodeBadValue) {
		t.Errorf("person: (…) = %v, want a missing value", err)
	}
}

// Q2: refusals, each at the offset of the bad token.
func TestPersonBracketRefusals(t *testing.T) {
	for _, tc := range []struct {
		src, code, at string
	}{
		{`person:(director:x)`, CodeUnknownField, "director"},
		{`person:(tag:comedy)`, CodeUnknownField, "tag"},
		{`person:(eye:grey)`, CodeUnknownField, "eye"},
		{`person:(age_at_death:<30)`, CodeUnknownField, "age_at_death"},
		{`person:(comedy)`, CodeSyntax, "comedy"},
		{`tag:x person:(person:(age:<30))`, CodeSyntax, "person:(age"},
		{`person:()`, CodeSyntax, "person:()"},
		{`person:(age:<30`, CodeSyntax, "("},
		{`person:(age:old)`, CodeBadValue, "old"},
	} {
		_, err := ParseWith(tc.src, personTestFields)
		if !isCode(err, tc.code) {
			t.Errorf("%s: %v, want %s", tc.src, err, tc.code)
			continue
		}
		e := asErr(t, err)
		if want := strings.Index(tc.src, tc.at); e.Start != want {
			t.Errorf("%s: error at %d, want %d (%q)", tc.src, e.Start, want, tc.at)
		}
	}
	// Outside a bracket a Person field is unknown, and with no catalogue so is the bracket.
	if _, err := ParseWith(`age:<30`, personTestFields); !isCode(err, CodeUnknownField) {
		t.Errorf("bare age: %v, want unknown field", err)
	}
	if _, err := Parse(`person:(age:<30)`); !isCode(err, CodeUnknownField) {
		t.Errorf("no catalogue: %v, want unknown field", err)
	}
}

// Q3: the bracket is one level of nesting and its inner conditions count toward the cap.
func TestPersonBracketCaps(t *testing.T) {
	nest := func(n int) string {
		return strings.Repeat("(", n) + "person:(age:<30)" + strings.Repeat(")", n)
	}
	if _, err := ParseWith(nest(MaxDepth-1), personTestFields); err != nil {
		t.Errorf("%d levels plus a bracket: %v", MaxDepth-1, err)
	}
	if _, err := ParseWith(nest(MaxDepth), personTestFields); !isCode(err, CodeTooDeep) {
		t.Errorf("%d levels plus a bracket: %v, want too deep", MaxDepth, err)
	}
	inner := strings.TrimSpace(strings.Repeat("age:<30 ", MaxConditions))
	if _, err := ParseWith("person:("+inner+")", personTestFields); err != nil {
		t.Errorf("%d conditions in a bracket: %v", MaxConditions, err)
	}
	if _, err := ParseWith("tag:x person:("+inner+")", personTestFields); !isCode(err, CodeTooMany) {
		t.Errorf("%d conditions: %v, want too many", MaxConditions+1, err)
	}
}

// Q4: a hidden Person field is owner-only wherever it sits in the bracket.
func TestPersonBracketOwnerOnly(t *testing.T) {
	for _, src := range []string{
		`person:(hidden:x)`,
		`person:(-hidden:x)`,
		`-person:(hidden:x)`,
		`person:(age:<30 (nationality:x OR hidden:y))`,
	} {
		q, err := ParseWith(src, personTestFields)
		if err != nil {
			t.Fatalf("%s: %v", src, err)
		}
		if !OwnerOnly(q.Root) || !isCode(q.CheckOwner(false), CodeOwnerOnly) || q.CheckOwner(true) != nil {
			t.Errorf("%s is not owner-only", src)
		}
	}
	q, _ := ParseWith(`person:(age:<30 nationality:x)`, personTestFields)
	if OwnerOnly(q.Root) || q.CheckOwner(false) != nil {
		t.Errorf("visible Person fields refused to a visitor")
	}
	if !NeedsIndex(q.Root) {
		t.Errorf("a bracket doesn't drain the index first")
	}
}

// A stored bracket naming a Person field since removed keeps it as gone, not refused.
func TestPersonBracketStored(t *testing.T) {
	q, err := ParseStored(`person:(eye:grey)`, personTestFields)
	if err != nil {
		t.Fatal(err)
	}
	if got := GoneFields(q.Root); len(got) != 1 || got[0] != "eye" {
		t.Errorf("gone fields %v, want [eye]", got)
	}
}

// Q6: the parser never panics on bracket input, and what it accepts round-trips.
func FuzzParsePerson(f *testing.F) {
	for _, s := range []string{
		`person:(age:<30)`, `-person:(age:>30 age:<40)`, `person:((age:1 OR -name:x) nationality:y)`,
		`person:(person:(age:1))`, `person:()`, `person:(`, `person:(age:<30))`, `(person:(age:1)`,
		`person:(age:1..2) OR person:(name:"a b")`, `NOT person:(NOT age:5)`,
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, in string) {
		q, err := ParseWith(in, personTestFields)
		if err != nil {
			return
		}
		once := q.String()
		q2, err := ParseWith(once, personTestFields)
		if err != nil {
			t.Fatalf("%q printed as %q, which doesn't parse: %v", in, once, err)
		}
		if sexp(q.Root) != sexp(q2.Root) || q2.String() != once {
			t.Fatalf("%q: round trip %q → %s, want %s", in, once, sexp(q2.Root), sexp(q.Root))
		}
	})
}
