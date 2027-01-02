package api

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"

	"github.com/go-chi/chi/v5"

	"holodex/internal/enrich"
	"holodex/internal/fieldsource"
	"holodex/internal/model"
	"holodex/internal/registry"
	"holodex/internal/repo"
	"holodex/internal/resolver"
	"holodex/internal/thumbnail"
	"holodex/internal/writeback"
	"holodex/internal/writequeue"
)

// WriteBatchFunc is the file-write contract injected into Handlers (F28, ADR-041).
// Production wires internal/writeback.WriteBatch; tests wire a no-op or error stub.
// All fields are written in a single exiftool invocation.
type WriteBatchFunc func(ctx context.Context, path string, fields []writeback.FieldWrite) error

// SetWriteback wires the file-write function (F28, ADR-041). A nil fn disables
// the writeback endpoint (503). Called once at startup before serving.
func (h *Handlers) SetWriteback(fn WriteBatchFunc) { h.writeback = fn }

// CoverArtFunc reports whether a media file carries embedded cover art, read from the file.
type CoverArtFunc func(ctx context.Context, path string) (bool, error)

// SetCoverArtCheck wires the check that keeps the automatic poster from replacing cover art
// Holodex couldn't extract (F85 P0-7). Called once at startup before serving.
func (h *Handlers) SetCoverArtCheck(fn CoverArtFunc) { h.hasCover = fn }

// SetWriteQueue wires the durable batch-write queue (F30, ADR-048). When set, the
// writeback endpoint enqueues (202) instead of writing synchronously. Nil keeps the
// legacy synchronous behavior (204). Called once at startup before serving.
func (h *Handlers) SetWriteQueue(q *writequeue.Queue) { h.writeQueue = q }

// mountWriteback registers the owner-gated writeback endpoint. Mounted inside
// the requireOwner group set up in Mount.
func (h *Handlers) mountWriteback(r chi.Router) {
	r.Post("/media/{id}/writeback", h.writebackMedia)
	// Rollback (F48.9, ADR-067): revert every field in a completed write batch
	// to its pre-write value. batchID comes from the writeback job's activity
	// history detail line (detailLine, F48.9d) — not scoped under /media/{id}
	// since a future multi-video batch (merge propagation, F48.8) can span
	// more than one video.
	r.Post("/writeback/batches/{batchID}/revert", h.writebackRevert)
	// Job status (HOLODEX-214): the POST below returns 202 the moment the job is
	// enqueued, so the SPA needs a completion signal before it can refetch.
	// Flat like the revert route rather than under /media/{id}: the id alone
	// identifies the job.
	r.Get("/writeback/jobs/{id}", h.writebackJobStatus)
	// Batch status (HOLODEX-239, ADR-077 D3): aggregate progress across every
	// job sharing a batchID, so an N-video tag-sync's dialog polls one
	// endpoint instead of fanning out to N individual job-status calls.
	r.Get("/writeback/batches/{batchID}/status", h.writebackBatchStatus)
	// Retry / Dismiss (ADR-091, HOLODEX-323, spec R3): act on THIS video's failed
	// writeback row(s). Scoped by the {id} path param alone (never a body-supplied
	// id), so one owner session can't retry/dismiss another video's failure.
	r.Post("/media/{id}/writeback/retry", h.retryWriteback)
	r.Post("/media/{id}/writeback/dismiss", h.dismissWriteback)
}

// retryWriteback resets this video's failed writeback job(s) back to pending and
// wakes the queue (spec R3.3). A safe no-op (200, retried:false) when there is
// nothing failed to retry — mirroring GetWritebackJobStatus's "absent row" posture
// rather than 404ing on a state that just means "nothing to do."
func (h *Handlers) retryWriteback(w http.ResponseWriter, r *http.Request) {
	if h.writeQueue == nil {
		writeError(w, http.StatusServiceUnavailable, "writeback unavailable")
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	n, err := h.writeQueue.RetryFailed(r.Context(), id)
	if err != nil {
		h.fail(w, "retry writeback", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"retried": n > 0})
}

// dismissWriteback deletes this video's failed writeback row(s) without retrying
// (spec R3.4/RD2). job_runs already holds the permanent audit record for the
// failure, so this only clears the work-queue row — a safe no-op when nothing is
// failed.
func (h *Handlers) dismissWriteback(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	n, err := h.repo.DismissFailedWriteback(r.Context(), id)
	if err != nil {
		h.fail(w, "dismiss writeback", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"dismissed": n > 0})
}

// markWriteTargets stamps each field's destination file tag for the video's
// current container (HOLODEX-216), so the writeback dialog can show exactly
// where a value will land and disable a field with no mapping rather than
// offering it and silently dropping it on write. Video-only — like
// markPromoted, the API layer stamps this after resolve since the resolver
// itself is entity-generic and has no container (ADR-052). Delegates to
// writeback.ResolveForContainer — the same mapper the sync write path and the
// durable queue worker use — rather than re-deriving the image-vs-text
// dispatch here, so this preview can never disagree with what actually gets
// written.
func (h *Handlers) markWriteTargets(fields []resolver.ResolvedField, container string) {
	specs := make([]writeback.FieldValues, len(fields))
	for i, f := range fields {
		vals := f.Values
		// An owner-offered empty row (ADR-113) has no value yet, and the mapper skips a
		// valueless field. Ask it where a value *would* land, so the dialog can write
		// the Custom value typed into that row.
		// An owner-cleared row (ADR-120 D4) is written as a tag delete, so it needs
		// its target too.
		// So does a row the owner chose to keep as the empty file has it (HOLODEX-694):
		// its value equals the file's, so the dialog has nothing to write until the owner
		// picks another source. A provider pin whose value is gone stays unwritable.
		// An empty tag set row (the last tag removed while the file still has it) is
		// written as a Genre delete (ADR-110 D6), so it needs its target too. So is an
		// empty cast set row: removing everyone clears the cast tag (F72 P0-8b).
		// A poster with an image on offer but none resolved needs it as well: an image
		// Holodex holds never wins undecided, yet picking it writes it (HOLODEX-730).
		offered := len(vals) == 0 && ((!f.Multi && (f.Decision == nil || !f.Decision.Standing) &&
			registry.OffersWhenEmpty(f.Canonical)) || isClearedField(f) ||
			isKeptEmpty(f) || offersPoster(f) || (f.Multi && writeback.IsSetField(strings.ToLower(f.Canonical))))
		if offered {
			vals = []string{""}
		}
		specs[i] = writeback.FieldValues{Field: f.Canonical, Values: vals}
	}
	mapped, _ := writeback.ResolveForContainer(container, specs)
	targets := make(map[string]string, len(mapped))
	for _, m := range mapped {
		targets[m.Field] = m.TagName
	}
	for i := range fields {
		fields[i].WriteTarget = targets[fields[i].Canonical]
	}
}

// writesAutomaticPoster reports whether f writes the automatic poster image.
func writesAutomaticPoster(f writebackField) bool {
	return resolver.NormKey(f.Field) == fieldsource.LocalField && len(f.Values) > 0 &&
		strings.HasPrefix(f.Values[0], fieldsource.LocalToken(fieldsource.LocalAutomatic, ""))
}

// offersPoster reports whether f is the Poster row with an image to choose from.
func offersPoster(f resolver.ResolvedField) bool {
	return resolver.NormKey(f.Canonical) == fieldsource.LocalField &&
		slices.ContainsFunc(f.Candidates, func(c resolver.FieldCandidate) bool { return c.Value != "" })
}

// isKeptEmpty reports whether the owner chose the file's own value for a field the file is
// known to have no value for. An unknown sync state (a read-back gap) doesn't qualify: the
// dialog would claim the row matches a file nothing can read.
func isKeptEmpty(f resolver.ResolvedField) bool {
	return !f.Multi && f.Decision != nil && f.Decision.Standing &&
		f.Decision.Source == fieldsource.File && f.InSync != nil && *f.InSync
}

// markReadbackGaps stamps the owner's dialog hint (ADR-119 D4) on each gap field
// this container can write. Runs after markWriteTargets: a row with no WriteTarget is
// unwritable here, so there is no written tag to read back and nothing to hint.
func markReadbackGaps(fields []resolver.ResolvedField, gaps []writeback.ReadbackGap) {
	byCanonical := make(map[string]writeback.ReadbackGap, len(gaps))
	for _, g := range gaps {
		byCanonical[g.Canonical] = g
	}
	for i, f := range fields {
		if g, ok := byCanonical[f.Canonical]; ok && f.WriteTarget != "" {
			fields[i].ReadbackGap = &resolver.ReadbackGapHint{
				WriteTag: writeback.TagDisplayName(f.WriteTarget),
				AddOneOf: g.AddOneOf,
			}
		}
	}
}

// readbackGapView is one row of GET /owner/readback-gaps (ADR-119 D4).
type readbackGapView struct {
	Canonical string   `json:"canonical"`
	WriteTag  string   `json:"write_tag"`
	AddOneOf  []string `json:"add_one_of"`
}

// ownerReadbackGaps lists the live mapping's read-back gaps for System Activity's
// Mapping checks — the same set the startup WARN logs. Container-agnostic, so a
// field written under different tag names reads "Year / Date".
func (h *Handlers) ownerReadbackGaps(w http.ResponseWriter, r *http.Request) {
	var gaps []writeback.ReadbackGap
	if h.mappings != nil { // no mapping loaded → nothing written, nothing to read back
		gaps = writeback.ReadbackGaps(h.mappings.Current().Fields())
	}
	out := make([]readbackGapView, len(gaps))
	for i, g := range gaps {
		out[i] = readbackGapView{Canonical: g.Canonical, WriteTag: strings.Join(g.WriteTags, " / "), AddOneOf: g.AddOneOf}
	}
	writeJSON(w, http.StatusOK, out)
}

// fieldCleared reports whether the video's stored decision for canonical is an
// owner-cleared one (ADR-120 D1).
func (h *Handlers) fieldCleared(ctx context.Context, videoID int64, canonical string) (bool, error) {
	rows, err := h.repo.DecisionsForEntity(ctx, model.EnrichEntityVideo, videoID)
	if err != nil {
		return false, err
	}
	for _, d := range rows {
		if d.FieldKey == canonical {
			return fieldsource.IsCleared(d.Source, d.ManualValue), nil
		}
	}
	return false, nil
}

// isClearedField reports whether a resolved field carries a standing
// owner-cleared decision on a clearable field (ADR-120 D1/D2).
func isClearedField(f resolver.ResolvedField) bool {
	return f.Decision != nil && f.Decision.Standing && clearableFields[f.Canonical] &&
		fieldsource.IsCleared(f.Decision.Source, f.Decision.ManualValue)
}

// writebackBatchStatus reports aggregate counts (pending/running/done/failed)
// across every job enqueued under batchID (ADR-077 D3) — the progress signal
// the tag-scoped manual-sync dialog polls.
func (h *Handlers) writebackBatchStatus(w http.ResponseWriter, r *http.Request) {
	batchID := chi.URLParam(r, "batchID")
	if batchID == "" {
		writeError(w, http.StatusBadRequest, "batch id required")
		return
	}
	pending, running, done, failed, err := h.repo.GetWritebackBatchStatus(r.Context(), batchID)
	if err != nil {
		h.fail(w, "get writeback batch status", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"pending": pending, "running": running, "done": done, "failed": failed,
	})
}

// writebackJobStatus reports one queued write's state: "pending" / "running"
// while in flight, "failed" (with the error) when it gave up, "done" once the
// row is gone. Owner-gated with the rest of the writeback surface.
func (h *Handlers) writebackJobStatus(w http.ResponseWriter, r *http.Request) {
	jobID, ok := pathID(w, r)
	if !ok {
		return
	}
	status, errMsg, err := h.repo.GetWritebackJobStatus(r.Context(), jobID)
	if err != nil {
		h.fail(w, "get writeback job", err)
		return
	}
	out := map[string]any{"status": status}
	if errMsg != "" {
		out["error"] = errMsg
	}
	writeJSON(w, http.StatusOK, out)
}

// writebackField is one entry of a writebackMedia request.
type writebackField struct {
	Field  string   `json:"field"`
	Values []string `json:"values"`
	Source string   `json:"source"`
	// Clear writes an owner-cleared field as a tag delete (ADR-120 D4).
	Clear bool `json:"clear"`
	// person is the server's own (F98): the genres values written only because of an actor.
	person []string
}

// writebackMedia writes a batch of enriched field values into the media file's
// tags in a single tool pass (exiftool for MP4/mp3/flac; mkvpropedit for
// MKV/WebM — F28, ADR-041). The operator has confirmed the values in the UI.
//
// When queued (the durable path, F30/ADR-048), tag-name resolution happens
// later in the worker, so this returns 202 + job_id with no per-field outcome
// yet. On the legacy synchronous path (writeQueue == nil): if every submitted
// field is unmappable for the file's container, this returns a single 422
// naming them; a batch mixing mapped and unmapped fields instead writes the
// mappable subset and returns 200 with `written`/`skipped` naming exactly
// which is which (HOLODEX-216) — a skipped field must never read as written.
// On success one audit row per written field is inserted.
//
// The request may also carry `decisions`, the choices behind the values (HOLODEX-699). They
// are stored in the same transaction as the queue row, so either both land or neither does;
// decisions with no fields are stored alone (204).
func (h *Handlers) writebackMedia(w http.ResponseWriter, r *http.Request) {
	if h.writeback == nil && h.writeQueue == nil {
		writeError(w, http.StatusServiceUnavailable, "writeback unavailable")
		return
	}

	id, ok := pathID(w, r)
	if !ok {
		return
	}

	var body struct {
		Fields    []writebackField    `json:"fields"`
		Decisions []writebackDecision `json:"decisions"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	if len(body.Fields) == 0 && len(body.Decisions) == 0 {
		writeError(w, http.StatusBadRequest, "fields required")
		return
	}
	decisions, ok := h.readWritebackDecisions(w, r, id, body.Decisions)
	if !ok {
		return
	}
	// Tag-key fields are the worker's own derived writes and their reverts
	// (ADR-110 D3) — never something a client names.
	cleared := map[string]bool{}
	for _, f := range body.Fields {
		if f.Clear {
			cleared[f.Field] = true
		}
	}
	for _, f := range body.Fields {
		// A field cleared in this batch can't also be written a value in it: the
		// delete and the write would race for the same tag.
		if cleared[f.Field] && !f.Clear {
			writeError(w, http.StatusBadRequest, "field "+f.Field+" is both cleared and written")
			return
		}
		if strings.HasPrefix(f.Field, writeback.TagKeyFieldPrefix) {
			writeError(w, http.StatusBadRequest, "unknown field "+f.Field)
			return
		}
		// A clear deletes file tags, so it is accepted only as the write of a
		// standing owner-cleared decision (ADR-120 D4) — checked against the stored
		// decision, never the request — and only through the queue, whose worker
		// holds every delete name to writeback.ValidClearTagName.
		if f.Clear {
			if !clearableFields[f.Field] || len(f.Values) > 0 || h.writeQueue == nil {
				writeError(w, http.StatusBadRequest, "field "+f.Field+" can't be cleared here")
				return
			}
			// A decision in this request replaces the stored one.
			var standing bool
			if i := slices.IndexFunc(decisions, func(d repo.DecisionWrite) bool { return d.FieldKey == f.Field }); i >= 0 {
				standing = fieldsource.IsCleared(decisions[i].Source, decisions[i].ManualValue)
			} else {
				var cerr error
				if standing, cerr = h.fieldCleared(r.Context(), id, f.Field); cerr != nil {
					h.fail(w, "look up cleared decision", cerr)
					return
				}
			}
			if !standing {
				writeError(w, http.StatusBadRequest, "field "+f.Field+" has no cleared decision to write")
				return
			}
		}
	}

	v, extra, err := h.repo.GetVideo(r.Context(), id)
	if err != nil {
		h.videoLookupError(w, err)
		return
	}

	// The file's own cover art (a FileCoverToken, F85) is already in the file:
	// writing it is a no-op, so it never reaches the image download path.
	body.Fields = slices.DeleteFunc(body.Fields, func(f writebackField) bool {
		return resolver.NormKey(f.Field) == fieldsource.LocalField && len(f.Values) == 1 &&
			strings.HasPrefix(f.Values[0], fieldsource.File+"#")
	})

	// The automatic poster is generated for a file with no cover art, and also for one whose
	// art couldn't be extracted. Only the file can tell them apart, so ask it before replacing
	// art the owner was never shown (HOLODEX-730).
	if h.hasCover != nil && !h.posterSlotHeld(id, thumbnail.SlotFile) && slices.ContainsFunc(body.Fields, writesAutomaticPoster) {
		held, err := h.hasCover(r.Context(), v.FilePath)
		if err != nil {
			h.fail(w, "check the file for cover art", err)
			return
		}
		if held {
			writeError(w, http.StatusUnprocessableEntity,
				"The file already has cover art that Holodex can't read, so the automatic poster wasn't written. Choose ·file to keep it, or another image to replace it.")
			return
		}
	}

	// P0-10 (F50, ADR-075 RD9): a "genres" field write is sourced from the union of
	// the video's attached tags (ancestor-expanded) and the deny-list-filtered raw
	// resolved genres value, not whatever the client submitted for this field — so
	// the file's Genre tag deterministically reflects current DB state. Runs before
	// both paths below so neither can bypass it. There is only ever one meaningful
	// "genres" entry, so stop at the first match rather than recomputing per
	// duplicate if a client ever submits more than one. Uses the video already
	// loaded above rather than GenreWritebackValues' own re-fetch.
	//
	// F72 P0-8f (HOLODEX-650): an "actors" write is the cast set row's, recomputed the
	// same way from the server's resolved cast, and an empty cast clears the cast tag.
	recomputed := map[string]bool{}
	for i := 0; i < len(body.Fields); i++ {
		f := body.Fields[i]
		if !writeback.IsSetField(f.Field) {
			continue
		}
		if recomputed[f.Field] {
			// A later entry for the same set field is client data and would race the
			// recomputed one for its tag. The queued path skips it below; drop it here so
			// the synchronous path can't write it either.
			body.Fields = append(body.Fields[:i], body.Fields[i+1:]...)
			i--
			continue
		}
		recomputed[f.Field] = true
		var values []string
		var gerr error
		if f.Field == "genres" {
			values, body.Fields[i].person, gerr = h.genreWritebackValuesForVideo(r.Context(), v, extra)
		} else {
			values, gerr = h.castWritebackValues(r.Context(), v, extra)
		}
		if gerr != nil {
			h.fail(w, "compute "+f.Field+" writeback values", gerr)
			return
		}
		switch {
		case len(values) > 0:
			body.Fields[i].Values = values
		case h.writeQueue != nil:
			// An empty set still writes (ADR-110): the worker deletes the tag (and,
			// for genres, filters the other tag keys), so a video whose tags or cast
			// were all removed ends with none on file.
			body.Fields[i].Values = nil
		default:
			// Legacy synchronous path: no delete there, so an empty set is nothing
			// to write. Drop the entry rather than leave it with empty Values, which
			// the guards below would reject as a malformed batch.
			body.Fields = append(body.Fields[:i], body.Fields[i+1:]...)
			i--
		}
	}

	// HOLODEX-680: a studio is written by its canonical name, whatever spelling the
	// client sent (a Custom value is submitted as typed).
	for i, f := range body.Fields {
		if registry.Lookup(f.Field).EntityKind != registry.EntityKindStudio || len(f.Values) == 0 {
			continue
		}
		if body.Fields[i].Values, err = h.canonicalStudioNames(r.Context(), id, f.Values); err != nil {
			h.fail(w, "canonical studio name for writeback", err)
			return
		}
	}

	// The poster's and overview's choices as this write is requested: once the value is in
	// the file, the file becomes the choice unless the owner has chosen again since
	// (HOLODEX-700, HOLODEX-705).
	decided := map[string]string{}
	for _, field := range []string{fieldsource.LocalField, repo.OverviewField} {
		if !slices.ContainsFunc(body.Fields, func(f writebackField) bool { return f.Field == field }) {
			continue
		}
		if i := slices.IndexFunc(decisions, func(d repo.DecisionWrite) bool { return d.FieldKey == field }); i >= 0 {
			decided[field] = decisions[i].Source
		} else if decided[field], err = h.repo.VideoDecision(r.Context(), id, field); err != nil {
			h.fail(w, "look up "+field+" decision", err)
			return
		}
	}

	// Queued path (F30, ADR-048): when the durable queue is wired, sanitize and
	// enqueue one batch job (202). Tag-name resolution + the actual write happen in
	// the worker so the request returns immediately and writes are throttled.
	if h.writeQueue != nil {
		jobFields := make([]writequeue.JobField, 0, len(body.Fields))
		seenSet := map[string]bool{}
		for _, f := range body.Fields {
			// Only the first entry of each set field was server-computed above (empty
			// means clear); a later one is client data and would race it for the tag.
			isSet := writeback.IsSetField(f.Field)
			if isSet && seenSet[f.Field] {
				continue
			}
			seenSet[f.Field] = seenSet[f.Field] || isSet
			if f.Clear {
				jobFields = append(jobFields, writequeue.JobField{Field: f.Field, Clear: true, Source: fieldsource.Manual})
				continue
			}
			if f.Field == "" || (len(f.Values) == 0 && !isSet) {
				writeError(w, http.StatusBadRequest, "each field entry requires field and values")
				return
			}
			cleaned := enrich.SanitizeFieldValues(f.Field, f.Values)
			if len(cleaned) == 0 && !isSet {
				continue
			}
			jobFields = append(jobFields, writequeue.JobField{Field: f.Field, Values: cleaned, Source: f.Source, Person: f.person, Decided: decided[f.Field]})
		}
		if len(jobFields) == 0 && (len(body.Fields) > 0 || len(decisions) == 0) {
			writeError(w, http.StatusBadRequest, "no writable fields after sanitization")
			return
		}
		jobID, collision, enqErr := h.saveAndEnqueue(r.Context(), id, decisions, jobFields)
		if enqErr != nil {
			h.fail(w, "enqueue writeback", enqErr)
			return
		}
		if collision != nil {
			writeCollisionConflict(w, collision)
			return
		}
		if jobID == 0 {
			w.WriteHeader(http.StatusNoContent) // decisions only: nothing for the file
			return
		}
		// Spec R3.5: submitting a new write is an implicit acknowledgment of any
		// prior failure for this video, so the Metadata header shows one job's
		// worth of truth rather than a stale "couldn't write" beside a fresh
		// "writing to file". Scoped to this video only — a second video's failed
		// row is untouched. Runs AFTER Enqueue succeeds, not before: dismissing the
		// old failure first and then having Enqueue itself fail would leave neither
		// record behind — the owner would see a clean Metadata section even though
		// nothing actually wrote. Best-effort either way — a failure here must not
		// block the response for the write that already landed in the queue.
		//
		// Deliberately placed here rather than inside Queue.Enqueue/EnqueueBatch: R3.5's
		// "implicit acknowledgment" reasoning is about the owner explicitly clicking
		// "Write decisions to file" in this dialog, not about every path that happens to
		// call Enqueue — extraction auto-apply (internal/extract/process.go) and the
		// owner-resolved review flow (extract_review.go) are automated/background writes
		// the owner may not have even seen the failure notice for yet, and Revert
		// (writequeue.go) is itself a corrective action, not a fresh decision. Widening
		// this to every Enqueue caller would silently clear a failure notice the owner
		// never acknowledged — a product decision this spec didn't make, not an
		// oversight, so don't "fix" it into Queue.Enqueue.
		if _, clearErr := h.repo.DismissFailedWriteback(r.Context(), id); clearErr != nil {
			h.log.Warn("clear prior failed writeback after enqueue", "id", id, "err", clearErr)
		}
		depth, _ := h.writeQueue.Depth(r.Context())
		writeJSON(w, http.StatusAccepted, map[string]any{"job_id": jobID, "queued": depth})
		return
	}

	// Sanitize, then resolve canonical→tag-name via the shared mapper the queue
	// worker also uses (writeback.ResolveForContainer) so both agree on what is
	// writable for the container. Unmappable fields yield a single 422.
	specs := make([]writeback.FieldValues, 0, len(body.Fields))
	for _, f := range body.Fields {
		if f.Field == "" || len(f.Values) == 0 {
			writeError(w, http.StatusBadRequest, "each field entry requires field and values")
			return
		}
		if cleaned := enrich.SanitizeFieldValues(f.Field, f.Values); len(cleaned) > 0 {
			specs = append(specs, writeback.FieldValues{Field: f.Field, Values: cleaned, Source: f.Source})
		}
	}
	mapped, unmapped := writeback.ResolveForContainer(v.Container, specs)
	if len(mapped) == 0 {
		// Every field either had no mapping for this container or was empty after
		// sanitization. Name the unmapped fields so the operator can uncheck them.
		if len(unmapped) > 0 {
			writeError(w, http.StatusUnprocessableEntity,
				"fields have no tag mapping for "+v.Container+": "+strings.Join(unmapped, ", "))
		} else {
			writeError(w, http.StatusBadRequest, "no writable fields after sanitization")
		}
		return
	}
	// A mixed batch writes only the mappable subset; unmapped is carried into the
	// response below so a partial batch never reads as a full success (HOLODEX-216).

	// Single tool invocation for all fields (exiftool or mkvpropedit by extension).
	batchFields := make([]writeback.FieldWrite, len(mapped))
	for i, m := range mapped {
		batchFields[i] = writeback.FieldWrite{TagName: m.TagName, Values: m.Values, IsImage: m.IsImage}
	}
	// A local poster (F85) is copied from this video's own slot; the ledger records
	// the token of the bytes copied (writeback.md), as the queued worker does.
	staged, cleanupLocal, err := writeback.StageLocalPosters(id, batchFields)
	if err != nil {
		if errors.Is(err, writeback.ErrLocalPosterNotHeld) {
			writeError(w, http.StatusUnprocessableEntity, "the chosen poster image is not held")
			return
		}
		h.fail(w, "stage local poster", err)
		return
	}
	defer cleanupLocal()
	for i, tok := range staged {
		mapped[i].Values = []string{tok}
	}
	// As in the queued worker: an actor's tags are recorded before they reach the file (F98).
	var person []string
	writesGenres := slices.ContainsFunc(mapped, func(m writeback.Mapped) bool { return m.Field == "genres" })
	if writesGenres {
		for _, f := range body.Fields {
			person = append(person, f.person...)
		}
		if err := h.repo.MarkPersonFileTags(r.Context(), id, person); err != nil {
			h.fail(w, "record the actors' tags", err)
			return
		}
	}
	if err := h.writeback(r.Context(), v.FilePath, batchFields); err != nil {
		h.log.Warn("writeback batch failed", "id", id, "fields", len(mapped), "err", err)
		if errors.Is(err, writeback.ErrFragmentedMP4) {
			writeError(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		h.fail(w, "write to file", err)
		return
	}

	// Audit rows — one per field, only on success (ADR-041 invariant).
	for _, m := range mapped {
		joined := strings.Join(m.Values, model.MultiValueSep)
		if auditErr := h.repo.InsertWriteback(r.Context(), id, m.Field, m.TagName, joined, m.Source); auditErr != nil {
			h.log.Warn("insert writeback audit row", "id", id, "field", m.Field, "err", auditErr)
		}
	}

	if writesGenres {
		if err := h.repo.SettlePersonFileTags(r.Context(), id, person); err != nil {
			h.log.Warn("settle person file tags", "id", id, "err", err)
		}
	}

	// Re-check for embedded cover art in the (now-modified) file. This is a
	// best-effort pick-up of any image field just written (e.g. poster_url) as
	// well as any pre-existing art now detectable with the current extractor.
	// Errors are non-fatal — the writeback itself succeeded.
	if h.thumbs != nil && h.thumbs.Enabled() {
		var poster *repo.WrittenPoster
		if i := slices.IndexFunc(mapped, func(m writeback.Mapped) bool { return m.IsImage }); i >= 0 {
			poster = &repo.WrittenPoster{Decided: decided[fieldsource.LocalField], Value: mapped[i].Values[0]}
		}
		if err := h.thumbs.ReadBackCover(r.Context(), id, v.FilePath, poster); err != nil {
			h.log.Warn("post-writeback thumbnail re-extract", "id", id, "err", err)
		}
	}

	// Same post-write read-back the queued path does (ADR-073): without it this
	// branch writes the file and leaves the stored tags — the baseline `in_sync`
	// compares against — describing the pre-write file (HOLODEX-214).
	if h.refresh != nil {
		if err := h.refresh.ReExtract(r.Context(), id); err != nil {
			h.log.Warn("post-writeback re-extract", "id", id, "err", err)
		}
	}
	if i := slices.IndexFunc(mapped, func(m writeback.Mapped) bool { return m.Field == repo.OverviewField }); i >= 0 {
		h.OverviewWritten(r.Context(), id, repo.WrittenOverview{Decided: decided[repo.OverviewField], Value: mapped[i].Values[0]})
	}

	written := make([]string, len(mapped))
	for i, m := range mapped {
		written[i] = m.Field
	}
	if unmapped == nil {
		unmapped = []string{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"written": written, "skipped": unmapped})
}

// OverviewWritten makes the file a written overview's decision, once the file has been read
// back and holds the text written (HOLODEX-705). Only a provider's overview moves: a custom
// one never drifts, and a film's follows the film. Best-effort, as the read-back is.
func (h *Handlers) OverviewWritten(ctx context.Context, videoID int64, w repo.WrittenOverview) {
	name := fieldsource.Provider(w.Decided)
	if name == "" || strings.HasPrefix(name, "film:") || h.mappings == nil {
		return
	}
	f, ok := h.mappings.Current().ByCanonical(repo.OverviewField)
	if !ok {
		return
	}
	v, extra, err := h.repo.GetVideo(ctx, videoID)
	if err == nil {
		if strings.TrimSpace(resolver.FileValue(v, extra, f)) != strings.TrimSpace(w.Value) {
			return
		}
		err = h.repo.DecideWrittenOverview(ctx, videoID, w)
	}
	if err != nil {
		h.log.Warn("decide written overview", "id", videoID, "err", err)
	}
}

// writebackRevert restores every field snapshotted under batchID to its
// pre-write value (F48.9b) — one inverse writeback job per affected video,
// enqueued through the durable queue so the revert is itself snapshotted
// (F48.9c). Requires the queue; unavailable (503) in legacy synchronous mode,
// matching ADR-067's "revert is a new writeback job; it queues normally."
func (h *Handlers) writebackRevert(w http.ResponseWriter, r *http.Request) {
	if h.writeQueue == nil {
		writeError(w, http.StatusServiceUnavailable, "revert unavailable")
		return
	}
	batchID := chi.URLParam(r, "batchID")
	if batchID == "" {
		writeError(w, http.StatusBadRequest, "batch id required")
		return
	}
	jobIDs, err := h.writeQueue.Revert(r.Context(), batchID)
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			writeError(w, http.StatusNotFound, "batch not found")
			return
		}
		h.fail(w, "revert writeback batch", err)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"job_ids": jobIDs})
}
