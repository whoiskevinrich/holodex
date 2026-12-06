// Hover-card plumbing shared by every entity hover card (F68 person, F94 studio;
// HOLODEX-431/653): the per-session card cache, the "one card open app-wide"
// latch, the timing constants and the placement rule. Module-level so every chip
// on a page shares them — twelve chips in a row swap one card, a person and a
// studio card never stand open together, and an entity hovered twice costs one
// request (F68 R2/R6, F94 RD5). `EntityHoverChip` is the one consumer of the
// latch and placement; each kind's loader (`loadPersonCard`, `loadStudioCard`)
// rides `loadCard` with its own key prefix.

/** Hover-intent delay before a card opens (RD9). Keyboard focus skips it. */
export const OPEN_DELAY_MS = 250;
/** Grace after the pointer leaves chip + card before the card closes (RD9). */
export const CLOSE_GRACE_MS = 150;
/** Gap between the trigger and the card, and the viewport gutter the clamp keeps (R3). */
export const CARD_GAP_PX = 6;
export const VIEWPORT_GUTTER_PX = 16;

// One request per entity per session; a failed request is not cached so the
// next hover retries (R6). The flight is shared and reference-counted: two chips
// for the same entity share one request, and a chip that leaves before it lands
// only *releases* its interest — the request is aborted when the last waiter
// goes, never out from under another chip still waiting on it. Keys carry the
// kind (`person:7`, `studio:7`) so one cache serves every kind without collisions.
interface Flight {
	promise: Promise<unknown>;
	controller: AbortController | null; // null once settled
	waiters: number;
}
const cache = new Map<string, Flight>();

export interface CardLease<T> {
	promise: Promise<T>;
	/** Call when this chip no longer wants the result (it left before the card landed). */
	release(): void;
}

/** The shared cached fetch behind every kind's `load…Card`. `fetch` runs only on a miss. */
export function loadCard<T>(key: string, fetch: (signal: AbortSignal) => Promise<T>): CardLease<T> {
	let flight = cache.get(key);
	if (!flight) {
		const controller = new AbortController();
		const f: Flight = { promise: null as unknown as Promise<T>, controller, waiters: 0 };
		f.promise = fetch(controller.signal)
			.then((card) => {
				f.controller = null;
				return card;
			})
			.catch((err) => {
				if (cache.get(key) === f) cache.delete(key);
				throw err;
			});
		cache.set(key, f);
		flight = f;
	}
	const f = flight;
	f.waiters++;
	let released = false;
	return {
		promise: f.promise as Promise<T>,
		release() {
			if (released) return;
			released = true;
			f.waiters--;
			if (f.waiters <= 0 && f.controller) f.controller.abort();
		}
	};
}

/** Drop a cached card so the next open re-reads it (e.g. after a ring refresh). */
export function invalidateCard(key: string): void {
	cache.delete(key);
}

/** Which chip's card is open — at most one app-wide, across every kind (R2, F94 RD5).
 * Keyed by a per-mount token, not the entity id, so two chips for the same entity
 * still open one at a time. */
export const hoverCard = $state<{ openToken: symbol | null }>({ openToken: null });

/** True when the device cannot hover: the chip stays a plain link (RD9). Read once
 * per mount; a hybrid device that changes pointers mid-session is out of scope. */
export function cannotHover(): boolean {
	return typeof window !== 'undefined' && window.matchMedia('(pointer: coarse)').matches;
}

export interface Placement {
	above: boolean;
	/** Negative x shift, px, so the card's right edge stays inside the viewport gutter. */
	shiftX: number;
}

/** One measure decides placement (RD10, OQ1 probe): flip above when the card would
 * not fit below AND fits above, clamp horizontally rather than end-align. When it
 * fits on neither side it stays below (HOLODEX-444): above the viewport is a
 * negative y nothing can scroll to, below at least extends the page. `cardW`/`cardH`
 * are the card's rendered size; `trigger` is the chip's rect. */
export function placeCard(
	trigger: DOMRect,
	cardW: number,
	cardH: number,
	viewportW: number,
	viewportH: number
): Placement {
	const need = cardH + CARD_GAP_PX;
	const above = viewportH - trigger.bottom < need && trigger.top >= need;
	const right = trigger.left + cardW;
	const shiftX = -Math.max(0, right - (viewportW - VIEWPORT_GUTTER_PX));
	return { above, shiftX: Math.max(shiftX, -(trigger.left - VIEWPORT_GUTTER_PX)) || 0 };
}
