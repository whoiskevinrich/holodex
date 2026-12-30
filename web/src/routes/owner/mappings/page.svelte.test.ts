import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { userEvent } from 'vitest/browser';
import type { MappedTag, TagMapping } from '#lib/types.ts';
import Page from './+page.svelte';

// F100 (testing-strategy §66 N6): the owner's list of tag mappings.
const { api } = vi.hoisted(() => ({
	api: {
		search: vi.fn(async () => ({ tags: [] })),
		listTagMappings: vi.fn(),
		previewTagMapping: vi.fn(),
		saveTagMapping: vi.fn(),
		previewTagMappingDelete: vi.fn(),
		deleteTagMapping: vi.fn()
	}
}));
vi.mock('#lib/api.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/api.ts')>()),
	api
}));

const tag = (id: number, name: string, blocked = false): MappedTag => ({ id, name, blocked, tagged: 1 });
const m = (id: number, value: string, over: Partial<TagMapping> = {}): TagMapping => ({
	id,
	field_key: 'nationality',
	label: 'Nationality',
	match_kind: 'whole',
	value,
	tags: [tag(1, 'british')],
	tagged: 42,
	...over
});
const all = [
	m(3, 'Drama', { field_key: 'known_for', label: 'Known for', tags: [tag(5, 'drama')], tagged: 1 }),
	m(1, 'British'),
	m(2, 'United Kingdom', { match_kind: 'ending', tagged: 0 }),
	m(4, 'Scottish', { tags: [tag(7, 'european'), tag(6, 'scots', true)], tagged: 9 })
];

async function mount() {
	const screen = await render(Page);
	const text = () => screen.container.textContent!.replace(/\s+/g, ' ').trim();
	const row = (id: number) => screen.container.querySelector(`[data-row="${id}"]`)?.textContent?.replace(/\s+/g, ' ').trim();
	const button = (name: string) => screen.getByRole('button', { name, exact: true });
	return { screen, text, row, button };
}

beforeEach(() => {
	for (const f of [api.listTagMappings, api.previewTagMapping, api.saveTagMapping, api.previewTagMappingDelete, api.deleteTagMapping])
		f.mockReset();
	api.listTagMappings.mockResolvedValue(all);
});

describe('/owner/mappings', () => {
	it('groups by attribute, with counts, endings and the blocked state', async () => {
		const { screen, text, row } = await mount();
		await vi.waitFor(() => expect(text()).toContain('People · 4'));
		expect([...screen.container.querySelectorAll('h3')].map((h) => h.textContent)).toEqual(['Known for', 'Nationality']);
		expect(row(3)).toContain('1 person');
		expect(row(1)).toBe('is “British” → british 42 people Change Delete');
		expect(row(2)).toBe('ends with “United Kingdom” → british 0 people Change Delete');
		expect(row(4)).toBe(
			'is “Scottish” → europeanscots “scots” is blocked: this name is on the deny-list 9 people Change Delete'
		);
		await expect.element(screen.getByRole('link', { name: 'scots' })).toHaveAttribute('href', '/tags/6');
	});

	it('puts several blocked tags on one line', async () => {
		api.listTagMappings.mockResolvedValue([m(4, 'Scottish', { tags: [tag(6, 'scots', true), tag(8, 'welsh', true)] })]);
		const { row } = await mount();
		await vi.waitFor(() => expect(row(4)).toContain('“scots” and “welsh” are blocked: these names are on the deny-list'));
	});

	it('shows loading, then where to start when empty', async () => {
		let land!: (v: TagMapping[]) => void;
		api.listTagMappings.mockImplementation(() => new Promise((r) => (land = r)));
		const { text } = await mount();
		expect(text()).toContain('Loading…');
		land([]);
		await vi.waitFor(() =>
			expect(text()).toContain('No tag mappings yet. Make one with “Map to tag” beside an attribute on any person\'s page.')
		);
	});

	it('shows why it could not load', async () => {
		api.listTagMappings.mockRejectedValue(new Error('Could not reach the server.'));
		const { screen } = await mount();
		await expect.element(screen.getByRole('alert')).toHaveTextContent('Could not reach the server.');
	});

	it('changes a mapping with its match fixed, and reads every count again', async () => {
		api.previewTagMapping.mockImplementation(async ({ add }: { add: string[] }) => ({
			matches: 5,
			more_specific: 0,
			people: 5,
			add: add.map((n) => ({ sent: n, id: null, name: n, gain: 5, already: 0, removed: 0, saved_to_files: false, near_miss: null })),
			remove: [],
			outranked: []
		}));
		const changed = { ...all[2], tags: [tag(1, 'british'), tag(9, 'uk')], tagged: 5 };
		api.saveTagMapping.mockResolvedValue({ mapping: changed, changed: 5 });
		const { screen, text, row, button } = await mount();
		await button('Change mapping: Nationality ends with “United Kingdom”').click();
		await vi.waitFor(() => expect(text()).toContain('Tag every person whose Nationality ends with “United Kingdom”'));
		await expect.element(screen.getByRole('radio')).not.toBeInTheDocument();
		await screen.getByRole('combobox', { name: 'Add a tag' }).fill('uk');
		await userEvent.keyboard('{Enter}');
		api.listTagMappings.mockResolvedValue([all[0], { ...all[1], tagged: 40 }, changed, all[3]]);
		await button('Save mapping').click();
		await vi.waitFor(() => expect(row(2)).toContain('→ britishuk 5 people'));
		expect(api.saveTagMapping.mock.calls[0][0]).toMatchObject({ match_kind: 'ending', value: 'United Kingdom', add: ['uk'], remove: [] });
		expect(row(2)).toContain('Saved. 5 more people are tagged “uk”.');
		await vi.waitFor(() => expect(row(1)).toContain('40 people'));
		await expect.element(button('Change mapping: Nationality ends with “United Kingdom”')).toHaveFocus();
	});

	it('deletes from its question, and leaves a line in the place of the row', async () => {
		api.previewTagMappingDelete.mockResolvedValue({
			people: 39,
			tags: [{ id: 1, name: 'british', lose: 39, keep: 3, keep_reason: 'manual' }]
		});
		api.deleteTagMapping.mockResolvedValue({ lost: 39 });
		const { screen, text, row, button } = await mount();
		await button('Delete mapping: Nationality is “British”').click();
		await vi.waitFor(() => expect(text()).toContain('39 people lose “british”.'));
		api.listTagMappings.mockResolvedValue([all[0], all[2], all[3]]);
		await button('Delete mapping').click();
		await vi.waitFor(() => expect(text()).toContain('People · 3'));
		await vi.waitFor(() => expect(api.listTagMappings).toHaveBeenCalledTimes(2));
		expect(row(1)).toBe('Mapping deleted. 39 people lost “british”.');
		const order = () => [...screen.container.querySelectorAll('[data-row]')].map((r) => r.getAttribute('data-row'));
		expect(order()).toEqual(['3', '1', '2', '4']);
		await vi.waitFor(() => expect(document.activeElement?.textContent).toBe('Mapping deleted. 39 people lost “british”.'));
	});

	it('keeps one editor open, and closes it on a second press or Escape', async () => {
		api.previewTagMappingDelete.mockResolvedValue({
			people: 1,
			tags: [{ id: 6, name: 'scots', lose: 1, keep: 0, keep_reason: '' }]
		});
		const { screen, button } = await mount();
		const change = button('Change mapping: Nationality is “British”');
		await change.click();
		await button('Delete mapping: Nationality is “Scottish”').click();
		await vi.waitFor(() => expect(screen.container.querySelectorAll('[role="form"]')).toHaveLength(1));
		await expect.element(screen.getByText('Delete this mapping?')).toBeInTheDocument();
		await userEvent.keyboard('{Escape}');
		await expect.element(screen.getByRole('form')).not.toBeInTheDocument();
		await expect.element(button('Delete mapping: Nationality is “Scottish”')).toHaveFocus();
		await change.click();
		await change.click();
		await expect.element(screen.getByRole('form')).not.toBeInTheDocument();
	});
});
