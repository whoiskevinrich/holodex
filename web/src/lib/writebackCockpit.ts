// HOLODEX-400 — pure view-model helpers for the writeback dialog's cockpit rows
// (docs/design/writeback-cockpit-handoff.md). The dialog stages a per-row source pick
// (the same SourceChip model SourceBadge/SourceEditModal use) and only commits on Write;
// these helpers decide, from that staged pick alone, what class a row is, what value it
// would write, and whether the write must be preceded by a decision. No I/O, no Svelte —
// unit-tested in writebackCockpit.test.ts.
import { PERSON_SOURCE } from '#lib/tagSource.ts';
import {
	fileCandidateValue,
	isCleared,
	isLocalSource,
	isCastSetRow,
	isReplaceField,
	isSetRow,
	isWritable,
	providerOf,
	resolveSelection,
	sourceNamespace,
	sourceChips,
	type SourceChip
} from './f36';
import type { ResolvedField, ResolvedValue, WritebackRequest } from './types';

// StagedPick is a row's local, uncommitted selection: the chip key plus the Custom literal
// (only meaningful when key === 'custom').
export interface StagedPick {
	key: string | null;
	custom: string;
}

// The dialog's three groups (HOLODEX-675, docs/design/decide-vs-write-handoff.md): To write
// (a picked value the file lags, or an out-of-step set row), To decide (exactly the fields the
// video's list count includes, from the server's `to_decide` mark), and Other values on offer.
export type DialogGroup = 'write' | 'decide' | 'other';

// dialogGroup places a row. `writesOnOpen` is the dialog's lead-row test, taken on the row's
// open-time value, so a pick never moves a row between groups.
export function dialogGroup(field: ResolvedField, writesOnOpen: boolean): DialogGroup {
	if (writesOnOpen) return 'write';
	return field.to_decide ? 'decide' : 'other';
}

// isCockpitRow is true for the rows that get a chooser: every replace field — text (chip
// row / stacked rows) and image_url (image tiles, HOLODEX-403 / ADR-101 D3). Merge rows
// never carry a decision (RD1) and get no chooser; the set rows among them still write
// (isSetRow: tags HOLODEX-401, cast HOLODEX-650 — each set is curated on the page, not here).
export function isCockpitRow(field: ResolvedField): boolean {
	return isReplaceField(field);
}

// The Remove choice (HOLODEX-659, docs/design/part-edition-edit-remove-handoff.md §2; keyed
// `none` and named offersNone for history — it was labelled None): a chip that removes the
// field — staged, it decides an explicit clear (ADR-120) and writes a tag delete. Offered on
// edition, part and collection (HOLODEX-660, §2a) only; studio's remove is its picker's Linked
// now × (studio-clear.md R4), and no other field can be cleared.
export const NONE_KEY = 'none';
const NONE_FIELDS = new Set(['edition', 'part', 'collection']);

// filmSupplied: the field's value comes from the video's film — its sole film deciding by
// default, or the owner's film pick. Collection offers no Remove then: the film decides, and
// detaching it is how to remove the value (§2a).
function filmSupplied(field: ResolvedField): boolean {
	return field.decision?.source.startsWith('provider:film:') ?? false;
}

export function offersNone(field: ResolvedField): boolean {
	return isCockpitRow(field) && NONE_FIELDS.has(field.canonical) && !filmSupplied(field);
}

// cockpitChips: sourceChips plus, on a None row, the Remove chip last — after every value chip,
// Custom or a saved manual value included, so it never splits the candidates (handoff §2).
export function cockpitChips(field: ResolvedField): SourceChip[] {
	const chips = sourceChips(field);
	if (!offersNone(field)) return chips;
	const none: SourceChip = { key: NONE_KEY, value: '', sources: [NONE_KEY], labels: ['Remove'], decisionSource: 'manual' };
	return [...chips, none];
}

// cockpitSelection: resolveSelection, except a None row whose standing decision is a clear
// selects Remove (not a blank Custom).
export function cockpitSelection(field: ResolvedField, chips: SourceChip[]): { key: string; pending: boolean } {
	if (offersNone(field) && isCleared(field.decision)) return { key: NONE_KEY, pending: false };
	return resolveSelection(field, chips);
}

// The fields that open already picked when the file has no value (HOLODEX-693, F36 P1-7). The
// poster has its own rule, onlyAutomaticPoster.
const PICKED_WHEN_MISSING = new Set(['release_date', 'overview', 'studio']);

// onlyAutomaticPoster: the Poster row's own pick (HOLODEX-730, F85 P0-7). The automatic image opens
// picked when it is the only image there is: no cover art in the file, no frame or upload, and no
// provider's poster. The server marks it no_pick when the owner's saved choices couldn't be read.
function onlyAutomaticPoster(field: ResolvedField, chips: SourceChip[]): ReturnType<typeof pickedForOwner> {
	if (!isWritable(field) || field.decision?.standing) return null;
	const images = (field.candidates ?? []).filter((c) => c.value.trim() !== '' || c.image_url);
	if (images.length !== 1 || images[0].source !== 'local:automatic' || images[0].no_pick) return null;
	return { key: images[0].source, source: images[0].source, chips };
}

// pickedForOwner: the chip an undecided row opens already picked on, and the provider it comes
// from, or null when the row waits for a click. The file must be KNOWN to be empty (a read-back
// gap isn't) and every provider and Film value must agree, as sourceChips folds them. A filename
// guess neither gets picked nor counts as disagreeing; a Film value alone is never picked, nor
// is a value the owner removed. `chips` comes back with the picked chip naming that provider, in
// its spelling, so a guess that offers the same value never becomes the decision or gets written.
export function pickedForOwner(
	field: ResolvedField,
	chips: SourceChip[]
): { key: string; source: string; chips: SourceChip[] } | null {
	if (isImageRow(field)) return onlyAutomaticPoster(field, chips);
	if (!PICKED_WHEN_MISSING.has(field.canonical) || !isCockpitRow(field) || !isWritable(field)) return null;
	if (field.decision?.standing || field.readback_gap || isUnverifiable(field)) return null;
	if (!field.candidates || fileCandidateValue(field).trim() !== '') return null;
	const offers = chips.filter((c) => providerOf(c.key) && c.sources.some((s) => s !== 'filename'));
	if (offers.length !== 1) return null;
	const [chip] = offers;
	const source = chip.sources.find((s) => s !== 'filename' && !s.startsWith('film:'));
	if (!source) return null;
	if (field.candidates.some((c) => c.no_pick && chip.sources.includes(sourceNamespace(c.source)))) return null;
	const key = `provider:${source}` as const;
	const value = field.candidates.find((c) => c.source === key)?.value ?? chip.value;
	return { key, source, chips: chips.map((c) => (c === chip ? { ...c, key, value, decisionSource: key } : c)) };
}

// isImageRow: the cockpit row whose chooser is image tiles.
export function isImageRow(field: ResolvedField): boolean {
	return isCockpitRow(field) && field.display === 'image_url';
}

// chipFits: whether a CurationChip shows this chip's value whole in a chooser `columnPx` wide.
// Two limits clip it. The value span is `max-w-[14rem] truncate` at text-xs (12px), so the
// value must fit 224px. And the button is `max-w-full` with a shrink-0 `·source` suffix at
// 0.65rem (10.4px), so in a narrow column (a phone) the value gets what the suffix and
// CHIP_CHROME_PX leave (HOLODEX-584). A character cap can't judge this in a proportional font:
// Archivo fits ~37 title-case characters in 224px but only 20 W's, 18 CJK glyphs and 15 Œ's
// (HOLODEX-483). Text is measured on a canvas in the --font-ui face. With no canvas (unit
// tests, SSR) or before the font has loaded, every glyph counts as WIDEST_GLYPH_EM (Œ), which
// never under-measures.
export const CHIP_VALUE_MAX_PX = 224;
// px-2 (16) + border (2) + dot (8) + two gap-1.5 (12).
export const CHIP_CHROME_PX = 38;
export const WIDEST_GLYPH_EM = 1.23;
let chipCanvas: CanvasRenderingContext2D | null | undefined;
let uiFamily = 'sans-serif';

function textPx(text: string, sizePx: number): number {
	if (chipCanvas === undefined) {
		chipCanvas = typeof document === 'undefined' ? null : document.createElement('canvas').getContext('2d');
		if (chipCanvas) uiFamily = getComputedStyle(document.documentElement).getPropertyValue('--font-ui').trim() || uiFamily;
	}
	const font = `400 ${sizePx}px ${uiFamily}`;
	if (!chipCanvas || !document.fonts.check(font)) return text.length * sizePx * WIDEST_GLYPH_EM;
	chipCanvas.font = font;
	return chipCanvas.measureText(text).width;
}

export function chipFits(chip: SourceChip, columnPx = Infinity): boolean {
	const value = textPx(chip.value.trim(), 12);
	if (value > CHIP_VALUE_MAX_PX) return false;
	const source = chip.manual ? 'manual' : chip.labels.join(' + ');
	return value + textPx(`·${source}`, 10.4) + CHIP_CHROME_PX <= columnPx;
}

// stacksCandidates: the writeback dialog renders this cockpit row as stacked full-width radio
// rows (SourceRadioList) instead of a chip row. Always for `long_text`; otherwise whenever any
// candidate is long enough for a chip to truncate it (HOLODEX-434) — a clipped value cannot be
// compared against its neighbours, and comparing them is the whole point of the row. The Custom
// chip counts too: its value is the STANDING manual literal (sourceChips), which the chip row
// renders as a value chip with the same clip; a literal typed in the dialog lives in the staged
// pick, not in chips, so the layout never flips under the owner mid-edit. Image rows never
// stack (tiles). `fits` is the measurement: the dialog passes chipFits against its chooser
// column, tests a stub.
export function stacksCandidates(field: ResolvedField, chips: SourceChip[], fits: (chip: SourceChip) => boolean = (c) => chipFits(c)): boolean {
	if (!isCockpitRow(field) || isImageRow(field)) return false;
	if (field.display === 'long_text') return true;
	return chips.some((c) => !fits(c));
}

// stagedValue is the value the staged pick would write — the chip's value, or the trimmed
// Custom literal. An unknown/null key writes nothing.
export function stagedValue(chips: SourceChip[], staged: StagedPick): string {
	if (staged.key === 'custom') return staged.custom.trim();
	return (chips.find((c) => c.key === staged.key)?.value ?? '').trim();
}

// RowClass is the handoff's §1 table. `unverifiable` (in_sync unknown) is orthogonal — see
// isUnverifiable — because such a row is still one of these three.
export type RowClass = 'write' | 'matches' | 'unwritable';

// rowClass classifies a row from its LIVE value: unwritable when the container has no tag for
// the field (HOLODEX-216); `matches` when the value equals the file's own tag value (nothing
// to write); otherwise `write`. A field with no candidates at all (person-style payload)
// can never read as matching — there is no file value to match.
export function rowClass(field: ResolvedField, value: string): RowClass {
	if (!isWritable(field)) return 'unwritable';
	// The tag set row has no per-value candidates; the server's set comparison is the verdict,
	// and an unknown one (file tags never recorded) writes, like any unverifiable decision.
	if (isSetRow(field)) return field.in_sync === true ? 'matches' : 'write';
	if (field.candidates !== undefined && value.trim() === fileCandidateValue(field).trim()) {
		return 'matches';
	}
	// The backend's own sync verdict stands in for the file value when the staged pick is
	// still the resolved winner: for an image row the file candidate carries at most a token for
	// the file's own cover art (`file#<sha256>`, F85, matched above), never the URL of an image
	// Holodex wrote, so only the write ledger can say the file has that one (ADR-101) —
	// and that verdict must hold even when the allowlist degraded the row's display to text,
	// so it is keyed on `in_sync`, not on isImageRow. Only a STANDING decision is witnessed:
	// the resolver reports `in_sync: true` for every undecided field by construction (nothing
	// decided, nothing to lag), which says nothing about the file — an undecided provider
	// poster that reads as "matches" here would save a decision and never write
	// (HOLODEX-433). For a decided text row the clause is redundant (in_sync true already
	// means decided == file candidate). Re-pointing differs again.
	if (
		field.decision?.standing === true &&
		field.in_sync === true &&
		value.trim() === (field.values[0] ?? '').trim()
	) {
		return 'matches';
	}
	return 'write';
}

// isUnverifiable: the field is writable but nothing can witness its sync state — no file
// read-back source for a text field (ADR-093), no ledger row yet for an image field
// (ADR-101) — so `in_sync` is absent. The row still gets its chooser; the baseline chip/tile
// says "not read back" instead of claiming the file is empty.
export function isUnverifiable(field: ResolvedField): boolean {
	return isCockpitRow(field) && isWritable(field) && field.in_sync === undefined;
}

// readbackHint: the dialog's muted setup line for a read-back gap (ADR-119 D4) — shown
// only on a decided row whose sync is still unknown, i.e. a gap Holodex has never
// written. Once written, the ledger witnesses it and the hint goes away. Returns the
// hint's text parts, or null for no hint. An undecided row is in sync by construction
// (the resolver's contract), so it never qualifies.
export function readbackHint(field: ResolvedField): { tag: string; keys: string[] } | null {
	const gap = field.readback_gap;
	if (!gap || gap.add_one_of.length === 0) return null;
	if (!field.decision?.standing || !isUnverifiable(field)) return null;
	return { tag: gap.write_tag, keys: gap.add_one_of };
}

// needsDecision: does this row have a choice to save with the write? True when
// no standing decision exists (the pick is the commit — HOLODEX-219/273), or when the staged
// pick differs from the committed selection (a different chip, or a different Custom literal).
// An untouched, already-decided row sends none.
export function needsDecision(field: ResolvedField, chips: SourceChip[], staged: StagedPick): boolean {
	if (!isCockpitRow(field) || staged.key === null) return false;
	if (staged.key === NONE_KEY) return !isCleared(field.decision);
	if (!field.decision?.standing) return true;
	const current = resolveSelection(field, chips).key;
	if (staged.key !== current) return true;
	// A local poster decision whose image is gone reads as ·file (F85); picking ·file then
	// replaces that stale choice rather than leaving it standing.
	if (isLocalSource(field.decision.source) && !chips.some((c) => c.key === field.decision?.source)) return true;
	if (staged.key === 'custom') {
		return staged.custom.trim() !== (field.decision.manual_value ?? '').trim();
	}
	return false;
}

// The golden record (owner's term, 2026-09-19) is Holodex's own source of truth for the
// entity — baseline + enrichment shadow + decisions, resolved. Only the MAPPED subset of it
// reaches the file: a field with a `write_target` for this container. The dialog therefore
// has two destinations per row — the file (willWrite) and the system alone
// (savesDecisionOnly) — and its status names which one Write will touch.

// willWrite is the single gate behind the dialog's footer count and its write set. A row is
// written when it is writable, differs from the file, carries a value, AND is decided — either
// standing before the dialog opened, or `touched` (the owner picked a chip in this dialog;
// picking IS the confirm). An undecided row the owner never touched is never written and never
// decided, so opening the dialog and pressing Write can only ever sync decisions the owner
// actually made. A merge row has no decision model at all (RD1) and is never written from the
// dialog — except the tag set row, whose applied set is its standing decision (HOLODEX-401).
// The one pick the owner doesn't make is pickedForOwner's: the dialog seeds that row as touched.
// There is no checkbox anywhere: deciding is the check action.
export function willWrite(
	field: ResolvedField,
	value: string,
	opts: { staged: StagedPick; touched: boolean }
): boolean {
	// The tag set row (HOLODEX-401): the applied set is the standing decision, so it writes
	// whenever the file lags or is unread — no pick, no checkbox; Cancel is the opt-out.
	if (isSetRow(field)) return rowClass(field, value) === 'write';
	// Nothing chosen (a Custom draft the owner backed out of leaves the row touched).
	if (!isCockpitRow(field) || opts.staged.key === null) return false;
	if (rowClass(field, value) !== 'write') return false;
	if (isBlankCustom(opts.staged) && !writesClear(field, opts.staged)) return false;
	return !!field.decision?.standing || opts.touched;
}

// isBlankCustom: a Custom pick with nothing typed — "nothing chosen yet", never a value.
export function isBlankCustom(staged: StagedPick): boolean {
	return staged.key === 'custom' && staged.custom.trim() === '';
}

// writesClear: the row writes an owner-cleared field (ADR-120 D4) — its standing decision is
// cleared and the staged pick is still that decision (the blank Custom it seeds to). Unlike a
// blank Custom the owner merely opened, this blank IS the decided value, so it writes, as a
// tag delete ({field, clear: true}), never as values: []. A staged None (HOLODEX-659) writes
// one too — submit() stores the clear first, so the server finds it standing.
export function writesClear(field: ResolvedField, staged: StagedPick): boolean {
	if (staged.key === NONE_KEY) return offersNone(field);
	return isCleared(field.decision) && isBlankCustom(staged);
}

// writeEntry is the one writeback entry a written row sends: a cleared row is a tag delete
// ({field, clear: true} — never values: [], which the server refuses); the tag set row sends
// its applied set (the server recomputes it anyway, ADR-075 RD9); any other cockpit row sends
// exactly its staged value — a replace field is one value.
export function writeEntry(
	field: ResolvedField,
	value: string,
	staged: StagedPick
): WritebackRequest['fields'][number] {
	if (writesClear(field, staged)) return { field: field.canonical, clear: true };
	return {
		field: field.canonical,
		values: isSetRow(field) ? field.values : [value].filter((v) => v.length > 0),
		source: writtenSource(field, staged.key)
	};
}

// writtenSource names the picked source for the write history, as "<namespace>:<key>". The
// winner's own string is kept while it is the source picked, since only it knows the source key —
// and while the standing decision is, whose chip may be keyed by another provider sharing its value.
function writtenSource(field: ResolvedField, key: string | null): string {
	const winner = field.winning_source ?? '';
	if (!key || !isCockpitRow(field)) return winner;
	if (field.decision?.standing && cockpitSelection(field, cockpitChips(field)).key === key) return winner;
	const [ns, attached] = key === 'custom' ? ['manual'] : (sourceNamespace(key) || key).split('#');
	if (attached) return `${ns}:${attached}`;
	return winner.startsWith(`${ns}:`) ? winner : `${ns}:${field.canonical}`;
}

// savesDecisionOnly: Write will record this row's pick in Holodex but write nothing to the
// file — the row is touched and its pick differs from the standing decision (needsDecision),
// yet it cannot or need not reach the file: no file tag for this container (unmapped), or the
// pick IS the file's own value (a re-point to the baseline). Deciding an unmapped field here is
// the point of the cockpit — the decision is part of the golden record whether or not the file
// can carry it. An untouched row never saves anything.
export function savesDecisionOnly(
	field: ResolvedField,
	chips: SourceChip[],
	value: string,
	opts: { staged: StagedPick; touched: boolean }
): boolean {
	if (!isCockpitRow(field) || !opts.touched || isBlankCustom(opts.staged)) return false;
	if (willWrite(field, value, opts)) return false;
	return needsDecision(field, chips, opts.staged);
}

// RowStatus is what Write will do to a row, said in words at the end of its header line
// (HOLODEX-699, docs/design/writeback-one-pick-handoff.md §A). null: nothing to choose and
// nothing to write, so the row's own sentence explains it.
export type RowStatus = 'write' | 'undecided' | 'keep' | 'on-file' | 'holodex' | 'type';

export function rowStatus(
	field: ResolvedField,
	chips: SourceChip[],
	value: string,
	opts: { staged: StagedPick; touched: boolean }
): RowStatus | null {
	if (!isCockpitRow(field)) {
		if (!isSetRow(field) || !isWritable(field)) return null;
		return willWrite(field, value, opts) ? 'write' : 'on-file';
	}
	if (opts.staged.key === null) return 'undecided';
	if (willWrite(field, value, opts)) return 'write';
	if (isBlankCustom(opts.staged) && !writesClear(field, opts.staged)) return 'type';
	if (!isWritable(field)) return 'holodex';
	return savesDecisionOnly(field, chips, value, opts) ? 'keep' : 'on-file';
}

// decisionEntry is the choice one row sends along with the write, or null when it has nothing
// new to save.
export function decisionEntry(
	field: ResolvedField,
	chips: SourceChip[],
	staged: StagedPick
): NonNullable<WritebackRequest['decisions']>[number] | null {
	if (isBlankCustom(staged) || !needsDecision(field, chips, staged)) return null;
	const chip = chips.find((c) => c.key === staged.key);
	if (!chip) return null;
	if (chip.key === NONE_KEY) return { field: field.canonical, source: 'manual', clear: true };
	return {
		field: field.canonical,
		source: chip.decisionSource,
		...(chip.key === 'custom' ? { manual_value: staged.custom.trim() } : {})
	};
}

// TagSetDiff is a set row's chip model (tags HOLODEX-401, cast HOLODEX-650; handoff §1, §5): the write set split by
// the server's per-item `on_file`, plus the file-only tags a write drops. `known` is false while
// the file's tags were never recorded — then every applied tag is listed plainly in `applied`.
export interface TagSetDiff {
	known: boolean;
	applied: string[];
	onFile: string[];
	willAdd: string[];
	willDrop: string[];
	// The applied tags that are written only because of an actor (F98).
	fromActors: string[];
}

// SetNouns is the only thing that differs between the two set rows' bodies (handoff §5): the
// chip list's accessible name, the counted noun in "Writes the {n} …", and the empty-set line.
export interface SetNouns {
	list: string;
	count: string;
	clears: string;
}

export function setNouns(field: ResolvedField, n: number): SetNouns {
	if (isCastSetRow(field)) {
		return { list: 'People to write', count: `${n === 1 ? 'person' : 'people'} on this page`, clears: "Clears the file's cast." };
	}
	return { list: 'Tags to write', count: `applied tag${n === 1 ? '' : 's'}`, clears: "Clears the file's tags." };
}

export function tagSetDiff(field: ResolvedField): TagSetDiff {
	const items: ResolvedValue[] = field.items ?? field.values.map((value) => ({ value, sources: [] }));
	const known = field.in_sync !== undefined;
	return {
		known,
		applied: items.map((i) => i.value),
		onFile: known ? items.filter((i) => i.on_file === true).map((i) => i.value) : [],
		willAdd: known ? items.filter((i) => i.on_file !== true).map((i) => i.value) : [],
		willDrop: known ? (field.file_only ?? []) : [],
		fromActors: items.filter((i) => i.sources.includes(PERSON_SOURCE)).map((i) => i.value)
	};
}

// What a set row's write puts on the file, after "Writes": the row's own values, then the
// tags from actors counted apart (F98).
export function setWrites(field: ResolvedField, diff: TagSetDiff): string {
	const actors = diff.fromActors.length;
	const own = diff.applied.length - actors;
	const from = actors === 1 ? 'an actor' : 'actors';
	if (actors && !own) return `${actors} tag${actors === 1 ? '' : 's'} from ${from}`;
	return `the ${own} ${setNouns(field, own).count}${actors ? ` and ${actors} from ${from}` : ''}`;
}
