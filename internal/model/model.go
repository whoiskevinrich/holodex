// Package model holds the core domain types shared across layers.
package model

import (
	"strings"
	"time"
)

// MaxNameLen bounds a stored entity name/alias/tag (F23.1, generalized by ADR-075
// item 11) — generous for any real name while keeping the row and the FTS term
// sane. One constant shared by every layer that validates a name (the rename/alias
// HTTP handlers, resolveOrCreateByName's tag-creation choke point) so the cap can't
// drift between them.
const MaxNameLen = 200

// Thumbnail pipeline states stored in Video.ThumbnailState (ADR-009). The empty
// string is the zero value, meaning "never attempted". Centralized here so the
// repo (SQL), the thumbnail pipeline, and the API agree on one vocabulary.
const (
	ThumbnailNone      = ""
	ThumbnailEmbedded  = "embedded"  // Tier 1: extracted from container cover art
	ThumbnailGenerated = "generated" // Tier 2: extracted frame via ffmpeg
	// ThumbnailUploaded is retired (F85): an owner image is a poster source slot,
	// not a pipeline state. Kept only so the boot slot backfill can recognise and
	// convert a pre-F85 row (media-ingest.md "Upgrade").
	ThumbnailUploaded = "uploaded"
	ThumbnailFailed   = "failed" // last attempt errored; retried by startup sweep
)

// HasThumbnailImage reports whether a thumbnail state implies an image exists on
// disk (and thus a serving URL can be offered).
func HasThumbnailImage(state string) bool {
	return state == ThumbnailEmbedded || state == ThumbnailGenerated || state == ThumbnailUploaded
}

// VideoDecisions is a video's decisions-left summary (F91): how many fields still wait on the
// owner, and its provider link state ("linked", "unlinked" or "dismissed").
type VideoDecisions struct {
	Left int    `json:"left"`
	Link string `json:"link"`
}

// Video is one indexed media file. file metadata is the source of truth; this
// record is a rebuildable cache of it (ADR-003/004).
type Video struct {
	ID       int64  `json:"id"`
	FilePath string `json:"file_path"` // canonical absolute path (ADR-011)
	FileSize int64  `json:"file_size,omitempty"`
	Title    string `json:"title"`
	Duration int    `json:"duration_sec"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
	// Stream/container details from ffprobe (F12.4). Empty/zero until a file has
	// been (re)indexed after migration 0003.
	VideoCodec  string     `json:"video_codec,omitempty"`
	AudioCodec  string     `json:"audio_codec,omitempty"`
	BitrateKbps int        `json:"bitrate_kbps,omitempty"`
	Container   string     `json:"container,omitempty"`
	RecordedAt  *time.Time `json:"recorded_at,omitempty"`
	IndexedAt   time.Time  `json:"indexed_at"`
	FileMtime   time.Time  `json:"file_mtime"`
	// ContentFP is the sampled content fingerprint that identifies the file
	// across a move or rename (F79). Empty = not computed; stored as NULL.
	ContentFP string `json:"-"`
	Active    bool   `json:"-"`

	// ThumbnailState is the cover-image pipeline state (ADR-009): "" (none yet),
	// "embedded", "generated", "uploaded" (F52), or "failed". Internal bookkeeping —
	// the API exposes ThumbnailURL and PosterUploaded instead.
	ThumbnailState string `json:"-"`
	// ThumbnailURL is the serving URL, set by the API layer when an image exists.
	ThumbnailURL string `json:"thumbnail_url,omitempty"`
	// PosterURL is the larger detail-page poster tier's serving URL (F53,
	// HOLODEX-253), computed by the API layer alongside ThumbnailURL. It always
	// resolves to a valid image once ThumbnailURL does — the route falls back to
	// the thumbnail-tier bytes until a poster-tier derivative has been generated.
	PosterURL string `json:"poster_url,omitempty"`
	// PosterUploaded reports whether the owner's upload slot holds an image (F52,
	// F85) — set on the detail read only, to show a "Remove" action.
	PosterUploaded bool `json:"poster_uploaded,omitempty"`
	// MontageURL is the hover montage's serving URL (F83, HOLODEX-578), set by the
	// API layer only when the file exists, so a card never requests a missing one.
	MontageURL string `json:"montage_url,omitempty"`
	// Part is this file's resolved ordinal within a multi-file media (HOLODEX-389
	// RD9) — stamped by the API layer on every list/summary payload (like
	// ThumbnailURL), not a column: its baseline is a container tag in video_metadata
	// and the pure resolver is the only thing that may merge it.
	Part string `json:"part,omitempty"`

	People []Person `json:"people,omitempty"`
	Tags   []Tag    `json:"tags,omitempty"`
	// Enriched is the owner-only enriched count (F90 P0-4): how many fields a declared
	// provider contributed to, for the Table view's Enriched column. Absent for a visitor.
	Enriched *int `json:"enriched,omitempty"`
	// Decisions is the owner-only decisions-left summary (F91) for the card chip and the To
	// decide column. Absent for a visitor.
	Decisions *VideoDecisions `json:"decisions,omitempty"`
	// Watched is the owner's watched mark (F89 P0-9), stamped by the API layer for the
	// owner only, so a visitor's payload never carries it (SEC-10).
	Watched bool `json:"watched,omitempty"`
}

type Person struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	VideoCount int    `json:"video_count,omitempty"`
	// DisplayName is the spelling a standing decision on `name` selects (F60 RD9,
	// HOLODEX-378) — a provider's spelling or the owner's custom one. Populated on
	// search results (the row must show what matched), the people list, and the
	// video-detail and film Cast grids (HOLODEX-461); omitted elsewhere, and the person detail page
	// reads the resolved `name` field instead. Name stays canonical
	// on every payload: pickers send it back for linking, and it is the
	// identity / alias / writeback truth.
	DisplayName string `json:"display_name,omitempty"`
	// HeadshotVersion is the headshot image id (== its ?v= cache-buster) on the
	// people-list read, so the list avatar URL changes when the headshot does (e.g.
	// after enrichment) instead of serving the stale cached image (F25.29). 0 = no
	// headshot (the placeholder is served). Omitted on the detail read (which carries
	// the full image set).
	HeadshotVersion int64 `json:"headshot_version,omitempty"`
	// PosterVersion mirrors HeadshotVersion for the poster role (F55 P0-6) — independent
	// of HeadshotVersion, since a person can have one role without the other. 0 = no
	// poster (the placeholder is served).
	PosterVersion int64 `json:"poster_version,omitempty"`
	// Aliases are owner-curated alternate names (F23, ADR-036), each searchable.
	// Populated only on the person-detail read; omitted (nil) elsewhere.
	Aliases []PersonAlias `json:"aliases,omitempty"`
	// Tags are the person's own tags (F97), name-ordered. Person-detail read only.
	Tags []Tag `json:"tags,omitempty"`
	// Role is the video_people link role ('actor' | 'director') this person holds on
	// the video being read (HOLODEX-272). Populated only on a video's People list —
	// a video_people row is scoped to one role, so a dual-role attachment surfaces as
	// two Person entries sharing the same ID. Omitted elsewhere (people-list, person
	// detail), same convention as HeadshotVersion/PosterVersion above.
	Role string `json:"role,omitempty"`
	// Enriched is the owner-only enriched count (F90); see Video.Enriched.
	Enriched *int `json:"enriched,omitempty"`
}

// EntityAlias is one alternate name for a named entity — person, studio, or tag —
// stored in the shared entity_aliases spine (F43, ADR-061). The id gives the UI and the
// delete endpoint a stable handle.
type EntityAlias struct {
	ID    int64  `json:"id"`
	Alias string `json:"alias"`
	// Source is the provider namespace that supplied this name, empty for one the owner
	// typed (F58, ADR-088 D2). It is provenance, not privilege: nothing filters on it,
	// search and scan routing are blind to it, and the UI uses it only to badge the chip.
	// A name from a provider is as real an alias as one the owner typed.
	Source string `json:"source,omitempty"`
}

// PersonAlias is the person-entity alias (F23, ADR-036): the shared EntityAlias
// shape under its original name, so the F23 person model and endpoints read unchanged.
type PersonAlias = EntityAlias

// EntityRef is the minimal identity of a named entity — id, name, and active-video
// count — that Person/Studio/Tag all satisfy (F43 S5, ADR-061). Used by the near-miss
// review queue to carry both sides of a possible-duplicate pair and the editor
// soft-warning's look-alike, without pulling the full per-entity payload.
type EntityRef struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	VideoCount int    `json:"video_count,omitempty"`
	// PeopleCount is Tag.PeopleCount, on a tag ref in a near-miss or review pair (F97).
	PeopleCount int `json:"people_count,omitempty"`
	// Year disambiguates a film ref (HOLODEX-376): two films may legitimately share a
	// title, so a review pair / near-miss / picker row needs it to be tellable apart.
	// Zero for every other kind.
	Year int `json:"year,omitempty"`
}

// Person image roles (F25, ADR-038). The three "core" roles are single-slot per
// person (one headshot, one banner, one poster); "extra" is the unbounded-but-
// capped gallery. Centralized here so the migration's partial unique index, the
// repo, the personimage placeholder resolver, and the API agree on one vocabulary.
const (
	PersonImageHeadshot = "headshot" // 1:1 portrait — the default avatar
	PersonImageBanner   = "banner"   // 16:9 wide header
	PersonImagePoster   = "poster"   // 2:3 tall poster
	PersonImageExtra    = "extra"    // gallery item (no single-slot constraint)
)

// Person image sources (F25, ADR-038): how a stored image arrived, for provenance.
const (
	PersonImageSourceUpload     = "upload"     // owner-uploaded file
	PersonImageSourceEnrichment = "enrichment" // fetched from a metadata provider asset
	PersonImageSourcePromoted   = "promoted"   // copied from a gallery item into a core slot
)

// CorePersonImageRole reports whether a role is a single-slot core role (not the
// gallery). The empty string and unknown roles are not core.
func CorePersonImageRole(role string) bool {
	switch role {
	case PersonImageHeadshot, PersonImageBanner, PersonImagePoster:
		return true
	default:
		return false
	}
}

// ValidPersonImageRole reports whether role is one of the four known roles —
// the enum every request value is validated against (never a filesystem path).
func ValidPersonImageRole(role string) bool {
	return CorePersonImageRole(role) || role == PersonImageExtra
}

// PersonImage is one stored image for a person (F25, ADR-038). The bytes live on
// disk; this is the metadata index. Version mirrors the id and drives the
// cache-busting `?v=` on serving URLs (a replaced core slot gets a new id → new
// version → the browser re-fetches past the immutable cache).
type PersonImage struct {
	ID        int64     `json:"id"`
	Role      string    `json:"role"`
	Source    string    `json:"source"`
	Version   int64     `json:"version"` // == ID; the ?v= cache-buster
	Width     int       `json:"width"`
	Height    int       `json:"height"`
	SortOrder int       `json:"sort_order"`
	CreatedAt time.Time `json:"created_at"`
}

// PersonImageSet is the person-detail read model for images (F25, ADR-038): which
// core roles are filled (with their version for the `?v=` URL) and the ordered
// gallery image ids. The frontend builds /people/{id}/image/{role}?v={version} for
// filled roles and falls back to the themed placeholder for empty ones. Roles is
// always non-nil so it serializes as {} not null.
type PersonImageSet struct {
	Roles   map[string]PersonImageSlot `json:"roles"`
	Gallery []PersonImage              `json:"gallery"`
}

// PersonImageSlot is one filled core role: present=true with the version that
// busts the cache. An absent role is simply missing from PersonImageSet.Roles.
// Locked reports that the owner set this image (upload or promoted), so enrichment
// keeps it (F33/ADR-049) — the same rule as LockedCoreRoles; the owner view marks it.
type PersonImageSlot struct {
	Present bool  `json:"present"`
	Version int64 `json:"version"`
	Locked  bool  `json:"locked"`
}

// TagSourcePerson is Tag.Source on a tag that a video has only from its actors, as one of
// their Always tags (F102). Every other source is a video_tags row's.
const TagSourcePerson = "person"

type Tag struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	VideoCount int    `json:"video_count,omitempty"`
	// Aliases are owner-curated alternate names (F43, ADR-061), each searchable.
	// Populated on the tag-detail read (GetTag); omitted on the /tags list (HOLODEX-589).
	Aliases []EntityAlias `json:"aliases,omitempty"`
	// ParentTagID is the broader tag this tag sits under, or nil at the root
	// (F50, ADR-075 D1) — a strict one-parent tree, no DAG.
	ParentTagID *int64 `json:"parent_tag_id,omitempty"`
	// ParentName is that parent's name, set on the /tags list only — the Table view's
	// Parent column (F82). The detail read has Ancestors instead.
	ParentName string `json:"parent_name,omitempty"`
	// ImageVersion is the tag's owner-uploaded poster image's row id (F82), 0 for none;
	// the api layer turns it into ImageURL. Set on the /tags list and the detail read.
	ImageVersion int64  `json:"-"`
	ImageURL     string `json:"image_url,omitempty"`
	// Ancestors is this tag's ancestor chain, root-first (F50, ADR-075 D1
	// P1-3) — the tag-detail breadcrumb. Populated only on the tag-detail
	// read (GetTag); omitted on the /tags list, which has no per-row use
	// for it.
	Ancestors []string `json:"ancestors,omitempty"`
	// Children is this tag's direct children only, name-ordered (not the full
	// descendant subtree, HOLODEX-259) — the downward counterpart to Ancestors.
	// Populated only on the tag-detail read (GetTag); omitted on the /tags list.
	Children []EntityRef `json:"children,omitempty"`
	// Categories is this tag's category memberships, name-ordered (HOLODEX-259,
	// ADR-078) — the tag-side view of category_tags, symmetric to
	// Category.Tags. Populated only on the tag-detail read (GetTag); omitted
	// on the /tags list.
	Categories []EntityRef `json:"categories,omitempty"`
	// Source is this tag's provenance on the one video it was read alongside —
	// "file" / "manual" / "provider:<name>" (F50, ADR-075 D3), or TagSourcePerson.
	// Owner only. Populated only on Video.Tags (attachAssociations); empty on the /tags list and tag-detail reads,
	// which have no single video context for a per-link column to describe. On a person's
	// tag it is only ever "manual": the owner added a tag that MappedFrom also gives.
	Source string `json:"source,omitempty"`
	// Always and SavedFromPeople are a person's tag's setting (F102): whether it is on every
	// video that credits them as an actor, and whether the tag's actor switch then saves it to
	// those files. Owner only, on a person's tags.
	Always          *bool `json:"always,omitempty"`
	SavedFromPeople *bool `json:"saved_from_people,omitempty"`
	// MappedFrom is the values whose mappings give this tag to the one person it was read
	// alongside (F100). Owner only, on GET /people/{id}.
	MappedFrom []TagMappedFrom `json:"mapped_from,omitempty"`
	// TagMappingCount is how many value mappings give this tag (F100), and TagMappingOnlyCount
	// how many of them give no other. Owner only, on GET /tags/{id}; absent when 0.
	TagMappingCount     int `json:"tag_mapping_count,omitempty"`
	TagMappingOnlyCount int `json:"tag_mapping_only_count,omitempty"`
	// WritebackEnabled is whether this tag's name contributes to a video's
	// Genre writeback value (HOLODEX-239, ADR-077 D1) — defaults true, so an
	// existing tag behaves identically until an owner explicitly excludes it.
	// Affects only that one output, never creation/search/attachment.
	// Populated on the tag-detail read (GetTag).
	WritebackEnabled bool `json:"writeback_enabled"`
	// WritebackFromPeople is the tag's actor switch (F98): whether it is also saved to the
	// files of videos with an actor who has it. Independent of WritebackEnabled. Owner only,
	// nil otherwise; set on the tag-detail read.
	WritebackFromPeople *bool `json:"writeback_from_people,omitempty"`
	// WritebackCounts is what a sync of this tag would write. Owner only; detail read only.
	WritebackCounts *TagWritebackCounts `json:"writeback_counts,omitempty"`
	// Written / OnFile are this tag's membership in the video's genres write set and
	// in the file's recorded tag set (HOLODEX-401, ADR-111 D4). Populated only on the
	// media detail's video.tags; OnFile stays nil while the file's tags are unknown.
	Written *bool `json:"written,omitempty"`
	OnFile  *bool `json:"on_file,omitempty"`
	// FromPeople is the video's actors who have this tag as Always (F102). Owner only; set
	// only on the media detail's video.tags.
	FromPeople []EntityRef `json:"from_people,omitempty"`
	// MissingCount and TrashedCount are this tag's videos that VideoCount leaves out:
	// missing from disk (inactive, not in Trash) and in Trash (HOLODEX-657). Owner only;
	// the api layer clears them for visitors. Set on the /tags list and the detail read.
	MissingCount int `json:"missing_count,omitempty"`
	TrashedCount int `json:"trashed_count,omitempty"`
	// FileTaggedCount is how many videos carry this tag in their file, the delete
	// confirmation's "Also deny" default (HOLODEX-657). Owner only; detail read only.
	FileTaggedCount int `json:"file_tagged_count,omitempty"`
	// PeopleCount is how many people have exactly this tag (F97), leaving out those the
	// People list hides, so a tag only people use doesn't read as unused. For everyone.
	// Set on the /tags list, the detail read and search hits.
	PeopleCount int `json:"people_count,omitempty"`
	// TaggedPeopleCount is PeopleCount with the hidden people included: how many the delete
	// takes the tag off. Owner only; detail read only.
	TaggedPeopleCount int `json:"tagged_people_count,omitempty"`
}

// TagWritebackCounts counts the videos a tag's sync writes (F98 P0-7), each video once, under
// the first that applies: it has the tag; one of its actors does and the actor switch is on;
// its file still has the tag from an actor and will lose it.
type TagWritebackCounts struct {
	Tagged     int `json:"tagged"`
	FromActors int `json:"from_actors"`
	Leaving    int `json:"leaving"`
}

// Category groups tags for browsing without merging or altering them
// (HOLODEX-240, ADR-078) -- deliberately reduced compared to Tag/Person/Studio:
// no provenance, no alias/merge machinery, create/rename/delete only (D1). No
// video count (categories don't attach to videos directly, only tags do --
// spec Non-Goals). Tags holds the category's member tags, populated only on
// the category-detail read (GetCategory); omitted on the /categories list,
// which has no per-row use for it.
type Category struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	// TagCount is the member-tag count, populated on both the /categories list
	// (the pill's count badge) and the detail read (len(Tags), for free). Not
	// omitempty -- an empty category legitimately reports 0, not an absent field.
	TagCount int `json:"tag_count"`
	// TagIDs is the member tag id set, populated only on the /categories list
	// (HOLODEX-240) -- lets the "Remove from category…" picker filter to
	// categories that actually contain one of the selected tags, entirely
	// client-side against this already-loaded, unpaged list (no per-click
	// round trip). Omitted on the detail read, which has Tags (full objects)
	// instead.
	TagIDs []int64 `json:"tag_ids,omitempty"`
	Tags   []Tag   `json:"tags,omitempty"`
}

// Playlist is a container of videos with a sort (F69, ADR-104 D1/D2) — a
// first-class page, not an entity: no baseline, no aliases, no external ids, no
// per-field decisions, no completeness. Membership lives in playlist_videos as a
// set with a position; Sort is any browse sort key or PlaylistSortManual, which
// alone reads position. Visibility is a read gate (ADR-104 D5): a visitor only
// ever sees PlaylistPublic rows. ItemCount counts un-trashed members.
//
// A playlist is smart iff Query is non-nil (F75, ADR-121 D1): Query is the canonical
// /media filter string, re-run on every read, and there is no membership — the API
// fills ItemCount from the live evaluation. PlayShuffled ("always shuffle", D8)
// applies to any playlist.
type Playlist struct {
	ID           int64   `json:"id"`
	Name         string  `json:"name"`
	Sort         string  `json:"sort"`
	Visibility   string  `json:"visibility"`
	ItemCount    int     `json:"item_count"`
	Query        *string `json:"query"`
	QueryVersion *int    `json:"query_version,omitempty"`
	PlayShuffled bool    `json:"play_shuffled"`
	// Cap is a smart playlist's cap (F89 P0-2): it holds only the first Cap matches.
	Cap *int `json:"cap"`
	// MatchCount is a capped smart playlist's matches before the cap, for the owner's
	// "31 match, showing 25" readout; set only when the cap cuts.
	MatchCount *int `json:"match_count,omitempty"`
	// SmartFlag says the playlist is smart even when Query is withheld: a visitor never
	// sees a smart playlist's definition (F89 P0-5, RD10).
	SmartFlag bool   `json:"smart"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// Smart reports whether the playlist is a stored query rather than a membership set.
func (p Playlist) Smart() bool { return p.SmartFlag || p.Query != nil }

// PlaylistMaxCap bounds a smart playlist's cap (F89 SEC-7).
const PlaylistMaxCap = 10_000

// PlaylistQueryVersion is the stored-query grammar version (ADR-121 D2). Bump it only
// when an existing filter key changes meaning, with a migration rewriting stored queries.
const PlaylistQueryVersion = 1

// Playlist sort/visibility vocabulary (ADR-104 D2/D5). The browse sort keys are
// validated by repo.ValidSort; PlaylistSortManual is meaningful only where a
// position exists, so browse never accepts it.
const (
	PlaylistSortManual = "manual"
	PlaylistPrivate    = "private"
	PlaylistPublic     = "public"
)

// Studio image roles (F51, ADR-079). All three are "core" single-slot roles — unlike
// Person (ADR-038) a studio has no gallery/extra role, so every role is single-slot by
// construction (studio_images' unique index is a plain composite, not partial).
const (
	StudioImageIcon   = "icon"   // studios list well
	StudioImageLogo   = "logo"   // studio detail header (formerly the studio_logos cache)
	StudioImagePoster = "poster" // reserved for future use; no consumer yet
)

// Studio image sources (F51, ADR-079): how a stored image arrived, for provenance and the
// ADR-049-style provenance lock. No "promoted" — there is no gallery to promote from.
const (
	StudioImageSourceUpload     = "upload"     // owner-uploaded file
	StudioImageSourceEnrichment = "enrichment" // fetched from a metadata provider asset
)

// Halo palette modes (HOLODEX-463, ADR-109): the owner's per-role halo choice is stored
// separately for a dark and a light palette. Light/dark is the SPA's call (the active
// palette's --bg brightness); the server only stores and serves both.
const (
	HaloModeDark  = "dark"
	HaloModeLight = "light"
)

// ValidHaloMode reports whether mode is one of the two halo palette modes.
func ValidHaloMode(mode string) bool {
	return mode == HaloModeDark || mode == HaloModeLight
}

// ValidStudioImageRole reports whether role is one of the three known roles — the enum
// every request value is validated against (never a filesystem path).
func ValidStudioImageRole(role string) bool {
	switch role {
	case StudioImageIcon, StudioImageLogo, StudioImagePoster:
		return true
	default:
		return false
	}
}

// Studio is a first-class production-company/publisher entity (F38, ADR-053). Its
// name is a derived identity — video_studios links follow the resolved `studio`
// field, not raw file extraction. F43 (ADR-061) adds owner alias/merge/rename over
// the shared name-identity spine: a merge registers the loser's name as an alias so
// it survives RelinkVideoStudios re-derivation (superseding ADR-053 RD4).
type Studio struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	VideoCount int    `json:"video_count,omitempty"`
	// DisplayName is the spelling a standing decision on `name` selects (F60 RD9,
	// HOLODEX-378) — a provider's spelling or the owner's custom one. Populated only
	// on search results (the row must show what matched); omitted elsewhere, where
	// the detail page reads the resolved `name` field instead. Name stays canonical
	// on every payload: pickers send it back for linking, and it is the
	// identity / alias / writeback truth.
	DisplayName string `json:"display_name,omitempty"`
	// Aliases are owner-curated alternate names (F43, ADR-061), each searchable.
	// Populated on the studio-detail read; omitted (nil) elsewhere.
	Aliases []EntityAlias `json:"aliases,omitempty"`
	// IconURL/LogoURL/PosterURL are serving URLs for the studio's self-hosted image
	// roles (F51, ADR-079): /api/v1/studios/{id}/images/{role}?v={id} when that role's
	// slot is filled — pointing at Holodex's own origin, never a hotlinked provider
	// CDN. Empty when a role has no image (the SPA renders its per-role fallback).
	// Always populated on both list and detail reads, so a future consumer of
	// PosterURL needs no backend change. LogoURL replaces the pre-F51
	// studio_logos-backed field of the same name (ADR-057, superseded).
	IconURL   string `json:"icon_url,omitempty"`
	LogoURL   string `json:"logo_url,omitempty"`
	PosterURL string `json:"poster_url,omitempty"`
	// ImageVersions holds the studio_images row id per filled role (the ?v= cache
	// buster) — internal; the API layer turns it into the three URLs above via
	// setStudioImageURLs. Absent role = no image. Mirrors the old LogoVersion field,
	// generalized to a map across three roles instead of one int.
	ImageVersions map[string]int64 `json:"-"`
	// ImageHalo is the owner's halo choice per image role (HOLODEX-463, ADR-109): role →
	// the palette modes ("dark", "light") the halo is on for. An absent role, or an
	// absent mode, is off — the default. Populated wherever ImageVersions is.
	ImageHalo map[string][]string `json:"image_halo,omitempty"`
	// Enriched is the owner-only enriched count (F90); see Video.Enriched.
	Enriched *int `json:"enriched,omitempty"`
}

// Film image roles (F56/HOLODEX-280, ADR-086): poster is the self-hosted portrait
// asset (~2:3, mirrors person/studio's `poster` asset kind); banner is the ~16:9
// landscape hero behind the film header (F59/ADR-089 D4, replacing the former thumb). Unlike Studio, film_images' UNIQUE is (film_id,
// role, source) — an uploaded and a provider-sourced image for the same role can
// coexist as distinct rows (migration 0043) — so this ticket's upload path only ever
// writes/reads the FilmImageSourceUpload row; a provider-sourced row is HOLODEX-284's
// concern (enrichment, not built yet).
// FilmImageBanner replaces the former FilmImageThumb (F59/ADR-089 D4). `thumb` lost
// its last consumer in HOLODEX-307 and no provider ever emitted it, so rather than
// leave a dead role beside a new one, `banner` takes its place: the provider
// contract's existing ~16:9 kind (synonym `backdrop`), already consumed by Person.
// No migration -- film_images.role is TEXT with a descriptive comment, not a CHECK,
// and any stray legacy 'thumb' row is simply unreachable.
const (
	FilmImagePoster = "poster"
	FilmImageBanner = "banner"
)

// FilmImageSourceUpload is the only source this ticket's owner-upload path writes.
// A future enrichment writer (HOLODEX-284) would add a "provider:<name>" source
// alongside it, per film_images' schema comment — not "enrichment" like Studio,
// since film_images can hold more than one provider-sourced row per role.
const FilmImageSourceUpload = "upload"

// ValidFilmImageRole reports whether role is one of the two known roles — the enum
// every request value is validated against (never a filesystem path).
func ValidFilmImageRole(role string) bool {
	switch role {
	case FilmImagePoster, FilmImageBanner:
		return true
	default:
		return false
	}
}

// Film is a first-class entity (F56, ADR-085) whose video links (film_videos) are
// an owner ASSERTION, not derived from resolved fields — structurally the opposite
// of Studio/Person. Name+Year is the identity pair (UNIQUE(name, year), migration
// 0043): film-name collisions across different releases/years are the common case,
// unlike Studio names. Description/release date are not struct fields, for the same
// reason Studio/Person omit their resolver-only fields (they exist only as resolver
// output, never persisted onto the entity struct) — see filmBaseline. Poster/banner
// ARE struct fields (ADR-086): unlike a resolved text field, a poster is a
// self-hosted asset with its own upload/serve path, mirroring Studio's image roles.
type Film struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Year       int    `json:"year,omitempty"`
	VideoCount int    `json:"video_count,omitempty"`
	// HasFullFilm: at least one active full-film file is attached (HOLODEX-683).
	// VideoCount leaves those files out.
	HasFullFilm bool `json:"has_full_film,omitempty"`
	// DisplayName is the spelling a standing decision on `name` selects (F60 RD9,
	// HOLODEX-378) — a provider's spelling or the owner's custom one. Populated only
	// on search results (the row must show what matched); omitted elsewhere, where
	// the detail page reads the resolved `name` field instead. Name stays canonical
	// on every payload: pickers send it back for linking, and it is the
	// identity / alias / writeback truth.
	DisplayName string `json:"display_name,omitempty"`
	// PosterURL/BannerURL are serving URLs for the film's self-hosted image roles
	// (F56/HOLODEX-280, ADR-086; banner added by F59/ADR-089 D4):
	// /api/v1/films/{id}/images/{role}?v={id} when that role's slot is filled —
	// pointing at Holodex's own origin, never a hotlinked provider CDN. Empty when a
	// role has no image (the SPA renders its fallback).
	PosterURL string `json:"poster_url,omitempty"`
	BannerURL string `json:"banner_url,omitempty"`
	// Aliases are the film's other titles on the shared identity spine (HOLODEX-376,
	// ADR-096 D3) — owner-curated or provider alternative titles — each searchable.
	Aliases []EntityAlias `json:"aliases,omitempty"`
	// ImageVersions holds the film_images row id per filled role (the ?v= cache
	// buster) — internal; the API layer turns it into the URLs above via
	// setFilmImageURLs. Absent role = no image. Mirrors Studio.ImageVersions.
	ImageVersions map[string]int64 `json:"-"`
}

// ExtraMetadata is a captured raw container tag not mapped to a first-class
// field (ADR-013, F2.9).
type ExtraMetadata struct {
	SourceKey string `json:"source_key"`
	Value     string `json:"value"`
}

// Scan trigger kinds (F21.2). A scan pass is driven by exactly one of these, and
// the value is surfaced in the activity status and recorded on each JobRun.
const (
	TriggerInitial  = "initial"  // the bootstrap scan at startup
	TriggerPeriodic = "periodic" // the interval ticker / explicit ScanOnce
	TriggerWatch    = "watch"    // a debounced filesystem-watch event
	TriggerManual   = "manual"   // an admin-triggered rescan (F13.3)
)

// Job kinds and statuses recorded in job_runs (F21.3, ADR-028). Kind is
// extensible; scan is the only producer today, with enrichment (F22) the next.
const (
	JobKindScan             = "scan"
	JobKindEnrich           = "enrich"
	JobKindPurge            = "purge"             // grace-period hard-delete sweep (F24, ADR-037)
	JobKindRefresh          = "refresh"           // per-item forced re-extract + re-enrich (F31, ADR-047)
	JobKindWriteback        = "writeback"         // queued batch metadata write (F30, ADR-048)
	JobKindStudioBackfill   = "studio-backfill"   // one-time video→studio link derivation (F38, ADR-053)
	JobKindIdentityBackfill = "identity-backfill" // one-time near-miss review-queue seed (F43, ADR-061)
	JobKindExtraction       = "extraction"        // library-wide filename extraction pass (F48.5b, ADR-067)
	JobKindPersonBackfill   = "person-backfill"   // one-time video→person link derivation (F40, ADR-072)
	JobKindOrphanSweep      = "orphan-sweep"      // periodic unauthored-orphan prune: people, studios, tags (HOLODEX-535)
	JobKindAliasBackfill    = "alias-backfill"    // one-time enrichment→spine alias promotion (F58, ADR-088)
	JobKindEnrichSweep      = "enrich-sweep"      // owner-triggered refresh of every person/studio (F66, ADR-103)
	JobKindSharedIDSweep    = "shared-id-sweep"   // every-boot shared-provider-id duplicate reconciliation (F71, ADR-107)
	JobKindTagDashBackfill  = "tag-dash-backfill" // one-time dashed alias for every multi-word tag (F43 P0-12)
	JobKindMaintenance      = "maintenance"       // owner-queued picture re-encode, restore or discard (F77)
	JobKindRename           = "rename"            // a file renamed in its folder from the templates (F86)
	JobKindHeldExpiry       = "held-expiry"       // periodic pass queuing discards of expired held originals (F77)
	JobStatusOK             = "success"
	JobStatusErr            = "error"
)

// Enrichment entity types stored in entity_enrichment (F22, ADR-033). Tag is not
// enrichable, but shares the name-identity entity_type namespace (entity_aliases /
// keep-separate / review-queue) with person and studio (F43, ADR-061).
const (
	EnrichEntityPerson = "person"
	EnrichEntityVideo  = "video"
	EnrichEntityStudio = "studio"
	EnrichEntityFilm   = "film" // F56, ADR-085
	EntityTag          = "tag"
)

// EntityTypeForField maps an entity-field's canonical field key to the
// entity_type F43's identity spine uses (people values are Person entities;
// studio values are Studio entities) — shared by internal/extract (F48.3d's
// entity resolution) and internal/repo (F48.6's suggested-entity-name
// lookup) so both packages read the same mapping without an import cycle
// (extract already depends on writequeue, which depends on repo).
var EntityTypeForField = map[string]string{
	"people": EnrichEntityPerson,
	"studio": EnrichEntityStudio,
}

// MultiValueDelimiter joins/splits a multi-value field's values in the
// extraction review row (e.g. a `{people}` cast rendered as one comparable
// string). Centralized here — like EntityTypeForField, without an import cycle
// — so the write side (internal/extract's join on resolve) and the read side
// (internal/repo's per-value candidate split for the queue) can never drift.
const MultiValueDelimiter = ", "

// SplitJoined reverses a MultiValueDelimiter join back into individual values,
// dropping empties. The shared inverse of the review row's join, used by both
// internal/extract's resolve path and internal/repo's queue read.
func SplitJoined(joined string) []string {
	parts := strings.Split(joined, MultiValueDelimiter)
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// InternalFieldPrefix marks a provider→core "sidecar" enrichment field-key: it is
// persisted in entity_enrichment like any other field but is never displayed
// (FieldsFromRows skips it) and never resolved (it is not a mapped canonical field).
// It carries plumbing the core consumes directly. See StudioExternalIDsField,
// PersonExternalIDsField and SourceURLField, and ADR-054.
const InternalFieldPrefix = "_"

// MultiValueSep joins a field's several values into one stored TEXT column and
// splits them back: entity_enrichment.value, the writeback audit value and the undo
// snapshot's prior_value. It is the ASCII unit separator, a control character the
// sanitizer removes from every value, so it never collides with content — which
// leaves \n free to be content in a long-text field (metadata-providers.md, "Unit
// separator between stored multi-values"). It must never reach a file.
const MultiValueSep = "\x1f"

// StudioExternalIDsField is the wire field-key a video provider uses to hand per
// production-company external ids to studio-link derivation (HOLODEX-122, ADR-054).
// Each value is self-describing "<namespace>:<id> <name>" (the id token has no space,
// so the name is the remainder), e.g. "tmdb:174 Warner Bros. Pictures".
// RelinkVideoStudios parses these into a name→external_id side-map. It starts with
// InternalFieldPrefix so it never displays or resolves.
const StudioExternalIDsField = InternalFieldPrefix + "studio_external_ids"

// PersonExternalIDsField is the wire field-key core enrich synthesizes from a video
// provider's structured `people[]` credits (F32, contract §4.5, ADR-055) — the
// person analogue of StudioExternalIDsField. Unlike the studio sidecar (which a
// provider emits directly alongside its flat `studio` field), `people[]` arrives as
// a separate top-level array; core builds this sidecar from it so
// RelinkVideoPeople's caller can recover a name→external_id map the same way studio
// already does. Same self-describing "<namespace>:<id> <name>" value shape.
const PersonExternalIDsField = InternalFieldPrefix + "person_external_ids"

// SourceURLField is the wire field-key a provider returns its own page URL for the
// enriched entity under (contract §4.12, ADR-098 D1) — the per-pill fallback the
// provider badge uses when the provider declared no link_templates entry for its
// namespace. Single-valued: ingest keeps the first http(s) value (ADR-098 D2). Stored
// as an ordinary entity_enrichment row so it is cleared with the provider's other rows;
// the InternalFieldPrefix keeps it out of every field list and the resolver.
const SourceURLField = InternalFieldPrefix + "source_url"

// ProviderAliasesField is the wire field-key a provider returns alternate names under
// (TMDB maps `also_known_as` onto it). Deliberately not internal-prefixed: it is a
// plain provider field that arrives through the ADR-033 shadow store like any other.
//
// It is no longer a registry canonical, though (HOLODEX-306, ADR-088 D1) — the resolver
// emits no `aliases` row, because these values are written onward into entity_aliases
// and belong to the identity spine, not to per-field resolution. This constant exists
// so the one place that still reads the key names it rather than spelling it inline.
const ProviderAliasesField = "aliases"

// EnrichedField is a canonical field resolved for one entity from a metadata
// source plugin (F22, ADR-033). It is shadow data kept distinct from the
// file-extracted fields; Provider carries the provenance the UI labels
// ("from <provider>"). An empty Provider would denote a file-sourced value when
// the resolver later interleaves the two (designed-in; provider-only in v1).
// Display hints how the SPA should render this field's value: "text" (default
// inline), "long_text" (block paragraph), "image_url" (render as <img>), or
// "url" (render as a link that opens in a new tab).
// Populated by the service layer from the field-metadata registry.
type EnrichedField struct {
	Canonical  string    `json:"canonical"`
	Label      string    `json:"label"`
	Display    string    `json:"display,omitempty"` // "text" | "long_text" | "image_url" | "url"
	Values     []string  `json:"values"`
	Provider   string    `json:"provider"`
	ExternalID string    `json:"external_id,omitempty"`
	FetchedAt  time.Time `json:"fetched_at,omitempty"`
}

// ScanSummary is the outcome of one completed scan pass (F21.2). It is both the
// scanner's "last run" status and the source of a JobRun history record.
type ScanSummary struct {
	Trigger    string    `json:"trigger"`
	FinishedAt time.Time `json:"finished_at"`
	DurationMs int64     `json:"duration_ms"`
	Seen       int       `json:"seen"`
	Added      int       `json:"added"`
	Updated    int       `json:"updated"`
	Removed    int       `json:"removed"`
	Skipped    int       `json:"skipped"`
	Errors     int       `json:"errors"`
	// Moved counts moved files recognised (found this pass or healed from an
	// earlier one) and Ambiguous the matches declined (F79 P0-7).
	Moved     int `json:"moved"`
	Ambiguous int `json:"ambiguous"`
}

// ScanStatus is the scanner's live state for the activity surface (F21.1/F21.2).
// StartedAt is set only while running; LastRun is nil until the first pass
// completes; NextScheduledAt is a best-effort estimate (nil when scanning is
// disabled). It carries no filesystem paths — the no-secrets invariant (ADR-028).
type ScanStatus struct {
	State           string       `json:"state"` // "idle" | "running"
	Trigger         string       `json:"trigger,omitempty"`
	StartedAt       *time.Time   `json:"started_at,omitempty"`
	LastRun         *ScanSummary `json:"last_run"`
	NextScheduledAt *time.Time   `json:"next_scheduled_at,omitempty"`
}

// JobRun is one completed background job pass recorded for the 30-day activity
// history (F21.3, ADR-028). Counts mirror a scan summary; ErrorMessage is empty
// unless the whole pass errored.
type JobRun struct {
	ID           int64     `json:"id"`
	Kind         string    `json:"kind"`
	Trigger      string    `json:"trigger"`
	Status       string    `json:"status"`
	StartedAt    time.Time `json:"started_at"`
	FinishedAt   time.Time `json:"finished_at"`
	DurationMs   int64     `json:"duration_ms"`
	Seen         int       `json:"seen"`
	Added        int       `json:"added"`
	Updated      int       `json:"updated"`
	Removed      int       `json:"removed"`
	Skipped      int       `json:"skipped"`
	Errors       int       `json:"errors"`
	ErrorMessage string    `json:"error_message,omitempty"`
	// Detail is a short human description for non-scan jobs (F22.6b) — e.g.
	// "tmdb → person #18 (5 fields)". A scan sets it only to report moved files
	// recognised and ambiguous matches skipped (F79); its counts say the rest.
	// It is free text for the operator: nothing parses it (ADR-071).
	Detail string `json:"detail,omitempty"`
	// EntityType/EntityID name the single entity this run acted on (ADR-071),
	// using the EnrichEntity* vocabulary. Zero-valued for library-wide kinds
	// (scan, the backfills), which read as "not attributed". Intentionally not a
	// foreign key — job_runs is an audit table, so a run outlives the entity it
	// describes and EntityID may dangle.
	EntityType string `json:"entity_type,omitempty"`
	EntityID   int64  `json:"entity_id,omitempty"`
	// BatchID is the writeback snapshot batch (migration 0027) this run belongs
	// to, carried as a field so Revert reads it structurally instead of parsing
	// it back out of Detail (ADR-071).
	BatchID string `json:"batch_id,omitempty"`
	// DismissedAt is set once the owner has marked a failed run as handled
	// (HOLODEX-416, ADR-100). Read from job_run_dismissals, never a column on the
	// run itself; nil for every run the owner has not dismissed.
	DismissedAt *time.Time `json:"dismissed_at,omitempty"`
}

// TagMappedFrom is one reason a mapped tag is on a person: the field, by its label, and the
// mapping's value (F100).
type TagMappedFrom struct {
	Label string `json:"label"`
	Value string `json:"value"`
}
