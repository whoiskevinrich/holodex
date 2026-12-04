import { describe, expect, it } from 'vitest';
import { isOneCase, suggestTitleCase, toTitleCase } from './titleCase.ts';

// Cases mirror docs/specs/video-title-case.md P0-1 and RD2/RD3.
describe('toTitleCase', () => {
	it.each([
		['the long goodbye at midnight', 'The Long Goodbye at Midnight'],
		['THE LONG GOODBYE AT MIDNIGHT', 'The Long Goodbye at Midnight'],
		['the iPhone story at dusk: a NYC night', 'The iPhone Story at Dusk: A NYC Night'],
		['self-made man', 'Self-Made Man'],
		['THE END—A NEW START', 'The End—A New Start'],
		["DON'T LOOK NOW", "Don't Look Now"],
		['(untitled) cut', '(Untitled) Cut'],
		['the 2nd reel in 1080p', 'The 2nd Reel in 1080p'],
		['ÉTÉ À PARIS', 'Été À Paris'],
		['what it is - a story', 'What It Is - A Story'],
		['nyc', 'Nyc'],
		['of mice and men', 'Of Mice and Men'],
		['the one to watch', 'The One to Watch'],
		['what we were made of', 'What We Were Made Of']
	])('%s → %s', (input, out) => {
		expect(toTitleCase(input)).toBe(out);
	});

	it('keeps spacing exactly', () => {
		expect(toTitleCase('  the  long   goodbye ')).toBe('  The  Long   Goodbye ');
	});

	it('is idempotent and changes letter case only', () => {
		for (const t of [
			'THE LONG GOODBYE AT MIDNIGHT',
			'the iPhone story at dusk: a NYC night',
			"don't look now - self-made",
			'東京 story'
		]) {
			const once = toTitleCase(t);
			expect(toTitleCase(once)).toBe(once);
			expect(once.toLowerCase()).toBe(t.toLowerCase());
		}
	});
});

describe('isOneCase', () => {
	it.each([
		['all lower', true],
		['ALL UPPER 1999', true],
		['Mixed Case', false],
		['1999', false],
		['東京', false]
	])('%s → %s', (input, out) => {
		expect(isOneCase(input)).toBe(out);
	});
});

describe('suggestTitleCase', () => {
	it('suggests for a one-case title', () => {
		expect(suggestTitleCase('THE LONG GOODBYE')).toBe('The Long Goodbye');
	});
	it('suggests nothing for a mixed, caseless or already-correct title', () => {
		expect(suggestTitleCase('the iPhone story')).toBeNull();
		expect(suggestTitleCase('1999')).toBeNull();
		expect(suggestTitleCase('東京')).toBeNull();
	});
});
