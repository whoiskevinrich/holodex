<script lang="ts">
	// PersonLinkChip (F68, HOLODEX-431): the one person-link component, and the only
	// mount point of PersonHoverCard. A thin shell over entity/EntityHoverChip (F94),
	// which owns the transparent wrapper, timers, focus, single-open latch and
	// placement; this file supplies the person's cached fetch and its card.
	import type { Snippet } from 'svelte';
	import EntityHoverChip from '#lib/components/entity/EntityHoverChip.svelte';
	import PersonHoverCard from './PersonHoverCard.svelte';
	import { loadPersonCard } from './personCard.svelte';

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
		/** The consumer's own `<a href="/people/{id}">` — the trigger. */
		children: Snippet;
	} = $props();
</script>

<EntityHoverChip key={`person:${id}`} load={() => loadPersonCard(id)} {wrapClass} {children}>
	{#snippet card(payload, cardId)}
		<PersonHoverCard {id} {name} card={payload} {cardId} />
	{/snippet}
</EntityHoverChip>
