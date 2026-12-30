import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import '../../app.css';
import type { QueryNode, QueryParseResult } from '#lib/query.ts';
import type { EntityListOpts } from '#lib/api.ts';
import { navSearch } from '#lib/navSearch.svelte.ts';
import Page from './+page.svelte';

// F87 P0-16 (testing-strategy §57 W4): the People page under a tag query.
const { api, activity } = vi.hoisted(() => ({
	api: {
		listPeople: vi.fn<(o: EntityListOpts) => Promise<unknown>>(),
		parseQuery: vi.fn<(...a: unknown[]) => Promise<QueryParseResult>>(),
		filterFields: vi.fn(async () => ({ fields: [] })),
		duplicates: vi.fn(async () => ({ items: [], total: 0, counts: {} })),
		personImageURL: vi.fn(() => 'data:,')
	},
	activity: { data: null, caps: { owner: true } as object | null, effectiveOwner: true, isOwner: true }
}));
vi.mock('#lib/api.ts', async (importOriginal) => {
	const real = await importOriginal<typeof import('#lib/api.ts')>();
	return { ...real, api: { ...real.api, ...api } };
});
vi.mock('#lib/activity.svelte.ts', () => ({ activity }));
vi.mock('$app/navigation', () => ({
	goto: vi.fn(),
	afterNavigate: vi.fn(),
	beforeNavigate: vi.fn(),
	replaceState: (url: string) => history.replaceState(history.state, '', url)
}));

const cond = (id: number, label: string): QueryNode => ({ kind: 'cond', field: 'tag', id, label, expr: `tag:${id}`, owner_only: true });
const parsed = (tree: QueryNode): QueryParseResult => ({ ok: true, canonical: tree.expr, tree });
const lastList = () => api.listPeople.mock.lastCall![0];
const people = (n: number) => ({ items: Array.from({ length: n }, (_, i) => ({ id: i + 1, name: `Person ${i + 1}`, video_count: 1 })), total: n, letters: {} });

function open(search: string, owner = true) {
	history.replaceState(null, '', `/people${search}`);
	activity.effectiveOwner = owner;
	return render(Page);
}

beforeEach(() => {
	localStorage.clear();
	navSearch.query = '';
	navSearch.inPlace = true;
	activity.caps = { owner: true };
	api.listPeople.mockReset().mockResolvedValue(people(2));
	api.parseQuery.mockReset().mockResolvedValue(parsed(cond(12, 'story time')));
});

describe('/people with a tag query', () => {
	it('sends it with the filters and sort, and puts its keyed chip before theirs', async () => {
		const screen = await open('?expr=tag%3A12&link=linked&sort=count');
		await expect.element(screen.getByRole('button', { name: 'Remove filter: story time' })).toBeInTheDocument();
		expect(lastList()).toMatchObject({ expr: 'tag:12', link: 'linked', sort: 'count' });
		expect(api.parseQuery).toHaveBeenLastCalledWith('tag:12', false, true);
		const row = screen.container.querySelector('[data-list-chips]')!;
		expect(row.textContent!.replace(/\s+/g, ' ')).toMatch(/Owner only: story time × Owner only: Linked × ?Clear ?Edit as text/);
		await expect.element(screen.getByRole('button', { name: /^Filters.*1/ })).toBeInTheDocument();
	});

	it('Clear drops the query and the filters, keeps the sort, and empties the box', async () => {
		navSearch.query = 'tag:"story time"';
		const screen = await open('?expr=tag%3A12&link=linked&sort=count');
		await screen.getByRole('button', { name: 'Clear', exact: true }).click();
		await expect.poll(() => location.search).toBe('?sort=count');
		await expect.poll(lastList).toMatchObject({ expr: undefined, sort: 'count' });
		expect(lastList().link).toBeUndefined();
		expect(navSearch.query).toBe('');
	});

	it('removing one chip leaves the rest of the query and the filters', async () => {
		const items = [cond(12, 'story time'), cond(7, 'comedian')];
		api.parseQuery.mockResolvedValue(parsed({ kind: 'and', expr: 'tag:12 tag:7', items }));
		const screen = await open('?expr=tag%3A12+tag%3A7&link=linked');
		await screen.getByRole('button', { name: 'Remove filter: story time' }).click();
		await expect.poll(() => location.search).toBe('?expr=tag%3A7&link=linked');
		await expect.poll(lastList).toMatchObject({ expr: 'tag:7', link: 'linked' });
	});

	it('Edit as text names the Tag', async () => {
		const screen = await open('?expr=tag%3A12');
		await screen.getByRole('button', { name: 'Edit as text' }).click();
		expect(navSearch.query).toBe('tag:"story time"');
	});

	it('says when nobody matches, keeping the chip and the way back to the text', async () => {
		api.listPeople.mockResolvedValue(people(0));
		const screen = await open('?expr=tag%3A12&link=linked');
		await expect.element(screen.getByText('No people match this query.')).toBeInTheDocument();
		await expect.element(screen.getByRole('button', { name: 'Edit query' })).toBeInTheDocument();
		await expect.element(screen.getByRole('button', { name: 'Remove filter: story time' })).toBeInTheDocument();
	});

	it('shows a refused query as a notice, with no list and no count', async () => {
		api.parseQuery.mockResolvedValue({ ok: false, error: { code: 'unknown_name', message: 'No Tag called "12".', start: 4, end: 6 } });
		const screen = await open('?expr=tag%3A12');
		await expect.element(screen.getByRole('alert').getByText('No Tag called "12".')).toBeInTheDocument();
		expect(screen.container.textContent).not.toContain('Person 1');
		expect(screen.container.textContent).not.toContain('2 people');
	});

	it("refuses a visitor's link: the query still goes to the server, and no list shows", async () => {
		api.listPeople.mockRejectedValue(new Error('401'));
		const screen = await open('?expr=tag%3A12', false);
		await expect.element(screen.getByRole('alert').getByText('Part of this query is only available to the owner.')).toBeInTheDocument();
		for (const [o] of api.listPeople.mock.calls) expect(o.expr).toBe('tag:12');
		expect(screen.container.querySelector('[data-list-chips]')).toBeNull();
	});

	it('hides the list in the visitor view too, where the server would answer the owner', async () => {
		const screen = await open('?expr=tag%3A12', false);
		await expect.element(screen.getByRole('alert')).toBeInTheDocument();
		expect(screen.container.textContent).not.toContain('Person 1');
	});
});

describe('/people name search', () => {
	it('sends plain words as q, and query text as nothing until Enter', async () => {
		navSearch.query = 'harr';
		const screen = await open('');
		await expect.poll(() => lastList().q).toBe('harr');
		navSearch.query = 'tag:sto';
		await expect.poll(() => lastList().q).toBe('');
		expect(lastList().expr).toBeUndefined();
		await expect.element(screen.getByRole('alert')).not.toBeInTheDocument();
	});

	it('still searches for a name with parentheses, and Clear leaves it in the box', async () => {
		navSearch.query = 'Jane (II)';
		const screen = await open('?expr=tag%3A12&link=linked');
		await expect.poll(() => lastList().q).toBe('Jane (II)');
		await screen.getByRole('button', { name: 'Clear', exact: true }).click();
		await expect.poll(() => location.search).toBe('?q=Jane+%28II%29');
		expect(navSearch.query).toBe('Jane (II)');
	});
});
