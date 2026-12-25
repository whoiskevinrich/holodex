package query

import (
	"context"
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
		{`person:(studio:x)`, CodeUnknownField, "studio"},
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

// A5's copy (handoff "Copy"): a video field inside a bracket says to move it out; a field
// nobody has gets the plain unknown-field sentence, which the panel follows with its help link.
func TestPersonBracketMessages(t *testing.T) {
	for src, want := range map[string]string{
		`person:(studio:x)`:   `"studio" isn't a person field. Use it outside the brackets.`,
		`person:(director:x)`: `"director" isn't a person field. Use it outside the brackets.`,
		`person:(eye:grey)`:   `"eye" isn't something you can search by.`,
	} {
		_, err := ParseWith(src, personTestFields)
		if e := asErr(t, err); e.Message != want || e.Code != CodeUnknownField {
			t.Errorf("%s: %s %q, want %q", src, e.Code, e.Message, want)
		}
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

// P0-15 (testing-strategy §56 L1): `tag` inside a bracket is the grammar's own, so it needs
// no catalogue, wins over a promoted Person field called tag, and is open to visitors.
func TestPersonBracketTag(t *testing.T) {
	promoted := Fields{PersonTag: {Kind: KindText, OwnerOnly: true}}
	for src, want := range map[string]string{
		`person:(tag:12)`:                    `(person tag#12)`,
		`person:(tag:comedian -tag:"a b")`:   `(person (and tag:comedian (not tag:"a b")))`,
		`-person:(tag:com* OR tag:12)`:       `(not (person (or tag:com* tag#12)))`,
		`tag:comedian person:(tag:comedian)`: `(and tag:comedian (person tag:comedian))`,
	} {
		for name, parse := range map[string]func() (*Query, error){
			"plain":    func() (*Query, error) { return Parse(src) },
			"promoted": func() (*Query, error) { return ParseWith(src, promoted) },
			"stored":   func() (*Query, error) { return ParseStored(src, nil) },
		} {
			q, err := parse()
			if err != nil {
				t.Fatalf("%s %s: %v", name, src, err)
			}
			if got := sexp(q.Root); got != want {
				t.Errorf("%s %s = %s, want %s", name, src, got, want)
			}
			if again, err := Parse(q.String()); err != nil || sexp(again.Root) != want {
				t.Errorf("%s %s: printed %s, which reads back differently (%v)", name, src, q, err)
			}
			if q.CheckOwner(false) != nil || NeedsIndex(q.Root) || len(GoneFields(q.Root)) != 0 {
				t.Errorf("%s %s: refused to a visitor, reads the index or is gone", name, src)
			}
		}
	}
}

// Names bind to ids inside the bracket as outside it, so a rename, a merge and the
// stale-ref check all follow them; an unknown one asks for the names of Tags people have.
func TestPersonBracketTagBinds(t *testing.T) {
	q := mustParse(t, `person:(tag:sci-fi) -tag:comedy`)
	if err := q.Canonicalize(context.Background(), newStub()); err != nil {
		t.Fatal(err)
	}
	if got := q.String(); got != `person:(tag:12) -tag:3` {
		t.Errorf("canonical = %s", got)
	}
	if ids := EntityIDs(q.Root)[FieldTag]; len(ids) != 2 || ids[0] != 12 {
		t.Errorf("entity ids = %v, want 12 and 3", ids)
	}
	if !RewriteID(q.Root, FieldTag, 12, 40) || q.String() != `person:(tag:40) -tag:3` {
		t.Errorf("after a merge: %s", q)
	}

	var kinds []string
	r := suggestSpy{newStub(), &kinds}
	for _, src := range []string{`person:(tag:nobody)`, `tag:nobody`} {
		if err := mustParse(t, src).Canonicalize(context.Background(), r); !isCode(err, CodeUnknownName) {
			t.Errorf("%s: %v, want an unknown name", src, err)
		}
	}
	if len(kinds) != 2 || kinds[0] != PersonTag || kinds[1] != FieldTag {
		t.Errorf("suggested from %v, want %s then %s", kinds, PersonTag, FieldTag)
	}
}

// A promoted Person field that shares an entity field's name is a value, never a name to bind.
func TestPersonBracketFieldNamedLikeAnEntity(t *testing.T) {
	q, err := ParseWith(`person:(category:lead)`, Fields{PersonFieldPrefix + FieldCategory: {Kind: KindText}})
	if err != nil {
		t.Fatal(err)
	}
	if err := q.Canonicalize(context.Background(), newStub()); err != nil {
		t.Errorf("looked up as a category: %v", err)
	}
}

type suggestSpy struct {
	stubResolver
	kinds *[]string
}

func (s suggestSpy) Suggest(_ context.Context, kind, _ string, _ int) ([]string, error) {
	*s.kinds = append(*s.kinds, kind)
	return nil, nil
}

// P0-16 (testing-strategy §57 P1): the People list's query is the inside of a bracket, `tag`
// alone, and every condition is the owner's.
func TestParsePeople(t *testing.T) {
	for _, src := range []string{`tag:12`, `tag:12 -tag:"a b"`, `tag:com* OR tag:12`, `-(tag:1 OR (tag:2 tag:3))`} {
		q, err := ParsePeople(src)
		if err != nil {
			t.Fatalf("%s: %v", src, err)
		}
		inside, err := Parse(`person:(` + src + `)`)
		if err != nil {
			t.Fatal(err)
		}
		if got, want := sexp(q.Root), sexp(inside.Root.(*Person).X); got != want {
			t.Errorf("%s = %s, but %s inside a bracket", src, got, want)
		}
		for _, c := range Conds(q.Root) {
			if !c.InPerson {
				t.Errorf("%s: %s isn't on the person", src, c.Value)
			}
		}
		if q.CheckOwner(true) != nil || !isCode(q.CheckOwner(false), CodeOwnerOnly) {
			t.Errorf("%s: want the owner let in and a visitor refused", src)
		}
	}
	for _, src := range []string{`name:x`, `tag:a age:<30`, `comedian`, `"tag:a"`, `person:(tag:a)`, `tag:a OR -matched:any`} {
		if _, err := ParsePeople(src); !isCode(err, CodeUnknownField) {
			t.Errorf("%s: %v, want it refused as not a tag condition", src, err)
		}
	}
}
