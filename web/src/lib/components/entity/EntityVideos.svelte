<script lang="ts">
	import { tick, untrack, type Snippet } from 'svelte';
	import { page } from '$app/state';
	import { lastNavigation } from '#lib/lastNavigation.ts';
	import type { MediaFilters, Video } from '#lib/types.ts';
	import VirtualVideoGrid from '../video/VirtualVideoGrid.svelte';
	import ScrollPositionChip from '../shared/ScrollPositionChip.svelte';
	import { api } from '#lib/api.ts';
	import { videoCount } from '#lib/format.ts';
	import { inPlaceSearch } from '#lib/inPlaceSearch.svelte.ts';
	import { SparseList } from '#lib/sparseList.svelte.ts';
	import { RovingList, WindowVirtualizer, wholeListPage } from '#lib/windowVirtualizer.svelte.ts';
	import { DEFAULT_SORT, filtersToParams } from '#lib/filters.ts';
	import { beginRun, queryLabel } from '#lib/runContext.ts';
	import type { RunMode } from '#lib/run.ts';
	import PlaySplitButton from '../video/PlaySplitButton.svelte';
	import SavePlaylistForm from '../video/SavePlaylistForm.svelte';
	import ListToolbar from '../sort/ListToolbar.svelte';
	import SortDropdown from '../sort/SortDropdown.svelte';
	import { activity } from '#lib/activity.svelte.ts';
	import { listController } from '#lib/listController.svelte.ts';
	import { entityVideosSchema } from '#lib/listState.ts';
	import { shuffleSeed } from '#lib/sortPreference.svelte.ts';

	// Shared body for the person/[id], studio/[id], and tag/[id] detail pages: back-link,
	// hero, and the reused grid. The optional `detail` snippet renders an entity-specific
	// panel (e.g. People enrichment, F22) between the hero and grid; the tag page omits
	// it, keeping this component shared.
	//
	// `hero` renders each page's own title/count block — since HOLODEX-269 gave Studio a
	// hero too (its NameEditControl-based rename control), all three callers supply one;
	// there is no title+count fallback to keep in sync with them.
	//
	// The grid is query-backed (HOLODEX-501, ADR-121 D6): it pages through GET /media
	// with the caller's entity `facet` (e.g. `{ person: [id] }`), exactly as browse does,
	// so there is no cap and the query a run or a save reads is the one shown. `total`
	// binds back up for the caller's hero count: the entity's whole count, unaffected by
	// the title filter, and null until the first unfiltered load lands. Bump `refreshKey`
	// after a mutation that can change the set (a merge-in, say) to re-read it in place.
	//
	// Scroll restoration (HOLODEX-248): every caller reduces to the same (entity kind, id)
	// shape, so the wiring lives here once instead of copy-pasted per page. `scrollKey`
	// (e.g. `person:${id}`) addresses this entity's own listScroll slot. Top-level script
	// code runs once per component instance, which is exactly the "restore once" semantics
	// we want — no manual firstLoad flag needed. This relies on the caller only mounting
	// EntityVideos once the entity has loaded (AsyncState renders it only when !loading)
	// and not unmounting it again for a later reload. The snapshot also records how many
	// videos were loaded, so the first fetch brings back every page the scroll offset
	// sits in.
	let {
		backHref,
		backLabel,
		name,
		facet,
		refreshKey = 0,
		total = $bindable(null),
		empty,
		scrollKey,
		hero,
		detail,
		footer
	}: {
		backHref?: string;
		backLabel?: string;
		/** The entity's display name, for the run strip's "Person · Ana" label. */
		name: string;
		facet: MediaFilters;
		refreshKey?: number;
		total?: number | null;
		empty: string;
		scrollKey: string;
		hero: Snippet;
		detail?: Snippet;
		footer?: Snippet;
	} = $props();

	// HOLODEX-459: the F68 hover card links to `#videos` and `#films`, but the page is too
	// short to reach either until the first grid page lands and the list is sized, so the
	// router's own fragment scroll finds nothing. Jump once per mount, after that first load.
	// Back restores the position instead. A reload also gets one (HOLODEX-573), and there
	// the anchor in the URL wins over it. Read before the list controller below, whose URL
	// sync rewrites the address without the fragment.
	const anchor = untrack(() => page.url.hash).slice(1);
	let anchorPending =
		lastNavigation.type !== 'popstate' && (anchor === 'videos' || anchor === 'films');

	// Sort (HOLODEX-38, spec SP6): the media sorts, held in the URL's ?sort= and one
	// preference shared by every entity grid, the way browse holds its own.
	// The grid mounts after its entity loads, so the owner is usually known by now and an
	// owner-only ?sort= resolves before the first fetch and the snapshot key read below.
	const list = listController(entityVideosSchema, untrack(() => page.url.pathname), () => activity.effectiveOwner);
	const isOwner = $derived(activity.effectiveOwner);
	const sortBy = $derived(list.state.sort);

	// NS6 (HOLODEX-249): the nav search box drives this entity's own video list in
	// place once `pageScopeFor` (navSearch.svelte.ts) has scoped the current detail
	// route to Videos. Since HOLODEX-501 it is the query's `q` (title prefix match, as
	// on browse), so the server filters and the count line counts the filtered set (F75 RD7).
	// The text is this page's own ?q= (NS7), never the list's the reader came from.
	const search = inPlaceSearch(list, 'videos', { delayMs: 200 });
	const videoQuery = $derived(search.value);
	// The seed rides the request, never the URL (SP2), so every page tiles under one
	// shuffle; a reroll changes it, and that alone restarts the list.
	const filters = $derived<MediaFilters>({
		...facet,
		q: videoQuery || undefined,
		sort: sortBy,
		seed: sortBy === 'random' ? shuffleSeed.value : undefined
	});
	const emptyMessage = $derived(videoQuery ? `No videos match “${videoQuery}”.` : empty);

	// The whole-list scroll (F80 EL11/EL14, HOLODEX-604): every video in one list, read a
	// page at a time from GET /media where it's viewed. The list starts below the page's
	// details, which `margin` (measured by the virtualizer) accounts for.
	const filtersKey = $derived(JSON.stringify(filters));
	const videos = new SparseList<Video>((offset, limit) => api.listMedia({ ...filters, limit, offset }));
	const matched = $derived(videos.total);
	// The caller's hero count is the unfiltered total.
	$effect(() => {
		if (!videos.loading && !videos.error && !videoQuery) total = videos.total;
	});
	// Opened already filtered (Back, a reload, a link), the list never reads that total, and
	// the caller may still hold the entity it showed before.
	const openedFiltered = untrack(() => videoQuery !== '');
	$effect(() => {
		if (!openedFiltered) return;
		let gone = false;
		total = null;
		api.listMedia({ ...untrack(() => facet), limit: 1 }).then(
			(r) => {
				if (!gone) total ??= r.total;
			},
			() => {} // the hero shows no count, as before the first read
		);
		return () => (gone = true);
	});
	let listEl = $state<HTMLElement>();
	const virt = new WindowVirtualizer(240);
	const roving = new RovingList(virt, () => videos.total);
	wholeListPage({
		// The component mounts once per entity, so its slot is fixed for this instance.
		id: untrack(() => scrollKey),
		list: videos,
		virt,
		roving,
		// Keyed by the sort and the title filter, so Back restores only the view it was saved in.
		key: () => `${list.key}:${videoQuery}`,
		// A string, so an equal facet object from a caller's reload doesn't restart the list.
		restartOn: () => void filtersKey,
		root: () => listEl
	});

	// A mutation that can change the set (a merge-in) re-reads in place, keeping the scroll.
	let lastRefresh = untrack(() => refreshKey);
	$effect(() => {
		if (refreshKey !== lastRefresh) {
			lastRefresh = refreshKey;
			untrack(() => videos.refresh());
		}
	});

	// The anchor jump waits for the first read and for the list to be sized, so `#films`
	// below every video sits where it will stay.
	$effect(() => {
		if (!anchorPending || videos.loading) return;
		anchorPending = false;
		tick()
			.then(() => new Promise(requestAnimationFrame))
			.then(() => jumpToAnchor(anchor));
	});

	let section: HTMLElement;
	const stopWaiting = new AbortController();
	$effect(() => () => stopWaiting.abort());

	function jumpToAnchor(id: string) {
		const target = document.getElementById(id);
		if (target) return target.scrollIntoView();
		// `#films` is the footer's FilmsRow, fed by its own fetch, which may land after the grid.
		// Wait for it until the reader moves the page themselves: a late jump would yank them.
		const observer = new MutationObserver(() => {
			const late = document.getElementById(id);
			if (!late) return;
			stopWaiting.abort();
			late.scrollIntoView();
		});
		observer.observe(section, { childList: true, subtree: true });
		const { signal } = stopWaiting;
		signal.addEventListener('abort', () => observer.disconnect());
		for (const type of ['wheel', 'touchstart', 'keydown', 'pointerdown']) {
			window.addEventListener(type, () => stopWaiting.abort(), { passive: true, signal });
		}
	}

	// Play all / Shuffle (F75 P0-2/P0-3/P0-11): a run over exactly the query on screen —
	// the facet plus the title box's `q` (spec RD7) — in the grid's own order. As on
	// browse, the run's source is the filter alone (ADR-121 D2: sort apart), and a random
	// grid passes its seed so the run walks the shuffle on screen.
	const gridQuery = $derived(filtersToParams({ ...filters, sort: undefined }, false).toString());
	function playRun(mode: RunMode): Promise<boolean> {
		return beginRun(
			{
				kind: 'query',
				query: gridQuery,
				sort: sortBy === DEFAULT_SORT ? undefined : sortBy,
				seed: filters.seed,
				label: queryLabel(gridQuery, name)
			},
			sortBy === 'random' ? 'in-order' : mode
		);
	}

	// A new seed restarts the list at its top (wholeListPage).
	const reroll = () => shuffleSeed.reroll();

	// Save as playlist… (F75 P0-4), owner only: the query with its sort, prefilled with the
	// source's name — a person's name alone, "Tag · noir" for the rest (handoff "Save form").
	const saveQuery = $derived(filtersToParams({ ...filters, seed: undefined }, false).toString());
	let saveOpen = $state(false);
	const saveName = $derived.by(() => {
		const kind = queryLabel(gridQuery, name).kind;
		return kind === 'Person' || kind === 'Browse' ? name : `${kind} · ${name}`;
	});
</script>

<section bind:this={section} class="space-y-4">
	{#if backHref && backLabel}
		<a href={backHref} class="text-sm text-muted hover:text-ink">← {backLabel}</a>
	{/if}
	{@render hero()}
	{#if detail}{@render detail()}{/if}
	<!-- id="videos": the F68 hover card's "Videos" link lands here. -->
	<div id="videos" class="scroll-mt-16">
		<!-- The F73 toolbar, sort slot only (HOLODEX-38 handoff): shown while loading too,
		     so the select never jumps in after the first page lands. -->
		<div class="pb-3">
			<ListToolbar reroll={sortBy === 'random' ? reroll : undefined}>
				{#snippet sort()}
					<SortDropdown compact owner={isOwner} sort={sortBy} onchange={(v) => list.setSort(v)} />
				{/snippet}
			</ListToolbar>
		</div>
		{#if videos.loading && videos.total === 0}
			<p class="text-sm text-muted">Loading videos…</p>
		{:else if videos.error}
			<p class="text-sm text-warn">{videos.error}</p>
		{:else}
			<!-- Count line (F75 handoff §1): the query's match count and Play all ▾. -->
			<div class="flex flex-wrap items-center justify-between gap-x-4 gap-y-2 pb-3">
				<p class="text-sm text-muted">{videoCount(matched)}</p>
				<div class="flex flex-wrap items-center gap-2">
					<PlaySplitButton disabled={matched === 0} onplay={playRun} />
					{#if isOwner && !saveOpen}
						<button type="button" onclick={() => (saveOpen = true)} class="btn-quiet px-3 py-1.5 text-sm">Save as playlist…</button>
					{/if}
				</div>
			</div>
			{#if saveOpen}
				<div class="pb-3">
					<SavePlaylistForm query={saveQuery} seed={filters.seed} defaultName={saveName} onclose={() => (saveOpen = false)} />
				</div>
			{/if}
			{#if matched === 0}
				<p class="py-16 text-center text-sm text-muted">{emptyMessage}</p>
			{:else}
				<ScrollPositionChip {virt} total={matched} />
				<VirtualVideoGrid list={videos} {virt} {roving} bind:root={listEl} />
			{/if}
		{/if}
	</div>
	{#if footer}{@render footer()}{/if}
</section>
