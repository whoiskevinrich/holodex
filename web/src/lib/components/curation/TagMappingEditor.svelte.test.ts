import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { userEvent } from 'vitest/browser';
import { ApiError } from '#lib/api.ts';
import type { TagMapping, TagMappingCounts, TagMappingValue } from '#lib/types.ts';
import TagMappingEditor from './TagMappingEditor.svelte';

// F100 (testing-strategy §66 N2, N3): the editor's states, what it sends, and the delete question.
const { api } = vi.hoisted(() => ({
	api: {
		search: vi.fn(),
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

const mapping = (over: Partial<TagMapping> = {}): TagMapping => ({
	id: 7,
	field_key: 'nationality',
	label: 'Nationality',
	match_kind: 'whole',
	value: 'British',
	tag: { id: 1, name: 'british' },
	blocked: false,
	tagged: 42,
	...over
});
const plain = (value = 'British', m: TagMapping | null = null): TagMappingValue => ({
	value,
	in_force: m?.id ?? 0,
	options: [{ match_kind: 'whole', value, mapping: m }]
});
const english = mapping({ id: 8, match_kind: 'ending', value: 'England, United Kingdom', tag: { id: 2, name: 'english' }, tagged: 12 });
const london: TagMappingValue = {
	value: 'London, England, United Kingdom',
	in_force: 8,
	options: [
		{ match_kind: 'whole', value: 'London, England, United Kingdom', mapping: null },
		{ match_kind: 'ending', value: 'England, United Kingdom', mapping: english },
		{ match_kind: 'ending', value: 'United Kingdom', mapping: null }
	]
};
const counts = (over: Partial<TagMappingCounts> = {}): TagMappingCounts => ({
	matches: 42,
	already: 3,
	more_specific: 0,
	removed: 0,
	to_tag: 39,
	saved_to_files: false,
	near_miss: null,
	...over
});

async function mount(values: TagMappingValue[], extra: { deleting?: boolean } = {}) {
	const ondone = vi.fn();
	const onclose = vi.fn();
	const screen = await render(TagMappingEditor, {
		fieldKey: 'nationality',
		label: 'Nationality',
		values,
		ondone,
		onclose,
		...extra
	});
	const text = () => screen.container.textContent!.replace(/\s+/g, ' ').trim();
	const input = screen.getByRole('combobox', { name: 'Add a tag' });
	const pick = async (name: string) => {
		await input.fill(name);
		await userEvent.keyboard('{Enter}');
	};
	const button = (name: string) => screen.getByRole('button', { name, exact: true });
	return { screen, ondone, onclose, text, input, pick, button };
}

beforeEach(() => {
	for (const f of Object.values(api)) f.mockReset();
	api.search.mockResolvedValue({ tags: [] });
	api.previewTagMapping.mockResolvedValue(counts());
	api.saveTagMapping.mockResolvedValue({ mapping: mapping(), tagged_now: 39 });
	api.previewTagMappingDelete.mockResolvedValue({ lose: 39, keep: 3, keep_reason: 'manual' });
	api.deleteTagMapping.mockResolvedValue({ lost: 39 });
});

describe('TagMappingEditor, a new mapping', () => {
	it('starts in the tag input, with no count and no delete', async () => {
		const { input, text } = await mount([plain()]);
		await expect.element(input).toHaveFocus();
		expect(text()).toContain('Tag every person whose Nationality is “British”');
		expect(text()).not.toMatch(/match\b|already|Delete/);
		expect(api.previewTagMapping).not.toHaveBeenCalled();
	});

	it('asks for a tag first', async () => {
		const { input, text, button } = await mount([plain()]);
		await button('Save mapping').click();
		await expect.element(input).toHaveFocus();
		expect(text()).toContain('Pick a tag first.');
		expect(api.saveTagMapping).not.toHaveBeenCalled();
	});

	it('counts once a tag is picked, and tags them now by default', async () => {
		const { screen, pick, text, button, ondone } = await mount([plain()]);
		await pick('british');
		await vi.waitFor(() => expect(text()).toContain('42 people match. 3 already have this tag.'));
		const match = { field_key: 'nationality', match_kind: 'whole', value: 'British', tag_name: 'british' };
		expect(api.previewTagMapping).toHaveBeenCalledWith(match);
		await expect.element(screen.getByRole('radio', { name: 'Tag the other 39 now' })).toBeChecked();
		await expect.element(button('Pick another tag instead of british')).toHaveFocus();
		expect(text()).not.toContain('saved to files');

		await button('Save mapping').click();
		await vi.waitFor(() => expect(ondone).toHaveBeenCalled());
		expect(api.saveTagMapping).toHaveBeenCalledWith({ ...match, existing: 'now' });
		expect(ondone.mock.calls[0][0].line).toBe('Saved. 39 more people are tagged “british”.');
	});

	it('leaves them for the next refresh when asked to', async () => {
		const { screen, pick, button, ondone } = await mount([plain()]);
		await pick('british');
		await screen.getByRole('radio', { name: 'Tag each one when it is next refreshed' }).click();
		await button('Save mapping').click();
		await vi.waitFor(() => expect(ondone).toHaveBeenCalled());
		expect(api.saveTagMapping.mock.calls[0][0].existing).toBe('refresh');
		expect(ondone.mock.calls[0][0].line).toBe('Saved. Each match is tagged when it is next refreshed.');
	});

	it.each<[string, Partial<TagMappingCounts>, string[], string | null]>([
		['a closer mapping', { matches: 61, to_tag: 58, more_specific: 12 }, ['12 others match a more specific mapping and keep that tag.'], 'Tag the other 58 now'],
		['removals', { removed: 2, to_tag: 37 }, ['You removed this tag from 2 of them, so it stays off there.'], 'Tag the other 37 now'],
		['nobody has it yet', { already: 0, to_tag: 42 }, ['42 people match.'], 'Tag the 42 people now'],
		['everyone has it', { already: 42, to_tag: 0 }, ['Everyone who matches already has this tag.'], null],
		['nobody left but removals', { already: 40, removed: 2, to_tag: 0 }, ['Nobody else to tag.', 'You removed this tag from 2 of them'], null],
		['nobody at all', { matches: 0, already: 0, to_tag: 0, more_specific: 1 }, ['Nobody else to tag.', '1 other matches a more specific mapping and keeps that tag.'], null],
		['a tag saved to files', { saved_to_files: true }, ['This tag is saved to files. The next writeback adds it to the videos these people act in.'], 'Tag the other 39 now']
	])('says so with %s', async (_, over, lines, choice) => {
		api.previewTagMapping.mockResolvedValue(counts(over));
		const { screen, pick, text, button } = await mount([plain()]);
		await pick('british');
		for (const line of lines) await vi.waitFor(() => expect(text()).toContain(line));
		if (choice) {
			await expect.element(screen.getByRole('radio', { name: choice })).toBeInTheDocument();
			return;
		}
		expect(screen.container.querySelector('input[type="radio"]')).toBeNull();
		await button('Save mapping').click();
		await vi.waitFor(() => expect(api.saveTagMapping.mock.calls[0][0].existing).toBe('now'));
	});

	it('waits for the count, and offers Try again when it fails', async () => {
		let fail!: (e: Error) => void;
		api.previewTagMapping.mockImplementationOnce(() => new Promise((_, no) => (fail = no)));
		const { pick, text, button } = await mount([plain()]);
		await pick('british');
		await vi.waitFor(() => expect(text()).toContain('Counting…'));
		await expect.element(button('Save mapping')).toBeDisabled();
		fail(new Error('Could not reach the server.'));
		await vi.waitFor(() => expect(text()).toContain('Could not reach the server.'));
		await button('Try again').click();
		await vi.waitFor(() => expect(text()).toContain('42 people match.'));
		await expect.element(button('Save mapping')).toBeEnabled();
	});

	it.each([
		[422, 'term is on the deny-list', '“brit” is on the deny-list.'],
		[409, 'that name already belongs to a category', 'that name already belongs to a category'],
		[400, 'name is too long', 'name is too long']
	])('puts a refused name back in the input (%i)', async (status, message, shown) => {
		api.previewTagMapping.mockRejectedValueOnce(new ApiError(status, '/x', message));
		const { screen, pick, text, input } = await mount([plain()]);
		await pick('brit');
		await vi.waitFor(() => expect(text()).toContain(shown));
		await expect.element(input).toHaveValue('brit');
		await expect.element(input).toHaveFocus();
		// The list would cover the reason.
		await new Promise((r) => setTimeout(r, 400));
		expect(screen.container.querySelector('[role="listbox"]')).toBeNull();
	});

	it('picks the tag an alias belongs to', async () => {
		api.search.mockResolvedValue({ tags: [{ id: 1, name: 'british', aliases: [{ alias: 'brit' }], people_count: 3 }] });
		const { screen, input } = await mount([plain()]);
		await input.fill('brit');
		await expect.element(screen.getByRole('option', { name: /british/ })).toHaveTextContent('british 3 people');
		await userEvent.keyboard('{Enter}');
		await vi.waitFor(() => expect(api.previewTagMapping.mock.calls[0][0].tag_name).toBe('british'));
	});

	it('offers a look-alike before saving, once per name', async () => {
		const near_miss = { id: 1, name: 'british', people_count: 3 };
		api.previewTagMapping.mockResolvedValueOnce(counts({ near_miss }));
		const { pick, text, button } = await mount([plain()]);
		await pick('britsh');
		await vi.waitFor(() => expect(text()).toContain('Looks a lot like british (0 videos · 3 people) — use that instead?'));
		await button('Use existing').click();
		await vi.waitFor(() => expect(api.previewTagMapping.mock.lastCall![0].tag_name).toBe('british'));
		await vi.waitFor(() => expect(text()).not.toContain('Looks a lot like'));

		api.previewTagMapping.mockResolvedValue(counts({ near_miss: { id: 1, name: 'british' } }));
		await button('Pick another tag instead of british').click();
		await pick('britsh');
		await vi.waitFor(() => expect(text()).toContain('Looks a lot like british — use that instead?'));
		await button('Add as new anyway').click();
		expect(text()).not.toContain('Looks a lot like');
		await button('Save mapping').click();
		await vi.waitFor(() => expect(api.saveTagMapping.mock.calls[0][0].tag_name).toBe('britsh'));
	});

	it('does nothing while saving, and keeps every pick when it fails', async () => {
		let fail!: (e: Error) => void;
		api.saveTagMapping.mockImplementationOnce(() => new Promise((_, no) => (fail = no)));
		const { screen, pick, text, button, onclose, ondone } = await mount([plain()]);
		await pick('british');
		await screen.getByRole('radio', { name: /next refreshed/ }).click();
		await button('Save mapping').click();
		await expect.element(button('Cancel')).toBeDisabled();
		await userEvent.keyboard('{Escape}');
		expect(onclose).not.toHaveBeenCalled();

		fail(new Error('Could not reach the server.'));
		await vi.waitFor(() => expect(text()).toContain('Could not reach the server.'));
		await expect.element(screen.getByRole('radio', { name: /next refreshed/ })).toBeChecked();
		await expect.element(button('Pick another tag instead of british')).toBeInTheDocument();
		await expect.element(button('Save mapping')).toHaveFocus();
		expect(ondone).not.toHaveBeenCalled();
	});

	it('closes the suggestion list on the first Escape, and the editor on the next', async () => {
		api.search.mockResolvedValue({ tags: [{ id: 1, name: 'british' }] });
		const { screen, input, onclose } = await mount([plain()]);
		await input.fill('brit');
		await expect.element(screen.getByRole('listbox')).toBeInTheDocument();
		await userEvent.keyboard('{Escape}');
		await expect.element(screen.getByRole('listbox')).not.toBeInTheDocument();
		expect(onclose).not.toHaveBeenCalled();
		await userEvent.keyboard('{Escape}');
		expect(onclose).toHaveBeenCalledTimes(1);
	});
});

describe('TagMappingEditor, choosing what matches', () => {
	it('starts on the mapping in force, and shows the tag of a mapped choice', async () => {
		const { screen, text } = await mount([london]);
		const inForce = screen.getByRole('radio', { name: 'ends with “England, United Kingdom” → english' });
		await expect.element(inForce).toBeChecked();
		await expect.element(inForce).toHaveFocus();
		expect(text()).toContain('12 people have this tag because of this mapping.');
		await expect.element(screen.getByRole('group', { name: 'What matches' })).toBeInTheDocument();
	});

	it('drops a late count for an earlier match', async () => {
		const land: Array<(c: TagMappingCounts) => void> = [];
		api.previewTagMapping.mockImplementation(() => new Promise((r) => land.push(r)));
		const { screen, pick, text } = await mount([london]);
		await screen.getByRole('radio', { name: 'ends with “United Kingdom”' }).click();
		await pick('british');
		await vi.waitFor(() => expect(land).toHaveLength(1));
		await screen.getByRole('radio', { name: /^is / }).click();
		await vi.waitFor(() => expect(land).toHaveLength(2));
		expect(api.previewTagMapping.mock.calls.map((c) => [c[0].match_kind, c[0].value, c[0].tag_name])).toEqual([
			['ending', 'United Kingdom', 'british'],
			['whole', 'London, England, United Kingdom', 'british']
		]);
		land[1](counts({ matches: 1, already: 0, to_tag: 1 }));
		await vi.waitFor(() => expect(text()).toContain('1 person matches.'));
		land[0](counts({ matches: 61 }));
		await new Promise((r) => setTimeout(r, 20));
		expect(text()).toContain('1 person matches.');
	});

	it('goes back to a mapped choice on its own tag, never the one picked for another match', async () => {
		const { screen, pick, button } = await mount([london]);
		await screen.getByRole('radio', { name: 'ends with “United Kingdom”' }).click();
		await pick('british');
		await screen.getByRole('radio', { name: /→ english/ }).click();
		await expect.element(button('Pick another tag instead of english')).toBeInTheDocument();
	});

	it('starts a field with several values on the first that is not mapped', async () => {
		const { screen, text } = await mount([plain('British', mapping()), plain('Irish')]);
		const select = screen.getByRole('combobox', { name: 'Value' });
		await expect.element(select).toHaveValue('Irish');
		await expect.element(select).toHaveFocus();
		await userEvent.selectOptions(select, 'British');
		await vi.waitFor(() => expect(text()).toContain('is “British”'));
		expect(text()).toContain('42 people have this tag because of this mapping.');
	});
});

describe('TagMappingEditor, a mapping that exists', () => {
	it('just closes when nothing changed', async () => {
		const { button, onclose } = await mount([plain('British', mapping())]);
		await button('Save mapping').click();
		expect(onclose).toHaveBeenCalled();
		expect(api.saveTagMapping).not.toHaveBeenCalled();
	});

	it('offers to move people to another tag', async () => {
		api.previewTagMapping.mockResolvedValue(counts({ already: 0, to_tag: 42 }));
		const { screen, pick, button } = await mount([plain('British', mapping())]);
		await button('Pick another tag instead of british').click();
		await pick('uk');
		await expect.element(screen.getByRole('radio', { name: 'Move the 42 people now' })).toBeChecked();
		await screen.getByRole('radio', { name: 'Move each one when it is next refreshed' }).click();
		await button('Save mapping').click();
		await vi.waitFor(() =>
			expect(api.saveTagMapping).toHaveBeenCalledWith({
				field_key: 'nationality',
				match_kind: 'whole',
				value: 'British',
				tag_name: 'uk',
				existing: 'refresh'
			})
		);
	});

	it.each([
		[{ lose: 39, keep: 3, keep_reason: 'manual' }, '39 people lose “british”. 3 keep it, because you added it yourself.'],
		[{ lose: 1, keep: 1, keep_reason: 'other' }, '1 person loses “british”. 1 keeps it, for another reason.'],
		[{ lose: 0, keep: 2, keep_reason: 'other' }, 'Nobody loses “british”. 2 keep it, for another reason.']
	])('asks before deleting: %o', async (losses, words) => {
		api.previewTagMappingDelete.mockResolvedValue(losses);
		const { text, button, ondone } = await mount([plain('British', mapping())]);
		await button('Delete mapping').click();
		await vi.waitFor(() => expect(text()).toContain(`Delete this mapping? ${words}`));
		await expect.element(button('Keep it')).toHaveFocus();
		await button('Delete mapping').click();
		await vi.waitFor(() =>
			expect(ondone).toHaveBeenCalledWith({ line: 'Mapping deleted. 39 people lost “british”.', mapping: null })
		);
		expect(api.deleteTagMapping).toHaveBeenCalledWith(7);
	});

	it('keeps a late count for another tag out of the question', async () => {
		let fail!: (e: Error) => void;
		api.previewTagMapping.mockImplementationOnce(() => new Promise((_, no) => (fail = no)));
		const { pick, text, button } = await mount([plain('British', mapping())]);
		await button('Pick another tag instead of british').click();
		await pick('uk');
		await button('Delete mapping').click();
		await vi.waitFor(() => expect(text()).toContain('39 people lose “british”.'));
		fail(new ApiError(422, '/x', 'term is on the deny-list'));
		await new Promise((r) => setTimeout(r, 20));
		expect(text()).toContain('39 people lose “british”.');
		// The pick is still there to go back to, and is counted again.
		await button('Keep it').click();
		await vi.waitFor(() => expect(text()).toContain('42 people match.'));
		await expect.element(button('Pick another tag instead of uk')).toBeInTheDocument();
	});

	it('drops the question when a re-read of the person changes the match', async () => {
		const { screen, text, button } = await mount([plain('British', mapping())]);
		await button('Delete mapping').click();
		await vi.waitFor(() => expect(text()).toContain('39 people lose “british”.'));
		const irish = mapping({ id: 9, value: 'Irish', tag: { id: 3, name: 'irish' }, tagged: 5 });
		await screen.rerender({ values: [plain('Irish', irish)] });
		await vi.waitFor(() => expect(text()).toContain('5 people have this tag because of this mapping.'));
		expect(text()).not.toContain('Delete this mapping?');
		expect(api.deleteTagMapping).not.toHaveBeenCalled();
	});

	it('leaves out who keeps it when nobody does, and Keep it goes back', async () => {
		api.previewTagMappingDelete.mockResolvedValue({ lose: 42, keep: 0, keep_reason: '' });
		const { text, button } = await mount([plain('British', mapping())], { deleting: true });
		await vi.waitFor(() => expect(text()).toContain('42 people lose “british”.'));
		expect(text()).not.toMatch(/keeps? it,/);
		await button('Keep it').click();
		await vi.waitFor(() => expect(text()).toContain('because of this mapping.'));
		await expect.element(button('Delete mapping')).toHaveFocus();
		expect(api.deleteTagMapping).not.toHaveBeenCalled();
	});

	it('cannot delete without the number, and says why a delete failed', async () => {
		api.previewTagMappingDelete.mockRejectedValueOnce(new Error('Could not count.'));
		api.deleteTagMapping.mockRejectedValueOnce(new Error('Could not delete.'));
		const { text, button, ondone } = await mount([plain('British', mapping())], { deleting: true });
		await vi.waitFor(() => expect(text()).toContain('Could not count.'));
		await expect.element(button('Delete mapping')).toBeDisabled();
		await button('Try again').click();
		await button('Delete mapping').click();
		await vi.waitFor(() => expect(text()).toContain('Could not delete.'));
		expect(text()).toContain('39 people lose “british”.');
		expect(ondone).not.toHaveBeenCalled();
	});
});
