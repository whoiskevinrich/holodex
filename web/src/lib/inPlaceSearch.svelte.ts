// The nav box as one list's search text (spec NS7, HOLODEX-708): what's typed goes in the
// list's own URL as ?q=, and an arrival on the page puts that URL's text back in the box.
// People, Studios, Tags and the entity video grids use it; Media keeps its own wiring, where
// the text is one filter of many. The root layout handles moving between pages.
import type { ListController } from './listController.svelte';
import { navSearch, type SearchTab } from './navSearch.svelte';
import { settledQuery } from './pagedList.svelte';

/**
 * Wire a list to the nav box; call during component init, after `listController()`. Returns
 * the settled text to search by. `isText` leaves out text that isn't a search yet (an F87
 * query, which runs on Enter).
 */
export function inPlaceSearch<S extends string, Q extends { q?: string }>(
	list: ListController<S, Q>,
	scope: SearchTab,
	o: { isText?: (text: string) => boolean; delayMs?: number } = {}
) {
	const text = () =>
		navSearch.inPlace && (o.isText?.(navSearch.query) ?? true) ? navSearch.query.trim() : '';

	// Only while the box is in place: on another tab `text()` is '', which isn't the reader
	// clearing the search. And only while this list's page is the one in the address bar: an
	// entity page can still be mounted for a moment after moving on to another entity, and
	// would write its own path over the new one.
	$effect(() => {
		if (!navSearch.inPlace) return;
		const q = text() || undefined;
		if (q !== list.state.query.q && list.current) list.setQuery({ ...list.state.query, q });
	});

	// A same-page arrival: the page's own nav link, a "View all" link, Back between two views.
	list.onarrive = (params) => navSearch.arrive(scope, params);

	return settledQuery(text, o.delayMs);
}
