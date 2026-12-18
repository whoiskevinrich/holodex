// What Enter does in the Enrich picker's search box (F96 RD4, HOLODEX-666). Typing
// never searches; Enter searches text that hasn't been searched yet, and applies the
// highlighted match once results are showing for that text. Pure, so the rule is
// unit-tested without a DOM (this repo has no component-test harness).

/** Whether the box's text may be searched: two characters, or any all-digit text (an ID). */
export function canSearch(query: string): boolean {
	const q = query.trim();
	return q.length >= 2 || /^\d+$/.test(q);
}

export type EnterAction = 'search' | 'apply' | 'none';

/**
 * Enter's meaning for the current box text. `searched` is the text the current
 * results were found for ('' before any search came back).
 */
export function enterAction(query: string, searched: string, loading: boolean): EnterAction {
	if (loading) return 'none';
	const q = query.trim();
	if (q === searched && q !== '') return 'apply';
	return canSearch(q) ? 'search' : 'none';
}

/**
 * Whether the picker's Search button searches: exactly when Enter would. For a
 * dismissed provider Enter is "Search {provider} again", which needs only searchable
 * text. When Enter would apply the highlighted match the button is disabled — a
 * button labelled Search never applies.
 */
export function searchButtonEnabled(
	query: string,
	searched: string,
	loading: boolean,
	dismissed: boolean
): boolean {
	if (dismissed) return !loading && canSearch(query);
	return enterAction(query, searched, loading) === 'search';
}
