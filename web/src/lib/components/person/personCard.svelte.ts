// The person card's loader (F68, HOLODEX-431) over the shared hover-card cache in
// entity/hoverCard.svelte.ts (F94 lifted the latch, timers, placement and cache
// there so person and studio cards share one implementation). One request per
// person per session; a failed request is not cached so the next hover retries.
import type { PersonCard } from '#lib/types.ts';
import { api } from '#lib/api.ts';
import { invalidateCard, loadCard, type CardLease as Lease } from '#lib/components/entity/hoverCard.svelte.ts';

export type CardLease = Lease<PersonCard>;

export function loadPersonCard(id: number): CardLease {
	return loadCard(`person:${id}`, (signal) => api.personCard(id, signal));
}

/** After the ring refreshed the person (F65.8), the next open must re-read. */
export function invalidatePersonCard(id: number): void {
	invalidateCard(`person:${id}`);
}
