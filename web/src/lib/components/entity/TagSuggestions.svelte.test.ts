import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { userEvent } from 'vitest/browser';
import '../../../app.css';
import type { ActorTag } from '#lib/types.ts';
import TagSuggestions from './TagSuggestions.svelte';
import TagsTakenOff from './TagsTakenOff.svelte';

// F102 P0-4, P0-6 (HOLODEX-685, testing-strategy §71): suggestions, and the tags taken off a video.
const mara = { id: 1, name: 'Mara Ellison' };
const jon = { id: 2, name: 'Jon Reyes' };
const tag = (id: number, people = [mara], over: Partial<ActorTag> = {}): ActorTag => ({ id, name: `tag ${id}`, people, ...over });
const some = (n: number, from: number, people: (typeof mara)[]) => Array.from({ length: n }, (_, i) => tag(from + i, people));
const text = (e: Element) => e.textContent!.replace(/\s+/g, ' ').trim();

// Each row's label with the tags in the list it names.
const rows = (c: HTMLElement) =>
	[...c.querySelectorAll('h3')].map((h) => [
		text(h),
		[...c.querySelectorAll(`[aria-labelledby="${h.id}"] [data-add]`)].map((b) => text(b).replace('+ ', ''))
	]);

async function suggestions(start: ActorTag[]) {
	let tags = start;
	const gone = async (t: ActorTag) => {
		tags = tags.filter((x) => x.id !== t.id);
		await screen.rerender({ tags });
	};
	const onadd = vi.fn(gone);
	const ondismiss = vi.fn(gone);
	const onlast = vi.fn();
	const screen = await render(TagSuggestions, { tags, people: [mara, jon], onadd, ondismiss, onlast });
	const add = (id: number) => screen.getByRole('button', { name: `Add tag ${id} to this video`, exact: true });
	const dismiss = (id: number) => screen.getByRole('button', { name: `Don't suggest tag ${id} for this video`, exact: true });
	return { screen, onadd, ondismiss, onlast, add, dismiss };
}

describe('TagSuggestions', () => {
	it('draws nothing without suggestions', async () => {
		const { screen } = await suggestions([]);
		expect(screen.container.textContent!.trim()).toBe('');
	});

	it('has a labelled row per actor, a shared tag once, and every actor in its description', async () => {
		const { screen, add } = await suggestions([tag(1, [jon]), tag(2, [mara, jon]), tag(3)]);
		expect(rows(screen.container)).toEqual([
			['Suggested from Mara Ellison', ['tag 2', 'tag 3']],
			['Suggested from Jon Reyes', ['tag 1']]
		]);
		await expect.element(add(2)).toHaveAccessibleDescription('Suggested from Mara Ellison and Jon Reyes, Adds it to this video');
	});

	it('adds and dismisses, moving focus to the next +, then hands it on after the last', async () => {
		const { onadd, ondismiss, onlast, add, dismiss } = await suggestions([tag(1), tag(2), tag(3, [jon])]);
		await add(1).click();
		expect(onadd.mock.calls[0][0].id).toBe(1);
		await expect.element(add(2)).toHaveFocus();
		await dismiss(2).click();
		expect(ondismiss.mock.calls[0][0].id).toBe(2);
		await expect.element(add(3)).toHaveFocus();
		expect(onlast).not.toHaveBeenCalled();
		await userEvent.keyboard('{Enter}');
		await vi.waitFor(() => expect(onlast).toHaveBeenCalledTimes(1));
	});

	it('opens no card when a mouse click moves the focus on, and one for the keyboard', async () => {
		const { screen, add } = await suggestions([tag(1), tag(2), tag(3)]);
		const cards = () => screen.container.querySelectorAll('[id^="suggestion-"][id*="-card-"]').length;
		await add(1).click();
		await expect.element(add(2)).toHaveFocus();
		await userEvent.unhover(add(2));
		expect(cards()).toBe(0);
		await userEvent.keyboard('{Tab}{Tab}');
		await expect.element(add(3)).toHaveFocus();
		await vi.waitFor(() => expect(cards()).toBe(1));
	});

	it('gives the focus back to the button when the change fails', async () => {
		const { ondismiss, dismiss } = await suggestions([tag(1), tag(2)]);
		ondismiss.mockImplementationOnce(async () => {});
		await dismiss(2).click();
		await expect.element(dismiss(2)).toHaveFocus();
	});

	it('disables both buttons while busy', async () => {
		const { screen, add, dismiss } = await suggestions([tag(1)]);
		await screen.rerender({ busy: true });
		await expect.element(add(1)).toBeDisabled();
		await expect.element(dismiss(1)).toBeDisabled();
	});

	it('shows 8 across all actors, with no label for one whose tags are all hidden', async () => {
		const { screen } = await suggestions([...some(9, 1, [mara]), ...some(2, 20, [jon])]);
		expect(rows(screen.container)).toHaveLength(1);
		expect(screen.container.querySelectorAll('[data-add]')).toHaveLength(8);
		const more = screen.getByRole('button', { name: 'Show 3 more suggested tags' });
		await expect.element(more).toHaveTextContent('+3 more');
		(more.element() as HTMLElement).focus();
		await userEvent.keyboard('{Enter}');
		expect(rows(screen.container).map((r) => r[1].length)).toEqual([9, 2]);
		// It moved to the last row, and kept the focus.
		const less = screen.getByRole('button', { name: 'Show less' });
		await expect.element(less).toHaveFocus();
		await userEvent.keyboard('{Enter}');
		expect(screen.container.querySelectorAll('[data-add]')).toHaveLength(8);
	});

	it('marks only one that is still on the file', async () => {
		const { screen, add } = await suggestions([tag(1, [jon], { on_file: true }), tag(2, [jon], { on_file: false }), tag(3, [jon])]);
		expect(screen.container.querySelectorAll('svg.text-warn')).toHaveLength(1);
		expect(screen.container.querySelectorAll('svg')).toHaveLength(1);
		await expect
			.element(add(1))
			.toHaveAccessibleDescription('Suggested from Jon Reyes, No longer saved — the next writeback removes it');
	});
});

describe('TagsTakenOff', () => {
	async function off(start: ActorTag[]) {
		let tags = start;
		const onputback = vi.fn(async (t: ActorTag) => {
			tags = tags.filter((x) => x.id !== t.id);
			await screen.rerender({ tags });
		});
		const onlast = vi.fn();
		const screen = await render(TagsTakenOff, { tags, onputback, onlast });
		const back = (id: number) => screen.getByRole('button', { name: `Put tag ${id} back on this video` });
		return { screen, onputback, onlast, back };
	}
	const lines = (c: HTMLElement) =>
		[...c.querySelectorAll('li')].map((li) => [...li.querySelectorAll(':scope > :not([aria-hidden])')].map(text));

	it('draws nothing with none taken off', async () => {
		const { screen } = await off([]);
		expect(screen.container.textContent!.trim()).toBe('');
	});

	it('names the actors, and says when the file still has it', async () => {
		const { screen } = await off([tag(1, [mara, jon], { on_file: false }), tag(2, [mara], { on_file: true })]);
		await expect.element(screen.getByRole('heading', { name: 'Not on this video' })).toBeInTheDocument();
		expect(lines(screen.container)).toEqual([
			['tag 1', 'Mara Ellison, Jon Reyes', 'Put back'],
			['tag 2', 'Mara Ellison · Comes off the file on the next writeback', 'Put back']
		]);
		expect(screen.container.querySelectorAll('svg')).toHaveLength(1);
	});

	it('puts one back, moving focus to the next, then hands it on after the last', async () => {
		const { screen, onputback, onlast, back } = await off([tag(1), tag(2)]);
		await back(1).click();
		expect(onputback.mock.calls[0][0].id).toBe(1);
		await expect.element(back(2)).toHaveFocus();
		await userEvent.keyboard('{Enter}');
		await vi.waitFor(() => expect(onlast).toHaveBeenCalledTimes(1));
		expect(screen.container.querySelector('li')).toBeNull();
	});

	it('disables Put back while busy', async () => {
		const { screen, back } = await off([tag(1)]);
		await screen.rerender({ busy: true });
		await expect.element(back(1)).toBeDisabled();
	});
});
