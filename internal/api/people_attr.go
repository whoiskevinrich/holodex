package api

import (
	"context"
	"net/url"
	"strings"

	"holodex/internal/model"
	"holodex/internal/query"
	"holodex/internal/registry"
	"holodex/internal/resolver"
)

// F101: the People list filtered by one value of one attribute. The two tests below pick the
// values a person's page offers as links and also guard the request, so a link is never
// refused, and a refusal tells a visitor nothing about this library (security-perimeter.md,
// SEC-16).

const maxAttrValueBytes = 1000

// filterableKey reports whether people can be filtered by a field. It reads the code's own
// registry alone, never the library.
func filterableKey(key string) bool {
	return key != "" && mappableFieldKey(key) && !registry.HiddenFromVisitors(key)
}

// filterableValue is a value as the index stores it; ok is false for one people can't be
// filtered by: blank, a link, a full date or too long.
func filterableValue(v string) (norm string, ok bool) {
	if len(v) > maxAttrValueBytes || linkOrDate(strings.TrimSpace(v)) {
		return "", false
	}
	return query.NormValue(query.KindText, v)
}

// attrFilterFromQuery reads `attr` and `value`: an empty key when neither is given, and ok
// false unless both are, once each, and usable.
func attrFilterFromQuery(q url.Values) (key, norm string, ok bool) {
	attrs, values := q["attr"], q["value"]
	if len(attrs)+len(values) == 0 {
		return "", "", true
	}
	if len(attrs) != 1 || len(values) != 1 {
		return "", "", false
	}
	key = strings.ToLower(strings.TrimSpace(attrs[0]))
	if !filterableKey(key) {
		return "", "", false
	}
	if norm, ok = filterableValue(values[0]); !ok {
		return "", "", false
	}
	return key, norm, true
}

// markFilterable stamps each of a person's resolved rows with its filterable values.
func markFilterable(resolved []resolver.ResolvedField) {
	for i := range resolved {
		rf := &resolved[i]
		if !mappablePersonField(*rf) || !filterableKey(rf.Canonical) {
			continue
		}
		for _, v := range rf.Values {
			if _, ok := filterableValue(v); ok {
				rf.Filterable = append(rf.Filterable, v)
			}
		}
	}
}

// peopleIndexCurrent drains dirty people, a visitor's request included, and reports whether
// none is left (SEC-17): person_resolved_values may otherwise still hold a value the owner
// removed. Only people are drained, so a video that can't be scored doesn't matter. During
// the boot re-score the request doesn't queue behind it, and people it has already reached
// are enough.
func (h *Handlers) peopleIndexCurrent(ctx context.Context) bool {
	if !h.bootDrain.Load() {
		if err := h.drainCompletenessStrict(ctx, model.EnrichEntityPerson); err != nil {
			h.log.Warn("drain people for an attribute filter", "err", err)
			return false
		}
	}
	dirty, err := h.repo.PeopleDirty(ctx)
	if err != nil {
		h.log.Warn("drain people for an attribute filter", "err", err)
	}
	return !dirty
}

// attrLabel is the name an attribute has on the page of the first listed person with the
// value; "" with no such person. It never reads a promotion or a provider's declaration
// directly, which would name a field no page shows (SEC-19).
func (h *Handlers) attrLabel(ctx context.Context, key, norm string) (string, error) {
	id, err := h.repo.FirstPersonWithValue(ctx, key, norm)
	if err != nil || id == 0 {
		return "", err
	}
	batch, err := h.loadEntityCompletenessBatch(ctx, model.EnrichEntityPerson, []int64{id})
	if err != nil {
		return "", err
	}
	_, resolved, err := h.resolvePersonBatch(ctx, &model.Person{ID: id}, batch)
	if err != nil {
		return "", err
	}
	rf, _ := resolvedByCanonical(resolved, key)
	return rf.Label, nil
}
