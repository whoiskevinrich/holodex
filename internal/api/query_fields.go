package api

import (
	"cmp"
	"context"
	"net/http"
	"slices"
	"strings"

	"holodex/internal/mapping"
	"holodex/internal/model"
	"holodex/internal/query"
	"holodex/internal/registry"
	"holodex/internal/repo"
	"holodex/internal/resolver"
)

// Mapped fields in queries (F89 P0-6, SEC-8; field-resolution.md, "Which fields").

// queryFields is the catalogue of queryable fields: the owner's mapping, less anything
// that isn't a value to compare. Nothing outside it is indexed or compiled. A field named
// like a built-in condition (studio) is listed for has: only (F90 P0-2): `studio:` stays
// the built-in condition, so its values are never indexed or offered.
func (h *Handlers) queryFields() query.Fields {
	return MappedQueryFields(h.mappings)
}

// MappedQueryFields is queryFields for a caller with only the mapping, such as the stdio
// search tool, which parses with it so it can refuse what needs the index by name.
func MappedQueryFields(m *mapping.Store) query.Fields {
	out := query.Fields{query.FieldReleased: {
		Kind:      query.KindDate,
		OwnerOnly: registry.HiddenFromVisitors(query.ReleaseDateKey),
	}}
	addPersonQueryFields(out)
	if m == nil {
		return out
	}
	for _, f := range m.Current().Fields() {
		if spec, ok := queryFieldSpec(f); ok {
			out[f.Canonical] = spec
		}
	}
	return out
}

// QueryFields and DrainForQuery are what the in-process HTTP search tool uses to parse
// and answer index-reading conditions as /media does (F90 P0-9): the full catalogue,
// promotions included, and the drain before the read.
func (h *Handlers) QueryFields(ctx context.Context) query.Fields { return h.parseFields(ctx) }

func (h *Handlers) DrainForQuery(ctx context.Context, expr query.Node) {
	h.drainForFilter(ctx, expr, "")
}

// parseFields is queryFields plus every field the owner promoted on videos (F44) that holds a
// value, as has-only entries (F90 P0-2): has: may name them, their values are never indexed
// or compared, and a promotion's own label wins. The drain already caches their presence.
func (h *Handlers) parseFields(ctx context.Context) query.Fields {
	out := h.queryFields()
	for _, f := range h.promotedVideoFields(ctx, out) {
		out[f.Key] = query.FieldSpec{Kind: query.KindText, Label: f.Label, HasOnly: true}
	}
	return out
}

// promotedVideoFields is the owner's promoted video fields that hold a value and aren't
// already in mapped, in promotion order.
func (h *Handlers) promotedVideoFields(ctx context.Context, mapped query.Fields) []filterField {
	var out []filterField
	merged, promoted := h.mergePromotions(ctx, model.EnrichEntityVideo, nil, nil)
	for _, f := range merged {
		if _, ok := mapped[f.Canonical]; ok || !promoted[f.Canonical] || !holdsValue(f) {
			continue
		}
		l := f.Label
		if l == "" {
			l = registry.Lookup(f.Canonical).Label
		}
		out = append(out, filterField{f.Canonical, l})
	}
	return out
}

// addPersonQueryFields adds the Person fields `person:( … )` may name (P0-11), keyed
// under query.PersonFieldPrefix: those the person index stores, by the same exclusions,
// plus `age`, the one computed field with a SQL rewrite. A computed field without one
// stays out, so it is an unknown field (field-resolution.md, "Computed fields").
func addPersonQueryFields(out query.Fields) {
	for _, f := range personFields(nil) {
		if spec, ok := queryFieldSpec(f); ok {
			out[query.PersonFieldPrefix+f.Canonical] = spec
		}
	}
	age := registry.Lookup(query.FieldAge)
	out[query.PersonFieldPrefix+query.FieldAge] = query.FieldSpec{
		Kind: query.KindNumber, Label: age.Label, OwnerOnly: registry.HiddenFromVisitors(query.FieldAge),
	}
}

func queryFieldSpec(f mapping.Field) (query.FieldSpec, bool) {
	def := registry.Lookup(f.Canonical)
	if !holdsValue(f) {
		return query.FieldSpec{}, false
	}
	spec := query.FieldSpec{Kind: query.KindText, Label: f.Label, OwnerOnly: registry.HiddenFromVisitors(f.Canonical)}
	if spec.Label == "" {
		spec.Label = def.Label
	}
	switch {
	case def.QueryKind != "":
		spec.Kind = def.QueryKind
	case f.Multi || f.Merge:
		spec.Kind = query.KindList
	}
	return spec, true
}

// holdsValue reports whether a mapped field carries a value the owner reads, rather than an
// internal `_` key, a computed field or an image (field-resolution.md, "Which fields").
func holdsValue(f mapping.Field) bool {
	def := registry.Lookup(f.Canonical)
	display := f.Display
	if display == "" {
		display = def.Display
	}
	return !strings.HasPrefix(f.Canonical, "_") && !def.Computed && display != "image_url"
}

// resolvedValueRows is what one video's resolve puts in the index.
func resolvedValueRows(fields query.Fields, resolved []resolver.ResolvedField) []repo.ResolvedValue {
	var out []repo.ResolvedValue
	for _, r := range resolved {
		spec, ok := fields[r.Canonical]
		if !ok || query.IsBuiltin(r.Canonical) {
			continue
		}
		for _, v := range r.Values {
			if norm, ok := query.NormValue(spec.Kind, v); ok {
				out = append(out, repo.ResolvedValue{FieldKey: r.Canonical, Norm: norm, Value: v})
			}
		}
	}
	return out
}

// personResolvedValueRows is what one person's resolve puts in the person index: its
// queryable Person fields, by the same exclusions as the video index, plus the inputs of
// the compiled `age` (field-resolution.md, "A person's winning values get a sibling index").
func personResolvedValueRows(fields []mapping.Field, resolved []resolver.ResolvedField) []repo.ResolvedValue {
	specs := query.Fields{}
	for _, f := range fields {
		if spec, ok := queryFieldSpec(f); ok {
			specs[f.Canonical] = spec
		}
	}
	for _, input := range repo.AgeInputs {
		if _, ok := specs[input]; !ok {
			specs[input] = query.FieldSpec{Kind: query.KindDate}
		}
	}
	return resolvedValueRows(specs, resolved)
}

// drainForFilter brings the index and the change stamp up to date before a read that
// depends on them, a visitor's included: the one exception to "visitors never drain".
func (h *Handlers) drainForFilter(ctx context.Context, expr query.Node, sort string) {
	if sort == "updated_desc" || sort == "updated_asc" || (expr != nil && query.NeedsIndex(expr)) {
		h.drainCompleteness(ctx)
	}
}

// The groups of GET /query/fields, which the help lists in turn (handoff, "the search help").
const (
	fieldGroupVideo   = "video"   // the grammar's built-ins
	fieldGroupPerson  = "person"  // Person fields, inside person:( … )
	fieldGroupLibrary = "library" // the owner's mapped video fields
)

// queryFieldList handles GET /query/fields: every field this reader may name, built from
// the catalogue the parser takes, so the help can't drift from it (P0-12). Each Person
// field carries how many people it is known for, for owner and visitor alike. A visitor
// is never offered an owner-only field, nor its coverage (SEC-8).
func (h *Handlers) queryFieldList(w http.ResponseWriter, r *http.Request) {
	type row struct {
		Field     string `json:"field"`
		Label     string `json:"label,omitempty"`
		Kind      string `json:"kind,omitempty"`
		Group     string `json:"group"`
		OwnerOnly bool   `json:"owner_only,omitempty"`
		// Known and Of: the people with a value, out of the people credited on a video.
		Known *int `json:"known,omitempty"`
		Of    *int `json:"of,omitempty"`
	}
	isOwner := h.auth.authorized(r)
	fields := h.queryFields()
	// The person index is a cache the drain keeps. The owner's read drains it first; a
	// visitor reads it as it stands, since a share barely moves and visitors don't drain
	// outside a query that needs the index.
	if isOwner {
		h.drainCompleteness(r.Context())
	}
	// Best-effort: the list still serves suggestions and help without the shares.
	known, of, err := h.repo.PersonFieldCoverage(r.Context(), h.clock())
	if err != nil {
		h.log.Warn("person field coverage", "err", err)
		known = nil
	}
	out := []row{}
	for _, field := range query.Builtins() {
		owner := query.BuiltinOwnerOnly(field) || (field == query.FieldReleased && fields[field].OwnerOnly)
		if owner && !isOwner {
			continue
		}
		out = append(out, row{Field: field, Group: fieldGroupVideo, OwnerOnly: owner})
	}
	for key, spec := range fields {
		if query.IsBuiltin(key) || (spec.OwnerOnly && !isOwner) {
			continue
		}
		rw := row{Field: key, Label: spec.Label, Kind: spec.Kind, Group: fieldGroupLibrary, OwnerOnly: spec.OwnerOnly}
		if name, ok := strings.CutPrefix(key, query.PersonFieldPrefix); ok {
			rw.Field, rw.Group = name, fieldGroupPerson
			if known != nil {
				n := known[name]
				rw.Known, rw.Of = &n, &of
			}
		}
		out = append(out, rw)
	}
	slices.SortFunc(out, func(a, b row) int {
		return cmp.Or(strings.Compare(a.Group, b.Group), strings.Compare(a.Field, b.Field))
	})
	writeJSON(w, http.StatusOK, map[string]any{"fields": out})
}

// queryFieldValues handles GET /query/values?field=&q=: a text field's existing values. A
// field this reader can't name, or whose values aren't worth listing, offers none.
func (h *Handlers) queryFieldValues(w http.ResponseWriter, r *http.Request) {
	field := r.URL.Query().Get("field")
	spec, ok := h.queryFields()[field]
	listable := ok && !query.IsBuiltin(field) && !strings.HasPrefix(field, query.PersonFieldPrefix) && (spec.Kind == query.KindText || spec.Kind == query.KindList) &&
		registry.Lookup(field).Display != "long_text"
	if !listable || (spec.OwnerOnly && !h.auth.authorized(r)) {
		writeJSON(w, http.StatusOK, map[string]any{"values": []string{}})
		return
	}
	values, err := h.repo.ResolvedFieldValues(r.Context(), field, r.URL.Query().Get("q"), h.filmsEnabled, 20)
	if err != nil {
		h.fail(w, "query field values", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"values": values})
}
