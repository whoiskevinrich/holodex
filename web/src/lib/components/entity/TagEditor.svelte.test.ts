import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { userEvent } from 'vitest/browser';
import { ApiError } from '#lib/api.ts';
import type { EntityRef, Tag } from '#lib/types.ts';
import TagEditor from './TagEditor.svelte';

// F97 (testing-strategy §55): the tag chips and add form the video and person pages share.

const { api } = vi.hoisted(() => ({ api: { nearMiss: vi.fn(), search: vi.fn() } }));
vi.mock('#lib/api.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/api.ts')>()),
	api
}));

const tag = (id: number, name = `tag ${id}`): Tag => ({ id, ref: `tag:${id}`, name }) as Tag;
const some = (n: number) => Array.from({ length: n }, (_, i) => tag(i + 1));

// Renders the editor over a list that attach and detach really change, as a page would.
async function mount(start: Tag[], extra: { isOwner?: boolean; limit?: number; removedText?: (name: string) => string } = {}) {
	let tags = start;
	const attach = vi.fn(async (_: number, name: string) => {
		const added = tags.find((t) => t.name === name) ?? tag(100 + tags.length, name);
		if (!tags.includes(added)) tags = [...tags, added];
		return { tag: added };
	});
	const detach = vi.fn(async (_: number, id: number) => {
		tags = tags.filter((t) => t.id !== id);
	});
	const onchanged = vi.fn(async () => screen.rerender({ tags }));
	const screen = await render(TagEditor, {
		entityId: 7,
		tags,
		isOwner: true,
		attach,
		detach,
		onchanged,
		...extra
	});
	const chips = () => [...screen.container.querySelectorAll('a[href^="/tags/"]')].map((a) => a.textContent!.trim());
	return { screen, attach, detach, onchanged, chips };
}

beforeEach(() => {
	api.nearMiss.mockReset().mockResolvedValue({ near_miss: null });
	api.search.mockReset().mockResolvedValue({ tags: [] });
});

describe('TagEditor', () => {
	it('gives a visitor plain linked chips and no controls', async () => {
		const { screen, chips } = await mount(some(2), { isOwner: false });
		expect(chips()).toEqual(['tag 1', 'tag 2']);
		expect(screen.container.querySelector('button')).toBeNull();
	});

	it('adds a tag, keeps the form open for the next, and Done returns focus', async () => {
		const { screen, attach, chips } = await mount(some(1));
		await screen.getByRole('button', { name: '+ Add tag' }).click();
		const input = screen.getByRole('combobox', { name: 'Add a tag' });
		await expect.element(input).toHaveFocus();
		await userEvent.type(input, 'comedian{Enter}');

		await vi.waitFor(() => expect(chips()).toEqual(['tag 1', 'comedian']));
		expect(attach).toHaveBeenCalledWith(7, 'comedian');
		await expect.element(input).toHaveValue('');

		await screen.getByRole('button', { name: 'Done' }).click();
		await expect.element(screen.getByRole('button', { name: '+ Add tag' })).toHaveFocus();
	});

	it('says why a name was refused and keeps the text', async () => {
		const { screen, attach } = await mount([]);
		await screen.getByRole('button', { name: '+ Add tag' }).click();
		const input = screen.getByRole('combobox', { name: 'Add a tag' });

		attach.mockRejectedValueOnce(new ApiError(422, '/people/7/tags', 'tag is on the deny-list'));
		await userEvent.type(input, 'hd{Enter}');
		await expect.element(screen.getByText("'hd' is on the deny-list.")).toBeInTheDocument();
		await expect.element(input).toHaveValue('hd');

		// A category's name: the server's own message.
		attach.mockRejectedValueOnce(new ApiError(409, '/people/7/tags', 'already a category'));
		await userEvent.type(input, '{Enter}');
		await expect.element(screen.getByText('already a category')).toBeInTheDocument();
	});

	it('closes the suggestion list on a refusal, so it never covers the reason', async () => {
		const { screen, attach } = await mount([]);
		await screen.getByRole('button', { name: '+ Add tag' }).click();
		const input = screen.getByRole('combobox', { name: 'Add a tag' });
		const list = screen.getByRole('listbox', { name: 'Existing tags' });
		await userEvent.type(input, 'hd');
		await expect.element(list).toBeInTheDocument();

		attach.mockRejectedValueOnce(new ApiError(409, '/people/7/tags', 'already a category'));
		await userEvent.keyboard('{Enter}');
		await expect.element(screen.getByText('already a category')).toBeInTheDocument();
		await expect.element(list).not.toBeInTheDocument();
		await expect.element(input).toHaveFocus();

		// Correcting the text brings the suggestions back.
		await userEvent.keyboard('r');
		await expect.element(list).toBeInTheDocument();
	});

	it('offers a look-alike, and Use existing swaps onto it', async () => {
		const look: EntityRef = { id: 50, name: 'stand up', people_count: 3 };
		api.nearMiss.mockResolvedValueOnce({ near_miss: look });
		const { screen, attach, detach, chips } = await mount([]);
		await screen.getByRole('button', { name: '+ Add tag' }).click();
		await userEvent.type(screen.getByRole('combobox', { name: 'Add a tag' }), 'stand.up{Enter}');

		// A tag only people have says so rather than a bare 0.
		await expect.element(screen.getByText(/Looks a lot like/)).toHaveTextContent(
			'Looks a lot like stand up (0 videos · 3 people) — use that instead?'
		);
		await screen.getByRole('button', { name: 'Use existing' }).click();
		await vi.waitFor(() => expect(chips()).toEqual(['stand up']));
		expect(attach).toHaveBeenLastCalledWith(7, 'stand up');
		expect(detach).toHaveBeenCalledWith(7, 100);
	});

	it('moves focus to the next chip on removal, then to + Add tag', async () => {
		const { screen, detach } = await mount(some(3));
		await screen.getByRole('button', { name: 'Remove tag tag 2' }).click();
		await expect.element(screen.getByRole('button', { name: 'Remove tag tag 3' })).toHaveFocus();
		expect(detach).toHaveBeenCalledWith(7, 2);

		await screen.getByRole('button', { name: 'Remove tag tag 3' }).click();
		await expect.element(screen.getByRole('button', { name: '+ Add tag' })).toHaveFocus();
	});

	it('announces a removal when given the words, and only then', async () => {
		const quiet = await mount(some(2));
		await quiet.screen.getByRole('button', { name: 'Remove tag tag 1' }).click();
		await vi.waitFor(() => expect(quiet.chips()).toEqual(['tag 2']));
		expect(quiet.screen.container.querySelector('[aria-live]')).toBeNull();
		quiet.screen.unmount();

		const { screen } = await mount(some(2), { removedText: (n) => `${n} is off this video` });
		await screen.getByRole('button', { name: 'Remove tag tag 1' }).click();
		await vi.waitFor(() => expect(screen.container.querySelector('[aria-live]')!.textContent).toBe('tag 1 is off this video'));
	});

	it("runs another control's change with its busy state and error line", async () => {
		const { screen } = await mount(some(1));
		let fail!: (e: Error) => void;
		const run = screen.component.run(() => new Promise<void>((_, reject) => (fail = reject)));
		await expect.element(screen.getByRole('button', { name: 'Remove tag tag 1' })).toBeDisabled();
		await expect.element(screen.getByRole('button', { name: '+ Add tag' })).toBeDisabled();
		fail(new Error('no connection'));
		await run;
		await expect.element(screen.getByText('no connection')).toBeInTheDocument();
		await expect.element(screen.getByRole('button', { name: '+ Add tag' })).toBeEnabled();
	});

	it('says "3 people" in place of a suggestion\'s 0', async () => {
		api.search.mockResolvedValue({ tags: [{ ...tag(9, 'comedian'), people_count: 3 }, { ...tag(8, 'comedy'), video_count: 2, people_count: 5 }] });
		const { screen } = await mount([]);
		await screen.getByRole('button', { name: '+ Add tag' }).click();
		await userEvent.type(screen.getByRole('combobox', { name: 'Add a tag' }), 'com');
		await expect.element(screen.getByRole('option', { name: 'comedian,3 people' })).toHaveTextContent('comedian 3 people');
		await expect.element(screen.getByRole('option', { name: 'comedy,2 videos' })).toHaveTextContent('comedy 2');
	});

	it('shows every chip with no limit', async () => {
		const { screen, chips } = await mount(some(12));
		expect(chips()).toHaveLength(12);
		await expect.element(screen.getByRole('button', { name: /more tags/ })).not.toBeInTheDocument();
	});

	it('shows 8 of 11 at rest, all on +N more, and all while adding', async () => {
		const { screen, chips } = await mount(some(11), { limit: 8 });
		expect(chips()).toHaveLength(8);
		const more = screen.getByRole('button', { name: 'Show 3 more tags' });
		await expect.element(more).toHaveTextContent('+3 more');
		await expect.element(more).toHaveAttribute('aria-expanded', 'false');

		await more.click();
		expect(chips()).toHaveLength(11);
		await screen.getByRole('button', { name: 'Show less' }).click();
		expect(chips()).toHaveLength(8);

		await screen.getByRole('button', { name: '+ Add tag' }).click();
		expect(chips()).toHaveLength(11);
		await screen.getByRole('button', { name: 'Done' }).click();
		expect(chips()).toHaveLength(8);
	});

	it('keeps keyboard focus on the button through +N more and Show less', async () => {
		const { screen } = await mount(some(11), { limit: 8 });
		(screen.getByRole('button', { name: 'Show 3 more tags' }).element() as HTMLElement).focus();
		await userEvent.keyboard('{Enter}');
		const less = screen.getByRole('button', { name: 'Show less' });
		await expect.element(less).toHaveFocus();
		await expect.element(less).toHaveAttribute('aria-expanded', 'true');
		await userEvent.keyboard('{Enter}');
		await expect.element(screen.getByRole('button', { name: 'Show 3 more tags' })).toHaveFocus();
	});

	it('has no +N more at exactly the limit, and a visitor can use it above', async () => {
		const at = await mount(some(8), { limit: 8, isOwner: false });
		expect(at.screen.container.querySelector('button')).toBeNull();
		at.screen.unmount();
		const over = await mount(some(9), { limit: 8, isOwner: false });
		await over.screen.getByRole('button', { name: 'Show 1 more tags' }).click();
		expect(over.chips()).toHaveLength(9);
	});
});

// F102 (HOLODEX-685, testing-strategy §71): the two groups on a person's page.
describe('TagEditor with Always and Suggested groups', () => {
	const set = (id: number, always: boolean, over: Partial<Tag> = {}) => ({ ...tag(id), always, saved_from_people: false, ...over });

	async function groups(start: Tag[], limit?: number) {
		let tags = start;
		const onmove = vi.fn(async (_: number, id: number, always: boolean) => {
			tags = tags.map((t) => (t.id === id ? { ...t, always } : t));
			return { tag: tags.find((t) => t.id === id)! };
		});
		const attach = vi.fn(async (_: number, name: string) => {
			const added = set(100, false, { name });
			tags = [...tags, added];
			return { tag: added };
		});
		const detach = vi.fn(async (_: number, id: number) => {
			tags = tags.filter((t) => t.id !== id);
		});
		const onchanged = vi.fn(async () => screen.rerender({ tags }));
		const screen = await render(TagEditor, { entityId: 7, tags, isOwner: true, attach, detach, onmove, limit, onchanged });
		// Each labelled list, as a screen reader would name it.
		const lists = () =>
			Object.fromEntries(
				[...screen.container.querySelectorAll('h4')].map((h) => [
					h.textContent!.split(' ')[0],
					[...(screen.container.querySelector(`ul[aria-labelledby="${h.id}"]`)?.querySelectorAll('a') ?? [])].map((a) =>
						a.textContent!.trim()
					)
				])
			);
		const menu = (id: number) => screen.getByRole('button', { name: `Move tag tag ${id}`, exact: true });
		return { screen, onmove, detach, lists, menu };
	}

	it('labels only the groups it needs', async () => {
		const none = await groups([]);
		expect(none.lists()).toEqual({});
		await expect.element(none.screen.getByRole('button', { name: '+ Add tag' })).toBeInTheDocument();
		none.screen.unmount();
		const suggested = await groups([set(1, false)]);
		expect(suggested.lists()).toEqual({ Suggested: ['tag 1'] });
		suggested.screen.unmount();
		const always = await groups([set(1, true)]);
		expect(always.lists()).toEqual({ Always: ['tag 1'], Suggested: [] });
	});

	it('moves a tag by keyboard, says so, and keeps focus on its menu button', async () => {
		const { screen, onmove, lists, menu } = await groups([set(1, true), set(2, false), set(3, false, { saved_from_people: true })]);
		(menu(2).element() as HTMLElement).focus();
		await userEvent.keyboard('{Enter}');
		const item = screen.getByRole('menuitem');
		await expect.element(item).toHaveFocus();
		await expect.element(item).toHaveTextContent('Move to Always Counts on every video they act in');
		await userEvent.keyboard('{Escape}');
		await expect.element(menu(2)).toHaveFocus();
		expect(onmove).not.toHaveBeenCalled();

		await userEvent.keyboard('{ArrowDown}{Enter}');
		await expect.element(screen.getByText('“tag 2” is now on all their videos.', { exact: true })).toHaveAttribute('aria-live', 'polite');
		expect(onmove).toHaveBeenCalledWith(7, 2, true);
		expect(lists()).toEqual({ Always: ['tag 1', 'tag 2'], Suggested: ['tag 3'] });
		await expect.element(menu(2)).toHaveFocus();

		// Its actor switch is on, so files change too. The line is about the last move only.
		await menu(3).click();
		await screen.getByRole('menuitem').click();
		await expect
			.element(screen.getByText('“tag 3” is now on all their videos. The next writeback adds it to their files.'))
			.toBeInTheDocument();
		await menu(1).click();
		await expect.element(screen.getByRole('menuitem')).toHaveTextContent('Move to Suggested Offered on each video. You choose where it goes');
		await screen.getByRole('menuitem').click();
		await expect.element(screen.getByText('“tag 1” is now only suggested for their videos.')).toBeInTheDocument();
		await screen.getByRole('button', { name: 'Remove tag tag 1' }).click();
		await expect.element(screen.getByText(/is now/)).not.toBeInTheDocument();
	});

	it('disables the controls until a move lands, and keeps the chip with the reason when it fails', async () => {
		const { screen, onmove, lists, menu } = await groups([set(1, false)]);
		let fail!: (e: Error) => void;
		onmove.mockImplementationOnce(() => new Promise((_, reject) => (fail = reject)));
		await menu(1).click();
		await screen.getByRole('menuitem').click();
		await expect.element(menu(1)).toBeDisabled();
		await expect.element(screen.getByRole('button', { name: 'Remove tag tag 1' })).toBeDisabled();
		fail(new Error('no connection'));
		await expect.element(screen.getByText('no connection')).toBeInTheDocument();
		expect(lists()).toEqual({ Suggested: ['tag 1'] });
		await expect.element(menu(1)).toHaveFocus();
	});

	it('limits each group on its own, and opens the one a moved tag would be hidden in', async () => {
		const start = [...Array.from({ length: 3 }, (_, i) => set(i + 1, true)), ...Array.from({ length: 4 }, (_, i) => set(i + 4, false))];
		const { screen, lists, menu } = await groups(start, 2);
		expect(lists()).toEqual({ Always: ['tag 1', 'tag 2'], Suggested: ['tag 4', 'tag 5'] });
		await screen.getByRole('button', { name: 'Show 2 more Suggested tags' }).click();
		expect(lists().Suggested).toHaveLength(4);
		expect(lists().Always).toHaveLength(2);

		await menu(4).click();
		await screen.getByRole('menuitem').click();
		await expect.element(menu(4)).toHaveFocus();
		expect(lists().Always).toEqual(['tag 1', 'tag 2', 'tag 3', 'tag 4']);
	});

	it('keeps the add form open, with its focus, through the first tag', async () => {
		const { screen, lists } = await groups([]);
		await screen.getByRole('button', { name: '+ Add tag' }).click();
		const input = screen.getByRole('combobox', { name: 'Add a tag' });
		await userEvent.type(input, 'singer{Enter}');
		await vi.waitFor(() => expect(lists()).toEqual({ Suggested: ['singer'] }));
		await expect.element(input).toHaveFocus();
	});

	it('moves focus across the groups after a removal', async () => {
		const { screen } = await groups([set(1, true), set(2, false)]);
		await screen.getByRole('button', { name: 'Remove tag tag 1' }).click();
		await expect.element(screen.getByRole('button', { name: 'Remove tag tag 2' })).toHaveFocus();
	});
});
