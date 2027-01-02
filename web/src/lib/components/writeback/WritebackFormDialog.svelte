<script lang="ts">
	// Batch writeback form (F28 UX revision; ADR-091/HOLODEX-323 confirm-step
	// revision; HOLODEX-400 cockpit revision). Opens as a modal showing all writable
	// resolved fields, each replace field with its candidate CHOOSER (chips, stacked rows or
	// image tiles). One pick decides a field and selects it for writing (HOLODEX-699): a filled
	// choice is always a decision, so an undecided row opens with nothing chosen, except a
	// release date, overview or studio the file is missing, or an automatic poster that is the
	// only image, which opens picked and says so (HOLODEX-693, HOLODEX-730, pickedForOwner).
	// Picks stay local until Write, which sends the choices and
	// the values in ONE request; the server saves and queues all of it or none. A standing
	// decision that lags the file is always written, and a row nobody picked never is. Each
	// row says in words what Write will do (rowStatus). The dialog is the cockpit for the GOLDEN
	// RECORD — Holodex's own truth for the video — of which only the mapped subset reaches the
	// file: an unmapped field (no file tag for this container) still gets the chooser, and its
	// pick is saved in Holodex alone. The write itself is fire-and-forget
	// (ADR-091): this dialog is a pre-flight confirm step that closes the instant the
	// write is *enqueued*, not once it lands — outcome (pending/failed) is a page-level
	// signal near the Metadata section, not this dialog's job to poll or display. Modal
	// (shared/Modal.svelte) owns the shell: focus trap + return, and Escape/backdrop closing
	// when idle (`busy` during the single enqueue round trip). Tokens only; QA Cinémathèque.
	// Design: docs/design/writeback-one-pick-handoff.md, on writeback-cockpit-handoff.md.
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
		type RowStatus,
		cockpitChips,
		cockpitSelection,
		chipFits,
		decisionEntry,
		dialogGroup,
		type DialogGroup,
		isCockpitRow,
		isImageRow,
		isUnverifiable,
		readbackHint,
		pickedForOwner,
		rowClass,
		rowStatus,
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
	import type { ResolvedField, WritebackRequest } from '#lib/types.ts';
	import SourceChipRow from '../curation/SourceChipRow.svelte';
	import SourceImageTiles from '../curation/SourceImageTiles.svelte';
	import SourceRadioList from '../curation/SourceRadioList.svelte';

	let {
		fields,
		videoId,
		filePath,
		providers = [],
		onclose,
		onenqueued,
		writeback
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
		// Saves the choices and queues the write together; throws when neither happened.
		writeback: (id: number, req: WritebackRequest) => Promise<unknown>;
	} = $props();

	interface Row {
		field: ResolvedField;
		// Cockpit rows (isCockpitRow): the field's SourceChip model and the LOCAL staged pick the
		// chooser binds to (null: undecided, nothing chosen). Nothing hits the network until submit.
		chips: SourceChip[];
		stagedKey: string | null;
		stagedCustomValue: string;
		// Non-cockpit rows (merge) keep their seeded text `value`; for a cockpit row `value` is
		// unused and rowValue() reads the staged pick instead.
		value: string;
		// The value Holodex showed at open, chosen or not, so the undecided group's tier sort never moves a row mid-edit.
		originalValue: string;
		// Cockpit rows: the owner picked a chip in THIS dialog. Picking is the confirm — an
		// undecided row is written (and decided) only once touched. Never reset within a dialog
		// lifetime; Cancel is the undo.
		touched: boolean;
		// The source whose value this row opened already picked on, or null (HOLODEX-693).
		// Fixed at open, so the row keeps its group; `pickedLabel` goes on the first click.
		pickedSource: string | null;
		pickedLabel: boolean;
	}

	function seedRow(f: ResolvedField): Row {
		const chips = isCockpitRow(f) ? cockpitChips(f) : [];
		const picked = pickedForOwner(f, chips);
		const shownKey = picked?.key ?? (isCockpitRow(f) ? cockpitSelection(f, chips).key : null);
		const stagedKey = picked || f.decision?.standing ? shownKey : null;
		const stagedCustomValue = f.decision?.source === 'manual' ? (f.decision.manual_value ?? '') : '';
		const seed = isCockpitRow(f)
			? stagedValue(chips, { key: shownKey, custom: stagedCustomValue })
			: f.values.join(', ');
		return {
			field: f,
			chips: picked?.chips ?? chips,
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
	// in_sync snapshot, so the row's status and submit() can't disagree.
	function rowValue(row: Row): string {
		return isCockpitRow(row.field)
			? stagedValue(row.chips, { key: row.stagedKey, custom: row.stagedCustomValue })
			: row.value;
	}

	// True when the row's LIVE value already matches the file's own tag value —
	// "matches the file, nothing to write".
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
	// The choices Write will save: every row it touches whose pick is new.
	function rowDecision(row: Row) {
		return rowWillWrite(row) || rowDecisionOnly(row) ? decisionEntry(row.field, row.chips, stagedOf(row).staged) : null;
	}
	const newCount = $derived(rows.filter((r) => rowDecision(r) !== null).length);
	const summary = $derived.by(() => {
		if (newCount === 0) return '';
		const only = rows.filter(rowDecisionOnly);
		const kept = only.filter((r) => isWritable(r.field)).length;
		return [
			[writeCount, 'to the file'],
			[kept, 'kept as is'],
			[only.length - kept, 'in Holodex only']
		]
			.filter(([n]) => n)
			.map(([n, what]) => `${n} ${what}`)
			.join(', ');
	});
	const writeLabel = $derived(
		newCount > 0
			? writeCount > 0
				? 'Save and write'
				: 'Save'
			: writeCount > 0
				? `Write ${writeCount} field${writeCount === 1 ? '' : 's'}`
				: 'Write'
	);

	const STATUS: Record<RowStatus, { text: string; icon: 'write' | 'undecided' | 'file' | 'holodex' }> = {
		write: { text: 'Will write', icon: 'write' },
		undecided: { text: 'Not decided', icon: 'undecided' },
		keep: { text: 'Keeps file value', icon: 'file' },
		'on-file': { text: 'On file', icon: 'file' },
		holodex: { text: 'Holodex only', icon: 'holodex' },
		type: { text: 'Type a value', icon: 'undecided' }
	};
	const statusOf = (row: Row) => rowStatus(row.field, row.chips, rowValue(row), stagedOf(row));
	// Accent: Write will act on it. Muted: settled before the dialog opened.
	function statusTone(row: Row, status: RowStatus): string {
		if (status === 'write') return 'text-accent';
		if (status === 'holodex') return rowDecisionOnly(row) ? 'text-accent' : 'text-muted';
		return status === 'on-file' ? 'text-muted' : 'text-ink';
	}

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
	// (touched) and, if it differs from the file, will be written.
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

	const statusId = (row: Row) => `wb-status-${row.field.canonical}`;
	const pickedLabelId = (row: Row) => `wb-picked-${row.field.canonical}`;
	const describedby = (row: Row) => (row.pickedLabel ? `${statusId(row)} ${pickedLabelId(row)}` : statusId(row));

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
		return chipFits(shown, chooserPx || Infinity);
	};

	onMount(() => {
		// Focus the first control of the first row (the decided rows lead; with none, the first
		// undecided row — every chooser is mounted, HOLODEX-434): the checked or first chip of a
		// chip row, or a radio/textarea of a stacked list. With no rows at all, fall back to the
		// dialog itself (tabindex="-1").
		// Roving-tabindex chips (<button tabindex="-1">) are skipped by firstFocusable (handoff §6).
		const rows = [...(dialogEl?.querySelectorAll<HTMLElement>('[data-wb-rows]') ?? [])];
		const first = rows.map((r) => firstFocusable(r)).find(Boolean) ?? dialogEl;
		first?.focus();
	});

	// Escape is Modal's (document, bubble phase), so an open Custom chip input's own
	// stopPropagation (SourceChipRow) still wins.

	async function submit() {
		if (busy || (writeCount === 0 && newCount === 0)) return;
		busy = true;
		enqueueError = '';

		// One entry per written row (pure: writeEntry) — its staged value, the tag set row's
		// applied set, or a cleared row's tag delete (ADR-120 D4) — and one per new choice.
		const fields = rows.filter(rowWillWrite).map((r) => writeEntry(r.field, rowValue(r), stagedOf(r).staged));
		const decisions = rows.map(rowDecision).filter((d) => d !== null);

		try {
			await writeback(videoId, { decisions, fields });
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
			// (expired owner session, network drop, a duplicate of another video) saved nothing
			// and keeps the dialog open with the error inline — staged picks intact — rather than
			// vanishing silently.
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
		{:else if writeCount === 0}
			<!-- Only while true: a pick below that will write takes this line away. -->
			<p class="text-xs text-muted">Nothing to write - Up to date</p>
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
	<div class="flex flex-wrap items-center justify-end gap-x-3 gap-y-2 border-t border-rule px-4 py-3">
		<!-- R1.3: the write is fire-and-forget, the enqueue is not — a failed enqueue is the one
		     failure the dialog itself shows (a queued write's own outcome shows on the page). -->
		<p class="min-w-0 flex-1 text-xs {enqueueError && !busy ? 'text-warn' : 'text-muted'}" aria-live="polite">
			{busy ? 'Saving…' : enqueueError || summary}
		</p>
		<div class="flex gap-2">
			<button
				onclick={() => onclose()}
				disabled={busy}
				class="rounded-theme border border-rule px-3 py-1.5 text-sm text-ink hover:bg-bg disabled:opacity-60"
			>Cancel</button>
			<button
				onclick={submit}
				disabled={busy || (writeCount === 0 && newCount === 0)}
				class="rounded-theme bg-accent px-3 py-1.5 text-sm font-medium text-accent-ink hover:opacity-90 disabled:opacity-40"
			>
				{busy ? 'Saving…' : writeLabel}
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
	     the file is empty when it is merely unknown; the row still says "Will write"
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
				bind:stagedKey={row.stagedKey}
				disabled={busy}
				describedby={describedby(row)}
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
				describedby={describedby(row)}
				onstage={() => onStaged(row)}
			/>
		</div>
	{:else}
		<div class="mt-1" bind:clientWidth={chooserPx}>
			<SourceChipRow
				field={row.field}
				chips={row.chips}
				bind:stagedKey={row.stagedKey}
				bind:stagedCustomValue={row.stagedCustomValue}
				disabled={busy}
				baselinePlaceholder={notReadBack ? 'not read back' : undefined}
				describedby={describedby(row)}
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

{#snippet statusIcon(icon: 'write' | 'undecided' | 'file' | 'holodex')}
	<svg class="h-3.5 w-3.5 shrink-0" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
		{#if icon === 'write'}
			<path d="M14 3v5h5" /><path d="M5 11V5a2 2 0 012-2h7l5 5v11a2 2 0 01-2 2H7" /><path d="M3 16h9m-3-3l3 3-3 3" />
		{:else if icon === 'undecided'}
			<circle cx="12" cy="12" r="8" stroke-dasharray="4 3" />
		{:else if icon === 'file'}
			<path d="M14 3v5h5" /><path d="M17 21H7a2 2 0 01-2-2V5a2 2 0 012-2h7l5 5v11a2 2 0 01-2 2z" /><path d="M9 15l2 2 4-4" />
		{:else}
			<ellipse cx="12" cy="6" rx="7" ry="3" /><path d="M5 6v12c0 1.7 3.1 3 7 3s7-1.3 7-3V6" /><path d="M5 12c0 1.7 3.1 3 7 3s7-1.3 7-3" />
		{/if}
	</svg>
{/snippet}

{#snippet fieldRow(row: Row)}
	{@const writable = isWritable(row.field)}
	{@const cockpit = isCockpitRow(row.field)}
	{@const fileVal = fileCandidateValue(row.field)}
	{@const status = statusOf(row)}
	<!-- A row with choices names no source here: each choice names its own. -->
	{@const tag = cockpit ? null : sourceTag(row.field.winning_source)}
	<div data-wb-row={row.field.canonical}>
		<div class="mb-1 flex flex-wrap items-center gap-x-1.5">
			<span class="text-xs font-medium text-muted">{row.field.label}</span>
			{#if tag}
				<span class="text-[0.65rem] {tag.isProvider ? 'text-accent' : 'text-muted'}">·{tag.name}</span>
			{/if}
			{#if writable}
				<span class="text-[0.65rem] text-muted">→ {row.field.write_target}</span>
			{:else if cockpit}
				<!-- Which data can reach the file lives here, on every row (HOLODEX-216): unmapped
				     for this container, decidable here all the same. -->
				<span class="text-[0.65rem] text-muted">no file tag for this container</span>
			{/if}
			{#if row.pickedLabel}
				<span id={pickedLabelId(row)} class="text-[0.65rem] text-ink">picked for you</span>
			{/if}
			{#if status}
				<span id={statusId(row)} class="ml-auto inline-flex items-center gap-1 whitespace-nowrap text-xs {statusTone(row, status)}">
					{@render statusIcon(STATUS[status].icon)}{STATUS[status].text}
				</span>
			{/if}
		</div>

		{#if cockpit}
			<!-- The chooser is always mounted (HOLODEX-434), so a pick never unmounts the
			     radiogroup the owner is arrowing through. -->
			{@render chooser(row)}
		{:else if !writable}
			<p class="text-xs text-muted">
				{rowValue(row) || '—'}
				<span class="block">No file tag for this container — can't be written.</span>
			</p>
		{:else if rowMatchesFile(row)}
			<!-- Merge row whose seeded text equals the file value; a set row's status says so. -->
			<p class="text-xs text-muted">
				<span class="text-ink">{rowValue(row) || '—'}</span>
				{#if !status}<span>— matches the file</span>{/if}
			</p>
		{:else if isSetRow(row.field)}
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
{/snippet}
