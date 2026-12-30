package api

import (
	"cmp"
	"context"
	"errors"
	"maps"
	"net/http"
	"slices"
	"strings"

	"github.com/go-chi/chi/v5"

	"holodex/internal/mapping"
	"holodex/internal/model"
	"holodex/internal/query"
	"holodex/internal/registry"
	"holodex/internal/repo"
	"holodex/internal/resolver"
)

// Tags from provider values (F100, HOLODEX-707): the owner maps a value on a person's page
// to a tag, and everyone showing it has the tag. internal/repo/tag_mappings.go does the
// tagging; this file has the routes, the person page's fields and the calls that settle.

// mountTagMappings registers the mapping routes, inside the requireOwner group.
func (h *Handlers) mountTagMappings(r chi.Router) {
	r.Get("/admin/tag-mappings", h.listTagMappings)
	r.Put("/admin/tag-mappings", h.putTagMapping)
	r.Post("/admin/tag-mappings/preview", h.previewTagMapping)
	r.Get("/admin/tag-mappings/{id}/delete-preview", h.previewDeleteTagMapping)
	r.Delete("/admin/tag-mappings/{id}", h.deleteTagMapping)
}

type tagMappingView struct {
	FieldKey  string     `json:"field_key"`
	MatchKind string     `json:"match_kind"`
	Value     string     `json:"value"`
	ID        int64      `json:"id"`
	Label     string     `json:"label"`
	Tag       tagRefView `json:"tag"`
	Blocked   bool       `json:"blocked"`
	Tagged    int        `json:"tagged"`
}

type tagRefView struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func newTagMappingView(m repo.TagMapping, label string) tagMappingView {
	return tagMappingView{
		FieldKey: m.FieldKey, MatchKind: m.MatchKind, Value: m.Value, ID: m.ID, Label: label,
		Tag: tagRefView{ID: m.TagID, Name: m.TagName}, Blocked: m.Blocked, Tagged: m.Tagged,
	}
}

// mappedFieldLabels names mapped fields away from any one person: the promotion's label, a
// provider's own, or the registry's.
func (h *Handlers) mappedFieldLabels(ctx context.Context) func(key string) string {
	labels := map[string]string{}
	for _, f := range h.entityTypeFields(ctx, model.EnrichEntityPerson) {
		labels[f.Canonical] = f.Label
	}
	if h.enrich != nil {
		hints := h.enrich.FieldHints(ctx)
		for _, provider := range slices.Sorted(maps.Keys(hints)) {
			for key, hint := range hints[provider] {
				labels[key] = cmp.Or(labels[key], hint.Label)
			}
		}
	}
	return func(key string) string { return cmp.Or(labels[key], registry.Lookup(key).Label) }
}

// listTagMappings lists every mapping by label, then value.
func (h *Handlers) listTagMappings(w http.ResponseWriter, r *http.Request) {
	mappings, err := h.repo.TagMappings(r.Context())
	if err != nil {
		h.fail(w, "list tag mappings", err)
		return
	}
	label := h.mappedFieldLabels(r.Context())
	out := make([]tagMappingView, len(mappings))
	for i, m := range mappings {
		out[i] = newTagMappingView(m, label(m.FieldKey))
	}
	slices.SortFunc(out, func(a, b tagMappingView) int {
		return cmp.Or(
			strings.Compare(strings.ToLower(a.Label), strings.ToLower(b.Label)),
			strings.Compare(a.FieldKey, b.FieldKey),
			strings.Compare(strings.ToLower(a.Value), strings.ToLower(b.Value)),
			strings.Compare(b.MatchKind, a.MatchKind))
	})
	writeJSON(w, http.StatusOK, out)
}

// tagMappingBody is a match with the tag to give it.
type tagMappingBody struct {
	FieldKey  string `json:"field_key"`
	MatchKind string `json:"match_kind"`
	Value     string `json:"value"`
	TagName   string `json:"tag_name"`
	Existing  string `json:"existing"` // PUT only: "now" | "refresh"
}

func (h *Handlers) decodeTagMapping(w http.ResponseWriter, r *http.Request) (match repo.TagMatch, body tagMappingBody, ok bool) {
	if !decodeJSON(w, r, &body) {
		return match, body, false
	}
	match = repo.TagMatch{
		FieldKey:  strings.ToLower(strings.TrimSpace(body.FieldKey)),
		MatchKind: body.MatchKind,
		Value:     strings.TrimSpace(body.Value),
	}
	body.TagName = strings.TrimSpace(body.TagName)
	switch {
	case !match.Valid():
		writeError(w, http.StatusBadRequest, "field_key, match_kind ('whole' or 'ending') and value are required")
	case body.TagName == "":
		writeError(w, http.StatusBadRequest, "tag_name is required")
	case !mappableFieldKey(match.FieldKey):
		writeError(w, http.StatusUnprocessableEntity, "that field can't be mapped to a tag")
	default:
		return match, body, true
	}
	return match, body, false
}

// drainForMapping brings the person index up to date, waiting for a boot drain: a match
// missing from the index would later look new, and be tagged though the owner chose to wait.
func (h *Handlers) drainForMapping(w http.ResponseWriter, r *http.Request) bool {
	if err := h.drainCompletenessStrict(r.Context()); err != nil {
		h.fail(w, "drain before tag mapping", err)
		return false
	}
	return true
}

func (h *Handlers) previewTagMapping(w http.ResponseWriter, r *http.Request) {
	match, body, ok := h.decodeTagMapping(w, r)
	if !ok || !h.drainForMapping(w, r) {
		return
	}
	c, err := h.repo.PreviewTagMapping(r.Context(), match, body.TagName)
	if h.writeTagResolveError(w, "preview tag mapping", err) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"matches": c.Matches, "already": c.Already, "more_specific": c.MoreSpecific, "removed": c.Removed,
		"to_tag": c.ToTag, "saved_to_files": c.SavedToFiles, "near_miss": c.NearMiss,
	})
}

func (h *Handlers) putTagMapping(w http.ResponseWriter, r *http.Request) {
	match, body, ok := h.decodeTagMapping(w, r)
	if !ok {
		return
	}
	if body.Existing != "now" && body.Existing != "refresh" {
		writeError(w, http.StatusBadRequest, "existing must be 'now' or 'refresh'")
		return
	}
	if !h.drainForMapping(w, r) {
		return
	}
	m, tagged, err := h.repo.SaveTagMapping(r.Context(), match, body.TagName, body.Existing == "refresh")
	if h.writeTagResolveError(w, "save tag mapping", err) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"mapping": newTagMappingView(m, h.mappedFieldLabels(r.Context())(m.FieldKey)), "tagged_now": tagged,
	})
}

func (h *Handlers) previewDeleteTagMapping(w http.ResponseWriter, r *http.Request) {
	loss, ok := h.removeTagMapping(w, r, h.repo.PreviewDeleteTagMapping)
	if !ok {
		return
	}
	reason := ""
	switch {
	case loss.Keep > 0 && loss.KeepManual:
		reason = "manual"
	case loss.Keep > 0:
		reason = "other"
	}
	writeJSON(w, http.StatusOK, map[string]any{"lose": loss.Lose, "keep": loss.Keep, "keep_reason": reason})
}

func (h *Handlers) deleteTagMapping(w http.ResponseWriter, r *http.Request) {
	if loss, ok := h.removeTagMapping(w, r, h.repo.DeleteTagMapping); ok {
		writeJSON(w, http.StatusOK, map[string]any{"lost": loss.Lose})
	}
}

func (h *Handlers) removeTagMapping(w http.ResponseWriter, r *http.Request, remove func(context.Context, int64) (repo.TagMappingLoss, error)) (loss repo.TagMappingLoss, ok bool) {
	id, ok := pathID(w, r)
	if !ok || !h.drainForMapping(w, r) {
		return loss, false
	}
	loss, err := remove(r.Context(), id)
	switch {
	case errors.Is(err, repo.ErrNotFound):
		writeError(w, http.StatusNotFound, "mapping not found")
		return loss, false
	case err != nil:
		h.fail(w, "delete tag mapping", err)
		return loss, false
	}
	return loss, true
}

// mappableFieldKey reports whether a Person field may be mapped at all, by its key: not an
// internal one, nor a known field that isn't short text (P0-1).
func mappableFieldKey(key string) bool {
	if key == "name" || strings.HasPrefix(key, model.InternalFieldPrefix) {
		return false
	}
	if !registry.IsKnown(key) {
		return true
	}
	def := registry.Lookup(key)
	return slices.Contains(personScalarFields, key) && !def.Computed && def.EntityKind == "" &&
		def.Display == registry.DisplayText && !slices.Contains(repo.AgeInputs, key)
}

// mappablePersonField is mappableFieldKey for a resolved row, whose render is known.
func mappablePersonField(rf resolver.ResolvedField) bool {
	return mappableFieldKey(rf.Canonical) && !rf.Computed && rf.EntityKind == "" &&
		(rf.Display == registry.DisplayText || rf.Display == registry.DisplayChips)
}

// linkOrDate reports whether a value is a link or a full date, which some providers send
// in a field they describe as text. Neither is offered for mapping.
func linkOrDate(v string) bool {
	lower := strings.ToLower(v)
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") {
		return true
	}
	_, isDate := query.NormValue(query.KindDate, v)
	return isDate && len(v) > len("2006") // a bare year is a value like any other
}

type tagMappingField struct {
	FieldKey string            `json:"field_key"`
	Values   []tagMappingValue `json:"values"`
}

type tagMappingValue struct {
	Value   string             `json:"value"`
	InForce int64              `json:"in_force"`
	Options []tagMappingOption `json:"options"`
}

type tagMappingOption struct {
	MatchKind string          `json:"match_kind"`
	Value     string          `json:"value"`
	Mapping   *tagMappingView `json:"mapping"`
}

// personTagMappings is what the owner's person page needs: how each value shown can be
// mapped. It also notes on the person's tags which mappings give them, and on those whether
// the owner added them too.
func (h *Handlers) personTagMappings(ctx context.Context, p *model.Person, resolved []resolver.ResolvedField) ([]tagMappingField, error) {
	mappings, err := h.repo.TagMappings(ctx)
	if err != nil {
		return nil, err
	}
	matcher := repo.NewTagMatcher(mappings)
	fallback := h.mappedFieldLabels(ctx)
	shown := map[string]string{}
	for _, rf := range resolved {
		shown[rf.Canonical] = rf.Label
	}
	label := func(key string) string { return cmp.Or(shown[key], fallback(key)) }

	out := []tagMappingField{}
	for _, rf := range resolved {
		if !mappablePersonField(rf) {
			continue
		}
		field := tagMappingField{FieldKey: rf.Canonical}
		for _, v := range rf.Values {
			if strings.TrimSpace(v) == "" || linkOrDate(v) {
				continue
			}
			value := tagMappingValue{Value: v}
			if m := matcher.InForce(rf.Canonical, v); m != nil {
				value.InForce = m.ID
			}
			for _, o := range matcher.Options(rf.Canonical, v) {
				option := tagMappingOption{MatchKind: o.MatchKind, Value: o.Value}
				if o.Mapping != nil {
					view := newTagMappingView(*o.Mapping, label(rf.Canonical))
					option.Mapping = &view
				}
				value.Options = append(value.Options, option)
			}
			field.Values = append(field.Values, value)
		}
		if len(field.Values) > 0 {
			out = append(out, field)
		}
	}

	if len(mappings) > 0 && len(p.Tags) > 0 {
		reasons, err := h.repo.MappedTagReasons(ctx, p.ID)
		if err != nil {
			return nil, err
		}
		for i := range p.Tags {
			why := reasons[p.Tags[i].ID]
			if why.Manual {
				p.Tags[i].Source = "manual"
			}
			for _, m := range why.Matches {
				p.Tags[i].MappedFrom = append(p.Tags[i].MappedFrom, model.TagMappedFrom{Label: label(m.FieldKey), Value: m.Value})
			}
		}
	}
	return out, nil
}

// personShownValues resolves the values that people's pages show, for settling
// (repo.PersonValuesFunc). It gives what the drain would index.
func (h *Handlers) personShownValues(ctx context.Context, ids []int64) (map[int64][]repo.ResolvedValue, error) {
	batch, err := h.loadEntityCompletenessBatch(ctx, model.EnrichEntityPerson, ids)
	if err != nil {
		return nil, err
	}
	out := make(map[int64][]repo.ResolvedValue, len(ids))
	for _, id := range ids {
		// The name is the only baseline field, and it can't be mapped.
		fields, resolved := h.resolvePersonBatch(ctx, &model.Person{ID: id}, batch)
		out[id] = personResolvedValueRows(fields, resolved)
	}
	return out, nil
}

// resolvePersonBatch is personResolve over batch-loaded inputs.
func (h *Handlers) resolvePersonBatch(ctx context.Context, p *model.Person, batch entityCompletenessBatch) ([]mapping.Field, []resolver.ResolvedField) {
	rows := batch.enrichment[p.ID]
	fields := personFields(h.personProviders(rows))
	fields, promoted := h.mergePromotions(ctx, model.EnrichEntityPerson, fields, rows)
	fields = h.mergeClaims(ctx, model.EnrichEntityPerson, fields)
	resolved := resolver.ResolveFields(resolver.NewPersonBaseline(p), enrichmentFromRows(rows),
		curationFromRows(batch.curation[p.ID]), fields, h.resolveOptions(decisionsFromRows(batch.decisions[p.ID])))
	h.markPromoted(resolved, promoted)
	resolved = h.appendAutoRegistered(ctx, rows, fields, personizeResolved(resolved))
	return fields, resolver.Derive(resolved, h.clock())
}

// settlePerson makes a person's mapped tags follow their page after a write that already
// committed; endWait is repo.SettlePerson's. Leaving the page doesn't stop it, and a
// failure is only logged, since the next completeness drain settles the person anyway.
func (h *Handlers) settlePerson(ctx context.Context, id int64, endWait func(repo.TagMatch) bool) {
	if err := h.repo.SettlePerson(context.WithoutCancel(ctx), id, endWait); err != nil {
		h.log.Warn("settle mapped tags", "person", id, "err", err)
	}
}

// settlePersonField is settlePerson after the owner changed one field: only that field's
// waiting matches get their tag.
func (h *Handlers) settlePersonField(ctx context.Context, id int64, field string) {
	h.settlePerson(ctx, id, func(m repo.TagMatch) bool { return strings.EqualFold(m.FieldKey, field) })
}

// settleRefreshedPerson is settlePerson after new provider data, which ends every wait.
func (h *Handlers) settleRefreshedPerson(ctx context.Context, id int64) {
	h.settlePerson(ctx, id, func(repo.TagMatch) bool { return true })
}

// settleTag lets a tag's mappings tag again once its name isn't denied. Nothing else would
// before each match's next change, so a failure is logged as an error.
func (h *Handlers) settleTag(ctx context.Context, id int64) {
	if err := h.repo.SettleTag(context.WithoutCancel(ctx), id); err != nil {
		h.log.Error("settle tag mappings", "tag", id, "err", err)
	}
}
