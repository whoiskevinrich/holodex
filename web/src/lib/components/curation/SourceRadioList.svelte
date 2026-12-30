<script lang="ts">
	// Stacked full-width candidate rows for a `long_text` replace field (HOLODEX-400) — and,
	// in the writeback dialog, for any field whose candidate a chip would truncate
	// (HOLODEX-434, `stacksCandidates`). Lifted out of SourceEditModal's body so the writeback
	// dialog can embed the same chooser per row: one native radio row per SourceChip plus an
	// inline Custom textarea. Long values need their own line each — a chip row truncates the
	// very text being compared (HOLODEX-303). Selecting a row STAGES (binds `stagedKey` / `stagedCustomValue`); the
	// embedding component owns Confirm/Save. Tokens only; QA Cinémathèque.
	import type { AttachedSource, SourceChip } from '#lib/f36.ts';
	import type { ResolvedField } from '#lib/types.ts';
	import SourceValueClamp from './SourceValueClamp.svelte';

	let {
		field,
		chips,
		stagedKey = $bindable(),
		stagedCustomValue = $bindable(''),
		customEl = $bindable(null),
		disabled = false,
		baselineKey = 'file',
		baselinePlaceholder = 'No value',
		describedby,
		onstage,
		onrestore,
		restored = [],
		restoredNoun = '',
		onundo
	}: {
		field: ResolvedField;
		chips: SourceChip[];
		stagedKey: string | null;
		stagedCustomValue?: string;
		// The Custom textarea, so an embedder can focus it (SourceEditModal opening on Custom).
		customEl?: HTMLTextAreaElement | null;
		disabled?: boolean;
		baselineKey?: string;
		// What the baseline row reads as when its value is empty ("No value" by default; the
		// writeback dialog passes "Not read back from this file" for an ADR-093 field).
		baselinePlaceholder?: string;
		// Fires after every staged change (radio pick, Custom focus, Custom edit).
		onstage?: () => void;
		// Restore row on each attribute the owner added as a source (HOLODEX-706): gives it its
		// own row back. Absent (the writeback dialog) draws no button.
		onrestore?: (source: AttachedSource, chipIndex: number) => void;
		// The sources restored while this list is open, each leaving a line with Undo where it was.
		restored?: Array<AttachedSource & { at: number }>;
		restoredNoun?: string; // "people", for the line's "for all people"
		onundo?: (source: AttachedSource) => void;
		// The id of text that describes the group (the dialog's row status and "picked for you").
		describedby?: string;
	} = $props();

	// Radios share a name per field so the browser groups them; two chooser instances for
	// different fields on one page never collide.
	const name = $derived(`source-edit-${field.canonical}`);

	// onclick as well as onchange: clicking the ALREADY-checked radio fires no change event,
	// but that click still counts as the owner's own pick in the writeback dialog.
	function setStaged(key: string) {
		stagedKey = key;
		onstage?.();
	}
</script>

<fieldset class="space-y-2" {disabled} aria-describedby={describedby}>
	<legend class="sr-only">Source for {field.label}</legend>
	{#each chips as chip, i (chip.key)}
		{#each restored.filter((r) => Math.min(r.at, chips.length - 1) === i) as r (`${r.provider}#${r.key}`)}
			<div
				class="flex flex-wrap items-center gap-2 rounded-theme border border-dashed border-rule bg-surface-2 px-3 py-2 text-xs text-muted"
			>
				<span role="status">“{r.key}” has its own row again, for all {restoredNoun}.</span>
				<button
					type="button"
					data-undo={`${r.provider}#${r.key}`}
					onclick={() => onundo?.(r)}
					aria-label={`Undo: use ${r.key} from ${r.provider} as a source for ${field.label} again`}
					class="btn-accent ml-auto px-2 py-0.5"
				>
					Undo
				</button>
			</div>
		{/each}
		{#if chip.key === 'custom'}
			<label
				class="block rounded-theme border p-2 {stagedKey === 'custom'
					? 'border-accent bg-accent/10'
					: 'border-rule'}"
			>
				<span class="flex items-center gap-2">
					<input
						type="radio"
						{name}
						class="accent-accent"
						value="custom"
						checked={stagedKey === 'custom'}
						onchange={() => setStaged('custom')}
						onclick={() => setStaged('custom')}
					/>
					<span
						class="text-xs uppercase tracking-wide {stagedKey === 'custom' ? 'text-accent' : 'text-muted'}"
					>
						Custom
					</span>
				</span>
				<!-- value + oninput rather than bind:value, so `onstage` always observes the
				     already-updated literal on the same keystroke (handler order is not guaranteed
				     between a bind listener and a sibling oninput). -->
				<textarea
					bind:this={customEl}
					value={stagedCustomValue}
					onfocus={() => setStaged('custom')}
					oninput={(e) => {
						stagedCustomValue = e.currentTarget.value;
						onstage?.();
					}}
					rows={field.display === 'long_text' ? 5 : 2}
					placeholder={`Write a custom ${field.label.toLowerCase()}…`}
					class="mt-1 ml-6 block w-[calc(100%-1.5rem)] resize-none rounded-theme border border-rule bg-bg px-2 py-1 text-sm text-ink placeholder-muted focus:outline-none focus:ring-1 focus:ring-accent disabled:cursor-not-allowed"
				></textarea>
			</label>
		{:else}
			{@const value = chip.value.trim()}
			{@const attached = onrestore ? (chip.attached ?? []) : []}
			<!-- The buttons sit after the label, not in it: a click inside a label also picks its radio. -->
			<div class="relative">
			<label
				class="block cursor-pointer rounded-theme border p-2 {attached.length > 1 ? 'pb-10' : ''} {stagedKey === chip.key
					? 'border-accent bg-accent/10'
					: 'border-rule hover:bg-surface-2'}"
			>
				<span class="flex items-center gap-2 {attached.length === 1 ? 'min-h-5 pr-24' : ''}">
					<input
						type="radio"
						{name}
						class="accent-accent"
						value={chip.key}
						checked={stagedKey === chip.key}
						onchange={() => setStaged(chip.key)}
						onclick={() => setStaged(chip.key)}
					/>
					<span
						class="text-xs uppercase tracking-wide {stagedKey === chip.key ? 'text-accent' : 'text-muted'}"
					>
						{chip.labels.join(' + ')}
					</span>
				</span>
				<!-- Paragraph-length values clamp to four lines (SourceValueClamp, HOLODEX-417) so every
				     candidate — and whatever footer the embedder has — stays on screen together. -->
				<span class="mt-1 block pl-6 text-sm {value ? 'text-ink' : 'text-muted'}">
					{#if value}
						<SourceValueClamp text={value} label={chip.labels.join(' + ')} />
					{:else}
						{chip.key === baselineKey ? baselinePlaceholder : 'No value'}
					{/if}
				</span>
			</label>
			{#if attached.length}
				<!-- One button shares the label line; several need a line of their own. -->
				<div class="absolute right-2 flex flex-wrap justify-end gap-2 {attached.length > 1 ? 'bottom-2' : 'top-1'}">
					{#each attached as a (`${a.provider}#${a.key}`)}
						<button
							type="button"
							onclick={() => onrestore?.(a, i)}
							aria-label={`Restore row: give ${a.key} from ${a.provider} its own row again`}
							class="btn-ghost px-2 py-1 text-xs"
						>
							{attached.length > 1 ? `Restore “${a.key}”` : 'Restore row'}
						</button>
					{/each}
				</div>
			{/if}
			</div>
		{/if}
	{/each}
</fieldset>
