import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { userEvent } from 'vitest/browser';
import type { PersonFileTag, Tag } from '#lib/types.ts';
import ActorTagList from './ActorTagList.svelte';
import TagLinkChip from './TagLinkChip.svelte';

// F98 P0-6 (HOLODEX-690, testing-strategy §58): tags from actors, and where a tag came from.
const mara = { id: 1, name: 'Mara Ellison' };
const row = (id: number, name: string, over: Partial<PersonFileTag> = {}): PersonFileTag => ({
	id,
	name,
	people: [mara],
	saved: true,
	on_file: true,
	...over
});
const lines = (c: Element) => [...c.querySelectorAll('li')].map((li) => li.textContent!.replace(/\s+/g, ' ').trim());

describe('ActorTagList', () => {
	it('draws nothing without tags', async () => {
		const { container } = await render(ActorTagList, { tags: [] });
		expect(container.textContent!.trim()).toBe('');
	});

	it('orders pending, no longer saved, on the file, and says which is which', async () => {
		const { container } = await render(ActorTagList, {
			tags: [
				row(1, 'aaa'),
				row(2, 'bbb', { saved: false, people: [] }),
				row(3, 'ccc', { on_file: false, people: [mara, { id: 2, name: 'Jon Reyes' }] })
			]
		});
		const got = lines(container);
		expect(got[0]).toContain('ccc, From Mara Ellison and Jon Reyes, actors, Pending file write');
		expect(got[0]).toContain('Mara Ellison, Jon Reyes · Pending file write');
		expect(got[1]).toContain('No longer saved · removed on the next writeback');
		expect(got[2]).toContain('Mara Ellison · On the file');
	});

	it('names only the actor while the file is unread', async () => {
		const { container } = await render(ActorTagList, { tags: [row(1, 'aaa', { on_file: undefined })] });
		expect(lines(container)[0]).not.toContain('file');
		expect(container.querySelector('svg')).toBeNull();
	});

	it('does not link a deleted tag', async () => {
		const { container } = await render(ActorTagList, { tags: [row(0, 'gone', { id: undefined, saved: false, people: [] })] });
		expect(container.querySelector('a')).toBeNull();
		expect(lines(container)[0]).toContain('gone');
	});

	it('shows five, then the rest', async () => {
		const screen = await render(ActorTagList, { tags: Array.from({ length: 7 }, (_, i) => row(i + 1, `tag ${i}`)) });
		expect(lines(screen.container)).toHaveLength(5);
		await screen.getByRole('button', { name: 'Show 2 more tags from actors' }).click();
		expect(lines(screen.container)).toHaveLength(7);
		await screen.getByRole('button', { name: 'Show less' }).click();
		expect(lines(screen.container)).toHaveLength(5);
	});
});

describe('TagLinkChip source card', () => {
	const own = (over: Partial<Tag> = {}) =>
		({ id: 5, name: 'comedy', source: 'file', from_people: [mara], written: true, on_file: true, ...over }) as Tag;

	it('opens on keyboard focus with one line per source, and Escape closes it', async () => {
		const { container } = await render(TagLinkChip, { tag: own(), onremove: () => {} });
		await userEvent.keyboard('{Tab}');
		const card = () => container.querySelector('[id^="tag-5-card"]');
		await expect.poll(() => card()?.querySelectorAll('p').length).toBe(3);
		expect([...card()!.querySelectorAll('p')].map((p) => p.textContent)).toEqual([
			'From the media file',
			'From Mara Ellison, an actor',
			'On the file'
		]);
		// The chip's own hidden text already says it, so the card isn't announced again.
		expect(container.querySelector('a')!.hasAttribute('aria-describedby')).toBe(false);
		await userEvent.keyboard('{Escape}');
		await expect.poll(card).toBeNull();
	});

	it("marks an actor's tag, and its × names this video only (F102)", async () => {
		const { container } = await render(TagLinkChip, {
			tag: own({ name: 'british', source: 'person', on_file: false }),
			onremove: () => {}
		});
		expect(container.querySelector('[data-from-actor]')).not.toBeNull();
		expect(container.querySelector('a')!.textContent!.trim()).toBe('british, From Mara Ellison, an actor, Pending file write');
		expect(container.querySelector('button')!.getAttribute('aria-label')).toBe('Take british off this video only');
	});

	it("draws an own tag as before when an actor has it too (F102)", async () => {
		const { container } = await render(TagLinkChip, { tag: own(), onremove: () => {} });
		expect(container.querySelector('[data-from-actor]')).toBeNull();
		const remove = container.querySelector('button')!;
		expect(remove.getAttribute('aria-label')).toBe('Remove tag comedy');
		// A tag taken off stays off, so the × has nothing to warn of (HOLODEX-720).
		expect(remove.hasAttribute('title')).toBe(false);
	});

	it('gives a visitor a plain link with no source', async () => {
		const { container } = await render(TagLinkChip, { tag: own() });
		expect(container.textContent!.trim()).toBe('comedy');
		expect(container.querySelector('[data-hover-chip]')).toBeNull();
	});

	it('says which value gave a mapped tag (F100)', async () => {
		const mapped = { id: 5, name: 'british', mapped_from: [{ label: 'Nationality', value: 'British' }] } as Tag;
		const { container } = await render(TagLinkChip, { tag: mapped, onremove: () => {} });
		expect(container.querySelector('a')!.textContent!.trim()).toBe('british, From Nationality “British”');
		await userEvent.keyboard('{Tab}');
		await expect.poll(() => container.querySelector('[id^="tag-5-card"]')?.textContent?.trim()).toBe('From Nationality “British”');
	});

	it('has no card where a tag has no source', async () => {
		const { container } = await render(TagLinkChip, {
			tag: { id: 5, name: 'comedy' } as Tag,
			onremove: () => {}
		});
		expect(container.querySelector('[data-hover-chip]')).toBeNull();
	});
});
