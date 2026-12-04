import { describe, expect, it } from 'vitest';
import { decisionsLabel, decisionsTail } from './decisionsMark';

// The handoff's state and accessibility tables (decisions-left-handoff.md, "Card chip" and
// "Accessibility notes").
describe('decisionsTail', () => {
	it.each([
		[{ left: 3, link: 'linked' }, { kind: 'count', text: '3' }],
		[{ left: 0, link: 'linked' }, { kind: 'check' }],
		[{ left: 0, link: 'unlinked' }, { kind: 'none' }],
		[{ left: 2, link: 'unlinked' }, { kind: 'count', text: '2' }],
		[{ left: 0, link: 'dismissed' }, { kind: 'none' }],
		[{ left: 1, link: 'dismissed' }, { kind: 'count', text: '1' }],
		[{ left: 99, link: 'linked' }, { kind: 'count', text: '99' }],
		[{ left: 100, link: 'linked' }, { kind: 'count', text: '99+' }]
	] as const)('%o → %o', (d, want) => {
		expect(decisionsTail(d)).toEqual(want);
	});
});

describe('decisionsLabel', () => {
	it.each([
		[{ left: 3, link: 'linked' }, 'Linked, 3 decisions left'],
		[{ left: 1, link: 'linked' }, 'Linked, 1 decision left'],
		[{ left: 0, link: 'linked' }, 'Linked, no decisions left'],
		[{ left: 0, link: 'unlinked' }, 'Not linked'],
		[{ left: 2, link: 'unlinked' }, 'Not linked, 2 decisions left'],
		[{ left: 0, link: 'dismissed' }, 'No provider has this video'],
		[{ left: 4, link: 'dismissed' }, 'No provider has this video, 4 decisions left'],
		[{ left: 120, link: 'linked' }, 'Linked, 120 decisions left']
	] as const)('%o → %s', (d, want) => {
		expect(decisionsLabel(d)).toBe(want);
	});
});
