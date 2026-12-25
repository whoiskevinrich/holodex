package query

import (
	"context"
	"reflect"
	"strings"
	"testing"
	"unicode/utf16"
)

// F87 P0-14, testing-strategy §53: star patterns.

// patternFields is a catalogue with a field of each kind, in and out of `person:( … )`.
var patternFields = Fields{
	"title":        {Kind: KindText, Label: "Title"},
	"actors":       {Kind: KindList, Label: "Actors"},
	"release_date": {Kind: KindDate, Label: "Release date"},
	"runtime":      {Kind: KindNumber, Label: "Runtime"},
	"container":    {Kind: KindText, Label: "Container", OwnerOnly: true},

	PersonFieldPrefix + "name":   {Kind: KindText, Label: "Name"},
	PersonFieldPrefix + FieldAge: {Kind: KindNumber, Label: "Age"},
}

// patternCases maps a typed value to its parts and its printed form.
var patternCases = []struct {
	value string
	parts []string
	print string
}{
	// The contract's table.
	{`star*`, []string{"star", ""}, `star*`},
	{`*wars`, []string{"", "wars"}, `*wars`},
	{`*star*`, []string{"", "star", ""}, `*star*`},
	{`star*wars`, []string{"star", "wars"}, `star*wars`},
	{`"star wars"*`, []string{"star wars", ""}, `"star wars"*`},
	{`"the "*`, []string{"the ", ""}, `"the "*`},
	{`"m*a"*`, []string{"m*a", ""}, `"m*a"*`},
	// Runs, with or without empty quotes between, count as one star.
	{`star***`, []string{"star", ""}, `star*`},
	{`a*""*b`, []string{"a", "b"}, `a*b`},
	{`a*b**c*d`, []string{"a", "b", "c", "d"}, `a*b*c*d`},
	// Only the outer edges are trimmed.
	{`" the "*" end "`, []string{"the ", " end"}, `"the "*" end"`},
	{`" "*star`, []string{"", "star"}, `*star`},
	{`a*" "*b`, []string{"a", " ", "b"}, `a*" "*b`},
	// Quotes at both ends don't make it a literal.
	{`"a b"*"c d"`, []string{"a b", "c d"}, `"a b"*"c d"`},
	// A part that would read as something else is quoted; digits are never an id.
	{`-x*`, []string{"-x", ""}, `"-x"*`},
	{`a:b*`, []string{"a:b", ""}, `"a:b"*`},
	{`"(a)"*`, []string{"(a)", ""}, `"(a)"*`},
	{`12*`, []string{"12", ""}, `12*`},
	{`é*中文`, []string{"é", "中文"}, `é*中文`},
}

func TestPatternParts(t *testing.T) {
	type parseFn func(string) (*Query, error)
	with := func(s string) (*Query, error) { return ParseWith(s, patternFields) }
	stored := func(s string) (*Query, error) { return ParseStored(s, nil) }
	for _, form := range []struct {
		pre, post  string
		parse      parseFn
		kind       string
		fieldLabel string
		owner      bool
	}{
		{"title:", "", with, KindText, "Title", false},
		{"-title:", "", with, KindText, "Title", false},
		{"actors:", "", with, KindList, "Actors", false},
		{"container:", "", with, KindText, "Container", true},
		{"tag:", "", with, "", "", false},
		{"person:", "", with, "", "", false},
		{"studio:", "", with, "", "", false},
		{"category:", "", with, "", "", false},
		{"person:(name:", ")", with, KindText, "Name", false},
		{"-person:(-name:", ")", with, KindText, "Name", false},
		{"title:", "", stored, KindGone, "", false},
		{"person:(name:", ")", stored, KindGone, "", false},
	} {
		for _, tc := range patternCases {
			src := form.pre + tc.value + form.post
			q, err := form.parse(src)
			if err != nil {
				t.Errorf("%s: %v", src, err)
				continue
			}
			check := func(q *Query) {
				t.Helper()
				c := *Conds(q.Root)[0]
				c.Field, c.Pos, c.End = "", 0, 0
				want := Cond{Op: OpPattern, Parts: tc.parts, Value: strings.Join(tc.parts, "*"),
					Kind: form.kind, FieldLabel: form.fieldLabel, Owner: form.owner, InPerson: form.post == ")"}
				if !reflect.DeepEqual(c, want) {
					t.Errorf("%s = %+v, want %+v", src, c, want)
				}
			}
			check(q)
			printed := q.String()
			if want := form.pre + tc.print + form.post; printed != want {
				t.Errorf("%s printed as %s, want %s", src, printed, want)
			}
			again, err := form.parse(printed)
			if err != nil {
				t.Errorf("%s printed as %s, which doesn't parse: %v", src, printed, err)
				continue
			}
			check(again)
			if again.String() != printed {
				t.Errorf("%s: printed %s, then %s", src, printed, again.String())
			}
		}
	}
}

// A star inside quotes, in a bare word, or on a field that takes none is not a pattern,
// and a literal star stays quoted when printed.
func TestPatternLiteralStar(t *testing.T) {
	for src, want := range map[string]string{
		`title:"star*"`:         `title:"star*"`,
		`title:"m*a*s*h"`:       `title:"m*a*s*h"`,
		`title:"*"`:             `title:"*"`,
		`title:a"*"`:            `title:"a*"`,
		`tag:"star*"`:           `tag:"star*"`,
		`person:(name:"star*")`: `person:(name:"star*")`,
		`playlist:fav*`:         `playlist:"fav*"`,
		`star*`:                 `"star*"`,
		`matched:prov*`:         `matched:"prov*"`,
	} {
		q, err := ParseWith(src, patternFields)
		if err != nil {
			t.Errorf("%s: %v", src, err)
			continue
		}
		for _, c := range Conds(q.Root) {
			if c.Op != OpEq || c.Parts != nil {
				t.Errorf("%s parsed as a pattern: %+v", src, c)
			}
		}
		if got := q.String(); got != want {
			t.Errorf("%s printed as %s, want %s", src, got, want)
		}
		again, err := ParseWith(want, patternFields)
		if err != nil || sexp(again.Root) != sexp(q.Root) || again.String() != want {
			t.Errorf("%s: round trip through %s failed (%v)", src, want, err)
		}
	}
}

// Refusals mark the value, in UTF-16 code units; fields that take no star keep their messages.
func TestPatternRefusals(t *testing.T) {
	const noText, tooMany = ": needs some text beside the star.", ": takes up to 3 stars."
	for _, tc := range []struct{ src, code, msg, at string }{
		{`title:*`, CodeBadValue, "title" + noText, `*`},
		{`é title:*** tag:a`, CodeBadValue, "title" + noText, `***`},
		{`tag:*""*`, CodeBadValue, "tag" + noText, `*""*`},
		{`title:*" "*`, CodeBadValue, "title" + noText, `*" "*`},
		{`-person:(name:*)`, CodeBadValue, "name" + noText, `*`},
		{`中文 title:*a*b*c*`, CodeBadValue, "title" + tooMany, `*a*b*c*`},
		{`studio:a*b*c*d*e`, CodeBadValue, "studio" + tooMany, `a*b*c*d*e`},
		{`runtime:9*`, CodeBadValue, `runtime: can't read "9*".`, `9*`},
		{`year:19*`, CodeBadValue, `year: can't read "19*".`, `19*`},
		{`person:(age:3*)`, CodeBadValue, `age: can't read "3*".`, `3*`},
		{`resolution:4*`, CodeBadValue, "resolution: is one of SD, HD, FHD or 4K.", `4*`},
		{`watched:y*`, CodeBadValue, "watched: is yes or no.", `y*`},
		{`has:ti*`, CodeUnknownField, `"ti*" isn't something you can search by.`, `ti*`},
		{`nope:a*`, CodeUnknownField, `"nope" isn't something you can search by.`, `nope`},
	} {
		_, err := ParseWith(tc.src, patternFields)
		if err == nil {
			t.Errorf("%s parsed", tc.src)
			continue
		}
		e := asErr(t, err)
		if e.Code != tc.code || e.Message != tc.msg {
			t.Errorf("%s = %s %q, want %s %q", tc.src, e.Code, e.Message, tc.code, tc.msg)
		}
		u := utf16.Encode([]rune(tc.src))
		if got := string(utf16.Decode(u[e.Start:e.End])); got != tc.at {
			t.Errorf("%s marks %q, want %q", tc.src, got, tc.at)
		}
	}
	for _, src := range []string{`release_date:2026*`, `added:2026*`} {
		_, err := ParseWith(src, patternFields)
		if e := asErr(t, err); e.Code != CodeBadValue || strings.Contains(e.Message, "star") {
			t.Errorf("%s = %s %q, want the date message", src, e.Code, e.Message)
		}
	}
}

// Canonicalising and displaying a name pattern looks nothing up, and the display node is
// the shape the web builds chips from.
func TestPatternCanonicalAndDisplay(t *testing.T) {
	ctx, r := context.Background(), panicResolver{t}
	for src, want := range map[string]DisplayNode{
		`title:"star wars"*`: {Kind: "cond", Expr: `title:"star wars"*`, Field: "title", Op: "*", Value: `"star wars"*`, Label: "star wars*", FieldLabel: "Title"},
		`tag:sci*`:           {Kind: "cond", Expr: `tag:sci*`, Field: "tag", Op: "*", Value: `sci*`, Label: "sci*"},
		`person:*ford`:       {Kind: "cond", Expr: `person:*ford`, Field: "person", Op: "*", Value: `*ford`, Label: "*ford"},
		`container:m*`:       {Kind: "cond", Expr: `container:m*`, Field: "container", Op: "*", Value: `m*`, Label: "m*", FieldLabel: "Container", OwnerOnly: true},
	} {
		q, err := ParseWith(src, patternFields)
		if err != nil {
			t.Fatalf("%s: %v", src, err)
		}
		if err := q.Canonicalize(ctx, r); err != nil {
			t.Fatalf("%s: %v", src, err)
		}
		if got, err := q.Display(ctx, r); err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("%s displays as %+v (%v), want %+v", src, got, err, want)
		}
		if ids := EntityIDs(q.Root); len(ids) != 0 {
			t.Errorf("%s names ids %v", src, ids)
		}
	}

	q, err := ParseStored(`title:star*`, nil)
	if err != nil {
		t.Fatal(err)
	}
	if d, err := q.Display(ctx, r); err != nil || !d.Missing || d.Op != OpPattern {
		t.Errorf("a pattern on a gone field displays as %+v (%v), want it missing", d, err)
	}
	if gone := GoneFields(q.Root); !reflect.DeepEqual(gone, []string{"title"}) {
		t.Errorf("gone fields = %v", gone)
	}
}

// A pattern on a field hidden from visitors is refused like any other condition on it.
func TestPatternOwnerOnly(t *testing.T) {
	q, err := ParseWith(`-container:m*`, patternFields)
	if err != nil {
		t.Fatal(err)
	}
	if err := q.CheckOwner(false); !isCode(err, CodeOwnerOnly) {
		t.Errorf("as a visitor: %v", err)
	}
}
