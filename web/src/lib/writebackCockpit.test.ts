import { describe, it, expect } from 'vitest';
import { sourceChips } from './f36';
import type { SourceChip } from './f36';
import { CHIP_CHROME_PX, WIDEST_GLYPH_EM, chipFits, dialogGroup, isCockpitRow, isImageRow, isUnverifiable, needsDecision, pickedForOwner, readbackHint, rowClass, rowStatus, savesDecisionOnly, stacksCandidates, stagedValue, willWrite, writeEntry } from './writebackCockpit';
import type { ResolvedField } from './types';

// Same fixture shape as f36.test.ts: a Title field with a file value and one matched provider
// whose value differs. `write_target` set so the row is writable by default.
function field(over: Partial<ResolvedField> = {}): ResolvedField {
	return {
		canonical: 'title',
		label: 'Title',
		values: ['Blade Runner'],
		write_target: 'Title',
		in_sync: true,
		candidates: [
			{ source: 'file', value: 'Blade Runner' },
			{ source: 'provider:tmdb', provider: 'tmdb', value: 'Blade Runner: Final Cut' }
		],
		...over
	} as ResolvedField;
}

// testing-strategy §45 W4 (HOLODEX-675, F91 P0-8): the dialog's groups follow the server's mark.
describe('dialogGroup', () => {
	it('puts a row that writes on open under To write, marked or not', () => {
		expect(dialogGroup(field(), true)).toBe('write');
		expect(dialogGroup(field({ to_decide: true }), true)).toBe('write');
	});
	it('puts exactly the counted fields under To decide', () => {
		expect(dialogGroup(field({ to_decide: true }), false)).toBe('decide');
	});
	it('puts every other row, a differing poster and a matching field included, under Other values on offer', () => {
		const poster = field({ canonical: 'poster_url', display: 'image_url' });
		const matching = field({ candidates: [{ source: 'file', value: 'Blade Runner' }] });
		expect(dialogGroup(poster, false)).toBe('other');
		expect(dialogGroup(matching, false)).toBe('other');
		expect(dialogGroup(field({ to_decide: false }), false)).toBe('other');
	});
});

describe('isCockpitRow', () => {
	it('is true for every replace field — text and image_url (HOLODEX-403) — and false for merge fields', () => {
		expect(isCockpitRow(field())).toBe(true);
		expect(isCockpitRow(field({ display: 'long_text' }))).toBe(true);
		expect(isCockpitRow(field({ display: 'image_url' }))).toBe(true);
		expect(isCockpitRow(field({ multi: true }))).toBe(false);
		expect(isImageRow(field({ display: 'image_url' }))).toBe(true);
		expect(isImageRow(field())).toBe(false);
		expect(isImageRow(field({ display: 'image_url', multi: true }))).toBe(false);
	});
});

describe('stacksCandidates', () => {
	// A stub measure for rows that aren't about measurement: the fixture's 23-character title fits.
	const fits = (c: SourceChip) => c.value.length <= 32;
	it('stacks long_text always, and any row with a candidate a chip would truncate (HOLODEX-434)', () => {
		const short = field();
		expect(stacksCandidates(short, sourceChips(short), fits)).toBe(false);
		expect(stacksCandidates(field({ display: 'long_text' }), sourceChips(short), fits)).toBe(true);
		const long = 'https://www.sonypictures.com/movies/blackdynamite';
		const url = field({ candidates: [{ source: 'file', value: 'x' }, { source: 'provider:tmdb', provider: 'tmdb', value: long }] });
		expect(stacksCandidates(url, sourceChips(url), fits)).toBe(true);
	});
	it('stacks on the measured width, not the character count (HOLODEX-483)', () => {
		// Both are 30–31 characters; only the all-caps value overflows the chip.
		const measured = (c: SourceChip) => c.value !== 'MEMORIES OF WAR MAKE MANY WOMEN';
		const caps = field({ candidates: [{ source: 'file', value: 'MEMORIES OF WAR MAKE MANY WOMEN' }] });
		const title = field({ candidates: [{ source: 'file', value: 'The Quick Brown Fox Jumps Over' }] });
		expect(stacksCandidates(caps, sourceChips(caps), measured)).toBe(true);
		expect(stacksCandidates(title, sourceChips(title), measured)).toBe(false);
	});
	it('counts a standing manual literal (it renders as a value chip), never image rows or merge fields', () => {
		const long = 'a'.repeat(33);
		const manual = field({ decision: { source: 'manual', manual_value: long, standing: true } } as Partial<ResolvedField>);
		expect(stacksCandidates(manual, sourceChips(manual), fits)).toBe(true);
		expect(stacksCandidates(field(), sourceChips(field()), fits)).toBe(false);
		const img = field({ display: 'image_url', candidates: [{ source: 'provider:tmdb', provider: 'tmdb', value: 'https://image.tmdb.org/t/p/original/abcdef.jpg' }] });
		expect(stacksCandidates(img, sourceChips(img), fits)).toBe(false);
		expect(stacksCandidates(field({ multi: true }), [], fits)).toBe(false);
	});
});

describe('chipFits', () => {
	// No canvas under node: every glyph measures WIDEST_GLYPH_EM, so the value cap is 15 glyphs.
	const chip = (value: string, labels = ['tmdb']): SourceChip =>
		({ key: 'provider:tmdb', value, sources: labels, labels, decisionSource: 'provider:tmdb' }) as SourceChip;
	const glyph = 12 * WIDEST_GLYPH_EM;
	const suffix = (s: string) => s.length * 10.4 * WIDEST_GLYPH_EM;
	it('caps the value at the 14rem span, whatever the column', () => {
		expect(chipFits(chip('a'.repeat(15)))).toBe(true);
		expect(chipFits(chip('a'.repeat(16)))).toBe(false);
	});
	it('fits the whole chip — value, ·source suffix and chrome — into a narrow column (HOLODEX-584)', () => {
		const need = 10 * glyph + suffix('·tmdb') + CHIP_CHROME_PX;
		expect(chipFits(chip('a'.repeat(10)), need)).toBe(true);
		expect(chipFits(chip('a'.repeat(10)), need - 1)).toBe(false);
		// A longer provenance takes more of the column.
		expect(chipFits(chip('a'.repeat(10), ['file', 'tmdb']), need)).toBe(false);
	});
});

// testing-strategy §62 W1 (HOLODEX-699): what each row says Write will do.
describe('rowStatus', () => {
	it('never writes a row with nothing chosen, even one the owner has touched', () => {
		expect(willWrite(field(), '', { staged: { key: null, custom: '' }, touched: true })).toBe(false);
	});
	const say = (f: ResolvedField, key: string | null, touched = true, custom = '') => {
		const chips = sourceChips(f);
		return rowStatus(f, chips, stagedValue(chips, { key, custom }), { staged: { key, custom }, touched });
	};
	const fileDecided = { decision: { source: 'file', standing: true } } as Partial<ResolvedField>;
	const tmdbDecided = { decision: { source: 'provider:tmdb', standing: true }, in_sync: false } as Partial<ResolvedField>;
	it('says nothing is decided until a choice is made, even with an empty file value', () => {
		expect(say(field(), null, false)).toBe('undecided');
		expect(say(field({ candidates: [{ source: 'file', value: '' }] }), null, false)).toBe('undecided');
		expect(say(field({ write_target: undefined }), null, false)).toBe('undecided');
	});
	it('says what a fresh pick will do', () => {
		expect(say(field(), 'provider:tmdb')).toBe('write');
		expect(say(field(), 'file')).toBe('keep');
		expect(say(field({ write_target: undefined }), 'provider:tmdb')).toBe('holodex');
		expect(say(field(), 'custom')).toBe('type');
		expect(say(field(), 'custom', true, 'Mine')).toBe('write');
	});
	it('says where an earlier decision stands', () => {
		expect(say(field(tmdbDecided), 'provider:tmdb', false)).toBe('write');
		expect(say(field(fileDecided), 'file', false)).toBe('on-file');
		expect(say(field({ ...tmdbDecided, write_target: undefined }), 'provider:tmdb', false)).toBe('holodex');
		expect(say(field(tmdbDecided), 'file')).toBe('keep');
	});
	it('has no status for a merge field, and two for a set row', () => {
		expect(say(field({ multi: true }), null, false)).toBeNull();
		const tags = (in_sync: boolean) => field({ canonical: 'genres', multi: true, write_target: 'Genre', in_sync });
		expect(say(tags(false), null, false)).toBe('write');
		expect(say(tags(true), null, false)).toBe('on-file');
	});
});

describe('stagedValue', () => {
	const chips = sourceChips(field());
	it('returns the staged chip value, the trimmed custom literal, or nothing', () => {
		expect(stagedValue(chips, { key: 'file', custom: '' })).toBe('Blade Runner');
		expect(stagedValue(chips, { key: 'provider:tmdb', custom: '' })).toBe('Blade Runner: Final Cut');
		expect(stagedValue(chips, { key: 'custom', custom: '  Director Cut ' })).toBe('Director Cut');
		expect(stagedValue(chips, { key: null, custom: 'ignored' })).toBe('');
		expect(stagedValue(chips, { key: 'provider:gone', custom: '' })).toBe('');
	});
});

describe('rowClass', () => {
	it('is unwritable when the container has no tag, regardless of value', () => {
		expect(rowClass(field({ write_target: undefined }), 'anything')).toBe('unwritable');
	});
	it('matches when the live value equals the file value (whitespace-insensitive)', () => {
		expect(rowClass(field(), 'Blade Runner')).toBe('matches');
		expect(rowClass(field(), '  Blade Runner ')).toBe('matches');
	});
	it('is write when the live value differs from the file value', () => {
		expect(rowClass(field(), 'Blade Runner: Final Cut')).toBe('write');
	});
	it('matches an empty file value only with an empty staged value', () => {
		const f = field({ candidates: [{ source: 'file', value: '' }, { source: 'provider:tmdb', provider: 'tmdb', value: 'X' }] });
		expect(rowClass(f, '')).toBe('matches');
		expect(rowClass(f, 'X')).toBe('write');
	});
	it('never matches when the field carries no candidates at all', () => {
		expect(rowClass(field({ candidates: undefined }), '')).toBe('write');
	});
	it('lets the ledger witness stand in for the file value on an image row (ADR-101)', () => {
		const url = 'https://x/p.jpg';
		const base = {
			display: 'image_url' as const,
			write_target: 'cover.jpg',
			values: [url],
			candidates: [{ source: 'file' as const, value: '' }, { source: 'provider:tmdb' as const, provider: 'tmdb', value: url }],
			decision: { source: 'provider:tmdb' as const, standing: true }
		};
		expect(rowClass(field({ ...base, in_sync: true }), url)).toBe('matches');
		expect(rowClass(field({ ...base, in_sync: false }), url)).toBe('write');
		expect(rowClass(field({ ...base, in_sync: undefined }), url)).toBe('write');
		// witnessed, but re-pointed at another value → differs again
		expect(rowClass(field({ ...base, in_sync: true }), 'https://x/other.jpg')).toBe('write');
		// the verdict is keyed on in_sync, not display: a provider poster the allowlist
		// degraded to text is still witnessed by the ledger
		expect(rowClass(field({ ...base, display: undefined, in_sync: true }), url)).toBe('matches');
	});
	it('ignores the in_sync verdict on an undecided row — it is true by construction (HOLODEX-433)', () => {
		const url = 'https://x/p.jpg';
		const undecided = {
			display: 'image_url' as const,
			write_target: 'cover.jpg',
			values: [url],
			candidates: [{ source: 'file' as const, value: '' }, { source: 'provider:tmdb' as const, provider: 'tmdb', value: url }],
			in_sync: true
		};
		expect(rowClass(field({ ...undecided, decision: { source: 'provider:tmdb', standing: false } }), url)).toBe('write');
		expect(rowClass(field({ ...undecided, decision: undefined }), url)).toBe('write');
		// same for an undecided provider-winning text row
		expect(
			rowClass(
				field({ values: ['Blade Runner: Final Cut'], decision: { source: 'provider:tmdb', standing: false } }),
				'Blade Runner: Final Cut'
			)
		).toBe('write');
	});
});

describe('isUnverifiable', () => {
	it('is true only for a writable cockpit row whose in_sync is absent (ADR-093)', () => {
		expect(isUnverifiable(field({ in_sync: undefined }))).toBe(true);
		expect(isUnverifiable(field({ in_sync: false }))).toBe(false);
		expect(isUnverifiable(field({ in_sync: true }))).toBe(false);
		expect(isUnverifiable(field({ in_sync: undefined, write_target: undefined }))).toBe(false);
		expect(isUnverifiable(field({ in_sync: undefined, display: 'image_url' }))).toBe(true);
	});
});

describe('readbackHint', () => {
	const gap = { write_tag: 'Year', add_one_of: ['Year'] };
	const decided = { source: 'provider:tmdb', standing: true } as const;
	it('shows on a decided read-back gap Holodex has never written (ADR-119 D4)', () => {
		expect(readbackHint(field({ in_sync: undefined, decision: decided, readback_gap: gap }))).toEqual({
			tag: 'Year',
			keys: ['Year']
		});
	});
	it('is absent once the ledger witnesses the row, on an undecided row, and without a gap', () => {
		expect(readbackHint(field({ in_sync: true, decision: decided, readback_gap: gap }))).toBeNull();
		expect(readbackHint(field({ in_sync: false, decision: decided, readback_gap: gap }))).toBeNull();
		expect(readbackHint(field({ in_sync: undefined, decision: { source: 'file', standing: false }, readback_gap: gap }))).toBeNull();
		expect(readbackHint(field({ in_sync: undefined, decision: decided }))).toBeNull();
		expect(readbackHint(field({ in_sync: undefined, decision: decided, readback_gap: gap, write_target: undefined }))).toBeNull();
	});
});

describe('needsDecision', () => {
	it('is true for an undecided row whatever is staged (the checkbox is the commit)', () => {
		const f = field();
		const chips = sourceChips(f);
		expect(needsDecision(f, chips, { key: 'provider:tmdb', custom: '' })).toBe(true);
		expect(needsDecision(f, chips, { key: 'file', custom: '' })).toBe(true);
	});
	it('is true for an RD6 pending winner (decision present but not standing)', () => {
		const f = field({
			values: ['Blade Runner: Final Cut'],
			decision: { source: 'provider:tmdb', standing: false },
			candidates: [{ source: 'file', value: '' }, { source: 'provider:tmdb', provider: 'tmdb', value: 'Blade Runner: Final Cut' }]
		});
		const chips = sourceChips(f);
		expect(needsDecision(f, chips, { key: 'provider:tmdb', custom: '' })).toBe(true);
	});
	it('is false for a decided row whose staged pick is the committed selection', () => {
		const f = field({ decision: { source: 'provider:tmdb', standing: true } });
		const chips = sourceChips(f);
		expect(needsDecision(f, chips, { key: 'provider:tmdb', custom: '' })).toBe(false);
	});
	it('is true when a decided row is re-pointed at a different chip', () => {
		const f = field({ decision: { source: 'provider:tmdb', standing: true } });
		const chips = sourceChips(f);
		expect(needsDecision(f, chips, { key: 'file', custom: '' })).toBe(true);
		expect(needsDecision(f, chips, { key: 'custom', custom: 'Other' })).toBe(true);
	});
	it('compares the custom literal when both committed and staged are manual', () => {
		const f = field({ decision: { source: 'manual', standing: true, manual_value: 'Mine' } });
		const chips = sourceChips(f);
		expect(needsDecision(f, chips, { key: 'custom', custom: 'Mine' })).toBe(false);
		expect(needsDecision(f, chips, { key: 'custom', custom: ' Mine ' })).toBe(false);
		expect(needsDecision(f, chips, { key: 'custom', custom: 'Yours' })).toBe(true);
	});
	it('is false for merge rows and for a null staged key; an image row decides like any other', () => {
		expect(needsDecision(field({ display: 'image_url' }), [], { key: 'file', custom: '' })).toBe(true);
		expect(needsDecision(field({ multi: true }), [], { key: 'file', custom: '' })).toBe(false);
		expect(needsDecision(field(), sourceChips(field()), { key: null, custom: '' })).toBe(false);
	});
});

describe('willWrite', () => {
	const tmdb = { key: 'provider:tmdb', custom: '' };
	const off = { touched: false };
	it('never writes a row that is unwritable or already matches the file', () => {
		expect(willWrite(field({ write_target: undefined }), 'X', { staged: tmdb, ...off, touched: true })).toBe(false);
		expect(willWrite(field(), 'Blade Runner', { staged: { key: 'file', custom: '' }, ...off, touched: true })).toBe(false);
	});
	it('never writes an undecided cockpit row the owner did not touch (the RD6 pending winner)', () => {
		expect(willWrite(field(), 'Blade Runner: Final Cut', { staged: tmdb, ...off })).toBe(false);
		const pending = field({ decision: { source: 'provider:tmdb', standing: false } });
		expect(willWrite(pending, 'Blade Runner: Final Cut', { staged: tmdb, ...off })).toBe(false);
	});
	it('writes an undecided cockpit row once the owner picked a chip — picking is the confirm', () => {
		expect(willWrite(field(), 'Blade Runner: Final Cut', { staged: tmdb, ...off, touched: true })).toBe(true);
	});
	it('always writes a standing-decided cockpit row that differs from the file, touched or not', () => {
		const decided = field({ decision: { source: 'provider:tmdb', standing: true } });
		expect(willWrite(decided, 'Blade Runner: Final Cut', { staged: tmdb, ...off })).toBe(true);
	});
	it('treats a blank Custom pick as nothing chosen', () => {
		const decided = field({ decision: { source: 'provider:tmdb', standing: true } });
		expect(willWrite(decided, '', { staged: { key: 'custom', custom: '  ' }, ...off, touched: true })).toBe(false);
	});
	it('never writes a merge row — nothing there can be decided from the dialog', () => {
		const genres = field({ multi: true, candidates: [{ source: 'file', value: 'drama' }] });
		expect(willWrite(genres, 'drama, action', { staged: { key: null, custom: '' }, touched: true })).toBe(false);
	});
	it('writes an image row exactly like a text row: picked provider tile → write; file tile → nothing', () => {
		const poster = field({
			display: 'image_url',
			write_target: 'cover.jpg',
			candidates: [{ source: 'file', value: '' }, { source: 'provider:tmdb', provider: 'tmdb', value: 'https://x/p.jpg' }]
		});
		expect(willWrite(poster, 'https://x/p.jpg', { staged: { key: 'provider:tmdb', custom: '' }, touched: true })).toBe(true);
		expect(willWrite(poster, 'https://x/p.jpg', { staged: { key: 'provider:tmdb', custom: '' }, touched: false })).toBe(false);
		expect(willWrite(poster, '', { staged: { key: 'file', custom: '' }, touched: true })).toBe(false);
		expect(savesDecisionOnly(poster, sourceChips(poster), '', { staged: { key: 'file', custom: '' }, touched: true })).toBe(true);
	});
});

describe('savesDecisionOnly', () => {
	const tmdb = { key: 'provider:tmdb', custom: '' };
	it('is false for an untouched row, whatever its state', () => {
		const unmapped = field({ write_target: undefined });
		expect(savesDecisionOnly(unmapped, sourceChips(unmapped), 'Blade Runner: Final Cut', { staged: tmdb, touched: false })).toBe(false);
	});
	it('is true for an unmapped field the owner decided here — the decision lands in Holodex only', () => {
		const unmapped = field({ write_target: undefined });
		expect(savesDecisionOnly(unmapped, sourceChips(unmapped), 'Blade Runner: Final Cut', { staged: tmdb, touched: true })).toBe(true);
	});
	it('is true for a decided, mapped row re-pointed at the file value (nothing to write)', () => {
		const decided = field({ decision: { source: 'provider:tmdb', standing: true } });
		expect(savesDecisionOnly(decided, sourceChips(decided), 'Blade Runner', { staged: { key: 'file', custom: '' }, touched: true })).toBe(true);
	});
	it('is false when the row writes to the file instead (the decision rides with the write)', () => {
		const f = field();
		expect(savesDecisionOnly(f, sourceChips(f), 'Blade Runner: Final Cut', { staged: tmdb, touched: true })).toBe(false);
	});
	it('is false when the staged pick equals the standing decision, or the Custom literal is blank', () => {
		const decided = field({ write_target: undefined, decision: { source: 'provider:tmdb', standing: true } });
		expect(savesDecisionOnly(decided, sourceChips(decided), 'Blade Runner: Final Cut', { staged: tmdb, touched: true })).toBe(false);
		const unmapped = field({ write_target: undefined });
		expect(savesDecisionOnly(unmapped, sourceChips(unmapped), '', { staged: { key: 'custom', custom: ' ' }, touched: true })).toBe(false);
	});
});

// testing-strategy §59 W1 (HOLODEX-693, F36 P1-7): a field the file is missing opens picked.
describe('pickedForOwner', () => {
	const cand = (source: string, value: string, over = {}) => ({ source: `provider:${source}`, provider: source, value, ...over });
	function missing(candidates: object[], over: Partial<ResolvedField> = {}): ResolvedField {
		return field({
			canonical: 'studio',
			label: 'Studio',
			write_target: 'Publisher',
			decision: { source: 'provider:provider-1', standing: false },
			candidates: [{ source: 'file', value: '' }, ...candidates] as ResolvedField['candidates'],
			...over
		});
	}
	const pick = (f: ResolvedField) => {
		const picked = pickedForOwner(f, sourceChips(f));
		return picked && { key: picked.key, source: picked.source };
	};
	const one = [cand('provider-1', 'Example Pictures')];

	it('picks the one provider value for release date, overview and studio only', () => {
		for (const canonical of ['release_date', 'overview', 'studio']) {
			expect(pick(missing(one, { canonical }))).toEqual({ key: 'provider:provider-1', source: 'provider-1' });
		}
		expect(pick(missing(one, { canonical: 'title' }))).toBeNull();
		expect(pick(missing(one, { canonical: 'director' }))).toBeNull();
	});
	it('leaves a field alone when the file has a value, is unreadable, or has no tag for it', () => {
		expect(pick(missing([], { candidates: [{ source: 'file', value: 'On File' }, ...one] as ResolvedField['candidates'] }))).toBeNull();
		expect(pick(missing(one, { readback_gap: { write_tag: 'Publisher', add_one_of: ['Publisher'] } }))).toBeNull();
		expect(pick(missing(one, { in_sync: undefined }))).toBeNull();
		expect(pick(missing(one, { write_target: undefined }))).toBeNull();
		expect(pick(missing(one, { candidates: undefined }))).toBeNull();
	});
	it('leaves a decided field alone, "keep the file\'s value" included', () => {
		expect(pick(missing(one, { decision: { source: 'file', standing: true } }))).toBeNull();
		expect(pick(missing(one, { decision: { source: 'provider:provider-1', standing: true } }))).toBeNull();
	});
	it('leaves a disagreement to the owner, and treats same-ish values as agreeing', () => {
		expect(pick(missing([...one, cand('provider-2', 'Sample Films')]))).toBeNull();
		expect(pick(missing([...one, cand('film:42', 'Sample Films')]))).toBeNull();
		expect(pick(missing([...one, cand('provider-2', 'example pictures')]))).toEqual({ key: 'provider:provider-1', source: 'provider-1' });
	});
	it('never picks a filename guess or a Film value alone, and a guess never blocks the provider', () => {
		expect(pick(missing([cand('filename', 'Guess')]))).toBeNull();
		expect(pick(missing([cand('film:42', 'Example Pictures')]))).toBeNull();
		const guessWins = missing([cand('filename', 'Guess'), ...one], { decision: { source: 'provider:filename', standing: false }, winning_source: 'filename:studio' });
		expect(pick(guessWins)).toEqual({ key: 'provider:provider-1', source: 'provider-1' });
	});
	it('names the provider and its spelling, not a guess that offers the same value', () => {
		const f = missing([cand('filename', 'example pictures'), ...one], { decision: { source: 'provider:filename', standing: false } });
		const picked = pickedForOwner(f, sourceChips(f))!;
		expect(picked.source).toBe('provider-1');
		expect(picked.chips.find((c) => c.key === picked.key)).toMatchObject({ value: 'Example Pictures', decisionSource: 'provider:provider-1', labels: ['filename', 'provider-1'] });
	});
	it('never picks a value the server marks, such as one the owner removed', () => {
		expect(pick(missing([cand('provider-1', 'Example Pictures', { no_pick: true })]))).toBeNull();
	});
});

// testing-strategy §75 W1 (HOLODEX-730, F85 P0-7): the automatic image opens picked when the
// file has no cover art and nothing else is on offer.
describe('pickedForOwner on the Poster row', () => {
	const AUTO = { source: 'local:automatic', value: 'local:automatic#cc', image_url: '/auto' };
	function poster(candidates: object[], over: Partial<ResolvedField> = {}): ResolvedField {
		return field({
			canonical: 'poster_url',
			label: 'Poster',
			display: 'image_url',
			values: [],
			winning_source: undefined,
			write_target: 'cover.jpg',
			decision: { source: 'file', standing: false },
			candidates: candidates as ResolvedField['candidates'],
			...over
		});
	}
	const NO_COVER = { source: 'file', value: '' };
	const pick = (f: ResolvedField) => pickedForOwner(f, sourceChips(f))?.key ?? null;

	it('picks the automatic image when it is the only one', () => {
		expect(pick(poster([NO_COVER, AUTO]))).toBe('local:automatic');
	});
	it('picks nothing when any other image exists', () => {
		expect(pick(poster([{ source: 'file', value: 'file#ff', image_url: '/file' }, AUTO]))).toBeNull();
		expect(pick(poster([{ source: 'file', value: '', image_url: '/file' }, AUTO]))).toBeNull();
		expect(pick(poster([NO_COVER, { source: 'provider:provider-1', provider: 'provider-1', value: 'https://img.example/p.jpg' }, AUTO]))).toBeNull();
		for (const kind of ['frame', 'upload']) {
			const own = { source: `local:${kind}`, value: `local:${kind}#aa`, image_url: '/own' };
			expect(pick(poster([NO_COVER, own, AUTO]))).toBeNull();
			expect(pick(poster([NO_COVER, own]))).toBeNull();
		}
	});
	it('leaves a decided poster, an unwritable file and unread choices alone', () => {
		expect(pick(poster([NO_COVER, AUTO], { decision: { source: 'file', standing: true } }))).toBeNull();
		expect(pick(poster([NO_COVER, AUTO], { write_target: undefined }))).toBeNull();
		expect(pick(poster([NO_COVER, { ...AUTO, no_pick: true }]))).toBeNull();
		expect(pick(poster([NO_COVER]))).toBeNull();
	});
});

// §59 W2: the write history names the source that was picked, not the one that won at open.
describe('writeEntry source', () => {
	const f = field({ winning_source: 'file:Title' });
	const source = (...args: Parameters<typeof writeEntry>) => (writeEntry(...args) as { source?: string }).source;
	it('names the picked source', () => {
		expect(source(f, 'Blade Runner: Final Cut', { key: 'provider:tmdb', custom: '' })).toBe('tmdb:title');
		expect(source(f, 'Mine', { key: 'custom', custom: 'Mine' })).toBe('manual:title');
	});
	it('keeps a standing decision\'s source when another provider shares its chip', () => {
		const shared = field({
			winning_source: 'provider-2:title',
			decision: { source: 'provider:provider-2', standing: true },
			candidates: [
				{ source: 'file', value: 'On File' },
				{ source: 'provider:provider-1', provider: 'provider-1', value: 'Same Title' },
				{ source: 'provider:provider-2', provider: 'provider-2', value: 'Same Title' }
			]
		});
		expect(source(shared, 'Same Title', { key: 'provider:provider-1', custom: '' })).toBe('provider-2:title');
	});
	it('keeps the winner\'s own key when that source is the one picked', () => {
		const won = field({ winning_source: 'tmdb:original_title' });
		expect(source(won, 'x', { key: 'provider:tmdb', custom: '' })).toBe('tmdb:original_title');
		expect(source(field({ winning_source: 'local:upload:poster_url' }), 'x', { key: 'local:upload', custom: '' })).toBe('local:upload:poster_url');
	});
});
