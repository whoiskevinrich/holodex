import { describe, it, expect } from 'vitest';
import {
	baselineCandidateValue,
	decidedSource,
	fileCandidateValue,
	isPendingSelection,
	isReplaceField,
	isWritable,
	matchesFile,
	needsWriteback,
	outOfSync,
	outOfSyncCount,
	providerCandidates,
	providerOf,
	selectedChipKey,
	foldKey,
	sourceChips,
	startsOnCustom,
	writeButtonLabel
} from './f36';
import type { ResolvedField } from './types';

// A minimal replace field with the F36 payload filled in. Defaults model a Title field with a
// file value and one matched provider whose value differs (the classic masking case).
function field(over: Partial<ResolvedField> = {}): ResolvedField {
	return {
		canonical: 'title',
		label: 'Title',
		values: ['Blade Runner'],
		candidates: [
			{ source: 'file', value: 'Blade Runner' },
			{ source: 'provider:tmdb', provider: 'tmdb', value: 'Blade Runner: Final Cut' }
		],
		...over
	};
}

describe('providerOf', () => {
	it('extracts the provider name', () => {
		expect(providerOf('provider:tmdb')).toBe('tmdb');
	});
	it('is empty for file/manual', () => {
		expect(providerOf('file')).toBe('');
		expect(providerOf('manual')).toBe('');
	});
});

describe('isReplaceField', () => {
	it('is true for a scalar field', () => {
		expect(isReplaceField(field())).toBe(true);
	});
	it('is false for a merge (multi) field', () => {
		expect(isReplaceField(field({ multi: true }))).toBe(false);
	});
});

describe('decidedSource', () => {
	it('defaults to file when undecided (file-first, RD4)', () => {
		expect(decidedSource(field())).toBe('file');
	});
	it('reflects an explicit provider decision', () => {
		expect(decidedSource(field({ decision: { source: 'provider:tmdb', standing: true } }))).toBe(
			'provider:tmdb'
		);
	});
	it('reflects a manual decision', () => {
		expect(decidedSource(field({ decision: { source: 'manual', standing: true } }))).toBe('manual');
	});
});

describe('fileCandidateValue', () => {
	it('returns the file baseline value', () => {
		expect(fileCandidateValue(field())).toBe('Blade Runner');
	});
	it('is empty when the file has no value', () => {
		expect(fileCandidateValue(field({ candidates: [{ source: 'provider:tmdb', value: 'X' }] }))).toBe(
			''
		);
	});
});

describe('providerCandidates', () => {
	it('lists matched providers that supply a value', () => {
		expect(providerCandidates(field()).map((c) => c.source)).toEqual(['provider:tmdb']);
	});
	it('omits a provider with an empty value (no Adopt segment)', () => {
		const f = field({
			candidates: [
				{ source: 'file', value: 'Blade Runner' },
				{ source: 'provider:tmdb', provider: 'tmdb', value: '   ' }
			]
		});
		expect(providerCandidates(f)).toEqual([]);
	});
	it('is empty for a file-only field', () => {
		expect(providerCandidates(field({ candidates: [{ source: 'file', value: 'Only' }] }))).toEqual(
			[]
		);
	});
});

describe('sourceChips', () => {
	it('anchors the file baseline first, tagged file', () => {
		const [first] = sourceChips(field());
		expect(first).toMatchObject({ key: 'file', value: 'Blade Runner', sources: ['file'] });
	});
	it('appends a Custom opener chip last', () => {
		const chips = sourceChips(field());
		expect(chips.at(-1)).toMatchObject({ key: 'custom', value: '', manual: true });
	});
	it('gives a diverging provider its own value chip', () => {
		const chips = sourceChips(field()); // file "Blade Runner" vs tmdb "Blade Runner: Final Cut"
		expect(chips.map((c) => c.key)).toEqual(['file', 'provider:tmdb', 'custom']);
		expect(chips[1]).toMatchObject({ value: 'Blade Runner: Final Cut', sources: ['tmdb'] });
	});
	it('folds a provider that agrees with the file into the file chip (no repeated value)', () => {
		const f = field({
			values: ['Legendary Pictures'],
			candidates: [
				{ source: 'file', value: 'Legendary Pictures' },
				{ source: 'provider:tmdb', provider: 'tmdb', value: 'Legendary Pictures' }
			]
		});
		const chips = sourceChips(f);
		expect(chips.map((c) => c.key)).toEqual(['file', 'custom']);
		expect(chips[0]).toMatchObject({ value: 'Legendary Pictures', sources: ['file', 'tmdb'] });
	});
	it('folds two providers that agree with each other into one chip', () => {
		const f = field({
			candidates: [
				{ source: 'file', value: 'A' },
				{ source: 'provider:tmdb', provider: 'tmdb', value: 'B' },
				{ source: 'provider:imdb', provider: 'imdb', value: 'B' }
			]
		});
		const chips = sourceChips(f);
		expect(chips.map((c) => c.key)).toEqual(['file', 'provider:tmdb', 'custom']);
		expect(chips[1].sources).toEqual(['tmdb', 'imdb']);
	});
	it('carries the frozen literal on the Custom chip when manual is decided', () => {
		const f = field({ decision: { source: 'manual', standing: true, manual_value: 'My Title' } });
		expect(sourceChips(f).at(-1)).toMatchObject({ key: 'custom', value: 'My Title', manual: true });
	});
});

describe('selectedChipKey', () => {
	it('selects the file chip when undecided (file-first)', () => {
		const f = field();
		expect(selectedChipKey(f, sourceChips(f))).toBe('file');
	});
	it('selects the provider chip a provider decision points at', () => {
		const f = field({ decision: { source: 'provider:tmdb', standing: true } });
		expect(selectedChipKey(f, sourceChips(f))).toBe('provider:tmdb');
	});
	it('selects the file chip when the decided provider folded into it', () => {
		const f = field({
			decision: { source: 'provider:tmdb', standing: true },
			candidates: [
				{ source: 'file', value: 'Same' },
				{ source: 'provider:tmdb', provider: 'tmdb', value: 'Same' }
			]
		});
		expect(selectedChipKey(f, sourceChips(f))).toBe('file');
	});
	it('selects the Custom chip for a manual decision', () => {
		const f = field({ decision: { source: 'manual', standing: true, manual_value: 'X' } });
		expect(selectedChipKey(f, sourceChips(f))).toBe('custom');
	});
});

// HOLODEX-471 (ADR-113) — the owner-offered empty row has nothing to choose between, so its
// editor opens on Custom; a row with any source value, or a standing blank pin, does not.
describe('startsOnCustom', () => {
	const offered = field({
		canonical: 'overview',
		values: [],
		candidates: [{ source: 'file', value: '' }],
		decision: { source: 'file', standing: false }
	});
	it('opens on Custom for an undecided field no source supplies', () => {
		expect(startsOnCustom(offered, sourceChips(offered))).toBe(true);
	});
	it('does not when the file has a value', () => {
		const f = field();
		expect(startsOnCustom(f, sourceChips(f))).toBe(false);
	});
	it('does not when only a provider has a value', () => {
		const f = field({
			values: ['From TMDB'],
			candidates: [
				{ source: 'file', value: '' },
				{ source: 'provider:tmdb', provider: 'tmdb', value: 'From TMDB' }
			]
		});
		expect(startsOnCustom(f, sourceChips(f))).toBe(false);
	});
	it('keeps a standing blank pin on its baseline', () => {
		const f = { ...offered, decision: { source: 'file' as const, standing: true } };
		expect(startsOnCustom(f, sourceChips(f))).toBe(false);
	});
});

// HOLODEX-245 — the RD6 implicit-winner chip (empty baseline, provider wins by precedence, no
// standing decision) gets a distinct "pending" treatment in SourceSelect. isPendingSelection is
// presentational-only: it must never fire when a real decision exists or when the baseline
// itself has a value, and it must agree with selectedChipKey on which chip is actually selected.
describe('isPendingSelection', () => {
	it('is true for an undecided field with an empty file baseline and a provider winner (poster_url)', () => {
		const poster = field({
			canonical: 'poster_url',
			display: 'image_url',
			values: ['https://example.test/p.jpg'],
			winning_source: 'tmdb:poster_url',
			candidates: [{ source: 'provider:tmdb', provider: 'tmdb', value: 'https://example.test/p.jpg' }]
		});
		expect(isPendingSelection(poster, sourceChips(poster))).toBe(true);
	});

	it('is false when the file baseline has a value (the ordinary undecided case)', () => {
		const f = field(); // file "Blade Runner" wins by precedence — never pending
		expect(isPendingSelection(f, sourceChips(f))).toBe(false);
	});

	it('is false once a standing decision exists, even with an empty baseline', () => {
		const poster = field({
			canonical: 'poster_url',
			candidates: [{ source: 'provider:tmdb', provider: 'tmdb', value: 'https://example.test/p.jpg' }],
			decision: { source: 'provider:tmdb', standing: true }
		});
		expect(isPendingSelection(poster, sourceChips(poster))).toBe(false);
	});

	it('is false when the empty baseline has no provider candidate either (nothing to select)', () => {
		const empty = field({ candidates: [{ source: 'file', value: '' }] });
		expect(isPendingSelection(empty, sourceChips(empty))).toBe(false);
	});

	it('is true against the REAL API shape — decision always populated, standing:false for an implicit winner', () => {
		// Regression guard (HOLODEX-245): the backend's replaceMarkers() never omits `decision` —
		// an undecided field still reports one, with `standing: false`. A field fixture that
		// merely omits `decision` (as the other cases in this file do) is a simplification the
		// real API never produces; this case pins the actual payload shape so `!field.decision`
		// (which is never true against production data) can't silently regress back in.
		const poster = field({
			canonical: 'poster_url',
			display: 'image_url',
			values: ['https://example.test/p.jpg'],
			winning_source: 'tmdb:poster_url',
			candidates: [{ source: 'provider:tmdb', provider: 'tmdb', value: 'https://example.test/p.jpg' }],
			decision: { source: 'provider:tmdb', standing: false }
		});
		expect(isPendingSelection(poster, sourceChips(poster))).toBe(true);
		expect(selectedChipKey(poster, sourceChips(poster))).toBe('provider:tmdb');
	});

	it('applies to any baselineKey (record, F37) the same way as file', () => {
		const bio: ResolvedField = {
			canonical: 'bio',
			label: 'Bio',
			values: ['An American actress.'],
			candidates: [
				{ source: 'record', value: '' },
				{ source: 'provider:tmdb', provider: 'tmdb', value: 'An American actress.' }
			]
		};
		expect(isPendingSelection(bio, sourceChips(bio, 'record'), 'record')).toBe(true);
	});
});

// F56 — films are the first provider source whose raw namespace ("film:42") differs from its
// display name (the film's own title, e.g. "Scene Test Film"). Regression coverage for a bug
// where sourceChips() put the display name into `sources` (used by resolveSelection to match a
// standing decision's raw source key) instead of a dedicated `labels` array — a standing film
// decision silently fell back to reading as the baseline chip.
describe('film sources — namespace differs from display name (F56)', () => {
	function collectionField(over: Partial<ResolvedField> = {}): ResolvedField {
		return {
			canonical: 'collection',
			label: 'Film',
			values: ['Scene Test Film'],
			candidates: [
				{ source: 'file', value: '' },
				{ source: 'provider:film:42', provider: 'Scene Test Film', value: 'Scene Test Film' }
			],
			...over
		};
	}

	it('a standing film decision resolves to the film chip, not the baseline', () => {
		const f = collectionField({ decision: { source: 'provider:film:42', standing: true } });
		expect(selectedChipKey(f, sourceChips(f))).toBe('provider:film:42');
		expect(isPendingSelection(f, sourceChips(f))).toBe(false);
	});

	it('an undecided film candidate still selects the film chip as a pending RD6 winner', () => {
		const f = collectionField();
		expect(selectedChipKey(f, sourceChips(f))).toBe('provider:film:42');
		expect(isPendingSelection(f, sourceChips(f))).toBe(true);
	});

	it('the chip carries the raw namespace (for matching) separately from the friendly label (for display)', () => {
		const chips = sourceChips(collectionField());
		const filmChip = chips.find((c) => c.key === 'provider:film:42');
		expect(filmChip).toMatchObject({ sources: ['film:42'], labels: ['Scene Test Film'] });
	});
});

// F37 — the entity-generic baseline (RD4): baselineKey='record' must anchor/fold/select
// exactly like the 'file' default. Person fields carry `record` candidates and decisions.
describe("baselineKey='record' (F37 person fields)", () => {
	// A person bio: empty record baseline + one provider value (the common enrichment-only case).
	function personField(over: Partial<ResolvedField> = {}): ResolvedField {
		return {
			canonical: 'bio',
			label: 'Bio',
			values: ['An American actress.'],
			candidates: [
				{ source: 'record', value: '' },
				{ source: 'provider:tmdb', provider: 'tmdb', value: 'An American actress.' }
			],
			...over
		};
	}
	// The name field: the record baseline is the live people.name.
	function nameField(over: Partial<ResolvedField> = {}): ResolvedField {
		return personField({
			canonical: 'name',
			label: 'Name',
			values: ['Jennifer Lawrence'],
			candidates: [
				{ source: 'record', value: 'Jennifer Lawrence' },
				{ source: 'provider:tmdb', provider: 'tmdb', value: 'Jennifer Shrader Lawrence' }
			],
			...over
		});
	}

	it('baselineCandidateValue reads the record candidate', () => {
		expect(baselineCandidateValue(nameField(), 'record')).toBe('Jennifer Lawrence');
		expect(baselineCandidateValue(personField(), 'record')).toBe('');
	});

	it('decidedSource defaults to record when undecided', () => {
		expect(decidedSource(personField(), 'record')).toBe('record');
	});

	it('anchors the record baseline first, tagged record — even when empty (RD3)', () => {
		const [first] = sourceChips(personField(), 'record');
		expect(first).toMatchObject({
			key: 'record',
			value: '',
			sources: ['record'],
			decisionSource: 'record'
		});
	});

	it('gives a diverging provider its own chip and appends Custom last', () => {
		const chips = sourceChips(nameField(), 'record');
		expect(chips.map((c) => c.key)).toEqual(['record', 'provider:tmdb', 'custom']);
		expect(chips[1]).toMatchObject({ value: 'Jennifer Shrader Lawrence', sources: ['tmdb'] });
	});

	it('folds a provider that agrees with the record into the record chip (·record + tmdb)', () => {
		const f = nameField({
			candidates: [
				{ source: 'record', value: 'Jennifer Lawrence' },
				{ source: 'provider:tmdb', provider: 'tmdb', value: 'Jennifer Lawrence' }
			]
		});
		const chips = sourceChips(f, 'record');
		expect(chips.map((c) => c.key)).toEqual(['record', 'custom']);
		expect(chips[0]).toMatchObject({ value: 'Jennifer Lawrence', sources: ['record', 'tmdb'] });
	});

	it('an empty record baseline never folds providers into it', () => {
		const chips = sourceChips(personField(), 'record');
		expect(chips.map((c) => c.key)).toEqual(['record', 'provider:tmdb', 'custom']);
	});

	it('undecided + record has a value ⇒ record chip selected (record-first)', () => {
		const f = nameField();
		expect(selectedChipKey(f, sourceChips(f, 'record'), 'record')).toBe('record');
	});

	it('undecided + empty record ⇒ provider chip selected (RD6 — the raw-enrichment display)', () => {
		const f = personField();
		expect(selectedChipKey(f, sourceChips(f, 'record'), 'record')).toBe('provider:tmdb');
	});

	it('a standing record decision (blank-pin, RD3) selects the — record chip', () => {
		const f = personField({ decision: { source: 'record', standing: true } });
		expect(selectedChipKey(f, sourceChips(f, 'record'), 'record')).toBe('record');
	});

	it('a provider decision selects the provider chip; folded ⇒ the record chip', () => {
		const decided = personField({ decision: { source: 'provider:tmdb', standing: true } });
		expect(selectedChipKey(decided, sourceChips(decided, 'record'), 'record')).toBe(
			'provider:tmdb'
		);
		const folded = nameField({
			decision: { source: 'provider:tmdb', standing: true },
			candidates: [
				{ source: 'record', value: 'Same' },
				{ source: 'provider:tmdb', provider: 'tmdb', value: 'Same' }
			]
		});
		expect(selectedChipKey(folded, sourceChips(folded, 'record'), 'record')).toBe('record');
	});

	it('a manual decision selects the Custom chip carrying the frozen literal', () => {
		const f = personField({ decision: { source: 'manual', standing: true, manual_value: 'Mine' } });
		const chips = sourceChips(f, 'record');
		expect(chips.at(-1)).toMatchObject({ key: 'custom', value: 'Mine', manual: true });
		expect(selectedChipKey(f, chips, 'record')).toBe('custom');
	});

	it('an unmatched provider decision falls back to the record chip', () => {
		const f = personField({ decision: { source: 'provider:gone', standing: true } });
		expect(selectedChipKey(f, sourceChips(f, 'record'), 'record')).toBe('record');
	});

	it('person fields never read out of sync (in_sync is absent by contract)', () => {
		expect(outOfSync(personField())).toBe(false);
		expect(outOfSyncCount([personField(), nameField()])).toBe(0);
	});
});

// Default-key regression guard: the file spelling stays byte-compatible with F36.
describe('baselineKey default (media page unchanged)', () => {
	it('baselineCandidateValue defaults to the file baseline (fileCandidateValue parity)', () => {
		const f: ResolvedField = {
			canonical: 'title',
			label: 'Title',
			values: ['Blade Runner'],
			candidates: [
				{ source: 'file', value: 'Blade Runner' },
				{ source: 'provider:tmdb', provider: 'tmdb', value: 'Blade Runner: Final Cut' }
			]
		};
		expect(baselineCandidateValue(f)).toBe(fileCandidateValue(f));
		expect(baselineCandidateValue(f)).toBe('Blade Runner');
	});
});

describe('matchesFile', () => {
	const agreeing = (over: Partial<ResolvedField> = {}) =>
		field({
			winning_source: 'file:Title',
			candidates: [
				{ source: 'file', value: 'Blade Runner' },
				{ source: 'provider:tmdb', provider: 'tmdb', value: 'Blade Runner ' }
			],
			...over
		});
	it('is true for an undecided file value every source agrees with', () => {
		expect(matchesFile(agreeing())).toBe(true);
		expect(matchesFile(agreeing({ decision: { source: 'file', standing: false } }))).toBe(true);
	});
	it('ignores a provider candidate with no value', () => {
		expect(
			matchesFile(agreeing({ candidates: [{ source: 'provider:tmdb', provider: 'tmdb', value: '' }] }))
		).toBe(true);
	});
	it('is false when a provider offers a different value', () => {
		expect(matchesFile(field({ winning_source: 'file:Title' }))).toBe(false);
	});
	it('is false for a standing decision, a provider winner, an empty value or a merge field', () => {
		expect(matchesFile(agreeing({ decision: { source: 'file', standing: true } }))).toBe(false);
		expect(matchesFile(agreeing({ winning_source: 'tmdb:title' }))).toBe(false);
		expect(matchesFile(agreeing({ values: [' '] }))).toBe(false);
		expect(matchesFile(agreeing({ multi: true }))).toBe(false);
	});
});

describe('outOfSync / outOfSyncCount', () => {
	it('an undecided field is in sync (no warn signal)', () => {
		expect(outOfSync(field())).toBe(false);
	});
	it('a field is out of sync when in_sync is explicitly false', () => {
		expect(outOfSync(field({ in_sync: false }))).toBe(true);
	});
	it('in_sync true reads in sync', () => {
		expect(outOfSync(field({ in_sync: true }))).toBe(false);
	});
	it('a decided video field with an unreadable baseline reads unknown, not out of sync (ADR-093)', () => {
		// HOLODEX-335: the backend omits in_sync when the field's mapping declares no file
		// source, because nothing reads the written tag back. Unknown must not light the warn
		// signal or inflate the header count — that is what kept the pill lit forever.
		const unknown = field({
			canonical: 'release_date',
			decision: { source: 'provider:tmdb', standing: true },
			write_target: 'Year'
		});
		expect(unknown.in_sync).toBeUndefined();
		expect(outOfSync(unknown)).toBe(false);
		expect(outOfSyncCount([unknown])).toBe(0);
	});
	it('counts only out-of-sync replace fields (merge fields excluded, RD1)', () => {
		const fields = [
			field({ canonical: 'title', in_sync: false, write_target: 'Title', decision: { source: 'provider:tmdb', standing: true } }),
			field({ canonical: 'studio', in_sync: true, write_target: 'Publisher' }),
			field({ canonical: 'director', in_sync: false, write_target: 'Artist', decision: { source: 'provider:tmdb', standing: true } }),
			field({ canonical: 'year' }), // undecided ⇒ undefined ⇒ not counted
			field({ canonical: 'genres', multi: true, in_sync: false }) // merge ⇒ not counted
		];
		expect(outOfSyncCount(fields)).toBe(2);
	});
});

// HOLODEX-213: the header count and the writeback dialog's initial checked state must be the
// same predicate, so the dialog can never open pre-checking more than the header reported.
describe('needsWriteback', () => {
	it('is true for an out-of-sync replace field (an explicit decision the file lags)', () => {
		expect(
			needsWriteback(
				field({ decision: { source: 'provider:tmdb', standing: true }, in_sync: false, write_target: 'Title' })
			)
		).toBe(true);
	});

	it('is false for an out-of-sync field with no file-tag mapping for the container (HOLODEX-216)', () => {
		// A decided value the file lags, but the container has no destination tag for it — writing
		// would only silently drop it, so this must never auto-check into the batch.
		expect(
			needsWriteback(field({ decision: { source: 'manual', standing: true }, in_sync: false }))
		).toBe(false);
	});

	it('is false for a provider value winning by mapping precedence (undecided ⇒ in sync)', () => {
		// The regression: winning_source is a provider, but nothing was decided — the old
		// dialog seeded `checked` from winning_source alone and pre-checked this row.
		expect(needsWriteback(field({ winning_source: 'tmdb:title' }))).toBe(false);
	});

	it('is false for a provider-won field with no file candidate at all (poster_url)', () => {
		// poster_url has no file value to compare against, so the old `!alreadyMatches` guard
		// never fired and it arrived checked — arming a download + cover-art embed on submit.
		const poster = field({
			canonical: 'poster_url',
			display: 'image_url',
			values: ['https://example.test/p.jpg'],
			winning_source: 'tmdb:poster_url',
			candidates: [{ source: 'provider:tmdb', provider: 'tmdb', value: 'https://example.test/p.jpg' }]
		});
		expect(needsWriteback(poster)).toBe(false);
	});

	it('is false for a decided poster with no image to write (HOLODEX-730)', () => {
		const kept = { canonical: 'poster_url', display: 'image_url' as const, decision: { source: 'file' as const, standing: true }, in_sync: false, write_target: 'cover.jpg' };
		expect(needsWriteback(field({ ...kept, values: [] }))).toBe(false);
		expect(needsWriteback(field({ ...kept, decision: { source: 'local:frame', standing: true }, values: ['local:frame#aa'] }))).toBe(true);
	});

	it('is false for a merge field even when the backend marks it out of sync (RD1)', () => {
		expect(needsWriteback(field({ multi: true, in_sync: false }))).toBe(false);
	});

	it('agrees with outOfSyncCount field-for-field (the two surfaces cannot disagree)', () => {
		const fields = [
			field({ canonical: 'title', in_sync: false, write_target: 'Title', decision: { source: 'provider:tmdb', standing: true } }),
			field({ canonical: 'overview', winning_source: 'tmdb:overview' }),
			field({ canonical: 'poster_url', winning_source: 'tmdb:poster_url' }),
			field({ canonical: 'director', in_sync: false, write_target: 'Artist', decision: { source: 'provider:tmdb', standing: true } }),
			field({ canonical: 'genres', multi: true, in_sync: false })
		];
		expect(fields.filter(needsWriteback).length).toBe(outOfSyncCount(fields));
		expect(outOfSyncCount(fields)).toBe(2);
	});
	// HOLODEX-675 (F91 P0-9): a Film's default value can read out of sync with no pick behind it.
	// That's a decision to make, not a value to write, so the button doesn't count it.
	it('skips a default winner the owner never picked, even when it differs from the file', () => {
		const filmDefault = field({
			canonical: 'title',
			in_sync: false,
			write_target: 'Title',
			decision: { source: 'provider:film:1', standing: false }
		});
		expect(needsWriteback(filmDefault)).toBe(false);
		expect(outOfSyncCount([filmDefault])).toBe(0);
	});
});

describe('isWritable', () => {
	it('is true when the backend stamped a destination tag', () => {
		expect(isWritable(field({ write_target: 'Title' }))).toBe(true);
	});
	it('is false when write_target is absent (no mapping for the container)', () => {
		expect(isWritable(field())).toBe(false);
	});
	it('is false for an empty write_target', () => {
		expect(isWritable(field({ write_target: '' }))).toBe(false);
	});
});

// F36 P1-6 (testing-strategy §34.3): same-ish candidates fold into one choice.
describe('sourceChips folding (P1-6)', () => {
	const cands = (file: string, ...providers: [string, string][]) =>
		field({
			candidates: [
				{ source: 'file', value: file },
				...providers.map(([p, v]) => ({ source: `provider:${p}` as const, provider: p, value: v }))
			]
		});
	const shape = (f: ResolvedField) =>
		sourceChips(f)
			.filter((c) => c.key !== 'custom')
			.map((c) => ({ value: c.value, labels: c.labels, decisionSource: c.decisionSource }));

	it('folds a case-only difference into the baseline chip', () => {
		expect(shape(cands('The Long Night', ['provider-1', 'the long night']))).toEqual([
			{ value: 'The Long Night', labels: ['file', 'provider-1'], decisionSource: 'file' }
		]);
	});
	it('folds doubled, leading and trailing whitespace', () => {
		expect(shape(cands('A quiet  drama', ['provider-1', ' A quiet drama ']))).toHaveLength(1);
	});
	it.each([
		['a trailing full stop', 'The Long Night', 'The Long Night.'],
		['a curly apostrophe', "The Long Night's End", 'The Long Night’s End'],
		['an en dash', 'The Long-Night', 'The Long–Night']
	])('folds %s', (_, file, provider) => {
		expect(shape(cands(file, ['provider-1', provider]))).toHaveLength(1);
	});
	it('folds "&", "+" and a hyphen against nothing or a space', () => {
		expect(foldKey('Rock & Roll')).toBe(foldKey('Rock Roll'));
		expect(foldKey('Rock + Roll')).toBe(foldKey('Rock Roll'));
		expect(foldKey('Part-1')).toBe(foldKey('Part 1'));
	});
	it('folds providers that match each other under the first one, not the baseline', () => {
		expect(shape(cands('Ana Kessler', ['provider-1', "Mara O'Voss"], ['provider-2', 'Mara O’Voss']))).toEqual([
			{ value: 'Ana Kessler', labels: ['file'], decisionSource: 'file' },
			{ value: "Mara O'Voss", labels: ['provider-1', 'provider-2'], decisionSource: 'provider:provider-1' }
		]);
	});
	it('keeps a one-word or one-digit difference as its own choice', () => {
		expect(shape(cands('A quiet drama of loss', ['provider-1', 'A quiet drama of love']))).toHaveLength(2);
		expect(shape(cands('Part 1', ['provider-1', 'Part 2']))).toHaveLength(2);
	});
	it('never folds a provider into an empty baseline', () => {
		expect(shape(cands('', ['provider-1', 'The Long Night']))).toHaveLength(2);
		expect(shape(cands('—', ['provider-1', '...']))).toHaveLength(2);
	});
	it('still folds an all-punctuation value with its exact twin', () => {
		expect(shape(cands('—', ['provider-1', '—']))).toHaveLength(1);
	});
	it('still selects the decided chip when its provider folded into the baseline', () => {
		const f = cands('The Long Night', ['provider-1', 'the long night.']);
		f.decision = { source: 'provider:provider-1', standing: true };
		expect(selectedChipKey(f, sourceChips(f))).toBe('file');
		expect(sourceChips(f).at(-1)?.key).toBe('custom');
	});
});

// testing-strategy §45 W6 (HOLODEX-675, F91 P0-9): the page button says write, never change.
describe('writeButtonLabel', () => {
	it('counts the picked values the file lacks, and drops the count at zero', () => {
		expect(writeButtonLabel(2)).toBe('Write 2 to file');
		expect(writeButtonLabel(1)).toBe('Write 1 to file');
		expect(writeButtonLabel(0)).toBe('Write to file');
		for (const n of [0, 1, 2]) expect(writeButtonLabel(n)).not.toMatch(/change/i);
	});
});

// HOLODEX-706: an attribute the owner added as a source is a choice of its own beside the value
// the same provider supplies under the field's own name.
describe('an attribute added as a source', () => {
	const own = { source: 'provider:provider-1', provider: 'provider-1', value: 'June is an actor.' };
	const story = { source: 'provider:provider-1#story', provider: 'provider-1', attached_key: 'story', value: 'June grew up.' };
	const bio = (picked: string, ...candidates: object[]) =>
		({
			canonical: 'bio',
			label: 'Bio',
			values: ['x'],
			candidates: [{ source: 'record', value: '' }, ...candidates],
			decision: { source: picked, standing: true }
		}) as unknown as ResolvedField;

	it('gets its own chip, named by provider and attribute', () => {
		const chips = sourceChips(bio(own.source, own, story), 'record');
		expect(chips.map((c) => c.labels.join(' + '))).toEqual(['record', 'provider-1', 'provider-1 · story', 'manual']);
		expect(chips.map((c) => c.attached)).toEqual([undefined, undefined, [{ provider: 'provider-1', key: 'story' }], undefined]);
		expect(providerOf(story.source)).toBe('provider-1');
	});
	it('selects the one that was picked', () => {
		for (const c of [own, story]) {
			const f = bio(c.source, own, story);
			expect(selectedChipKey(f, sourceChips(f, 'record'), 'record')).toBe(c.source);
		}
	});
	it('stays restorable and selected when its text folds into another chip', () => {
		const same = { ...story, value: own.value };
		const f = bio(same.source, own, same);
		const chips = sourceChips(f, 'record');
		expect(chips).toHaveLength(3);
		expect(chips[1].attached).toEqual([{ provider: 'provider-1', key: 'story' }]);
		expect(selectedChipKey(f, chips, 'record')).toBe(own.source);
	});
});
