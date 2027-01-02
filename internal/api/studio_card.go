package api

import (
	"net/http"

	"holodex/internal/model"
)

// StudioCard is the studio hover-card payload (HOLODEX-653), the studio sibling of
// PersonCard: the recognition cues a studio chip needs to draw its floating card
// without the detail read's resolved field list. Absent facts are absent keys.
type StudioCard struct {
	ID            int64               `json:"id"`
	Ref           string              `json:"ref"`
	Name          string              `json:"name"`
	DisplayName   string              `json:"display_name,omitempty"`
	VideoCount    int                 `json:"video_count"`
	FilmCount     int                 `json:"film_count"`
	Aliases       []string            `json:"aliases,omitempty"`
	ExternalLinks []ExternalLink      `json:"external_links,omitempty"`
	LogoURL       string              `json:"logo_url,omitempty"`
	IconURL       string              `json:"icon_url,omitempty"`
	ImageHalo     map[string][]string `json:"image_halo,omitempty"`
}

// getStudioCard handles GET /studios/{id}/card. It reuses resolveStudio — the same
// pipeline the studio page runs — so the card's display spelling can never drift
// from the page.
func (h *Handlers) getStudioCard(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	s, err := h.repo.GetStudio(ctx, id)
	if err != nil {
		h.studioLookupError(w, err)
		return
	}
	setStudioImageURLs(s)
	card := StudioCard{
		ID: s.ID, Ref: model.Ref(model.KindStudio, s.ID), Name: s.Name, VideoCount: s.VideoCount,
		LogoURL: s.LogoURL, IconURL: s.IconURL, ImageHalo: s.ImageHalo,
	}
	for _, a := range s.Aliases {
		card.Aliases = append(card.Aliases, a.Alias)
	}
	if h.filmsEnabled {
		n, err := h.repo.CountFilmsForStudio(ctx, id)
		if err != nil {
			h.log.Warn("film count for studio card", "id", id, "err", err)
		} else {
			card.FilmCount = n
		}
	}

	resolved, _, readErr := h.studioResolved(r, id, s, false)
	if readErr != nil && !h.auth.authorized(r) {
		h.fail(w, "studio card", readErr)
		return
	}
	for _, f := range resolved {
		// The resolved spelling is the display name when a standing decision picks
		// something other than the canonical column (F60 RD9).
		if f.Canonical == "name" {
			if v := firstValue(f); v != "" && v != s.Name {
				card.DisplayName = v
			}
		}
	}

	links, err := h.externalLinksForEntity(ctx, model.EnrichEntityStudio, id, nil)
	if err != nil {
		h.log.Warn("external links for studio card", "id", id, "err", err)
	} else {
		card.ExternalLinks = links
	}

	// Private, matching the person card.
	w.Header().Set("Cache-Control", "private, max-age=300")
	writeJSON(w, http.StatusOK, card)
}
