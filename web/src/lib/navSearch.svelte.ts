// Nav search box live-query state (NS1, HOLODEX-249): debounced fetch against the
// existing GET /search aggregation endpoint, shared by the nav dropdown's
// SearchResultsPanel instance. A singleton — there is exactly one nav search box.
import { tick } from 'svelte';
import { api } from './api';
import { lastNavigation } from './lastNavigation';
import { isQueryMode } from './query';
import { toMessage } from './format';
import type { SearchResponse } from './types';

export type SearchTab = 'all' | 'people' | 'videos' | 'studios' | 'tags';

export const SEARCH_TABS: { key: SearchTab; label: string }[] = [
	{ key: 'all', label: 'All' },
	{ key: 'people', label: 'People' },
	{ key: 'videos', label: 'Videos' },
	{ key: 'studios', label: 'Studios' },
	{ key: 'tags', label: 'Tags' }
];

const DEBOUNCE_MS = 200;

// pageScopeFor maps a route id (SvelteKit's `page.route.id`, e.g. `/people/[id]`
// — stable across dynamic segments, unlike a raw pathname) to the entity type
// it's the in-place scope for (NS2) — the one list a page shows, and therefore
// the one tab that drives it in place instead of opening the overlay panel.
// person/studio/tag detail pages scope to Videos (NS6, HOLODEX-249): each pages
// that entity's own video grid through /media via EntityVideos.svelte, which sends
// the query as `q` (HOLODEX-501). The category
// detail page (`/categories/[id]`) has no video list to filter (categories don't
// attach to videos directly) and intentionally has no scope, same as any other
// route not listed here.
export function pageScopeFor(routeId: string | null): SearchTab | null {
	switch (routeId) {
		case '/':
			return 'videos';
		case '/people':
			return 'people';
		case '/people/[id]':
			return 'videos';
		case '/studios':
			return 'studios';
		case '/studios/[id]':
			return 'videos';
		case '/tags':
			return 'tags';
		case '/tags/[id]':
			return 'videos';
		default:
			return null;
	}
}

// ownsSearchText: the pages whose text is theirs alone (NS7, HOLODEX-708), so arriving on one
// replaces whatever the box held. Every page with a scope, the search results, and the two
// details pages that have no list to filter; elsewhere (the owner pages) the box is left as it is.
const TEXT_WITHOUT_SCOPE = ['/search', '/media/[id]', '/films/[id]'];
export function ownsSearchText(routeId: string | null): boolean {
	return pageScopeFor(routeId) !== null || TEXT_WITHOUT_SCOPE.includes(routeId ?? '');
}

class NavSearch {
	query = $state('');
	activeTab = $state<SearchTab>('all');
	results = $state<SearchResponse | null>(null);
	loading = $state(false);
	error = $state('');
	// True when the active tab matches the current page's own scope (NS2) — that
	// page's grid is filtering in place, so the nav dropdown shows only the tab row
	// and there's nothing for the /search aggregation fetch below to do. Driven by
	// +layout.svelte via setInPlace, since only it knows the current route.
	inPlace = $state(false);
	// The path a run is moving to by itself (media/[id]'s `ended`), '' otherwise. Nobody opened
	// that page, so arriving there leaves the box as it is (NS7).
	keepAt = '';

	private timer: ReturnType<typeof setTimeout> | undefined;
	private reqId = 0;

	// Called on every keystroke. Clears results immediately for an empty query or
	// while in-place (no debounce needed — there's nothing to show), otherwise
	// debounces the fetch.
	setQuery(q: string) {
		this.query = q;
		const term = q.trim();
		// An F87 query (query mode) is parsed and run by browse, not previewed by /search.
		if (!term || this.inPlace || isQueryMode(q)) {
			this.discardPending();
			return;
		}
		clearTimeout(this.timer);
		this.timer = setTimeout(() => this.run(term), DEBOUNCE_MS);
	}

	// Called by +layout.svelte whenever the active tab starts or stops matching the
	// current page's scope. Entering in-place discards any pending/stale panel fetch
	// (NS3: typing on /people or /studios must not hit the network beyond the page's
	// own list load). Leaving in-place with text already typed fetches immediately —
	// not debounced, since a tab tap is a discrete action, not a keystroke — so the
	// overlay panel that tap just opened isn't left waiting for the next keystroke.
	setInPlace(active: boolean) {
		if (this.inPlace === active) return;
		this.inPlace = active;
		if (active) {
			this.discardPending();
		} else if (this.query.trim() && !isQueryMode(this.query)) {
			clearTimeout(this.timer);
			this.run(this.query.trim());
		}
	}

	// Arriving on a page that owns its text (NS7): the box takes the text from that page's URL,
	// or empties, on the page's own tab, so the list is filtered from its first read. A query
	// run with Enter arrives by goto with its ?expr=, and keeps its text.
	arrive(scope: SearchTab | null, params: URLSearchParams) {
		const ranQuery = lastNavigation.type === 'goto' && params.has('expr') && isQueryMode(this.query);
		const text = ranQuery ? this.query : (params.get('q') ?? '');
		// Enter opened the results of the text already in the box: its preview still stands.
		if (!scope && text && text === this.query.trim()) return;
		this.clear();
		this.inPlace = scope !== null;
		if (scope) this.activeTab = scope;
		this.setQuery(text);
	}

	// Cancels any pending debounce/in-flight fetch and clears whatever it would have
	// shown — shared by setQuery's empty/in-place branch and setInPlace's entry branch.
	private discardPending() {
		clearTimeout(this.timer);
		this.reqId++; // invalidate any in-flight request
		this.results = null;
		this.loading = false;
		this.error = '';
	}

	private async run(term: string) {
		const id = ++this.reqId;
		this.loading = true;
		this.error = '';
		try {
			const res = await api.search(term);
			if (id !== this.reqId) return; // superseded by a newer keystroke
			this.results = res;
		} catch (e) {
			if (id !== this.reqId) return;
			this.error = toMessage(e);
			this.results = null;
		} finally {
			if (id === this.reqId) this.loading = false;
		}
	}

	// Edit as text (F87): puts a query in the box, focused with the caret at the end, so
	// the box opens in query mode on it.
	async editQuery(text: string) {
		this.setQuery(text);
		await tick();
		const el = document.getElementById('global-search-input') as HTMLInputElement | null;
		el?.focus();
		el?.setSelectionRange(text.length, text.length);
	}

	// Full reset — the × control and a submitted/picked search both return to a clean
	// slate. Deliberately leaves `activeTab` untouched: on a scoped page (NS2),
	// snapping it to 'all' here would silently drop out of in-place mode without a
	// navigation to re-trigger the "default tab on load" effect that would otherwise
	// restore it. +layout.svelte's clearSearch() sets the right tab for its context
	// (the page's own scope, or 'all' off one) right after calling this.
	clear() {
		clearTimeout(this.timer);
		this.reqId++;
		this.query = '';
		this.results = null;
		this.loading = false;
		this.error = '';
	}
}

export const navSearch = new NavSearch();
