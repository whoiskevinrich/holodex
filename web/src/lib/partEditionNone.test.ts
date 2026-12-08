import { describe, it, expect } from 'vitest';
import {
	NONE_KEY,
	cockpitChips,
	cockpitSelection,
	needsDecision,
	offersNone,
	rowClass,
	savesDecisionOnly,
	willWrite,
	writeEntry,
	writesClear
} from './writebackCockpit';
import type { ResolvedField } from './types';

// The writeback dialog's Remove choice (keyed `none`) on the Edition and Part rows (HOLODEX-659,
// docs/design/part-edition-edit-remove-handoff.md §2).

function part(over: Partial<ResolvedField> = {}): ResolvedField {
	return {
		canonical: 'part',
		label: 'Part',
		values: ['2'],
		write_target: 'PART_NUMBER',
		in_sync: true,
		decision: { source: 'file', standing: false },
		candidates: [{ source: 'file', value: '2' }],
		...over
	} as ResolvedField;
}
const none = { key: NONE_KEY, custom: '' };

describe('offersNone / cockpitChips', () => {
	it('offers None on edition and part only — studio keeps its picker ×', () => {
		expect(offersNone(part())).toBe(true);
		expect(offersNone(part({ canonical: 'edition' }))).toBe(true);
		expect(offersNone(part({ canonical: 'studio' }))).toBe(false);
		expect(offersNone(part({ canonical: 'title' }))).toBe(false);
		expect(offersNone(part({ multi: true }))).toBe(false);
	});
	it('offers Remove on collection unless its film supplies the value (HOLODEX-660)', () => {
		const coll = (over: Partial<ResolvedField> = {}) => part({ canonical: 'collection', label: 'Collection', ...over });
		expect(offersNone(coll())).toBe(true);
		expect(offersNone(coll({ decision: { source: 'manual', standing: true } }))).toBe(true);
		// The sole film deciding by default, and the owner's standing film pick.
		expect(offersNone(coll({ decision: { source: 'provider:film:7', standing: false } }))).toBe(false);
		expect(offersNone(coll({ decision: { source: 'provider:film:7', standing: true } }))).toBe(false);
		// A removal that beat the film still opens on Remove.
		const cleared = coll({ values: [], in_sync: false, decision: { source: 'manual', standing: true } });
		expect(cockpitSelection(cleared, cockpitChips(cleared))).toEqual({ key: NONE_KEY, pending: false });
		expect(cockpitChips(coll({ decision: { source: 'provider:film:7', standing: false } })).map((c) => c.key)).not.toContain(NONE_KEY);
	});
	it('puts Remove last, after Custom', () => {
		expect(cockpitChips(part()).map((c) => c.key)).toEqual(['file', 'custom', NONE_KEY]);
		expect(cockpitChips(part()).at(-1)?.labels).toEqual(['Remove']);
		expect(cockpitChips(part({ canonical: 'studio' })).map((c) => c.key)).toEqual(['file', 'custom']);
	});
	it('keeps Remove after a saved manual value — never between value chips', () => {
		const f = part({
			values: ['3'],
			in_sync: false,
			decision: { source: 'manual', standing: true },
			candidates: [
				{ source: 'file', value: '2' },
				{ source: 'manual', value: '3' }
			]
		});
		const chips = cockpitChips(f);
		// The saved manual value renders on the custom chip, so Remove must follow it.
		expect(chips.map((c) => c.key)).toEqual(['file', 'custom', NONE_KEY]);
	});
});

describe('cockpitSelection', () => {
	it('opens a row already removed on the page on None', () => {
		const f = part({ values: [], in_sync: false, decision: { source: 'manual', standing: true } });
		expect(cockpitSelection(f, cockpitChips(f))).toEqual({ key: NONE_KEY, pending: false });
	});
	it('otherwise selects what resolveSelection does', () => {
		expect(cockpitSelection(part(), cockpitChips(part())).key).toBe('file');
	});
});

describe('a staged None', () => {
	it('writes a tag delete when the file still carries the part', () => {
		const f = part();
		expect(rowClass(f, '')).toBe('write');
		expect(willWrite(f, '', { staged: none, touched: true })).toBe(true);
		expect(writesClear(f, none)).toBe(true);
		expect(writeEntry(f, '', none)).toEqual({ field: 'part', clear: true });
	});
	it('needs a clear decision first, unless one already stands', () => {
		expect(needsDecision(part(), cockpitChips(part()), none)).toBe(true);
		const removed = part({ values: [], in_sync: false, decision: { source: 'manual', standing: true } });
		expect(needsDecision(removed, cockpitChips(removed), none)).toBe(false);
		expect(willWrite(removed, '', { staged: none, touched: false })).toBe(true);
	});
	it('matches a file with no part: nothing to write, only the decision is saved', () => {
		const f = part({ values: [], candidates: [{ source: 'file', value: '' }] });
		expect(rowClass(f, '')).toBe('matches');
		expect(willWrite(f, '', { staged: none, touched: true })).toBe(false);
		expect(savesDecisionOnly(f, cockpitChips(f), '', { staged: none, touched: true })).toBe(true);
	});
	it('is no clear on a field that does not offer None', () => {
		expect(writesClear(part({ canonical: 'studio' }), none)).toBe(false);
	});
});
