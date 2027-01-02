package api

import (
	"cmp"
	"context"
	"maps"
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

// queryFields is the catalogue of queryable fields: the owner's mapping and promotions,
// less anything that isn't a value to compare. Nothing outside it is indexed or compiled.
// A field named like a built-in condition (studio) is listed for has: only (F90 P0-2):
// `studio:` stays the built-in condition, so its values are never indexed or offered.
func (h *Handlers) queryFields(ctx context.Context) query.Fields {
	out := MappedQueryFields(h.mappings)
	// After the mapping: a promotion replaces a mapped field of the same key at resolve
	// time (mergePromotions), so it does here too.
	h.addPromotedQueryFields(ctx, out)
	return out
}

// MappedQueryFields is the catalogue without promotions, for a caller with only the
// mapping, such as the stdio search tool, which parses with it so it can refuse what needs
// the index by name.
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

// FilterFields is the filterable mapped fields a filter can read (F20.4, F20.5): those with
// indexed winning values, and studio, which follows the video's link. A technical file field
// is left out for everyone, as it is hidden from visitors (SEC-8).
func FilterFields(m *mapping.Store) []mapping.Field {
	if m == nil {
		return nil
	}
	var out []mapping.Field
	for _, f := range m.Current().Filterable() {
		spec, ok := queryFieldSpec(f)
		if f.Canonical == query.FieldStudio || (ok && !spec.OwnerOnly && !query.IsBuiltin(f.Canonical)) {
			out = append(out, f)
		}
	}
	return out
}

// NewMappedFilter is the filter for one value of a FilterFields field. A value the field
// can't hold matches nothing.
func NewMappedFilter(f mapping.Field, value string) repo.MappedFilter {
	if f.Canonical != query.FieldStudio {
		spec, _ := queryFieldSpec(f)
		value, _ = query.NormValue(spec.Kind, value)
	}
	return repo.MappedFilter{Field: f.Canonical, Value: value}
}

// QueryFields and DrainForQuery are what the in-process HTTP search tool uses to parse
// and answer index-reading conditions as /media does (F90 P0-9): the full catalogue,
// promotions included, and the drain before the read.
func (h *Handlers) QueryFields(ctx context.Context) query.Fields { return h.queryFields(ctx) }

func (h *Handlers) DrainForQuery(ctx context.Context, expr query.Node, mapped ...repo.MappedFilter) {
	h.drainForFilter(ctx, expr, "", nil, mapped...)
}

// ShowTitles puts each video's shown title over the one stored from its file, for the
// in-process MCP tools. The title field's browse setting is about cards, so it isn't asked.
// After an error the titles may be the stored ones, which only the owner may see.
func (h *Handlers) ShowTitles(ctx context.Context, items []model.Video) error {
	if h.mappings == nil {
		return nil
	}
	if f, ok := h.mappings.Current().ByCanonical("title"); ok {
		f.Browse = true
		return h.applyBrowseTitles(ctx, items, []mapping.Field{f})
	}
	return nil
}

// promotedVideoFields is the owner's promoted video fields that hold a value and aren't
// already in mapped, in promotion order, for Media's Fields control (F90 P0-3).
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

// addPromotedQueryFields adds the owner's video and Person promotions (P0-13), read as
// they stand, so a key a provider starts sending is searchable once promoted and one
// that is un-promoted is an unknown field again. Each becomes the field mergePromotions
// resolves it as, with the same label and render fold from the provider hints, and goes
// through queryFieldSpec's exclusions like a mapped field.
func (h *Handlers) addPromotedQueryFields(ctx context.Context, out query.Fields) {
	var hints map[string]map[string]repo.ProviderFieldHint
	if h.enrich != nil {
		hints = h.enrich.FieldHints(ctx)
	}
	providers := slices.Sorted(maps.Keys(hints))
	for _, et := range []struct{ entity, prefix string }{
		{model.EnrichEntityVideo, ""},
		{model.EnrichEntityPerson, query.PersonFieldPrefix},
	} {
		promos, err := h.repo.PromotionsForEntityType(ctx, et.entity)
		if err != nil {
			h.log.Warn("promotions for query fields", "entity_type", et.entity, "err", err)
			continue
		}
		for _, p := range promos {
			key := strings.ToLower(strings.TrimSpace(p.FieldKey))
			if key == "" || strings.HasPrefix(key, model.InternalFieldPrefix) || registry.IsKnown(key) {
				continue
			}
			label, render := p.Label, p.Render
			for _, ns := range providers {
				if label != "" && render != "" {
					break
				}
				if hint, ok := lookupHint(hints, ns, key); ok {
					label, render = cmp.Or(label, hint.Label), cmp.Or(render, hint.Render)
				}
			}
			render = registry.NormalizeDisplay(render)
			f := mapping.Field{Canonical: key, Label: label, Display: render, Multi: render == registry.DisplayChips}
			// An excluded promotion still replaces a mapped field of its key at resolve.
			if spec, ok := queryFieldSpec(f); ok {
				out[et.prefix+key] = spec
			} else {
				delete(out, et.prefix+key)
			}
		}
	}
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
// the compiled `age`, plus every other field whose values can be mapped to a tag (F100),
// auto-registered ones included (field-resolution.md, "A person's winning values get a
// sibling index").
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
	out := resolvedValueRows(specs, resolved)
	for _, rf := range resolved {
		if _, ok := specs[rf.Canonical]; (ok && !query.IsBuiltin(rf.Canonical)) || !mappablePersonField(rf) {
			continue
		}
		for _, v := range rf.Values {
			if norm, ok := query.NormValue(query.KindText, v); ok {
				out = append(out, repo.ResolvedValue{FieldKey: rf.Canonical, Norm: norm, Value: v})
			}
		}
	}
	return out
}

// drainForFilter brings the index and the change stamp up to date before a read that
// depends on them, a visitor's included: the one exception to "visitors never drain". An
// enriched sort reads the field-state cache (F90 P0-4) and missing_facet the missing-facet
// store, so both drain too; both are owner-only. A mapped-field filter reads the index.
func (h *Handlers) drainForFilter(ctx context.Context, expr query.Node, sort string, missingFacets []string, mapped ...repo.MappedFilter) {
	if len(mapped) > 0 || sort == "updated_desc" || sort == "updated_asc" || wantsCompleteness(sort, missingFacets) || (expr != nil && query.NeedsIndex(expr)) {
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
	fields := h.queryFields(r.Context())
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
	fields[query.PersonTag] = query.FieldSpec{Label: "Tag"} // the grammar's own (P0-15)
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

// queryPersonTags handles GET /query/person-tags?q=: the Tags `tag:` suggests inside
// `person:( … )`, each with its people count (P0-15). Open to visitors, who see a person's
// Tags and /tags' counts anyway.
func (h *Handlers) queryPersonTags(w http.ResponseWriter, r *http.Request) {
	tags, err := h.repo.QueryPersonTags(r.Context(), r.URL.Query().Get("q"), 20)
	if err != nil {
		h.fail(w, "query person tags", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tags": tags})
}

// queryFieldValues handles GET /query/values?field=&q=: a text field's existing values. A
// field this reader can't name, or whose values aren't worth listing, offers none.
func (h *Handlers) queryFieldValues(w http.ResponseWriter, r *http.Request) {
	field := r.URL.Query().Get("field")
	spec, ok := h.queryFields(r.Context())[field]
	listable := ok && !query.IsBuiltin(field) && !strings.HasPrefix(field, query.PersonFieldPrefix) && (spec.Kind == query.KindText || spec.Kind == query.KindList) &&
		registry.Lookup(field).Display != "long_text"
	isOwner := h.auth.authorized(r)
	if !listable || (spec.OwnerOnly && !isOwner) {
		writeJSON(w, http.StatusOK, map[string]any{"values": []string{}})
		return
	}
	values, err := h.repo.ResolvedFieldValues(r.Context(), field, r.URL.Query().Get("q"), h.filmsEnabled, !isOwner, 20)
	if err != nil {
		h.fail(w, "query field values", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"values": values})
}
