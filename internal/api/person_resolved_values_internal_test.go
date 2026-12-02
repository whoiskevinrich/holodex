package api

import (
	"slices"
	"testing"

	"holodex/internal/mapping"
	"holodex/internal/resolver"
)

// The person index keeps age's inputs even when the field list wouldn't index them, and
// never a computed field (field-resolution.md, "Which fields").
func TestPersonResolvedValueRowsKeepsAgeInputs(t *testing.T) {
	fields := []mapping.Field{{Canonical: "name"}}
	resolved := []resolver.ResolvedField{
		{Canonical: "name", Values: []string{"Ann Lee"}},
		{Canonical: "birthdate", Values: []string{"1970"}},
		{Canonical: "deathdate", Values: []string{"2010-01-09"}},
		{Canonical: "age_at_death", Values: []string{"39"}, Computed: true},
		{Canonical: "nationality", Values: []string{"Iceland"}},
	}
	var got []string
	for _, v := range personResolvedValueRows(fields, resolved) {
		got = append(got, v.FieldKey+"="+v.Value)
	}
	slices.Sort(got)
	want := []string{"birthdate=1970", "deathdate=2010-01-09", "name=Ann Lee"}
	if !slices.Equal(got, want) {
		t.Errorf("rows %v, want %v", got, want)
	}
}
