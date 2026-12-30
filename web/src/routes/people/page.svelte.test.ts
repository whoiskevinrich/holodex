import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import '../../app.css';
import type { QueryNode, QueryParseResult } from '#lib/query.ts';
import { ApiError, type EntityListOpts } from '#lib/api.ts';
import { navSearch } from '#lib/navSearch.svelte.ts';
import Page from './+page.svelte';

// F87 P0-16 (testing-strategy §57 W4): the People page under a tag query.
const { api, activity, arrive } = vi.hoisted(() => ({
	arrive: [] as ((n: unknown) => void)[],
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
	afterNavigate: (f: (n: unknown) => void) => arrive.push(f),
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
	arrive.length = 0;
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
		const screen = await open('?expr=tag%3A12');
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

	it('shows a visitor the list with its chips, which carry no owner key (F101 P0-6)', async () => {
		api.parseQuery.mockResolvedValue(parsed({ ...cond(12, 'story time'), owner_only: false }));
		const screen = await open('?expr=tag%3A12', false);
		await expect.element(screen.getByRole('button', { name: 'Remove filter: story time' })).toBeInTheDocument();
		await expect.element(screen.getByText('Person 1')).toBeInTheDocument();
		expect(lastList().expr).toBe('tag:12');
		expect(screen.container.querySelector('[data-list-chips]')!.textContent).not.toContain('Owner only');
		await expect.element(screen.getByRole('button', { name: 'Edit as text' })).toBeInTheDocument();
		await expect.element(screen.getByRole('alert')).not.toBeInTheDocument();
	});
});

// F101 (testing-strategy §69): the list filtered by a value clicked on a person's page.
describe('/people with a clicked value', () => {
	const british = '?attr=nationality&value=British';
	const chip = 'Remove filter: Nationality: British';
	const named = (n: number, attr_label = 'Nationality') => ({ ...people(n), attr_label });
	const alert = (screen: Awaited<ReturnType<typeof open>>, text: string) =>
		expect.element(screen.getByRole('alert').getByText(text)).toBeInTheDocument();
	/** No rows and no count, whatever the notice says. */
	const noList = (c: HTMLElement) => {
		expect(c.textContent).not.toContain('Person 1');
		expect(c.textContent).not.toMatch(/\d+ (people|person)/);
	};

	it.each([true, false])('sends the pair and shows one plain chip (owner: %s)', async (owner) => {
		api.listPeople.mockResolvedValue(named(2));
		const screen = await open(british, owner);
		await expect.element(screen.getByRole('button', { name: chip })).toBeInTheDocument();
		await expect.element(screen.getByText('2 people')).toBeInTheDocument();
		expect(lastList()).toMatchObject({ attr: ['nationality'], value: ['British'], sort: 'name', q: '' });
		const row = screen.container.querySelector('[data-list-chips]')!;
		expect(row.textContent).not.toContain('Owner only');
		expect(row.textContent).not.toContain('Clear'); // one chip
		if (owner) await expect.element(screen.getByRole('button', { name: 'Filters', exact: true })).toBeInTheDocument();
	});

	it("takes the attribute's name from the server, and writes the key as words without one", async () => {
		api.listPeople.mockResolvedValue(named(1, 'Known for'));
		const screen = await open('?attr=extra_key&value=Piano');
		await expect.element(screen.getByRole('button', { name: 'Remove filter: Known for: Piano' })).toBeInTheDocument();
		screen.unmount();
		api.listPeople.mockResolvedValue(people(0));
		const bare = await open('?attr=extra_key&value=Piano');
		await expect.element(bare.getByRole('button', { name: 'Remove filter: Extra key: Piano' })).toBeInTheDocument();
	});

	it('keeps the name when an earlier attribute answers late', async () => {
		let late!: (page: unknown) => void;
		api.listPeople.mockReturnValueOnce(new Promise((r) => (late = r))).mockResolvedValue(named(1, 'Grew up in'));
		const screen = await open('?attr=nationality&value=British');
		history.replaceState(null, '', '/people?attr=hometown&value=York');
		for (const f of arrive) f({ to: { url: new URL(location.href) } });
		await expect.element(screen.getByRole('button', { name: 'Remove filter: Grew up in: York' })).toBeInTheDocument();
		late(named(1));
		await new Promise((r) => setTimeout(r, 50));
		await expect.element(screen.getByRole('button', { name: 'Remove filter: Grew up in: York' })).toBeInTheDocument();
	});

	it('keeps the chip when it is the query beside it that is refused', async () => {
		api.listPeople.mockRejectedValue(new ApiError(400, '/people'));
		api.parseQuery.mockResolvedValue({ ok: false, error: { code: 'x', message: 'Broken query', start: 0, end: 1 } });
		const screen = await open(`${british}&expr=((`, false);
		await alert(screen, 'Broken query');
		await expect.element(screen.getByRole('button', { name: chip })).toBeInTheDocument();
	});

	it('shows the chip while the list is loading, and when it fails', async () => {
		let fail!: (e: Error) => void;
		api.listPeople.mockReturnValue(new Promise((_, r) => (fail = r)));
		const screen = await open(british);
		await expect.element(screen.getByText('Loading…')).toBeInTheDocument();
		await expect.element(screen.getByRole('button', { name: chip })).toBeInTheDocument();
		fail(new ApiError(500, '/people'));
		await expect.element(screen.getByText(/Couldn’t load people/)).toBeInTheDocument();
		await expect.element(screen.getByRole('button', { name: chip })).toBeInTheDocument();
	});

	it('orders the chips query, value, panel, and only the panel chip is keyed', async () => {
		api.listPeople.mockResolvedValue(named(2));
		api.parseQuery.mockResolvedValue(parsed({ ...cond(12, 'story time'), owner_only: false }));
		const screen = await open(`${british}&expr=tag%3A12&link=linked`);
		await expect.element(screen.getByRole('button', { name: 'Remove filter: story time' })).toBeInTheDocument();
		const row = screen.container.querySelector('[data-list-chips]')!;
		expect(row.textContent!.replace(/\s+/g, ' ')).toMatch(/^ ?story time × Nationality: British × Owner only: Linked × ?Clear ?Edit as text/);
		await expect.element(screen.getByRole('button', { name: /^Filters.*1/ })).toBeInTheDocument();
		expect(lastList()).toMatchObject({ expr: 'tag:12', link: 'linked', attr: ['nationality'] });
	});

	it('removes the value alone, keeping the search text and the other filters', async () => {
		navSearch.query = 'har';
		const screen = await open(`${british}&link=linked&q=har`);
		await screen.getByRole('button', { name: chip }).click();
		await expect.poll(() => location.search).toBe('?link=linked&q=har');
		await expect.poll(() => lastList().attr).toBeUndefined();
		expect(lastList()).toMatchObject({ link: 'linked', q: 'har' });
	});

	it('Clear drops the value with the filters and keeps the search text', async () => {
		navSearch.query = 'har';
		const screen = await open(`${british}&link=linked&q=har`);
		await screen.getByRole('button', { name: 'Clear', exact: true }).click();
		await expect.poll(() => location.search).toBe('?q=har');
		await expect.poll(lastList).toMatchObject({ attr: undefined, value: undefined, q: 'har' });
	});

	it('names the filters when nobody matches, even with search text, and offers to clear them', async () => {
		api.listPeople.mockResolvedValue(people(0));
		navSearch.query = 'har';
		const screen = await open(`${british}&q=har`, false);
		await expect.element(screen.getByText('No people match these filters.')).toBeInTheDocument();
		await expect.element(screen.getByRole('button', { name: 'Edit query' })).not.toBeInTheDocument();
		await screen.getByRole('button', { name: 'Clear filters' }).click();
		await expect.poll(() => location.search).toBe('?q=har');
	});

	it('offers both ways out when a tag query could be the cause too', async () => {
		api.listPeople.mockResolvedValue(people(0));
		const screen = await open(`${british}&expr=tag%3A12`, false);
		await expect.element(screen.getByText('No people match these filters.')).toBeInTheDocument();
		await expect.element(screen.getByRole('button', { name: 'Clear filters' })).toBeInTheDocument();
		await expect.element(screen.getByRole('button', { name: 'Edit query' })).toBeInTheDocument();
	});

	it.each(['link=linked', 'has=bio', 'missing=bio'])('refuses a visitor the whole list for %s, and asks for none (SEC-20)', async (own) => {
		api.listPeople.mockResolvedValue(named(2));
		const screen = await open(`${british}&${own}`, false);
		await alert(screen, 'Part of this list is only available to the owner.');
		noList(screen.container);
		expect(api.listPeople).not.toHaveBeenCalled();
		await expect.element(screen.getByRole('button', { name: chip })).toBeInTheDocument(); // panel 12
		await screen.getByRole('button', { name: 'Clear filters' }).click();
		await expect.poll(() => location.search).toBe('');
		await expect.element(screen.getByText('Person 1')).toBeInTheDocument();
	});

	it('refuses it with no clicked value too', async () => {
		const screen = await open('?link=linked', false);
		await alert(screen, 'Part of this list is only available to the owner.');
		noList(screen.container);
		expect(api.listPeople).not.toHaveBeenCalled();
	});

	it("falls back to a visitor's own sort for an owner-only one", async () => {
		api.listPeople.mockResolvedValue(named(2));
		const screen = await open(`${british}&sort=enriched_desc`, false);
		await expect.element(screen.getByText('Person 1')).toBeInTheDocument();
		expect(lastList().sort).toBe('name');
	});

	it('waits, with no notice, until it knows who is reading', async () => {
		activity.caps = null;
		const screen = await open('?link=linked', false);
		await expect.element(screen.getByText('Loading…')).toBeInTheDocument();
		await expect.element(screen.getByRole('alert')).not.toBeInTheDocument();
		noList(screen.container);
		expect(api.listPeople).not.toHaveBeenCalled();
	});

	it.each([
		['half a filter', '?value=British', { attr: undefined, value: ['British'] }],
		['a blank value', '?attr=nationality&value=', { attr: ['nationality'], value: [''] }],
		['a value given twice', `${british}&value=French`, { attr: ['nationality'], value: ['British', 'French'] }],
		['an attribute that cannot be used', '?attr=bio&value=British', { attr: ['bio'], value: ['British'] }]
	])('says %s cannot be used, with no chip, list or count', async (_, search, sent) => {
		api.listPeople.mockRejectedValue(new ApiError(400, '/people'));
		const screen = await open(search, false);
		await alert(screen, 'This filter can’t be used.');
		expect(lastList()).toMatchObject(sent); // as the URL holds it, never quietly dropped
		noList(screen.container);
		expect(screen.container.querySelector('[data-list-chips]')).toBeNull();
		api.listPeople.mockResolvedValue(people(2));
		await screen.getByRole('button', { name: 'Clear filters' }).click();
		await expect.element(screen.getByText('Person 1')).toBeInTheDocument();
		expect(location.search).toBe('');
	});

	it('says the list is not ready, and Try again reads it again', async () => {
		api.listPeople.mockRejectedValueOnce(new ApiError(503, '/people')).mockResolvedValue(named(2));
		const screen = await open(british, false);
		await alert(screen, 'This list isn’t ready yet.');
		noList(screen.container);
		await screen.getByRole('button', { name: 'Try again' }).click();
		await expect.element(screen.getByText('Person 1')).toBeInTheDocument();
		await expect.element(screen.getByRole('alert')).not.toBeInTheDocument();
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
