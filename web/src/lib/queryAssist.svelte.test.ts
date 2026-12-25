import { describe, expect, it, vi } from 'vitest';
import type { QueryFieldInfo } from './query';

// §42.7 W2: inside person:( … ) the field suggestions are the Person fields, with coverage.
const fields: QueryFieldInfo[] = [
	{ field: 'tag', group: 'video' },
	{ field: 'age', group: 'person', kind: 'number', label: 'Age', known: 64, of: 100 },
	{ field: 'name', group: 'person', kind: 'text', label: 'Name', known: 0, of: 0 },
	{ field: 'notes', group: 'person', kind: 'text', label: 'Notes', owner_only: true },
	{ field: 'tag', group: 'person', label: 'Tag', known: 3, of: 12 },
	{ field: 'actors', group: 'library', kind: 'list', label: 'Actors' }
];
vi.mock('./api', () => ({
	api: {
		queryFields: vi.fn(async () => ({ fields })),
		parseQuery: vi.fn(async () => ({ ok: true, canonical: '' })),
		search: vi.fn(async () => ({ tags: [{ id: 1, name: 'm*a*s*h' }] })),
		queryPersonTags: vi.fn(async () => ({
			tags: [
				{ id: 2, name: 'story time', people_count: 9, aliases: [{ id: 2, alias: 'story-time' }] },
				{ id: 3, name: 'raconteur', people_count: 1, aliases: [{ id: 1, alias: 'storyteller' }] }
			]
		}))
	}
}));

const { QueryAssist } = await import('./queryAssist.svelte');

describe('QueryAssist inside a person bracket', () => {
	it('offers the Person fields, each with how often it is known', async () => {
		const a = new QueryAssist();
		const text = 'tag:x person:(a';
		a.update(text, text.length, true);
		await expect.poll(() => a.suggestions.map((s) => s.label)).toEqual(['age:']);
		expect(a.heading).toBe('Person fields');
		expect(a.suggestions[0]).toMatchObject({ sub: 'known for 64% of people', insert: 'age:', start: 14, end: 15 });
	});

	it('lists every Person field on an empty prefix, and nothing of the video ones', async () => {
		const a = new QueryAssist();
		const text = 'person:(age:<30 n';
		a.update(text, text.length, false);
		await expect.poll(() => a.suggestions.map((s) => s.label)).toEqual(['name:']);
		expect(a.suggestions[0].sub).toBeUndefined(); // no people to count
	});

	it('offers an owner-only Person field to the owner alone', async () => {
		const owner = new QueryAssist();
		owner.update('person:(no', 10, true);
		await expect.poll(() => owner.suggestions.map((s) => s.label)).toEqual(['notes:']);
		const visitor = new QueryAssist();
		visitor.update('person:(n', 9, false);
		await expect.poll(() => visitor.suggestions.map((s) => s.label)).toEqual(['name:']);
	});

	it('offers the video fields again after the bracket closes', async () => {
		const a = new QueryAssist();
		const text = 'person:(age:<30) ac';
		a.update(text, text.length, true);
		await expect.poll(() => a.suggestions.map((s) => s.label)).toEqual(['actors:']);
		expect(a.heading).toBe('Fields');
	});

	it('titles a Person field value with its label and lists no values', async () => {
		const a = new QueryAssist();
		const text = 'person:(age:';
		a.update(text, text.length, true);
		await expect.poll(() => a.heading).toBe('Age');
		expect(a.suggestions).toEqual([]);
	});
});

// §56 W1 (P0-15): `tag:` inside person:( … ) suggests the Tags people have.
describe("QueryAssist and a person's Tags", () => {
	it('offers tag among the Person fields', async () => {
		const a = new QueryAssist();
		a.update('person:(t', 9, false);
		await expect.poll(() => a.suggestions.map((s) => [s.label, s.sub])).toEqual([['tag:', 'known for 25% of people']]);
	});

	it('counts people, never videos, and says which alias matched', async () => {
		const { api } = await import('./api');
		const a = new QueryAssist();
		const text = 'person:(tag:sto';
		a.update(text, text.length, false);
		await expect.poll(() => a.suggestions.map((s) => [s.label, s.sub])).toEqual([
			['story time', '9 people'],
			['raconteur', 'alias: storyteller · 1 person']
		]);
		expect(a.heading).toBe('Tags');
		expect(api.queryPersonTags).toHaveBeenLastCalledWith('sto');
		expect(a.accept(text)).toEqual({ text: 'person:(tag:"story time" ', caret: 25 });
	});

	it('suggests before anything is typed, and videos\' Tags again outside', async () => {
		const { api } = await import('./api');
		const a = new QueryAssist();
		a.update('person:(tag:', 12, false);
		await expect.poll(() => a.suggestions.length).toBe(2);
		expect(api.queryPersonTags).toHaveBeenLastCalledWith('');
		const text = 'person:(tag:x) tag:m';
		a.update(text, text.length, false);
		await expect.poll(() => a.suggestions.map((s) => s.label)).toEqual(['m*a*s*h']);
	});
});

// §53.2 W1: a suggestion would replace a star pattern with one exact name.
describe('QueryAssist and star patterns', () => {
	it('quotes a suggested name with a real star, then clears once a star is typed', async () => {
		const a = new QueryAssist();
		a.update('tag:m', 5, false);
		await expect.poll(() => a.suggestions.map((s) => s.insert)).toEqual(['"m*a*s*h"']);
		a.update('tag:m*', 6, false);
		await expect.poll(() => a.suggestions).toEqual([]);
	});
});

// §57 W3 (P0-16): on the People page a tag query suggests the Tags people have with no
// bracket, and is parsed as the People list's.
describe('QueryAssist for the People list', () => {
	it('counts people for tag: and asks for the People parse', async () => {
		const { api } = await import('./api');
		const a = new QueryAssist();
		a.update('tag:sto', 7, true, true);
		await expect.poll(() => a.suggestions.map((s) => [s.label, s.sub])).toEqual([
			['story time', '9 people'],
			['raconteur', 'alias: storyteller · 1 person']
		]);
		await expect.poll(() => vi.mocked(api.parseQuery).mock.lastCall).toEqual(['tag:sto', false, true]);
		expect(a.accept('tag:sto', 0)?.text).toBe('tag:"story time" ');
	});
	it('leaves a video query as it was', async () => {
		const { api } = await import('./api');
		const a = new QueryAssist();
		a.update('tag:m', 5, true);
		await expect.poll(() => a.suggestions.map((s) => s.label)).toEqual(['m*a*s*h']);
		await expect.poll(() => vi.mocked(api.parseQuery).mock.lastCall).toEqual(['tag:m', false, false]);
	});
});
