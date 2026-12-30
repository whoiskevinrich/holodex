package api

import (
	"slices"
	"strings"
	"testing"

	"holodex/internal/mapping"
	"holodex/internal/query"
	"holodex/internal/registry"
	"holodex/internal/resolver"
)

// G4: the Person catalogue holds age, the one computed field with a SQL rewrite, and
// never age_at_death; every field it names is one the person index stores or age reads.
func TestPersonQueryFields(t *testing.T) {
	fields := query.Fields{}
	addPersonQueryFields(fields)
	if spec, ok := fields[query.PersonFieldPrefix+query.FieldAge]; !ok || spec.Kind != query.KindNumber {
		t.Errorf("age = %+v, %v; want a number field", spec, ok)
	}
	if _, ok := fields[query.PersonFieldPrefix+"age_at_death"]; ok {
		t.Error("age_at_death is queryable without a SQL rewrite")
	}
	for _, want := range []string{"name", "birthdate", "deathdate", "nationality"} {
		if _, ok := fields[query.PersonFieldPrefix+want]; !ok {
			t.Errorf("%s missing from the Person catalogue", want)
		}
	}
	for key := range fields {
		if !strings.HasPrefix(key, query.PersonFieldPrefix) {
			t.Errorf("%s isn't keyed as a Person field", key)
		}
	}
}

// The person index keeps age's inputs and every field that can be mapped to a tag (F100)
// even when the field list wouldn't index them, and never a computed or long-text field
// (field-resolution.md, "Which fields").
func TestPersonResolvedValueRowsKeepsAgeInputs(t *testing.T) {
	fields := []mapping.Field{{Canonical: "name"}}
	resolved := []resolver.ResolvedField{
		{Canonical: "name", Values: []string{"Ann Lee"}},
		{Canonical: "birthdate", Values: []string{"1970"}},
		{Canonical: "deathdate", Values: []string{"2010-01-09"}},
		{Canonical: "age_at_death", Values: []string{"39"}, Computed: true},
		{Canonical: "nationality", Values: []string{"Iceland"}},
		{Canonical: "bio", Values: []string{"An actor."}, Display: registry.Lookup("bio").Display},
	}
	var got []string
	for _, v := range personResolvedValueRows(fields, resolved) {
		got = append(got, v.FieldKey+"="+v.Value)
	}
	slices.Sort(got)
	want := []string{"birthdate=1970", "deathdate=2010-01-09", "name=Ann Lee", "nationality=Iceland"}
	if !slices.Equal(got, want) {
		t.Errorf("rows %v, want %v", got, want)
	}
}
