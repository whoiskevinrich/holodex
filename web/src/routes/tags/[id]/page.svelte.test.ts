import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import type { Person, Tag } from '#lib/types.ts';
import Page from './+page.svelte';

// F97 P0-4 (testing-strategy §55): the people on a tag's page.
const { api, activity } = vi.hoisted(() => ({
	api: { personImageURL: () => 'data:,', getTag: vi.fn(), setTagWriteback: vi.fn(), listMedia: vi.fn(), listFilms: vi.fn() },
	activity: { data: null, caps: null, error: '', loading: false, effectiveOwner: false, needToken: false, start: () => {}, stop: () => {} }
}));
vi.mock('#lib/api.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/api.ts')>()),
	api
}));
vi.mock('#lib/activity.svelte.ts', () => ({ activity }));
vi.mock('$app/state', () => ({ page: { params: { id: '5' }, url: new URL('http://localhost/tags/5') } }));
vi.mock('$app/navigation', () => ({ goto: vi.fn(), afterNavigate: vi.fn(), beforeNavigate: vi.fn(), replaceState: vi.fn(), pushState: vi.fn() }));

const people = (n: number) =>
	Array.from({ length: n }, (_, i) => ({ id: i + 1, ref: `person:${i + 1}`, name: `Person ${i + 1}` }) as Person);
async function open(tag: Partial<Tag>, n: number, videos: number) {
	api.getTag.mockResolvedValue({ tag: { id: 5, ref: 'tag:5', name: 'comedian', ...tag }, people: people(n) });
	api.listMedia.mockResolvedValue({ items: [], total: videos });
	return render(Page);
}

// The line under the tag's name; the grid below repeats the bare video count.
const countLine = (c: HTMLElement) =>
	[...c.querySelectorAll('p')].find((p) => /^\d+ videos?/.test(p.textContent!.trim()))!.textContent!.trim();

beforeEach(() => {
	activity.effectiveOwner = false;
	api.listFilms.mockResolvedValue({ items: [], total: 0 });
});

describe('/tags/[id] people (F97)', () => {
	it('counts and lists them for everyone', async () => {
		const screen = await open({}, 4, 0);
		await expect.element(screen.getByText('0 videos · 4 people')).toBeInTheDocument();
		await expect.element(screen.getByRole('heading', { name: 'People' })).toBeInTheDocument();
		await expect.element(screen.getByText('No videos for this tag.')).toBeInTheDocument();
	});

	it("puts the owner's hidden-video notes next to the video count", async () => {
		activity.effectiveOwner = true;
		const screen = await open({ missing_count: 3 }, 1, 0);
		await expect.element(screen.getByText(/missing/).first()).toBeInTheDocument();
		expect(countLine(screen.container)).toBe('0 videos · 3 missing · 1 person');
	});

	it('has no People section and no people count with nobody', async () => {
		const screen = await open({}, 0, 0);
		await expect.element(screen.getByText('No videos for this tag.')).toBeInTheDocument();
		expect(countLine(screen.container)).toBe('0 videos');
		await expect.element(screen.getByRole('heading', { name: 'People' })).not.toBeInTheDocument();
	});
});

// F98 P0-1, P0-7 (testing-strategy §58): the two switches and what a sync will write.
describe('/tags/[id] file writeback (F98)', () => {
	const british = (over: Partial<Tag> = {}): Partial<Tag> => ({
		name: 'british',
		writeback_enabled: true,
		writeback_from_people: false,
		writeback_counts: { tagged: 12, from_actors: 0, leaving: 0 },
		...over
	});
	const video = { name: "Save british to a video's file when the video is tagged british" };
	const actor = { name: "Save british to a video's file when british comes from one of its actors" };

	it('changes one switch at a time and updates the sync text', async () => {
		activity.effectiveOwner = true;
		const screen = await open(british(), 0, 0);
		await expect.element(screen.getByRole('switch', video)).toBeChecked();
		await expect.element(screen.getByRole('switch', actor)).not.toBeChecked();
		await expect.element(screen.getByText('Writes 12 videos with this tag.')).toBeInTheDocument();

		api.setTagWriteback.mockResolvedValue({
			tag: { id: 5, ...british({ writeback_from_people: true, writeback_counts: { tagged: 12, from_actors: 29, leaving: 0 } }) }
		});
		await screen.getByRole('switch', actor).click();
		expect(api.setTagWriteback).toHaveBeenLastCalledWith(5, { from_people: true });
		await expect.element(screen.getByRole('switch', actor)).toBeChecked();
		await expect
			.element(screen.getByText('Writes 41 videos: 12 with this tag, 29 through their actors.'))
			.toBeInTheDocument();
	});

	it('names the tag in both switch lines', async () => {
		activity.effectiveOwner = true;
		const screen = await open(british(), 0, 0);
		await expect.element(screen.getByText('when the video is tagged “british”')).toBeInTheDocument();
		await expect.element(screen.getByText('when “british” comes from one of its actors')).toBeInTheDocument();
	});

	it('puts a switch back and says why when the save fails', async () => {
		activity.effectiveOwner = true;
		const screen = await open(british(), 0, 0);
		api.setTagWriteback.mockRejectedValue(new Error('no connection'));
		await screen.getByRole('switch', video).click();
		await expect.element(screen.getByRole('alert')).toHaveTextContent('no connection');
		await expect.element(screen.getByRole('switch', video)).toBeChecked();
	});

	it('syncs a tag no video has while a file still holds it', async () => {
		activity.effectiveOwner = true;
		const screen = await open(british({ writeback_counts: { tagged: 0, from_actors: 0, leaving: 3 } }), 0, 0);
		await expect.element(screen.getByText('3 files will lose it.')).toBeInTheDocument();
		await expect.element(screen.getByRole('button', { name: 'Sync writeback now' })).toBeEnabled();
	});

	it('is not there for a visitor', async () => {
		const screen = await open(british(), 0, 0);
		await expect.element(screen.getByText('No videos for this tag.')).toBeInTheDocument();
		expect(screen.container.querySelector('[role=switch]')).toBeNull();
	});
});
