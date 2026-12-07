import { describe, expect, it } from 'vitest';
import { heldBackIntro, missingFor, outlookLine } from './missingVideos.ts';

// F95 Trash page wording (testing-strategy §48.7 W1, W4).

const DAY = 24 * 60 * 60 * 1000;
const now = Date.parse('2026-12-07T12:00:00Z');
const ago = (d: number) => new Date(now - d * DAY).toISOString();

describe('missingFor', () => {
	it('counts whole days', () => {
		expect(missingFor(ago(0.5), now)).toBe('missing today');
		expect(missingFor(ago(1), now)).toBe('missing 1 day');
		expect(missingFor(ago(46.2), now)).toBe('missing 46 days');
	});
	it('says only "missing" without a date', () => {
		expect(missingFor(undefined, now)).toBe('missing');
	});
});

describe('outlookLine', () => {
	const next = new Date(Date.now() + 30 * DAY).toISOString();
	it('reads off when the rule is off', () => {
		expect(outlookLine({ days: 0 })).toBe('Missing videos stay until you remove them.');
	});
	it('names videos due at the next check first', () => {
		expect(outlookLine({ days: 30, outlook: { due: 1, counting: 4, next, next_count: 4 } })).toBe(
			'1 missing video goes to Trash at the next check · within the hour'
		);
	});
	it('names one date when every counting video falls due that day', () => {
		expect(outlookLine({ days: 30, outlook: { due: 0, counting: 3521, next, next_count: 3521 } })).toMatch(
			/^3521 missing videos go to Trash on .+ · in (29|30)d$/
		);
	});
	it('names the first batch when they fall due on different days', () => {
		expect(outlookLine({ days: 30, outlook: { due: 0, counting: 5, next, next_count: 2 } })).toMatch(
			/^5 missing videos are counting down\. The first 2 go to Trash on /
		);
		expect(outlookLine({ days: 30, outlook: { due: 0, counting: 5, next, next_count: 1 } })).toMatch(
			/^5 missing videos are counting down\. The first goes to Trash on /
		);
	});
	it('says when nothing is missing', () => {
		expect(outlookLine({ days: 30, outlook: { due: 0, counting: 0 } })).toBe('No missing videos.');
	});
});

describe('heldBackIntro', () => {
	it('names the limit, or falls back without it', () => {
		expect(heldBackIntro(30)).toBe('These are past 30 days, but they carry your work, so they wait for you.');
		expect(heldBackIntro(undefined)).toBe('These carry your work, so they wait for you.');
	});
});
