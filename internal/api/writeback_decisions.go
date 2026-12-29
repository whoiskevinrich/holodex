package api

import (
	"context"
	"net/http"

	"holodex/internal/fieldsource"
	"holodex/internal/mapping"
	"holodex/internal/repo"
	"holodex/internal/resolver"
	"holodex/internal/writequeue"
)

// writebackDecision is one choice sent along with a writeback request (HOLODEX-699).
type writebackDecision struct {
	Field string `json:"field"`
	decisionBody
}

// readWritebackDecisions validates a writeback request's decisions exactly as the decision
// PUT does, without storing any. It writes the error itself and returns ok=false.
func (h *Handlers) readWritebackDecisions(w http.ResponseWriter, r *http.Request, id int64, in []writebackDecision) ([]repo.DecisionWrite, bool) {
	if len(in) == 0 {
		return nil, true
	}
	if h.writeQueue == nil {
		writeError(w, http.StatusServiceUnavailable, "writeback queue unavailable")
		return nil, false
	}
	if !h.decisionTargetLive(w, r, id) {
		return nil, false
	}
	out := make([]repo.DecisionWrite, 0, len(in))
	seen := map[string]bool{}
	for _, d := range in {
		field, ok := h.replaceField(w, d.Field)
		if !ok {
			return nil, false
		}
		if seen[field.Canonical] {
			writeError(w, http.StatusBadRequest, "field "+field.Canonical+" is decided twice")
			return nil, false
		}
		seen[field.Canonical] = true
		if d.Override || d.StudioID != 0 {
			writeError(w, http.StatusBadRequest, "override and studio_id can't be used here")
			return nil, false
		}
		key := resolver.NormKey(field.Canonical)
		manual, ok := validateDecisionBody(w, d.decisionBody, key, key == fieldsource.LocalField)
		if !ok || !h.videoDecisionAllowed(w, r, id, field, d.decisionBody) {
			return nil, false
		}
		out = append(out, repo.DecisionWrite{FieldKey: field.Canonical, Source: d.Source, ManualValue: manual})
	}
	return out, true
}

// saveAndEnqueue stores the decisions and queues the write in one transaction, after the same
// composite-key collision gates the decision PUT runs (HOLODEX-270/271), then re-derives the
// links and the served poster. No fields queues nothing and returns job id 0.
func (h *Handlers) saveAndEnqueue(ctx context.Context, id int64, decisions []repo.DecisionWrite, fields []writequeue.JobField) (int64, *repo.VideoCollision, error) {
	var title, studio *repo.DecisionWrite
	parts := repo.PartLookup(h.partsFor)
	for i := range decisions {
		switch d := &decisions[i]; {
		case d.FieldKey == "title" && d.Source == fieldsource.Manual:
			title = d
		case d.FieldKey == "studio":
			studio = d
		case d.FieldKey == "part":
			parts = h.partsWith(id, resolver.Decision{Source: d.Source, ManualValue: d.ManualValue})
		}
	}

	var rc *relinkContext
	var names []string
	if studio != nil {
		var err error
		field := mapping.Field{Canonical: "studio"}
		if f, ok := h.mappings.Current().ByCanonical("studio"); ok {
			field = f
		}
		if rc, names, err = h.resolveProposedStudioNames(ctx, id, field, studio.Source, studio.ManualValue); err != nil {
			return 0, nil, err
		}
	}
	var check func() (*repo.VideoCollision, error)
	switch {
	case title != nil && studio != nil:
		check = func() (*repo.VideoCollision, error) {
			return h.repo.FindTitleStudioCollision(ctx, id, title.ManualValue, names, parts)
		}
	case title != nil:
		check = func() (*repo.VideoCollision, error) {
			return h.repo.FindTitleCollision(ctx, id, title.ManualValue, parts)
		}
	case studio != nil:
		check = func() (*repo.VideoCollision, error) { return h.repo.FindStudioCollision(ctx, id, names, parts) }
	}

	jobID, collision, err := h.writeQueue.EnqueueWithDecisions(ctx, id, fields, decisions, check)
	if err != nil || collision != nil {
		return 0, collision, err
	}
	for _, d := range decisions {
		if d.FieldKey == "studio" {
			h.relinkStudiosWithContext(ctx, id, rc, names)
			continue
		}
		h.relinkIfEntity(ctx, id, d.FieldKey)
		h.presentIfPoster(ctx, id, d.FieldKey)
	}
	return jobID, nil, nil
}
