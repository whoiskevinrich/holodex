package api

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"holodex/internal/enrich"
	"holodex/internal/model"
	"holodex/internal/repo"
)

// Duplicate videos (F76, HOLODEX-521): the Videos group on the owner Duplicates page.
// Pairs are computed on demand (repo.ListVideoPairs) from two signals, a shared provider
// match and matching file facts (HOLODEX-645); the verbs are file verbs — keep
// one (the other goes to Trash and the owner's work carries over), keep both, or label
// the pair as editions or parts. Owner-gated (mounted in the requireOwner group).

func (h *Handlers) mountVideoDuplicates(r chi.Router) {
	r.Get("/owner/duplicates/videos", h.listVideoDuplicates)
	r.Get("/owner/duplicates/videos/{a}/{b}", h.compareVideoDuplicate)
	r.Post("/owner/duplicates/videos/keep", h.keepOneVideo)
	r.Post("/owner/duplicates/videos/keep-both", h.keepBothVideos)
	r.Post("/owner/duplicates/videos/label", h.labelVideoPair)
}

// videoPairSide is one file in a listed pair: enough for the row's
// "4K · 34:14 ↔ FHD · 34:12" summary.
type videoPairSide struct {
	ID       int64  `json:"id"`
	Title    string `json:"title"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
	Duration int    `json:"duration_sec"`
}

// videoPairRow's Title labels the row: the shared provider item's title, falling back to
// the first file's resolved title when the provider gave none or the pair was found by its
// file facts alone. SharedMatch and SameFacts say which signals found it (spec RD11).
type videoPairRow struct {
	Title       string        `json:"title"`
	SharedMatch bool          `json:"shared_match"`
	SameFacts   bool          `json:"same_facts"`
	A           videoPairSide `json:"a"`
	B           videoPairSide `json:"b"`
}

// listVideoDuplicates pages the pairs by ?limit/offset (HOLODEX-587), in the repo's
// stable (a, b) id order. Only the page's files are looked up. `counts` is every lane's
// pair count, as on listDuplicates, so a verdict here refreshes every tab.
func (h *Handlers) listVideoDuplicates(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	p := pageFromQuery(r.URL.Query())
	all, err := h.videoPairs(ctx)
	if err != nil {
		h.fail(w, "list video duplicates", err)
		return
	}
	counts, err := h.repo.ReviewPairCounts(ctx)
	if err != nil {
		h.fail(w, "list video duplicates", err)
		return
	}
	counts[videoLane] = len(all)
	extra := map[string]any{"counts": counts}
	pairs := pageOf(all, p)
	out := []videoPairRow{}
	if len(pairs) == 0 {
		writeJSON(w, http.StatusOK, p.envelope(out, len(all), extra))
		return
	}
	facts, titles, err := h.videoPairFacts(ctx, pairIDs(pairs))
	if err != nil {
		h.fail(w, "list video duplicates", err)
		return
	}
	side := func(id int64) videoPairSide {
		f := facts[id]
		return videoPairSide{ID: id, Title: titles[id], Width: f.Width, Height: f.Height, Duration: f.Duration}
	}
	for _, p := range pairs {
		row := videoPairRow{Title: p.Title, SharedMatch: p.SharedMatch, SameFacts: p.SameFacts,
			A: side(p.A), B: side(p.B)}
		if row.Title == "" {
			row.Title = row.A.Title
		}
		out = append(out, row)
	}
	writeJSON(w, http.StatusOK, p.envelope(out, len(all), extra))
}

// videoPairs is repo.ListVideoPairs minus the pairs whose two files already say they
// differ (spec RD6): both resolve to a part and the parts differ, or both to an edition
// and the editions differ. The labels come from the resolver, which SQL can't reach, so
// this filter sits here and every surface that asks "is this a pair" goes through it —
// the list, the lane counts, the compare panel and the verbs. Nothing is recorded, so
// clearing a label brings the pair back.
func (h *Handlers) videoPairs(ctx context.Context) ([]repo.VideoPair, error) {
	all, err := h.repo.ListVideoPairs(ctx)
	if err != nil || len(all) == 0 {
		return all, err
	}
	apart, err := h.labeledApart(ctx, pairIDs(all))
	if err != nil {
		return nil, err
	}
	out := all[:0:0]
	for _, p := range all {
		if !apart(p.A, p.B) {
			out = append(out, p)
		}
	}
	return out, nil
}

// videoPairListed is repo.VideoPairLive under the same RD6 filter as videoPairs.
func (h *Handlers) videoPairListed(ctx context.Context, a, b int64) (bool, error) {
	live, err := h.repo.VideoPairLive(ctx, a, b)
	if err != nil || !live {
		return false, err
	}
	apart, err := h.labeledApart(ctx, []int64{a, b})
	if err != nil {
		return false, err
	}
	return !apart(a, b), nil
}

// labeledApart resolves part and edition for ids and reports, per pair, whether the
// two files carry different values of either.
func (h *Handlers) labeledApart(ctx context.Context, ids []int64) (func(a, b int64) bool, error) {
	parts, err := h.fileFactFor(ctx, "part", ids)
	if err != nil {
		return nil, err
	}
	editions, err := h.fileFactFor(ctx, "edition", ids)
	if err != nil {
		return nil, err
	}
	return func(a, b int64) bool {
		return labelsDiffer(parts[a], parts[b]) || labelsDiffer(editions[a], editions[b])
	}, nil
}

// pairStillUnlabeled guards a verb against a page loaded before the two files were
// labeled apart: such a pair is no longer listed (RD6), so it answers 409 like any other
// pair that changed under the owner, and the verb never trashes Part 2 as a copy of
// Part 1. The repo's own liveness check still runs inside the verb's transaction.
func (h *Handlers) pairStillUnlabeled(ctx context.Context, w http.ResponseWriter, a, b int64) bool {
	apart, err := h.labeledApart(ctx, []int64{a, b})
	if err != nil {
		h.fail(w, "video pair labels", err)
		return false
	}
	if apart(a, b) {
		writeError(w, http.StatusConflict, "this pair has changed; reload")
		return false
	}
	return true
}

// labelsDiffer is true only when both files carry a label and the labels name different
// things: "01" and "1" are one part, "Director's Cut" and "director's cut" one edition.
// A missing label never makes two files different.
func labelsDiffer(a, b string) bool {
	a, b = strings.TrimSpace(a), strings.TrimSpace(b)
	if a == "" || b == "" {
		return false
	}
	na, errA := strconv.Atoi(a)
	nb, errB := strconv.Atoi(b)
	if errA == nil && errB == nil {
		return na != nb
	}
	return !strings.EqualFold(a, b)
}

func pairIDs(pairs []repo.VideoPair) []int64 {
	seen := map[int64]bool{}
	var ids []int64
	for _, p := range pairs {
		for _, id := range []int64{p.A, p.B} {
			if !seen[id] {
				seen[id] = true
				ids = append(ids, id)
			}
		}
	}
	return ids
}

// videoPairFacts loads the file facts and the resolved display title (what the media
// page shows — a provider title over the file's) for each id.
func (h *Handlers) videoPairFacts(ctx context.Context, ids []int64) (map[int64]repo.VideoFileFacts, map[int64]string, error) {
	facts, err := h.repo.VideoFacts(ctx, ids)
	if err != nil {
		return nil, nil, err
	}
	items := make([]model.Video, 0, len(ids))
	for _, id := range ids {
		items = append(items, model.Video{ID: id, Title: facts[id].Title})
	}
	if h.mappings != nil {
		_ = h.applyBrowseTitles(ctx, items, h.mappings.Current().Fields()) // owner-only: the stored titles do
	}
	titles := make(map[int64]string, len(items))
	for _, v := range items {
		titles[v.ID] = v.Title
	}
	return facts, titles, nil
}

// videoCompareSide is one column of the compare panel's fact table.
type videoCompareSide struct {
	repo.VideoFileFacts
	FileName string            `json:"file_name"`
	Folder   string            `json:"folder"`
	Edition  string            `json:"edition,omitempty"`
	Part     string            `json:"part,omitempty"`
	Work     repo.VideoWork    `json:"work"`
	IfKept   repo.CarryPreview `json:"if_kept"` // what moves onto this side if it is kept
	Matches  []videoMatchView  `json:"matches"` // the "Matched to" row; empty when unmatched
}

// videoMatchView is one current provider match as the "Matched to" row names it.
type videoMatchView struct {
	Provider string `json:"provider"` // display label
	Title    string `json:"title,omitempty"`
}

// matchesDiffer reports whether one provider matched the two files to different items and
// no provider matched them to the same one: the compare panel's "These files are matched to
// different items" (spec RD11). A pair that shares a match is listed as such, so a second
// provider disagreeing must not contradict its row.
func matchesDiffer(a, b []repo.VideoMatch) bool {
	differ := false
	for _, ma := range a {
		for _, mb := range b {
			if ma.Provider != mb.Provider {
				continue
			}
			if ma.ExternalID == mb.ExternalID {
				return false
			}
			differ = true
		}
	}
	return differ
}

func matchViews(ms []repo.VideoMatch) []videoMatchView {
	out := make([]videoMatchView, 0, len(ms))
	for _, m := range ms {
		out = append(out, videoMatchView{Provider: namespaceLabel(m.Provider), Title: m.Title})
	}
	return out
}

func (h *Handlers) compareVideoDuplicate(w http.ResponseWriter, r *http.Request) {
	a, ok := urlParamID(w, r, "a")
	if !ok {
		return
	}
	b, ok := urlParamID(w, r, "b")
	if !ok {
		return
	}
	ctx := r.Context()
	live, err := h.videoPairListed(ctx, a, b)
	if err != nil {
		h.fail(w, "compare video duplicate", err)
		return
	}
	if !live {
		writeError(w, http.StatusNotFound, "not a duplicate pair")
		return
	}
	facts, titles, err := h.videoPairFacts(ctx, []int64{a, b})
	if err != nil {
		h.fail(w, "compare video duplicate", err)
		return
	}
	parts, err := h.partsFor(ctx, []int64{a, b})
	if err != nil {
		h.log.Warn("compare video duplicate: parts", "err", err)
	}
	matches, err := h.repo.VideoMatches(ctx, []int64{a, b})
	if err != nil {
		h.fail(w, "compare video duplicate", err)
		return
	}
	side := func(id, other int64) (videoCompareSide, error) {
		f := facts[id]
		f.Title = titles[id]
		folder, name := splitFilePath(f.FilePath)
		s := videoCompareSide{
			VideoFileFacts: f,
			FileName:       name,
			Folder:         folder,
			Edition:        h.videoEdition(ctx, id),
			Part:           parts[id],
			Matches:        matchViews(matches[id]),
		}
		work, werr := h.repo.VideoWorkFor(ctx, id)
		if werr != nil {
			return s, werr
		}
		s.Work = work
		ifKept, perr := h.repo.PreviewCarry(ctx, id, other)
		s.IfKept = ifKept
		return s, perr
	}
	sa, err := side(a, b)
	if err != nil {
		h.fail(w, "compare video duplicate", err)
		return
	}
	sb, err := side(b, a)
	if err != nil {
		h.fail(w, "compare video duplicate", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"can_label_editions": h.labelSettable("edition"),
		"can_label_parts":    h.labelSettable("part"),
		"matches_differ":     matchesDiffer(matches[a], matches[b]),
		"a":                  sa,
		"b":                  sb,
	})
}

// splitFilePath splits a stored path into its folder and file name on the last separator
// of either kind, keeping the path's own separators — filepath would rewrite a
// forward-slash path to backslashes on a Windows host.
func splitFilePath(p string) (folder, name string) {
	i := strings.LastIndexAny(p, `/\`)
	if i < 0 {
		return "", p
	}
	return p[:i], p[i+1:]
}

// labelSettable reports whether this library's mapping declares fieldKey as a replace
// field — the same condition a manual decision on it needs (replaceField).
func (h *Handlers) labelSettable(fieldKey string) bool {
	if h.mappings == nil {
		return false
	}
	f, ok := h.mappings.Current().ByCanonical(fieldKey)
	return ok && !f.Multi && !f.Merge
}

func (h *Handlers) keepOneVideo(w http.ResponseWriter, r *http.Request) {
	var body struct {
		KeepID  int64 `json:"keep_id"`
		TrashID int64 `json:"trash_id"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	if body.KeepID <= 0 || body.TrashID <= 0 || body.KeepID == body.TrashID {
		writeError(w, http.StatusBadRequest, "keep_id and trash_id must be two distinct ids")
		return
	}
	if !h.pairStillUnlabeled(r.Context(), w, body.KeepID, body.TrashID) {
		return
	}
	carried, err := h.repo.KeepOneVideo(r.Context(), body.KeepID, body.TrashID)
	if errors.Is(err, repo.ErrVideoPairNotLive) {
		writeError(w, http.StatusConflict, "this pair has changed; reload")
		return
	}
	if err != nil {
		h.fail(w, "keep one video", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"carried": carried})
}

func (h *Handlers) keepBothVideos(w http.ResponseWriter, r *http.Request) {
	var body struct {
		IDA int64 `json:"id_a"`
		IDB int64 `json:"id_b"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	if body.IDA <= 0 || body.IDB <= 0 || body.IDA == body.IDB {
		writeError(w, http.StatusBadRequest, "id_a and id_b must be two distinct ids")
		return
	}
	if err := h.repo.DismissVideoPair(r.Context(), body.IDA, body.IDB); err != nil {
		h.fail(w, "keep both videos", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type videoLabel struct {
	ID    int64  `json:"id"`
	Value string `json:"value"`
}

// labelVideoPair labels a pair as two editions or two parts and resolves it as keep
// both (spec P0-7/8). Editions: at least one label, a blank side is left untouched.
// Parts: both required, positive whole numbers, and different.
func (h *Handlers) labelVideoPair(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Field  string       `json:"field"`
		Labels []videoLabel `json:"labels"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	if body.Field != "edition" && body.Field != "part" {
		writeError(w, http.StatusBadRequest, "field must be edition or part")
		return
	}
	if len(body.Labels) != 2 || body.Labels[0].ID <= 0 || body.Labels[1].ID <= 0 ||
		body.Labels[0].ID == body.Labels[1].ID {
		writeError(w, http.StatusBadRequest, "labels must name two distinct videos")
		return
	}
	if !h.labelSettable(body.Field) {
		writeError(w, http.StatusConflict, body.Field+" is not a settable field on this library")
		return
	}
	ctx := r.Context()
	if !h.pairStillUnlabeled(ctx, w, body.Labels[0].ID, body.Labels[1].ID) {
		return
	}
	var labels [2]repo.VideoLabel
	for i, l := range body.Labels {
		labels[i] = repo.VideoLabel{ID: l.ID, Value: enrich.SanitizeValue(l.Value)}
	}
	switch body.Field {
	case "edition":
		if labels[0].Value == "" && labels[1].Value == "" {
			writeError(w, http.StatusBadRequest, "give at least one file an edition")
			return
		}
		// A blank side that currently shows an edition was cleared by the owner: store
		// it as cleared so neither the file tag nor the filename brings it back. A blank
		// side with no edition is left untouched.
		for i := range labels {
			if labels[i].Value == "" && h.videoEdition(ctx, labels[i].ID) != "" {
				labels[i].Clear = true
			}
		}
	case "part":
		na, errA := strconv.Atoi(labels[0].Value)
		nb, errB := strconv.Atoi(labels[1].Value)
		if errA != nil || errB != nil || na <= 0 || nb <= 0 {
			writeError(w, http.StatusBadRequest, "give both files a part number")
			return
		}
		if na == nb {
			writeError(w, http.StatusBadRequest, "the two files need different part numbers")
			return
		}
		labels[0].Value, labels[1].Value = strconv.Itoa(na), strconv.Itoa(nb)
	}
	err := h.repo.LabelVideoPair(ctx, body.Field, labels)
	if errors.Is(err, repo.ErrVideoPairNotLive) {
		writeError(w, http.StatusConflict, "this pair has changed; reload")
		return
	}
	if err != nil {
		h.fail(w, "label video pair", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
