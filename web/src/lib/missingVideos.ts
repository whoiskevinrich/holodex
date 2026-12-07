// F95 (missing-videos-to-trash.md): the Trash page's wording for missing videos, in one
// testable place (design: missing-videos-handoff.md, "Copy").
import { formatUntil } from './format.ts';
import type { TrashMissing } from './types.ts';

const DAY_MS = 24 * 60 * 60 * 1000;

const videos = (n: number) => `${n} missing ${n === 1 ? 'video' : 'videos'}`;

/** "missing today" / "missing 1 day" / "missing 46 days", whole days since the clock started. */
export function missingFor(since: string | undefined, now = Date.now()): string {
	const t = since ? new Date(since).getTime() : NaN;
	if (Number.isNaN(t)) return 'missing';
	const d = Math.max(0, Math.floor((now - t) / DAY_MS));
	if (d === 0) return 'missing today';
	return `missing ${d} ${d === 1 ? 'day' : 'days'}`;
}

/** "6 Jan", the day a batch goes to Trash. */
export function shortDate(iso: string): string {
	return new Date(iso).toLocaleDateString(undefined, { day: 'numeric', month: 'short' });
}

/** The rule panel's third line: what the next check will do. */
export function outlookLine(m: Pick<TrashMissing, 'days' | 'outlook'>): string {
	const o = m.outlook;
	if (m.days <= 0 || !o) return 'Missing videos stay until you remove them.';
	if (o.due > 0) {
		return `${videos(o.due)} ${o.due === 1 ? 'goes' : 'go'} to Trash at the next check · within the hour`;
	}
	if (o.counting > 0 && o.next) {
		const when = `${shortDate(o.next)} · ${formatUntil(o.next)}`;
		const first = o.next_count ?? o.counting;
		if (first >= o.counting) {
			return `${videos(o.counting)} ${o.counting === 1 ? 'goes' : 'go'} to Trash on ${when}`;
		}
		const lead = first === 1 ? 'The first goes' : `The first ${first} go`;
		return `${videos(o.counting)} are counting down. ${lead} to Trash on ${when}`;
	}
	return 'No missing videos.';
}

/** The held-back intro; falls back when the limit couldn't be read. */
export function heldBackIntro(days: number | undefined): string {
	return days && days > 0
		? `These are past ${days} days, but they carry your work, so they wait for you.`
		: 'These carry your work, so they wait for you.';
}
