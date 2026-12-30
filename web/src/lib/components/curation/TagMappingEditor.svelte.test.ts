import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { userEvent } from 'vitest/browser';
import { ApiError } from '#lib/api.ts';
import type { MappedTag, TagGain, TagLoss, TagMapping, TagMappingCounts, TagMappingValue } from '#lib/types.ts';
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

const tag = (id: number, name: string, tagged = 42): MappedTag => ({ id, name, blocked: false, tagged });
const mapping = (over: Partial<TagMapping> = {}): TagMapping => ({
	id: 7,
	field_key: 'nationality',
	label: 'Nationality',
	match_kind: 'whole',
	value: 'British',
	tags: [tag(1, 'british')],
	tagged: 42,
	...over
});
const plain = (value = 'British', m: TagMapping | null = null): TagMappingValue => ({
	value,
	in_force: m?.id ?? 0,
	options: [{ match_kind: 'whole', value, mapping: m }]
});
const english = mapping({ id: 8, match_kind: 'ending', value: 'England, United Kingdom', tags: [tag(2, 'english', 12)], tagged: 12 });
const london: TagMappingValue = {
	value: 'London, England, United Kingdom',
	in_force: 8,
	options: [
		{ match_kind: 'whole', value: 'London, England, United Kingdom', mapping: null },
		{ match_kind: 'ending', value: 'England, United Kingdom', mapping: english },
		{ match_kind: 'ending', value: 'United Kingdom', mapping: null }
	]
};
const gain = (name = 'british', over: Partial<TagGain> = {}): TagGain => ({
	sent: name,
	id: null,
	name,
	gain: 39,
	already: 3,
	removed: 0,
	saved_to_files: false,
	near_miss: null,
	...over
});
const loss = (id: number, name: string, over: Partial<TagLoss> = {}): TagLoss => ({
	id,
	name,
	lose: 37,
	keep: 0,
	keep_reason: '',
	...over
});
const counts = (over: Partial<TagMappingCounts> = {}): TagMappingCounts => ({
	matches: 42,
	more_specific: 0,
	people: 39,
	add: [gain()],
	remove: [],
	outranked: [],
	...over
});
// The server's answer to whatever was sent.
type Sent = { add: string[]; remove: number[] };
const answer = async ({ add, remove }: Sent) =>
	counts({ add: add.map((n) => gain(n)), remove: remove.map((id) => loss(id, id === 1 ? 'british' : 'european')) });
const pair = () => mapping({ tags: [tag(1, 'british'), tag(2, 'european', 40)] });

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
	const chips = () =>
		[...screen.container.querySelectorAll('[data-take-off]')].map((b) => b.getAttribute('aria-label')!.replace('Take off ', ''));
	return { screen, ondone, onclose, text, input, pick, button, chips };
}

beforeEach(() => {
	for (const f of Object.values(api)) f.mockReset();
	api.search.mockResolvedValue({ tags: [] });
	api.previewTagMapping.mockImplementation(answer);
	api.saveTagMapping.mockResolvedValue({ mapping: mapping(), changed: 39 });
	api.previewTagMappingDelete.mockResolvedValue({ people: 39, tags: [loss(1, 'british', { lose: 39, keep: 3, keep_reason: 'manual' })] });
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
		const { screen, pick, text, button, input, ondone } = await mount([plain()]);
		await pick('british');
		await vi.waitFor(() => expect(text()).toContain('42 people match. 3 already have this tag.'));
		const match = { field_key: 'nationality', match_kind: 'whole', value: 'British', add: ['british'], remove: [] };
		expect(api.previewTagMapping).toHaveBeenCalledWith(match);
		await expect.element(screen.getByRole('radio', { name: 'Tag the other 39 now' })).toBeChecked();
		await expect.element(input).toHaveFocus();
		await expect.element(input).toHaveValue('');
		expect(text()).toContain('Added british');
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
		['a closer mapping', { matches: 61, people: 58, add: [gain('british', { gain: 58 })], more_specific: 12 }, ['61 people match. 3 already have this tag.', '12 others match a more specific mapping and keep its tags.'], 'Tag the other 58 now'],
		['removals', { add: [gain('british', { gain: 37, removed: 2 })] }, ['You removed this tag from 2 of them, so it stays off there.'], 'Tag the other 37 now'],
		['nobody has it yet', { add: [gain('british', { gain: 42, already: 0 })] }, ['42 people match.'], 'Tag the 42 people now'],
		['everyone has it', { people: 0, add: [gain('british', { gain: 0, already: 42 })] }, ['Everyone who matches already has “british”.'], null],
		['nobody left but removals', { people: 0, add: [gain('british', { gain: 0, already: 40, removed: 2 })] }, ['Nobody else to tag.', 'You removed this tag from 2 of them'], null],
		['nobody at all', { matches: 0, people: 0, add: [gain('british', { gain: 0, already: 0 })], more_specific: 1 }, ['Nobody else to tag.', '1 other matches a more specific mapping and keeps its tags.'], null],
		['a tag saved to files', { add: [gain('british', { saved_to_files: true })] }, ['“british” is saved to files. The next writeback adds it to the videos these people act in.'], 'Tag the other 39 now'],
		['a less specific mapping losing one', { outranked: [{ id: 5, name: 'islander', lose: 5 }] }, ['42 people match. 3 already have this tag. “islander”: 5 lose it, because a less specific mapping gave it.'], 'Tag the other 39 now'],
		['only a less specific mapping changing', { people: 1, add: [gain('british', { gain: 0, already: 42 })], outranked: [{ id: 5, name: 'islander', lose: 1 }] }, ['42 people match. 42 already have this tag. “islander”: 1 loses it, because'], 'Change them now']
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

	it.each<[number, string, string]>([
		[422, 'term is on the deny-list', '“brit” is on the deny-list.'],
		[409, 'that name already belongs to a category', 'that name already belongs to a category'],
		[400, 'name is too long', 'name is too long']
	])('puts a refused name back in the input (%i)', async (status, message, shown) => {
		api.previewTagMapping.mockRejectedValueOnce(new ApiError(status, '/x', message, { error: message, tag_name: 'brit' }));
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
		await vi.waitFor(() => expect(api.previewTagMapping.mock.calls[0][0].add).toEqual(['british']));
	});

	it('offers a look-alike before saving, once per name', async () => {
		const near_miss = { id: 1, name: 'british', people_count: 3 } as TagGain['near_miss'];
		api.previewTagMapping.mockResolvedValueOnce(counts({ add: [gain('britsh', { near_miss })] }));
		const { pick, text, button, chips } = await mount([plain()]);
		await pick('britsh');
		await vi.waitFor(() => expect(text()).toContain('Looks a lot like british (0 videos · 3 people) — use that instead?'));
		await button('Use existing').click();
		await vi.waitFor(() => expect(api.previewTagMapping.mock.lastCall![0].add).toEqual(['british']));
		await vi.waitFor(() => expect(text()).not.toContain('Looks a lot like'));
		expect(chips()).toEqual(['british']);

		api.previewTagMapping.mockResolvedValue(
			counts({ add: [gain('britsh', { near_miss: { id: 1, name: 'british' } as TagGain['near_miss'] })] })
		);
		await button('Take off british').click();
		await pick('britsh');
		await vi.waitFor(() => expect(text()).toContain('Looks a lot like british — use that instead?'));
		await button('Add as new anyway').click();
		expect(text()).not.toContain('Looks a lot like');
		await button('Save mapping').click();
		await vi.waitFor(() => expect(api.saveTagMapping.mock.calls[0][0].add).toEqual(['britsh']));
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
		await expect.element(button('Take off british')).toBeInTheDocument();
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

describe('TagMappingEditor, several tags', () => {
	it('adds a chip per tag, with a line for each and one save', async () => {
		api.previewTagMapping.mockImplementation(async ({ add }: Sent) =>
			counts({
				people: 42,
				add: add.map((n) => (n === 'european' ? gain(n, { gain: 40, already: 0, removed: 2, saved_to_files: true }) : gain(n)))
			})
		);
		const { screen, pick, text, button, input, chips, ondone } = await mount([plain()]);
		await pick('european');
		await pick('british');
		expect(chips()).toEqual(['european', 'british']);
		await vi.waitFor(() =>
			expect(text()).toContain(
				'42 people match. “european”: 40 gain it. You removed it from 2, so it stays off there.“british”: 39 gain it, 3 already have it.'
			)
		);
		await expect.element(input).toHaveFocus();
		expect(text()).toContain('“european” is saved to files.');
		await expect.element(screen.getByRole('radio', { name: 'Tag them now' })).toBeChecked();
		api.saveTagMapping.mockResolvedValue({ mapping: pair(), changed: 42 });
		await button('Save mapping').click();
		await vi.waitFor(() => expect(ondone).toHaveBeenCalled());
		expect(api.saveTagMapping.mock.calls).toEqual([
			[{ field_key: 'nationality', match_kind: 'whole', value: 'British', add: ['european', 'british'], remove: [], existing: 'now' }]
		]);
		expect(ondone.mock.calls[0][0].line).toBe('Saved. Tags changed on 42 people.');
	});

	it('shares one file line, and has no choice when nobody would change', async () => {
		api.previewTagMapping.mockImplementation(async ({ add }: Sent) =>
			counts({ people: 0, add: add.map((n) => gain(n, { gain: 0, already: 42, saved_to_files: true })) })
		);
		const { screen, pick, text } = await mount([plain()]);
		await pick('british');
		await pick('european');
		await vi.waitFor(() => expect(text()).toContain('“british”: nobody gains it, 42 already have it.“european”: nobody gains it, 42 already have it.'));
		expect(text()).toContain('“british” and “european” are saved to files. The next writeback adds them to the videos');
		expect(screen.container.querySelector('input[type="radio"]')).toBeNull();
	});

	it('adds nothing for a tag that is already a chip, by name or alias', async () => {
		api.search.mockResolvedValue({ tags: [{ id: 1, name: 'british', aliases: [{ alias: 'brit' }] }] });
		const { screen, pick, input, chips } = await mount([plain('British', mapping())]);
		await pick('British');
		expect(chips()).toEqual(['british']);
		await input.fill('brit');
		await new Promise((r) => setTimeout(r, 400));
		await expect.element(screen.getByRole('option', { name: /^british/ })).not.toBeInTheDocument();
		// The server knows the alias when the suggestions didn't.
		api.previewTagMapping.mockResolvedValueOnce(counts({ people: 0, add: [gain('british', { sent: 'brit', id: 1 })] }));
		await userEvent.keyboard('{Enter}');
		await vi.waitFor(() => expect(chips()).toEqual(['british']));
		await expect.element(input).toHaveValue('');
	});

	it('moves the focus to the next ×, then to the input, and forgets a change put back', async () => {
		const { pick, text, button, input, chips } = await mount([plain('British', pair())]);
		expect(text()).toContain('“british”: 42 people have it because of this mapping.“european”: 40 people have it because of this mapping.');
		await button('Take off british').click();
		await expect.element(button('Take off european')).toHaveFocus();
		await vi.waitFor(() => expect(api.previewTagMapping.mock.lastCall![0]).toMatchObject({ add: [], remove: [1] }));
		await button('Take off european').click();
		await expect.element(input).toHaveFocus();
		await pick('european');
		await pick('british');
		expect(chips()).toEqual(['british', 'european']);
		await vi.waitFor(() => expect(text()).toContain('because of this mapping.'));
	});

	it('adds and takes off in one save', async () => {
		api.previewTagMapping.mockImplementation(async (req: Sent) =>
			counts({
				people: 42,
				add: req.add.map((n) => gain(n, { gain: 42, already: 0 })),
				remove: req.remove.map((id) => loss(id, 'european', { keep: 3, keep_reason: 'manual' }))
			})
		);
		const { screen, pick, text, button, ondone } = await mount([plain('British', pair())]);
		await button('Take off european').click();
		await pick('islander');
		await vi.waitFor(() =>
			expect(text()).toContain('42 people match. “islander”: 42 gain it. “european”: 37 lose it. 3 keep it, because you added it yourself.')
		);
		await expect.element(screen.getByRole('radio', { name: 'Change them now' })).toBeChecked();
		await screen.getByRole('radio', { name: 'Change each one when it is next refreshed' }).click();
		await button('Save mapping').click();
		await vi.waitFor(() => expect(ondone).toHaveBeenCalled());
		expect(api.saveTagMapping.mock.calls[0][0]).toMatchObject({ add: ['islander'], remove: [2], existing: 'refresh' });
		expect(ondone.mock.calls[0][0].line).toBe('Saved. Each match changes when it is next refreshed.');
	});

	it('shows a new tag once when the page re-reads the mapping before closing', async () => {
		const { screen, pick, chips } = await mount([plain('British', mapping())]);
		await pick('european');
		expect(chips()).toEqual(['british', 'european']);
		await screen.rerender({ values: [plain('British', pair())] });
		expect(chips()).toEqual(['british', 'european']);
	});

	it('will not save a mapping with no tag', async () => {
		const { text, button, input, onclose } = await mount([plain('British', mapping())]);
		await button('Take off british').click();
		await button('Save mapping').click();
		await expect.element(input).toHaveFocus();
		expect(text()).toContain('A mapping needs at least one tag. To stop tagging, delete the mapping.');
		expect(text()).not.toMatch(/Counting|match\./);
		expect(api.previewTagMapping).not.toHaveBeenCalled();
		expect(api.saveTagMapping).not.toHaveBeenCalled();
		expect(onclose).not.toHaveBeenCalled();
	});

	it('does not save over text left in the input', async () => {
		const { pick, text, button, input } = await mount([plain()]);
		await pick('british');
		await input.fill('euro');
		await button('Save mapping').click();
		await vi.waitFor(() => expect(text()).toContain('Press Enter to add “euro”, or clear it.'));
		await expect.element(input).toHaveFocus();
		expect(api.saveTagMapping).not.toHaveBeenCalled();
		await input.fill('');
		expect(text()).not.toContain('Press Enter');
		await button('Save mapping').click();
		await vi.waitFor(() => expect(api.saveTagMapping).toHaveBeenCalled());
	});

	it('keeps the other tags when one is refused', async () => {
		const { pick, text, button, input, chips } = await mount([plain()]);
		await pick('british');
		await vi.waitFor(() => expect(text()).toContain('42 people match.'));
		api.previewTagMapping.mockRejectedValueOnce(new ApiError(422, '/x', 'term is on the deny-list', { tag_name: 'brit' }));
		await pick('brit');
		await vi.waitFor(() => expect(text()).toContain('“brit” is on the deny-list.'));
		await expect.element(input).toHaveValue('brit');
		expect(chips()).toEqual(['british']);
		await vi.waitFor(() => expect(text()).toContain('42 people match.'));
		await expect.element(button('Save mapping')).toBeEnabled();
	});

	it('leaves alone what the owner is typing when an earlier name is refused', async () => {
		let fail!: (e: Error) => void;
		api.previewTagMapping.mockImplementationOnce(() => new Promise((_, no) => (fail = no)));
		const { pick, text, input, chips } = await mount([plain()]);
		await pick('people');
		await input.fill('euro');
		fail(new ApiError(409, '/x', 'that name already belongs to a category', { tag_name: 'people' }));
		await vi.waitFor(() => expect(text()).toContain('“people”: that name already belongs to a category'));
		await expect.element(input).toHaveValue('euro');
		expect(chips()).toEqual([]);
		await input.fill('european');
		expect(text()).toContain('“people”: that name already belongs to a category');
		await userEvent.keyboard('{Enter}');
		await vi.waitFor(() => expect(text()).not.toContain('“people”'));
		expect(chips()).toEqual(['european']);
	});

	it('shows a refusal it cannot place, and asks only once', async () => {
		api.previewTagMapping.mockRejectedValue(new ApiError(422, '/x', 'term is on the deny-list', { tag_name: 'other' }));
		const { pick, text, chips } = await mount([plain()]);
		await pick('british');
		await vi.waitFor(() => expect(text()).toContain('term is on the deny-list Try again'));
		expect(chips()).toEqual(['british']);
		expect(api.previewTagMapping).toHaveBeenCalledTimes(1);
	});

	it('offers look-alikes one at a time, and swaps the chip in its place', async () => {
		api.previewTagMapping.mockImplementation(async ({ add }: Sent) =>
			counts({
				add: add.map((n) =>
					gain(n, { near_miss: n.endsWith('x') ? ({ id: n.length, name: n.slice(0, -1) } as TagGain['near_miss']) : null })
				)
			})
		);
		const { pick, text, button, chips } = await mount([plain()]);
		await pick('britishx');
		await pick('europeanx');
		await vi.waitFor(() => expect(text()).toContain('“britishx” looks a lot like british — use that instead?'));
		expect(text()).not.toContain('“europeanx” looks');
		await button('Use existing').click();
		await vi.waitFor(() => expect(text()).toContain('“europeanx” looks a lot like european'));
		expect(chips()).toEqual(['british', 'europeanx']);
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

	it('names every tag of a mapped choice', async () => {
		const { screen } = await mount([
			{
				...london,
				options: london.options.map((o) => (o.mapping ? { ...o, mapping: { ...o.mapping, tags: pair().tags } } : o))
			}
		]);
		await expect
			.element(screen.getByRole('radio', { name: 'ends with “England, United Kingdom” → british, european' }))
			.toBeChecked();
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
		expect(api.previewTagMapping.mock.calls.map((c) => [c[0].match_kind, c[0].value, c[0].add])).toEqual([
			['ending', 'United Kingdom', ['british']],
			['whole', 'London, England, United Kingdom', ['british']]
		]);
		land[1](counts({ matches: 1, people: 1, add: [gain('british', { gain: 1, already: 0 })] }));
		await vi.waitFor(() => expect(text()).toContain('1 person matches.'));
		land[0](counts({ matches: 61 }));
		await new Promise((r) => setTimeout(r, 20));
		expect(text()).toContain('1 person matches.');
	});

	it('goes back to a mapped choice on its own tags, never those picked for another match', async () => {
		const { screen, pick, chips } = await mount([london]);
		await screen.getByRole('radio', { name: 'ends with “United Kingdom”' }).click();
		await pick('british');
		await screen.getByRole('radio', { name: /→ english/ }).click();
		await vi.waitFor(() => expect(chips()).toEqual(['english']));
		await screen.getByRole('radio', { name: /^is / }).click();
		await vi.waitFor(() => expect(chips()).toEqual(['british']));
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

	it('swaps its only tag for another', async () => {
		const { screen, pick, button, ondone } = await mount([plain('British', mapping())]);
		await button('Take off british').click();
		await pick('uk');
		await expect.element(screen.getByRole('radio', { name: 'Change them now' })).toBeChecked();
		await button('Save mapping').click();
		await vi.waitFor(() =>
			expect(api.saveTagMapping).toHaveBeenCalledWith({
				field_key: 'nationality',
				match_kind: 'whole',
				value: 'British',
				add: ['uk'],
				remove: [1],
				existing: 'now'
			})
		);
		await vi.waitFor(() => expect(ondone.mock.calls[0][0].line).toBe('Saved. Tags changed on 39 people.'));
	});

	it.each<[Partial<TagLoss>, string]>([
		[{ lose: 39, keep: 3, keep_reason: 'manual' }, '39 people lose “british”. 3 keep it, because you added it yourself.'],
		[{ lose: 1, keep: 1, keep_reason: 'other' }, '1 person loses “british”. 1 keeps it, for another reason.'],
		[{ lose: 0, keep: 2, keep_reason: 'other' }, 'Nobody loses “british”. 2 keep it, for another reason.']
	])('asks before deleting: %o', async (losses, words) => {
		api.previewTagMappingDelete.mockResolvedValue({ people: losses.lose, tags: [loss(1, 'british', losses)] });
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

	it('asks with a line for each tag, one that was taken off earlier included', async () => {
		api.previewTagMappingDelete.mockResolvedValue({
			people: 42,
			tags: [
				loss(1, 'british', { lose: 39, keep: 3, keep_reason: 'manual' }),
				loss(2, 'european', { lose: 1 }),
				loss(3, 'islander', { lose: 0, keep: 1, keep_reason: 'other' })
			]
		});
		api.deleteTagMapping.mockResolvedValue({ lost: 42 });
		const { text, button, ondone } = await mount([plain('British', pair())], { deleting: true });
		await vi.waitFor(() =>
			expect(text()).toContain(
				'“british”: 39 people lose it. 3 keep it, because you added it yourself.“european”: 1 person loses it.“islander”: nobody loses it. 1 keeps it, for another reason.'
			)
		);
		await button('Delete mapping').click();
		await vi.waitFor(() => expect(ondone.mock.calls[0][0].line).toBe('Mapping deleted. 42 people lost a tag.'));
	});

	it('keeps a late count for another tag out of the question', async () => {
		let fail!: (e: Error) => void;
		api.previewTagMapping.mockImplementationOnce(() => new Promise((_, no) => (fail = no)));
		const { pick, text, button } = await mount([plain('British', mapping())]);
		await pick('uk');
		await button('Delete mapping').click();
		await vi.waitFor(() => expect(text()).toContain('39 people lose “british”.'));
		fail(new ApiError(422, '/x', 'term is on the deny-list', { tag_name: 'uk' }));
		await new Promise((r) => setTimeout(r, 20));
		expect(text()).toContain('39 people lose “british”.');
		// The pick is still there to go back to, and is counted again.
		await button('Keep it').click();
		await vi.waitFor(() => expect(text()).toContain('42 people match.'));
		await expect.element(button('Take off uk')).toBeInTheDocument();
	});

	it('drops the question when a re-read of the person changes the match', async () => {
		const { screen, text, button } = await mount([plain('British', mapping())]);
		await button('Delete mapping').click();
		await vi.waitFor(() => expect(text()).toContain('39 people lose “british”.'));
		const irish = mapping({ id: 9, value: 'Irish', tags: [tag(3, 'irish', 5)], tagged: 5 });
		await screen.rerender({ values: [plain('Irish', irish)] });
		await vi.waitFor(() => expect(text()).toContain('5 people have this tag because of this mapping.'));
		expect(text()).not.toContain('Delete this mapping?');
		expect(api.deleteTagMapping).not.toHaveBeenCalled();
	});

	it('leaves out who keeps it when nobody does, and Keep it goes back', async () => {
		api.previewTagMappingDelete.mockResolvedValue({ people: 42, tags: [loss(1, 'british', { lose: 42 })] });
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
