<script lang="ts">
	// Batch writeback form (F28 UX revision; ADR-091/HOLODEX-323 confirm-step
	// revision; HOLODEX-400 cockpit revision). Opens as a modal showing all writable
	// resolved fields. A replace field whose value differs from the file renders its
	// candidate CHOOSER — the same staged chip row / stacked rows the page's SourceBadge
	// and SourceEditModal use — and the Write button is that chooser's Confirm: picks
	// stage locally, submit() commits the decision, then enqueues the write. The write is
	// atomic over everything DECIDED: a standing decision that lags the file is always
	// written, an undecided provider value is written only once the owner picks it here
	// (picking is the confirm — there is no checkbox and no "select all"), an undecided row
	// nobody touched is never written — except a release date, overview or studio the file is
	// missing, which opens already picked and says so (HOLODEX-693, pickedForOwner) — and a
	// field with nothing to decide here (merge) is listed read-only and never written. Image fields are cockpit rows with a tile chooser
	// (HOLODEX-403; their sync is witnessed by the write ledger, ADR-101). The dialog is the
	// cockpit for the GOLDEN
	// RECORD — Holodex's own truth for the video — of which only the mapped subset reaches the
	// file: an unmapped field (no file tag for this container) still gets the chooser, and its
	// pick is saved in Holodex alone; the gutter names which destination Write will touch
	// (file arrow / system cylinder / nothing). The write itself is fire-and-forget
	// (ADR-091): this dialog is a pre-flight confirm step that closes the instant the
	// write is *enqueued*, not once it lands — outcome (pending/failed) is a page-level
	// signal near the Metadata section, not this dialog's job to poll or display. Modal
	// (shared/Modal.svelte) owns the shell: focus trap + return, and Escape/backdrop closing
	// when idle (`busy` during the single enqueue round trip). Tokens only; QA Cinémathèque.
	// Design: docs/design/writeback-cockpit-handoff.md.
	import { onMount } from 'svelte';
	import Modal from '#lib/components/shared/Modal.svelte';
	import { firstFocusable } from '#lib/focusTrap.ts';
	import { toMessage, providerFromWinningSource } from '#lib/format.ts';
	import {
		fileCandidateValue,
		isSetRow,
		isWritable,
		needsWriteback,
		type SourceChip
	} from '#lib/f36.ts';
	import {
		NONE_KEY,
		cockpitChips,
		cockpitSelection,
		isBlankCustom,
		chipFits,
		dialogGroup,
		type DialogGroup,
		isCockpitRow,
		isImageRow,
		isUnverifiable,
		readbackHint,
		needsDecision,
		pickedForOwner,
		rowClass,
		savesDecisionOnly,
		stacksCandidates,
		stagedValue,
		setNouns,
		setWrites,
		tagSetDiff,
		type TagSetDiff,
		willWrite,
		writeEntry
	} from '#lib/writebackCockpit.ts';
	import type { DecisionSource, ResolvedField, WritebackRequest } from '#lib/types.ts';
	import SourceChipRow from '../curation/SourceChipRow.svelte';
	import SourceImageTiles from '../curation/SourceImageTiles.svelte';
	import { tileImage } from '../curation/imageTileGroups.ts';
	import SourceRadioList from '../curation/SourceRadioList.svelte';

	let {
		fields,
		videoId,
		filePath,
		providers = [],
		onclose,
		onenqueued,
		writeback,
		decide
	}: {
		fields: ResolvedField[];
		videoId: number;
		filePath: string;
		// The video's matched providers, so the Poster row shows a `no poster` group for one
		// that has none (F85) — a provider with no poster sends no candidate.
		providers?: string[];
		onclose: () => void;
		// Fires once the write is accepted (the 202 ack) — before anything has
		// actually been written (ADR-091) — or, when only re-pointed-to-file decisions
		// were saved, once those land. The caller reloads to pick up the new pending
		// writeback_status row (if any) and the decisions submit() created; it does not
		// learn which fields ultimately wrote, since the job is atomic and its outcome is
		// reported on the page, not here.
		onenqueued: () => void;
		writeback: (id: number, req: WritebackRequest) => Promise<unknown>;
		// Creates or replaces the standing decision for one field (HOLODEX-273/400) — DB-only, no reload.
		// `clear` stores an explicit clear (ADR-120) — sent only for a staged Remove (HOLODEX-659).
		decide: (canonical: string, source: DecisionSource, manualValue?: string, clear?: boolean) => Promise<unknown>;
	} = $props();

	interface Row {
		field: ResolvedField;
		// Cockpit rows (isCockpitRow): the field's SourceChip model + committed selection, and
		// the LOCAL staged pick the chooser binds to. Nothing here hits the network until submit.
		chips: SourceChip[];
		selection: { key: string; pending: boolean };
		stagedKey: string | null;
		stagedCustomValue: string;
		// Non-cockpit rows (merge) keep their seeded text `value`; for a cockpit row `value` is
		// unused and rowValue() reads the staged pick instead.
		value: string;
		// Open-time value, so the undecided group's tier sort never moves a row mid-edit.
		originalValue: string;
		// Cockpit rows: the owner picked a chip in THIS dialog. Picking is the confirm — an
		// undecided row is written (and decided) only once touched. Never reset within a dialog
		// lifetime; Cancel is the undo.
		touched: boolean;
		// The provider whose value this row opened already picked on, or null (HOLODEX-693).
		// Fixed at open, so the row keeps its group; `pickedLabel` goes on the first click.
		pickedSource: string | null;
		pickedLabel: boolean;
	}

	function seedRow(f: ResolvedField): Row {
		const chips = isCockpitRow(f) ? cockpitChips(f) : [];
		const picked = pickedForOwner(f, chips);
		const selection = picked
			? { key: picked.key, pending: false }
			: isCockpitRow(f)
				? cockpitSelection(f, chips)
				: { key: 'file', pending: false };
		const stagedKey = isCockpitRow(f) ? selection.key : null;
		const stagedCustomValue = f.decision?.source === 'manual' ? (f.decision.manual_value ?? '') : '';
		const seed = isCockpitRow(f)
			? stagedValue(chips, { key: stagedKey, custom: stagedCustomValue })
			: f.values.join(', ');
		return {
			field: f,
			chips: picked?.chips ?? chips,
			selection,
			stagedKey,
			stagedCustomValue,
			value: seed,
			originalValue: seed,
			touched: !!picked,
			pickedSource: picked?.source ?? null,
			pickedLabel: !!picked
		};
	}

	// The rows that write on open are the standing decisions the file lags (leadRow) — the
	// header's "· {n} out of sync" set plus any decided row whose sync state cannot be read
	// back (ADR-093). Everything else is listed but inert until the owner acts: a cockpit row
	// writes once a chip is picked (willWrite) — a poster tile included, whose write triggers
	// the server-side download + cover-art embed. Merge rows have nothing to decide here (no
	// decision model, RD1), so they are read-only — except the set rows (tags HOLODEX-401, cast
	// HOLODEX-650), which write the applied set whenever the file lags; the set itself is curated
	// on the page.
	// svelte-ignore state_referenced_locally — fields prop is stable for the dialog's lifetime
	const rows = $state<Row[]>(fields.map(seedRow));

	// The value this row would write right now: the staged pick for a cockpit row, the seeded
	// text otherwise. Every "does it match the file" test below reads this, never the frozen
	// in_sync snapshot, so the gutter and submit() can't disagree.
	function rowValue(row: Row): string {
		return isCockpitRow(row.field)
			? stagedValue(row.chips, { key: row.stagedKey, custom: row.stagedCustomValue })
			: row.value;
	}

	// True when the row's LIVE value already matches the file's own tag value —
	// "matches the file, nothing to write" (the non-checkable gutter tier, R4.3).
	function rowMatchesFile(row: Row): boolean {
		return rowClass(row.field, rowValue(row)) === 'matches';
	}

	function stagedOf(row: Row) {
		return { staged: { key: row.stagedKey, custom: row.stagedCustomValue }, touched: row.touched };
	}

	// The one predicate behind the footer count and submit()'s write set (pure: willWrite).
	function rowWillWrite(row: Row): boolean {
		return willWrite(row.field, rowValue(row), stagedOf(row));
	}

	// writeCount is recomputed from the LIVE staged picks, so the footer never promises a
	// field submit() will skip (a row staged back onto the file value drops out immediately).
	const writeCount = $derived(rows.filter(rowWillWrite).length);

	// Rows whose pick is saved in Holodex but never reaches the file (pure: savesDecisionOnly):
	// an unmapped field the owner decided here, or a mapped row re-pointed at the file's own
	// value. Both are golden-record edits; dropping them would leave the old decision standing
	// (and the page reading "out of sync"). They ride along with a write, or save on their own.
	function rowDecisionOnly(row: Row): boolean {
		return savesDecisionOnly(row.field, row.chips, rowValue(row), stagedOf(row));
	}
	const decisionOnlyCount = $derived(rows.filter(rowDecisionOnly).length);

	// Three groups under static captions (HOLODEX-675, docs/design/decide-vs-write-handoff.md):
	// To write (leadRow — exactly the set that writes on open), To decide (the fields the video's
	// list count includes, from the server's `to_decide`), then Other values on offer. Every row
	// shows its chooser (HOLODEX-434 — the HOLODEX-213 disclosure is gone).
	//
	// Row order within undecided (R4.4): mapped-and-differing first, then unmapped rows (still
	// decidable here — the decision lands in Holodex alone), then rows that already match the
	// file, then the rows nothing can be done with here (merge) — sorted on the row's
	// ORIGINAL (open-time) value rather than the live one, so a row never jumps position while
	// the owner is mid-pick.
	function rowTier(row: Row): number {
		if (!isCockpitRow(row.field)) return 3;
		const cls = rowClass(row.field, row.originalValue);
		return cls === 'matches' ? 2 : cls === 'unwritable' ? 1 : 0;
	}
	// leadRow: writes on open — a standing decision the file lags (by the row's open-time
	// value). This is needsWriteback() plus the decided rows whose sync state is UNKNOWN
	// (ADR-093: no read-back source, so `in_sync` is absent and the header cannot count
	// them). They still lead: a decided value the file does not carry is written, and hiding
	// it behind the disclosure would let the footer promise a write the owner cannot see.
	// The header's "· {n} out of sync" is therefore a lower bound on this group, never more.
	function leadRow(row: Row): boolean {
		if (row.pickedSource) return true;
		// A set row leads whenever it writes — an unread file (in_sync unknown) included.
		if (isSetRow(row.field)) return rowWillWrite(row);
		if (!isCockpitRow(row.field)) return needsWriteback(row.field);
		return !!row.field.decision?.standing && rowClass(row.field, row.originalValue) === 'write';
	}
	const groupOf = (row: Row) => dialogGroup(row.field, leadRow(row));
	const inGroup = (group: DialogGroup) =>
		rows.filter((r) => groupOf(r) === group).sort((a, b) => rowTier(a) - rowTier(b));
	// The rows picked for the owner follow the ones they decided.
	const toWrite = $derived(
		rows.filter((r) => groupOf(r) === 'write').sort((a, b) => Number(!!a.pickedSource) - Number(!!b.pickedSource))
	);
	const toDecide = $derived(inGroup('decide'));
	const otherValues = $derived(inGroup('other'));

	// A staged pick changed — the owner acted on this row, so it is now decided-in-dialog
	// (touched) and, if it differs from the file, will be written. Clicking the already
	// highlighted RD6 pending chip counts: that click IS the confirm.
	function onStaged(row: Row) {
		row.touched = true;
		row.pickedLabel = false;
	}

	// Provenance tag for a row's label: the namespace before the ':' in winning_source
	// (e.g. "tmdb:title" -> "tmdb"). isProvider reuses providerFromWinningSource's baseline
	// exclusions (file/record/manual/computed) so a computed field never reads as a provider.
	// A poster Holodex holds is named by its kind ("local:frame:poster_url" -> "frame", F85).
	function sourceTag(winningSource?: string): { name: string; isProvider: boolean } | null {
		const [ns, kind] = (winningSource ?? '').split(':');
		const name = ns === 'local' ? kind : ns;
		return name ? { name, isProvider: !!providerFromWinningSource(winningSource) } : null;
	}

	const pickedLabelId = (row: Row) => (row.pickedLabel ? `wb-picked-${row.field.canonical}` : undefined);

	let busy = $state(false);
	// Set on a failed enqueue (R1.3) — the write is fire-and-forget, the enqueue is not, so
	// this is the one failure mode the dialog itself must still surface. Cleared on retry.
	let enqueueError = $state('');
	let dialogEl = $state<HTMLElement | null>(null);
	// The text choosers' width, shared by every row (one column): a chip that won't fit it stacks
	// (HOLODEX-584). 0 until the first chooser mounts, which chipFits reads as unbounded. An
	// empty value chip is measured as the placeholder it shows (the Custom opener is no value chip).
	let chooserPx = $state(0);
	const fitsChooser = (row: Row) => (chip: SourceChip) => {
		const shown = chip.value || chip.key === 'custom' ? chip : { ...chip, value: isUnverifiable(row.field) || row.field.readback_gap ? 'not read back' : '—' };
		return chipFits(shown, chooserPx || Infinity, row.selection.pending && chip.key === row.selection.key);
	};

	onMount(() => {
		// Focus the first control of the first row (the decided rows lead; with none, the first
		// undecided row — every chooser is mounted, HOLODEX-434): the checked chip of a chip
		// row, or a radio/textarea of a stacked list. With no rows at all, fall back to the
		// dialog itself (tabindex="-1").
		// Roving-tabindex chips (<button tabindex="-1">) are skipped by firstFocusable (handoff §6).
		const rows = [...(dialogEl?.querySelectorAll<HTMLElement>('[data-wb-rows]') ?? [])];
		const first = rows.map((r) => firstFocusable(r)).find(Boolean) ?? dialogEl;
		first?.focus();
	});

	// Escape is Modal's (document, bubble phase), so an open Custom chip input's own
	// stopPropagation (SourceChipRow) still wins.

	// HOLODEX-273/400: the checkbox + staged pick is this dialog's commit action (its
	// equivalent of the Tier-2 badge's explicit Confirm), so submit() records the decision
	// before the write whenever one is needed — an undecided row, or a decided row whose
	// staged pick differs from the standing selection. An untouched decided row is a no-op.
	// Merge (multi) rows never carry a decision (RD1; the resolver ignores one outright, so
	// creating it would be a misleading ghost row).
	async function ensureDecision(row: Row) {
		if (isBlankCustom(stagedOf(row).staged)) return;
		if (!needsDecision(row.field, row.chips, { key: row.stagedKey, custom: row.stagedCustomValue })) return;
		const chip = row.chips.find((c) => c.key === row.stagedKey);
		if (!chip) return;
		if (chip.key === NONE_KEY) {
			await decide(row.field.canonical, 'manual', undefined, true);
			return;
		}
		await decide(
			row.field.canonical,
			chip.decisionSource,
			chip.key === 'custom' ? row.stagedCustomValue.trim() : undefined
		);
	}

	async function submit() {
		if (busy || (writeCount === 0 && decisionOnlyCount === 0)) return;
		busy = true;
		enqueueError = '';

		const checkedRows = rows.filter(rowWillWrite);

		// Decisions to record: every written row that needs one (ensureDecision decides), plus
		// the system-only rows (rowDecisionOnly: unmapped, or re-pointed at the file value).
		const decisionRows = rows.filter((r) => isCockpitRow(r.field) && (rowWillWrite(r) || rowDecisionOnly(r)));

		// One entry per written row (pure: writeEntry) — its staged value, the tag set row's
		// applied set, or a cleared row's tag delete (ADR-120 D4).
		const fields = checkedRows.map((r) => writeEntry(r.field, rowValue(r), stagedOf(r).staged));

		try {
			await Promise.all(decisionRows.map(ensureDecision));
			// Nothing to write (system-only decisions): skip the enqueue — an empty writeback
			// would be a no-op job. The caller's reload still picks up the decisions.
			if (checkedRows.length > 0) await writeback(videoId, { fields });
			// Fire-and-forget (ADR-091): the 202 means the job is durably queued, not that
			// anything has been written yet. Close immediately — the caller reloads to pick
			// up the new pending writeback_status row, and the write's outcome (landed or
			// failed) is a page-level signal near Metadata, not something this dialog waits
			// on or reports. Every submitted field passed isWritable above, so the worker's
			// own re-resolve against the container can only diverge in the rare case the
			// file's container changed since this dialog opened — that shows up as a failed
			// badge on the page, not an error here.
			onenqueued();
			onclose();
		} catch (e) {
			// The write is fire-and-forget; the ENQUEUE is not (R1.3) — a rejected request
			// (expired owner session, network drop, a decide() collision) keeps the dialog
			// open with the error inline — staged picks intact — rather than vanishing silently.
			enqueueError = toMessage(e);
		} finally {
			busy = false;
		}
	}
</script>

<Modal titleId="writeback-title" {onclose} size="lg" {busy} bind:panel={dialogEl}>
<div class="flex min-h-0 flex-1 flex-col overflow-hidden">
	<div class="flex items-center justify-between border-b border-rule px-4 py-3">
		<h2 id="writeback-title" class="text-sm font-semibold text-ink">Write metadata to file</h2>
		<button
			onclick={() => !busy && onclose()}
			disabled={busy}
			aria-label="Close"
			class="rounded-theme p-1 text-muted hover:text-ink"
		>
			<svg class="h-4 w-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true">
				<path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
			</svg>
		</button>
	</div>

	<div class="max-h-[60vh] overflow-y-auto px-4 py-3">
		<!-- File path -->
		<p class="mb-3 truncate font-mono text-xs text-muted" title={filePath}>{filePath}</p>

		<!-- To write: the rows the file lags. These write on open, unconditionally. -->
		{#if toWrite.length > 0}
			<p class="text-xs text-muted">To write</p>
			<div class="mt-3 space-y-3" data-wb-rows>
				{#each toWrite as row (row.field.canonical)}{@render fieldRow(row)}{/each}
			</div>
		{:else}
			<p class="text-xs text-muted">Nothing to write — the file has every value you picked.</p>
		{/if}

		<!-- The undecided rows, under captions that are information rather than controls
		     (HOLODEX-434). No "Select all": a chip pick — one row at a time, eyes on the value —
		     is the only way to decide. A bulk verdict belongs to the review queues (ADR-090).
		     To decide is the list's count, fixed at open (HOLODEX-675): a pick isn't a decision
		     until Write, so the caption never counts down. -->
		{#if toDecide.length > 0}
			<p class="mt-3 border-t border-rule pt-3 text-xs text-muted">To decide · {toDecide.length}</p>
			<div class="mt-3 space-y-3" data-wb-rows>
				{#each toDecide as row (row.field.canonical)}{@render fieldRow(row)}{/each}
			</div>
		{/if}
		{#if otherValues.length > 0}
			<p class="mt-3 border-t border-rule pt-3 text-xs text-muted">Other values on offer</p>
			<div class="mt-3 space-y-3" data-wb-rows>
				{#each otherValues as row (row.field.canonical)}{@render fieldRow(row)}{/each}
			</div>
		{/if}
	</div>

	<!-- Footer -->
	<div class="flex flex-col gap-2 border-t border-rule px-4 py-3">
		{#if busy}
			<p class="text-xs text-muted" aria-live="polite">Submitting {writeCount} field{writeCount === 1 ? '' : 's'}…</p>
		{:else if enqueueError}
			<!-- R1.3: the write is fire-and-forget, the enqueue is not — this is the one
			     failure mode the dialog itself still surfaces (not the queued write's own
			     eventual success/failure, which renders on the page instead). -->
			<p class="text-xs text-warn" aria-live="polite">{enqueueError}</p>
		{/if}

		<div class="flex justify-end gap-2">
			<button
				onclick={() => onclose()}
				disabled={busy}
				class="rounded-theme border border-rule px-3 py-1.5 text-sm text-ink hover:bg-bg disabled:opacity-60"
			>Cancel</button>
			<!-- The button names both destinations when both are touched, and never promises
			     "Write 0 fields" when only Holodex changes. -->
			<button
				onclick={submit}
				disabled={busy || (writeCount === 0 && decisionOnlyCount === 0)}
				class="rounded-theme bg-accent px-3 py-1.5 text-sm font-medium text-accent-ink hover:opacity-90 disabled:opacity-40"
			>
				{#if busy}
					{writeCount > 0 ? 'Writing…' : 'Saving…'}
				{:else if writeCount > 0 && decisionOnlyCount > 0}
					Write {writeCount} field{writeCount === 1 ? '' : 's'}, save {decisionOnlyCount} decision{decisionOnlyCount === 1 ? '' : 's'}
				{:else if writeCount === 0 && decisionOnlyCount > 0}
					Save {decisionOnlyCount} decision{decisionOnlyCount === 1 ? '' : 's'}
				{:else}
					Write {writeCount} field{writeCount === 1 ? '' : 's'} to file
				{/if}
			</button>
		</div>
	</div>
</div>
</Modal>

<!-- The chooser for a cockpit row: the chip row for short fields, stacked full-width rows for
     long_text and for any candidate a chip would truncate (stacksCandidates; the page's own
     chip-row vs. pencil+modal split, handoff §2, widened by HOLODEX-434). Both stage into the
     row; onStaged() promotes a matching row to will-write the moment the pick differs. -->
{#snippet chooser(row: Row)}
	<!-- ADR-093: a field whose tag is written but never read back has an always-empty file
	     candidate. The baseline chip says "not read back" rather than "—" so it never claims
	     the file is empty when it is merely unknown; the gutter still reads "will be written"
	     — the write happens, it just cannot be confirmed later. No warning line: this is a
	     property of the mapping (the server logs which read-back key to add), not of the row. -->
	<!-- ADR-119: a ledger-witnessed gap row is no longer unverifiable, but its file tag is still
	     not read — the chip keeps saying so rather than claiming the file is empty. -->
	{@const notReadBack = isUnverifiable(row.field) || !!row.field.readback_gap}
	{#if isImageRow(row.field)}
		<!-- Image tiles (HOLODEX-403, ADR-101 D3; grouped by source, F85): one per candidate,
		     no Custom opener (a pasted URL cannot pass the asset-host allowlist) — though a
		     manual literal that already stands (API-made) keeps its ·manual tile, or the group
		     would have nothing checked. A picked frame and an upload are tiles like any other. -->
		<div class="mt-1">
			<SourceImageTiles
				field={row.field}
				chips={row.chips.filter((c) => c.key !== 'custom' || c.value)}
				{providers}
				selection={row.selection}
				bind:stagedKey={row.stagedKey}
				disabled={busy}
				onstage={() => onStaged(row)}
			/>
		</div>
	{:else if stacksCandidates(row.field, row.chips, fitsChooser(row))}
		<!-- Stacked rows for long_text AND for any row a chip would truncate (HOLODEX-434): the
		     owner compares candidates here, and a clipped value cannot be compared. -->
		<div class="mt-1" bind:clientWidth={chooserPx}>
			<SourceRadioList
				field={row.field}
				chips={row.chips}
				bind:stagedKey={row.stagedKey}
				bind:stagedCustomValue={row.stagedCustomValue}
				disabled={busy}
				baselinePlaceholder={notReadBack ? 'Not read back from this file' : 'No value'}
				describedby={pickedLabelId(row)}
				onstage={() => onStaged(row)}
			/>
		</div>
	{:else}
		<div class="mt-1" bind:clientWidth={chooserPx}>
			<SourceChipRow
				field={row.field}
				chips={row.chips}
				selection={row.selection}
				bind:stagedKey={row.stagedKey}
				bind:stagedCustomValue={row.stagedCustomValue}
				disabled={busy}
				baselinePlaceholder={notReadBack ? 'not read back' : undefined}
				describedby={pickedLabelId(row)}
				onstage={() => onStaged(row)}
			/>
		</div>
	{/if}
	<!-- A staged Remove that will write (HOLODEX-659 handoff §2) says what Write does to the file. -->
	{#if row.stagedKey === NONE_KEY && rowWillWrite(row)}
		<p class="mt-1.5 text-xs text-muted">Removes the {row.field.label} tag from the file.</p>
	{/if}
	<!-- ADR-119 D4: a decided read-back gap Holodex has never written names the mapping fix.
	     Setup guidance, not a warning — text-muted, no icon — and gone once the first write
	     lets the ledger witness the row. Narrows HOLODEX-400's no-line rule for this case. -->
	{@const hint = readbackHint(row.field)}
	{#if hint}
		<p class="mt-1.5 text-xs text-muted">
			Holodex can't read {hint.tag} back yet. After this write it'll track what it wrote; to check
			the file itself, add{hint.keys.length > 1 ? ' one of' : ''}{' '}{#each hint.keys as key, i (key)}{i > 0 ? ', ' : ''}<code
					class="rounded-theme bg-surface-2 px-1 text-ink">{key}</code
				>{/each}{` to ${row.field.canonical}'s sources.`}
		</p>
	{/if}
{/snippet}

<!-- The tag set row's body (HOLODEX-401, docs/design/tag-set-writeback-handoff.md §1): the applied
     tags against the file's, as static chips — on file · will add · will drop — then one summary
     line. Nothing here is a control: tags are curated on the page, and the row writes on open. -->
{#snippet fromActor(diff: TagSetDiff, name: string)}
	{#if diff.fromActors.includes(name)}{' '}<span class="text-[0.65rem] text-muted">from an actor</span>{/if}
{/snippet}

{#snippet setRowBody(field: ResolvedField)}
	{@const diff = tagSetDiff(field)}
	{@const n = diff.applied.length}
	{@const drops = diff.willDrop}
	{@const nouns = setNouns(field, n)}
	{@const writes = setWrites(field, diff)}
	<ul role="list" aria-label={nouns.list} class="flex flex-wrap gap-1.5">
		{#if diff.known}
			{#each diff.onFile as name (name)}
				<li class="rounded-full border border-rule bg-surface-2 px-2.5 py-1 text-sm text-ink wrap-anywhere">
					{name} <span class="text-[0.65rem] text-muted">on file</span>{@render fromActor(diff, name)}
				</li>
			{/each}
			{#each diff.willAdd as name (name)}
				<li class="rounded-full border border-dashed border-accent bg-surface-2 px-2.5 py-1 text-sm text-ink wrap-anywhere">
					{name} <span class="text-[0.65rem] text-accent">+ will add</span>{@render fromActor(diff, name)}
				</li>
			{/each}
			{#each drops as name (name)}
				<li class="rounded-full border border-dashed border-warn px-2.5 py-1 text-sm text-muted wrap-anywhere">
					<span class="line-through">{name}</span> <span class="text-[0.65rem] text-warn">− will drop</span>
				</li>
			{/each}
		{:else}
			{#each diff.applied as name (name)}
				<li class="rounded-full border border-rule bg-surface-2 px-2.5 py-1 text-sm text-ink wrap-anywhere">{name}{@render fromActor(diff, name)}</li>
			{/each}
		{/if}
	</ul>
	<p class="mt-1 text-xs text-muted">
		{#if !diff.known}
			Not read from this file yet — writes {writes}.
		{:else if n === 0}
			{nouns.clears}
		{:else}
			Writes {writes}.
			{#if drops.length > 0}
				<span class="text-ink">{drops.join(', ')}</span>
				{drops.length === 1 ? 'is' : 'are'} on the file but won't be written.
			{/if}
		{/if}
	</p>
{/snippet}

{#snippet fieldRow(row: Row)}
				{@const writable = isWritable(row.field)}
				{@const tag = row.pickedSource ? { name: row.pickedSource, isProvider: true } : sourceTag(row.field.winning_source)}
				{@const cockpit = isCockpitRow(row.field)}
				{@const setRow = isSetRow(row.field)}
				{@const fileVal = fileCandidateValue(row.field)}
				<!-- matchesFile drives both the "matches the file" line and the gutter's non-checkable
				     "=" tier (R4.3). Calls the same rowMatchesFile() used by submit()'s filter, rather
				     than re-deriving the comparison here, so the two can't drift apart — it compares
				     the row's LIVE (staged) value against the file baseline, which is why it's
				     recomputed per render rather than reading the frozen in_sync snapshot that
				     needsWriteback() groups rows by. -->
				{@const matchesFile = rowMatchesFile(row)}
				{@const toFile = rowWillWrite(row)}
				{@const toSystem = rowDecisionOnly(row)}
				<!-- No dimming for an unchecked row: the group heading above already says these are
				     undecided, and `opacity` on a `text-muted` label lands at ~2.2:1.
				     The checkbox carries the state; the label stays legible. -->
				<div class="flex items-start gap-3">
					<!-- Gutter glyph = what Write will do to this row. There is no checkbox anywhere;
					     deciding is the check action. Arrow-into-bar: written to the FILE (a standing
					     decision, or a chip the owner picked here). Cylinder: saved in HOLODEX only —
					     the field has no file tag for this container, or the pick is the file's own
					     value. = matches the file, nothing to do. ⊖ nothing to do and nothing to decide
					     here (image_url/merge), or an unmapped field already decided. Hollow circle:
					     undecided — pick a source. Static glyphs rather than disabled checkboxes on
					     purpose: a box that can never be checked reads as broken, a glyph reads as
					     information. Which data CAN reach the file is on the header line (→ tag, or
					     "no file tag for this container"), independent of the gutter. -->
					<div class="mt-0.5 flex h-4 w-4 shrink-0 items-center justify-center">
						<!-- A writable set row takes the ↧ / = glyphs below like a cockpit row. -->
						{#if !cockpit && !(setRow && writable)}
							<svg
								class="h-4 w-4 text-muted"
								viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"
								role="img"
							>
								<title>Nothing to decide here — not written from this dialog</title>
								<circle cx="12" cy="12" r="9" />
								<path stroke-linecap="round" d="M7 12h10" />
							</svg>
						{:else if toFile}
							<svg
								class="h-4 w-4 text-accent"
								viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"
								role="img"
							>
								<title>Will be written to the file</title>
								<path stroke-linecap="round" stroke-linejoin="round" d="M12 4v11m0 0l-4-4m4 4l4-4M5 20h14" />
							</svg>
						{:else if toSystem}
							<svg
								class="h-4 w-4 text-accent"
								viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"
								role="img"
							>
								<title>{writable ? 'Decision saved in Holodex — the file already has this value' : 'Decision saved in Holodex — no file tag for this container'}</title>
								<ellipse cx="12" cy="6" rx="7" ry="3" />
								<path d="M5 6v12c0 1.7 3.1 3 7 3s7-1.3 7-3V6" />
								<path d="M5 12c0 1.7 3.1 3 7 3s7-1.3 7-3" />
							</svg>
						{:else if !writable && row.field.decision?.standing}
							<svg
								class="h-4 w-4 text-muted"
								viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"
								role="img"
							>
								<title>Decided in Holodex — no file tag for this container, nothing to do</title>
								<circle cx="12" cy="12" r="9" />
								<path stroke-linecap="round" d="M7 12h10" />
							</svg>
						{:else if matchesFile}
							<svg
								class="h-4 w-4 text-muted"
								viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"
								role="img"
							>
								<title>Matches the file — nothing to write</title>
								<path stroke-linecap="round" d="M6 9h12M6 15h12" />
							</svg>
						{:else}
							<svg
								class="h-4 w-4 text-muted"
								viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"
								role="img"
							>
								<title>{writable ? 'Undecided — pick a source to write it' : 'Undecided — pick a source to decide it in Holodex'}</title>
								<circle cx="12" cy="12" r="6" />
							</svg>
						{/if}
					</div>

					<!-- Label + body -->
					<div class="min-w-0 flex-1">
						<div class="mb-1 flex flex-wrap items-center gap-x-1.5">
							<span class="text-xs font-medium text-muted">{row.field.label}</span>
							{#if tag}
								<span class="text-[0.65rem] {tag.isProvider ? 'text-accent' : 'text-muted'}"
									>·{tag.name}</span
								>
							{/if}
							{#if writable}
								<span class="text-[0.65rem] text-muted">→ {row.field.write_target}</span>
							{:else if cockpit}
								<!-- Which data can reach the file lives here, on every row (HOLODEX-216 made
								     the target visible; the owner asked for the inverse to be just as
								     visible): unmapped for this container, decidable here all the same. -->
								<span class="text-[0.65rem] text-muted">no file tag for this container</span>
							{/if}
							{#if row.pickedLabel}
								<span id={pickedLabelId(row)} class="text-[0.65rem] text-ink">picked for you</span>
							{/if}
						</div>

						{#if !writable && !cockpit}
							<p class="text-xs text-muted">
								{rowValue(row) || '—'}
								<span class="block">No file tag for this container — can't be written.</span>
							</p>
						{:else if cockpit}
							<!-- Cockpit row. The chooser is always mounted (HOLODEX-434) — one mount point
							     for both the "=" and the will-write state, so staging a pick that flips the
							     class never unmounts the radiogroup the owner is arrowing through (focus
							     would land on <body>). The "matches the file" line toggles above it. The
							     ·file chip/row carries the on-file value, so there is no separate "was:"
							     line (handoff §2). -->
							{#if matchesFile}
								<!-- The gutter's own "=" glyph already signals this row's tier — no
								     second icon here, or the two would say the same thing twice. An image
								     row shows a thumbnail + its source instead of the URL (HOLODEX-403).
								     The thumbnail is the tile's own image — a held poster's value is a token. -->
								{@const stagedChip = row.chips.find((c) => c.key === row.stagedKey)}
								{@const image = isImageRow(row.field)}
								{@const thumb = image && stagedChip ? tileImage(row.field, stagedChip) : ''}
								<p class="flex items-center gap-2 text-xs text-muted">
									{#if thumb}
										<img src={thumb} alt="" class="h-8 w-auto min-w-6 shrink-0 rounded-theme border border-rule object-contain" />
										<span class="text-ink">{stagedChip?.labels.join(' + ')} {row.field.label.toLowerCase()}</span>
									{:else}
										<span class="text-ink">{(!image && rowValue(row)) || '—'}</span>
									{/if}
									<span>— matches the file</span>
								</p>
							{/if}
							{@render chooser(row)}
						{:else if matchesFile}
							<!-- Merge row whose seeded text equals the file value. -->
							<p class="text-xs text-muted">
								<span class="text-ink">{rowValue(row) || '—'}</span>
								<span>— matches the file</span>
							</p>
						{:else if setRow}
							{@render setRowBody(row.field)}
						{:else}
							<!-- Merge (multi) row other than a set row: no decision model (RD1), so nothing to
							     decide and nothing written from here. Read-only. -->
							<p class="text-xs text-muted">
								<span class="text-ink">{row.value || '—'}</span>
								{#if row.field.candidates !== undefined && fileVal !== row.value}
									<span class="block">on file: {fileVal || '—'}</span>
								{/if}
								<span class="block">Nothing to decide here yet — not written from this dialog.</span>
							</p>
						{/if}
					</div>
				</div>
{/snippet}
