package api

import (
	"context"

	"holodex/internal/mapping"
	"holodex/internal/model"
	"holodex/internal/repo"
	"holodex/internal/resolver"
)

// stampCastSetSync compares the actors row — Wc, the resolved cast after
// collapsePersonAliases — with the file's recorded cast Fc (F72 P0-7, HOLODEX-650): the
// row gets per-item on_file, file_only and a set-valued in_sync, exactly as the genres
// row does. Membership goes through repo.PersonIdentityKeys, so an alias on the file is
// the same person either way; running after collapsePersonAliases also means the
// row's values are the canonical names the People section shows. A failure only
// costs the markers: in_sync stays unknown, never "differs".
func (h *Handlers) stampCastSetSync(ctx context.Context, resolved []resolver.ResolvedField, field mapping.Field, v *model.Video) []resolver.ResolvedField {
	fileCast, known, err := h.repo.FileCast(ctx, v.ID)
	if err != nil {
		h.log.Warn("file cast for detail", "id", v.ID, "err", err)
		return resolved
	}
	if !known {
		return resolved
	}
	names := append([]string{}, fileCast...)
	if row, ok := resolvedByCanonical(resolved, field.Canonical); ok {
		for _, it := range row.Items {
			names = append(names, it.Value)
		}
	}
	ident, err := h.repo.PersonIdentityKeys(ctx, names)
	if err != nil {
		h.log.Warn("person identities for detail", "id", v.ID, "err", err)
		return resolved
	}
	return applySetSync(resolved, field, "curation", fileCast, known, ident, repo.PersonNameKey)
}

// castWritebackValues is Wc as the write sees it (F72 P0-8f): the video's resolved
// actors after collapsePersonAliases — the same names the detail's actors row shows —
// recomputed at write time so a stale dialog can never write an old cast.
func (h *Handlers) castWritebackValues(ctx context.Context, v *model.Video, extra []model.ExtraMetadata) ([]string, error) {
	rf, ok, err := h.resolvedFieldForVideo(ctx, v, extra, "actors")
	if err != nil || !ok {
		return nil, err
	}
	rows := []resolver.ResolvedField{rf}
	if err := h.collapsePersonAliases(ctx, v.ID, rows); err != nil {
		return nil, err
	}
	out := make([]string, len(rows[0].Items))
	for i, it := range rows[0].Items {
		out[i] = it.Value
	}
	return out, nil
}
