import type { ExternalLink, Resolution } from './types';

// formatDuration renders seconds as H:MM:SS (or M:SS under an hour) — F2.4.
export function formatDuration(totalSec: number): string {
	if (!totalSec || totalSec < 0) return '0:00';
	const h = Math.floor(totalSec / 3600);
	const m = Math.floor((totalSec % 3600) / 60);
	const s = Math.floor(totalSec % 60);
	const mm = String(m).padStart(2, '0');
	const ss = String(s).padStart(2, '0');
	return h > 0 ? `${h}:${mm}:${ss}` : `${m}:${ss}`;
}

// resolutionBucket classifies by width with a 10% tolerance — mirrors ADR-012
// (kept in sync with internal/metadata/resolution.go).
export function resolutionBucket(width: number): Resolution {
	if (width >= 3456) return '4K';
	if (width >= 1728) return 'FHD';
	if (width >= 1152) return 'HD';
	return 'SD';
}

export function formatBytes(bytes: number): string {
	if (!bytes) return '0 B';
	const units = ['B', 'KB', 'MB', 'GB', 'TB'];
	const i = Math.floor(Math.log(bytes) / Math.log(1024));
	return `${(bytes / Math.pow(1024, i)).toFixed(i === 0 ? 0 : 1)} ${units[i]}`;
}

// formatBitrate renders kbps as "N.N Mbps" once it reaches 1000, else "N kbps".
export function formatBitrate(kbps: number): string {
	return kbps >= 1000 ? `${(kbps / 1000).toFixed(1)} Mbps` : `${kbps} kbps`;
}

export function formatYear(iso?: string | null): string {
	if (!iso) return '';
	const d = new Date(iso);
	// recorded_at is a UTC instant (e.g. "2021-01-01T00:00:00Z"); read the year in
	// UTC so a midnight-UTC date doesn't roll back a year for viewers west of UTC.
	return Number.isNaN(d.getTime()) ? '' : String(d.getUTCFullYear());
}

// toMessage normalizes a caught value into a display string (replaces the
// `e instanceof Error ? e.message : …` repeated across route pages).
export function toMessage(e: unknown): string {
	return e instanceof Error ? e.message : 'Failed to load';
}

// videoCount renders the pluralized "N video(s)" label used on detail pages.
export function videoCount(n: number): string {
	return `${n} video${n === 1 ? '' : 's'}`;
}

// peopleCount is the "N person/people" label beside a tag's video count (F97).
export function peopleCount(n: number): string {
	return `${n} ${n === 1 ? 'person' : 'people'}`;
}

// peopleOnly is "3 people" for a tag that is on people but no videos, else '' (F97 P0-5): what
// goes beside a video count that would otherwise read as a bare 0.
export function peopleOnly(t: { video_count?: number; people_count?: number }): string {
	return !t.video_count && t.people_count ? peopleCount(t.people_count) : '';
}

// usageCount is videoCount with the people beside a 0: "0 videos · 3 people".
export function usageCount(t: { video_count?: number; people_count?: number }): string {
	const people = peopleOnly(t);
	return videoCount(t.video_count ?? 0) + (people && ` · ${people}`);
}

// filmAvailability is what the library holds of a film: the full film, scenes, both or neither.
export function filmAvailability(f: { video_count?: number; has_full_film?: boolean }): string {
	const n = f.video_count ?? 0;
	const scenes = `${n} ${n === 1 ? 'scene' : 'scenes'}`;
	if (f.has_full_film) return n ? `Full film - ${scenes}` : 'Full film';
	return n ? scenes : 'Unavailable';
}

// hiddenReason is why a tag's count leaves videos out (HOLODEX-657): "N missing" (warn —
// nothing clears it without the owner) and "N in trash", each only when non-zero.
export function hiddenReason(t: {
	missing_count?: number;
	trashed_count?: number;
}): { text: string; warn: boolean }[] {
	const parts: { text: string; warn: boolean }[] = [];
	if (t.missing_count) parts.push({ text: `${t.missing_count} missing`, warn: true });
	if (t.trashed_count) parts.push({ text: `${t.trashed_count} in trash`, warn: false });
	return parts;
}

// tagCount renders the pluralized "N tag(s)" label — the category pill/detail
// page's member-tag count badge (HOLODEX-240), parallel to videoCount above.
export function tagCount(n: number): string {
	return `${n} tag${n === 1 ? '' : 's'}`;
}

// aliasHint is NameEditControl's `hint` copy for Person/Studio/Tag (HOLODEX-269) — the
// old name is kept as an alias on rename, so search and future scans still match it.
// refLabel names an identity ref for a card/row: a film carries its year so two
// same-title films (a legitimate pair, HOLODEX-376) read apart; every other kind is
// just its name.
export function refLabel(e: { name: string; year?: number }): string {
	return e.year ? `${e.name} (${e.year})` : e.name;
}

export function aliasHint(name: string): string {
	return `“${name}” is kept as an alias — search and future scans still match it.`;
}

// personKey identifies one video↔person link (HOLODEX-272): video_people's PK is
// (video_id, person_id, role) (ADR-072), so a dual-role attachment is two distinct
// rows sharing a person id — id alone can't key a #each or a busy-state map.
// Shared by the video page's People grid and PersonPicker's attached-list/list keys.
export function personKey(p: { id: number; role?: string }): string {
	return `${p.id}:${p.role}`;
}

// filterByName narrows items to those whose name contains query, case-insensitive
// (personal-library scale, client-side filter over an already-loaded unpaged
// list — the shape EntityPicker/CategoryPicker/tags' unified search all share).
// A Displayed As spelling matches too (HOLODEX-461), as it does in search.
export function filterByName<T extends { name: string; display_name?: string }>(items: T[], query: string): T[] {
	const q = query.trim().toLowerCase();
	return q
		? items.filter((i) => i.name.toLowerCase().includes(q) || !!i.display_name?.toLowerCase().includes(q))
		: items;
}

// monogram is the fallback glyph for an entity with no logo/icon: the real first
// glyph of the name (upper-cased), not an A–Z jump bucket — so "24 Frames" shows "2"
// and "東宝" shows "東". Shared by the studios list well and the provider brand icon
// (ADR-059). Empty/whitespace name → "?".
export function monogram(name: string): string {
	return name.trim().charAt(0).toUpperCase() || '?';
}

// sortExternalLinks orders a person/studio/video's provider-link badges (HOLODEX-266,
// ADR-083 D3) alphabetically by display label — deterministic and stable across
// reloads regardless of the backend's row order, not insertion order.
export function sortExternalLinks(links: ExternalLink[]): ExternalLink[] {
	return [...links].sort((a, b) => a.label.localeCompare(b.label));
}

// isHttpUrl gates a provider-supplied value before it becomes a link `href`.
// Enrichment text fields are bounded server-side (F22.9b) but NOT scheme-checked,
// and Svelte does not sanitize `href` — so a value like "javascript:…" would be a
// live XSS sink. Only http(s) values render as links; anything else falls back to
// plain text. http(s)-only also rules out data:/blob:/file:/mailto:/etc.
export function isHttpUrl(s: string): boolean {
	return /^https?:\/\//i.test(s.trim());
}

// providerFromWinningSource extracts the enrichment provider namespace from a
// ResolvedField's `winning_source` ("tmdb:bio" → "tmdb"), or "" when the winner is a
// baseline source (file/record/manual) that gets no provenance badge. Shared by the
// detail pages and AutoFieldRows so the baseline-namespace set lives in one place.
export function providerFromWinningSource(winningSource?: string): string {
	const ns = (winningSource ?? '').split(':')[0];
	// `computed` (F45, ADR-063) is a derived-field provenance namespace, not a provider:
	// guard it here too so a "computed:age" winner can never resolve to a phantom "computed"
	// provider bubble anywhere it slips past the caller's own f.computed branch. `tag` is the
	// genres write-set row's namespace (tag:genres, HOLODEX-401) — the video's own tags. `local`
	// is a poster image Holodex holds (local:frame:poster_url, F85).
	return ns === 'record' || ns === 'file' || ns === 'manual' || ns === 'computed' || ns === 'tag' || ns === 'local'
		? ''
		: ns;
}

// soleProvider names the one provider behind EVERY given field, or "" when they differ
// or any field's winner is a baseline/custom source. A visitor's Details section shows it
// once as "Enriched from …" in place of a badge per row (HOLODEX-95), so a custom row
// must void it: a hoisted note would otherwise claim that row too.
export function soleProvider(fields: { winning_source?: string }[]): string {
	const providers = new Set(fields.map((f) => providerFromWinningSource(f.winning_source)));
	if (providers.size !== 1) return '';
	const [only] = providers;
	return only;
}

// rowProvenance is the badge a visitor's Details row carries when no section note covers
// it: the provider's icon, the "custom" pill for an owner's custom value, or none (a
// record/file baseline, which gets no badge).
export function rowProvenance(winningSource?: string): { provider: string; manual: boolean } | null {
	const provider = providerFromWinningSource(winningSource);
	if (provider) return { provider, manual: false };
	return (winningSource ?? '').startsWith('manual:') ? { provider: '', manual: true } : null;
}

// calculatedFrom builds the transitive provenance phrase for a computed field (F45,
// ADR-063) from its input LABELS — e.g. ["Born"] → "calculated from Born",
// ["Born","Died"] → "calculated from Born and Died" (serial "and" for the last of 3+).
// Shown as a hover tooltip on the derived value; "" when there are no inputs.
export function calculatedFrom(labels: string[]): string {
	if (labels.length === 0) return '';
	let joined: string;
	if (labels.length === 1) joined = labels[0];
	else if (labels.length === 2) joined = `${labels[0]} and ${labels[1]}`;
	else joined = `${labels.slice(0, -1).join(', ')}, and ${labels[labels.length - 1]}`;
	return `calculated from ${joined}`;
}

// formatAgo renders a past ISO timestamp as a compact relative time ("3m ago").
export function formatAgo(iso?: string | null): string {
	if (!iso) return '';
	const then = new Date(iso).getTime();
	if (Number.isNaN(then)) return '';
	const s = Math.max(0, Math.round((Date.now() - then) / 1000));
	if (s < 60) return `${s}s ago`;
	const m = Math.floor(s / 60);
	if (m < 60) return `${m}m ago`;
	const h = Math.floor(m / 60);
	if (h < 24) return `${h}h ago`;
	return `${Math.floor(h / 24)}d ago`;
}

// formatUntil renders a future ISO timestamp as "in 4m" / "in 6h" / "in 5d"
// (or "due now"). Scales past minutes so a multi-day purge window reads sanely.
export function formatUntil(iso?: string | null): string {
	if (!iso) return '';
	const t = new Date(iso).getTime();
	if (Number.isNaN(t)) return '';
	const s = Math.round((t - Date.now()) / 1000);
	if (s <= 0) return 'due now';
	if (s < 60) return `in ${s}s`;
	const m = Math.floor(s / 60);
	if (m < 60) return `in ${m}m`;
	const h = Math.floor(m / 60);
	if (h < 24) return `in ${h}h`;
	return `in ${Math.floor(h / 24)}d`;
}

// formatDurMs renders a millisecond duration compactly ("120ms", "8.4s", "1m 12s").
export function formatDurMs(ms: number): string {
	if (ms < 1000) return `${ms}ms`;
	const s = ms / 1000;
	if (s < 60) return `${s.toFixed(1)}s`;
	const m = Math.floor(s / 60);
	return `${m}m ${Math.round(s % 60)}s`;
}

// formatUptime renders a seconds uptime as "3d 4h" / "10h 2m" / "5m".
export function formatUptime(sec?: number): string {
	if (!sec || sec <= 0) return '—';
	const d = Math.floor(sec / 86400);
	const h = Math.floor((sec % 86400) / 3600);
	const m = Math.floor((sec % 3600) / 60);
	if (d > 0) return `${d}d ${h}h`;
	if (h > 0) return `${h}h ${m}m`;
	return `${m}m`;
}

// releaseYear extracts a 4-digit year from a resolved `release_date` value, mirroring
// filmReleaseYear in internal/api/film_year.go. The two must agree: the server uses it
// to fill films.year, the client uses it to decide whether the film's year and its
// release date disagree. Both fail closed — anything unparseable yields 0 rather than a
// plausible-looking number — because on the server a bad parse would claim
// (name, <nonsense>) as a film's identity, and here it would invent a disagreement.
export function releaseYear(value?: string | null): number {
	const v = (value ?? '').trim();
	if (v.length < 4) return 0;
	// Deliberately NOT parseInt: parseInt('20-0') is 20. Only an all-digit prefix counts,
	// so a day-first date like "20-07-2001" yields 0 instead of the year 20.
	if (!/^\d{4}/.test(v)) return 0;
	const year = Number(v.slice(0, 4));
	return Number.isInteger(year) && year > 0 ? year : 0;
}
