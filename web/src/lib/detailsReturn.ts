// The value a person's Details returns to after a reload (F101 P0-4). Back goes by SvelteKit's
// `snapshot`, which belongs to one history entry; on a page that isn't rendered on the server,
// a reload deletes that entry's snapshot before it is read (@sveltejs/kit 3.1), so the page
// keeps its own copy as it is unloaded.
import { createNavSnapshotRegistry, type Keyed } from './navSnapshot.svelte';
import { lastNavigation } from './lastNavigation';

const store = createNavSnapshotRegistry<Keyed & { value: string }>('holodex:detailsReturn');
const slot = (id: number) => `person:${id}`;

/** Call as the page unloads. `value` is the query of the link, null when Details is closed. */
export function saveForReload(id: number, value: string | null): void {
	if (value) store.save(slot(id), { key: slot(id), value });
	else store.clear(slot(id));
}

/** The value saved for this person, once, and only when this very page load is a reload (or
 * the browser's own Back into the app); an address opened afresh starts folded. */
export function reloadedValue(id: number): string | null {
	const saved = store.take(slot(id), slot(id));
	const load = performance.getEntriesByType('navigation')[0] as PerformanceNavigationTiming | undefined;
	return saved && lastNavigation.type === 'enter' && load && load.type !== 'navigate' ? saved.value : null;
}
