package api

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"holodex/internal/mapping"
	"holodex/internal/model"
	"holodex/internal/repo"
	"holodex/internal/resolver"
)

// Film entity endpoints (F56, ADR-085). Reads are public, gated on films_enabled at
// the Mount call site (unregistered entirely when off, per spec); mutations are
// owner-gated below, mirroring studios.go/mountStudioImages' split.

// mountFilms registers the owner-gated film mutations (create + the attach/detach/
// bulk-attach endpoints in film_videos.go). The public list/get/search reads are
// mounted ungated, alongside listStudios/getStudio.
func (h *Handlers) mountFilms(r chi.Router) {
	r.Post("/films", h.createFilm)
	// The owner's direct year edit (F59/HOLODEX-317). Separate from the field-decision
	// surface below because films.year is an identity column, not a resolved field.
	r.Put("/films/{id}/year", h.setFilmYear)
	// Film name-identity — alias/merge/rename over the shared spine (HOLODEX-376,
	// ADR-096 D3), the film branch of the studio/tag route config. No writeback: a
	// film's title lives in no embedded tag.
	h.mountEntityIdentity(r, identityRoutes{
		entityType: model.EnrichEntityFilm, noun: "film", respKey: "film", base: "films",
		get: func(ctx context.Context, id int64) (any, error) { return h.repo.GetFilm(ctx, id) },
	})
	r.Get("/films/{id}/near-miss", h.entityNearMiss(model.EnrichEntityFilm))
	h.mountFilmVideos(r)
	h.mountFilmDecisions(r)
	h.mountFilmStudioCascade(r)
	h.mountFilmPeopleRoles(r)
	h.mountFilmDelete(r)
}

// listFilms handles GET /films (F56): films with active-video counts, in ?sort= order.
// Public, mirroring listStudios' unfiltered posture. Unlike studios, empty films
// are never excluded -- film_videos has no prune-on-empty (see films.go's package doc).
// ?person_id=/?studio_id=/?tag_id= filter to films whose video union includes that
// entity (the films row on person/studio/tag detail pages) -- mutually exclusive
// with ?q in practice, but if both are given, ?q wins (name search, no entity join).
func (h *Handlers) listFilms(w http.ResponseWriter, r *http.Request) {
	var (
		films []model.Film
		err   error
	)
	q := r.URL.Query()
	op := "list films"
	switch {
	case strings.TrimSpace(q.Get("q")) != "":
		op = "search films"
		films, err = h.repo.SearchFilms(r.Context(), q.Get("q"), 25)
	case q.Get("person_id") != "" || q.Get("studio_id") != "" || q.Get("tag_id") != "":
		op = "list films for entity"
		films, err = h.repo.ListFilmsForEntity(r.Context(),
			int64(atoiDefault(q.Get("person_id"), 0)),
			int64(atoiDefault(q.Get("studio_id"), 0)),
			int64(atoiDefault(q.Get("tag_id"), 0)))
	default:
		// The /films list itself pages (F80); the search and entity reads above are
		// already bounded or scoped.
		p := pageFromQuery(q)
		f := repo.FilmListFilter{Sort: q.Get("sort"), Limit: p.Limit, Offset: p.Offset}
		if f.Sort == "random" {
			f.Seed = parseSeedOrRandom(q.Get("seed"))
		}
		var total int
		if films, total, err = h.repo.ListFilmsPage(r.Context(), f); err != nil {
			h.fail(w, op, err)
			return
		}
		for i := range films {
			setFilmImageURLs(&films[i])
		}
		writeJSON(w, http.StatusOK, p.envelope(films, total, nil))
		return
	}
	if err != nil {
		h.fail(w, op, err)
		return
	}
	for i := range films {
		setFilmImageURLs(&films[i])
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": films})
}

// getFilm handles GET /films/{id} (F56): the film, its resolved[] fields (record
// vocabulary), its scenes and full-film files (the two-region detail page, spec),
// the read-only inherited cast/tags/studios (set union over its videos), and the
// owner-entered credited_roles (HOLODEX-281, film_people_roles) -- kept as a
// separate field from cast so the response clearly distinguishes "appears in a
// scene" from "credited on the film itself". Public.
func (h *Handlers) getFilm(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	f, err := h.repo.GetFilm(r.Context(), id)
	if err != nil {
		h.filmLookupError(w, err)
		return
	}
	setFilmImageURLs(f)
	authorized := h.auth.authorized(r)
	// One read of the shadow serves both the resolver and the billed-cast complement.
	enrichRows, enrichErr := h.filmEnrichmentRows(r.Context(), id)
	resolved, readErr := h.resolveFilm(r.Context(), id, f, enrichRows)
	if err := errors.Join(enrichErr, readErr); err != nil && !authorized {
		h.fail(w, "get film", err)
		return
	}

	fvs, err := h.repo.FilmVideos(r.Context(), id)
	if err != nil {
		h.fail(w, "film videos", err)
		return
	}
	var watched map[int64]bool
	var decisions map[int64]*model.VideoDecisions // F91's chip, owner-only like watched
	if authorized {
		ids := make([]int64, len(fvs))
		for i, fv := range fvs {
			ids[i] = fv.Video.ID
		}
		if watched, err = h.repo.WatchedVideos(r.Context(), ids); err != nil {
			h.fail(w, "film videos", err)
			return
		}
		if decisions, err = h.videoDecisions(r.Context(), ids); err != nil {
			h.fail(w, "film videos", err)
			return
		}
	}
	titled := make([]model.Video, len(fvs))
	for i, fv := range fvs {
		titled[i] = fv.Video
	}
	if err := h.browseTitles(r.Context(), titled, authorized); err != nil {
		h.fail(w, "film videos", err)
		return
	}
	for i := range fvs {
		fvs[i].Video.Title = titled[i].Title
	}
	scenes := []repo.FilmVideo{}
	fullFilms := []repo.FilmVideo{}
	for _, fv := range fvs {
		h.setThumbnailURL(&fv.Video)
		h.setMontageURL(&fv.Video)
		fv.Video.Watched = watched[fv.Video.ID]
		fv.Video.Decisions = decisions[fv.Video.ID]
		redactFileMetadataForVisitor(&fv.Video, authorized)
		redactTagsForVisitor(fv.Video.Tags, authorized)
		if fv.IsFullFilm {
			fv.Edition = h.videoEdition(r.Context(), fv.Video.ID)
			fullFilms = append(fullFilms, fv)
		} else {
			scenes = append(scenes, fv)
		}
	}
	h.applyPartsToFilmVideos(r.Context(), scenes, fullFilms)

	cast, err := h.repo.FilmCast(r.Context(), id)
	if err != nil {
		h.fail(w, "film cast", err)
		return
	}
	tags, err := h.repo.FilmTags(r.Context(), id)
	if err != nil {
		h.fail(w, "film tags", err)
		return
	}
	studios, err := h.repo.FilmStudios(r.Context(), id)
	if err != nil {
		h.fail(w, "film studios", err)
		return
	}
	for i := range studios {
		setStudioImageURLs(&studios[i])
	}
	credited, err := h.repo.FilmPeopleRoles(r.Context(), id)
	if err != nil {
		h.fail(w, "film people roles", err)
		return
	}

	// HOLODEX-393 (F63 P0-6): the provider-link badge projection, the same
	// best-effort path person and studio take — a lookup failure logs and serves
	// the page with no badges rather than failing it.
	links, linksErr := h.externalLinksForEntity(r.Context(), model.EnrichEntityFilm, id, enrichRows)
	if linksErr != nil {
		h.log.Warn("external links for film detail", "id", id, "err", linksErr)
	}

	redactResolvedForVisitor(resolved, authorized)
	body := map[string]any{
		"film":           f,
		"resolved":       resolved,
		"scenes":         scenes,
		"full_films":     fullFilms,
		"cast":           cast,
		"tags":           tags,
		"studios":        studios,
		"credited_roles": credited,
		"external_links": links,
	}
	if authorized {
		// Billed-but-absent cast (F59/ADR-089 D2) — computed from the enrichment shadow
		// fetched above against the scene union, storing nothing. See film_cast.go.
		// Scene coverage is drawn for the owner only (SEC-21).
		body["billed_absent"], body["billed_total"] = h.filmBilledCast(r.Context(), enrichRows, cast)
	}
	if skipped := h.skippedAliases(r, model.EnrichEntityFilm, id, authorized); len(skipped) > 0 {
		body["skipped_aliases"] = skipped
	}
	writeJSON(w, http.StatusOK, body)
}

// videoEdition resolves one full-film file's edition (F60 RD6) through the same
// pure resolver GET /media/{id} uses, so the film page's pill reads exactly what
// the media page shows — container tag, filename candidate, or a standing
// decision. A film has one to a few full-film files, so the per-video reads are
// cheap; any failure degrades to an empty pill with a warning, never a 500.
func (h *Handlers) videoEdition(ctx context.Context, videoID int64) string {
	if h.mappings == nil {
		return ""
	}
	field, ok := h.mappings.Current().ByCanonical("edition")
	if !ok {
		return ""
	}
	v, extra, err := h.repo.GetVideo(ctx, videoID)
	if err != nil {
		h.log.Warn("edition: load video", "id", videoID, "err", err)
		return ""
	}
	enrichRows, err := h.repo.EnrichmentForEntity(ctx, model.EnrichEntityVideo, videoID)
	if err != nil {
		h.log.Warn("edition: enrichment", "id", videoID, "err", err)
		return ""
	}
	curRows, err := h.repo.CurationForEntity(ctx, model.EnrichEntityVideo, videoID)
	if err != nil {
		h.log.Warn("edition: curation", "id", videoID, "err", err)
		return ""
	}
	decRows, err := h.repo.DecisionsForEntity(ctx, model.EnrichEntityVideo, videoID)
	if err != nil {
		h.log.Warn("edition: decisions", "id", videoID, "err", err)
		return ""
	}
	resolved := resolver.Resolve(v, extra, enrichmentFromRows(enrichRows), curationFromRows(curRows),
		[]mapping.Field{field}, h.resolveOptions(decisionsFromRows(decRows)))
	if len(resolved) == 0 || len(resolved[0].Values) == 0 {
		return ""
	}
	return resolved[0].Values[0]
}

// createFilm handles POST /films (owner-gated): {name, year}. name is required;
// year is optional (0 = undated). A name+year collision is get-or-create, not an
// error -- returns 200 with the existing film rather than 409, since the video→film
// picker's "create new" action should be idempotent against a duplicate submit, not
// force the caller to branch on a conflict it can't usefully resolve differently.
func (h *Handlers) createFilm(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name string `json:"name"`
		Year int    `json:"year"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	name := strings.TrimSpace(body.Name)
	if name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}
	id, err := h.repo.CreateFilm(r.Context(), name, body.Year)
	status := http.StatusCreated
	switch {
	case errors.Is(err, repo.ErrFilmTrashed):
		if !h.writeTrashedConflict(w, r, id) {
			h.fail(w, "create film", err) // restored between the two reads: retryable
		}
		return
	case errors.Is(err, repo.ErrFilmExists):
		status = http.StatusOK
	case err != nil:
		h.fail(w, "create film", err)
		return
	}
	f, err := h.repo.GetFilm(r.Context(), id)
	if err != nil {
		h.fail(w, "get created film", err)
		return
	}
	setFilmImageURLs(f)
	writeJSON(w, status, map[string]any{"film": f})
}
