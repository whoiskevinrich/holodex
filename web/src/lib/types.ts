// Shape of the REST payloads (mirrors internal/model + handlers, ADR-006).

// PersonAlias is one alternate name (F23, ADR-036). The id is the stable handle the
// delete control uses. Shared verbatim by studio + tag aliases (F43, ADR-061) — the
// server's EntityAlias has the same shape.
export interface PersonAlias {
	id: number;
	alias: string;
	// source is the provider namespace that supplied this name, absent/empty for one the
	// owner typed (F58, ADR-088 D2). Provenance only — search and scan routing are blind
	// to it, and the panel uses it purely to badge the chip.
	source?: string;
}

// SkippedAlias is a provider-supplied name that was NOT added because another entity of
// the same type already holds it (F58, ADR-088 D5). The pair is queued for review;
// conflict_id is the other entity. Owner-only — absent from a visitor's payload.
export interface SkippedAlias {
	alias: string;
	conflict_id: number;
	// The holder's current canonical name (ADR-108 D3) — the panel links it, since the
	// Duplicates queue no longer lists provider-alias pairs.
	conflict_name: string;
}

// EntityKind names the four identity entities that share the alias/merge/rename
// spine (F43, ADR-061; film since HOLODEX-376, ADR-096 D3). Maps to the REST base
// (people | studios | tags | films) in the client.
export type EntityKind = 'person' | 'studio' | 'tag' | 'film';

// EntityRef is the minimal shape Person/Studio/Tag all satisfy — used by the generic
// identity surfaces (F43): the merge-picker rows and the collision/conflict card, and
// the 409 conflict body of add-alias / rename.
export interface EntityRef {
	id: number;
	name: string;
	video_count?: number;
	// Tag only (F97): see Tag.people_count.
	people_count?: number;
	// Film only (HOLODEX-376): two films may share a title, so a ref needs its year to
	// be tellable apart. Render through refLabel().
	year?: number;
}

// VideoCollisionRef is the minimal shape the composite-key collision 409 body returns for the
// OTHER (colliding) video — enough for CollisionOfferCard to render without a follow-up fetch
// (HOLODEX-270). Deliberately separate from EntityRef: a video isn't on the identity spine and
// carries different identifying fields (people/date/studio, not a single name).
export interface VideoCollisionRef {
	id: number;
	title: string;
	people: string[]; // display names, already resolved server-side — no extra lookup needed
	recorded_at: string | null; // ISO date, same format as Video.recorded_at
	studios: string[]; // display names; empty when the video has no studio linked
}

// DuplicatePair is one flagged possible-duplicate (F43 S5, ADR-061): two entities that
// are a loose-key near-miss (not an exact-nameKey match), the variation kind, and the
// match kind — the strongest live evidence still connecting them. Served by GET
// /owner/duplicates, grouped tags-first then strongest-match-first.
export interface DuplicatePair {
	entity_type: EntityKind;
	a: EntityRef;
	b: EntityRef;
	// 'internal-whitespace' | 'punctuation' | 'provider-alias' | 'same-title' (film) |
	// 'shared-external-id' (F71: a provider assigns the same external id to both — the
	// strongest positive evidence the queue carries, and the only one that is not about names)
	variation: string;
	// The per-variation fact the pair cannot be read off the two entities. For
	// 'shared-external-id' it is the asserting provider's namespace, which the row cites in
	// its chip; '' for every other variation.
	detail: string;
	// 'canonical': both names collide directly (strong — likely the same entity typed
	// twice). 'mixed': one side needs an alias. 'alias': ONLY an alias on each side
	// collides — the weakest signal, since aliases on distinct entities coincide far
	// more often than canonical names do (especially after a few merges).
	match_kind: 'canonical' | 'mixed' | 'alias';
}

// A Duplicates lane (F70 P0-8): one per identity entity, plus Videos (F76). Every queue
// read carries all five lanes' pair counts, 0 included, so the tabs never shift.
export type DuplicateLane = EntityKind | 'video';
export type DuplicateLaneCounts = Record<DuplicateLane, number>;

// One side of a studio pair's compare panel (F70 P0-10), GET /owner/duplicates/studios/{id}.
// `source` is a namespace: 'file' is the file tags, anything else a provider.
export interface StudioDuplicateEvidence {
	id: number;
	name: string;
	video_count: number;
	/** Which sources carry this exact name on some video now, most videos first. One video
	 *  can count toward two sources, so the counts may sum past `video_count`. */
	sources: { source: string; video_count: number }[];
	/** Up to 3, already in OQ7 order. `source` is the namespace that WON that video's studio
	 *  field: 'file', a provider, 'manual' (the owner's), or '' when nothing resolved. */
	posters: { video_id: number; source: string }[];
	/** `source` omitted → the owner's (typed, or kept by a merge or rename). */
	aliases: { id: number; alias: string; source?: string }[];
	external_links: ExternalLink[];
}

// Duplicate videos (F76): two live files matched to the same provider item. Not an
// entity pair — the verbs are keep one / keep both / label as editions or parts.
export interface VideoPairSide {
	id: number;
	title: string;
	width: number;
	height: number;
	duration_sec: number;
}

export interface VideoDuplicatePair {
	/** The shared provider item's title (both files are that item); the first file's own
	 *  title when the provider gave none or the pair was found by its file facts alone. */
	title: string;
	/** Which signals found the pair (spec RD11); at least one is true. */
	shared_match: boolean;
	same_facts: boolean;
	a: VideoPairSide;
	b: VideoPairSide;
}

export interface FilmLink {
	film_id: number;
	name: string;
	scene_number?: number;
	is_full_film: boolean;
}

/** The owner's own work on a file — the compare table's "Your work" row. */
export interface VideoWork {
	playlists: number;
	films: FilmLink[];
	edits: number;
	manual_tags: number;
}

/** What keeping one copy moves onto it from the other (same shape as VideoWork). */
export type CarryPreview = VideoWork;

export interface VideoCompareSide {
	id: number;
	title: string;
	file_path: string;
	file_name: string;
	folder: string;
	file_size: number;
	duration_sec: number;
	width: number;
	height: number;
	video_codec?: string;
	bitrate_kbps?: number;
	container?: string;
	edition?: string;
	part?: string;
	work: VideoWork;
	/** What moves onto this side if the owner keeps it. */
	if_kept: CarryPreview;
	/** The file's current provider matches, the "Matched to" row; empty when unmatched. */
	matches: VideoMatch[];
}

export interface VideoMatch {
	/** The provider's display label. */
	provider: string;
	title?: string;
}

export interface VideoCompare {
	can_label_editions: boolean;
	can_label_parts: boolean;
	/** Both files are matched by one provider to different items (spec RD11). */
	matches_differ: boolean;
	a: VideoCompareSide;
	b: VideoCompareSide;
}

export interface Person {
	id: number;
	ref: string; // `kind:id` reference handle, server-produced (F60 RD1)
	name: string;
	// Owner-only count of fields a declared provider contributed to (F90 P0-4); absent for a visitor.
	enriched?: number;
	// The spelling a standing decision on `name` selects (F60 RD9); search results, the people
	// list, and the video/film Cast grids (HOLODEX-461). `name` stays canonical everywhere — it is what
	// pickers send back for linking.
	display_name?: string;
	video_count?: number;
	// Headshot image id on the people-list read — the avatar's ?v= cache-buster so the
	// list refreshes when the headshot changes (e.g. after enrichment) instead of showing
	// the stale cached image (F25.29). Absent/0 = no headshot (placeholder).
	headshot_version?: number;
	// Poster image id on the people-list read (F55 P0-6) — independent of headshot_version;
	// a person can have one role without the other. Absent/0 = no poster (placeholder).
	poster_version?: number;
	aliases?: PersonAlias[]; // present on the person-detail read (F23)
	tags?: Tag[]; // name-ordered, present on the person-detail read (F97)
	// role is the video_people link role this person holds on the video being read
	// (HOLODEX-272). Present only on a video's People list — a dual-role attachment
	// surfaces as two Person entries sharing the same id. Absent elsewhere.
	role?: 'actor' | 'director';
}

// ResolvedPerson narrows Person.role to required — the shape a video's People list
// (video.people) always carries, vs. Person's other read contexts where it's absent.
export type ResolvedPerson = Person & { role: 'actor' | 'director' };

// Person image roles (F25, ADR-038). Three single-slot core roles plus the
// free-form `extra` gallery. Mirrors model.ValidPersonImageRole on the server.
export type PersonImageRole = 'headshot' | 'banner' | 'poster' | 'extra';

// The person image routes' `?w=` tiers (HOLODEX-332): each is the output width in px.
export type PersonImageWidth = 160 | 320 | 640;

// The three single-slot core roles (the croppable, promotable slots — not the `extra`
// gallery). Canonical list + derived type, so the role set lives in exactly one place;
// `satisfies` guarantees every entry is a real non-extra role.
export const CORE_ROLES = ['headshot', 'banner', 'poster'] as const satisfies readonly Exclude<
	PersonImageRole,
	'extra'
>[];
export type CoreRole = (typeof CORE_ROLES)[number];

// PersonImage is one stored gallery image in the person-detail read model (F25).
// Version mirrors the id and drives the `?v=` cache-buster on serving URLs.
export interface PersonImage {
	id: number;
	role: PersonImageRole;
	source: string; // 'upload' | 'enrichment' | 'promoted'
	version: number;
	width: number;
	height: number;
	sort_order: number;
	created_at: string;
}

// PersonImageSet is the person-detail image read model (F25): which core roles are
// filled (with the `?v=` version) and the ordered gallery. Empty core roles are
// simply absent from `roles`. `locked` is the server's word that the owner set the
// image (upload or promoted), so enrichment keeps it (F33, HOLODEX-43).
export interface PersonImageSet {
	roles: Record<string, { present: boolean; version: number; locked?: boolean }>;
	gallery: PersonImage[];
}

export interface Tag {
	id: number;
	ref: string; // `kind:id` reference handle, server-produced (F60 RD1)
	name: string;
	video_count?: number;
	// How many people have exactly this tag, those hidden from the People list left out (F97).
	people_count?: number;
	// Owner-curated alternate names (F43, ADR-061), each searchable. Present on the
	// tag-detail read only; omitted (undefined) elsewhere, the /tags list included.
	aliases?: PersonAlias[];
	// Per-video provenance — "file" | "manual" | "provider:<name>" (F50, ADR-075 D3), or "person"
	// on a tag that a video has only from its actors (F102).
	// Present only on Video.tags; absent elsewhere (no single video context for it).
	source?: string;
	// The broader tag this tag sits under, or absent at the root (F50, ADR-075 D1).
	// Present on both the /tags list and the tag-detail read.
	parent_tag_id?: number;
	// That parent's name — on the /tags list only, for the Table view's Parent column (F82).
	parent_name?: string;
	// The owner's poster image (F82), stamped ?v={id}; on the /tags list and the detail
	// read, absent when the tag has none.
	image_url?: string;
	// Ancestor chain, root-first (F50, ADR-075 D1 P1-3) — the tag-detail breadcrumb.
	// Present only on the tag-detail read (getTag); absent on the /tags list.
	ancestors?: string[];
	// Direct children (one level, not the full subtree), name-ordered (HOLODEX-259).
	// Present only on the tag-detail read (getTag); absent on the /tags list.
	children?: EntityRef[];
	// Category memberships, name-ordered (HOLODEX-259, ADR-078). Present only on
	// the tag-detail read (getTag); absent on the /tags list.
	categories?: EntityRef[];
	// Whether this tag's name contributes to a video's Genre writeback value
	// (HOLODEX-239, ADR-077 D1) — defaults true. Present and accurate on both
	// the /tags list (ListTags batch-attaches it, same as parent_tag_id) and
	// the tag-detail read.
	writeback_enabled?: boolean;
	// Owner only, detail read only (F98): the tag's actor switch — is it also saved to the
	// files of videos with an actor who has it — and what a sync of the tag would write.
	writeback_from_people?: boolean;
	writeback_counts?: TagWritebackCounts;
	// Membership on the media detail's video.tags only (HOLODEX-401, ADR-111 D4): `written`
	// = in the video's genres write set; `on_file` = in the file's recorded tags, absent
	// while those are unknown. Drives the owner chip's on-file glyph.
	written?: boolean;
	on_file?: boolean;
	// Owner only, media detail's video.tags only (F102): the actors who have this tag as Always.
	from_people?: EntityRef[];
	// Owner only, on a person's tags (F102): whether the tag is on every video they act in, and
	// whether its actor switch then saves it to those files.
	always?: boolean;
	saved_from_people?: boolean;
	// Owner only, a person's tags only (F100): the values whose mappings gave this tag.
	mapped_from?: { label: string; value: string }[];
	// Owner only, detail read only (F100): how many tag mappings give this tag, and how many of
	// them give no other.
	tag_mapping_count?: number;
	tag_mapping_only_count?: number;
	// Owner only (HOLODEX-657): this tag's videos that video_count leaves out — missing from
	// disk, and in Trash. On the /tags list and the detail read; absent when zero.
	missing_count?: number;
	trashed_count?: number;
	// Owner only, detail read only: videos carrying this tag in their file — the delete
	// confirmation's "Also deny" default.
	file_tagged_count?: number;
	// Owner only, detail read only: everyone with this tag, hidden people included (F97) — the
	// delete confirmation's number.
	tagged_people_count?: number;
}

// TagWritebackCounts counts the videos a tag's sync writes (F98 P0-7), each once: it has the
// tag; only its actors do; its file still has the tag from an actor and will lose it.
export interface TagWritebackCounts {
	tagged: number;
	from_actors: number;
	leaving: number;
}

// PersonFileTag is a tag on, going onto or coming off a video's file only because of an actor
// (F98). No id: the tag was deleted. `saved` false: the next write removes it. No `on_file`:
// the file's tags were never read.
export interface PersonFileTag {
	id?: number;
	name: string;
	people: EntityRef[];
	saved: boolean;
	on_file?: boolean;
}

// ActorTag is a tag on some of a video's actors that the video doesn't have (F102): a suggestion,
// or one taken off it. `people` is in the order the page lists them. No `on_file`: the file's tags
// were never read.
export interface ActorTag {
	id: number;
	name: string;
	people: EntityRef[];
	on_file?: boolean;
}

// Category groups tags for browsing without merging or altering them
// (HOLODEX-240, ADR-078) — hand-curated, no provenance/alias/merge. TagCount
// is present on both the /categories list (the pill's count badge) and the
// detail read; Tags (the member list) only on the detail read.
export interface Category {
	id: number;
	name: string;
	tag_count: number;
	// Member tag ids — present on the /categories list only (drives the "Remove
	// from category…" picker's client-side filter to categories that actually
	// contain one of the selected tags); absent on the detail read, which has
	// `tags` (full objects) instead.
	tag_ids?: number[];
	tags?: Tag[];
}

// DeniedTag is one globally blocked term (F50, ADR-075 D2) — exact-match,
// case-insensitive, unconditioned on any entity or provider. Served by the
// owner's /owner/tags "Deny-list" tab.
export interface DeniedTag {
	term: string;
	created_at: string;
}

// Studio is a first-class entity (F38, ADR-053). Same read shape as Tag; its name is
// derived identity (video_studios follows the resolved studio field, no rename/merge).
export interface Studio {
	id: number;
	ref: string; // `kind:id` reference handle, server-produced (F60 RD1)
	name: string;
	// Owner-only count of fields a declared provider contributed to (F90 P0-4); absent for a visitor.
	enriched?: number;
	// The spelling a standing decision on `name` selects (F60 RD9); search results only.
	// `name` stays canonical everywhere — it is what pickers send back for linking.
	display_name?: string;
	video_count?: number;
	// Self-hosted image roles (F51, ADR-079): logo (the role TMDB fills — drawn by
	// StudioLogoBox on the /studios list rows and the Film/Media StudioLinkCard, with
	// icon as the fallback when there is no logo; HOLODEX-397/432), poster (no consumer
	// yet). Each is independently owner-editable
	// (upload/replace/remove) and provider-sourced by default; present only when that
	// role's slot is filled. Always populated on both list and detail reads.
	icon_url?: string;
	logo_url?: string;
	poster_url?: string;
	// The owner's halo choice per image role (HOLODEX-463, ADR-109): the palette modes the
	// halo is on for. An absent role or mode is off — the default.
	image_halo?: Partial<Record<StudioImageRole, HaloMode[]>>;
	// Owner-curated alternate names (F43, ADR-061), each searchable. Present on the
	// studio-detail read; omitted (undefined) elsewhere.
	aliases?: PersonAlias[];
}

// StudioImageRole is the enum of editable studio image slots (F51, ADR-079).
export type StudioImageRole = "icon" | "logo" | "poster";

// HaloMode is the palette brightness a halo choice is saved for (HOLODEX-463, ADR-109).
export type HaloMode = "dark" | "light";

export interface ExtraMetadata {
	source_key: string;
	value: string;
}

/** A video's decisions-left summary (F91): fields still waiting on the owner, and its link state. */
export interface VideoDecisions {
	left: number;
	link: 'linked' | 'unlinked' | 'dismissed';
}

export interface Video {
	/** The owner's watched mark (F89 P0-9): the API sends it only to the owner. */
	watched?: boolean;
	id: number;
	ref: string; // `kind:id` reference handle, server-produced (F60 RD1)
	file_path: string;
	// Owner-only count of fields a declared provider contributed to (F90 P0-4); absent for a visitor.
	enriched?: number;
	/** Owner-only decisions-left summary (F91); absent for a visitor. */
	decisions?: VideoDecisions;
	file_size: number;
	title: string;
	duration_sec: number;
	width: number;
	height: number;
	video_codec?: string; // ffprobe stream/format details (F12.4)
	audio_codec?: string;
	bitrate_kbps?: number;
	container?: string;
	recorded_at?: string | null;
	indexed_at: string;
	// The file's modification time (RFC 3339). It versions the stream URL, so a file changed in
	// place (a flip, F77) plays fresh rather than from the browser's media cache.
	file_mtime?: string;
	thumbnail_url?: string | null; // present once an image exists (ADR-009)
	poster_url?: string | null; // larger detail-page poster tier (F53); falls back to thumbnail bytes server-side until generated
	poster_uploaded?: boolean; // true when the poster is an owner upload (F52)
	montage_url?: string; // hover montage (F83), present only once the file exists
	part?: string; // resolved part ordinal within a multi-file media, API-stamped on every summary (HOLODEX-389)
	people?: Person[];
	tags?: Tag[];
}

export interface MediaListResponse {
	items: Video[];
	total: number;
	limit: number;
	offset: number;
}

// MappedField is a configurable canonical field resolved for one video (F20.3).
export interface MappedField {
	canonical: string;
	label: string;
	values: string[];
}

// ResolvedValue is one surviving value of a field with its provenance + curation
// state (F30). A value present in multiple sources is reported once, with every
// contributing source namespace listed in `sources`.
export interface ResolvedValue {
	value: string;
	sources: string[]; // contributing namespaces, e.g. ["tmdb","file"], ["manual"]
	manual?: boolean; // owner-added value
	no_write?: boolean; // shown but excluded from the file write; owner reads only (SEC-21)
	// The genres (tag set) row only (HOLODEX-401, ADR-111 D3): is this value in the file's
	// recorded tags? Absent while those are unknown.
	on_file?: boolean;
}

// ResolvedField is one canonical field merged from all configured sources (F27/F30).
// `values` holds the surviving display values; `items` carries the per-value
// provenance + curation state the curation UI consumes. winning_source is the
// namespace:key that supplied the (first) value. display mirrors the registry hint.
export interface ResolvedField {
	canonical: string;
	label: string;
	display?: 'long_text' | 'image_url' | 'url' | 'chips';
	values: string[];
	items?: ResolvedValue[];
	multi?: boolean; // merge-mode (set) field: UI shows add + per-value remove
	winning_source?: string; // e.g. "tmdb:title" | "file:Title" | "manual:genres"
	// F39 (ADR-056) — a display-only, presence-driven auto-registered non-canonical
	// field: rendered read-only (label + values + provenance) with NO source-decision
	// or curation controls, in the "Additional details" group after the curatable
	// fields. Canonical/mapped fields omit it.
	auto_registered?: boolean;
	// F44 (ADR-062) — this non-canonical field became first-class curatable via an in-app
	// promotion (not a native mapping). It is otherwise a normal mapped field; the flag only
	// tells the SPA to offer the owner-only Edit / Remove-promotion affordance on this row.
	promoted?: boolean;
	// F45 (ADR-063) — a computed-on-read, source-less, read-only derived field (e.g. Age).
	// Renders a bare value + the muted "calculated" provenance icon; carries NO
	// decision/candidates/in_sync and is never adoptable/curatable. winning_source is
	// "computed:<canonical>".
	computed?: boolean;
	// F101 — on a person's detail read only: the values the People list can be filtered by.
	filterable?: string[];
	// F45 — the human LABELS of the inputs this value was derived from (e.g. ["Born"]),
	// for the "calculated from …" provenance copy. Backend-supplied so the SPA needs no registry.
	derived_from?: string[];
	// F36 (ADR-051) — per-field source-of-truth, present on replace (scalar) fields only.
	// `decision` is the standing source choice (absent ⇒ implicit file default); the
	// `candidates` feed the SourceSelect segments + the candidates line.
	//
	// `in_sync` is tri-state (ADR-093): false when the decided value differs from the value
	// embedded in the file, true when it matches, and ABSENT when the field's mapping
	// declares no file source — nothing reads the written tag back, so the answer is
	// unknown rather than "differs". Absent is also the person/studio contract (F37: no
	// file to compare against), and `outOfSync` treats both the same way.
	decision?: FieldDecision;
	in_sync?: boolean;
	candidates?: FieldCandidate[];
	// F40 (ADR-072) — marks a field whose resolved value(s) name a linkable entity;
	// mirrors registry.FieldDef.EntityKind. CurationFieldRow's "+ Add" opens the
	// entity-search LinkPicker instead of a bare text input when this is set.
	entity_kind?: 'person' | 'studio' | '';
	// readback_gap (ADR-119 D4) — owner reads only: writeback writes this field's tag but
	// the mapping cannot read it back, so its sync is witnessed by the write ledger. Names
	// the tag this container writes and the `file:` source keys that would read it back.
	readback_gap?: ReadbackGapHint;
	// to_decide (HOLODEX-675, F91 P0-8) — owner reads only: the field counts toward the video's
	// decisions left, so the writeback dialog puts it in its To decide group.
	to_decide?: boolean;
	// write_target (HOLODEX-216) — the destination file tag this field maps to for
	// the video's current container (e.g. "QuickTime:Artist"), absent/empty when the
	// container has no writeback mapping for this canonical. Video-only.
	write_target?: string;
	// The genres (tag set) row only (HOLODEX-401, ADR-111 D3): the file's recorded tags a
	// write would drop, in file spelling. Present only when the file's tags are known.
	file_only?: string[];
	// A merge field's removed values (F30.3g), on the owner's detail read only. Absent for
	// visitors and when nothing was removed.
	removed?: RemovedValue[];
}

// RemovedValue is one value the owner removed from a merge field (F30.3g). not_sent: no source
// sends it now and no manual add holds it, so restoring it brings nothing back by itself.
export interface RemovedValue {
	value: string;
	not_sent?: boolean;
}

// ReadbackGapHint is a resolved field's read-back gap (ADR-119 D4).
export interface ReadbackGapHint {
	write_tag: string;
	add_one_of: string[];
}

// ReadbackGap is one row of GET /owner/readback-gaps — System Activity's Mapping checks
// (ADR-119 D4). write_tag is container-agnostic ("Year", or "Year / Date" when containers
// differ).
export interface ReadbackGap extends ReadbackGapHint {
	canonical: string;
}

// F36 — Per-field source-of-truth decisions (ADR-051). A standing, per-item, per-field
// choice naming which source is *true* for a replace (scalar) field: it overrides global
// mapping precedence and drives both display and writeback. Merge (set) fields are
// unchanged — they keep F30 per-value curation; the source decision is replace-only.

// DecisionSource names the pinned source: the entity's baseline — `file` for videos,
// `record` for persons (F37, RD4: the baseline label is per-entity) — a specific matched
// provider (`provider:<name>`, or `provider:<name>#<key>` for an attribute the owner added as a
// source, F49), or a frozen manual literal.
// `local:<kind>` (F85) picks a poster image Holodex holds — `poster_url` only.
export type DecisionSource = 'file' | 'record' | `provider:${string}` | `local:${string}` | 'manual';

// FieldDecision is the per-field decision marker on a ResolvedField. `standing` is true for
// an explicit stored decision and false for the implicit file default (undecided).
// `manual_value` is present only when source === 'manual'.
export interface FieldDecision {
	source: DecisionSource;
	standing: boolean;
	manual_value?: string;
}

// FieldCandidate is one selectable source value for a replace field — the file value or a
// matched provider's value — feeding the SourceSelect `Adopt` segments and the candidates
// line. A provider candidate with an empty `value` yields no `Adopt` segment (you cannot
// adopt an empty value).
export interface FieldCandidate {
	source: DecisionSource; // 'file' | 'provider:<name>' | 'provider:<name>#<key>' | 'local:<kind>'
	provider?: string; // provider name when source is a provider's
	// The attribute the owner added as a source of this field (F49), when this is one.
	attached_key?: string;
	// A `local:<kind>` value is a content token (`local:frame#<sha256>`), never a URL; so is
	// the poster's `file` value (`file#<sha256>`), present only when the file has cover art.
	value: string;
	// F85, owner-only on `poster_url`: the tile image for `file` and `local:<kind>` — the
	// owner-gated poster source route. Absent when the file has no cover art.
	image_url?: string;
	frame_at?: number; // seconds, `local:frame` only (P1-1)
	// Owner reads only: the writeback dialog must not pick this provider value for the owner
	// (F36 P1-7) — they removed it (F30), or their saved choices couldn't be read.
	no_pick?: boolean;
}

// DecisionRequest is the body of PUT …/decision (F36, ADR-051 §7). `manual_value` is
// required iff source === 'manual'; a `provider:<name>` must be a currently-matched provider.
// `override` bypasses the Video Title composite-key collision check (HOLODEX-270) — set only
// on a resubmit after the owner has already seen and dismissed a collision verdict.
export interface DecisionRequest {
	source: DecisionSource;
	manual_value?: string;
	override?: boolean;
	// Store an owner-cleared field (ADR-120 D1): `source: 'manual'` with no manual_value.
	// The only way to clear — an empty manual_value alone is refused.
	clear?: boolean;
}

// F44 (ADR-062) — the render-mode vocabulary a promotion may set (F39's five modes; no
// new modes). Empty/`text` is inline text.
export type PromotionRender = '' | 'long_text' | 'chips' | 'url' | 'image_url';

// FieldPromotionRequest is the body of PUT /admin/field-promotions/{entity_type}/{field_key}
// (F44). Every field is optional; an omitted presentation column inherits from the lower
// tiers (provider hint → title-case). `order` positions the field within its group.
export interface FieldPromotionRequest {
	label?: string;
	render?: PromotionRender;
	group?: 'primary' | 'attributes' | 'extended';
	order?: number;
}

// The entity types a promotion may target — a promotion is global per (entity_type,
// field_key), so the affordance passes the row's type, not the entity id being viewed.
export type PromotionEntityType = 'video' | 'person' | 'studio';

// FieldPromotionView is one stored promotion as returned by GET /admin/field-promotions/
// {entity_type} — the Edit editor loads it to pre-fill group/order (not carried on the
// resolved field) so a Save doesn't reset them.
export interface FieldPromotionView {
	field_key: string;
	label?: string;
	render?: PromotionRender;
	group?: 'primary' | 'attributes' | 'extended';
	order?: number;
}

// FieldClaim is one stored claim as returned by GET /admin/field-claims/{entity_type}
// (F49, ADR-074): the provider key `provider:field_key` is a candidate source of
// `canonical` rather than a display-only row of its own. Keyed per (provider, key) — one
// provider's spelling can be claimed while another provider's identical key is not.
export interface FieldClaim {
	provider: string;
	field_key: string;
	canonical: string;
}

// FieldTarget is one field a claim may target, from GET /admin/field-targets/{entity_type}.
// The entity type's EFFECTIVE (post-promotion) field set — the SPA cannot derive it from
// the page, because undecided empty fields never render and are exactly the ones an owner
// needs to attach to. `merge` decides the editor's outcome sentence: a merge field folds
// the attached values in immediately, a replace field keeps its winner and takes the new
// value as a lowest-precedence candidate.
export interface FieldTarget {
	canonical: string;
	label: string;
	merge: boolean;
}

// TagMatch says which people a tag mapping applies to (F100): those whose field shows exactly
// `value`, or a value that ends with it.
export interface TagMatch {
	field_key: string;
	match_kind: 'whole' | 'ending';
	value: string;
}

// TagMapping gives everyone matching it its tags (F100), which come by name. `tagged`: how many
// people have at least one of them because of this mapping.
export interface TagMapping extends TagMatch {
	id: number;
	label: string;
	tags: MappedTag[];
	tagged: number;
}

// MappedTag is one tag of a mapping. `blocked`: its name is on the deny-list. `tagged`: how many
// people have it because of the mapping.
export interface MappedTag {
	id: number;
	name: string;
	blocked: boolean;
	tagged: number;
}

// TagMappingValue is one value of a person's field, with what can be mapped from it: the whole
// value, then its endings from longest to shortest. `in_force` is the id of the mapping that
// applies to the value, or 0.
export interface TagMappingValue {
	value: string;
	in_force: number;
	options: { match_kind: TagMatch['match_kind']; value: string; mapping: TagMapping | null }[];
}

export interface TagMappingField {
	field_key: string;
	values: TagMappingValue[];
}

// TagMappingChange is one save of a mapping: only the tags to add, by name, and to take off.
export interface TagMappingChange extends TagMatch {
	add: string[];
	remove: number[];
}

// TagMappingCounts is what a save would do if it changed everyone now. `people` would gain or
// lose any tag.
export interface TagMappingCounts {
	matches: number;
	more_specific: number;
	people: number;
	add: TagGain[]; // one per name sent, in that order
	remove: TagLoss[];
	outranked: { id: number; name: string; lose: number }[];
}

// TagGain is an added tag: `sent` as it was sent, `name` the tag that leads to. `id` is null for
// a new tag. `gain` leaves out those who have it (`already`) and those the owner took it off
// (`removed`).
export interface TagGain {
	sent: string;
	id: number | null;
	name: string;
	gain: number;
	already: number;
	removed: number;
	near_miss: EntityRef | null;
}

export interface TagLoss {
	id: number;
	name: string;
	lose: number;
	keep: number;
	keep_reason: 'manual' | 'other' | '';
}

// TagMappingLosses is what deleting a mapping would do, to `people` in all.
export interface TagMappingLosses {
	people: number;
	tags: TagLoss[];
}

// CurationAction is a value-level owner decision (F30, ADR-048).
export type CurationAction = 'add' | 'suppress' | 'nowrite';

// CurationRequest records or clears one value-level decision for a field. override
// bypasses the People composite-key collision gate (HOLODEX-272) on a resubmit after
// the owner has already seen and dismissed a collision verdict for this exact edit —
// harmless (ignored server-side) for any field other than a person-typed one.
export interface CurationRequest {
	field: string;
	value: string;
	action: CurationAction;
	override?: boolean;
}

export interface MediaDetailResponse {
	video: Video;
	// metadata and enriched are owner reads only (SEC-21). A visitor gets fields only when
	// resolved is empty, and a resolved field without the owner's keys (decision, candidates,
	// in_sync and the like).
	metadata?: ExtraMetadata[] | null;
	fields?: MappedField[] | null;
	resolved?: ResolvedField[] | null; // unified merged view (F27); supersedes fields when present
	enriched?: EnrichedField[] | null;
	// Studio entities linked to this video (F38, ADR-053): the resolved studio value
	// links to its /studios/{id} page; the link target always matches the displayed
	// value because video_studios is derived from that same resolution (RD1).
	studios?: Studio[] | null;
	// The tags this video's actors save to its file that no other list here has (F98); owner
	// only, absent with none.
	person_file_tags?: PersonFileTag[];
	// The actors' Suggested tags, and their Always tags taken off this video (F102); owner only.
	tag_suggestions?: ActorTag[];
	tags_off?: ActorTag[];
	// Films this video is attached to (F56, design handoff §3a) — non-nil (empty array,
	// never null) when films_enabled is on; empty/omitted when off (server-side gate,
	// same read-suppression as the resolver-source injection at getMedia).
	films?: FilmAttachment[];
	// enrich_queries maps provider name -> the rendered /resolve search query the
	// Enrich picker should default to (F54, ADR-080): each enabled video-capable
	// provider's own precedence chain (operator pattern -> provider-advertised
	// preference -> operator default -> sanitized-title floor) applied server-side to
	// this video's already-resolved fields. A provider absent from the map (e.g.
	// enrichment disabled) falls back to the plain resolved/raw title client-side.
	enrich_queries?: Record<string, string> | null;
	// completeness is the F55.13 per-entity breakdown panel's data, owner-gated
	// like enrich_queries — null for a visitor.
	completeness?: Completeness | null;
	// writeback_status is this video's writeback queue state (ADR-091, HOLODEX-323):
	// whether a job is pending/running, and whether one has failed. Sourced from
	// writeback_queue by video_id, not a client-held job id, so it survives reload,
	// another tab, and a restart. `error` is omitted for a visitor (spec R2.1a) —
	// every writeback.WriteBatch failure embeds absolute filesystem paths, the same
	// class of exposure FilePath/codecs are already redacted for on this response.
	writeback_status?: VideoWritebackStatus;
	// Video file maintenance (F77): owner-only, and absent (not redacted) for a visitor —
	// the lane's state, its error (absolute paths) and the held original are theirs alone.
	maintenance?: import('./maintenance').MaintenanceState;
	// external_links is the provider-link badge projection for video (HOLODEX-394,
	// ADR-098 D4): 0 or 1 entry, built from the resolver's winning external_provider_id
	// rather than entity_external_ids (video has no identity rows). Read-only,
	// visitor-visible; null when the field has no value.
	external_links?: ExternalLink[] | null;
	// playlists this video belongs to (F69 P0-7), visibility-filtered like /playlists:
	// a visitor sees the public ones only. Always present (empty array when none).
	playlists: Playlist[];
}

export interface VideoWritebackStatus {
	pending: boolean;
	failed: boolean;
	error?: string;
}

// WritebackRequest asks the server to embed a batch of resolved field values
// into the media file's tags in a single exiftool pass (F28, ADR-041).
export interface WritebackRequest {
	// The choices behind the values, stored in the same transaction as the queued write
	// (HOLODEX-699). With no fields, they are stored alone.
	decisions?: Array<{ field: string; source: DecisionSource; manual_value?: string; clear?: true }>;
	fields: Array<
		| {
				field: string;
				values: string[];
				source: string;
		  }
		// A cleared field is written as a tag delete (ADR-120 D4). The server accepts it only
		// against a stored cleared decision.
		| { field: string; clear: true }
	>;
}

// A soft-deleted item in the owner's Trash view (F24, ADR-037). purge_at is null
// when auto-purge is disabled (grace = 0) — it lingers until purged manually.
export interface TrashEntry {
	id: number;
	// What the row is (F78 RD7). A film's title is already "Name (Year)".
	kind: 'media' | 'film';
	title: string;
	// Media only: the file the permanent-delete confirm names. A film has no file.
	path?: string;
	deleted_at: string;
	purge_at: string | null;
	// F95: the video went to Trash with its file already missing. It has no path, and its
	// purge never touches disk.
	missing?: boolean;
	missing_since?: string;
}

/** GET /admin/trash/missing (F95): the rule panel and the held-back list. */
export interface TrashMissing {
	/** The owner's limit in days; 0 = missing videos never go to Trash on their own. */
	days: number;
	/** Trash's grace period in days; 0 = no automatic purge. */
	grace_days: number;
	/** Absent when the rule is off. */
	outlook?: {
		due: number;
		counting: number;
		next?: string;
		next_count?: number;
	};
	held: QueuePage<HeldBackEntry>;
}

/** A missing video past the limit that carries the owner's work (F95 P0-4). */
export interface HeldBackEntry {
	id: number;
	title: string;
	missing_since: string;
	work: VideoWork;
}

// QueuePage is an owner queue's list envelope (HOLODEX-587), GET /media's shape: one
// page of items, the total across every page, and the limit/offset the server actually
// used (it clamps them). QueuePageOpts is the request half.
export interface QueuePage<T> {
	items: T[];
	total: number;
	limit: number;
	offset: number;
}
export type QueuePageOpts = {
	limit?: number;
	offset?: number;
};

export interface FacetValue {
	value: string;
	count: number;
}

// Facet is a filterable mapped field plus its distinct values (F20.4).
export interface Facet {
	canonical: string;
	label: string;
	multi: boolean;
	values: FacetValue[];
}

// MetadataKey is one row of the library-wide key-discovery view (F20.9).
export interface MetadataKey {
	source_key: string;
	count: number;
	samples: string[];
	mapped: boolean;
}

export interface SearchResponse {
	videos: Video[] | null;
	people: Person[] | null;
	tags: Tag[] | null;
	studios: Studio[] | null;
	// Backend-populated (HOLODEX-283) — always present, empty when films_enabled is off.
	films: Film[] | null;
}

// "More with …" related-media shelves (ADR-031, QW2/QW3). Either block is null when
// the item has no people / no tags; items is [] when the entity has no other siblings.
export interface RelatedShelf {
	id: number;
	name: string;
	display_name?: string; // person shelf only: the decided name spelling (HOLODEX-461)
	items: Video[];
}

export interface RelatedResponse {
	person: RelatedShelf | null;
	tag: RelatedShelf | null;
}

/** One row of the run strip's jump list (spec RD14): enough to recognise an item. */
export interface MediaBrief {
	id: number;
	title: string;
	duration_sec: number;
	thumbnail_url?: string;
}

// Video playlists (F69, ADR-104): a container of videos with a sort — not an entity.
// `sort` is any browse sort key or 'manual' (the stored position order).
export interface Playlist {
	id: number;
	ref: string; // playlist:<id>
	name: string;
	sort: string;
	visibility: 'private' | 'public';
	item_count: number;
	// Smart playlists (F75, ADR-121): `query` is the stored canonical /media filter,
	// re-run on every read; null for a snapshot (F69) playlist. A smart playlist has no
	// membership and refuses the 'manual' sort.
	// A visitor never gets it (F89 P0-5), so tell smart from snapshot by `smart`.
	query: string | null;
	query_version?: number;
	smart: boolean;
	// F89 P0-2: a smart playlist's cap, null for none; match_count is the uncut count,
	// sent to the owner only when the cap cuts ("31 match, showing 25").
	cap: number | null;
	match_count?: number;
	// "Always shuffle" (RD13): the primary play action is Shuffle. Any playlist.
	play_shuffled: boolean;
	created_at: string;
	updated_at: string;
}

/** Why a smart playlist isn't evaluated (ADR-121 D4/D5, F89 P0-3); the read then
 * returns no items. A visitor gets a bare `owner_only`, never the detail. */
export interface PlaylistStaleRef {
	kind: 'missing' | 'unknown_key' | 'owner_only' | 'invalid' | 'loop' | 'limit' | 'unstable';
	key?: string;
	value?: string;
	/** The reference in this playlist the problem came through: the chip to remove. */
	via?: number;
	/** Current names, for the owner's copy: a loop's whole path, or the playlist at fault. */
	name?: string;
	via_name?: string;
}

/** A refused save's error body (F89 handoff "In-editor problem copy"). */
export interface PlaylistRefusal {
	error: string;
	fix?: string;
	/** The definition's own owner-only condition. */
	owner_only?: boolean;
	stale_refs?: PlaylistStaleRef[];
	/** Further reasons the same draft can't save, each marking its own chip. */
	also?: { error: string; fix: string; via?: number }[];
}

export interface PlaylistResponse {
	playlist: Playlist;
	items: Video[]; // in the playlist's order; trashed videos already dropped
	total: number;
	/** The whole run order. A smart playlist's `items` page; `ids` never does. */
	ids: number[];
	stale_refs: PlaylistStaleRef[];
	seed?: number; // echoed for a 'random' sort so one play-through walks one shuffle
	/** The owner's only: smart playlists whose definition names this one (F89 P0-3). */
	referenced_by?: { id: number; name: string }[];
}

// System Activity — "under the hood" read-model (F21, ADR-028).
export interface ScanSummary {
	trigger: string;
	finished_at: string;
	duration_ms: number;
	seen: number;
	added: number;
	updated: number;
	removed: number;
	skipped: number;
	errors: number;
	// Moved files recognised and ambiguous matches declined (F79 P0-7).
	moved: number;
	ambiguous: number;
}

export interface ScanStatus {
	state: 'idle' | 'running';
	trigger?: string;
	started_at?: string | null;
	last_run: ScanSummary | null;
	next_scheduled_at?: string | null;
}

export interface ThumbnailStats {
	depth: number;
	high: number;
	normal: number;
	in_flight: number;
	workers: number;
}

export interface LibraryCounts {
	videos_active: number;
	videos_inactive: number;
	people: number;
	studios: number;
	tags: number;
}

// Entity refresh sweep (F67 RD5/RD11, ADR-103 D8): the `sweep` block on the
// activity poll. `kind` is the entity type ('person' | 'studio'), never the route
// plural. Counts are per pair; total/done are per entity. last_run outlives the run
// until the next sweep starts or the process restarts.
export type SweepKind = 'person' | 'studio';

export interface SweepCounts {
	linked: number;
	needs_review: number;
	no_candidates: number;
	failed: number;
	skipped: number;
	stale_skipped: number;
}

export interface SweepSkippedProvider {
	provider: string;
	reason: 'stopped responding' | 'rate-limited' | string;
}

export interface SweepSummary extends SweepCounts {
	kind: SweepKind;
	finished_at: string;
	duration_ms: number;
	batch_id: string;
	total: number;
	skipped_providers: SweepSkippedProvider[];
	error?: string;
}

export interface SweepStatus extends SweepCounts {
	state: 'idle' | 'running';
	kind?: SweepKind;
	started_at?: string;
	batch_id?: string;
	total: number;
	done: number;
	last_run: SweepSummary | null;
}

export interface ActivitySystem {
	ready: boolean;
	version: string;
	media_path_present: boolean;
	controls_unauthenticated: boolean;
	uptime_seconds?: number;
}

// Hover montages (F83): the generation mode, and one video's status for the owner.
export type MontageMode = 'off' | 'manual' | 'automatic';

export interface MontageStats extends ThumbnailStats {
	mode: MontageMode;
}

export interface MontageStatus {
	mode: MontageMode;
	state: 'none' | 'waiting' | 'making' | 'ready' | 'failed';
	size_bytes?: number;
	error?: string;
}

export interface Activity {
	scan: ScanStatus;
	thumbnails: ThumbnailStats;
	montages?: MontageStats; // absent when the montage pipeline isn't wired
	library: LibraryCounts;
	system: ActivitySystem;
	sweep: SweepStatus;
}

// JobRun is one row of the 30-day activity history (F21.3).
export interface JobRun {
	id: number;
	kind: string;
	trigger: string;
	status: string;
	started_at: string;
	finished_at: string;
	duration_ms: number;
	seen: number;
	added: number;
	updated: number;
	removed: number;
	skipped: number;
	errors: number;
	error_message?: string;
	detail?: string; // short description for non-scan jobs, e.g. enrich (F22.6b)
	// What this run acted on (ADR-071). Absent for library-wide kinds (scan, the
	// backfills). Not a foreign key — job_runs outlives what it describes, so the
	// id may no longer resolve to a live entity.
	entity_type?: 'video' | 'person' | 'studio';
	entity_id?: number;
	// Writeback snapshot batch (ADR-067) this run belongs to; drives Revert.
	batch_id?: string;
	// Set once the owner has dismissed this failed run (HOLODEX-416, ADR-100).
	// The run itself is untouched — the Log still lists it, with a marker.
	dismissed_at?: string;
}

// One kind's roll-up in the activity digest (ADR-071). last_status is the status
// of the most recent run, so a kind whose latest pass failed reads as failing
// even if older passes in the window succeeded.
export interface JobKindDigest {
	kind: string;
	runs: number;
	errors: number; // undismissed errors only (ADR-100 D3)
	last_run: string;
	last_status: string;
	// True when the newest run is an error the owner has dismissed — the badge
	// mutes instead of staying warn (handoff D5). last_status is still 'error'.
	last_dismissed: boolean;
}

// The activity digest (ADR-071): a per-kind summary plus the window's failed
// runs. Fixed-size — its length tracks the number of job kinds and the (capped)
// failure count, never the number of runs in the window.
export interface JobDigest {
	kinds: JobKindDigest[];
	failures: JobRun[];
}

// Capabilities tells the SPA whether it may act as owner (F21.7).
export interface Capabilities {
	owner: boolean;
	auth_required: boolean;
	// Soft-delete grace window in seconds (F24); 0 = auto-purge disabled.
	delete_grace_period_seconds: number;
	// card_layout is the operator's preferred browse-grid aspect ratio:
	// "wide" (16:9, default) for personal/AMV libraries, "poster" (2:3) for film libraries.
	card_layout: 'wide' | 'poster';
	// person_gallery_max is the per-person 'extra' gallery cap (F25), so the gallery
	// can warn at the limit and offer the owner an explicit over-cap "add anyway".
	person_gallery_max: number;
	// films_enabled gates the Films entity (F56, ADR-085) — routes, nav, video-list
	// hiding, and the resolver-source injection are all suspended when false.
	films_enabled: boolean;
	// public_playlists is the count of visibility=public playlists (F69 OQ1): a visitor's
	// Playlists nav item hides when it is 0. Owner-only counts are never in here.
	public_playlists: number;
}

// Metadata source plugins — People enrichment (F22, ADR-033).

// EnrichSource is one configured provider (no base_url or secrets — F22.9d). Also the
// shape of the public /providers directory (ADR-059), so both the owner enrich controls
// and visitor provenance badges resolve a provider name to its brand icon the same way.
export interface EnrichSource {
	name: string;
	entity_types: string[];
	// icon_url is the served brand-icon URL (ADR-059), present only when a normalized
	// icon is cached for this provider; absent → the SPA renders a monogram.
	icon_url?: string;
}

// EnrichCandidate is one provider match the owner confirms (F22.5b). Confidence stays
// provider-native/advisory; auto_apply is the server-computed verdict derived from it
// (ADR-066 D1, internal/enrich.StrongMatchThreshold) — the client renders auto_apply
// but never re-derives it from a confidence cutoff of its own.
export interface EnrichCandidate {
	external_id: string;
	namespace: string;
	label: string;
	confidence: number;
	disambiguation?: string;
	auto_apply: boolean;
	// profile_url is an optional, provider-supplied link to its own page for this
	// candidate (F47 P1-1/RD6). Scheme-validated server-side, but the client still
	// gates it through isHttpUrl() before rendering as a link (format.ts's standing
	// convention for any provider-supplied URL — belt and suspenders). Absent when
	// the provider doesn't offer one.
	profile_url?: string;
	// detail is the provider's optional per-record summary (F61, contract §2.3):
	// short verbatim lines the picker reveals behind a `details` toggle so the owner
	// can tell apart same-label candidates. Server-capped (8 lines × 256 chars, no
	// newlines) and never `[]` — absent when the provider sent none. Presentation
	// only; never stored or written back.
	detail?: string[];
	// image_url is the provider's optional list-row thumbnail (F64, contract §2.3):
	// a portrait, poster, or logo the picker shows in a fixed 2:3 slot beside the
	// label. Server-gated to the provider's asset-host allowlist (the same gate as a
	// render:image_url field, ADR-056) and absent — never "" — when there is none or
	// it was refused. Rendered by the browser, never fetched or stored by Holodex.
	image_url?: string;
}

// EnrichedField is a resolved field with provenance (F22.7). Provider is the
// source name ("from <provider>"); an empty Provider would denote a file value.
// display hints the render mode: "image_url" → <img>, "long_text" → block paragraph,
// "url" → link (opens in a new tab), absent/other → inline text.
export interface EnrichedField {
	canonical: string;
	label: string;
	display?: 'text' | 'long_text' | 'image_url' | 'url';
	values: string[];
	provider: string;
	external_id?: string;
	fetched_at?: string;
}

// Enrichment review queue (F47 S2, ADR-066). EnrichEntityKind is the enrichment
// entity spine — person | studio | video | film — distinct from EntityKind (F43's
// alias/merge/rename spine), which has no `video` or `film`.
//
// `film` (F59/ADR-089 D5) is the one hardcoded chokepoint that kept films out of the
// SPA's enrichment surface: the backend has had `entity_type: "film"` since ADR-086
// and every enrichment *component* is entity-agnostic, so widening this union (and
// ENRICH_ENTITY_BASE) is what makes films reachable. Film enrich routes are
// registered server-side only when `films_enabled`.
export type EnrichEntityKind = 'person' | 'studio' | 'video' | 'film';

// EnrichQueueProviderState is one row's per-provider status (RD9 — never a single
// collapsed flag). 'unreviewed' | 'not_matched' come from the server (GET
// /owner/enrich-queue); 'auto_applied' only ever exists client-side, set once a
// /resolve+/enrich round-trip actually applies a candidate. Whether the owner has
// merely *opened* an unreviewed provider's picker this session is ephemeral UI
// state, not domain state — it stays local to EnrichQueueRow, not here.
export interface EnrichQueueProviderState {
	provider: string;
	state: 'unreviewed' | 'not_matched' | 'auto_applied';
}

// EnrichQueueRow is one review-queue entity: still missing at least one supporting
// provider's data. `providers` lists only outstanding providers — a linked one is
// simply absent (mirrors internal/repo/enrich_queue.go's EnrichQueueRow).
export interface EnrichQueueRow {
	entity_type: EnrichEntityKind;
	entity_id: number;
	name: string;
	part?: string; // video rows only: resolved part, so three parts of one media read apart (HOLODEX-389)
	providers: EnrichQueueProviderState[];
}

// RefreshAllResult is one provider's outcome from POST .../enrich/refresh-all (RD8/P1-2):
// a linked provider refreshes directly; an unlinked one resolves and either auto-applies a
// single strong match or comes back needs_review — never silently dropped. rate_limited
// (F67 RD8, ADR-103 D4) is a provider whose bucket is paused: the row failed fast with
// retry_after seconds instead of waiting; the other providers' rows are unaffected.
export interface RefreshAllResult {
	provider: string;
	status: 'refreshed' | 'auto_applied' | 'needs_review' | 'no_candidates' | 'rate_limited';
	enriched?: EnrichedField[];
	retry_after?: number;
}

// Per-item metadata refresh outcome (F31, ADR-047). One entry per attempted
// source (file first, then each linked provider). sources_disagree is reserved
// (populated by the future batch op, F31.11); single-item it is false.
export interface RefreshSourceResult {
	source: string; // "file" or the provider name
	ok: boolean;
	changed: boolean;
	error?: string;
}

export interface RefreshReport {
	video_id: number;
	sources: RefreshSourceResult[];
	changed: boolean;
	sources_disagree: boolean;
}

// Filename metadata extraction (F48, ADR-067).

// Result of the on-demand/batch extraction triggers (F48.5a/b) — mirrors
// internal/extract.Result. matched=false means no configured pattern matched
// the filename; fields is then empty.
export interface ExtractionResult {
	matched: boolean;
	fields: Array<{ field: string; outcome: 'noop' | 'auto_applied' | 'logged_only' | 'queued' }>;
}

// ExtractionQueueRow is one pending metadata_extraction_review row,
// video-joined — served by GET /owner/extraction-queue (F48.6). Mirrors
// internal/repo/extraction_review.go's ExtractionQueueRow. suggested_entity_*
// is present only for People/Studio fields carrying a Jaro-Winkler advisory
// match (F48.3d) — never a value the owner has already accepted.
export interface ExtractionQueueRow {
	id: number;
	video_id: number;
	video_title: string;
	part?: string; // resolved part beside the title (HOLODEX-389)
	file_path: string;
	field_key: string;
	filename_value: string;
	tag_value: string;
	confidence: number;
	suggested_entity_id?: number;
	suggested_entity_name?: string;
	// Per-value entity candidates for People/Studio fields (HOLODEX-196 #1):
	// the filename value split into individual names, each resolved against the
	// identity spine. People yields one per person; Studio yields one. Absent
	// for non-entity fields (title, release_date), which stay scalar.
	candidates?: ExtractionCandidate[];
}

// One parsed name from an entity field's filename value, resolved against the
// identity spine — mirrors internal/repo.ExtractionCandidate. entity_id is
// present when the name already exists (entity_name is then its canonical
// spelling, which may differ in case); absent means the name will be created.
export interface ExtractionCandidate {
	name: string;
	entity_id?: number;
	entity_name?: string;
}

// The owner's choice when resolving one ExtractionQueueRow field (F48.6c):
// keep the filename-derived value, keep the file's existing tag value, or
// supply one manually (freeform edit, or an entity picked from a search).
export type ExtractionResolveAction = 'filename' | 'tag' | 'manual';

// One staged-and-not-yet-written change shown in ExtractionPreviewDialog
// (F48.7a) — a queue row's Stage / "Stage edit" action stages one of these;
// "Keep tag"/"Dismiss" never do (they touch no file).
export interface ExtractionPreviewItem {
	reviewId: number;
	videoTitle: string;
	fieldLabel: string;
	oldValue: string;
	newValue: string;
	action: ExtractionResolveAction;
}

// The person's videos are not embedded; the page reads GET /media?person=<id> (HOLODEX-501).
export interface PersonDetailResponse {
	person: Person;
	// F37: unified resolved view (same shape as media detail's resolved[], baseline `record`;
	// `in_sync` is always absent — persons have no file). Supersedes the retired enriched[].
	resolved?: ResolvedField[] | null;
	images?: PersonImageSet; // F25: per-role presence + version + ordered gallery
	// The people linked as similar (F99), in the order shown; hidden people are left out.
	similar_people?: Person[];
	// completeness is the F55.13 per-entity breakdown panel's data, owner-gated
	// like getMedia's enrich_queries — null for a visitor.
	completeness?: Completeness | null;
	// external_links is the HOLODEX-266/ADR-083 provider-link badge projection — one
	// entry per stored entity_external_ids row (0..N), read-only, visitor-visible.
	external_links?: ExternalLink[] | null;
	// skipped_aliases feeds the Aliases panel's collision review line (F58, ADR-088 D5).
	// Owner-gated: the key is absent entirely for a visitor, not null.
	skipped_aliases?: SkippedAlias[];
	// The rows that can be mapped to a tag and have a value (F100). Owner-gated: absent for a visitor.
	tag_mapping_fields?: TagMappingField[];
}

// StudioDetailResponse is GET /studios/{id} (F38, ADR-053): the studio and resolved[] in
// the record vocabulary (in_sync always absent — studios have no file). Details render
// only when a field beyond `name` has a value or a decision. Its videos are read through
// GET /media?studio_id=<id> (HOLODEX-501).
export interface StudioDetailResponse {
	studio: Studio;
	resolved?: ResolvedField[] | null;
	// completeness is the F55.13 per-entity breakdown panel's data, owner-gated
	// like getMedia's enrich_queries — null for a visitor.
	completeness?: Completeness | null;
	// external_links is the HOLODEX-266/ADR-083 provider-link badge projection — one
	// entry per stored entity_external_ids row (0..N), read-only, visitor-visible.
	external_links?: ExternalLink[] | null;
	// skipped_aliases feeds the Aliases panel's collision review line (F58, ADR-088 D5).
	// Owner-gated: the key is absent entirely for a visitor, not null. AliasPanel is
	// reused verbatim on studio, so the payload carries it here too (spec F58 RD8).
	skipped_aliases?: SkippedAlias[];
}

// Film is a first-class entity (F56, ADR-085): unlike Studio/Tag, its video membership
// (film_videos) is an owner ASSERTION, never derived from resolved fields — a film may
// be created and hold zero videos indefinitely. Name+year is its identity key (year
// collisions across different releases are the common case), not a bare unique name.
export interface Film {
	id: number;
	ref: string; // `kind:id` reference handle, server-produced (F60 RD1)
	name: string;
	// The spelling a standing decision on `name` selects (F60 RD9); search results only.
	// `name` stays canonical everywhere — it is what pickers send back for linking.
	display_name?: string;
	year?: number;
	video_count?: number; // scenes only; a full-film file sets has_full_film instead
	has_full_film?: boolean;
	// Self-hosted poster image (F56/HOLODEX-280, ADR-086; edited in the header,
	// HOLODEX-307): owner-editable (upload/replace/remove); present only when the
	// slot is filled. Always populated on both list and detail reads. Mirrors
	// Studio's icon/logo/poster_url fields.
	poster_url?: string;
	// banner_url is the landscape hero behind the film detail header (F59/ADR-089 D4),
	// reusing the provider contract's existing ~16:9 `banner` kind. It took the slot
	// the consumer-less `thumb` role vacated in HOLODEX-307. Detail read only — the
	// films index shows posters, not banners.
	banner_url?: string;
	// aliases are the film's other titles on the identity spine (HOLODEX-376): owner-
	// curated or provider alternative titles. Detail read only.
	aliases?: PersonAlias[];
}

// A withheld films.year fill (F59/ADR-089 D3). Returned on the film enrich-apply
// response when the provider's release year is already held by another film under
// the same name — (name, year) is the film identity key, so the fill is skipped and
// the occupant named rather than swapped or auto-bumped. The enrich itself still
// succeeded; only the identity column was left alone.
export interface FilmYearCollision {
	film_id: number;
	film_name: string;
	year: number;
	// The occupant is in Trash (F78 RD6): offer its restore, never a link to its page.
	trashed?: boolean;
}

// FilmBilledCredit is one cast member the provider billed on the release who appears in
// NO scene the owner holds (F59/ADR-089 D2). It is the *complement* of the film's Cast
// union, never the whole billed list — rendering both in full would be roughly half
// duplicates. Stored nowhere: computed at read time from the enrichment shadow, so
// clearing the provider makes it vanish. `person_id` is set only when the name already
// resolves to somebody in the library (present elsewhere, just not in this film's
// scenes); a name resolving to nobody stays inert text and creates no Person.
export interface FilmBilledCredit {
	name: string;
	person_id?: number;
}

// FilmImageRole is the enum of editable film image slots (F56/HOLODEX-280, ADR-086).
// `banner` (F59/ADR-089 D4) is the landscape hero behind the film header; it replaced
// the former `thumb`, which had no consumer and no producer. Mirrors
// model.ValidFilmImageRole — keep the two in step or an upload 400s.
export type FilmImageRole = "poster" | "banner";

// FilmVideo is one scene/full-film row on a film's detail page (F56): the video plus
// its film_videos attachment attributes. scene_number is null for an unnumbered scene
// (legal, non-colliding); is_full_film splits the detail page's two regions.
export interface FilmVideo {
	video: Video;
	scene_number: number | null;
	is_full_film: boolean;
	// Resolved edition of a full-film file (F60 RD6), stamped by the API for full-film
	// rows only. The film page renders it as a pill; it never resolves edition itself.
	edition?: string;
}

// FilmAttachment is one film a video is linked to — the "Also in: X" badge on the
// film→video candidates picker, and the resolver-source injection's provenance.
export interface FilmAttachment {
	film_id: number;
	film_name: string;
	is_full_film: boolean;
	// null for an unnumbered scene or a full-film attachment (which carries no scene
	// number) — the media detail page's Films section badge shows "#N" or "Full film".
	scene_number: number | null;
	// The film's poster, when it has one — absent otherwise, and the chip falls back to
	// the monogram plate. Same served URL and same upload-over-provider precedence as
	// the film detail page's own poster, so the two never disagree.
	poster_url?: string;
}

// FilmDetailResponse is GET /films/{id} (F56): the film, its resolved[] fields (record
// vocabulary), the two detail-page regions (scenes vs. full_films), and the read-only
// inherited cast/tags/studios (set union over its videos, no relink/prune semantics).
export interface FilmDetailResponse {
	film: Film;
	resolved?: ResolvedField[] | null;
	scenes: FilmVideo[];
	full_films: FilmVideo[];
	cast: Person[];
	tags: Tag[];
	studios: Studio[];
	// billed_absent is `cast`'s complement against the provider's billed list, and
	// billed_total the number of distinct names billed (F59/ADR-089 D2). Both are
	// empty/0 with no provider cast, so an unenriched film renders as it always did.
	// Owner reads only (SEC-21).
	billed_absent?: FilmBilledCredit[] | null;
	billed_total?: number;
	// external_links is the provider-link badge projection (HOLODEX-393, F63 P0-6) —
	// the same read-only 0..N shape person and studio carry.
	external_links?: ExternalLink[] | null;
	// skipped_aliases feeds the Aliases panel's collision review line (F58, ADR-088 D5).
	skipped_aliases?: SkippedAlias[];
}

// One video's outcome from POST /films/{id}/studio/cascade's best-effort per-video
// decide-then-enqueue (F57, HOLODEX-285, ADR-087 D2) -- a collision or error excludes
// only that video, never the whole batch.
export interface FilmStudioCascadeResult {
	video_id: number;
	status: 'enqueued' | 'collision' | 'error';
	conflict?: VideoCollisionRef;
	error?: string;
}

// FilmSceneCollision names the video already occupying a requested scene number
// (409 payload from attach/bulk-attach) — no silent swap, no auto-bump renumbering.
export interface FilmSceneCollision {
	video_id: number;
	video_title: string;
}

// FilmVideoCandidate is one row in the film→video attach picker's result list
// (design handoff §4): the video plus, when it's already linked to a film other than
// the one being edited, which film(s) — so the picker can show an "Also in: X" badge.
export interface FilmVideoCandidate {
	video: Video;
	already_attached: FilmAttachment[];
}

// ExternalLink is one badge-ready outbound link (HOLODEX-266, ADR-083 D2/D3), mirroring
// the Go api.ExternalLink struct: `provider` is the id's namespace (e.g. "imdb"), `label`
// its display text (e.g. "IMDb"), and `url` the server-built outbound link — absent when
// no provider currently advertises a link_templates entry for this (namespace, entity
// kind), the ADR-083 D2 degraded "known to, but nowhere to click through to" state.
export interface ExternalLink {
	provider: string;
	label: string;
	url?: string;
}

export type Resolution = 'All' | 'SD' | 'HD' | 'FHD' | '4K';

// Sort keys accepted by GET /media?sort= (F12.1). Mirrors repo.VideoFilter.orderBy.
// "random" is a seeded shuffle paired with a ?seed= param (ADR-045). enriched_asc/
// desc (F90) are owner-only — the server 401s a non-owner request using them, so the
// frontend must only ever offer/send them when isOwner is true.
export type SortOrder =
	| 'added_desc'
	| 'added_asc'
	| 'updated_desc'
	| 'updated_asc'
	| 'title_asc'
	| 'title_desc'
	| 'duration_desc'
	| 'duration_asc'
	| 'resolution_desc'
	| 'resolution_asc'
	| 'random'
	| 'enriched_asc'
	| 'enriched_desc'
	| 'decisions_desc'
	| 'decisions_asc' // HOLODEX-675: owner-only, like decisions_desc
	| 'size_desc' // HOLODEX-675: owner-only, since a visitor never sees a file's size
	| 'size_asc';

// Sort options for the unpaged People/Tags indexes — the single source of truth for
// both pages. 'name'/'count' map to the server toggle; 'random' is a client-side
// seeded shuffle of the name-ordered list (ADR-045 §3).
export const PEOPLE_TAG_SORTS = ['name', 'count', 'random'] as const;
export type PeopleTagSort = (typeof PEOPLE_TAG_SORTS)[number];

// CompletenessFacet is one scored facet's tier/status on the per-entity
// breakdown panel (F55.13-15) — mirrors internal/resolver.FacetScore.
// not_applicable is still listed (muted status), but is never missing or
// actionable. provider is present only when actionable is true.
export interface CompletenessFacet {
	canonical: string;
	label: string;
	criticality: string;
	tier: 'missing' | 'provider' | 'curated';
	// Plain-text replace field the owner can set from nothing (F60 RD11) — the media page
	// renders a missing curatable facet as an empty SourceBadge row when deep-linked.
	curatable?: boolean;
	not_applicable?: boolean;
	actionable?: boolean;
	provider?: string;
}

// Completeness is one entity's scored facets for the detail page's field list — mirrors
// internal/resolver.Completeness. Present only on an owner-authorized detail response
// (video/person/studio); null for a visitor. The score, extras and actionability it once
// carried were retired (F90 P0-6).
export interface Completeness {
	facets: CompletenessFacet[];
}


// PersonCard is GET /people/{id}/card (F68, HOLODEX-431): the hover card's payload.
// Absent facts are absent keys — the card drops the segment, never renders "—".
// `completeness` rides the owner gate (F65.5): absent for a visitor.
export interface PersonCard {
	id: number;
	ref: string;
	name: string;
	display_name?: string;
	headshot_version?: number;
	video_count: number;
	film_count: number;
	age?: number;
	age_at_death?: number;
	nationality?: string[];
	aliases?: string[];
	external_links?: ExternalLink[];
}

// StudioCard is GET /studios/{id}/card (HOLODEX-653): the studio hover card's
// payload, the sibling of PersonCard. Absent facts are absent keys.
export interface StudioCard {
	id: number;
	ref: string;
	name: string;
	display_name?: string;
	video_count: number;
	film_count: number;
	aliases?: string[];
	external_links?: ExternalLink[];
	logo_url?: string;
	icon_url?: string;
	image_halo?: Partial<Record<StudioImageRole, HaloMode[]>>;
}

// CompletenessQueueRow is one (entity, missing facet) pair in the facet-first
// remediation queue (F55.7, GET /owner/completeness-queue) — mirrors
// internal/api.QueueRow. Exactly one of thumbnail_url/headshot_version/icon_url
// is set, matching entity_type. provider is present only on candidate-ready
// rows (F55.8 DD3).
export interface CompletenessQueueRow {
	entity_type: EnrichEntityKind;
	entity_id: number;
	name: string;
	thumbnail_url?: string;
	headshot_version?: number;
	icon_url?: string;
	icon_halo?: HaloMode[]; // studio rows: the icon's halo modes (HOLODEX-463)
	// Studio rows (F94): the logo URL and per-role halo modes for the hover card's logo box.
	logo_url?: string;
	image_halo?: Partial<Record<StudioImageRole, HaloMode[]>>;
	provider?: string;
	source?: DecisionSource; // what Apply saves; set with provider
}

// CompletenessFacetGroup is one missing-facet group, pre-split into
// candidate-ready and needs-research rows — mirrors internal/api.FacetGroup.
export interface CompletenessFacetGroup {
	canonical: string;
	label: string;
	criticality: string;
	candidate_ready: CompletenessQueueRow[];
	needs_research: CompletenessQueueRow[];
	// The group's row count across every page (HOLODEX-587); the lists hold one page.
	total: number;
}

export interface MediaFilters {
	q?: string;
	// An F87 query (docs/specs/query-language.md) in its canonical form, ANDed with
	// the keys below; parsed only on the server (query.ts).
	expr?: string;
	person?: number[];
	tag?: number[];
	// Studio-entity filter (F38, HOLODEX-120): repeatable ?studio_id, filtering by the
	// derived video_studios link. Distinct from the legacy mapped `studio` string filter
	// (still under `mapped`, kept for REST/MCP back-compat but no longer surfaced in the UI).
	studio_id?: number[];
	// Category filter (HOLODEX-240, ADR-078): repeatable ?category_id, expanded
	// server-side to the category's member tag ids and ORed into the same TagIDs
	// matching the existing `tag` filter uses (no new client-side expansion).
	category?: number[];
	duration_min?: number; // minutes
	duration_max?: number; // minutes
	resolution?: Resolution;
	year_min?: number;
	year_max?: number;
	sort?: SortOrder;
	// seed parameterizes the "random" sort's deterministic shuffle (ADR-045); sent
	// with the API request (paging param) but not the shareable URL. Ignored unless
	// sort==='random'.
	seed?: number;
	mapped?: Record<string, string>; // configurable mapped-field filters (F20.5)
	// Missing-facet filter (F55.6): canonical facet keys the video must be missing
	// (AND semantics across multiple). Owner-only, like the enriched sorts above.
	missing_facet?: string[];
	limit?: number;
	offset?: number;
}
