// Typed client for the Holodex REST API. In dev, Vite proxies /api -> :7800;
// in production the Go binary serves both from the same origin (ADR-007).
import { filtersToParams } from './filters';
import type { FilmSort } from './listState';
import type { ParsedQuery, QueryError, QueryFieldInfo, QueryParseResult } from './query';
import { reauth, editing } from './reauth.svelte';
import { markDataChanged } from './navSnapshot.svelte';
import type { FilterField, FilterList } from './fieldConditions';
import type { MaintenancePreflight } from './maintenance';
import type { RenameHistoryEntry, RenamePlan, RenamePreview, RenameReason, RenameStatus } from './rename';
import type {
	MediaBrief,
	CarryPreview,
	VideoCompare,
	VideoDuplicatePair,
	Activity,
	Capabilities,
	MontageStatus,
	Category,
	PersonCard,
	StudioCard,
	EnrichCandidate,
	EnrichedField,
	EnrichEntityKind,
	EnrichQueueRow,
	EnrichSource,
	DuplicatePair,
	DeniedTag,
	EntityKind,
	EntityRef,
	ExtractionQueueRow,
	ExtractionResolveAction,
	ExtractionResult,
	Facet,
	CompletenessFacetGroup,
	Film,
	FilmYearCollision,
	FilmDetailResponse,
	FilmSceneCollision,
	FilmStudioCascadeResult,
	FilmVideoCandidate,
	JobRun,
	JobDigest,
	MediaDetailResponse,
	MediaFilters,
	MediaListResponse,
	MetadataKey,
	Person,
	PersonAlias,
	PersonDetailResponse,
	PeopleTagSort,
	PersonImageRole,
	PersonImageSet,
	PersonImageWidth,
	ReadbackGap,
	RefreshAllResult,
	RefreshReport,
	RelatedResponse,
	Playlist,
	PlaylistResponse,
	SearchResponse,
	Studio,
	StudioDetailResponse,
	SweepKind,
	StudioImageRole,
	HaloMode,
	FilmImageRole,
	Tag,
	TrashEntry,
	TrashMissing,
	QueuePage,
	QueuePageOpts,
	DuplicateLaneCounts,
	StudioDuplicateEvidence,
	Video,
	VideoCollisionRef,
	WritebackRequest,
	CurationRequest,
	DecisionRequest,
	DecisionSource,
	FieldClaim,
	FieldPromotionRequest,
	FieldPromotionView,
	FieldTarget,
	PromotionEntityType,
	TagMapping,
	TagMappingChange,
	TagMappingCounts,
	TagMappingLosses,
	TagMatch
} from './types';

const BASE = '/api/v1';

// The REST base segment for each identity entity (F43, ADR-061) — the shared
// alias/merge/rename client trio routes through this map instead of hardcoding a path
// per entity.
const ENTITY_BASE: Record<EntityKind, string> = {
	person: 'people',
	studio: 'studios',
	tag: 'tags',
	film: 'films'
};

// The REST base segment for each enrichment entity (F47, ADR-066) — 'video' rides
// /media, so this can't reuse ENTITY_BASE (F43's alias/merge/rename spine has no video).
// Exported for CompletenessQueueRow, which links to the same entity pages by kind.
export const ENRICH_ENTITY_BASE: Record<EnrichEntityKind, string> = {
	person: 'people',
	studio: 'studios',
	video: 'media',
	film: 'films'
};

// ApiError carries the HTTP status so callers can branch on it (e.g. a 401 owner
// expiry) without parsing the message string. Extends Error, so existing
// toMessage()/catch sites keep working unchanged.
export class ApiError extends Error {
	constructor(
		readonly status: number,
		path: string,
		message?: string,
		// The decoded JSON error body, for a caller that reads more than `error` (a template list's
		// per-row refusals, an undo's refusal reason).
		readonly body?: Record<string, unknown>
	) {
		super(message ?? `API ${path} failed: ${status}`);
		this.name = 'ApiError';
	}
}

// ReauthError signals that an upstream auth proxy (Authentik ForwardAuth) expired
// and 302-redirected our request cross-origin to the IdP (HOLODEX-127). It is
// deliberately distinct from ApiError 401 — that is Holodex's *own* owner-session
// expiry (ADR-046). A background fetch cannot follow the cross-origin redirect (it
// hits a CORS wall and rejects with an opaque TypeError), so we detect the redirect
// with `redirect: 'manual'` and recover via a top-level navigation instead.
export class ReauthError extends Error {
	constructor() {
		// Owner-facing: a held write (HOLODEX-502) leaves the caller's inline error on
		// screen beside the banner, so it reads as copy, not a diagnostic.
		super("Your sign-in expired, so this change wasn't saved.");
		this.name = 'ReauthError';
	}
}

// triggerReauth recovers from a ForwardAuth expiry with a *top-level* navigation:
// only a document-level request can follow the cross-origin 302, silently
// re-establishing the outpost session via the still-valid Authentik SSO cookie (or
// cleanly landing on the login flow if that has lapsed too). Guarded so the many
// concurrent authed requests (the 3 s poll, in-flight loads) trigger at most one
// reload; the flag resets naturally when the fresh document loads.
//
// The reload is *held* instead (HOLODEX-502) when it would lose something: a
// redirected write never reached Holodex, and unsaved input would be wiped. The
// layout then shows a banner and the owner signs in again in another tab.
let reauthTriggered = false;
export function triggerReauth(write = false): void {
	if (typeof window === 'undefined') return;
	// A change already owed ('write'/'resubmit') stays owed: a later background
	// read must not reload it away, even when no input event marked the page dirty
	// (a button-only action), and a second lapse after signing back in owes it again.
	const owed = write || reauth.hold === 'write' || reauth.hold === 'resubmit';
	if (owed || editing()) {
		reauth.hold = owed ? 'write' : 'edit';
		return;
	}
	if (reauthTriggered) return;
	reauthTriggered = true;
	window.location.assign(window.location.href);
}

// checkRedirect turns a manually-handled ForwardAuth redirect into a recoverable
// signal. With `redirect: 'manual'` the browser returns an opaque redirect
// (type 'opaqueredirect', status 0) rather than following it into a CORS failure;
// we kick off the top-level re-auth and throw ReauthError so callers can suppress
// their transient error UI. Called before res.ok/json() (json() would throw on an
// opaque response). Any other response means the proxy let us through again, so
// a held re-auth is over; a failed write still needs saving ('resubmit').
function checkRedirect(res: Response, write = false): void {
	if (res.type === 'opaqueredirect') {
		triggerReauth(write);
		throw new ReauthError();
	}
	if (reauth.hold === 'edit') reauth.hold = null;
	else if (reauth.hold === 'write') reauth.hold = 'resubmit';
	if (write && res.ok) {
		// Every successful write passes here, so this is where restored list snapshots
		// learn they're stale (HOLODEX-190) — no mutation site has to know which list
		// holds its item.
		markDataChanged();
		reauth.dirty = false;
		if (reauth.hold === 'resubmit') reauth.hold = null;
	}
}

async function get<T>(path: string, fetchFn: typeof fetch = fetch, init?: RequestInit): Promise<T> {
	const res = await fetchFn(`${BASE}${path}`, { redirect: 'manual', ...init });
	checkRedirect(res);
	if (!res.ok) {
		throw new ApiError(res.status, path);
	}
	return res.json() as Promise<T>;
}

// Owner auth (ADR-046). The SPA authenticates once via POST /session, which sets
// an HttpOnly session cookie — the token itself is never held in JS (no
// localStorage/sessionStorage; ADR-030 condition 2: avoid XSS exfiltration). The
// cookie carries auth across reloads and rides every authed request via
// credentials: 'same-origin'.
const CREDS: RequestCredentials = 'same-origin';

// startSession exchanges the admin token for the session cookie. remember=true
// requests the longer "trust this device" lifetime. The token travels only in the
// X-Admin-Token header of this single request, never persisted client-side.
export async function startSession(token: string, remember = false): Promise<void> {
	const res = await fetch(`${BASE}/session${remember ? '?remember=1' : ''}`, {
		method: 'POST',
		credentials: CREDS,
		redirect: 'manual',
		headers: { 'X-Admin-Token': token.trim() }
	});
	checkRedirect(res);
	if (!res.ok) {
		throw new ApiError(res.status, '/session');
	}
}

// endSession signs the owner out (clears the cookie). Best-effort: a network
// failure is swallowed. A lapsed ForwardAuth session still triggers the usual
// top-level reauth reload (checkRedirect/triggerReauth) — only the resulting
// ReauthError is swallowed here so the caller doesn't also see an error.
export async function endSession(): Promise<void> {
	try {
		const res = await fetch(`${BASE}/session`, {
			method: 'DELETE',
			credentials: CREDS,
			redirect: 'manual'
		});
		checkRedirect(res);
	} catch {
		// best-effort — ignore
	}
}

// getAuthed is get() sending the session cookie for the owner surface.
const getAuthed = <T>(path: string): Promise<T> => get<T>(path, fetch, { credentials: CREDS });

// sendAuthed issues a write (POST/PUT/DELETE) on the owner surface carrying the
// session cookie and an optional JSON body, returning the decoded response (or {}).
async function sendAuthed<T>(method: 'POST' | 'PUT' | 'PATCH' | 'DELETE', path: string, body?: unknown): Promise<T> {
	const res = await fetch(`${BASE}${path}`, {
		method,
		credentials: CREDS,
		redirect: 'manual',
		headers: { ...(body ? { 'Content-Type': 'application/json' } : {}) },
		body: body ? JSON.stringify(body) : undefined
	});
	checkRedirect(res, true);
	if (!res.ok && res.status !== 204) {
		// The body's `error` is the owner-facing line when the server wrote one (a
		// paused provider's "tmdb is rate-limiting — try again in 42 s", ADR-103 D4);
		// uploadAuthed already does this, and the status still rides on the error.
		const body = (await res.json().catch(() => ({}))) as { error?: string };
		throw new ApiError(res.status, path, body.error, body);
	}
	return (res.status === 204 ? {} : await res.json().catch(() => ({}))) as T;
}

// sendConflictable is sendAuthed's sibling for owner mutations that can resolve a
// composite-key collision as `{conflict}` instead of throwing: curateMedia and
// setFieldDecision (HOLODEX-270/272, VideoCollisionRef), and the film attach
// endpoints (F56, FilmSceneCollision naming the scene-number occupant). Any other
// 409 (e.g. "item deleted") still throws, or a caller checking only
// `if (res.conflict)` would fall through to its success path.
async function sendConflictable<TReq, TConflict = VideoCollisionRef>(
	method: 'POST' | 'PUT' | 'PATCH',
	path: string,
	body: TReq
): Promise<{ conflict?: TConflict }> {
	const res = await fetch(`${BASE}${path}`, {
		method,
		credentials: CREDS,
		redirect: 'manual',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify(body)
	});
	checkRedirect(res, true);
	if (res.status === 409) {
		const conflictBody = (await res.json().catch(() => ({}))) as { conflict?: TConflict };
		if (conflictBody.conflict) return { conflict: conflictBody.conflict };
		throw new ApiError(res.status, path);
	}
	if (!res.ok && res.status !== 204) {
		throw new ApiError(res.status, path);
	}
	return {};
}

// collisionMessage words a setFieldDecision collision for callers with no verdict card
// to show it in. Only a Custom value has text to quote; a source pick (a provider's
// studio, say) names the field instead.
export function collisionMessage(
	canonical: string,
	manualValue: string | undefined,
	conflict: VideoCollisionRef
): string {
	const what = manualValue === undefined ? `This ${canonical}` : `"${manualValue}"`;
	return `${what} already matches another video: ${conflict.title}`;
}

// sendMaintenance queues a maintenance job (F77). A 409 carrying a refusal reason (the
// re-run preflight, or another job already in flight) resolves as `{ refused }`; any other
// failure throws like sendAuthed.
async function sendMaintenance(
	path: string,
	body?: unknown
): Promise<{ refused?: MaintenancePreflight }> {
	const multipart = body instanceof FormData; // the browser sets the boundary
	const res = await fetch(`${BASE}${path}`, {
		method: 'POST',
		credentials: CREDS,
		redirect: 'manual',
		headers: { ...(body && !multipart ? { 'Content-Type': 'application/json' } : {}) },
		body: multipart ? body : body ? JSON.stringify(body) : undefined
	});
	checkRedirect(res, true);
	if (res.status === 409) {
		const refused = (await res.json().catch(() => ({}))) as MaintenancePreflight & { error?: string };
		if (refused.reason) return { refused };
		throw new ApiError(res.status, path, refused.error);
	}
	if (!res.ok) {
		const err = (await res.json().catch(() => ({}))) as { error?: string };
		throw new ApiError(res.status, path, err.error);
	}
	return {};
}

// uploadAuthed POSTs multipart FormData on the owner surface with the session
// cookie (no Content-Type — the browser sets the multipart boundary). Returns the
// decoded JSON body. A 409 is surfaced verbatim so callers can show "gallery is full".
async function uploadAuthed<T>(path: string, form: FormData): Promise<T> {
	const res = await fetch(`${BASE}${path}`, {
		method: 'POST',
		credentials: CREDS,
		redirect: 'manual',
		body: form
	});
	checkRedirect(res, true);
	if (!res.ok) {
		const body = (await res.json().catch(() => ({}))) as { error?: string };
		throw new ApiError(res.status, path, body.error);
	}
	return res.json() as Promise<T>;
}

// uploadEntityImage builds the multipart body shared by every single-slot entity
// image upload (Studio F51/Film F56 — HOLODEX-286); only the URL path segment and
// role type differ per entity.
function uploadEntityImage(kind: 'studios' | 'films', id: number, file: File, role: string) {
	const form = new FormData();
	form.append('image', file);
	return uploadAuthed<{ id: number; version: number }>(`/${kind}/${id}/images/${role}`, form);
}

function buildQuery(f: MediaFilters): string {
	const s = filtersToParams(f).toString();
	return s ? `?${s}` : '';
}

// queueQuery builds an owner queue's query string (HOLODEX-587): limit/offset plus the
// queue's own narrowing params, dropping the unset ones. A list value repeats its key.
function queueQuery(params: Record<string, string | number | readonly string[] | undefined>): string {
	const p = new URLSearchParams();
	for (const [k, v] of Object.entries(params)) {
		if (Array.isArray(v)) for (const x of v) p.append(k, x);
		else if (v !== undefined) p.set(k, String(v));
	}
	const s = p.toString();
	return s ? `?${s}` : '';
}

// The paged entity-list read (F80): People, Studios, Tags, and the /tags categories and
// /films pages. sort 'name' is the server default, so it's left off the URL.
export interface EntityListOpts {
	sort?: PeopleTagSort | 'enriched_asc' | 'enriched_desc';
	q?: string;
	seed?: number;
	limit?: number;
	offset?: number;
	letters?: boolean;
	// People and Studios' owner-only filters (F90 P0-3): provider link, and fields that
	// show a value (has) or don't (missing). The server 401s them for anyone else.
	link?: 'linked' | 'unlinked';
	has?: readonly string[];
	missing?: readonly string[];
	// People's tag query (F87 P0-16), and one value of one attribute (F101); both are open to
	// visitors. The pair goes as the URL holds it, and the server refuses a half or repeated one.
	expr?: string;
	attr?: readonly string[];
	value?: readonly string[];
}
export type EntityListPage<T> = QueuePage<T> & { letters?: Record<string, number>; attr_label?: string };

function entityListQuery(o: Omit<EntityListOpts, 'sort'> & { sort?: EntityListOpts['sort'] | FilmSort }): string {
	return queueQuery({
		sort: o.sort && o.sort !== 'name' ? o.sort : undefined,
		q: o.q?.trim() || undefined,
		seed: o.sort === 'random' ? o.seed : undefined,
		limit: o.limit,
		offset: o.offset || undefined,
		letters: o.letters ? 1 : undefined,
		link: o.link,
		has: o.has,
		missing: o.missing,
		expr: o.expr,
		attr: o.attr,
		value: o.value
	});
}

// The person image routes' query: `v` busts the immutable cache after a replace, `w` asks for
// a width tier (HOLODEX-332). With neither, the URL is the bare route.
type PersonImageURLOpts = { version?: number; width?: PersonImageWidth };

function personImageQuery(opts?: PersonImageURLOpts): string {
	const q = [opts?.version ? `v=${opts.version}` : '', opts?.width ? `w=${opts.width}` : '']
		.filter(Boolean)
		.join('&');
	return q ? `?${q}` : '';
}

export type RenamePlanQuery = { reason?: RenameReason | 'all'; offset?: number; limit?: number; videoId?: number };

function renamePlanQuery(q: RenamePlanQuery): string {
	const p = new URLSearchParams();
	if (q.reason) p.set('reason', q.reason);
	if (q.offset) p.set('offset', String(q.offset));
	if (q.limit) p.set('limit', String(q.limit));
	if (q.videoId) p.set('video_id', String(q.videoId));
	const s = p.toString();
	return s ? `?${s}` : '';
}

export const api = {
	listMedia: (f: MediaFilters = {}, fetchFn?: typeof fetch) =>
		get<MediaListResponse>(`/media${buildQuery(f)}`, fetchFn),

	// The ordered ids of every video a /media query matches, uncapped (ADR-121 D7): the
	// source of a Play all / Shuffle run over a grid. `query` is the canonical filter
	// string (no sort or paging); a 'random' sort echoes the seed it ordered by.
	mediaIds: (query: string, sort?: string, seed?: number) => {
		const p = new URLSearchParams(query);
		if (sort) p.set('sort', sort);
		if (seed != null) p.set('seed', String(seed));
		return get<{ ids: number[]; seed?: number }>(`/media/ids?${p}`);
	},

	// Title, length and thumbnail for each of a run's ids, in their order (spec RD14): the
	// jump list's rows. The server takes 1000 ids a request, so a long run goes in chunks.
	// An id the server leaves out (deleted since the run started) is simply missing.
	mediaBrief: async (ids: number[]): Promise<MediaBrief[]> => {
		const chunks: number[][] = [];
		for (let i = 0; i < ids.length; i += 1000) chunks.push(ids.slice(i, i + 1000));
		const parts = await Promise.all(
			chunks.map((c) =>
				get<{ items: MediaBrief[] }>('/media/brief', fetch, {
					method: 'POST',
					headers: { 'Content-Type': 'application/json' },
					body: JSON.stringify({ ids: c })
				})
			)
		);
		return parts.flatMap((p) => p.items);
	},

	getMedia: (id: number, fetchFn?: typeof fetch) =>
		get<MediaDetailResponse>(`/media/${id}`, fetchFn),

	// "More with …" related shelves for a media item (ADR-031).
	related: (id: number, fetchFn?: typeof fetch) =>
		get<RelatedResponse>(`/media/${id}/related`, fetchFn),

	// A playlist with its items in the playlist's order (F69). Visibility-filtered
	// server-side: a visitor asking for a private playlist gets the same 404 as an
	// unknown id. `seed` parameterizes a 'random' sort (ADR-045). A smart playlist
	// (F75) pages its items with `page`, as /media does; `ids` is always whole.
	getPlaylist: (id: number, seed?: number, page?: { limit: number; offset: number }) => {
		const p = new URLSearchParams();
		if (seed != null) p.set('seed', String(seed));
		if (page) {
			p.set('limit', String(page.limit));
			p.set('offset', String(page.offset));
		}
		const qs = p.toString();
		return get<PlaylistResponse>(`/playlists/${id}${qs ? `?${qs}` : ''}`);
	},

	// Every playlist the viewer may see, updated_at DESC (owner: all; visitor: public).
	listPlaylists: () => get<{ items: Playlist[] }>(`/playlists`),

	// Owner writes (F69 P0-3/P0-7/P0-8). `from_query` is the F4.7 shareable filter
	// string: the server snapshots that whole browse result as the membership. `query`
	// (F75) instead stores the filter as a smart playlist, re-run on every read; the
	// server canonicalises it and takes its `sort` as the playlist's.
	createPlaylist: (body: {
		name: string;
		sort?: string;
		visibility?: Playlist['visibility'];
		from_query?: string;
		query?: string;
	}) => sendAuthed<{ playlist: Playlist }>('POST', `/playlists`, body),
	// `query` and `cap` are Save definition's (smart playlists only).
	updatePlaylist: (
		id: number,
		patch: {
			name?: string;
			sort?: string;
			visibility?: Playlist['visibility'];
			query?: string;
			play_shuffled?: boolean;
			cap?: number | null; // null clears it (F89 P0-2)
		}
	) => sendAuthed<{ playlist: Playlist }>('PATCH', `/playlists/${id}`, patch),
	// Would this draft save? Runs every rule of the PATCH and writes nothing (F89 P0-4). A
	// refusal throws an ApiError whose body is a PlaylistRefusal.
	checkPlaylist: (id: number, patch: { query?: string; sort?: string; cap?: number | null }) =>
		sendAuthed<{ ok: true }>('PATCH', `/playlists/${id}?check=1`, patch),
	// Turns a smart playlist into a fixed (snapshot) one holding its current result.
	freezePlaylist: (id: number) => sendAuthed<{ playlist: Playlist }>('POST', `/playlists/${id}/freeze`),
	deletePlaylist: (id: number) => sendAuthed<Record<string, never>>('DELETE', `/playlists/${id}`),
	// Membership: PUT is idempotent (adding a member again is a no-op, spec RD9).
	addPlaylistVideo: (id: number, videoId: number) =>
		sendAuthed<{ playlist: Playlist }>('PUT', `/playlists/${id}/videos/${videoId}`),
	removePlaylistVideo: (id: number, videoId: number) =>
		sendAuthed<Record<string, never>>('DELETE', `/playlists/${id}/videos/${videoId}`),

	// `version` (the file's mtime) busts the browser's media cache when the file changes in
	// place, e.g. after a flip (F77); the stream handler ignores the query.
	streamURL: (id: number, version?: string) =>
		`${BASE}/media/${id}/stream${version ? `?v=${encodeURIComponent(version)}` : ''}`,

	thumbnailURL: (id: number) => `${BASE}/media/${id}/thumbnail`,

	// Append a client-side reload counter to a thumbnail URL after a regenerate or
	// writeback, forcing the <img>/<video poster> to re-fetch within the session.
	// The base may already carry the server's ?v={mtime} token, so join with & when
	// a query string is present. n=0 leaves the URL untouched (no cache-bust yet).
	thumbnailReload: (url: string, n: number) =>
		n > 0 ? `${url}${url.includes('?') ? '&' : '?'}r=${n}` : url,

	// Request re-extraction. Returns the HTTP status: 200 = embedded art extracted
	// synchronously, 202 = queued for frame generation.
	regenerateThumbnail: async (id: number, fetchFn: typeof fetch = fetch): Promise<number> => {
		const res = await fetchFn(`${BASE}/media/${id}/thumbnail`, {
			method: 'POST',
			credentials: CREDS,
			redirect: 'manual'
		});
		checkRedirect(res, true);
		if (!res.ok && res.status !== 202) {
			throw new Error(`regenerate thumbnail failed: ${res.status}`);
		}
		return res.status;
	},

	// Hover montages (F83). The file is public like the still; the request (it starts
	// ffmpeg work) and the status are owner-only. `n` is a client reload counter for the
	// media page's Preview after a remake.
	montageURL: (id: number, n = 0) => `${BASE}/media/${id}/montage${n > 0 ? `?r=${n}` : ''}`,
	montageStatus: (id: number) => getAuthed<MontageStatus>(`/media/${id}/montage/status`),
	requestMontage: (id: number) => sendAuthed<{ status: string }>('POST', `/media/${id}/montage`),

	// Video poster upload (F52, HOLODEX-252). The poster IS the existing thumbnail
	// (ADR-009) — upload adds a new highest-precedence tier to that same pipeline,
	// so the caller bumps its existing thumbnail cache-bust counter on success,
	// exactly like regenerateThumbnail.
	uploadVideoPoster: (id: number, file: File) => {
		const form = new FormData();
		form.append('image', file);
		return uploadAuthed<Record<string, never>>(`/media/${id}/poster`, form);
	},

	// A frame picked in the frame picker (F84) — its own slot, decided as `local:frame` (F85).
	// `at` is the frame's time in seconds, for the tile's "frame at" title (P1-1).
	saveVideoPosterFrame: (id: number, file: File, at: number) => {
		const form = new FormData();
		form.append('image', file);
		return uploadAuthed<Record<string, never>>(`/media/${id}/poster/frame?at=${Math.max(0, at).toFixed(3)}`, form);
	},

	deleteVideoPoster: (id: number) => sendAuthed<Record<string, never>>('DELETE', `/media/${id}/poster`),

	// Person images (F25, ADR-038). Reads are public; a filled role serves the real
	// JPEG, an empty one a themed placeholder (the server picks the silhouette from the
	// person's gender). Pass version for the immutable cache-bust after a replace, and
	// width for a downsized tier (no width = the original).
	personImageURL: (id: number, role: PersonImageRole, opts?: PersonImageURLOpts): string =>
		`${BASE}/people/${id}/image/${role}${personImageQuery(opts)}`,

	// A specific gallery image by id, version-stamped for the immutable cache. Mirrors
	// personImageURL's opts so callers don't hand-append the query.
	personGalleryImageURL: (id: number, imageId: number, opts?: PersonImageURLOpts): string =>
		`${BASE}/people/${id}/images/${imageId}${personImageQuery(opts)}`,

	// Owner-gated mutations (ADR-030). Upload posts a multipart {image, role};
	// 409 surfaces "gallery is full" via uploadAuthed's error. allowOverCap lets the
	// owner deliberately exceed the gallery cap (F25); ignored for core roles.
	uploadPersonImage: (id: number, file: File, role: PersonImageRole, allowOverCap = false) => {
		const form = new FormData();
		form.append('image', file);
		form.append('role', role);
		if (allowOverCap) form.append('allow_over_cap', 'true');
		return uploadAuthed<{ id: number; version: number }>(`/people/${id}/image`, form);
	},

	deletePersonImage: (id: number, imageId: number) =>
		sendAuthed<Record<string, never>>('DELETE', `/people/${id}/images/${imageId}`),

	// Promote a gallery extra into a core slot (a copy; the original is untouched).
	promotePersonImage: (id: number, imageId: number, role: PersonImageRole) =>
		sendAuthed<{ id: number; version: number }>(
			'POST',
			`/people/${id}/images/${imageId}/promote`,
			{ role }
		),

	// Persist gallery order; returns the refreshed image set.
	reorderPersonImages: (id: number, order: number[]) =>
		sendAuthed<{ images: PersonImageSet }>('POST', `/people/${id}/images/reorder`, { order }),

	// The People / Studios / Tags / Films lists page server-side (F80): sort name|count|
	// random (random with the session seed, so pages tile — ADR-045), q searches the
	// whole library, and letters asks for the A–Z restart offsets. enriched_asc/desc
	// (F90) is owner-only — the server 401s a non-owner request using it; callers gate
	// on isOwner before passing it.
	listPeople: (opts: EntityListOpts = {}, fetchFn?: typeof fetch) =>
		get<EntityListPage<Person>>(`/people${entityListQuery(opts)}`, fetchFn),

	getPerson: (id: number, fetchFn?: typeof fetch) =>
		get<PersonDetailResponse>(`/people/${id}`, fetchFn),

	// The image read model alone — the post-mutation refresh, so an upload or
	// gallery edit never refetches the full detail payload.
	getPersonImages: (id: number, fetchFn?: typeof fetch) =>
		get<PersonImageSet>(`/people/${id}/images`, fetchFn),

	listTags: (opts: EntityListOpts = {}, fetchFn?: typeof fetch) =>
		get<EntityListPage<Tag>>(`/tags${entityListQuery(opts)}`, fetchFn),

	getTag: (id: number, fetchFn?: typeof fetch) =>
		get<{ tag: Tag; people: Person[] }>(`/tags/${id}`, fetchFn),

	// Owner-only manual delete (HOLODEX-657); deny also deny-lists the name.
	deleteTag: (id: number, deny: boolean) =>
		sendAuthed<Record<string, never>>('DELETE', `/tags/${id}${deny ? '?deny=1' : ''}`),

	// Tag hierarchy (F50, ADR-075 D1) — the /tags pill-menu "Set parent…"/"Clear
	// parent" action. parentId: null clears to root. A 400 with {cycle: true}
	// means the proposed parent is the tag itself or one of its own descendants
	// — surfaced as `cycle` (not thrown) so the caller can show the ADR-075
	// D1 cycle message inline, mirroring addEntityAlias/renameEntity's own
	// conflict-as-return-value shape rather than exception-based branching.
	// The caller always reloads the tag list on success, so the mutated tag
	// itself isn't parsed out of the response body.
	setTagParent: async (id: number, parentId: number | null): Promise<{ cycle?: boolean }> => {
		const path = `/tags/${id}/parent`;
		const res = await fetch(`${BASE}${path}`, {
			method: 'POST',
			credentials: CREDS,
			redirect: 'manual',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({ parent_id: parentId })
		});
		checkRedirect(res, true);
		const body = (await res.json().catch(() => ({}))) as { cycle?: boolean };
		if (res.status === 400) {
			if (body.cycle) return { cycle: true };
			throw new ApiError(res.status, path);
		}
		if (!res.ok) {
			throw new ApiError(res.status, path);
		}
		return {};
	},

	// Tag Categories (HOLODEX-240, ADR-078) — hand-curated grouping, no alias/merge
	// spine, so this is its own small trio rather than riding ENTITY_BASE. Reads
	// are public; mutations owner-gated. A 409 from create/rename means the name
	// collides with a tag or another category — the caller reads `err.status` off
	// the thrown ApiError (same convention as addVideoTag/attachVideoTag's 422/400).
	// opts.q (HOLODEX-586) keeps the names containing it, closest first (exact, prefix,
	// word start, other substring), capped server-side at 25 — the category picker's
	// typed search. Without it, every category.
	listCategories: (opts: { q?: string } = {}, fetchFn?: typeof fetch) =>
		get<{ items: Category[] }>(`/categories${opts.q ? `?q=${encodeURIComponent(opts.q)}` : ''}`, fetchFn),

	// One page of the categories in name order, for the /tags list (F80). q filters by
	// substring here and is neither capped nor ranked (that's listCategories' picker read).
	pageCategories: (opts: Pick<EntityListOpts, 'q' | 'limit' | 'offset'>, fetchFn?: typeof fetch) =>
		get<EntityListPage<Category>>(`/categories${entityListQuery({ limit: 50, ...opts })}`, fetchFn),

	getCategory: (id: number, fetchFn?: typeof fetch) =>
		get<{ category: Category }>(`/categories/${id}`, fetchFn),

	createCategory: (name: string) => sendAuthed<{ category: Category }>('POST', `/categories`, { name }),

	renameCategory: (id: number, name: string) =>
		sendAuthed<{ category: Category }>('POST', `/categories/${id}/rename`, { name }),

	deleteCategory: (id: number) => sendAuthed<Record<string, never>>('DELETE', `/categories/${id}`),

	assignCategoryTags: (id: number, tagIds: number[]) =>
		sendAuthed<{ category: Category }>('POST', `/categories/${id}/tags`, { tag_ids: tagIds }),

	unassignCategoryTags: (id: number, tagIds: number[]) =>
		sendAuthed<{ category: Category }>('DELETE', `/categories/${id}/tags`, { tag_ids: tagIds }),

	// Resolve-or-create a tag by name with no video attach (HOLODEX-240) — the
	// /categories/{id} "+ Add tag" control's first step; the caller then assigns
	// the returned id via assignCategoryTags. Same 422/400/409 status contract as
	// addVideoTag (deny-list / too long / collides with a category).
	resolveOrCreateTag: (name: string) => sendAuthed<{ tag: Tag }>('POST', `/tags`, { name }),

	// Studio entities (F38, ADR-053). Same paged list contract as listPeople. Detail
	// carries resolved[] in the record vocabulary (no in_sync) plus the studio's videos.
	listStudios: (opts: EntityListOpts = {}, fetchFn?: typeof fetch) =>
		get<EntityListPage<Studio>>(`/studios${entityListQuery(opts)}`, fetchFn),

	getStudio: (id: number, fetchFn?: typeof fetch) =>
		get<StudioDetailResponse>(`/studios/${id}`, fetchFn),

	// Studio images (F51, ADR-079): three owner-editable core roles (icon/logo/
	// poster), no gallery. Reads are public; a filled role serves the real JPEG, an
	// empty one 404s (the SPA renders its own fallback — no server-side placeholder,
	// unlike Person). The served, cache-busted URL is already embedded in the Studio
	// object (icon_url/logo_url/poster_url) — no client-side URL builder needed, mirrors
	// how Studio.logo_url worked pre-F51.
	uploadStudioImage: (id: number, file: File, role: StudioImageRole) =>
		uploadEntityImage('studios', id, file, role),

	deleteStudioImage: (id: number, role: StudioImageRole) =>
		sendAuthed<Record<string, never>>('DELETE', `/studios/${id}/images/${role}`),

	// A tag's one poster image (F82): owner upload/replace/remove. The role argument is
	// only there to fit EntityImageSlot's upload/remove shape; a tag has the one slot.
	uploadTagImage: (id: number, file: File, _role: 'poster') => {
		const form = new FormData();
		form.append('image', file);
		return uploadAuthed<{ id: number; version: number }>(`/tags/${id}/image`, form);
	},

	deleteTagImage: (id: number, _role: 'poster') =>
		sendAuthed<Record<string, never>>('DELETE', `/tags/${id}/image`),

	// Owner's per-role halo choice for one palette mode (HOLODEX-463, ADR-109).
	setStudioImageHalo: (id: number, role: StudioImageRole, mode: HaloMode, on: boolean) =>
		sendAuthed<Record<string, never>>('PUT', `/studios/${id}/images/${role}/halo`, { mode, on }),

	// Film entities (F56, ADR-085): the first entity whose video membership is an owner
	// assertion, not a derived link — see docs/architecture/archive/ADR-085-films-entity.md.
	// Reads are public (gated on films_enabled server-side at Mount); mutations are
	// owner-gated. ?q= name-searches (FTS); ?person_id=/?studio_id=/?tag_id= filter to
	// films whose video union includes that entity (mutually exclusive with ?q).
	// The /films list itself: one page in a FILM_SORTS order (F80). The
	// search and entity reads below stay unpaged (bounded / scoped server-side).
	pageFilms: (opts: Pick<EntityListOpts, 'seed' | 'limit' | 'offset'> & { sort?: FilmSort }, fetchFn?: typeof fetch) =>
		get<EntityListPage<Film>>(`/films${entityListQuery(opts)}`, fetchFn),

	listFilms: (
		opts: { q?: string; personId?: number; studioId?: number; tagId?: number } = {},
		fetchFn?: typeof fetch
	) => {
		const p = new URLSearchParams();
		if (opts.q) p.set('q', opts.q);
		if (opts.personId) p.set('person_id', String(opts.personId));
		if (opts.studioId) p.set('studio_id', String(opts.studioId));
		if (opts.tagId) p.set('tag_id', String(opts.tagId));
		const qs = p.toString();
		return get<{ items: Film[] }>(`/films${qs ? `?${qs}` : ''}`, fetchFn);
	},

	getFilm: (id: number, fetchFn?: typeof fetch) => get<FilmDetailResponse>(`/films/${id}`, fetchFn),

	// createFilm is get-or-create on (name, year): a duplicate submit returns the
	// existing film rather than a 409, so the video→film picker's "create new" action
	// is idempotent. The one 409 is a film in Trash holding that name and year (F78
	// RD6), returned as `trashed` so the picker can offer its restore.
	createFilm: async (name: string, year?: number): Promise<{ film?: Film; trashed?: FilmYearCollision }> => {
		const path = `/films`;
		const res = await fetch(`${BASE}${path}`, {
			method: 'POST',
			credentials: CREDS,
			redirect: 'manual',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({ name, year: year ?? 0 })
		});
		checkRedirect(res, true);
		const body = (await res.json().catch(() => ({}))) as {
			film?: Film;
			trashed?: FilmYearCollision;
			error?: string;
		};
		if (res.status === 409 && body.trashed) return { trashed: body.trashed };
		if (!res.ok) throw new ApiError(res.status, path, body.error);
		return { film: body.film };
	},

	// Film images (F56/HOLODEX-280, ADR-086): poster/thumb, owner upload/replace/
	// remove — mirrors uploadStudioImage/deleteStudioImage exactly.
	uploadFilmImage: (id: number, file: File, role: FilmImageRole) =>
		uploadEntityImage('films', id, file, role),

	deleteFilmImage: (id: number, role: FilmImageRole) =>
		sendAuthed<Record<string, never>>('DELETE', `/films/${id}/images/${role}`),

	// Film↔video attach/detach (owner-gated). scene_number null = unnumbered.
	// attachFilmVideo/bulkAttachFilmVideos surface a scene-number collision as
	// `{conflict}` (naming the occupant) instead of throwing, mirroring curateMedia's
	// composite-key-collision contract.
	attachFilmVideo: (filmId: number, videoId: number, sceneNumber: number | null, isFullFilm: boolean) =>
		sendConflictable<
			{ video_id: number; scene_number: number | null; is_full_film: boolean },
			FilmSceneCollision
		>('POST', `/films/${filmId}/videos`, {
			video_id: videoId,
			scene_number: sceneNumber,
			is_full_film: isFullFilm
		}),

	bulkAttachFilmVideos: (filmId: number, videoIds: number[], startingSceneNumber: number | null) =>
		sendConflictable<
			{ video_ids: number[]; starting_scene_number: number | null },
			FilmSceneCollision
		>('POST', `/films/${filmId}/videos/bulk`, {
			video_ids: videoIds,
			starting_scene_number: startingSceneNumber
		}),

	// updateFilmVideoScene corrects an already-attached video's scene number in
	// place (HOLODEX-326) — same collision contract as attachFilmVideo, so a
	// renumber that collides surfaces as `{conflict}` too.
	updateFilmVideoScene: (filmId: number, videoId: number, sceneNumber: number | null) =>
		sendConflictable<{ scene_number: number | null }, FilmSceneCollision>(
			'PATCH',
			`/films/${filmId}/videos/${videoId}`,
			{ scene_number: sceneNumber }
		),

	detachFilmVideo: (filmId: number, videoId: number) =>
		sendAuthed<Record<string, never>>('DELETE', `/films/${filmId}/videos/${videoId}`),

	// filmVideoCandidates is the film→video picker's search (owner-gated): default
	// scope excludes videos attached to ANY film; unattached:false widens to the whole
	// library and flags already-attached-elsewhere via each row's already_attached.
	filmVideoCandidates: (
		filmId: number,
		opts: { q?: string; studioId?: number; personId?: number; unattached?: boolean } = {}
	) => {
		const p = new URLSearchParams();
		if (opts.q) p.set('q', opts.q);
		if (opts.studioId) p.set('studio_id', String(opts.studioId));
		if (opts.personId) p.set('person', String(opts.personId));
		if (opts.unattached === false) p.set('unattached', 'false');
		const qs = p.toString();
		return getAuthed<{ items: FilmVideoCandidate[]; total: number }>(
			`/films/${filmId}/video-candidates${qs ? `?${qs}` : ''}`
		);
	},

	// Film per-field source decisions (F56, mirrors the studio pair) — DB-only, no
	// writeback/rename (name is baseline-backed and read-only in v1).
	setFilmFieldDecision: (id: number, canonical: string, req: DecisionRequest) =>
		sendAuthed<Record<string, never>>(
			'PUT',
			`/films/${id}/fields/${encodeURIComponent(canonical)}/decision`,
			req
		),
	clearFilmFieldDecision: (id: number, canonical: string) =>
		sendAuthed<Record<string, never>>(
			'DELETE',
			`/films/${id}/fields/${encodeURIComponent(canonical)}/decision`
		),

	// Film-studio cascade (F57, HOLODEX-285, ADR-087): one owner action that sets a new
	// manual Studio decision AND enqueues a file writeback across every video attached
	// to the film. Owner-gated. results is best-effort per video (D2) -- a collision or
	// error on one video never blocks the others. batch_id is "" when nothing enqueued
	// (every video collided/errored, or the film has no attached videos).
	// A clear (ADR-120 D6) sends `{source: 'manual', clear: true, studio_id}` and touches only
	// the film's videos currently linked to that studio.
	cascadeFilmStudio: (
		id: number,
		req: { source: DecisionSource; manual_value?: string; clear?: boolean; studio_id?: number }
	) =>
		sendAuthed<{ batch_id: string; results: FilmStudioCascadeResult[] }>(
			'POST',
			`/films/${id}/studio/cascade`,
			req
		),

	// GET /search returns films alongside people/videos/tags/studios natively
	// (HOLODEX-283) — the backend gates the films group on films_enabled itself, so
	// callers don't need a separate films fetch or a films_enabled check.
	// limit: most results of each kind; the server's default is 10.
	search: (q: string, fetchFn?: typeof fetch, limit?: number) =>
		get<SearchResponse>(`/search?q=${encodeURIComponent(q)}${limit ? `&limit=${limit}` : ''}`, fetchFn),

	// F87: parse a query on the server, the only parser (query.ts). A refused query is a
	// result, not a throw: 400 (or 401 for an owner-only part) carries the error with its
	// offsets for the error echo and the browse notice.
	// `stored`: expr is a saved definition, already canonical; the server marks a deleted
	// entity instead of re-reading its id as a name (the owner's only, F89).
	queryFields: () => get<{ fields: QueryFieldInfo[] }>('/query/fields'),
	// The Fields control's choices for one list (F90 P0-3), owner-only.
	filterFields: (list: FilterList) =>
		getAuthed<{ fields: FilterField[] }>(`/filter-fields?list=${list}`),
	queryValues: (field: string, q: string) =>
		get<{ values: string[] }>(`/query/values?${new URLSearchParams({ field, q })}`),
	// The Tags people have, each with its people count: `tag:` inside person:( … ) (F87 P0-15).
	queryPersonTags: (q: string) => get<{ tags: Tag[] }>(`/query/person-tags?${new URLSearchParams({ q })}`),
	// `people`: expr is the People list's tag query, read as GET /people reads it (F87 P0-16).
	parseQuery: async (expr: string, stored = false, people = false): Promise<QueryParseResult> => {
		const path = `/query/parse?expr=${encodeURIComponent(expr)}${stored ? '&stored=1' : ''}${people ? '&list=people' : ''}`;
		const res = await fetch(`${BASE}${path}`, { redirect: 'manual' });
		checkRedirect(res);
		if (res.ok) return { ok: true, ...((await res.json()) as ParsedQuery) };
		const body = (await res.json().catch(() => null)) as { query_error?: QueryError } | null;
		if ((res.status === 400 || res.status === 401) && body?.query_error) return { ok: false, error: body.query_error };
		throw new ApiError(res.status, path);
	},

	// Configurable metadata fields (F20): filterable facets + key-discovery view.
	facets: (fetchFn?: typeof fetch) => get<{ facets: Facet[] }>(`/facets`, fetchFn),

	// Facet-first remediation queue (F55.7) — every missing scored facet across
	// the whole library, grouped by facet and split candidate-ready/needs-research.
	// Owner-gated; a pure DB read (no writes on load). Paged per group (HOLODEX-587):
	// every group brings its first `limit` rows and its `total`; `facet` asks for one
	// group's next window.
	completenessQueue: (opts: QueuePageOpts & { facet?: string } = {}) =>
		getAuthed<{ groups: CompletenessFacetGroup[]; limit: number; offset: number }>(
			`/owner/completeness-queue${queueQuery(opts)}`
		),

	metadataKeys: (fetchFn?: typeof fetch) =>
		get<{ keys: MetadataKey[] }>(`/metadata-keys`, fetchFn),

	// System Activity (F21). capabilities is ungated, but it carries the session
	// cookie (credentials) so the server reports owner:true once authenticated —
	// including across reloads, since the cookie persists (ADR-046).
	capabilities: () => getAuthed<Capabilities>(`/capabilities`),

	activity: () => getAuthed<Activity>(`/admin/activity`),

	// ?batch= scopes the list to one sweep's runs (F67 RD6): the summary row plus
	// every per-entity run it produced — the audit trail behind the done line.
	activityHistory: (days = 30, batch?: string) =>
		getAuthed<{ runs: JobRun[] }>(
			batch
				? `/admin/activity/history?batch=${encodeURIComponent(batch)}`
				: `/admin/activity/history?days=${days}`
		),

	// Start one background refresh sweep over every person or studio (F67,
	// ADR-103 D8). 202 + {started:false} means a sweep of either kind is already
	// running — not an error. force ignores the 24 h staleness skip (RD3).
	sweepEntities: async (kind: SweepKind, force = false): Promise<{ started: boolean }> => {
		const body = await sendAuthed<{ started?: boolean }>(
			'POST',
			`/admin/enrich/sweep/${kind === 'person' ? 'people' : 'studios'}`,
			{ force }
		);
		return { started: Boolean(body.started) };
	},

	// Per-kind digest of the same window (ADR-071): a fixed-size summary that
	// answers "did anything fail" without loading every run.
	activityDigest: (days = 30) =>
		getAuthed<JobDigest>(`/admin/activity/digest?days=${days}`),

	// Dismiss handled failures from the digest (HOLODEX-416, ADR-100). A row
	// dismiss is a safe no-op (dismissed: false) on a second call or a non-error
	// run — never a 404/409. Dismiss-all covers every undismissed error run in the
	// window server-side, including the ones beyond the digest's inline cap.
	dismissJobRun: (id: number) =>
		sendAuthed<{ dismissed: boolean }>('POST', `/admin/activity/runs/${id}/dismiss`),
	dismissJobFailures: (days = 30) =>
		sendAuthed<{ dismissed: number }>('POST', `/admin/activity/failures/dismiss`, { days }),

	// Trigger a full re-index (F13.3). 202 + {started:false} means a scan was
	// already running — not an error.
	rescan: async (): Promise<{ started: boolean }> => {
		const body = await sendAuthed<{ started?: boolean }>('POST', `/admin/rescan`);
		return { started: Boolean(body.started) };
	},

	// Reload metadata-mappings.yaml + metadata-sources.yaml without a restart (F20.10/F22.2d).
	reloadConfig: async (): Promise<{ fields: number; readbackGaps: number }> => {
		const body = await sendAuthed<{ fields?: number; readback_gaps?: number }>('POST', `/admin/reload-config`);
		return { fields: Number(body.fields ?? 0), readbackGaps: Number(body.readback_gaps ?? 0) };
	},
	// Mapping checks (ADR-119 D4): the live mapping's writeback read-back gaps. Owner-gated.
	readbackGaps: () => getAuthed<ReadbackGap[]>(`/owner/readback-gaps`),

	// Metadata source plugins — People enrichment (F22). All owner-gated.
	enrichSources: () => getAuthed<{ sources: EnrichSource[] }>(`/enrich/sources`),

	// Public provider directory (ADR-059): name → brand icon URL, for provenance badges
	// and the website label that render for everyone (unlike owner-gated enrichSources).
	providers: () => get<{ providers: EnrichSource[] }>(`/providers`),

	// `retry` (HOLODEX-467) searches past a "None of these match" dismissal and clears it
	// once the search returns candidates — EnrichPicker's "Search {provider} again". Same
	// on all four resolve methods; omitted from the body unless set.
	enrichResolve: (personId: number, provider: string, query: string, retry = false) =>
		sendAuthed<{ candidates: EnrichCandidate[]; searched?: string[] }>('POST', `/people/${personId}/enrich/resolve`, {
			provider,
			query,
			...(retry && { retry })
		}),

	enrichApply: (personId: number, provider: string, externalId: string) =>
		sendAuthed<{ enriched: EnrichedField[] }>('POST', `/people/${personId}/enrich`, {
			provider,
			external_id: externalId
		}),

	enrichClear: (personId: number, provider: string) =>
		sendAuthed<Record<string, never>>('DELETE', `/people/${personId}/enrich/${encodeURIComponent(provider)}`),

	// Video/film enrichment (F26). All owner-gated. `searched` is the provider's own
	// record of the upstream queries it issued (ADR-095 D6, video only) — absent when
	// it sent none; the picker renders it as the "Searched …" caption.
	enrichVideoResolve: (videoId: number, provider: string, query: string, retry = false) =>
		sendAuthed<{ candidates: EnrichCandidate[]; searched?: string[] }>(
			'POST',
			`/media/${videoId}/enrich/resolve`,
			{ provider, query, ...(retry && { retry }) }
		),

	enrichVideoApply: (videoId: number, provider: string, externalId: string) =>
		sendAuthed<{ enriched: EnrichedField[] }>('POST', `/media/${videoId}/enrich`, {
			provider,
			external_id: externalId
		}),

	// written_back (HOLODEX-370): the provider's values were once written into the
	// file, which Clear never touches — the caller tells the owner where the batch
	// Revert lives.
	enrichVideoClear: (videoId: number, provider: string) =>
		sendAuthed<{ written_back?: boolean }>(
			'DELETE',
			`/media/${videoId}/enrich/${encodeURIComponent(provider)}`
		),

	// Studio (company) enrichment (F38 S3). Mirrors the person enrich trio; all
	// owner-gated. Studios have no file → no writeback and no relink (a studio-entity
	// enrich changes the studio's own fields, not the video → studio links).
	enrichStudioResolve: (studioId: number, provider: string, query: string, retry = false) =>
		sendAuthed<{ candidates: EnrichCandidate[]; searched?: string[] }>('POST', `/studios/${studioId}/enrich/resolve`, {
			provider,
			query,
			...(retry && { retry })
		}),

	enrichStudioApply: (studioId: number, provider: string, externalId: string) =>
		sendAuthed<{ enriched: EnrichedField[] }>('POST', `/studios/${studioId}/enrich`, {
			provider,
			external_id: externalId
		}),

	enrichStudioClear: (studioId: number, provider: string) =>
		sendAuthed<Record<string, never>>('DELETE', `/studios/${studioId}/enrich/${encodeURIComponent(provider)}`),

	// Film enrichment (F59/ADR-089 D5). The routes have existed since ADR-086
	// (internal/api/film_enrich.go) but nothing in the SPA ever called them. Shaped
	// exactly like the studio trio — a film has no file either, so an enrich changes
	// the film's own fields and its poster asset, never an attached video (ADR-089 D1).
	// Registered server-side only when films_enabled, so these 404 with films off; the
	// film detail page cannot render without a film, so no separate client gate exists.
	enrichFilmResolve: (filmId: number, provider: string, query: string, retry = false) =>
		sendAuthed<{ candidates: EnrichCandidate[]; searched?: string[] }>('POST', `/films/${filmId}/enrich/resolve`, {
			provider,
			query,
			...(retry && { retry })
		}),

	// year_collision is present when the provider's release year was withheld because
	// another film already holds (name, year) — the apply still succeeded (F59/ADR-089 D3).
	enrichFilmApply: (filmId: number, provider: string, externalId: string) =>
		sendAuthed<{ enriched: EnrichedField[]; year_collision?: FilmYearCollision }>(
			'POST',
			`/films/${filmId}/enrich`,
			{ provider, external_id: externalId }
		),

	enrichFilmClear: (filmId: number, provider: string) =>
		sendAuthed<Record<string, never>>('DELETE', `/films/${filmId}/enrich/${encodeURIComponent(provider)}`),

	// The owner's direct year edit (F59/HOLODEX-317), behind the header's NameEditControl.
	// A `(name, year)` clash comes back as 200 + {conflict} rather than a 4xx, matching
	// NameEditControl's onCommit contract: a conflict is an answer the owner acts on in the
	// verdict card, not a failure to render as an error string.
	setFilmYear: (filmId: number, year: number) =>
		sendAuthed<{ year?: number; conflict?: FilmYearCollision }>('PUT', `/films/${filmId}/year`, {
			year
		}),

	// Per-item metadata refresh (F31, ADR-047) — forced file re-extract + re-enrich
	// of the item's linked providers. Owner-gated; returns the combined report.
	refreshMedia: (videoId: number) =>
		sendAuthed<RefreshReport>('POST', `/media/${videoId}/refresh`),

	// Video↔tag attach/detach (F50, ADR-075 P0-7) — the media-page add/remove chips.
	// addVideoTag resolves-or-creates by name (source='manual'); a 422 means the term
	// is on the deny-list, a 400 means it's over the length cap — the caller reads
	// `err.status` off the thrown ApiError to tell those apart (no structured body).
	addVideoTag: (videoId: number, name: string) =>
		sendAuthed<{ tag: Tag }>('POST', `/media/${videoId}/tags`, { name }),

	// The owner's watch history (F89 P0-7, P0-9).
	recordPlay: (videoId: number, progress: number) => sendAuthed<void>('POST', `/media/${videoId}/plays`, { progress }),
	setWatched: (videoId: number, watched: boolean) => sendAuthed<void>('PUT', `/media/${videoId}/watched`, { watched }),

	removeVideoTag: (videoId: number, tagId: number) =>
		sendAuthed<Record<string, never>>('DELETE', `/media/${videoId}/tags/${tagId}`),

	// Puts a tag taken off a video back, as its actors' tag (F102).
	restoreVideoTag: (videoId: number, tagId: number) =>
		sendAuthed<void>('POST', `/media/${videoId}/tags/${tagId}/restore`),

	// The same pair for a person (F97), with addVideoTag's status contract.
	addPersonTag: (personId: number, name: string) =>
		sendAuthed<{ tag: Tag }>('POST', `/people/${personId}/tags`, { name }),
	removePersonTag: (personId: number, tagId: number) =>
		sendAuthed<Record<string, never>>('DELETE', `/people/${personId}/tags/${tagId}`),
	// Makes a person's tag Always or Suggested (F102).
	setPersonTagAlways: (personId: number, tagId: number, always: boolean) =>
		sendAuthed<{ tag: Tag }>('PATCH', `/people/${personId}/tags/${tagId}`, { always }),

	// Link and unlink two similar people (F99). Both answer with personId's updated list.
	addSimilarPerson: (personId: number, similarId: number) =>
		sendAuthed<{ similar_people: Person[] }>('POST', `/people/${personId}/similar`, { person_id: similarId }),
	removeSimilarPerson: (personId: number, similarId: number) =>
		sendAuthed<{ similar_people: Person[] }>('DELETE', `/people/${personId}/similar/${similarId}`),

	// Shared entity name-identity mutations (F43, ADR-061) — one owner-gated client trio
	// over the per-entity routes (people | studios | tags), mirroring the F23 person shape.
	// Person uses these too (HOLODEX-269 retired the person-only renamePerson, which had a
	// conflict-parsing bug this shared renameEntity doesn't have), so AliasPanel/EntityPicker/
	// NameEditControl are all entity-uniform.

	// addEntityAlias adds an alias, returning the updated list — or, when the name already
	// belongs to another entity of this kind, that entity as a `conflict` (409), so the UI
	// offers a merge instead of silently folding two possibly-distinct entities.
	addEntityAlias: async (
		kind: EntityKind,
		id: number,
		alias: string
	): Promise<{ aliases?: PersonAlias[]; conflict?: EntityRef }> => {
		const path = `/${ENTITY_BASE[kind]}/${id}/aliases`;
		const res = await fetch(`${BASE}${path}`, {
			method: 'POST',
			credentials: CREDS,
			redirect: 'manual',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({ alias })
		});
		checkRedirect(res, true);
		if (res.status === 409) {
			const body = (await res.json().catch(() => ({}))) as { conflict?: EntityRef; error?: string };
			// A film in Trash holding the alias (F78 RD6) has nothing to merge into: surface
			// the server's "… is in Trash" line as an error rather than a blank conflict.
			if (!body.conflict) throw new ApiError(res.status, path, body.error);
			return { conflict: body.conflict };
		}
		if (!res.ok) {
			throw new ApiError(res.status, path);
		}
		return { aliases: ((await res.json()) as { aliases: PersonAlias[] }).aliases };
	},

	deleteEntityAlias: (kind: EntityKind, id: number, aliasId: number) =>
		sendAuthed<Record<string, never>>('DELETE', `/${ENTITY_BASE[kind]}/${id}/aliases/${aliasId}`),

	// Merge `fromId` into `canonicalId` for any identity entity. For studios the loser's
	// name is registered as an alias so RelinkVideoStudios re-derivation won't resurrect it
	// (RD6). The response wraps the survivor under a per-entity key; callers reload, so the
	// decoded body is returned as-is. `showAs` is studio-only (F70 P0-11): 'merged' also
	// renames the survivor to the merged-away spelling, keeping its own as an alias.
	mergeEntities: (kind: EntityKind, canonicalId: number, fromId: number, showAs?: 'survivor' | 'merged') =>
		sendAuthed<Record<string, unknown>>('POST', `/${ENTITY_BASE[kind]}/${canonicalId}/merge`, {
			from_id: fromId,
			...(showAs ? { show_as: showAs } : {})
		}),

	// Rename an entity, keeping the old name as an alias (one transaction). 204 on success;
	// a 409 (the name already belongs to another entity of this kind) returns that entity as
	// `conflict` so the UI can offer merge instead — never an auto-merge. Studio/tag wrap the
	// conflict under `conflict`; the person route returns it at top level — accept both.
	renameEntity: async (
		kind: EntityKind,
		id: number,
		name: string
	): Promise<{ conflict?: EntityRef; trashed?: FilmYearCollision }> => {
		const path = `/${ENTITY_BASE[kind]}/${id}/rename`;
		const res = await fetch(`${BASE}${path}`, {
			method: 'POST',
			credentials: CREDS,
			redirect: 'manual',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({ name })
		});
		checkRedirect(res, true);
		if (res.status === 409) {
			const body = (await res.json().catch(() => ({}))) as {
				conflict?: EntityRef;
				trashed?: FilmYearCollision;
			} & EntityRef;
			// A film renamed onto a trashed film's name and year (F78 RD6): no merge target,
			// the caller offers that film's restore instead.
			if (body.trashed) return { trashed: body.trashed };
			return { conflict: body.conflict ?? body };
		}
		if (!res.ok && res.status !== 204) {
			throw new ApiError(res.status, path);
		}
		return {};
	},

	// Editor near-miss soft-warning lookup (F43 P1-5). Owner-gated read: a candidate name
	// → the fuzzy near-miss entity (loose-key match, not an exact collision, not
	// kept-separate) or null. kind is 'studio' | 'tag' | 'film'.
	nearMiss: (kind: Exclude<EntityKind, 'person'>, id: number, name: string) =>
		getAuthed<{ near_miss: EntityRef | null }>(
			`/${ENTITY_BASE[kind]}/${id}/near-miss?name=${encodeURIComponent(name)}`
		),

	// Near-miss review queue (F43 S5). Owner-gated. duplicates() lists every flagged
	// possible-duplicate pair (grouped tags-first); dismissDuplicate records the pair
	// keep-separate and removes it — it never re-surfaces. Paged (HOLODEX-587). One lane per
	// read (F70 P0-8): `type` is required so a lane never pays for the others, and `counts`
	// carries every lane's pair count, Videos included.
	duplicates: (opts: QueuePageOpts & { type: EntityKind }) =>
		getAuthed<QueuePage<DuplicatePair> & { counts: DuplicateLaneCounts }>(`/owner/duplicates${queueQuery(opts)}`),

	// One side of a studio pair's compare panel (F70 P0-10): where its name came from,
	// sample posters, aliases with their origin, and provider links.
	studioDuplicateEvidence: (id: number) => getAuthed<StudioDuplicateEvidence>(`/owner/duplicates/studios/${id}`),

	dismissDuplicate: (kind: EntityKind, idA: number, idB: number) =>
		sendAuthed<Record<string, never>>('POST', `/owner/duplicates/dismiss`, {
			entity_type: kind,
			id_a: idA,
			id_b: idB
		}),

	// Duplicate videos (F76). Owner-gated. Pairs are computed on demand: two live files
	// matched to the same provider item.
	videoDuplicates: (opts: QueuePageOpts = {}) =>
		getAuthed<QueuePage<VideoDuplicatePair> & { counts: DuplicateLaneCounts }>(
			`/owner/duplicates/videos${queueQuery(opts)}`
		),

	videoDuplicateCompare: (a: number, b: number) =>
		getAuthed<VideoCompare>(`/owner/duplicates/videos/${a}/${b}`),

	/** Keep `keepId`; `trashId` goes to Trash and the owner's work on it moves over. */
	keepVideo: (keepId: number, trashId: number) =>
		sendAuthed<{ carried: CarryPreview }>('POST', `/owner/duplicates/videos/keep`, {
			keep_id: keepId,
			trash_id: trashId
		}),

	keepBothVideos: (a: number, b: number) =>
		sendAuthed<Record<string, never>>('POST', `/owner/duplicates/videos/keep-both`, { id_a: a, id_b: b }),

	/** Label the pair as editions or parts and resolve it as keep both. An empty edition on a
	 *  side that shows one removes it. */
	labelVideoPair: (field: 'edition' | 'part', labels: [{ id: number; value: string }, { id: number; value: string }]) =>
		sendAuthed<Record<string, never>>('POST', `/owner/duplicates/videos/label`, { field, labels }),

	// Tag deny-list (F50, ADR-075 D2) — the owner's /owner/tags "Deny-list" tab.
	// A denied term is blocked from becoming a tag from any origin (scanner,
	// manual attach, materialization). Denying is idempotent; removing an
	// unknown term 404s. `existing_tag` reports whether the term already names
	// a live tag (server-computed, so the UI doesn't re-fetch and scan the full
	// tag list itself for the same answer) — denying is forward-only, so the
	// caller surfaces this as a caveat, not a removal.
	deniedTags: () => getAuthed<{ terms: DeniedTag[] }>(`/owner/tags/denylist`),

	denyTag: (term: string) =>
		sendAuthed<{ existing_tag?: boolean }>('POST', `/owner/tags/denylist`, { term }),

	removeDeniedTag: (term: string) =>
		sendAuthed<Record<string, never>>(
			'DELETE',
			`/owner/tags/denylist?term=${encodeURIComponent(term)}`
		),

	// Filename metadata extraction (F48, ADR-067). All owner-gated.

	// Extraction review queue (F48.6). Zero-cost load, same contract as
	// enrichQueue: opening the tab performs no writes. Pass videoId to scope the
	// read to one video (F48.6k) for the media page's inline panel — same rows,
	// same owner gate, just a narrower WHERE (ADR-090 D2).
	//
	// Paged by video, never splitting one (HOLODEX-587): limit/offset/total count videos,
	// and row_total counts every pending row.
	extractionQueue: (videoId?: number, opts: QueuePageOpts = {}) => {
		// Omitting the argument is the deliberate whole-library read. Passing a bad one
		// (NaN from Number() of a non-numeric route param, 0, a fraction) is a caller
		// bug, and must not degrade into that same whole-library read — that would pull
		// every video's rows into one video's panel while looking like it worked.
		if (videoId !== undefined && !(Number.isInteger(videoId) && videoId > 0)) {
			throw new Error(`extractionQueue: invalid videoId ${videoId}`);
		}
		return getAuthed<QueuePage<ExtractionQueueRow> & { row_total: number }>(
			`/owner/extraction-queue${queueQuery({ video_id: videoId, ...opts })}`
		);
	},

	// Resolve one pending field (F48.6c): action='filename'|'tag' keeps that side's
	// existing value; action='manual' writes the given value (freeform edit, or an
	// entity name picked from search). Enqueues a write except for 'tag' (the file
	// already holds that value).
	// Returns `{ job_id }` when the resolution enqueued a file write, so the caller can
	// wait on the real completion signal via writebackJobStatus (the queue re-extracts
	// before marking a job done, ADR-073). Answers 204 with no body when nothing was
	// written — action 'tag', or an already-handled row.
	resolveExtractionReview: (id: number, action: ExtractionResolveAction, value?: string) =>
		sendAuthed<{ job_id?: number }>('POST', `/owner/extraction-review/${id}/resolve`, {
			action,
			value
		}),

	// Durable "not this field" verdict (F48.6d) — the row disappears until the owner
	// re-triggers extraction for the video.
	dismissExtractionReview: (id: number) =>
		sendAuthed<Record<string, never>>('POST', `/owner/extraction-review/${id}/dismiss`),

	// On-demand single-video extraction (F48.5a) — synchronous, reflects the match/
	// route result immediately (no queue, no preview).
	extractVideo: (id: number) => sendAuthed<ExtractionResult>('POST', `/media/${id}/extract`),

	// Library-wide batch extraction (F48.5b) — 202 immediately; progress is tracked
	// via System Activity (kind=extraction). started:false means a pass was already
	// running, which already satisfies the request.
	extractAll: () => sendAuthed<{ status: string; started: boolean }>('POST', `/admin/extract-all`),

	// Rollback (F48.9d) — restores every field snapshotted under batchID to its
	// pre-write value; itself a normal (re-snapshotted) writeback job per video.
	revertWritebackBatch: (batchId: string) =>
		sendAuthed<{ job_ids: number[] }>('POST', `/writeback/batches/${batchId}/revert`),

	// Enrichment review queue (F47 S2, ADR-066). Owner-gated; a pure DB read — opening
	// the tab makes zero provider calls (RD2/RD3). A row's `providers` lists only
	// outstanding (not-yet-linked) providers.
	// Paged (HOLODEX-587); `counts` is each entity type's row count across every page.
	enrichQueue: (opts: QueuePageOpts = {}) =>
		getAuthed<QueuePage<EnrichQueueRow> & { counts: Partial<Record<EnrichEntityKind, number>> }>(
			`/owner/enrich-queue${queueQuery(opts)}`
		),

	// Records a durable "not matched" verdict for one (entity, provider) — EnrichPicker's
	// "None of these match" (RD4). Blocks a future /resolve for the pair until undismissed.
	// written_back (HOLODEX-370) is only ever true for a video — see enrichVideoClear.
	enrichDismiss: (kind: EnrichEntityKind, id: number, provider: string) =>
		sendAuthed<{ written_back?: boolean }>(
			'POST',
			`/${ENRICH_ENTITY_BASE[kind]}/${id}/enrich/${encodeURIComponent(provider)}/dismiss`
		),

	// Clears a "not matched" dismissal for one (entity, provider) — the queue row's
	// "Try again" action (RD4). A future /resolve for the pair is unblocked.
	enrichUndismiss: (kind: EnrichEntityKind, id: number, provider: string) =>
		sendAuthed<Record<string, never>>(
			'DELETE',
			`/${ENRICH_ENTITY_BASE[kind]}/${id}/enrich/${encodeURIComponent(provider)}/dismiss`
		),

	// Re-fetches a linked provider's data using its stored external_id — no /resolve,
	// no picker (RD7/P0-5, EnrichProviderChips' "Refresh" primary action).
	enrichRefresh: (kind: EnrichEntityKind, id: number, provider: string) =>
		sendAuthed<{ enriched: EnrichedField[] }>(
			'POST',
			`/${ENRICH_ENTITY_BASE[kind]}/${id}/enrich/${encodeURIComponent(provider)}/refresh`
		),

	// Fans out over every configured provider for the entity (RD8/P1-2): linked
	// providers refresh directly, unlinked ones resolve-and-route (auto-apply a single
	// strong match, else needs_review) — entirely server-side, one round trip.
	enrichRefreshAll: (kind: EnrichEntityKind, id: number) =>
		sendAuthed<{ results: RefreshAllResult[] }>(
			'POST',
			`/${ENRICH_ENTITY_BASE[kind]}/${id}/enrich/refresh-all`
		),

	// The person page's refresh on open (F22.6c): re-fetches only the providers already
	// linked to them whose data is over 30 days old; the server decides which. Returns
	// the names that refreshed. Sent as a background read, not through sendAuthed: the
	// owner changed nothing, so a lapsed sign-in owes no unsaved change, and the lists
	// are only out of date when something did refresh.
	enrichRefreshStale: async (id: number) => {
		const res = await get<{ refreshed: string[] }>(`/people/${id}/enrich/refresh-stale`, fetch, {
			method: 'POST',
			credentials: CREDS
		});
		if (res.refreshed.length) markDataChanged();
		return res;
	},

	// The hover card's payload (F68, HOLODEX-431). Fetched on hover-intent with an
	// AbortSignal so leaving the trigger before the request lands cancels it; the
	// session cache lives in personCard.svelte.ts, not here. Same-origin, so the
	// owner's session cookie rides along and the payload gains `completeness`.
	personCard: (id: number, signal?: AbortSignal) =>
		get<PersonCard>(`/people/${id}/card`, fetch, { signal, credentials: CREDS }),

	// The studio hover card's payload (HOLODEX-653), fetched like personCard.
	studioCard: (id: number, signal?: AbortSignal) =>
		get<StudioCard>(`/studios/${id}/card`, fetch, { signal, credentials: CREDS }),


	// Media soft-delete / purge / restore / Trash (F24, ADR-037). All owner-gated.
	// deleteMedia soft-deletes (the item moves to Trash, restorable within the grace
	// period); { purge: true } hard-deletes now, bypassing the grace period.
	deleteMedia: (id: number, opts?: { purge?: boolean }) =>
		sendAuthed<Record<string, never>>(
			'DELETE',
			`/media/${id}${opts?.purge ? '?purge=true' : ''}`
		),

	restoreMedia: (id: number) =>
		sendAuthed<{ video: Video }>('POST', `/media/${id}/restore`),

	// Film soft-delete / purge / restore (F78): the same contract as deleteMedia /
	// restoreMedia. Trashed films are listed by trash() with kind 'film'.
	deleteFilm: (id: number, opts?: { purge?: boolean }) =>
		sendAuthed<Record<string, never>>('DELETE', `/films/${id}${opts?.purge ? '?purge=true' : ''}`),

	restoreFilm: (id: number) => sendAuthed<{ film: Film }>('POST', `/films/${id}/restore`),

	trash: (opts: QueuePageOpts = {}) => getAuthed<QueuePage<TrashEntry>>(`/admin/trash${queueQuery(opts)}`),
	// F95: the missing-video rule, its outlook and a page of held-back videos.
	trashMissing: (opts: QueuePageOpts = {}) => getAuthed<TrashMissing>(`/admin/trash/missing${queueQuery(opts)}`),

	// Metadata writeback — embed curated field values into the media file's tags.
	// Owner-gated. Returns {job_id, queued} when the durable queue is wired (202,
	// F30/ADR-048) — no per-field outcome yet, wait on writebackJobStatus. On the
	// legacy synchronous path (F28) returns {written, skipped} (200, HOLODEX-216)
	// naming exactly which submitted fields landed; 422 only when every field has
	// no tag mapping for the file's container.
	// The dialog's choices go in the same request (HOLODEX-699): all of it is saved and queued,
	// or none. A choice that would duplicate another video throws with that video's name.
	writebackMedia: async (id: number, req: WritebackRequest): Promise<void> => {
		try {
			await sendAuthed('POST', `/media/${id}/writeback`, req);
			return;
		} catch (e) {
			const conflict = e instanceof ApiError ? (e.body?.conflict as VideoCollisionRef | undefined) : undefined;
			if (!conflict) throw e;
			const pick =
				req.decisions?.find((d) => d.field === 'title' && d.source === 'manual') ??
				req.decisions?.find((d) => d.field === 'studio');
			throw new Error(collisionMessage(pick?.field ?? 'title', pick?.manual_value, conflict));
		}
	},

	// One queued write's state, for polling it to completion (ADR-073): "pending" /
	// "running" while in flight, "done" once the queue row is gone (it deletes on
	// success), "failed" + `error` when it gave up. See #lib/writebackJob.
	writebackJobStatus: (jobId: number) =>
		getAuthed<{ status: string; error?: string }>(`/writeback/jobs/${jobId}`),

	// Aggregate progress across every job sharing a batchID (HOLODEX-239, ADR-077
	// D3) — the tag-scoped manual-sync dialog polls this instead of fanning out to
	// one /writeback/jobs/{id} call per video. See #lib/writebackJob.
	writebackBatchStatus: (batchId: string) =>
		getAuthed<{ pending: number; running: number; done: number; failed: number }>(
			`/writeback/batches/${batchId}/status`
		),

	// Retry / Dismiss a video's failed writeback (ADR-091, HOLODEX-323, spec R3).
	// Both are safe no-ops (retried/dismissed: false) when nothing is failed —
	// neither ever 404s, mirroring writebackJobStatus's "absent row" posture.
	retryWriteback: (id: number) =>
		sendAuthed<{ retried: boolean }>('POST', `/media/${id}/writeback/retry`),
	dismissWriteback: (id: number) =>
		sendAuthed<{ dismissed: boolean }>('POST', `/media/${id}/writeback/dismiss`),

	// Video file maintenance (F77, internal/api/maintenance.go). The preflight answers the
	// confirm dialog; a flip re-runs it server-side and answers 409 with the refusal, which
	// comes back as `{ refused }` so the dialog can switch to its refused state.
	maintenancePreflight: (id: number) =>
		getAuthed<MaintenancePreflight>(`/media/${id}/maintenance/preflight?op=hflip`),
	flipMedia: (id: number) => sendMaintenance(`/media/${id}/maintenance`, { op: 'hflip' }),
	// Trimming (F88): the same preflight for the review step, and one multipart request carrying
	// the range, the save choice and both captures, so a job never exists without them.
	trimPreflight: (id: number, t: { inTime: number; outTime: number; mode: string; edition: string }) => {
		const q = new URLSearchParams({ op: 'trim', in: String(t.inTime), out: String(t.outTime), mode: t.mode, edition: t.edition });
		return getAuthed<MaintenancePreflight>(`/media/${id}/maintenance/preflight?${q}`);
	},
	trimMedia: (id: number, t: { inTime: number; outTime: number; mode: string; edition: string; captureIn: File; captureOut: File }) => {
		const form = new FormData();
		form.append('in_time', String(t.inTime));
		form.append('out_time', String(t.outTime));
		form.append('mode', t.mode);
		form.append('edition', t.edition);
		form.append('capture_in', t.captureIn);
		form.append('capture_out', t.captureOut);
		return sendMaintenance(`/media/${id}/maintenance/trim`, form);
	},
	dismissTrimOutcome: (id: number) =>
		sendAuthed<{ dismissed: boolean }>('POST', `/media/${id}/maintenance/trim/dismiss`),
	restoreOriginal: (id: number) => sendMaintenance(`/media/${id}/maintenance/restore`),
	discardOriginal: (id: number) => sendMaintenance(`/media/${id}/maintenance/discard`),
	retryMaintenance: (id: number) =>
		sendAuthed<{ retried: boolean }>('POST', `/media/${id}/maintenance/retry`),
	dismissMaintenance: (id: number) =>
		sendAuthed<{ dismissed: boolean }>('POST', `/media/${id}/maintenance/dismiss`),

	// Owner settings (internal/api/settings.go). A refused value throws ApiError 422; a refused
	// template list carries one message per row in `body.rows`.
	adminSettings: () => getAuthed<Record<string, string>>('/admin/settings'),
	putSetting: (key: string, value: string) =>
		sendAuthed<{ key: string; value: string }>('PUT', `/admin/settings/${encodeURIComponent(key)}`, { value }),

	// File names (F86, internal/api/rename.go). The plan is computed per request; `preview` is an
	// unsaved template list, plus the character table when it changed, and saves nothing (422 with
	// `body.rows` when a template is refused, `body.characters` when a table row is).
	renamePlan: (q: RenamePlanQuery = {}, preview?: RenamePreview) =>
		preview
			? sendAuthed<RenamePlan>('POST', `/rename/plan/preview${renamePlanQuery(q)}`, preview)
			: getAuthed<RenamePlan>(`/rename/plan${renamePlanQuery(q)}`),
	renameApply: (videoIds: number[]) =>
		sendAuthed<{ batch_id: string; queued: number; not_renamed: Record<string, number> }>('POST', '/rename/apply', {
			video_ids: videoIds
		}),
	setNameLock: (id: number, locked: boolean) =>
		sendAuthed<{ locked: boolean }>('PUT', `/media/${id}/name-lock`, { locked }),
	renameHistory: (id: number) => getAuthed<RenameHistoryEntry[]>(`/media/${id}/renames`),
	renameStatus: (id: number) => getAuthed<RenameStatus>(`/media/${id}/rename/status`),
	// Undo answers 409 with `body.reason` ('taken' with `body.name`, 'held', 'not-holodex-name').
	renameUndo: (id: number) => sendAuthed<{ queued: number }>('POST', `/media/${id}/rename/undo`),
	renameRetry: (id: number) => sendAuthed<{ retried: number }>('POST', `/media/${id}/rename/retry`),
	renameDismiss: (id: number) => sendAuthed<{ dismissed: number }>('POST', `/media/${id}/rename/dismiss`),

	// Tag writeback exclusion (HOLODEX-239, ADR-077 D1/D2). Toggling the flag alone
	// never enqueues a write; the sync endpoints batch-enqueue via the durable
	// queue and return 202 the moment the batch is enqueued (nothing written yet).
	// A switch left out keeps its value (F98).
	setTagWriteback: (id: number, switches: { enabled?: boolean; from_people?: boolean }) =>
		sendAuthed<{ tag: Tag }>('PATCH', `/tags/${id}/writeback`, switches),

	syncTagWriteback: (id: number) =>
		sendAuthed<{ batch_id: string; enqueued: number }>('POST', `/tags/${id}/writeback/sync`),

	setTagsWriteback: (tagIds: number[], enabled: boolean) =>
		sendAuthed<Record<string, never>>('PATCH', `/tags/writeback`, { tag_ids: tagIds, enabled }),

	syncTagsWriteback: (tagIds: number[]) =>
		sendAuthed<{ batch_id: string; enqueued: number }>('POST', `/tags/writeback/sync`, {
			tag_ids: tagIds
		}),

	// Value-level curation (F30, ADR-048). curateMedia records a manual add /
	// suppress / nowrite decision; clearMediaCuration removes one (restoring the
	// underlying source value). Owner-gated; 204 on success. A person-typed field
	// add/suppress may 409 on the People composite-key collision gate (HOLODEX-272);
	// like setFieldDecision, that returns as `conflict` (conflict-as-return-value, not
	// an exception) — every other field/action combination never produces one.
	curateMedia: (id: number, req: CurationRequest) =>
		sendConflictable('POST', `/media/${id}/curation`, req),
	clearMediaCuration: (id: number, req: CurationRequest) =>
		sendAuthed<Record<string, never>>('POST', `/media/${id}/curation/clear`, req),

	// Per-field source-of-truth decision (F36, ADR-051 §7). Owner-gated. setFieldDecision
	// pins a replace field to a source (file / provider:<name> / manual + literal);
	// clearFieldDecision removes the decision, reverting the field to the file default.
	// Both are DB-only — they never touch the file (RD5); the file changes solely via
	// writebackMedia ("Write decisions to file"). A manual title edit may 409 on a
	// composite-key collision (HOLODEX-270); like renameEntity, that returns as `conflict`
	// (conflict-as-return-value, not an exception) rather than throwing — every other
	// field/source combination never produces one.
	setFieldDecision: (id: number, canonical: string, req: DecisionRequest) =>
		sendConflictable('PUT', `/media/${id}/fields/${encodeURIComponent(canonical)}/decision`, req),
	clearFieldDecision: (id: number, canonical: string) =>
		sendAuthed<Record<string, never>>(
			'DELETE',
			`/media/${id}/fields/${encodeURIComponent(canonical)}/decision`
		),

	// Per-facet not-applicable exclusion (F55.10, ADR-081 D2) — the completeness
	// breakdown panel's DD8 toggle. Video-only: it is independent of any
	// field_source_decisions row for the same field, and the mutation validates
	// against the full registry (not just video-mapped fields), but v1's only UI
	// target is external_provider_id, a video-only registry field. Owner-gated;
	// 204 on success.
	setFacetNotApplicable: (id: number, canonical: string) =>
		sendAuthed<Record<string, never>>(
			'PUT',
			`/media/${id}/fields/${encodeURIComponent(canonical)}/not-applicable`
		),
	clearFacetNotApplicable: (id: number, canonical: string) =>
		sendAuthed<Record<string, never>>(
			'DELETE',
			`/media/${id}/fields/${encodeURIComponent(canonical)}/not-applicable`
		),

	// Person per-field source decisions (F37, RD7) — the media pair mirrored onto
	// /people/{id}. source ∈ record | provider:<name> | manual (RD4 — the person baseline
	// is `record`); `name` is rejected server-side (400, RD1 — it renames, never pins).
	// DB-only either way: persons have no writeback.
	setPersonFieldDecision: (id: number, canonical: string, req: DecisionRequest) =>
		sendAuthed<Record<string, never>>(
			'PUT',
			`/people/${id}/fields/${encodeURIComponent(canonical)}/decision`,
			req
		),
	clearPersonFieldDecision: (id: number, canonical: string) =>
		sendAuthed<Record<string, never>>(
			'DELETE',
			`/people/${id}/fields/${encodeURIComponent(canonical)}/decision`
		),

	// Person value-level curation (F37, RD2/RD7) — the media pair mirrored onto
	// /people/{id}; drives the "Also known as" merge row (add / suppress).
	curatePerson: (id: number, req: CurationRequest) =>
		sendAuthed<Record<string, never>>('POST', `/people/${id}/curation`, req),
	clearPersonCuration: (id: number, req: CurationRequest) =>
		sendAuthed<Record<string, never>>('POST', `/people/${id}/curation/clear`, req),

	// Studio per-field source decisions + curation (F38, RD5) — the person pair
	// mirrored onto /studios/{id}. source ∈ record | provider:<name> | manual; `name`
	// is rejected server-side (read-only identity). DB-only: studios have no writeback.
	setStudioFieldDecision: (id: number, canonical: string, req: DecisionRequest) =>
		sendAuthed<Record<string, never>>(
			'PUT',
			`/studios/${id}/fields/${encodeURIComponent(canonical)}/decision`,
			req
		),
	clearStudioFieldDecision: (id: number, canonical: string) =>
		sendAuthed<Record<string, never>>(
			'DELETE',
			`/studios/${id}/fields/${encodeURIComponent(canonical)}/decision`
		),
	curateStudio: (id: number, req: CurationRequest) =>
		sendAuthed<Record<string, never>>('POST', `/studios/${id}/curation`, req),
	clearStudioCuration: (id: number, req: CurationRequest) =>
		sendAuthed<Record<string, never>>('POST', `/studios/${id}/curation/clear`, req),

	// In-app field promotion (F44, ADR-062). Owner-gated, and — unlike decisions/curation —
	// GLOBAL per (entity_type, field_key): promoting an auto-registered non-canonical field
	// makes it first-class curatable for every entity of that type that has the key, with no
	// metadata-mappings.yaml editing. `promoteField` upserts the presentation override;
	// `unpromoteField` de-promotes (reverts to the F39 display-only row; the shadow value and
	// any prior decisions/curation are untouched and re-apply on re-promotion).
	promoteField: (entityType: PromotionEntityType, fieldKey: string, req: FieldPromotionRequest) =>
		sendAuthed<Record<string, never>>(
			'PUT',
			`/admin/field-promotions/${entityType}/${encodeURIComponent(fieldKey)}`,
			req
		),
	unpromoteField: (entityType: PromotionEntityType, fieldKey: string) =>
		sendAuthed<Record<string, never>>(
			'DELETE',
			`/admin/field-promotions/${entityType}/${encodeURIComponent(fieldKey)}`
		),
	listFieldPromotions: (entityType: PromotionEntityType) =>
		getAuthed<FieldPromotionView[]>(`/admin/field-promotions/${entityType}`),

	// In-app field claims (F49, ADR-074). Also owner-gated and GLOBAL per (entity_type,
	// provider, field_key): attaching a provider key to a canonical field makes it a
	// candidate source of that field everywhere, and stops it auto-registering as its own
	// display-only row (the GH #178 duplicate-paragraph fix). `claimField` upserts;
	// `unclaimField` returns the key to auto-registration. `listFieldTargets` is the
	// picker's option list — the entity type's effective field set, which the page cannot
	// derive because empty undecided fields never render.
	claimField: (
		entityType: PromotionEntityType,
		provider: string,
		fieldKey: string,
		canonical: string
	) =>
		sendAuthed<Record<string, never>>(
			'PUT',
			`/admin/field-claims/${entityType}/${encodeURIComponent(provider)}/${encodeURIComponent(fieldKey)}`,
			{ canonical }
		),
	unclaimField: (entityType: PromotionEntityType, provider: string, fieldKey: string) =>
		sendAuthed<Record<string, never>>(
			'DELETE',
			`/admin/field-claims/${entityType}/${encodeURIComponent(provider)}/${encodeURIComponent(fieldKey)}`
		),
	listFieldClaims: (entityType: PromotionEntityType) =>
		getAuthed<FieldClaim[]>(`/admin/field-claims/${entityType}`),
	listFieldTargets: (entityType: PromotionEntityType) =>
		getAuthed<FieldTarget[]>(`/admin/field-targets/${entityType}`),

	// Tag mappings (F100, owner-gated): a value on a person's page that gives tags.
	// `saveTagMapping` makes the mapping, or changes the one with that match.
	listTagMappings: () => getAuthed<TagMapping[]>('/admin/tag-mappings'),
	// Writes nothing, so it isn't sent through sendAuthed: that would mark the lists out of date
	// and the owner's unsaved picks as saved.
	previewTagMapping: async (req: TagMappingChange) => {
		const path = '/admin/tag-mappings/preview';
		const res = await fetch(`${BASE}${path}`, {
			method: 'POST',
			credentials: CREDS,
			redirect: 'manual',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify(req)
		});
		checkRedirect(res);
		if (!res.ok) {
			const body = (await res.json().catch(() => ({}))) as { error?: string };
			throw new ApiError(res.status, path, body.error, body);
		}
		return res.json() as Promise<TagMappingCounts>;
	},
	saveTagMapping: (req: TagMappingChange & { existing: 'now' | 'refresh' }) =>
		sendAuthed<{ mapping: TagMapping; changed: number }>('PUT', '/admin/tag-mappings', req),
	previewTagMappingDelete: (id: number) =>
		getAuthed<TagMappingLosses>(`/admin/tag-mappings/${id}/delete-preview`),
	deleteTagMapping: (id: number) => sendAuthed<{ lost: number }>('DELETE', `/admin/tag-mappings/${id}`)
};
