import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { createRawSnippet, tick } from 'svelte';
import { lastNavigation } from '#lib/lastNavigation.ts';
import { navSearch } from '#lib/navSearch.svelte.ts';
import EntityVideos from '#lib/components/entity/EntityVideos.svelte';
import People from './people/+page.svelte';
import Studios from './studios/+page.svelte';
import Tags from './tags/+page.svelte';

// NS7 (HOLODEX-708, testing-strategy §67): each list's search text lives in its own URL. The
// moves between pages are the nav harness's; here is what one page does with its URL and box.
type Opts = { q?: string; link?: string; limit?: number };
const { api, activity, nav } = vi.hoisted(() => {
	const list = () => vi.fn<(o: Opts) => Promise<unknown>>();
	return {
		api: {
			listPeople: list(),
			listStudios: list(),
			listTags: list(),
			listMedia: list(),
			pageCategories: vi.fn(async () => ({ items: [], total: 0 })),
			filterFields: vi.fn(async () => ({ fields: [] })),
			duplicates: vi.fn(async () => ({ items: [], groups: [], total: 0, counts: {} })),
			search: vi.fn(async () => ({})),
			parseQuery: vi.fn(async () => ({ ok: false, error: { code: 'x', message: 'x', start: 0, end: 0 } }))
		},
		activity: { data: null, caps: { owner: true }, effectiveOwner: true, isOwner: true },
		nav: { arrive: [] as ((n: { to: { url: URL } }) => void)[] }
	};
});
vi.mock('#lib/api.ts', async (importOriginal) => {
	const real = await importOriginal<typeof import('#lib/api.ts')>();
	return { ...real, api: { ...real.api, ...api } };
});
vi.mock('#lib/activity.svelte.ts', () => ({ activity }));
vi.mock('$app/state', () => ({
	page: {
		get url() {
			return new URL(location.href);
		}
	}
}));
vi.mock('$app/navigation', () => ({
	goto: vi.fn(),
	afterNavigate: (cb: (n: { to: { url: URL } }) => void) => nav.arrive.push(cb),
	beforeNavigate: vi.fn(),
	replaceState: (url: string) => history.replaceState(history.state, '', url)
}));

const snippet = createRawSnippet(() => ({ render: () => '<p>hero</p>' }));
const PAGES = {
	'/people': { scope: 'people', read: api.listPeople, open: () => render(People) },
	'/studios': { scope: 'studios', read: api.listStudios, open: () => render(Studios) },
	'/tags': { scope: 'tags', read: api.listTags, open: () => render(Tags) },
	'/people/9': {
		scope: 'videos',
		read: api.listMedia,
		open: () => render(EntityVideos, { name: 'Ana', facet: { person: [9] }, empty: 'None', scrollKey: 'person:9', hero: snippet })
	}
} as const;
type Path = keyof typeof PAGES;

/** Open a page the way the root layout does: the box first, then the page. */
async function open(path: Path, search = '') {
	history.replaceState(null, '', path + search);
	navSearch.arrive(PAGES[path].scope, new URLSearchParams(search));
	return PAGES[path].open();
}
/** A navigation that lands on the page already open. */
async function arrive(path: string) {
	history.replaceState(null, '', path);
	for (const cb of nav.arrive) cb({ to: { url: new URL(location.href) } });
	await tick();
}
const asked = (path: Path) => PAGES[path].read.mock.calls.map(([o]) => o.q || '');

beforeEach(() => {
	localStorage.clear();
	sessionStorage.clear();
	nav.arrive.length = 0;
	lastNavigation.type = 'link';
	for (const p of Object.values(PAGES)) p.read.mockReset().mockResolvedValue({ items: [], total: 0, letters: {} });
});

describe.each(Object.keys(PAGES) as Path[])('%s search text', (path) => {
	it('goes in the URL beside the sort, and out of it when the box empties', async () => {
		await open(path, '?sort=random');
		navSearch.query = ' ana ';
		await expect.poll(() => location.search).toBe('?q=ana&sort=random');
		await expect.poll(() => asked(path).at(-1)).toBe('ana');
		navSearch.query = '';
		await expect.poll(() => location.search).toBe('?sort=random');
		await expect.poll(() => asked(path).at(-1)).toBe('');
	});

	it('filters the first read of a reload, a shared link or Back', async () => {
		await open(path, '?q=ana');
		await expect.poll(() => asked(path).length).toBeGreaterThan(0);
		// The entity page also reads its unfiltered count, one row of it.
		const reads = PAGES[path].read.mock.calls.map(([o]) => o).filter((o) => o.limit !== 1);
		expect(reads.every((o) => o.q === 'ana')).toBe(true);
		expect(location.search).toBe('?q=ana');
	});

	it('follows the URL on a same-page arrival, in both directions', async () => {
		await open(path);
		navSearch.query = 'ana';
		await expect.poll(() => location.search).toBe('?q=ana');
		await arrive(path);
		expect(navSearch.query).toBe('');
		await arrive(`${path}?q=bea`);
		expect(navSearch.query).toBe('bea');
		await expect.poll(() => asked(path).at(-1)).toBe('bea');
		expect(location.search).toBe('?q=bea');
	});

	it('leaves the URL alone while the box previews another tab', async () => {
		await open(path, '?q=ana');
		navSearch.activeTab = 'all';
		navSearch.setInPlace(false);
		await expect.poll(() => asked(path).at(-1)).toBe('');
		expect(location.search).toBe('?q=ana');
	});

	it('never writes its URL over the page that replaced it', async () => {
		await open(path, '?q=ana');
		history.replaceState(null, '', '/people/10');
		navSearch.query = '';
		await expect.poll(() => asked(path).at(-1)).toBe('');
		expect(location.pathname + location.search).toBe('/people/10');
	});
});

describe.each(['/people', '/studios'] as const)('%s text beside the filters', (path) => {
	it('restarts the list once per search, not per keystroke', async () => {
		await open(path);
		await expect.poll(() => asked(path)).toEqual(['']);
		for (const q of ['a', 'an', 'ana']) {
			navSearch.query = q;
			await tick();
		}
		await expect.poll(() => asked(path)).toEqual(['', 'ana']);
	});

	it('Clear filters keeps the text', async () => {
		const screen = await open(path, '?link=linked&q=ana');
		await screen.getByRole('button', { name: 'Clear filters' }).click();
		await expect.poll(() => location.search).toBe('?q=ana');
		expect(navSearch.query).toBe('ana');
	});
});

it('an entity page opened filtered reads its own count, not the last entity’s', async () => {
	let total: number | null = 99; // the page still holds the entity it showed before
	const open = (id: number) => {
		history.replaceState(null, '', `/people/${id}?q=ana`);
		navSearch.arrive('videos', new URLSearchParams('q=ana'));
		return render(EntityVideos, {
			name: 'Ana', facet: { person: [id] }, empty: 'None', scrollKey: `person:${id}`, hero: snippet,
			get total() { return total; },
			set total(v) { total = v; }
		});
	};
	let answerFirst = (_: unknown) => {};
	api.listMedia.mockImplementation((o) =>
		o.limit !== 1 ? Promise.resolve({ items: [], total: 2 }) : new Promise((r) => (answerFirst = r))
	);
	const first = await open(9);
	await expect.poll(() => total).toBe(null);
	await first.unmount();
	api.listMedia.mockImplementation(async (o) => ({ items: [], total: o.limit === 1 ? 7 : 2 }));
	const late = answerFirst;
	await open(10);
	await expect.poll(() => total).toBe(7);
	late({ items: [], total: 40 });
	await tick();
	expect(total).toBe(7);
});

it('/tags keeps the text when the tab changes', async () => {
	const screen = await open('/tags', '?q=ana');
	await screen.getByRole('tab', { name: 'Categories' }).click();
	await expect.poll(() => location.search).toBe('?q=ana&type=categories');
});

it('/people keeps the text of a query run with Enter', async () => {
	await open('/people');
	navSearch.query = 'tag:"story time"';
	lastNavigation.type = 'goto';
	await arrive('/people?expr=tag%3A12');
	expect(navSearch.query).toBe('tag:"story time"');
	expect(location.search).toBe('?expr=tag%3A12');
});
