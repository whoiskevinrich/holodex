package api

import (
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"holodex/internal/repo"
)

// Video↔tag attach/detach API (F50, ADR-075 P0-7) — the owner's media-page add/
// remove tag chips. Named "/media/{id}/tags" to match this codebase's existing
// video-resource noun (getMedia, refreshMedia, extractMedia, …), not the spec's
// "/videos/{id}/tags" shorthand. Owner-gated (mounted in the requireOwner group).

// mountVideoTags registers the attach/detach/restore routes.
func (h *Handlers) mountVideoTags(r chi.Router) {
	r.Post("/media/{id}/tags", h.attachVideoTag)
	r.Delete("/media/{id}/tags/{tagID}", h.detachVideoTag)
	r.Post("/media/{id}/tags/{tagID}/restore", h.restoreVideoTag)
}

// writeTagResolveError translates resolveOrCreateByName's tag-facing error set --
// denied (422), oversized (400), a name that collides with an existing category
// (409, ADR-078 D3), or a generic failure -- into a response, shared by
// attachVideoTag and categories.go's createOrResolveTag (which differ only in
// what happens with the resolved tag afterward: link to a video vs. return bare).
// Reports whether it wrote a response.
func (h *Handlers) writeTagResolveError(w http.ResponseWriter, op string, err error) bool {
	if err == nil {
		return false
	}
	if status, msg := tagRefusal(err); status != 0 {
		writeError(w, status, msg)
	} else {
		h.fail(w, op, err)
	}
	return true
}

// tagRefusal is the status and message for a refused tag name, or 0 for any other error.
func tagRefusal(err error) (status int, msg string) {
	switch {
	case errors.Is(err, repo.ErrTagDenied):
		return http.StatusUnprocessableEntity, "term is on the deny-list"
	case errors.Is(err, repo.ErrTagNameTooLong):
		return http.StatusBadRequest, "name is too long"
	case errors.Is(err, repo.ErrTagNameCollidesWithCategory):
		return http.StatusConflict, "that name already belongs to a category"
	}
	return 0, ""
}

// attachVideoTag resolves-or-creates a tag by name and links it to the video,
// source='manual'. 422 on a denied term, 400 on an oversized name, 409 on a
// name that collides with an existing category (ADR-078 D3) -- all three from
// the shared resolveOrCreateByName choke point -- 404 if the video doesn't exist.
func (h *Handlers) attachVideoTag(w http.ResponseWriter, r *http.Request) {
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
	tag, err := h.repo.AttachTagToVideo(r.Context(), id, name)
	if errors.Is(err, repo.ErrNotFound) {
		writeError(w, http.StatusNotFound, "video not found")
		return
	}
	if h.writeTagResolveError(w, "attach video tag", err) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tag": tag})
}

// detachVideoTag takes a tag off a video, its own or an actor's, or dismisses a suggestion
// (F102). 404 if neither the video nor an actor on it has the tag (or either id is unknown).
func (h *Handlers) detachVideoTag(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	tagID, ok := urlParamID(w, r, "tagID")
	if !ok {
		return
	}
	switch err := h.repo.DetachTagFromVideo(r.Context(), id, tagID); {
	case errors.Is(err, repo.ErrNotFound):
		writeError(w, http.StatusNotFound, "tag not attached to video")
		return
	case err != nil:
		h.fail(w, "detach video tag", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// restoreVideoTag puts back a tag taken off a video, as its actors' tag (F102 P0-6). 404 if
// it wasn't taken off.
func (h *Handlers) restoreVideoTag(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	tagID, ok := urlParamID(w, r, "tagID")
	if !ok {
		return
	}
	switch err := h.repo.RestoreTagToVideo(r.Context(), id, tagID); {
	case errors.Is(err, repo.ErrNotFound):
		writeError(w, http.StatusNotFound, "tag not taken off video")
		return
	case err != nil:
		h.fail(w, "restore video tag", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
