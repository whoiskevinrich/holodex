import { describe, expect, it, vi } from 'vitest';
import { CARD_GAP_PX, invalidateCard, loadCard, placeCard, VIEWPORT_GUTTER_PX } from './hoverCard.svelte';

// F94 §46 W1: one cache behind every kind's card (person, studio). Keys are unique per test
// because the cache is module-level and lives for the whole file.
describe('loadCard', () => {
	it('makes one request per key while it is cached', async () => {
		const fetch = vi.fn(async () => 'card');
		const a = loadCard('person:101', fetch);
		const b = loadCard('person:101', fetch);
		expect(await a.promise).toBe('card');
		expect(await b.promise).toBe('card');
		loadCard('person:101', fetch);
		expect(fetch).toHaveBeenCalledTimes(1);
	});

	it('keeps kinds apart: person:7 and studio:7 are two cards', async () => {
		const person = vi.fn(async () => 'person');
		const studio = vi.fn(async () => 'studio');
		expect(await loadCard('person:7', person).promise).toBe('person');
		expect(await loadCard('studio:7', studio).promise).toBe('studio');
		expect(person).toHaveBeenCalledTimes(1);
		expect(studio).toHaveBeenCalledTimes(1);
	});

	it('drops a failed flight so the next load retries', async () => {
		const fetch = vi.fn().mockRejectedValueOnce(new Error('boom')).mockResolvedValueOnce('card');
		await expect(loadCard('studio:102', fetch).promise).rejects.toThrow('boom');
		expect(await loadCard('studio:102', fetch).promise).toBe('card');
		expect(fetch).toHaveBeenCalledTimes(2);
	});

	it('aborts only when the last waiter releases', () => {
		let signal: AbortSignal | undefined;
		const fetch = (s: AbortSignal) => {
			signal = s;
			return new Promise<string>(() => {});
		};
		const a = loadCard('studio:103', fetch);
		const b = loadCard('studio:103', fetch);
		a.release();
		a.release(); // idempotent
		expect(signal!.aborted).toBe(false);
		b.release();
		expect(signal!.aborted).toBe(true);
	});

	it('does not abort a settled flight, and invalidate forces a re-read', async () => {
		let signal: AbortSignal | undefined;
		const fetch = vi.fn(async (s: AbortSignal) => {
			signal = s;
			return 'card';
		});
		const a = loadCard('studio:104', fetch);
		await a.promise;
		a.release();
		expect(signal!.aborted).toBe(false);
		invalidateCard('studio:104');
		await loadCard('studio:104', fetch).promise;
		expect(fetch).toHaveBeenCalledTimes(2);
	});
});

// F68 R3 / RD10, pinned from the OQ1 probe (2026-09-20): one measure decides
// placement — flip above only when the card cannot fit below, and clamp
// horizontally by the overshoot rather than end-aligning.
const rect = (left: number, top: number, w = 34, h = 17) =>
	({ left, top, right: left + w, bottom: top + h, width: w, height: h, x: left, y: top } as DOMRect);

describe('placeCard', () => {
	it('opens below-start when there is room', () => {
		expect(placeCard(rect(120, 468), 288, 126, 1280, 900)).toEqual({ above: false, shiftX: 0 });
	});

	it('flips above when the card would not fit below and there is more room above', () => {
		const p = placeCard(rect(120, 800), 288, 126, 1280, 900);
		expect(p.above).toBe(true);
	});

	it('stays below when neither side fits and below has more room', () => {
		// 30px above, 40px below: nothing fits; stay below (the page scrolls) rather than clip upward.
		expect(placeCard(rect(120, 30), 288, 126, 1280, 30 + 17 + 40).above).toBe(false);
	});

	it('stays below when neither side fits even though above has more room (HOLODEX-444)', () => {
		// 100px above, 40px below, card 126: above would sit at a negative y that nothing can
		// scroll to; below at least extends the page.
		expect(placeCard(rect(120, 100), 288, 126, 1280, 100 + 17 + 40).above).toBe(false);
	});

	it('clamps by the overshoot at a narrow viewport — the probe case: 8px past a 400px page', () => {
		// trigger at x=120, card 288 wide → right edge 408; gutter 16 → allowed 384 → shift −24.
		const p = placeCard(rect(120, 468), 288, 126, 400, 700);
		expect(p.shiftX).toBe(-(408 - (400 - VIEWPORT_GUTTER_PX)));
	});

	it('never shifts past the left gutter', () => {
		// trigger at x=20: the clamp would want −24 but only 4px of shift exist before the gutter.
		expect(placeCard(rect(20, 468), 288, 126, 300, 700).shiftX).toBe(-(20 - VIEWPORT_GUTTER_PX));
	});

	it('uses the 6px gap in the fit test', () => {
		// Exactly cardH of room below is not enough once the gap is counted.
		const top = 900 - 17 - 126;
		expect(placeCard(rect(120, top), 288, 126, 1280, 900).above).toBe(true);
		expect(placeCard(rect(120, top - CARD_GAP_PX), 288, 126, 1280, 900).above).toBe(false);
	});
});
