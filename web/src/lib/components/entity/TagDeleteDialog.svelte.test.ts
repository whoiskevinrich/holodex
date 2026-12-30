import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import type { Tag } from '#lib/types.ts';
import TagDeleteDialog from './TagDeleteDialog.svelte';

// F97 P0-8 (testing-strategy §55): the confirmation names the people a tag comes off.
const { api } = vi.hoisted(() => ({ api: { getTag: vi.fn() } }));
vi.mock('#lib/api.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/api.ts')>()),
	api
}));

describe('TagDeleteDialog copy', () => {
	it.each<[Partial<Tag>, string]>([
		// people_count leaves out hidden people; the dialog's number doesn't.
		[{ video_count: 6, missing_count: 2, people_count: 3, tagged_people_count: 4 }, 'It comes off 8 videos and 4 people, along with its aliases, image and settings.'],
		[{ tagged_people_count: 4 }, 'It comes off 4 people, along with its aliases, image and settings.'],
		[{ tagged_people_count: 1 }, 'It comes off 1 person, along with'],
		[{ video_count: 1 }, 'It comes off 1 video, along with'],
		[{}, "It isn't on any videos or people. It goes with its aliases, image and settings."]
	])('%o', async (counts, copy) => {
		api.getTag.mockResolvedValue({ tag: { id: 1, ref: 'tag:1', name: 'comedian', ...counts }, people: [] });
		const screen = await render(TagDeleteDialog, { id: 1, name: 'comedian', ondeleted: vi.fn(), oncancel: vi.fn() });
		await expect.poll(() => document.body.textContent?.replace(/\s+/g, ' ')).toContain(copy);
		screen.unmount();
	});

	// F100 P0-8 (testing-strategy §66 N7).
	it.each([
		[undefined, undefined, null],
		[1, 1, '1 tag mapping is deleted too.'],
		[2, 2, '2 tag mappings are deleted too.'],
		[1, undefined, 'It is taken out of 1 tag mapping.'],
		[2, undefined, 'It is taken out of 2 tag mappings.'],
		[3, 1, 'It is taken out of 3 tag mappings, and 1 of them is deleted because it gives no other tag.'],
		[3, 2, 'It is taken out of 3 tag mappings, and 2 of them are deleted because they give no other tag.']
	])('counts %s tag mappings, %s with no other tag', async (tag_mapping_count, tag_mapping_only_count, copy) => {
		api.getTag.mockResolvedValue({ tag: { id: 1, ref: 'tag:1', name: 'comedian', tag_mapping_count, tag_mapping_only_count }, people: [] });
		const screen = await render(TagDeleteDialog, { id: 1, name: 'comedian', ondeleted: vi.fn(), oncancel: vi.fn() });
		const text = () => document.body.textContent!.replace(/\s+/g, ' ');
		await expect.poll(text).toContain("can't be undone");
		if (copy) expect(text()).toContain(copy);
		else expect(text()).not.toContain('mapping');
		screen.unmount();
	});
});
