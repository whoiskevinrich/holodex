import { describe, expect, it, vi } from 'vitest';
import { createRawSnippet } from 'svelte';
import { render } from 'vitest-browser-svelte';
import '../../../app.css';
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

// F99 D3 (testing-strategy §60): one row, and a chevron only when there is more. Tiles are 80px
// with a 12px gap, so five need 448px.
describe('PeopleGrid oneRow', () => {
	const add = createRawSnippet(() => ({ render: () => '<button>Add person</button>' }));
	const names = (c: HTMLElement) => [...c.querySelectorAll('li a')].map((a) => a.getAttribute('title'));
	const tops = (c: HTMLElement) => new Set([...c.querySelectorAll('li')].map((li) => li.getBoundingClientRect().top)).size;
	const more = { name: 'Show all similar people' };
	const fewer = { name: 'Show fewer similar people' };

	async function mount(n: number, width: number, extra = {}) {
		const screen = await render(PeopleGrid, { title: 'Similar to Ana', people: people(n), oneRow: 'similar people', ...extra });
		screen.container.style.width = `${width}px`;
		return screen;
	}

	it('has no chevron when everyone fits', async () => {
		const { container } = await mount(5, 448);
		await expect.poll(() => names(container).length).toBe(5);
		expect(tops(container)).toBe(1);
		expect(container.querySelector('button')).toBeNull();
	});

	it('opens and closes the rest, keeping focus on the chevron', async () => {
		const screen = await mount(6, 448);
		const chevron = screen.getByRole('button', more);
		await expect.element(chevron).toHaveAttribute('aria-expanded', 'false');
		await expect.poll(() => names(screen.container).length).toBe(5);
		expect(tops(screen.container)).toBe(1);

		await chevron.click();
		await expect.element(screen.getByRole('button', fewer)).toHaveAttribute('aria-expanded', 'true');
		await expect.element(screen.getByRole('button', fewer)).toHaveFocus();
		await expect.poll(() => names(screen.container).length).toBe(6);

		await screen.getByRole('button', fewer).click();
		await expect.element(chevron).toHaveFocus();
		await expect.poll(() => names(screen.container).length).toBe(5);
	});

	it('keeps the add control in the first row', async () => {
		const screen = await mount(5, 448, { isOwner: true, add });
		await expect.element(screen.getByRole('button', more)).toBeInTheDocument();
		await expect.poll(() => names(screen.container).length).toBe(4);
		expect(tops(screen.container)).toBe(1);
		await expect.element(screen.getByRole('button', { name: 'Add person' })).toBeInTheDocument();
	});

	it('works out the row again when the width changes', async () => {
		const { container } = await mount(6, 448);
		await expect.poll(() => names(container).length).toBe(5);
		container.style.width = '360px';
		await expect.poll(() => names(container).length).toBe(4);
		container.style.width = '540px';
		await expect.poll(() => names(container).length).toBe(6);
		expect(container.querySelector('button')).toBeNull();
	});

	it("gives a visitor no controls and nothing at all with nobody", async () => {
		const some = await mount(2, 448, { isOwner: false, add, onRemove: vi.fn() });
		expect(some.container.querySelector('button')).toBeNull();
		some.unmount();
		const none = await mount(0, 448, { isOwner: false, add });
		expect(none.container.textContent?.trim()).toBe('');
	});
});
