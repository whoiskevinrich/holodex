package api

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"holodex/internal/repo"
)

// Film release-year fill (F59/ADR-089 D3).
//
// `release_date` is an ordinary film scalar that resolves through the standard
// ADR-051 decision grammar. `films.year` is NOT a resolved field -- it is the other
// half of the (name, year) identity key (migration 0043) -- so it is updated as a
// *consequence* of that resolution rather than being resolved itself.
//
// Two deliberate narrowings, both recorded because each looks like a missing feature:
//
//  1. **Fill-only, never overwrite** (enforced in repo.FillFilmYear). A film's year is
//     owner-asserted at creation; rewriting it from a provider would silently change an
//     entity's identity, and could not be undone on clear because no prior value is
//     stored. Filling a blank is additive and reversible-by-construction.
//  2. **The identity write is gated, not the enrich.** ADR-089 D3 originally said a
//     collision rejects the whole apply including the enrichment rows. That over-reached
//     into the shadow store, which ADR-033 makes deliberately additive and ungated -- by
//     the time release_date is readable, those rows exist. So the enrich lands normally
//     and only the identity column is withheld, with the occupant named. The invariant
//     that actually matters is preserved: (name, year) never duplicates, and the year
//     either changes completely or not at all.

// filmReleaseYear extracts a 4-digit year from a resolved release_date value.
// Accepts the contract's preferred "YYYY-MM-DD" and a bare "YYYY"; anything else
// yields 0, which FillFilmYear treats as "nothing to do".
func filmReleaseYear(value string) int {
	value = strings.TrimSpace(value)
	if len(value) < 4 {
		return 0
	}
	year, err := strconv.Atoi(value[:4])
	if err != nil || year <= 0 {
		return 0
	}
	return year
}

// syncFilmYear fills a film's year from its currently-resolved release_date. Called
// after any mutation that can change what release_date resolves to -- enrich apply,
// enrich clear, and the per-field decision set/clear -- so the identity column
// follows the *resolved* value rather than whatever one provider happened to send.
//
// Returns a non-nil collision when the fill was withheld because another film already
// holds (name, year). That is reported to the owner, not treated as a request failure:
// the surrounding mutation already succeeded and is not being rolled back.
func (h *Handlers) syncFilmYear(ctx context.Context, id int64) *repo.FilmYearCollision {
	film, err := h.repo.GetFilm(ctx, id)
	if err != nil {
		h.log.Warn("film year sync: load film", "id", id, "err", err)
		return nil
	}
	if film.Year > 0 {
		return nil // fill-only; skip the resolve entirely.
	}

	// The fill is stored for good, so never from a date the owner may have replaced. Both
	// reads log their own failure.
	rows, err := h.filmEnrichmentRows(ctx, id)
	if err != nil {
		return nil
	}
	resolved, err := h.resolveFilm(ctx, id, film, rows)
	if err != nil {
		return nil
	}

	var year int
	for _, f := range resolved {
		if f.Canonical != "release_date" {
			continue
		}
		if len(f.Values) > 0 {
			year = filmReleaseYear(f.Values[0])
		}
		break
	}
	if year == 0 {
		return nil
	}

	collision, err := h.repo.FillFilmYear(ctx, id, year)
	if err != nil {
		h.log.Warn("film year sync: fill", "id", id, "year", year, "err", err)
		return nil
	}
	if collision != nil {
		h.log.Info("film year fill withheld: (name, year) already taken",
			"film_id", id, "year", year, "occupant_id", collision.FilmID)
	}
	return collision
}

// setFilmYear handles PUT /films/{id}/year (owner-gated) — the explicit owner edit
// behind the header's NameEditControl (F59/HOLODEX-317). Unlike syncFilmYear's
// provider-driven fill this may overwrite, because the owner is the asserting party
// (repo.SetFilmYear documents the asymmetry).
//
// A collision returns 200 with {conflict}, not 4xx: NameEditControl's onCommit
// contract distinguishes a *conflict* — a real answer the owner acts on via the
// verdict card — from a *failure*, which it renders as an inline error. Returning
// 409 here would surface "Kept this film's year unset…" as a red error string again,
// which is the exact defect this story exists to remove.
func (h *Handlers) setFilmYear(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if _, err := h.repo.GetFilm(r.Context(), id); err != nil {
		h.filmLookupError(w, err)
		return
	}
	var body struct {
		Year int `json:"year"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	if body.Year <= 0 {
		writeError(w, http.StatusBadRequest, "year must be a positive number")
		return
	}
	collision, err := h.repo.SetFilmYear(r.Context(), id, body.Year)
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			writeError(w, http.StatusNotFound, "film not found")
			return
		}
		h.fail(w, "set film year", err)
		return
	}
	if collision != nil {
		writeJSON(w, http.StatusOK, map[string]any{"conflict": collision})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"year": body.Year})
}
