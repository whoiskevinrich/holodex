<script lang="ts">
	// The decisions-left mark (F91, docs/design/decisions-left-handoff.md): a link-state glyph,
	// then the count, a check (linked and settled) or nothing. `card` draws the chip chrome
	// over a poster; `cell` is bare for the Media Table view's To decide column. A fact, not a
	// control: it takes no pointer events and no focus, so a click on a card falls through to
	// its link. Glyphs are aria-hidden; the caller speaks decisionsLabel.
	import type { VideoDecisions } from '#lib/types.ts';
	import { decisionsLabel, decisionsTail } from './decisionsMark';

	let { decisions, variant }: { decisions: VideoDecisions; variant: 'card' | 'cell' } = $props();

	const tail = $derived(decisionsTail(decisions));
	const linked = $derived(decisions.link === 'linked');
</script>

<span
	class="decisions-mark pointer-events-none inline-flex items-center tabular-nums {variant === 'card'
		? 'gap-1 rounded-theme bg-black/70 px-1 py-[3px] text-xs leading-none'
		: 'gap-1.5 text-sm'}"
	title={variant === 'cell' ? decisionsLabel(decisions) : undefined}
	data-link={decisions.link}
>
	<svg
		viewBox="0 0 24 24"
		class="h-3 w-3 shrink-0 fill-none stroke-current {linked ? 'text-accent' : 'text-muted'}"
		stroke-width="2.5"
		stroke-linecap="round"
		stroke-linejoin="round"
		aria-hidden="true"
	>
		{#if decisions.link === 'linked'}
			<path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71" />
			<path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71" />
		{:else if decisions.link === 'dismissed'}
			<circle cx="12" cy="12" r="9" />
			<path d="M5.6 5.6 18.4 18.4" />
		{:else}
			<path d="m18.84 12.25 1.72-1.71a5 5 0 0 0-7.07-7.07l-1.72 1.71" />
			<path d="m5.17 11.75-1.71 1.71a5 5 0 0 0 7.07 7.07l1.71-1.71" />
			<path d="M8 2v3M2 8h3M16 19v3M19 16h3" />
		{/if}
	</svg>
	{#if tail.kind === 'count'}
		<!-- On a card the count is accent: work waiting. In the column it's ink, as Enriched's are. -->
		<span aria-hidden="true" class={variant === 'card' ? 'text-accent' : 'text-ink'}>{tail.text}</span>
	{:else if tail.kind === 'check' && variant === 'card'}
		<svg
			viewBox="0 0 24 24"
			class="h-3 w-3 shrink-0 fill-none stroke-current text-ink"
			stroke-width="3"
			stroke-linecap="round"
			stroke-linejoin="round"
			aria-hidden="true"
		>
			<path d="M20 6 9 17l-5-5" />
		</svg>
	{:else if variant === 'cell'}
		<!-- A column of numbers never shows a check: 0 in muted, as Enriched's 0 is. -->
		<span aria-hidden="true" class="text-muted">0</span>
	{/if}
	{#if variant === 'cell'}<span class="sr-only">{decisionsLabel(decisions)}</span>{/if}
</span>
