package repo

import (
	"slices"
	"strings"

	"holodex/internal/query"
)

// The one matcher between a shown value and a tag mapping (F100, HOLODEX-707;
// entity-relationships.md "Mapped tags settle where a value can move"). It works on
// values in Go, never in SQL.

// The kinds of match a mapping can have (P0-10).
const (
	MatchWhole  = "whole"  // the whole value
	MatchEnding = "ending" // the value's last comma-separated part or parts
)

// TagMatch is what a mapping matches: one value of one field, or every value with an ending.
type TagMatch struct {
	FieldKey  string
	MatchKind string
	Value     string // as shown
}

// Valid reports whether m can match anything.
func (m TagMatch) Valid() bool {
	return m.FieldKey != "" && (m.MatchKind == MatchWhole || m.MatchKind == MatchEnding) && normMatch(m.MatchKind, m.Value) != ""
}

// TagMapping is a stored mapping with the tags it gives, by name. It has at least one.
type TagMapping struct {
	TagMatch
	ID     int64
	Tags   []MappedTag
	Tagged int // people with at least one of Tags because of this mapping
	norm   string
}

// MappedTag is one of the tags a mapping gives.
type MappedTag struct {
	ID      int64
	Name    string
	Blocked bool // the deny-list has it
	Tagged  int  // people with it because of the mapping
}

// has reports whether m gives a tag.
func (m *TagMapping) has(tagID int64) bool {
	return slices.ContainsFunc(m.Tags, func(t MappedTag) bool { return t.ID == tagID })
}

// TagMatcher finds the mappings that fit a value.
type TagMatcher struct {
	byKey map[string]*TagMapping
}

// NewTagMatcher indexes mappings for matching.
func NewTagMatcher(mappings []TagMapping) *TagMatcher {
	m := &TagMatcher{byKey: make(map[string]*TagMapping, len(mappings))}
	for i := range mappings {
		tm := &mappings[i]
		m.byKey[matchKey(tm.FieldKey, tm.MatchKind, tm.norm)] = tm
	}
	return m
}

func matchKey(field, kind, norm string) string { return field + "\x00" + kind + "\x00" + norm }

// valueParts splits a value into its comma-separated parts, as shown.
func valueParts(value string) []string {
	var out []string
	for part := range strings.SplitSeq(value, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}

// normMatch is the form a match is stored and compared in; "" when nothing is left.
func normMatch(kind, value string) string {
	if kind == MatchEnding {
		value = strings.Join(valueParts(value), ", ")
	}
	norm, _ := query.NormValue(query.KindText, value)
	return norm
}

// fits returns the mappings that match value, the most specific first: the whole value,
// then the longest ending. Only the first applies.
func (m *TagMatcher) fits(field, value string) []*TagMapping {
	var out []*TagMapping
	if tm := m.byKey[matchKey(field, MatchWhole, normMatch(MatchWhole, value))]; tm != nil {
		out = append(out, tm)
	}
	parts := valueParts(value)
	for i := range parts {
		ending := strings.Join(parts[i:], ", ")
		if tm := m.byKey[matchKey(field, MatchEnding, normMatch(MatchEnding, ending))]; tm != nil {
			out = append(out, tm)
		}
	}
	return out
}

// InForce is the mapping that applies to a value, nil when none does.
func (m *TagMatcher) InForce(field, value string) *TagMapping {
	if fits := m.fits(field, value); len(fits) > 0 {
		return fits[0]
	}
	return nil
}

// TagMatchOption is one way to map a value, with the mapping already on exactly that match.
type TagMatchOption struct {
	MatchKind string
	Value     string
	Mapping   *TagMapping
}

// Options lists the ways to map a value: the whole of it, then its endings from longest to
// shortest. An ending that is the entire value is listed only when a mapping has it:
// it isn't worth offering, but the mapping in force must be among the options.
func (m *TagMatcher) Options(field, value string) []TagMatchOption {
	option := func(kind, v string) TagMatchOption {
		return TagMatchOption{MatchKind: kind, Value: v, Mapping: m.byKey[matchKey(field, kind, normMatch(kind, v))]}
	}
	out := []TagMatchOption{option(MatchWhole, value)}
	parts := valueParts(value)
	for i := range parts {
		if o := option(MatchEnding, strings.Join(parts[i:], ", ")); i > 0 || o.Mapping != nil {
			out = append(out, o)
		}
	}
	return out
}
