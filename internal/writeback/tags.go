// Package writeback embeds enrichment values into media files via exiftool
// (F28, ADR-041). The format-mapping table (this file) and the atomic write
// function (writeback.go) are the only two public surfaces.
package writeback

// ImageTagForField returns (attachmentName, true) when the canonical field maps
// to a binary image embedded in the file — either a cover art attachment (MKV/WebM)
// or an exiftool binary tag (MP4/mp3/flac). Returns ("", false) when the field
// has no image mapping for the given container. The tag name is the attachment
// filename for MKV/WebM paths and the exiftool tag name for everything else.
func ImageTagForField(canonical, container string) (string, bool) {
	tags, ok := imageFormatMap[container]
	if !ok {
		return "", false
	}
	tag, ok := tags[canonical]
	return tag, ok
}

// imageFormatMap maps canonical image fields to their per-container embedding
// target. Matroska/WebM use the attachment filename; MP4/mp3/flac use the
// exiftool binary-write tag name.
var imageFormatMap = map[string]map[string]string{
	"Matroska": {"poster_url": "cover.jpg"},
	"WebM":     {"poster_url": "cover.jpg"},
	"MP4":      {"poster_url": "QuickTime:CoverArt"},
	"mp3":      {"poster_url": "Picture"},
	"flac":     {"poster_url": "Picture"},
}

// FieldValues is a curated canonical field plus its already-sanitized values,
// the input to ResolveForContainer (F30).
type FieldValues struct {
	Field  string
	Values []string
	Source string // provenance, recorded in the audit log
}

// Mapped is one resolved write target: a container tag name plus the values and
// provenance to write/audit. IsImage marks a binary cover-art embed; Delete
// removes the tag instead (no Values) — an empty genres write, or a tag key
// filtered to nothing (ADR-110).
type Mapped struct {
	Field   string
	TagName string
	Source  string
	Values  []string
	IsImage bool
	Delete  bool
}

// ResolveForContainer maps curated canonical fields to their per-container tag
// targets (image fields first, then text), returning the writable set and the
// canonical names that have no mapping for this container. It is the single place
// the writeback HTTP handler and the durable queue worker share so they always
// agree on what is writable (F30). Values are assumed already sanitized.
func ResolveForContainer(container string, fields []FieldValues) (mapped []Mapped, unmapped []string) {
	for _, f := range fields {
		if len(f.Values) == 0 {
			continue
		}
		if tag, ok := ImageTagForField(f.Field, container); ok {
			mapped = append(mapped, Mapped{Field: f.Field, TagName: tag, Source: f.Source, Values: f.Values, IsImage: true})
			continue
		}
		if tag, ok := TagForField(f.Field, container); ok {
			mapped = append(mapped, Mapped{Field: f.Field, TagName: tag, Source: f.Source, Values: f.Values})
			continue
		}
		unmapped = append(unmapped, f.Field)
	}
	return mapped, unmapped
}

// TagForField returns the exiftool tag name and true for the given canonical
// field in the given normalised container string (as produced by
// internal/metadata.normalizeContainer — "Matroska", "MP4", "WebM", "mp3", …).
// Returns ("", false) when no mapping is defined for the combination so the
// caller can return 422 rather than writing an unknown tag.
func TagForField(canonical, container string) (string, bool) {
	tags, ok := formatMap[container]
	if !ok {
		return "", false
	}
	tag, ok := tags[canonical]
	return tag, ok
}

// IsSetField reports whether a canonical field is written as one whole set (F72): the
// server recomputes its values at write time, and an empty set deletes the tag rather
// than being skipped — genres (the tag set row) and actors (the cast set row).
func IsSetField(canonical string) bool {
	return canonical == "genres" || canonical == "actors"
}

// formatMap is the canonical-field → exiftool-tag-name table, keyed by the
// normalised container string. Only containers that exiftool can write are
// included; unsupported containers return false from TagForField.
//
// Tag names follow exiftool conventions:
//   - Bare names (e.g. "Title") use the format's default group.
//   - Prefixed names (e.g. "QuickTime:Title") force the exact group so
//     exiftool does not write to the wrong tag in a multi-group container.
//   - MKV/Matroska tags map to the GENERAL block (target=50, level 0),
//     consistent with ADR-010.
var formatMap = map[string]map[string]string{
	"Matroska": {
		"title":             "Title",
		"original_title":    "OriginalMediaType",
		"overview":          "Comment",     // plot summary → COMMENT tag
		"tagline":           "Subtitle",    // short tagline → SUBTITLE (avoids Comment collision)
		"release_date":      "Year",        // year/date → YEAR tag
		"edition":           "Edition",     // cut → EDITION tag (F60 RD8)
		"part":              "PART_NUMBER", // ordinal → PART_NUMBER tag, read back as PartNumber (HOLODEX-389 RD5)
		"collection":        "Album",       // film/collection name → ALBUM tag, read back as Album (HOLODEX-660)
		"genres":            "Genre",
		"original_language": "Language",
		"actors":            "Artist",    // cast → ARTIST tag, comma-delimited
		"studio":            "Publisher", // production company → PUBLISHER tag
	},
	"WebM": {
		"title":             "Title",
		"overview":          "Comment",
		"tagline":           "Subtitle",
		"release_date":      "Year",
		"edition":           "Edition",
		"part":              "PART_NUMBER",
		"collection":        "Album",
		"genres":            "Genre",
		"original_language": "Language",
		"actors":            "Artist",
		"studio":            "Publisher",
	},
	"MP4": {
		"title":             "QuickTime:Title",
		"overview":          "QuickTime:Comment",
		"tagline":           "QuickTime:Description", // not Keywords: the scanner reads Keywords as tags, so a tagline there came back as tags (HOLODEX-466, ADR-110 D5)
		"release_date":      "QuickTime:Year",
		"edition":           "XMP-prism:Edition",    // no writable QuickTime edition atom; exiftool reads the XMP packet back as Edition (F60 RD8)
		"part":              "QuickTime:DiskNumber", // the iTunes `disk` atom (HOLODEX-389 RD5); a bare ordinal reads back bare
		"collection":        "QuickTime:Album",      // the iTunes `©alb` atom (HOLODEX-660); the scanner reads it back as Album
		"genres":            "QuickTime:Genre",
		"original_language": "XMP-dc:Language", // no writable QuickTime language tag; reads back as Language, like Matroska's (HOLODEX-336)
		"actors":            "QuickTime:Artist",
		"studio":            "QuickTime:Publisher",
	},
	"mp3": {
		"title":        "Title",
		"overview":     "Comment",
		"genres":       "Genre",
		"release_date": "Year",
		"actors":       "Artist",
		"studio":       "Publisher",
		"collection":   "Album",
	},
	"flac": {
		"title":             "Title",
		"overview":          "Comment",
		"genres":            "Genre",
		"release_date":      "Year",
		"original_language": "Language",
		"actors":            "Artist",
		"studio":            "Publisher",
		"collection":        "Album",
	},
}
