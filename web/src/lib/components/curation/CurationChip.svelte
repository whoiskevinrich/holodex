<script lang="ts">
	// One value chip in a curated field (F30). Shows the value, its provenance, and
	// — for the owner — inline edit, remove (suppress), and a "don't write" toggle.
	// Owner controls are revealed on hover/focus to keep dense fields calm (they stay
	// in the DOM + focusable for keyboard/SR). Tokens only; QA Cinémathèque. Values render
	// as plain text (Svelte auto-escapes; never {@html}) per security condition C4.
	//
	// When `person` is supplied (actor/director fields), the value is a link to the
	// person page. Faces live in the page's dedicated People section, so the chip stays
	// text-only here to avoid showing the same cast twice in two treatments.
	import type { ResolvedValue } from '#lib/types.ts';
	import { valueLinkName, valueLinkTitle } from '#lib/valueLinks.ts';
	import { providers } from '#lib/providers.svelte.ts';
	import ProviderIcon from '../enrichment/ProviderIcon.svelte';

	let {
		item,
		isOwner,
		showRemove = true,
		showWriteToggle = true,
		person,
		href,
		fieldLabel = '',
		mark = '',
		radio,
		removed,
		onedit,
		onremove,
		ontogglewrite
	}: {
		item: ResolvedValue;
		isOwner: boolean;
		showRemove?: boolean;
		// Hide the "don't write" toggle for entities with no writeback (F37: a person has
		// no file, so `nowrite` has no referent on person merge fields).
		showWriteToggle?: boolean;
		person?: { id: number; headshot_version?: number };
		// The value's address (F101), on a plain chip: the whole chip is the link without the
		// owner's controls, and only its text beside them. `fieldLabel` names the attribute in it.
		href?: string;
		fieldLabel?: string;
		// The provider whose 12px icon this chip carries (HOLODEX-144, chip-row-provenance-handoff.md).
		// CurationFieldRow decides it for the whole row: set only in a mixed row, and only on a
		// provider value. Plain branch only — the radio chips keep their ·source text.
		mark?: string;
		// Pick-one (radio) mode for the F36 source-of-truth control (HOLODEX-112). When set, the
		// same chip shell renders as a role="radio" button led by a ● dot instead of the merge
		// ✕/edit controls — one shared vocabulary, a different *glyph* per selection model (replace
		// = pick one; merge = drop any). The parent radiogroup owns roving focus + arrow keys, so
		// it hands down the key/checked/tabindex and gets an onselect back. Selection reads via the
		// dot + aria-checked (+ accent border), never colour alone.
		// pending (HOLODEX-245): the checked chip is an RD6 implicit winner, not a standing
		// decision — rendered with a dashed ring + hollow dot instead of the filled decided look.
		// placeholder (HOLODEX-400): what an EMPTY value reads as in radio mode — the default
		// em-dash means "no value"; a field whose file tag is not read back passes "not read
		// back" so the baseline chip never claims the file is empty when it is merely unknown.
		radio?: {
			key: string;
			checked: boolean;
			tabindex: number;
			onselect: () => void;
			pending?: boolean;
			placeholder?: string;
		};
		// Removed mode (F30.3g, source-choices-restore-handoff.md): a value the owner removed,
		// drawn dashed and muted (not in effect) with one always-visible Restore. notSent adds the
		// `·not sent now` suffix for a removal no source sends any more.
		removed?: { notSent: boolean; onrestore: () => void };
		// Owner-only mutation handlers — optional, so a read-only reuse (isOwner={false}, e.g.
		// the F36 resolved chip) needs no no-op props. They are only invoked inside the isOwner
		// block, so an owner caller must still supply them.
		onedit?: (oldValue: string, newValue: string) => void;
		onremove?: (value: string) => void;
		ontogglewrite?: (value: string, noWrite: boolean) => void;
	} = $props();

	let editing = $state(false);
	let draft = $state('');

	// Provenance: providers read accented; the entity baseline (file for videos, record for
	// persons — F37 RD4) and manual read muted.
	const isProvider = $derived(
		item.sources.some((s) => s !== 'file' && s !== 'record' && s !== 'manual')
	);
	const provenance = $derived(item.manual ? 'manual' : item.sources.join(' + '));

	$effect(() => {
		if (mark) void providers.load();
	});

	function startEdit() {
		draft = item.value;
		editing = true;
	}
	function commitEdit() {
		const next = draft.trim();
		editing = false;
		if (next && next !== item.value) onedit?.(item.value, next);
	}
	function onEditKey(e: KeyboardEvent) {
		if (e.key === 'Enter') {
			e.preventDefault();
			commitEdit();
		} else if (e.key === 'Escape') {
			e.preventDefault();
			editing = false;
		}
	}

	// Hit-area padding keeps the tap target ~20px while the glyph stays 12px; the
	// negative margin absorbs the padding so chip layout doesn't shift.
	const ctrl = 'rounded p-1 -m-0.5 text-muted hover:text-accent focus-visible:text-accent';
	const focusRing = 'focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-accent';
</script>

{#snippet sourceMark()}
	{#if mark}
		<!-- Decorative: the chip's aria-label already names the source. -->
		<span class="inline-flex shrink-0" title={`from ${item.sources.join(' and ')}`}>
			<ProviderIcon name={mark} iconUrl={providers.iconUrl(mark)} size={12} decorative />
		</span>
	{/if}
{/snippet}

{#if removed}
	<!-- Removed chip (F30.3g): dashed = not in effect, a status — not an add affordance. Restore
	     is the chip's only action, so it stays visible on every device rather than hover-revealed. -->
	<span
		class="curation-chip inline-flex min-h-6 max-w-full items-center gap-1 rounded-full border border-dashed border-rule px-2 py-0.5 text-xs text-muted"
		aria-label={`${item.value}, removed${removed.notSent ? ', not sent by any source now' : ''}`}
	>
		<span class="truncate">{item.value}</span>
		{#if removed.notSent}
			<span class="shrink-0 text-[0.65rem]">·not sent now</span>
		{/if}
		<button type="button" data-restore onclick={removed.onrestore} aria-label={`Restore ${item.value}`} class="-my-1 -mr-1.5 ml-0 shrink-0 rounded p-1.5 text-muted hover:text-accent focus-visible:text-accent">
			<svg class="h-3 w-3" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"><path stroke-linecap="round" stroke-linejoin="round" d="M9 14l-4-4 4-4M5 10h11a4 4 0 010 8h-1"/></svg>
		</button>
	</span>
{:else if radio}
	{@const pending = radio.checked && !!radio.pending}
	<!-- Pick-one source chip (F36 / HOLODEX-112): the same shell as a merge chip, but led by a
	     ● radio dot and acting as the radiogroup's radio button. No per-chip edit/remove controls —
	     choosing a source is the only action here. Empty file baseline renders an em-dash.
	     `pending` (HOLODEX-245) marks the RD6 implicit-winner case — dashed ring + hollow dot,
	     so it reads as "would apply" rather than "you decided this". -->
	<button
		type="button"
		role="radio"
		data-seg={radio.key}
		aria-checked={radio.checked}
		tabindex={radio.tabindex}
		aria-label={`${item.value || radio.placeholder || 'no value'}, from ${provenance}${pending ? ', pending' : ''}`}
		title={item.value || undefined}
		onclick={radio.onselect}
		class="curation-chip inline-flex min-h-6 max-w-full items-center gap-1.5 rounded-full border px-2 py-0.5 text-xs focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-accent {radio.checked
			? `border-accent bg-surface-2 text-ink ${pending ? 'border-dashed' : ''}`
			: 'border-rule bg-surface-2 text-muted hover:text-ink'}"
	>
		<span
			class="h-2 w-2 shrink-0 rounded-full border {radio.checked
				? `border-accent ${pending ? '' : 'bg-accent'}`
				: 'border-current'}"
			aria-hidden="true"
		></span>
		<span class="max-w-[14rem] truncate {radio.checked ? 'text-ink' : ''}">{item.value || radio.placeholder || '—'}</span>
		<span class="{isProvider ? 'text-accent' : 'text-muted'} shrink-0 text-[0.65rem]"
			>·{provenance}{pending ? ', pending' : ''}</span
		>
	</button>
{:else if editing}
	<!-- svelte-ignore a11y_autofocus -->
	<input
		bind:value={draft}
		onkeydown={onEditKey}
		onblur={commitEdit}
		autofocus
		aria-label="Edit value"
		class="inline-block w-32 rounded-theme border border-rule bg-bg px-2 py-0.5 text-xs text-ink focus:outline-none focus:ring-1 focus:ring-accent"
	/>
{:else if href && !isOwner}
	<a
		{href}
		title={valueLinkTitle(item.value, fieldLabel)}
		aria-label={`${valueLinkName(item.value, fieldLabel)}${mark ? `, from ${provenance}` : ''}`}
		class="curation-chip group inline-flex min-h-6.5 items-center gap-1 rounded-full border border-rule bg-surface-2 px-2 py-0.5 text-xs text-ink hover:text-accent focus-visible:text-accent {focusRing}"
	>
		<span class="underline decoration-muted underline-offset-2 group-hover:decoration-accent group-focus-visible:decoration-accent">{item.value}</span>
		{@render sourceMark()}
	</a>
{:else}
	<span
		class="curation-chip inline-flex items-center gap-1 rounded-full border px-2 py-0.5 text-xs {isOwner && item.no_write
			? 'border-rule text-muted line-through opacity-70'
			: 'border-rule bg-surface-2 text-ink'}"
		aria-label={`${item.value}, from ${provenance}${isOwner && item.no_write ? ', not written to file' : ''}`}
	>
		{#if person}
			<a href={`/people/${person.id}`} class="hover:text-accent focus-visible:text-accent">{item.value}</a>
		{:else if href}
			<!-- The padding is a taller target; the margin keeps the chip's height. -->
			<a
				{href}
				title={valueLinkTitle(item.value, fieldLabel)}
				aria-label={valueLinkName(item.value, fieldLabel)}
				class="-my-1 rounded-theme py-1 underline decoration-muted underline-offset-2 hover:text-accent hover:decoration-accent focus-visible:text-accent focus-visible:decoration-accent {focusRing}"
				>{item.value}</a
			>
		{:else}
			<span>{item.value}</span>
		{/if}
		{@render sourceMark()}

		{#if isOwner}
			<!-- Controls reveal on hover/focus (.curation-actions in app.css) to reduce
			     per-chip density (critique #1); always shown on touch. -->
			<span class="curation-actions ml-0.5 inline-flex items-center gap-0.5">
				<button type="button" onclick={startEdit} aria-label={`Edit ${item.value}`} class={ctrl}>
					<svg class="h-3 w-3" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"><path stroke-linecap="round" stroke-linejoin="round" d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z"/></svg>
				</button>
				{#if showWriteToggle}
					<!-- "Don't write" toggle: a document glyph (distinct from the section's
					     download-arrow Write button); aria-pressed + the chip's strikethrough
					     carry the state. -->
					<button
						type="button"
						onclick={() => ontogglewrite?.(item.value, !item.no_write)}
						aria-pressed={item.no_write}
						title={item.no_write ? 'Include in file write' : "Don't write to file"}
						aria-label={item.no_write ? `Include ${item.value} in file write` : `Exclude ${item.value} from file write`}
						class={ctrl}
					>
						<svg class="h-3 w-3" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"><path stroke-linecap="round" stroke-linejoin="round" d="M9 13h6m-6 4h6m4 4H5a2 2 0 01-2-2V5a2 2 0 012-2h8l6 6v10a2 2 0 01-2 2z"/></svg>
					</button>
				{/if}
				{#if showRemove}
					<button type="button" onclick={() => onremove?.(item.value)} aria-label={`Remove ${item.value}`} class={ctrl}>
						<svg class="h-3 w-3" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"><path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12"/></svg>
					</button>
				{/if}
			</span>
		{/if}
	</span>
{/if}
