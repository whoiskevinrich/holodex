package api

import (
	"cmp"
	"context"
	"errors"
	"fmt"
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
// to tags, and everyone showing it has them. internal/repo/tag_mappings.go does the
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
	FieldKey  string          `json:"field_key"`
	MatchKind string          `json:"match_kind"`
	Value     string          `json:"value"`
	ID        int64           `json:"id"`
	Label     string          `json:"label"`
	Tags      []mappedTagView `json:"tags"`
	Tagged    int             `json:"tagged"`
}

type mappedTagView struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Blocked bool   `json:"blocked"`
	Tagged  int    `json:"tagged"`
}

func newTagMappingView(m repo.TagMapping, label string) tagMappingView {
	tags := make([]mappedTagView, len(m.Tags))
	for i, t := range m.Tags {
		tags[i] = mappedTagView(t)
	}
	return tagMappingView{
		FieldKey: m.FieldKey, MatchKind: m.MatchKind, Value: m.Value, ID: m.ID, Label: label,
		Tags: tags, Tagged: m.Tagged,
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

// tagMappingBody is a match with the tags to add to it and take off it.
type tagMappingBody struct {
	FieldKey  string   `json:"field_key"`
	MatchKind string   `json:"match_kind"`
	Value     string   `json:"value"`
	Add       []string `json:"add"`
	Remove    []int64  `json:"remove"`
	Existing  string   `json:"existing"` // PUT only: "now" | "refresh"
}

func (h *Handlers) decodeTagMapping(w http.ResponseWriter, r *http.Request) (change repo.TagMappingChange, existing string, ok bool) {
	var body tagMappingBody
	if !decodeJSON(w, r, &body) {
		return change, "", false
	}
	change = repo.TagMappingChange{
		Match: repo.TagMatch{
			FieldKey:  strings.ToLower(strings.TrimSpace(body.FieldKey)),
			MatchKind: body.MatchKind,
			Value:     strings.TrimSpace(body.Value),
		},
		Remove: body.Remove,
	}
	for _, name := range body.Add {
		change.Add = append(change.Add, strings.TrimSpace(name))
	}
	switch {
	case !change.Match.Valid():
		writeError(w, http.StatusBadRequest, "field_key, match_kind ('whole' or 'ending') and value are required")
	case slices.Contains(change.Add, ""):
		writeError(w, http.StatusBadRequest, "a tag to add needs a name")
	case !mappableFieldKey(change.Match.FieldKey):
		writeError(w, http.StatusUnprocessableEntity, "that field can't be mapped to a tag")
	default:
		return change, body.Existing, true
	}
	return change, "", false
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

// tagGainView is a repo.TagGain. ID is null for a tag the save would create.
type tagGainView struct {
	Sent     string           `json:"sent"`
	ID       *int64           `json:"id"`
	Name     string           `json:"name"`
	Gain     int              `json:"gain"`
	Already  int              `json:"already"`
	Removed  int              `json:"removed"`
	NearMiss *model.EntityRef `json:"near_miss"`
}

type tagLossView struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Lose       int    `json:"lose"`
	Keep       int    `json:"keep"`
	KeepReason string `json:"keep_reason"` // "manual" | "other" | ""
}

type outrankedView struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Lose int    `json:"lose"`
}

func tagLossViews(losses []repo.TagLoss) []tagLossView {
	out := make([]tagLossView, len(losses))
	for i, l := range losses {
		out[i] = tagLossView{ID: l.ID, Name: l.Name, Lose: l.Lose, Keep: l.Keep}
		switch {
		case l.Keep > 0 && l.KeepManual:
			out[i].KeepReason = "manual"
		case l.Keep > 0:
			out[i].KeepReason = "other"
		}
	}
	return out
}

func (h *Handlers) previewTagMapping(w http.ResponseWriter, r *http.Request) {
	change, _, ok := h.decodeTagMapping(w, r)
	if !ok || !h.drainForMapping(w, r) {
		return
	}
	c, err := h.repo.PreviewTagMapping(r.Context(), change)
	if h.writeTagMappingError(w, "preview tag mapping", err) {
		return
	}
	add := make([]tagGainView, len(c.Add))
	for i, a := range c.Add {
		add[i] = tagGainView{
			Sent: a.Sent, Name: a.Name, Gain: a.Gain, Already: a.Already, Removed: a.Removed,
			NearMiss: a.NearMiss,
		}
		if a.ID != 0 {
			add[i].ID = &a.ID
		}
	}
	outranked := make([]outrankedView, len(c.Outranked))
	for i, l := range c.Outranked {
		outranked[i] = outrankedView{ID: l.ID, Name: l.Name, Lose: l.Lose}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"matches": c.Matches, "more_specific": c.MoreSpecific, "people": c.People,
		"add": add, "remove": tagLossViews(c.Remove), "outranked": outranked,
	})
}

func (h *Handlers) putTagMapping(w http.ResponseWriter, r *http.Request) {
	change, existing, ok := h.decodeTagMapping(w, r)
	if !ok {
		return
	}
	if existing != "now" && existing != "refresh" {
		writeError(w, http.StatusBadRequest, "existing must be 'now' or 'refresh'")
		return
	}
	if !h.drainForMapping(w, r) {
		return
	}
	m, c, err := h.repo.SaveTagMapping(r.Context(), change, existing == "refresh")
	if h.writeTagMappingError(w, "save tag mapping", err) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"mapping": newTagMappingView(m, h.mappedFieldLabels(r.Context())(m.FieldKey)), "changed": c.People,
	})
}

// writeTagMappingError is writeTagResolveError for a save of several names: a refusal says
// which one. Reports whether it wrote a response.
func (h *Handlers) writeTagMappingError(w http.ResponseWriter, op string, err error) bool {
	var refused *repo.TagNameError
	if errors.Is(err, repo.ErrMappingNeedsTag) {
		writeError(w, http.StatusUnprocessableEntity, "a mapping needs at least one tag")
		return true
	}
	if errors.As(err, &refused) {
		if status, msg := tagRefusal(err); status != 0 {
			writeJSON(w, status, map[string]string{"error": msg, "tag_name": refused.Name})
			return true
		}
	}
	return h.writeTagResolveError(w, op, err)
}

func (h *Handlers) previewDeleteTagMapping(w http.ResponseWriter, r *http.Request) {
	if loss, ok := h.removeTagMapping(w, r, h.repo.PreviewDeleteTagMapping); ok {
		writeJSON(w, http.StatusOK, map[string]any{"people": loss.People, "tags": tagLossViews(loss.Tags)})
	}
}

func (h *Handlers) deleteTagMapping(w http.ResponseWriter, r *http.Request) {
	if loss, ok := h.removeTagMapping(w, r, h.repo.DeleteTagMapping); ok {
		writeJSON(w, http.StatusOK, map[string]any{"lost": loss.People})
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
		fields, resolved, err := h.resolvePersonBatch(ctx, &model.Person{ID: id}, batch)
		if err != nil {
			return nil, err
		}
		out[id] = personResolvedValueRows(fields, resolved)
	}
	return out, nil
}

// resolvePersonBatch is personResolve over batch-loaded inputs, and gives nothing when the
// promoted fields or attached keys can't be read.
func (h *Handlers) resolvePersonBatch(ctx context.Context, p *model.Person, batch entityCompletenessBatch) ([]mapping.Field, []resolver.ResolvedField, error) {
	rows := batch.enrichment[p.ID]
	fields := personFields(h.personProviders(rows))
	fields, promoted, err := h.effectiveFields(ctx, model.EnrichEntityPerson, fields, rows)
	if err != nil {
		return nil, nil, fmt.Errorf("fields for person: %w", err)
	}
	resolved := resolver.ResolveFields(resolver.NewPersonBaseline(p), enrichmentFromRows(rows),
		curationFromRows(batch.curation[p.ID]), fields, h.resolveOptions(decisionsFromRows(batch.decisions[p.ID])))
	h.markPromoted(resolved, promoted)
	resolved = h.appendAutoRegistered(ctx, rows, fields, personizeResolved(resolved))
	return fields, resolver.Derive(resolved, h.clock()), nil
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
