package api

import (
	"net/http"
	"strconv"
	"time"

	"holodex/internal/purge"
	"holodex/internal/repo"
)

// F95 (missing-videos-to-trash.md): the Trash page's rule panel and held-back list. Owner-only,
// mounted with the other Trash routes; the limit itself is written through the generic settings
// route (purge.KeyMissingAfterDays).

// heldBackItem is one missing video past the limit that carries the owner's work (P0-4).
type heldBackItem struct {
	ID           int64          `json:"id"`
	Title        string         `json:"title"`
	MissingSince time.Time      `json:"missing_since"`
	Work         repo.VideoWork `json:"work"`
}

// trashMissing answers GET /admin/trash/missing: the owner's limit in days (0 = off), the
// outlook for the next checks, Trash's grace period in days (0 = no auto-purge), and a page of
// held-back videos with what each carries.
func (h *Handlers) trashMissing(w http.ResponseWriter, r *http.Request) {
	days := 0
	if h.settings != nil {
		days, _ = strconv.Atoi(h.settings.Get(purge.KeyMissingAfterDays))
	}
	p := pageFromQuery(r.URL.Query())
	out := map[string]any{
		"days": days,
		// Rounded up, so a grace under a day still reads as a restore window, not "never".
		"grace_days": int((h.deleteGrace + 24*time.Hour - 1) / (24 * time.Hour)),
	}
	if days <= 0 {
		out["held"] = p.envelope([]heldBackItem{}, 0, nil)
		writeJSON(w, http.StatusOK, out)
		return
	}
	now := time.Now()
	outlook, err := h.repo.MissingOutlook(r.Context(), now, days)
	if err != nil {
		h.fail(w, "missing outlook", err)
		return
	}
	held, total, err := h.repo.MissingHeldBack(r.Context(), now.Add(-time.Duration(days)*24*time.Hour), p.Limit, p.Offset)
	if err != nil {
		h.fail(w, "held back", err)
		return
	}
	items := make([]heldBackItem, 0, len(held))
	for _, m := range held {
		work, err := h.repo.VideoWorkFor(r.Context(), m.ID)
		if err != nil {
			h.fail(w, "held back work", err)
			return
		}
		items = append(items, heldBackItem{ID: m.ID, Title: m.Title, MissingSince: m.MissingSince, Work: work})
	}
	out["outlook"] = outlook
	out["held"] = p.envelope(items, total, nil)
	writeJSON(w, http.StatusOK, out)
}
