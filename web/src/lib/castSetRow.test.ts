import { describe, it, expect } from 'vitest';
import { isCastSetRow, isSetRow, isTagSetRow, needsWriteback, outOfSyncCount } from './f36';
import { rowClass, setNouns, tagSetDiff, willWrite, writeEntry } from './writebackCockpit';
import type { ResolvedField } from './types';

// HOLODEX-650 (F72 P0-7/P0-8): the actors row is the cast set — written exactly like the tag
// set row, with its own nouns.
function cast(over: Partial<ResolvedField> = {}): ResolvedField {
	return {
		canonical: 'actors',
		label: 'Actors',
		multi: true,
		values: ['Person One', 'Person Three'],
		items: [
			{ value: 'Person One', sources: ['file:Cast'], on_file: true },
			{ value: 'Person Three', sources: ['curation'], on_file: false }
		],
		file_only: ['Person Two'],
		in_sync: false,
		write_target: 'QuickTime:Artist',
		winning_source: 'file:Cast',
		...over
	} as ResolvedField;
}
const pick = { staged: { key: null, custom: '' }, touched: false };

describe('isCastSetRow', () => {
	it('is the multi actors row only, and a set row', () => {
		expect(isCastSetRow(cast())).toBe(true);
		expect(isSetRow(cast())).toBe(true);
		expect(isTagSetRow(cast())).toBe(false);
		expect(isCastSetRow(cast({ canonical: 'director' }))).toBe(false);
		expect(isCastSetRow(cast({ multi: false }))).toBe(false);
	});
});

describe('cast set row writes', () => {
	it('writes on open when the file lags, untouched (P0-8e)', () => {
		expect(rowClass(cast(), '')).toBe('write');
		expect(willWrite(cast(), '', pick)).toBe(true);
	});
	it('writes on open when the file was never read (P0-8c)', () => {
		expect(willWrite(cast({ in_sync: undefined }), '', pick)).toBe(true);
	});
	it('matches and never writes when the sets agree (P0-8a)', () => {
		expect(rowClass(cast({ in_sync: true }), '')).toBe('matches');
		expect(willWrite(cast({ in_sync: true }), '', pick)).toBe(false);
	});
	it('is unwritable without a write target (P0-8d)', () => {
		expect(willWrite(cast({ write_target: undefined }), '', pick)).toBe(false);
	});
	it('counts toward the Write button only when known to differ', () => {
		expect(needsWriteback(cast())).toBe(true);
		expect(needsWriteback(cast({ in_sync: undefined }))).toBe(false);
		expect(outOfSyncCount([cast(), cast({ in_sync: true })])).toBe(1);
	});
	it('writes and counts an emptied cast (P0-7d, "Clears the file\'s cast.")', () => {
		const emptied = cast({ values: [], items: [], file_only: ['Person One'] });
		expect(willWrite(emptied, '', pick)).toBe(true);
		expect(needsWriteback(emptied)).toBe(true);
	});
	it('sends the whole cast as the payload (the server recomputes it, P0-8f)', () => {
		expect(writeEntry(cast(), '', pick.staged)).toEqual({
			field: 'actors',
			values: ['Person One', 'Person Three'],
			source: 'file:Cast'
		});
	});
});

describe('cast set row body', () => {
	it('splits the chips like the tag set row', () => {
		expect(tagSetDiff(cast())).toMatchObject({
			known: true,
			onFile: ['Person One'],
			willAdd: ['Person Three'],
			willDrop: ['Person Two']
		});
	});
	it('uses people nouns (handoff §5)', () => {
		expect(setNouns(cast(), 2)).toEqual({
			list: 'People to write',
			count: 'people on this page',
			clears: "Clears the file's cast."
		});
		expect(setNouns(cast(), 1).count).toBe('person on this page');
		expect(setNouns(cast({ canonical: 'genres' }), 1)).toEqual({
			list: 'Tags to write',
			count: 'applied tag',
			clears: "Clears the file's tags."
		});
	});
});
