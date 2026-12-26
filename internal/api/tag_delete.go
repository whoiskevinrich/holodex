package api

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"holodex/internal/model"
	"holodex/internal/repo"
	"holodex/internal/tagimage"
)

// Manual tag delete (HOLODEX-657): the owner deletes a tag from the /tags Manage menu
// or the tag page. Owner-gated (mounted in the requireOwner group, like
// mountTagHierarchy).

// mountTagDelete registers DELETE /tags/{id}.
func (h *Handlers) mountTagDelete(r chi.Router) {
	r.Delete("/tags/{id}", h.deleteTag)
}

// deleteTag deletes the tag, and with ?deny=1 deny-lists its name in the same
// transaction. The image file goes afterwards, best effort: a left-behind file is
// harmless, since tag ids are never reused (AUTOINCREMENT).
func (h *Handlers) deleteTag(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	err := h.repo.DeleteTag(r.Context(), id, r.URL.Query().Get("deny") == "1")
	switch {
	case errors.Is(err, repo.ErrNotFound):
		writeError(w, http.StatusNotFound, "tag not found")
		return
	case err != nil:
		h.fail(w, "delete tag", err)
		return
	}
	if h.tagImageDir != "" {
		_ = tagimage.RemoveAll(h.tagImageDir, id)
	}
	w.WriteHeader(http.StatusNoContent)
}

// clearTagOwnerCounts drops the owner-only counts (HOLODEX-657) from a visitor's view
// of a tag.
func clearTagOwnerCounts(t *model.Tag) {
	t.MissingCount, t.TrashedCount, t.FileTaggedCount, t.TaggedPeopleCount = 0, 0, 0, 0
	t.WritebackFromPeople, t.WritebackCounts = nil, nil
}
