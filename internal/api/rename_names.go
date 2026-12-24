package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"holodex/internal/metadata"
	"holodex/internal/model"
	"holodex/internal/rename"
	"holodex/internal/resolver"
)

const (
	namesMaxBody  = 16 << 20
	namesMaxFiles = 200
	// namesMaxFileName bounds a file name in bytes: 255 UTF-16 units, the longest name NTFS holds,
	// are at most 765 bytes.
	namesMaxFileName = 765
	// namesMaxMatroska bounds one file's raw Matroska elements. Decoding them takes many times
	// their size in memory.
	namesMaxMatroska = 1 << 20

	reasonTagsTooLarge = "tags-too-large"
)

// namesFile is one file outside the library: its name, exiftool's JSON object for it and, for a
// Matroska file, its raw Info and Tags elements (base64 on the wire).
type namesFile struct {
	Filename string         `json:"filename"`
	Tags     map[string]any `json:"tags"`
	Matroska []byte         `json:"matroska,omitempty"`
}

// namesResult is one file's answer, in request order.
type namesResult struct {
	Filename          string              `json:"filename"`
	Reason            string              `json:"reason"`
	Name              string              `json:"name,omitempty"`
	TitleFromFilename bool                `json:"title_from_filename,omitempty"`
	BadName           string              `json:"bad_name,omitempty"`
	Token             string              `json:"token,omitempty"`
	Values            []string            `json:"values,omitempty"`
	Parsed            map[string][]string `json:"parsed,omitempty"`
}

// renameNames names files that aren't in the library (F86 P0-16). It reads settings and entity
// names, writes nothing and never touches the disk: a file name in the body is only text.
func (h *Handlers) renameNames(w http.ResponseWriter, r *http.Request) {
	if h.settings == nil || h.mappings == nil {
		writeError(w, http.StatusServiceUnavailable, "renaming not configured")
		return
	}
	var body struct {
		Files []namesFile `json:"files"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, namesMaxBody)).Decode(&body); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			writeError(w, http.StatusRequestEntityTooLarge, "request too large")
			return
		}
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if len(body.Files) == 0 || len(body.Files) > namesMaxFiles {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("send 1 to %d files", namesMaxFiles))
		return
	}
	for i, f := range body.Files {
		if f.Filename == "" || len(f.Filename) > namesMaxFileName || strings.ContainsAny(f.Filename, "/\\\x00") {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("file %d: not a file name", i+1))
			return
		}
	}
	_, list := h.renameTemplates()
	if len(list) == 0 {
		writeError(w, http.StatusConflict, "no rename templates are set")
		return
	}

	values := h.fileValuer(r.Context())
	delimiter, chars := h.renameDelimiter(), h.renameCharacters()
	out := make([]namesResult, len(body.Files))
	for i, f := range body.Files {
		if len(f.Matroska) > namesMaxMatroska {
			out[i] = namesResult{Filename: f.Filename, Reason: reasonTagsTooLarge}
			continue
		}
		ex := metadata.FromTags(f.Filename, f.Tags, f.Matroska)
		n, err := rename.NameFile(list, delimiter, chars, f.Filename, func(untitled string) (rename.Values, error) {
			v := &model.Video{Title: ex.Title}
			if strings.TrimSpace(v.Title) == "" {
				v.Title = untitled
			}
			return rename.LibraryNames(r.Context(), h.repo, values(v, ex.Extra))
		})
		if err != nil {
			h.fail(w, "rename names", err)
			return
		}
		out[i] = namesResult{Filename: f.Filename, Reason: n.Reason, Name: n.Name, TitleFromFilename: n.TitleFromName,
			BadName: n.BadName, Token: n.Token, Values: n.Cause, Parsed: n.Parsed}
	}
	writeJSON(w, http.StatusOK, map[string]any{"files": out})
}

// fileValuer returns a function that resolves a file's token values as the plan would once it is
// scanned: the file layer alone, with no enrichment, curation or decisions, as the tags spell them.
func (h *Handlers) fileValuer(ctx context.Context) func(v *model.Video, extra []model.ExtraMetadata) rename.Values {
	fields, _ := h.mergePromotions(ctx, model.EnrichEntityVideo, h.mappings.Current().Fields(), nil)
	fields = h.mergeClaims(ctx, model.EnrichEntityVideo, fields)
	return func(v *model.Video, extra []model.ExtraMetadata) rename.Values {
		return renameValues(resolver.Resolve(v, extra, nil, nil, fields, h.resolveOptions(nil)), nil, nil)
	}
}
