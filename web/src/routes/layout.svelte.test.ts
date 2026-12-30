import { beforeEach, describe, expect, it, vi } from 'vitest';
import { createRawSnippet } from 'svelte';
import { render } from 'vitest-browser-svelte';
import { userEvent } from 'vitest/browser';
import type { QueryParseResult } from '#lib/query.ts';
import { navSearch } from '#lib/navSearch.svelte.ts';
import { rowsAppearUnderPointer } from '#lib/test/restingPointer.ts';
import Layout from './+layout.svelte';

// F87 P0-16 (testing-strategy §57 W5): what Enter does in the nav box, by page, reader and
// query, and that the panel's footer says the same.
const { goto, route, activity, parseQuery, search } = vi.hoisted(() => ({
	goto: vi.fn(),
	route: { id: '/people' as string },
	activity: { data: null, caps: null, effectiveOwner: true, isOwner: false, needToken: false, start: () => {}, stop: () => {} },
	parseQuery: vi.fn<(...a: unknown[]) => Promise<QueryParseResult>>(),
	search: vi.fn<() => Promise<object>>()
}));
vi.mock('$app/navigation', () => ({ goto, afterNavigate: vi.fn(), onNavigate: vi.fn(), beforeNavigate: vi.fn(), replaceState: vi.fn() }));
vi.mock('$app/state', () => ({
	page: {
		get route() {
			return route;
		},
		get url() {
			return new URL(location.href);
		}
	}
}));
vi.mock('#lib/activity.svelte.ts', () => ({ activity }));
vi.mock('#lib/api.ts', async (importOriginal) => {
	const real = await importOriginal<typeof import('#lib/api.ts')>();
	const empty = { queryPersonTags: async () => ({ tags: [] }), search, queryFields: async () => ({ fields: [] }) };
	return { ...real, api: { ...real.api, ...empty, parseQuery } };
});

const PEOPLE = 'Enter filters people · Tab inserts suggestion';
const VIDEOS = 'Enter searches videos · Tab inserts suggestion';
const TAG = 'tag:"story time"';

async function type(text: string, { at = '/people', owner = true, search = '' } = {}) {
	route.id = at;
	activity.effectiveOwner = owner;
	history.replaceState(null, '', at + search);
	const screen = await render(Layout, { children: createRawSnippet(() => ({ render: () => '<p>page</p>' })) });
	await screen.getByLabelText('Search everything').fill(text);
	return screen;
}

beforeEach(() => {
	localStorage.clear();
	navSearch.clear();
	navSearch.activeTab = 'all';
	goto.mockReset();
	search.mockReset().mockResolvedValue({});
	parseQuery.mockReset().mockResolvedValue({ ok: true, canonical: 'tag:12', tree: { kind: 'cond', expr: 'tag:12' } });
});

// NS7 (testing-strategy §67): the box on arrival, before the page under it is drawn.
describe('the nav box on arrival', () => {
	const arriveAt = async (id: string, url: string) => {
		navSearch.query = 'har';
		route.id = id;
		history.replaceState(null, '', url);
		let seen = '';
		const children = createRawSnippet(() => {
			seen = navSearch.query;
			return { render: () => '<p>page</p>' };
		});
		const screen = await render(Layout, { children });
		return { box: screen.getByLabelText('Search everything'), seen };
	};

	it.each(['/media/[id]', '/films/[id]', '/people/[id]', '/studios/[id]', '/tags/[id]'])('is empty on %s', async (id) => {
		const { box, seen } = await arriveAt(id, id.replace('[id]', '5'));
		await expect.element(box).toHaveValue('');
		expect(seen).toBe('');
	});

	it.each(['/', '/people', '/studios', '/tags', '/people/[id]', '/search'])("has %s's own text", async (id) => {
		const { box, seen } = await arriveAt(id, `${id.replace('[id]', '5')}?q=ana`);
		await expect.element(box).toHaveValue('ana');
		expect(seen).toBe('ana');
	});

	it('is kept, tab and all, when a run opened the video by itself, and no other', async () => {
		navSearch.activeTab = 'studios';
		navSearch.keepAt = '/media/5';
		const kept = await arriveAt('/media/[id]', '/media/5?run=x');
		await expect.element(kept.box).toHaveValue('har');
		expect(navSearch.activeTab).toBe('studios');
		navSearch.keepAt = '/media/6'; // the reader went elsewhere while the run was moving on
		const { seen } = await arriveAt('/media/[id]', '/media/5');
		expect(seen).toBe('');
		navSearch.keepAt = '';
	});

	it('is left alone on a page with no list', async () => {
		const { box } = await arriveAt('/films', '/films');
		await expect.element(box).toHaveValue('har');
	});
});

describe('Enter in the nav box', () => {
	it("filters the People list with the owner's tag query, keeping the filters and sort", async () => {
		const screen = await type(TAG, { search: '?link=linked&sort=count&expr=tag%3A9' });
		await expect.element(screen.getByText(PEOPLE)).toBeInTheDocument();
		await userEvent.keyboard('{Enter}');
		await expect.poll(() => goto.mock.calls).toEqual([['/people?link=linked&sort=count&expr=tag%3A12']]);
		expect(parseQuery).toHaveBeenLastCalledWith(TAG, false, true);
		expect(navSearch.query).toBe(TAG);
		await expect.element(screen.getByText(PEOPLE)).not.toBeInTheDocument(); // the panel closed
	});

	it.each([
		['a query with another field', `${TAG} duration:<2m`, {}],
		['a query with a bare word', `${TAG} funny`, {}],
		['another page', TAG, { at: '/studios' }],
		['browse', TAG, { at: '/' }],
		["a person's page", TAG, { at: '/people/[id]' }]
	])('searches videos for %s', async (_, text, opts) => {
		const screen = await type(text, { search: '?link=linked', ...opts });
		await expect.element(screen.getByText(VIDEOS)).toBeInTheDocument();
		await userEvent.keyboard('{Enter}');
		await expect.poll(() => goto.mock.calls).toEqual([['/?expr=tag%3A12']]);
		expect(parseQuery).toHaveBeenLastCalledWith(text, false, false);
	});

	it("filters the People list with a visitor's tag query too, keeping a clicked value (F101 P0-6)", async () => {
		const screen = await type(TAG, { owner: false, search: '?attr=nationality&value=British' });
		await expect.element(screen.getByText(PEOPLE)).toBeInTheDocument();
		await userEvent.keyboard('{Enter}');
		await expect.poll(() => goto.mock.calls).toEqual([['/people?attr=nationality&value=British&expr=tag%3A12']]);
		expect(parseQuery).toHaveBeenLastCalledWith(TAG, false, true);
	});

	it('searches videos when the box is set to another tab', async () => {
		const screen = await type(TAG);
		navSearch.activeTab = 'videos';
		await expect.element(screen.getByText(VIDEOS)).toBeInTheDocument();
	});

	it('changes the footer as the query stops being Tags only', async () => {
		const screen = await type(TAG);
		await expect.element(screen.getByText(PEOPLE)).toBeInTheDocument();
		await screen.getByLabelText('Search everything').fill(`${TAG} duration:<2m`);
		await expect.element(screen.getByText(VIDEOS)).toBeInTheDocument();
	});

	it('keeps a filter changed while the query is being read', async () => {
		let answer!: (r: QueryParseResult) => void;
		await type(TAG, { search: '?sort=count' });
		parseQuery.mockReturnValue(new Promise((r) => (answer = r)));
		await userEvent.keyboard('{Enter}');
		history.replaceState(null, '', '/people?sort=count&link=linked');
		answer({ ok: true, canonical: 'tag:12', tree: { kind: 'cond', expr: 'tag:12' } });
		await expect.poll(() => goto.mock.calls).toEqual([['/people?sort=count&link=linked&expr=tag%3A12']]);
	});

	it('runs nothing for a refused query', async () => {
		parseQuery.mockResolvedValue({ ok: false, error: { code: 'unknown_name', message: 'No Tag called "x".', start: 4, end: 5 } });
		const screen = await type('tag:x');
		await userEvent.keyboard('{Enter}');
		await expect.element(screen.getByText('No Tag called "x".')).toBeInTheDocument();
		expect(goto).not.toHaveBeenCalled();
	});
});

// HOLODEX-713 (testing-strategy §68): rows that appear under a resting pointer leave the
// highlight and the Tab stop alone. The pickers are in lib/components/restingPointer.svelte.test.ts.
describe('rows appearing under a resting pointer in the nav box', () => {
	const lit = () => [...document.querySelectorAll('[role=option][aria-selected=true]')].map((o) => o.textContent?.trim());

	it('leaves Tab inserting the first suggestion', async () => {
		search.mockResolvedValue({ tags: [{ id: 1, name: 'science' }, { id: 2, name: 'scifi' }] });
		const screen = await type('tag:sci', { at: '/films' });
		const box = screen.getByLabelText('Search everything');
		const row = screen.getByRole('option', { name: 'scifi' });
		await rowsAppearUnderPointer(row, () => box.fill(''), () => box.fill('tag:sci'));
		expect(lit()).toEqual([]);
		await userEvent.keyboard('{Tab}');
		await expect.element(box).toHaveValue('tag:science ');
	});

	it('leaves the first result as the Tab stop', async () => {
		search.mockResolvedValue({ people: [{ id: 1, name: 'Har One' }, { id: 2, name: 'Har Two' }] });
		const screen = await type('har', { at: '/films' });
		const box = screen.getByLabelText('Search everything');
		const row = screen.getByRole('option', { name: /Har Two/ });
		await rowsAppearUnderPointer(row, () => box.fill(''), () => box.fill('har'));
		expect(lit()).toEqual([expect.stringContaining('Har One')]);
		await userEvent.keyboard('{Tab}{Tab}{Tab}'); // the ×, the tabs, the results
		await expect.element(screen.getByRole('option', { name: /Har One/ })).toHaveFocus();
	});

	it('highlights no recent search', async () => {
		localStorage.setItem('holodex-search-history', JSON.stringify(['one', 'two']));
		const screen = await type('', { at: '/films' });
		const box = screen.getByLabelText('Search everything');
		await box.click();
		const row = screen.getByRole('option', { name: 'two' });
		await rowsAppearUnderPointer(row, () => box.fill('zzz'), () => box.fill(''));
		expect(lit()).toEqual([]);
		await expect.element(row).toHaveAttribute('tabindex', '-1');
		await row.hover({ position: { x: 3, y: 3 } });
		await expect.element(row).toHaveAttribute('aria-selected', 'true');
	});
});
