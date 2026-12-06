// The studio card's loader (F94, HOLODEX-653) over the shared hover-card cache in
// hoverCard.svelte.ts — the sibling of person/personCard.svelte.ts. One request per
// studio per session; a failed request is not cached so the next hover retries.
import type { Studio, StudioCard } from '#lib/types.ts';
import { api } from '#lib/api.ts';
import { invalidateCard, loadCard, type CardLease } from './hoverCard.svelte.ts';

export function loadStudioCard(id: number): CardLease<StudioCard> {
	return loadCard(`studio:${id}`, (signal) => api.studioCard(id, signal));
}

/** Drop the cached card so the next open re-reads it. */
export function invalidateStudioCard(id: number): void {
	invalidateCard(`studio:${id}`);
}

/** The `Studio` shape `StudioLogoBox` draws, built from the card payload. */
export function cardStudio(card: StudioCard): Studio {
	return {
		id: card.id,
		ref: card.ref,
		name: card.display_name ?? card.name,
		logo_url: card.logo_url,
		icon_url: card.icon_url,
		image_halo: card.image_halo
	};
}
