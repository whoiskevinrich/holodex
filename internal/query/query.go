// Package query is the F87 query language (spec query-language.md): one text grammar
// for AND / OR / NOT over a video's Tags, people, studios, browse facets and provider
// match. It is the only implementation of that grammar (browse-and-list-state.md,
// "Boolean queries"): a hand-written recursive-descent parser to a small tree, a
// canonical printer, canonicalisation that binds names to ids through a Resolver, and
// the one owner-only check every entry point calls (security-perimeter.md, "Query
// expressions"). It builds no SQL; internal/repo compiles a tree through the same
// clause fragments the flat browse keys use.
package query

import "slices"

// Caps, enforced in Parse before any name lookup or SQL (security-perimeter.md).
// Canonicalize holds the canonical text to MaxBytes too, so it can always be read back.
const (
	MaxBytes      = 1000
	MaxDepth      = 8
	MaxConditions = 64
	MaxStars      = 3 // stars in one value (P0-14)

	// MaxStoredBytes caps a saved definition. It leaves room for one saved before canonical
	// text was capped, and for a merge that rewrites every condition to a longer id.
	MaxStoredBytes = 4 * MaxBytes
)

// Fields a condition may name.
const (
	FieldTag        = "tag"
	FieldPerson     = "person"
	FieldStudio     = "studio"
	FieldCategory   = "category"
	FieldResolution = "resolution"
	FieldYear       = "year"
	FieldDuration   = "duration"
	FieldMatched    = "matched"
	FieldAdded      = "added"     // F89 P0-1: when the video arrived in the library
	FieldPlaylist   = "playlist"  // F89 P0-3: in that playlist as it is now, cap included
	FieldUpdated    = "updated"   // F89 RD2: when anything about the video last changed
	FieldReleased   = "released"  // F89 P0-1: the resolved release date
	FieldWatched    = "watched"   // F89 P0-8: yes or no, the owner's mark first
	FieldPlays      = "plays"     // F89 P0-8: how many counted plays
	FieldPlayed     = "played"    // F89 P0-8: when the last counted play happened
	FieldHas        = "has"       // F90 P0-2: the video shows a value for the named field
	FieldDecisions  = "decisions" // F91 P0-4: how many field decisions are left on the video
)

// HasPoster is `has:poster` (F90 P0-2): a real poster, not the automatic thumbnail. The
// poster's mapped field is an image, so it is named only this way in a query.
const HasPoster = "poster"

// The two values of `watched:`.
const (
	WatchedYes = "yes"
	WatchedNo  = "no"
)

// ReleaseDateKey is the mapped field `released:` reads.
const ReleaseDateKey = "release_date"

// PersonFieldPrefix keys a Person field in Fields: the field `age` inside `person:( … )`
// is Fields["person.age"]. A typed field name never holds a dot, so the two never meet.
const PersonFieldPrefix = "person."

// FieldAge is the computed Person field `age` (P0-11), compiled to SQL over the person's
// birthdate and deathdate rather than read from the index.
const FieldAge = "age"

// PersonTag is `tag` inside `person:( … )` (P0-15): the person's own Tags, never the video's.
// It is part of the grammar, so it wins over a promoted Person field of the same name, and
// it is the Resolver.Suggest kind for one.
const PersonTag = PersonFieldPrefix + FieldTag

// A mapped field's kind (F89 P0-6), which decides how its value parses and compares.
const (
	KindText   = "text"   // contains the words, ignoring case
	KindList   = "list"   // one item equals the value, ignoring case
	KindDate   = "date"   // the date syntax
	KindNumber = "number" // F87's comparisons
	// KindGone is a stored condition on a field no longer in the mapping. Only ParseStored
	// produces it, and it never compiles: its playlist reads as stale (P0-6).
	KindGone = "gone"
)

// FieldSpec is one queryable mapped field.
type FieldSpec struct {
	Kind  string
	Label string
	// OwnerOnly: hidden from visitors, so an owner-only condition (SEC-8).
	OwnerOnly bool
}

// Fields is the catalogue of queryable mapped fields, from the owner's mapping and the
// registry's allowlist. Only a field named here reaches the compiler (SEC-8). The
// FieldReleased entry carries the release-date field's visibility.
type Fields map[string]FieldSpec

// Comparison operators a condition carries. OpEq is the plain `field:value`.
const (
	OpEq    = "="
	OpLt    = "<"
	OpLe    = "<="
	OpGt    = ">"
	OpGe    = ">="
	OpRange = ".."
	// OpPattern is a star pattern, `star*` or `*wars` (P0-14); the text is in Cond.Parts.
	OpPattern = "*"
)

// MatchedAny is `matched:any`: matched to at least one provider.
const MatchedAny = "any"

// entityFields name an entity by identity; canonicalisation binds them to an id.
var entityFields = map[string]bool{FieldTag: true, FieldPerson: true, FieldStudio: true, FieldCategory: true, FieldPlaylist: true}

// knownFields is every field the grammar accepts (P0-1).
var knownFields = map[string]bool{
	FieldTag: true, FieldPerson: true, FieldStudio: true, FieldCategory: true,
	FieldResolution: true, FieldYear: true, FieldDuration: true, FieldMatched: true,
	FieldAdded: true, FieldPlaylist: true, FieldUpdated: true, FieldReleased: true,
	FieldWatched: true, FieldPlays: true, FieldPlayed: true, FieldHas: true, FieldDecisions: true,
}

// IsBuiltin reports whether a name belongs to the grammar, so a mapped field of that name
// can't be queried by it (RD7).
func IsBuiltin(field string) bool { return knownFields[field] }

// Builtins lists every field the grammar accepts, for the generated help (P0-12), so a
// new built-in reaches the help the day the parser takes it.
func Builtins() []string {
	out := make([]string, 0, len(knownFields))
	for f := range knownFields {
		out = append(out, f)
	}
	slices.Sort(out)
	return out
}

// BuiltinOwnerOnly reports whether a built-in field is always the owner's alone. The
// release date's visibility comes from its FieldSpec instead.
func BuiltinOwnerOnly(field string) bool { return (&Cond{Field: field}).ownerOnly() }

// dateFields compare by the date syntax without being mapped-field conditions.
var dateFields = map[string]bool{FieldAdded: true, FieldUpdated: true, FieldReleased: true, FieldPlayed: true}

// IsEntityField reports whether field names an entity bound by id.
func IsEntityField(field string) bool { return entityFields[field] }

// Node is one node of a parsed query: *Or, *And, *Not, *Cond, *Word or *Person.
type Node interface{ node() }

// Or matches when any item matches. It always has at least two items.
type Or struct{ Items []Node }

// And matches when every item matches. It always has at least two items.
type And struct{ Items []Node }

// Not matches when X does not.
type Not struct{ X Node }

// Cond is one `field:value` test. Entity fields carry ID once canonicalised (Value
// keeps the typed name until then); year and duration carry Lo (and Hi for a range),
// durations in seconds; a date field carries its value as written in Value (dates.go);
// resolution carries the bucket in Value; matched carries
// `any` or a provider name in Value; has carries the field's key in Value and its label in
// FieldLabel. A mapped field carries its Kind, and its value by
// kind: text, list or date in Value, a number in Lo (and Hi). Owner marks a condition on a
// field hidden from visitors, or one on the People list (ParsePeople). A star pattern (OpPattern) carries the literal text between
// its stars in Parts, in order, with only the first and last ever empty: `star*` is
// ["star", ""]. Its Value is display text only, and it never carries an ID. InPerson marks a
// condition inside `person:( … )` or on the People list, which is on the person. Pos and End are byte offsets
// into the source.
type Cond struct {
	Field      string
	Op         string
	Value      string
	Quoted     bool
	ID         int64
	Lo, Hi     int64
	Pos        int
	End        int
	Kind       string
	FieldLabel string
	Owner      bool
	Parts      []string
	InPerson   bool
}

// Word is a bare word or quoted phrase: title text, or the Tag of exactly that name or
// alias (RD1). It stays text in the canonical form and resolves at read time.
type Word struct {
	Text     string
	Pos, End int
}

// Person is `person:( … )` (P0-11): at least one person credited on the video, in any
// role, meets X. X holds only Person-field conditions and the person's own Tags (P0-15),
// never another Person. Pos and End span the whole bracket.
type Person struct {
	X        Node
	Pos, End int
}

func (*Or) node()     {}
func (*And) node()    {}
func (*Not) node()    {}
func (*Cond) node()   {}
func (*Word) node()   {}
func (*Person) node() {}

// Query is a parsed expression with the source it came from, which errors slice by.
type Query struct {
	Root Node
	src  string
}

// Walk calls fn for every node of n, depth first, parents before children.
func Walk(n Node, fn func(Node)) {
	fn(n)
	switch t := n.(type) {
	case *Or:
		for _, it := range t.Items {
			Walk(it, fn)
		}
	case *And:
		for _, it := range t.Items {
			Walk(it, fn)
		}
	case *Not:
		Walk(t.X, fn)
	case *Person:
		Walk(t.X, fn)
	}
}

// Conds returns every condition in n, in source order.
func Conds(n Node) []*Cond {
	var out []*Cond
	Walk(n, func(x Node) {
		if c, ok := x.(*Cond); ok {
			out = append(out, c)
		}
	})
	return out
}

// ownerOnly reports whether one condition is the owner's alone.
func (c *Cond) ownerOnly() bool {
	switch c.Field {
	case FieldMatched, FieldWatched, FieldPlays, FieldPlayed, FieldHas, FieldDecisions:
		return true
	}
	return c.Owner
}

// OwnerOnly reports whether n holds a condition only the owner may run (`matched:`,
// P0-3; the watch conditions, P0-8; a field hidden from visitors, SEC-8), anywhere — under a NOT or inside an OR
// group included.
func OwnerOnly(n Node) bool {
	for _, c := range Conds(n) {
		if c.ownerOnly() {
			return true
		}
	}
	return false
}

// NeedsIndex reports whether n reads the resolved-value index, the field-state cache or the
// change stamp, which the dirty set's drain keeps current (field-resolution.md, "Drain").
func NeedsIndex(n Node) bool {
	for _, c := range Conds(n) {
		if c.Kind != "" || c.Field == FieldUpdated || c.Field == FieldReleased || c.Field == FieldHas || c.Field == FieldDecisions {
			return true
		}
	}
	return false
}

// GoneFields returns the fields n names that are no longer in the mapping.
func GoneFields(n Node) []string {
	var out []string
	for _, c := range Conds(n) {
		switch {
		case c.Kind == KindGone && c.Field == FieldHas:
			out = append(out, c.Value) // has: names its field in the value
		case c.Kind == KindGone:
			out = append(out, c.Field)
		}
	}
	return out
}

// CheckOwner is the one owner-only check (security-perimeter.md): every entry point
// that runs or saves a query calls it with the caller's owner status. It returns an
// *Error with code CodeOwnerOnly for a non-owner query holding an owner-only condition.
func (q *Query) CheckOwner(isOwner bool) error {
	if isOwner {
		return nil
	}
	for _, c := range Conds(q.Root) {
		if c.ownerOnly() {
			return q.errAt(CodeOwnerOnly, "Part of this query is only available to the owner.", c.Pos, c.End)
		}
	}
	return nil
}
