import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import type { Person } from '#lib/types.ts';
import PeopleGrid from './PeopleGrid.svelte';

// F97 D3 (testing-strategy §55): the tag page's capped People section.
const people = (n: number) =>
	Array.from({ length: n }, (_, i) => ({ id: i + 1, ref: `person:${i + 1}`, name: `Person ${i + 1}` }) as Person);
const tiles = (c: HTMLElement) => c.querySelectorAll('li').length;

describe('PeopleGrid limit', () => {
	it('shows the first 24, then everyone, with focus on the first one revealed', async () => {
		const screen = await render(PeopleGrid, { title: 'People', people: people(30), limit: 24 });
		expect(tiles(screen.container)).toBe(24);

		await screen.getByRole('button', { name: 'Show all 30' }).click();
		expect(tiles(screen.container)).toBe(30);
		await expect.poll(() => document.activeElement?.getAttribute('href')).toBe('/people/25');
		expect(screen.container.querySelector('button')).toBeNull(); // no "show less"
	});

	it('has no button at the limit or without one', async () => {
		const at = await render(PeopleGrid, { title: 'People', people: people(24), limit: 24 });
		expect(at.container.querySelector('button')).toBeNull();
		at.unmount();
		const none = await render(PeopleGrid, { title: 'People', people: people(30) });
		expect(tiles(none.container)).toBe(30);
		expect(none.container.querySelector('button')).toBeNull();
	});
});
