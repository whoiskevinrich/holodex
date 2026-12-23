import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import type { Person, Tag } from '#lib/types.ts';
import Page from './+page.svelte';

// F97 P0-4 (testing-strategy §55): the people on a tag's page.
const { api, activity } = vi.hoisted(() => ({
	api: { personImageURL: () => 'data:,', getTag: vi.fn(), listMedia: vi.fn(), listFilms: vi.fn() },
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
