import { beforeEach, describe, it, expect } from 'vitest';
import { lastNavigation } from './lastNavigation';
import { navSearch, ownsSearchText, pageScopeFor } from './navSearch.svelte';

// NS2/NS6 (HOLODEX-249): pageScopeFor is pure and table-driven — every route id
// maps to its in-place scope (or null) with no DOM, per the testing-strategy's
// "plain Vitest table test independent of any component."
describe('pageScopeFor', () => {
	it('maps each top-level list route to its own scope', () => {
		expect(pageScopeFor('/')).toBe('videos');
		expect(pageScopeFor('/people')).toBe('people');
		expect(pageScopeFor('/studios')).toBe('studios');
		expect(pageScopeFor('/tags')).toBe('tags');
	});

	it('maps person/studio/tag detail routes to Videos (NS6)', () => {
		expect(pageScopeFor('/people/[id]')).toBe('videos');
		expect(pageScopeFor('/studios/[id]')).toBe('videos');
		expect(pageScopeFor('/tags/[id]')).toBe('videos');
	});

	it('has no scope for the category detail route (no embedded video list)', () => {
		expect(pageScopeFor('/categories/[id]')).toBeNull();
	});

	it('has no scope for routes with no single-entity list, or no matched route', () => {
		expect(pageScopeFor('/search')).toBeNull();
		expect(pageScopeFor('/owner')).toBeNull();
		expect(pageScopeFor(null)).toBeNull();
	});
});

// NS7 (HOLODEX-708): what the box holds after moving to another page.
describe('navSearch.arrive', () => {
	const at = (search: string) => new URLSearchParams(search);
	beforeEach(() => {
		navSearch.clear();
		lastNavigation.type = 'link';
	});

	it('takes the page’s own text and tab, whatever was there before', () => {
		navSearch.query = 'har';
		navSearch.activeTab = 'all';
		navSearch.arrive('people', at('?q=ana&sort=count'));
		expect([navSearch.query, navSearch.activeTab, navSearch.inPlace]).toEqual(['ana', 'people', true]);
		navSearch.arrive('studios', at(''));
		expect([navSearch.query, navSearch.activeTab]).toEqual(['', 'studios']);
	});

	it('empties on a page with no text', () => {
		navSearch.query = 'har';
		navSearch.arrive(null, at(''));
		expect([navSearch.query, navSearch.inPlace]).toEqual(['', false]);
	});

	it('takes the search results page’s term without filtering in place, and leaves the same term alone', () => {
		navSearch.arrive(null, at('?q=ana'));
		expect([navSearch.query, navSearch.inPlace]).toEqual(['ana', false]);
		const results = {} as NonNullable<typeof navSearch.results>;
		navSearch.results = results;
		navSearch.arrive(null, at('?q=ana'));
		expect(navSearch.results).not.toBe(null);
	});

	it('keeps a query only when Enter ran it', () => {
		navSearch.query = 'tag:sto';
		lastNavigation.type = 'goto';
		navSearch.arrive('videos', at('?expr=tag%3A12'));
		expect(navSearch.query).toBe('tag:sto');
		lastNavigation.type = 'popstate';
		navSearch.arrive('videos', at('?expr=tag%3A12'));
		expect(navSearch.query).toBe('');
	});

	it('owns the text of every list and details page, and no other', () => {
		for (const r of ['/', '/people', '/studios', '/tags', '/people/[id]', '/studios/[id]', '/tags/[id]', '/media/[id]', '/films/[id]', '/search'])
			expect(ownsSearchText(r), r).toBe(true);
		for (const r of ['/films', '/categories/[id]', '/owner/status', null]) expect(ownsSearchText(r), `${r}`).toBe(false);
	});
});
