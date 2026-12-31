package api

import (
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"holodex/internal/repo"
)

// Person↔tag attach/detach API (F97, HOLODEX-39): the tag chips on the person page.
// Owner-gated (mounted in the requireOwner group). Mirrors video_tags.go.

// mountPersonTags registers the attach/detach routes.
func (h *Handlers) mountPersonTags(r chi.Router) {
	r.Post("/people/{id}/tags", h.attachPersonTag)
	r.Patch("/people/{id}/tags/{tagID}", h.setPersonTag)
	r.Delete("/people/{id}/tags/{tagID}", h.detachPersonTag)
}

// attachPersonTag resolves-or-creates a tag by name and links it to the person. Refusals
// are writeTagResolveError's (422 denied, 400 too long, 409 a category's name); 404 if the
// person doesn't exist.
func (h *Handlers) attachPersonTag(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var body struct {
		Name string `json:"name"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	name := strings.TrimSpace(body.Name)
	if name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}
	tag, err := h.repo.AttachTagToPerson(r.Context(), id, name)
	if errors.Is(err, repo.ErrNotFound) {
		writeError(w, http.StatusNotFound, "person not found")
		return
	}
	if h.writeTagResolveError(w, "attach person tag", err) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tag": tag})
}

// setPersonTag makes a person's tag Always or Suggested (F102 P0-1). 404 if the person
// doesn't have it.
func (h *Handlers) setPersonTag(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	tagID, ok := urlParamID(w, r, "tagID")
	if !ok {
		return
	}
	var body struct {
		Always *bool `json:"always"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	if body.Always == nil {
		writeError(w, http.StatusBadRequest, "always is required")
		return
	}
	tag, err := h.repo.SetPersonTagAlways(r.Context(), id, tagID, *body.Always)
	switch {
	case errors.Is(err, repo.ErrNotFound):
		writeError(w, http.StatusNotFound, "tag not attached to person")
		return
	case err != nil:
		h.fail(w, "set person tag", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tag": tag})
}

// detachPersonTag unlinks a tag from a person. 404 if the person doesn't have it.
func (h *Handlers) detachPersonTag(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	tagID, ok := urlParamID(w, r, "tagID")
	if !ok {
		return
	}
	switch err := h.repo.DetachTagFromPerson(r.Context(), id, tagID); {
	case errors.Is(err, repo.ErrNotFound):
		writeError(w, http.StatusNotFound, "tag not attached to person")
		return
	case err != nil:
		h.fail(w, "detach person tag", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
