<script lang="ts">
	import { MediaQuery } from 'svelte/reactivity';
	import { api } from '#lib/api.ts';
	import { activity } from '#lib/activity.svelte.ts';
	import { navSearch } from '#lib/navSearch.svelte.ts';
	import type { Person } from '#lib/types.ts';
	import { inPlaceSearch } from '#lib/inPlaceSearch.svelte.ts';
	import { SparseList, letterAt } from '#lib/sparseList.svelte.ts';
	import { RovingList, WindowVirtualizer, holdAnchorOnViewChange, wholeListPage } from '#lib/windowVirtualizer.svelte.ts';
	import { posterColumns } from '#lib/density.svelte.ts';
	import VirtualRows from '#lib/components/shared/VirtualRows.svelte';
	import ScrollPositionChip from '#lib/components/shared/ScrollPositionChip.svelte';
	import ListToolbar from '#lib/components/sort/ListToolbar.svelte';
	import SortDropdown from '#lib/components/sort/SortDropdown.svelte';
	import PersonAvatar from '#lib/components/person/PersonAvatar.svelte';
	import PersonPosterCard from '#lib/components/person/PersonPosterCard.svelte';
	import ViewToggle from '#lib/components/sort/ViewToggle.svelte';
	import ListTable from '#lib/components/sort/ListTable.svelte';
	import { PEOPLE_COLUMNS } from '#lib/listColumns.ts';
	import MergeCanonicalDialog from '#lib/components/entity/MergeCanonicalDialog.svelte';
	import AlphaIndex from '#lib/components/entity/AlphaIndex.svelte';
	import FilterPanel from '#lib/components/sort/FilterPanel.svelte';
	import FilterChip from '#lib/components/sort/FilterChip.svelte';
	import QueryChips from '#lib/components/sort/QueryChips.svelte';
	import LinkFieldFilters from '#lib/components/sort/LinkFieldFilters.svelte';
	import { EntityFilters } from '#lib/entityFilters.svelte.ts';
	import { parsedExpr } from '#lib/parsedExpr.svelte.ts';
	import { hasFieldCondition, printNames } from '#lib/query.ts';
	import { keyAsWords } from '#lib/valueLinks.ts';
	import DuplicatesBanner from '#lib/components/duplicates/DuplicatesBanner.svelte';
	import SweepStatusLine from '#lib/components/activity/SweepStatusLine.svelte';
	import { shuffleSeed } from '#lib/sortPreference.svelte.ts';
	import { PAGE_VIEWS, readView, writeView, type PersonView } from '#lib/viewPreference.svelte.ts';
	import { ENTITY_SORTS, peopleSchema } from '#lib/listState.ts';
	import { listController } from '#lib/listController.svelte.ts';
	import DensitySlider from '#lib/components/sort/DensitySlider.svelte';

	// People index. Controls are the F73 list toolbar; the sort is one value held by
	// ListController (ADR-114) — the enriched sorts are owner-only entries in it, never a second
	// control, which is what let two sorts show as active at once (HOLODEX-473).
	const list = listController(peopleSchema, '/people', () => activity.effectiveOwner);

	const isOwner = $derived(activity.effectiveOwner); // owner AND Owner view on (F29)
	const sortBy = $derived(list.state.sort);
	// The owner's Filters panel (F90): provider link and field conditions, in the URL.
	const ownerFilters = new EntityFilters('people', () => list.state.query, (q) => list.setQuery(q), () => isOwner);

	// List/Poster display mode, persisted per page (F93 RD1) — a sibling key to sort's own
	// holodex:sort:people. Only the toggle's change handler writes it (F73 R7).
	let activeView = $state<PersonView>(readView('people'));
	const tableColumns = PEOPLE_COLUMNS.map((c) => ({
		...c,
		cell: { name: nameCell, videos: videosCell, enriched: enrichedCell }[c.id]!
	}));

	// NS2: `navSearch.inPlace` is only true while this route is mounted AND the box's
	// tab matches this page's own scope (People) — otherwise it's previewing another
	// type via the overlay panel and this grid stays unfiltered.
	// An F87 field condition in the box is not a name search: it runs on Enter.
	const search = inPlaceSearch(list, 'people', { isText: (t) => !hasFieldCondition(t) });
	const query = $derived(search.value);

	// The tag query (F87 P0-16), ?expr=: its chips come from the server's parse. A refused query
	// shows its notice in place of the list, never the list without it.
	const expr = $derived(list.state.query.expr);
	const parsedQuery = parsedExpr(() => expr, false, true);

	// The value clicked on a person's page (F101), ?attr=&value=. The server checks it and names
	// it; until it has, or when no listed person has the value, the key stands in for the name.
	const attr = $derived(list.state.query.attr);
	const value = $derived(list.state.query.value);
	const pair = $derived(!!(attr || value));
	const pairKey = $derived(JSON.stringify([attr, value])); // equal while the pair is
	let named = $state({ key: '', label: '' });
	const pairChip = $derived(
		attr?.length === 1 && value?.length === 1 && attr[0].trim() && value[0].trim()
			? `${named.key === attr[0] ? named.label : keyAsWords(attr[0])}: ${value[0]}`
			: ''
	);
	function removePair() {
		const { attr: _a, value: _v, ...rest } = list.state.query;
		list.setQuery(rest);
	}

	// Asks for no list at all: this waits for the capabilities, since an owner looks like a
	// visitor until they load.
	const withheld = $derived(ownerFilters.withheld);
	function editQueryText() {
		const tree = parsedQuery.tree;
		void navSearch.editQuery(tree ? printNames(tree) : (expr ?? ''));
	}
	// Clears the query, with its text in the box, and the filters; not the sort or a name search.
	function clearAll() {
		if (hasFieldCondition(navSearch.query)) navSearch.query = '';
		ownerFilters.clear();
	}

	// One list as tall as the whole library, fetched a page at a time where it's viewed
	// (F80 EL11, HOLODEX-601): name, count, enriched, or Random with the session seed so
	// pages tile (SP2, ADR-045). The A–Z index needs the name sort and no search, in every
	// view; its letters come with the first read of each list.
	const people = new SparseList<Person>(async (offset, limit, fresh) => {
		if (withheld) return { items: [], total: 0, limit, offset };
		const key = attr?.[0] ?? '';
		const page = await api.listPeople({
			sort: sortBy,
			q: query,
			seed: shuffleSeed.value,
			limit,
			offset,
			letters: fresh && sortBy === 'name' && !query,
			...ownerFilters.query,
			expr,
			attr,
			value
		});
		if (page.attr_label && key === attr?.[0]) named = { key, label: page.attr_label };
		return page;
	});
	// A 400 is the pair's fault only when the query beside it is known to be a good one.
	const pairRefused = $derived(pair && people.errorStatus === 400 && (!expr || !!parsedQuery.tree));
	// The notice in place of the list, and its way out.
	const refused = $derived.by((): { text: string; action: string; act: () => void } | null => {
		if (withheld) {
			return activity.caps
				? { text: 'Part of this list is only available to the owner.', action: 'Clear filters', act: clearAll }
				: null;
		}
		const bad = parsedQuery.refused;
		if (bad) return { text: bad.message, action: 'Edit query', act: editQueryText };
		if (!pair) return null;
		if (pairRefused) return { text: 'This filter can’t be used.', action: 'Clear filters', act: clearAll };
		if (people.errorStatus === 503) return { text: 'This list isn’t ready yet.', action: 'Try again', act: () => void people.load() };
		return null;
	});
	const chipCount = $derived(parsedQuery.count + (pairChip && !pairRefused ? 1 : 0) + ownerFilters.chips.length);
	const showIndex = $derived(sortBy === 'name' && !query);
	let listEl = $state<HTMLElement>();
	const virt = new WindowVirtualizer(78);
	const roving = new RovingList(virt, () => people.total);
	// The List view's columns follow its breakpoints (1 / 2 / 3 at base / sm / lg).
	const sm = new MediaQuery('min-width: 640px');
	const lg = new MediaQuery('min-width: 1024px');
	const listLanes = $derived(lg.current ? 3 : sm.current ? 2 : 1);
	const cols = $derived(posterColumns());
	// One poster column's width for the posters' `sizes` (HOLODEX-332): the viewport less the
	// layout's `<main class="px-6">` gutters (48px) and the grid's `gap-4` gaps, split N ways.
	const posterSizes = $derived(`calc((100vw - ${48 + 16 * (cols - 1)}px) / ${cols})`);
	// The A–Z letter that follows the scroll (EL6): the first entry in view's.
	const activeLetter = $derived(showIndex ? letterAt(roving.anchorEntry, people.letters) : '');
	let barHeight = $state(0);
	$effect(() => virt.setStickyTop(barHeight));

	// A view switch keeps the first entry in view (handoff, "The scroll").
	holdAnchorOnViewChange(() => activeView, virt, roving);

	// Merge selection (F23, owner-only): pick 2+ people, then choose the canonical
	// one to fold the rest into (the choose-survivor step lives in MergeCanonicalDialog).
	// See [[ADR-036]]. Entered from the toolbar's ⋯ page-actions menu. The picked people
	// are kept whole, so a selection survives scrolling them far out of view (EL9).
	let selecting = $state(false);
	let selectedPeople = $state<Person[]>([]);
	let choosing = $state(false); // the "Keep which name?" dialog is open
	const selectedIds = $derived(selectedPeople.map((p) => p.id));

	// A sort, search or reshuffle starts the list over at the top; Back restores the entry
	// that was first in view (EL7). The scroll key is the canonical view plus the search
	// (ADR-114 D5).
	const { jumpTo } = wholeListPage({
		id: 'people',
		list: people,
		virt,
		roving,
		key: () => `${list.key}:${query}`,
		restartOn: () => {
			void sortBy;
			void query;
			void ownerFilters.key;
			void expr;
			void pairKey;
			void withheld;
			if (sortBy === 'random') void shuffleSeed.value;
		},
		root: () => listEl
	});

	const peopleCount = (n: number) => `${n.toLocaleString()} ${n === 1 ? 'person' : 'people'}`;

	function toggle(p: Person) {
		selectedPeople = selectedIds.includes(p.id)
			? selectedPeople.filter((x) => x.id !== p.id)
			: [...selectedPeople, p];
	}

	function cancelSelect() {
		selecting = false;
		selectedPeople = [];
		choosing = false;
	}

	// Poster view has no select-mode checkbox affordance (F93 RD2) — entering select mode
	// switches to List so the checkbox is visible, rather than leaving the click a dead end
	// or hiding the button entirely.
	function startSelect() {
		activeView = 'list';
		selecting = true;
	}
</script>

<section class="space-y-4">
	<h1 class="skin-title text-2xl font-semibold text-ink">People</h1>

	<ListToolbar
		reroll={sortBy === 'random' ? () => shuffleSeed.reroll() : undefined}
		actions={isOwner && !selecting ? [{ label: 'Merge people…', onselect: startSelect }] : []}
		count={selecting ? selectHint : countLine}
		mode={selecting ? selectBar : undefined}
		{chipCount}
		onclear={clearAll}
	>
		{#snippet sort()}
			<SortDropdown compact owner={isOwner} options={ENTITY_SORTS} sort={list.state.sort} onchange={(v) => list.setSort(v)} />
		{/snippet}
		{#snippet filters()}
			{#if isOwner}
				<FilterPanel count={ownerFilters.count} resultLabel={people.loading ? '' : peopleCount(people.total)} onclear={clearAll}>
					<LinkFieldFilters list="people" link={ownerFilters.link} conds={ownerFilters.conds} onlink={ownerFilters.setLink} onconds={ownerFilters.setConds} />
				</FilterPanel>
			{/if}
		{/snippet}
		{#snippet chips()}
			<QueryChips
				model={parsedQuery.chips}
				onremove={(path) => list.setQuery({ ...list.state.query, expr: parsedQuery.without(path) })}
				onedit={editQueryText}
			/>
			{#if pairChip && !pairRefused}
				<FilterChip label={pairChip} onremove={removePair} />
			{/if}
			{#each ownerFilters.chips as c (c.id)}
				<FilterChip label={c.label} negated={c.negated} ownerOnly onremove={c.remove} />
			{/each}
		{/snippet}
		{#snippet chipsEnd()}
			{#if parsedQuery.chips?.kind === 'chips'}
				<button type="button" onclick={editQueryText} class="btn-quiet shrink-0 text-xs underline">Edit as text</button>
			{/if}
		{/snippet}
		{#snippet view()}
			<ViewToggle options={PAGE_VIEWS.people} bind:view={activeView} onchange={(v) => writeView('people', v)} />
			{#if activeView === 'poster'}
				<DensitySlider />
			{/if}
		{/snippet}
	</ListToolbar>

	{#snippet countLine()}
		{#if !people.loading && !people.error && !refused && !withheld}{peopleCount(people.total)}{/if}<DuplicatesBanner
			entityType="person"
			inline
		/>
	{/snippet}

	<!-- Select mode (F73 D2, the owner's pick): the toolbar row becomes the mode bar, and
	     the hint takes the count line's place. -->
	{#snippet selectBar()}
		<span class="min-w-0 flex-1 truncate text-sm text-ink" aria-live="polite">{selectedIds.length} selected</span>
		<button
			onclick={() => (choosing = true)}
			disabled={selectedIds.length < 2}
			class="h-8 shrink-0 rounded-theme bg-accent px-3 text-sm font-semibold text-accent-ink disabled:opacity-60"
		>
			Merge
		</button>
		<button onclick={cancelSelect} class="btn-ghost h-8 shrink-0 px-3 text-sm">Cancel</button>
	{/snippet}
	{#snippet selectHint()}Select two or more people, then choose which name to keep.{/snippet}

	<!-- Entity refresh sweep (F66 RD10): this kind only; reloads once on running->idle.
	     Shown only while a sweep runs or just finished, so it isn't a standing row. -->
	<SweepStatusLine kind="person" onfinished={() => people.refresh()} />

	{#if refused}
		<div
			class="flex flex-wrap items-center gap-3 rounded-theme border border-warn bg-surface px-3 py-2 text-sm text-ink"
			role="alert"
		>
			<span>{refused.text}</span>
			<button type="button" onclick={refused.act} class="btn-ghost px-3 py-1.5 text-sm">{refused.action}</button>
		</div>
	{:else if withheld || (people.loading && people.total === 0)}
		<p class="py-16 text-center text-sm text-muted">Loading…</p>
	{:else if people.error}
		<p class="py-16 text-center text-sm text-warn">Couldn’t load people: {people.error}</p>
	{:else if people.total === 0 && (pair || ownerFilters.count)}
		<div class="py-16 text-center text-sm text-muted">
			<p>No people match these filters.</p>
			<div class="mt-2 flex justify-center gap-2">
				<button type="button" class="btn-quiet px-3 py-1.5 text-sm" onclick={clearAll}>Clear filters</button>
				{#if expr}
					<button type="button" onclick={editQueryText} class="btn-ghost px-3 py-1.5 text-sm">Edit query</button>
				{/if}
			</div>
		</div>
	{:else if people.total === 0 && expr}
		<p class="py-16 text-center text-sm text-muted">No people match this query.</p>
		<div class="flex justify-center">
			<button type="button" onclick={editQueryText} class="btn-ghost px-3 py-1.5 text-sm">Edit query</button>
		</div>
	{:else if people.total === 0 && !query}
		<p class="py-16 text-center text-sm text-muted">No people indexed yet.</p>
	{:else if people.total === 0}
		<p class="py-16 text-center text-sm text-muted">No people match “{query}”.</p>
	{:else}
		{#if showIndex}
			<AlphaIndex anchors={people.letters} active={activeLetter} onjump={jumpTo} bind:barHeight />
		{/if}
		<ScrollPositionChip {virt} total={people.total} />
		{#if activeView === 'poster'}
			<VirtualRows
				list={people}
				{virt}
				{roving}
				lanes={cols}
				label="People"
				noun="people"
				rowClass="people-poster-grid grid gap-4 pb-4 {showIndex ? 'pr-5 sm:pr-0' : ''}"
				bind:root={listEl}
			>
				{#snippet entry(p, i)}<PersonPosterCard person={p} eager={i < cols} sizes={posterSizes} />{/snippet}
				{#snippet placeholder()}
					<div>
						<span class="portrait-frame--2x3 poster-card-frame block w-full border border-rule bg-surface-2"></span>
						<span class="block pt-1.5"><span class="block h-5 py-1.5"><span class="block h-full w-2/3 rounded-theme bg-rule"></span></span></span>
						<span class="block pt-0.5"><span class="block h-4 py-1"><span class="block h-full w-4 rounded-theme bg-rule"></span></span></span>
					</div>
				{/snippet}
			</VirtualRows>
		{:else if activeView === 'table' && !selecting}
			<!-- pr-6 keeps the phone A–Z rail clear of the last column (handoff, "At 375px"). -->
			<div class={showIndex ? 'pr-6 sm:pr-0' : ''}>
				<ListTable
					columns={tableColumns}
					key={(p) => p.id}
					href={(p) => `/people/${p.id}`}
					sort={sortBy}
					sorts={ENTITY_SORTS}
					owner={isOwner}
					onsort={(s) => list.setSort(s)}
					window={{ list: people, virt, roving, label: 'People', noun: 'people' }}
					bind:root={listEl}
				/>
			</div>
		{:else}
			<!-- Shared row body for both modes — the only difference between select mode and
			     nav mode is the wrapper (checkbox label vs link), so the avatar/name live here
			     once. The trailing count sits outside the wrapper (rowTrail), which is a stretched
			     link/label (its ::after covers the row). -->
			{#snippet personRow(p: Person, i: number)}
				<PersonAvatar personId={p.id} name={p.display_name ?? p.name} version={p.headshot_version} size="sm" eager={i < 6} />
				<span class="flex-1 truncate">{p.display_name ?? p.name}</span>
			{/snippet}
			{#snippet rowTrail(p: Person)}
				<span class="text-xs text-muted">{p.video_count}</span>
			{/snippet}
			<VirtualRows
				list={people}
				{virt}
				{roving}
				lanes={listLanes}
				label="People"
				noun="people"
				rowClass="grid gap-2 pb-2 {showIndex ? 'pr-5 sm:pr-0' : ''}"
				bind:root={listEl}
			>
				{#snippet entry(p, i)}
					{#if selecting}
						<div
							class="relative flex items-center gap-3 rounded-theme border bg-surface px-4 py-2.5 text-ink group-focus-visible:border-accent {selectedIds.includes(
								p.id
							)
								? 'border-accent'
								: 'border-rule hover:border-accent'}"
						>
							<label class="flex min-w-0 flex-1 cursor-pointer items-center gap-3 after:absolute after:inset-0 after:content-['']">
								<input
									type="checkbox"
									class="accent-accent"
									checked={selectedIds.includes(p.id)}
									onchange={() => toggle(p)}
								/>
								{@render personRow(p, i)}
							</label>
							{@render rowTrail(p)}
						</div>
					{:else}
						<div
							class="relative flex items-center gap-3 rounded-theme border border-rule bg-surface px-4 py-2.5 text-ink hover:border-accent group-focus-visible:border-accent"
						>
							<a
								href={`/people/${p.id}`}
								class="flex min-w-0 flex-1 items-center gap-3 after:absolute after:inset-0 after:content-['']"
							>
								{@render personRow(p, i)}
							</a>
							{@render rowTrail(p)}
						</div>
					{/if}
				{/snippet}
				{#snippet placeholder()}
					<!-- The row's own frame, still (handoff, "Placeholders"). -->
					<div class="flex items-center gap-3 rounded-theme border border-rule bg-surface px-4 py-2.5">
						<span class="portrait-frame--1x1 block w-12 shrink-0 border border-rule bg-surface-2"></span>
						<span class="h-2.5 w-2/5 rounded-theme bg-rule"></span>
						<span class="ml-auto h-2.5 w-3.5 rounded-theme bg-rule"></span>
					</div>
				{/snippet}
			</VirtualRows>
		{/if}
	{/if}
</section>

<!-- Table view cells (F82 handoff, "Columns"); the column list is PEOPLE_COLUMNS. -->
{#snippet nameCell(p: Person)}
	<span class="flex min-w-0 items-center gap-3">
		<span class="shrink-0">
			<PersonAvatar personId={p.id} name={p.display_name ?? p.name} version={p.headshot_version} size="xs" />
		</span>
		<span class="truncate">{p.display_name ?? p.name}</span>
	</span>
{/snippet}
{#snippet videosCell(p: Person)}{p.video_count}{/snippet}
{#snippet enrichedCell(p: Person)}<span class="tabular-nums {p.enriched ? 'text-ink' : 'text-muted'}">{p.enriched ?? ''}</span>{/snippet}

<!-- "Keep which name?" — pick the survivor for a multi-select merge, then fold the rest in. -->
{#if choosing}
	<MergeCanonicalDialog
		kind="person"
		items={selectedPeople}
		onclose={() => (choosing = false)}
		onmerged={() => {
			cancelSelect();
			people.refresh();
		}}
	/>
{/if}
