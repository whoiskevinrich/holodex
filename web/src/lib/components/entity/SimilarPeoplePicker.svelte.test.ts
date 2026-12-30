import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { userEvent } from 'vitest/browser';
import type { Person } from '#lib/types.ts';
import SimilarPeoplePicker from './SimilarPeoplePicker.svelte';

// F99 (testing-strategy §61): the add dialog of a person's "Similar to" section.
const { api } = vi.hoisted(() => ({ api: { search: vi.fn() } }));
vi.mock('#lib/api.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/api.ts')>()),
	api
}));

const person = (id: number, name: string, video_count?: number, display_name?: string) =>
	({ id, ref: `person:${id}`, name, video_count, display_name }) as Person;
const self = person(1, 'Mara Harlan', 9);
const harriet = person(2, 'Harriet Sloan', 12);
const june = person(3, 'June Harlow', 3);
const wes = person(4, 'W. Hartigan', 1, 'Wes Hartigan');
const hidden = person(5, 'Harold Hidden');

// Renders the dialog over a list that add and remove really change, as the page would.
async function mount(start: Person[] = [june]) {
	let people = start;
	const add = vi.fn(async (p: Person) => {
		people = [...people, p];
		await screen.rerender({ people });
	});
	const remove = vi.fn(async (p: Person) => {
		people = people.filter((x) => x.id !== p.id);
		await screen.rerender({ people });
	});
	const onclose = vi.fn();
	const screen = await render(SimilarPeoplePicker, {
		personId: 1, personName: 'Mara Harlan', people, busyKey: null as string | null, add, remove, onclose
	});
	return { screen, add, remove, onclose, input: screen.getByRole('combobox') };
}
const options = (c: HTMLElement) => [...c.querySelectorAll('[role=option]')].map((o) => o.textContent?.trim().replace(/\s+/g, ' '));

beforeEach(() => {
	api.search.mockReset();
	api.search.mockResolvedValue({ people: [self, harriet, june, wes, hidden] });
});

describe('SimilarPeoplePicker', () => {
	it('opens on the search box, under the title and a chip for each person linked', async () => {
		const { screen, input } = await mount();
		await expect.element(screen.getByRole('dialog', { name: 'Similar to Mara Harlan' })).toBeInTheDocument();
		await expect.element(input).toHaveFocus();
		await expect.element(screen.getByRole('button', { name: 'Remove June Harlow' })).toBeInTheDocument();
		await expect.element(screen.getByText('Type at least two characters to search.')).toBeInTheDocument();
		await input.fill('h');
		await new Promise((r) => setTimeout(r, 400));
		expect(api.search).not.toHaveBeenCalled();
	});

	it('lists everyone but this person and people with nothing to watch', async () => {
		const { screen, input } = await mount();
		await input.fill('har');
		await expect.element(screen.getByText('Searching…')).toBeInTheDocument();
		await expect.element(screen.getByText('3 matches')).toBeInTheDocument();
		expect(api.search).toHaveBeenCalledWith('har', undefined, 50); // the people left out count against it
		expect(options(screen.container)).toEqual(['Harriet Sloan 12 videos', 'June Harlow Linked', 'Wes Hartigan 1 video']);
		const linked = screen.getByRole('option', { name: /June/ });
		await expect.element(linked).toHaveAttribute('aria-disabled', 'true');
		await expect.element(screen.getByRole('option', { name: /Harriet/ })).toHaveAttribute('aria-disabled', 'false');
	});

	it('adds by keyboard and stays open for another; a linked person does nothing', async () => {
		const { screen, input, add } = await mount();
		await input.fill('har');
		await expect.element(screen.getByText('3 matches')).toBeInTheDocument();
		await userEvent.keyboard('{Enter}');
		await expect.element(screen.getByRole('button', { name: 'Remove Harriet Sloan' })).toBeInTheDocument();
		await expect.element(input).toHaveValue('har');
		await userEvent.keyboard('{ArrowDown}{ArrowDown}');
		await expect.element(screen.getByRole('option', { name: /June/ })).toHaveFocus();
		await userEvent.keyboard('{Enter}');
		await userEvent.keyboard('{ArrowDown}{Enter}');
		await expect.element(screen.getByRole('button', { name: 'Remove Wes Hartigan' })).toBeInTheDocument();
		expect(add.mock.calls.map(([p]) => p.id)).toEqual([2, 4]);
	});

	it('leaves the highlight alone when results appear under a resting pointer, until it moves', async () => {
		const { screen, input, add } = await mount();
		const harrietRow = screen.getByRole('option', { name: /Harriet/ });
		const wesRow = screen.getByRole('option', { name: /Wes/ });
		await input.fill('har');
		await wesRow.hover();
		await expect.element(wesRow).toHaveAttribute('aria-selected', 'true');

		// The pointer stays put while the rows go and come back beneath it.
		await input.fill('');
		await expect.element(wesRow).not.toBeInTheDocument();
		const entered = new Promise<string | null>((resolve) =>
			screen.container.addEventListener('mouseover', (e) => {
				const row = (e.target as Element).closest('[role=option]');
				if (row) resolve(row.textContent);
			})
		);
		await input.fill('har');
		expect(await entered).toContain('Wes Hartigan');
		await expect.element(harrietRow).toHaveAttribute('aria-selected', 'true');
		await userEvent.keyboard('{Enter}');
		await expect.element(screen.getByRole('button', { name: 'Remove Harriet Sloan' })).toBeInTheDocument();
		expect(add.mock.calls.map(([p]) => p.id)).toEqual([2]);

		await wesRow.hover({ position: { x: 5, y: 5 } });
		await expect.element(wesRow).toHaveAttribute('aria-selected', 'true');
	});

	it('says when nothing matches, and offers nobody new', async () => {
		api.search.mockResolvedValue({ people: [self, hidden] });
		const { screen, input } = await mount();
		await input.fill('har');
		await expect.element(screen.getByText('No matches for "har".')).toBeInTheDocument();
		expect(options(screen.container)).toEqual([]);
	});

	it('shows why an add or a remove failed, changing nothing else', async () => {
		const { screen, input, add, remove } = await mount();
		await input.fill('har');
		add.mockRejectedValueOnce(new Error('person not found'));
		await screen.getByRole('option', { name: /Harriet/ }).click();
		await expect.element(screen.getByText('person not found')).toHaveClass('text-warn');
		await expect.element(screen.getByText('3 matches')).toBeInTheDocument();
		await expect.element(screen.getByRole('button', { name: 'Remove Harriet Sloan' })).not.toBeInTheDocument();

		remove.mockRejectedValueOnce(new Error('people are not linked'));
		await screen.getByRole('button', { name: 'Remove June Harlow' }).click();
		await expect.element(screen.getByText('people are not linked')).toBeInTheDocument();
		await expect.element(screen.getByText('person not found')).not.toBeInTheDocument();
		await expect.element(screen.getByRole('button', { name: 'Remove June Harlow' })).toBeInTheDocument();
	});

	it("removes with a chip's ×, and focus returns to the search", async () => {
		const { screen, input, remove } = await mount();
		await screen.getByRole('button', { name: 'Remove June Harlow' }).click();
		await expect.element(screen.getByRole('button', { name: 'Remove June Harlow' })).not.toBeInTheDocument();
		expect(remove.mock.calls[0][0].id).toBe(3);
		await expect.element(input).toHaveFocus();
	});

	it('takes no second write while one is running', async () => {
		const { screen, input, add } = await mount();
		await screen.rerender({ busyKey: '2:undefined' });
		await input.fill('har');
		await expect.element(screen.getByText('Harriet Sloan…')).toBeInTheDocument();
		await screen.getByRole('option', { name: /Wes/ }).click({ force: true });
		expect(add).not.toHaveBeenCalled();
		await expect.element(screen.getByRole('button', { name: 'Remove June Harlow' })).toBeDisabled();
	});

	it('closes on Escape', async () => {
		const { onclose } = await mount();
		await userEvent.keyboard('{Escape}');
		expect(onclose).toHaveBeenCalledTimes(1);
	});
});
