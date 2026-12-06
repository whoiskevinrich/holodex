<script lang="ts">
	// StudioLinkChip (F94, HOLODEX-653): the studio hover card's only mount, the sibling
	// of person/PersonLinkChip. A thin shell over EntityHoverChip, which owns the
	// transparent wrapper (the consumer keeps its own <a>), timers, focus, the
	// app-wide single-open latch and placement; this file supplies the studio's
	// cached fetch and its card.
	import type { Snippet } from 'svelte';
	import EntityHoverChip from './EntityHoverChip.svelte';
	import StudioHoverCard from './StudioHoverCard.svelte';
	import { loadStudioCard } from './studioCard';

	let {
		id,
		name,
		wrapClass = 'relative inline-block',
		children
	}: {
		id: number;
		/** Drawn on the card while its payload loads. */
		name: string;
		/** `relative inline-block` for an inline chip; a block consumer passes `relative block`. */
		wrapClass?: string;
		/** The consumer's own `<a href="/studios/{id}">` — the trigger. */
		children: Snippet;
	} = $props();
</script>

<EntityHoverChip key={`studio:${id}`} load={() => loadStudioCard(id)} {wrapClass} {children}>
	{#snippet card(payload, cardId)}
		<StudioHoverCard {id} {name} card={payload} {cardId} />
	{/snippet}
</EntityHoverChip>
