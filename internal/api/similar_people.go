package api

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"holodex/internal/repo"
)

// Similar people API (F99, HOLODEX-696): the add/remove controls of the person page's
// "Similar to" row, which GET /people/{id} reads. Owner-gated (mounted in the requireOwner
// group). Both writes answer with the person's updated list.

// mountSimilarPeople registers the link/unlink routes.
func (h *Handlers) mountSimilarPeople(r chi.Router) {
	r.Post("/people/{id}/similar", h.linkSimilarPerson)
	r.Delete("/people/{id}/similar/{similarID}", h.unlinkSimilarPerson)
}

// linkSimilarPerson links two people. Linking twice changes nothing. 400 for a missing id
// or the person themselves, 404 if either person doesn't exist.
func (h *Handlers) linkSimilarPerson(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var body struct {
		PersonID int64 `json:"person_id"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	if body.PersonID <= 0 {
		writeError(w, http.StatusBadRequest, "person_id is required")
		return
	}
	switch err := h.repo.LinkSimilarPeople(r.Context(), id, body.PersonID); {
	case errors.Is(err, repo.ErrSelfLink):
		writeError(w, http.StatusBadRequest, err.Error())
		return
	case errors.Is(err, repo.ErrNotFound):
		writeError(w, http.StatusNotFound, "person not found")
		return
	case err != nil:
		h.fail(w, "link similar people", err)
		return
	}
	h.writeSimilarPeople(w, r, id)
}

// unlinkSimilarPerson removes a link from both people. 404 if they aren't linked.
func (h *Handlers) unlinkSimilarPerson(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	similarID, ok := urlParamID(w, r, "similarID")
	if !ok {
		return
	}
	switch err := h.repo.UnlinkSimilarPeople(r.Context(), id, similarID); {
	case errors.Is(err, repo.ErrNotFound):
		writeError(w, http.StatusNotFound, "people are not linked")
		return
	case err != nil:
		h.fail(w, "unlink similar people", err)
		return
	}
	h.writeSimilarPeople(w, r, id)
}

func (h *Handlers) writeSimilarPeople(w http.ResponseWriter, r *http.Request, id int64) {
	people, err := h.repo.SimilarPeople(r.Context(), id)
	if err != nil {
		h.fail(w, "similar people", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"similar_people": people})
}
