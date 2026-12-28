<script lang="ts">
	// The Tier-2 chip row as a staged, embeddable radiogroup (HOLODEX-400). Lifted from
	// SourceBadge's expanded state so the writeback dialog can render one chooser per row
	// without re-implementing the roving-tabindex / Custom-draft machinery. Selecting a chip
	// STAGES (binds `stagedKey` / `stagedCustomValue`) and never commits — the owner of this
	// component decides what Confirm is (SourceBadge's Confirm button; the dialog's Write
	// button). SourceBadge itself still carries its own copy of this markup for now — folding
	// it onto this component is a follow-up, not part of HOLODEX-400.
	//
	// Keyboard: arrow keys move focus AND stage within the group; Space/Enter stage the
	// focused chip; Escape inside the open Custom input cancels just the input and stops
	// propagating, so an enclosing dialog's own Escape handler does not fire on the same
	// keystroke (handoff §6). Tokens only; QA Cinémathèque.
	import { tick } from 'svelte';
	import { chipToResolvedValue, type SourceChip } from '#lib/f36.ts';
	import type { ResolvedField } from '#lib/types.ts';
	import CurationChip from './CurationChip.svelte';

	let {
		field,
		chips,
		stagedKey = $bindable(),
		stagedCustomValue = $bindable(''),
		disabled = false,
		baselineKey = 'file',
		baselinePlaceholder,
		describedby,
		onstage
	}: {
		field: ResolvedField;
		chips: SourceChip[];
		// null: nothing chosen yet, so no chip is checked and Tab lands on the first one.
		stagedKey: string | null;
		stagedCustomValue?: string;
		disabled?: boolean;
		baselineKey?: string;
		// What the baseline chip reads as when its value is empty. Default (undefined) is
		// CurationChip's em-dash, "no value"; the writeback dialog passes "not read back" for a
		// field whose file tag is written but never read back (ADR-093), so the chip never
		// claims the file is empty when it is merely unknown.
		baselinePlaceholder?: string;
		// Fires after every staged change (chip, arrow key, typing in Custom) so an
		// embedding row can react — the dialog promotes a matching row to will-write here.
		onstage?: () => void;
		// The id of text that describes the group (the dialog's row status and "picked for you").
		describedby?: string;
	} = $props();

	let editing = $state(false); // Custom inline input open
	let draft = $state('');
	// The pick to put back when the Custom input is cancelled or left empty.
	let before: { key: string | null; value: string } = { key: null, value: '' };
	let groupEl = $state<HTMLElement | null>(null);
	const tabKey = $derived(chips.some((c) => c.key === stagedKey) ? stagedKey : chips[0]?.key);

	function focusChip(key: string) {
		groupEl?.querySelector<HTMLElement>(`[data-seg="${key}"]`)?.focus();
	}

	function setStaged(key: string) {
		stagedKey = key;
		onstage?.();
	}

	// Stage a chip now (click / Space / Enter) — never commits. The Custom chip opens the
	// inline input instead; what is typed there is staged as it is typed.
	function stage(chip: SourceChip) {
		if (disabled) return;
		if (chip.key === 'custom') {
			startCustom();
			return;
		}
		setStaged(chip.key);
	}

	function startCustom() {
		draft = stagedKey === 'custom' ? stagedCustomValue : (field.decision?.manual_value ?? field.values[0] ?? '');
		before = { key: stagedKey, value: stagedCustomValue };
		editing = true;
		stageDraft();
	}
	function stageDraft() {
		stagedCustomValue = draft;
		setStaged('custom');
	}
	function restorePick() {
		stagedCustomValue = before.value;
		stagedKey = before.key;
	}
	function commitCustomDraft() {
		if (!editing) return; // the input's own unmount also blurs it
		editing = false;
		if (!draft.trim()) restorePick();
		else stagedCustomValue = draft.trim();
	}
	async function cancelCustomEdit() {
		editing = false;
		restorePick();
		await tick(); // let the chip button re-render before moving focus back onto it (a11y)
		focusChip('custom');
	}
	async function onCustomKey(e: KeyboardEvent) {
		if (e.key === 'Enter') {
			e.preventDefault();
			commitCustomDraft();
			// The input unmounts on commit; keep keyboard focus in the group. Only on the
			// Enter path — a blur-commit must never pull focus back from wherever it went.
			await tick();
			focusChip('custom');
		} else if (e.key === 'Escape') {
			// Cancel just the input. stopPropagation keeps the keystroke from reaching an
			// enclosing dialog's Escape handler (first Escape closes the editor, second the dialog).
			e.preventDefault();
			e.stopPropagation();
			cancelCustomEdit();
		}
	}

	// Roving radiogroup arrow keys move focus AND stage. Space/Enter stage the focused chip.
	function onGroupKey(e: KeyboardEvent) {
		if (disabled) return;
		const focused = (e.target as HTMLElement | null)?.closest?.('[data-seg]') as HTMLElement | null;
		const i = chips.findIndex((c) => c.key === focused?.dataset.seg);
		if (i < 0) return; // key came from the inline input (no data-seg) — leave it alone
		const n = chips.length;
		const delta =
			e.key === 'ArrowRight' || e.key === 'ArrowDown' ? 1 : e.key === 'ArrowLeft' || e.key === 'ArrowUp' ? -1 : 0;
		if (delta) {
			e.preventDefault();
			const target = chips[(i + delta + n) % n];
			focusChip(target.key);
			stage(target);
		} else if (e.key === ' ' || e.key === 'Enter') {
			e.preventDefault();
			stage(chips[i]);
		}
	}
</script>

<!-- Roving-tabindex radiogroup — identical shell to SourceBadge's expanded row (CurationChip's
     radio mode); selecting a chip stages, it never commits. -->
<div
	bind:this={groupEl}
	role="radiogroup"
	aria-label={`Source of truth for ${field.label}`}
	aria-describedby={describedby}
	aria-disabled={disabled}
	tabindex={-1}
	class="flex flex-wrap items-center gap-1.5"
	class:pointer-events-none={disabled}
	onkeydown={onGroupKey}
>
	{#each chips as chip (chip.key)}
		{#if chip.key === 'custom'}
			{#if editing}
				<!-- svelte-ignore a11y_autofocus -->
				<input
					bind:value={draft}
					oninput={stageDraft}
					onkeydown={onCustomKey}
					onblur={commitCustomDraft}
					autofocus
					{disabled}
					aria-label={`Custom value for ${field.label}`}
					placeholder="Custom value…"
					class="min-h-6 w-32 rounded-full border border-accent bg-bg px-2 py-0.5 text-xs text-ink placeholder-muted focus:outline-none focus:ring-1 focus:ring-accent"
				/>
			{:else if stagedKey === 'custom' || chip.value}
				<!-- Staged/decided manual literal: a value chip (·manual) that re-opens the editor. -->
				<CurationChip
					item={stagedKey === 'custom'
						? { value: stagedCustomValue, sources: ['manual'], manual: true }
						: chipToResolvedValue(chip)}
					isOwner={false}
					radio={{
						key: 'custom',
						checked: stagedKey === 'custom',
						tabindex: tabKey === 'custom' ? 0 : -1,
						onselect: () => stage(chip)
					}}
				/>
			{:else}
				<!-- Opener: choosing it opens the inline input; on commit it becomes the chip above. -->
				<button
					type="button"
					role="radio"
					data-seg="custom"
					aria-checked={stagedKey === 'custom'}
					tabindex={tabKey === 'custom' ? 0 : -1}
					aria-label={`Set a custom value for ${field.label}`}
					{disabled}
					onclick={() => stage(chip)}
					class="curation-chip inline-flex min-h-6 items-center gap-1.5 rounded-full border border-rule bg-surface-2 px-2 py-0.5 text-xs text-muted hover:text-ink focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-accent"
				>
					<svg class="h-3 w-3 shrink-0" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true">
						<path stroke-linecap="round" stroke-linejoin="round" d="M12 5v14M5 12h14" />
					</svg>
					Custom
				</button>
			{/if}
		{:else if chip.key === 'none'}
			<!-- The Remove choice (HOLODEX-659, writebackCockpit.cockpitChips): a value-less radio,
			     always last and set off from the value chips by a hairline, labelled with the page
			     pill's verb and × so one action reads the same on both surfaces. -->
			<span class="mx-0.5 h-4 w-px bg-rule" aria-hidden="true"></span>
			<button
				type="button"
				role="radio"
				data-seg="none"
				aria-checked={stagedKey === 'none'}
				tabindex={tabKey === 'none' ? 0 : -1}
				aria-label={`Remove ${field.label.toLowerCase()}`}
				{disabled}
				onclick={() => stage(chip)}
				class="curation-chip inline-flex min-h-6 items-center gap-1 rounded-full border bg-surface-2 px-2 py-0.5 text-xs focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-accent {stagedKey ===
				'none'
					? 'border-accent text-accent'
					: 'border-rule text-muted hover:text-ink'}"
			>
				<svg class="h-3 w-3 shrink-0" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true">
					<path stroke-linecap="round" stroke-linejoin="round" d="M6 6l12 12M18 6L6 18" />
				</svg>
				Remove
			</button>
		{:else}
			<CurationChip
				item={chipToResolvedValue(chip)}
				isOwner={false}
				radio={{
					key: chip.key,
					checked: stagedKey === chip.key,
					tabindex: tabKey === chip.key ? 0 : -1,
					onselect: () => stage(chip),
					placeholder: chip.key === baselineKey ? baselinePlaceholder : undefined
				}}
			/>
		{/if}
	{/each}
</div>
