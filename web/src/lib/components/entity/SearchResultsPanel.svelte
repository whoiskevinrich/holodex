<script lang="ts">
	// Shared grouped/tabbed search results (NS1, HOLODEX-249): the nav box's live-typing
	// dropdown and the /search page body render the exact same component — "reuse, don't
	// fork" per the spec. `variant="dropdown"` caps each group at 3 rows (8 on a single
	// tab) behind a "View all" row and positions as an absolute/fixed overlay;
	// `variant="page"` renders every match, uncapped, as static page content.
	//
	// Roving tabindex for both the tab row and result rows (NS5), matching the pattern
	// established by EnrichPicker.svelte — not aria-activedescendant.
	import type { Snippet } from 'svelte';
	import type { Film, Person, SearchResponse, Studio, Tag, Video } from '#lib/types.ts';
	import { SEARCH_TABS, type SearchTab } from '#lib/navSearch.svelte.ts';
	import PersonLinkChip from '#lib/components/person/PersonLinkChip.svelte';
	import StudioLinkChip from './StudioLinkChip.svelte';
	import StudioLogoBox from './StudioLogoBox.svelte';
	import { monogram, peopleOnly } from '#lib/format.ts';
	import { partBadgeLabel } from '#lib/components/video/partBadge.ts';

	let {
		results,
		loading,
		error,
		query,
		activeTab = $bindable('all'),
		variant = 'dropdown',
		showResults = true,
		onnavigate
	}: {
		results: SearchResponse | null;
		loading: boolean;
		error: string;
		query: string;
		activeTab?: SearchTab;
		variant?: 'dropdown' | 'page';
		/** NS2: false while the current page's own grid is filtering in place — the tab
		 *  row still renders (so the owner can tap another tab to preview it) but the
		 *  results body is suppressed, since the page grid below is already showing them. */
		showResults?: boolean;
		/** Called when a result row or "View all" link is activated — dropdown callers
		 *  use this to close the panel before the navigation completes. */
		onnavigate?: () => void;
	} = $props();

	type GroupKey = 'people' | 'videos' | 'studios' | 'tags' | 'films';
	// thumb: true renders a monogram poster chip before the label — films is the one
	// group where a thumbnail matters (design handoff), the rest stay text-only rows.
	// personId / studio mark a people / studio row so the page variant can wrap it in the
	// F68 / F94 hover card (the dropdown never does — a floating card inside a floating panel
	// is out of scope, RD6). A studio row also draws the small logo box in both variants (F94).
	type RowItem = { id: string; label: string; sub: string; href: string; thumb?: boolean; personId?: number; studio?: Studio };
	type Group = { key: GroupKey; label: string; rows: RowItem[]; total: number; hasMore: boolean };

	const GROUP_LABELS: Record<GroupKey, string> = {
		people: 'People',
		videos: 'Videos',
		studios: 'Studios',
		tags: 'Tags',
		films: 'Films'
	};
	const VIEW_ALL_PATH: Record<GroupKey, string> = {
		people: '/people',
		videos: '/',
		studios: '/studios',
		tags: '/tags',
		films: '/films'
	};

	// Rows label with the display spelling when a name decision stands (F60 RD9) — it
	// is what matched. The href still keys on id; nothing here sends `name` back.
	function personRow(p: Person): RowItem {
		return { id: `p${p.id}`, label: p.display_name ?? p.name, sub: `${p.video_count ?? 0}`, href: `/people/${p.id}`, personId: p.id };
	}
	function studioRow(s: Studio): RowItem {
		return { id: `s${s.id}`, label: s.display_name ?? s.name, sub: `${s.video_count ?? 0}`, href: `/studios/${s.id}`, studio: s };
	}
	function tagRow(t: Tag): RowItem {
		return { id: `t${t.id}`, label: t.name, sub: [`${t.video_count ?? 0}`, peopleOnly(t)].filter(Boolean).join(' · '), href: `/tags/${t.id}` };
	}
	// The part rides the sub slot (where people/studios show a count and films a year), so
	// three parts of one media read apart in the results list (HOLODEX-389 RD9).
	function videoRow(v: Video): RowItem {
		return { id: `v${v.id}`, label: v.title, sub: v.part ? partBadgeLabel(v.part) : '', href: `/media/${v.id}` };
	}
	function filmRow(f: Film): RowItem {
		return { id: `f${f.id}`, label: f.display_name ?? f.name, sub: f.year ? String(f.year) : '', href: `/films/${f.id}`, thumb: true };
	}

	// Per-tab cap: tight (3) when "All" is sharing screen space across up to 4 groups,
	// looser (8) when a single type has the whole panel to itself. Uncapped on the page.
	const CAP_ALL = 3;
	const CAP_SINGLE = 8;

	// viewAllHref is deliberately NOT part of Group/buildGroup: it depends only on
	// `query`, which changes on every keystroke well before the debounced `results`
	// does — folding it into `groups` would rebuild every row list on each keystroke
	// instead of only when the actual data changes.
	function viewAllHref(key: GroupKey): string {
		return `${VIEW_ALL_PATH[key]}?q=${encodeURIComponent(query)}`;
	}

	function buildGroup<T>(key: GroupKey, items: T[] | null, toRow: (item: T) => RowItem): Group {
		const all = items ?? [];
		const cap = variant === 'page' ? Infinity : activeTab === 'all' ? CAP_ALL : CAP_SINGLE;
		const rows = all.slice(0, cap).map(toRow);
		return { key, label: GROUP_LABELS[key], rows, total: all.length, hasMore: all.length > rows.length };
	}

	const groups = $derived.by((): Group[] => {
		// films has no dedicated tab (SEARCH_TABS in navSearch.svelte.ts) — it only
		// appears under "All". The backend (HOLODEX-283) already returns an empty
		// films array when films_enabled is off, so no client-side gating is needed.
		const wantedKeys: GroupKey[] =
			activeTab === 'all' ? ['people', 'videos', 'studios', 'tags', 'films'] : [activeTab];
		const built: Group[] = wantedKeys.map((key) => {
			if (key === 'people') return buildGroup(key, results?.people ?? null, personRow);
			if (key === 'studios') return buildGroup(key, results?.studios ?? null, studioRow);
			if (key === 'tags') return buildGroup(key, results?.tags ?? null, tagRow);
			if (key === 'films') return buildGroup(key, results?.films ?? null, filmRow);
			return buildGroup(key, results?.videos ?? null, videoRow);
		});
		return built.filter((g) => g.total > 0);
	});

	const totalMatches = $derived(groups.reduce((n, g) => n + g.total, 0));
	const zeroMatch = $derived(!loading && !error && query.trim() !== '' && totalMatches === 0);

	// Cumulative start index per group, so a flat roving-tabindex index can be assigned
	// to every row + "View all" link across all rendered groups.
	const groupOffsets = $derived.by(() => {
		const offsets: number[] = [];
		let n = 0;
		for (const g of groups) {
			offsets.push(n);
			n += g.rows.length + (g.hasMore ? 1 : 0);
		}
		return offsets;
	});
	const flatCount = $derived(groups.reduce((n, g) => n + g.rows.length + (g.hasMore ? 1 : 0), 0));

	let activeRowIndex = $state(0);
	// A single root ref + data-attributes, rather than an array of per-row bind:this
	// targets — Svelte 5 flags `bind:this={arr[i]}` as a non-reactive binding, and in
	// practice it can resolve to a stale element after the flat row list reshuffles.
	// querySelector against a stable container sidesteps that entirely.
	let panelRootEl = $state<HTMLDivElement | null>(null);

	// A query/tab change reshuffles the flat row list — reset the roving index rather
	// than leaving it pointing at a row that may no longer exist.
	$effect(() => {
		groups;
		activeRowIndex = 0;
	});

	function rowAt(i: number) {
		return panelRootEl?.querySelector<HTMLAnchorElement>(`[data-row-index="${i}"]`) ?? null;
	}
	function tabAt(i: number) {
		return panelRootEl?.querySelector<HTMLButtonElement>(`[data-tab-index="${i}"]`) ?? null;
	}

	function focusRow(i: number) {
		if (flatCount === 0) return;
		activeRowIndex = Math.max(0, Math.min(i, flatCount - 1));
		rowAt(activeRowIndex)?.focus();
	}

	const activeTabIndex = $derived(SEARCH_TABS.findIndex((t) => t.key === activeTab));

	function selectTab(tab: SearchTab) {
		activeTab = tab;
	}

	function onTabKey(e: KeyboardEvent, i: number) {
		if (e.key === 'ArrowRight') {
			e.preventDefault();
			const next = (i + 1) % SEARCH_TABS.length;
			selectTab(SEARCH_TABS[next].key);
			tabAt(next)?.focus();
		} else if (e.key === 'ArrowLeft') {
			e.preventDefault();
			const prev = (i - 1 + SEARCH_TABS.length) % SEARCH_TABS.length;
			selectTab(SEARCH_TABS[prev].key);
			tabAt(prev)?.focus();
		} else if (e.key === 'ArrowDown' && flatCount > 0) {
			e.preventDefault();
			focusRow(0);
		}
	}

	function onRowKey(e: KeyboardEvent, i: number) {
		if (e.key === 'ArrowDown') {
			e.preventDefault();
			focusRow(i + 1);
		} else if (e.key === 'ArrowUp') {
			e.preventDefault();
			if (i === 0) tabAt(activeTabIndex)?.focus();
			else focusRow(i - 1);
		}
	}

	// Screen-reader summary of the result set, announced whenever it changes (NS1's
	// panel replaces the visual history dropdown with no other signal for AT users).
	const announcement = $derived(
		loading
			? 'Searching…'
			: error
				? `Search failed: ${error}`
				: zeroMatch
					? `No matches for "${query.trim()}"`
					: totalMatches > 0
						? `${totalMatches} result${totalMatches === 1 ? '' : 's'} across ${groups.length} categor${groups.length === 1 ? 'y' : 'ies'}`
						: ''
	);
</script>

<div
	bind:this={panelRootEl}
	class="search-panel {variant === 'dropdown' ? (showResults ? 'search-panel-dropdown' : 'search-panel-tabs') : ''}"
>
	<div
		role="tablist"
		aria-label="Search scope"
		class="flex items-center gap-1 overflow-x-auto {variant === 'dropdown'
			? 'border-t border-rule px-1 pb-1.5 pt-1.5'
			: 'pb-2'}"
	>
		{#each SEARCH_TABS as t, i (t.key)}
			<button
				data-tab-index={i}
				type="button"
				role="tab"
				id={`sr-tab-${t.key}`}
				aria-selected={activeTab === t.key}
				aria-controls={`sr-tabpanel-${t.key}`}
				tabindex={activeTab === t.key ? 0 : -1}
				onclick={() => selectTab(t.key)}
				onkeydown={(e) => onTabKey(e, i)}
				class="shrink-0 rounded-theme px-2 py-1 text-xs transition {activeTab === t.key
					? 'bg-surface-2 text-ink'
					: 'text-muted hover:text-ink'}"
			>
				{t.label}
			</button>
		{/each}
	</div>

	{#if showResults}
	<div id={`sr-tabpanel-${activeTab}`} role="tabpanel" aria-labelledby={`sr-tab-${activeTab}`}>
		{#if loading}
			{#each groups.length ? groups : [{ key: 'skeleton', label: '', rows: [], total: 0, hasMore: false }] as g, gi (gi)}
				<div class="px-3 pt-2 pb-1.5" aria-hidden="true">
					{#if g.label}
						<p class="pb-1 text-xs font-medium uppercase tracking-wide text-muted">{g.label}</p>
					{/if}
					<div class="space-y-1.5">
						<div class="h-4 w-3/4 animate-pulse rounded-theme bg-surface-2"></div>
						<div class="h-4 w-1/2 animate-pulse rounded-theme bg-surface-2"></div>
					</div>
				</div>
			{/each}
		{:else if error}
			<p class="px-3 py-4 text-sm text-warn">Couldn't search: {error}</p>
		{:else if zeroMatch}
			<p class="py-6 text-center text-sm text-muted">No matches for "{query.trim()}"</p>
		{:else}
			<!-- Shared shell for a result row and a "View all" row — same roving-tabindex
			     wiring, differing only in href/styling/content. -->
			{#snippet rowLink(flatIndex: number, href: string, kind: 'row' | 'viewall', children: Snippet)}
					<a
						data-row-index={flatIndex}
						{href}
						role="option"
						aria-selected={flatIndex === activeRowIndex}
						tabindex={flatIndex === activeRowIndex ? 0 : -1}
						onfocus={() => (activeRowIndex = flatIndex)}
						onmouseenter={() => (activeRowIndex = flatIndex)}
						onkeydown={(e) => onRowKey(e, flatIndex)}
						onclick={() => onnavigate?.()}
						class={kind === 'viewall'
							? `block border-t border-rule px-3 py-1.5 text-xs text-muted hover:text-ink ${flatIndex === activeRowIndex ? 'bg-surface-2' : ''}`
							: `flex items-center justify-between gap-2 px-3 py-1.5 text-sm text-ink hover:bg-surface-2 ${flatIndex === activeRowIndex ? 'bg-surface-2' : ''}`}
					>
						{@render children()}
					</a>
			{/snippet}
			{#snippet resultRow(flatIndex: number, href: string, kind: 'row' | 'viewall', children: Snippet, person?: { id: number; name: string }, studio?: { id: number; name: string })}
				<li role="presentation">
					{#if studio && variant === 'page'}
						<!-- F94 studio hover card, same rule as the people rows (RD6). -->
						<StudioLinkChip id={studio.id} name={studio.name} wrapClass="relative block">
							{@render rowLink(flatIndex, href, kind, children)}
						</StudioLinkChip>
					{:else if person && variant === 'page'}
						<!-- F68 hover card on the /search page's people rows only (RD6). The row's
						     own <a> — roving tabindex, option role, handlers — is untouched inside. -->
						<PersonLinkChip id={person.id} name={person.name} wrapClass="relative block">
							{@render rowLink(flatIndex, href, kind, children)}
						</PersonLinkChip>
					{:else}
						{@render rowLink(flatIndex, href, kind, children)}
					{/if}
				</li>
			{/snippet}
			{#each groups as g, gi (g.key)}
				<div role="group" aria-labelledby={activeTab === 'all' ? `sr-grp-${g.key}` : undefined}>
					{#if activeTab === 'all'}
						<p id={`sr-grp-${g.key}`} class="px-3 pt-2 pb-1 text-xs font-medium uppercase tracking-wide text-muted">
							{g.label}
						</p>
					{/if}
					<ul role="listbox" aria-label={g.label}>
						{#each g.rows as row, ri (row.id)}
							{@const flatIndex = groupOffsets[gi] + ri}
							{#snippet rowBody()}
								<span class="flex min-w-0 flex-1 items-center gap-2">
									{#if row.thumb}
										<span
											class="flex h-6 w-4 shrink-0 items-center justify-center rounded-theme bg-logo-plate text-[9px] font-semibold text-logo-plate-ink"
											aria-hidden="true">{monogram(row.label)}</span
										>
									{/if}
									{#if row.studio}
										<StudioLogoBox studio={row.studio} size="sm" decorative />
									{/if}
									<span class="truncate">{row.label}</span>
								</span>
								{#if row.sub}<span class="shrink-0 text-xs text-muted">{row.sub}</span>{/if}
							{/snippet}
							{@render resultRow(flatIndex, row.href, 'row', rowBody, row.personId !== undefined ? { id: row.personId, name: row.label } : undefined, row.studio ? { id: row.studio.id, name: row.label } : undefined)}
						{/each}
						{#if g.hasMore}
							{@const flatIndex = groupOffsets[gi] + g.rows.length}
							{#snippet viewAllBody()}
								View all {g.total} in {g.label} →
							{/snippet}
							{@render resultRow(flatIndex, viewAllHref(g.key), 'viewall', viewAllBody)}
						{/if}
					</ul>
				</div>
			{/each}
		{/if}
	</div>
	{/if}
</div>

{#if showResults}
	<p class="sr-only" role="status" aria-live="polite">{announcement}</p>
{/if}

<style>
	/* ≥640px: absolute dropdown matching the box's width (today's behavior). <640px:
	   a fixed full-width sheet so the panel never clips or needs horizontal scroll
	   on a phone viewport (NS1's mobile requirement). Page variant is always static. */
	.search-panel-dropdown,
	.search-panel-tabs {
		position: absolute;
		left: 0;
		right: 0;
		top: 100%;
		z-index: 50;
		margin-top: 0.25rem;
		border-radius: var(--radius);
		border: 1px solid var(--rule);
		background: var(--surface);
		box-shadow: 0 10px 25px -5px rgb(0 0 0 / 0.2);
	}
	.search-panel-dropdown {
		max-height: 70vh;
		overflow-y: auto;
	}
	@media (max-width: 639px) {
		.search-panel-dropdown {
			position: fixed;
			left: 0;
			right: 0;
			top: var(--header-height, 3.5rem);
			bottom: 0;
			max-height: none;
			margin-top: 0;
			border-radius: 0;
			border-left: none;
			border-right: none;
		}
	}
	/* .search-panel-tabs (NS2 in-place mode) deliberately keeps the compact absolute
	   positioning at every width, never the fixed full-height sheet above — with no
	   results body to fill it, that sheet would sit as an empty overlay hiding the
	   very page grid it's supposed to let show through. */
</style>
