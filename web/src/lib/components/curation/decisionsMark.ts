// Wording and state for the decisions-left mark (F91, docs/design/decisions-left-handoff.md):
// the card chip and the Media Table view's To decide cell say the same thing.
import type { VideoDecisions } from '#lib/types.ts';

/** What follows the link mark: the count, a check (linked and settled only), or nothing. */
export type DecisionsTail = { kind: 'count'; text: string } | { kind: 'check' } | { kind: 'none' };

export function decisionsTail(d: VideoDecisions): DecisionsTail {
	if (d.left > 0) return { kind: 'count', text: d.left >= 100 ? '99+' : String(d.left) };
	// A check only ever follows the link mark, so an unlinked video never reads as done.
	return d.link === 'linked' ? { kind: 'check' } : { kind: 'none' };
}

/** The accessible text: the card link's sr-only tail and the cell's title. */
export function decisionsLabel(d: VideoDecisions): string {
	const left = d.left === 1 ? '1 decision left' : `${d.left} decisions left`;
	switch (d.link) {
		case 'linked':
			return d.left > 0 ? `Linked, ${left}` : 'Linked, no decisions left';
		case 'dismissed':
			return d.left > 0 ? `No provider has this video, ${left}` : 'No provider has this video';
		default:
			return d.left > 0 ? `Not linked, ${left}` : 'Not linked';
	}
}
