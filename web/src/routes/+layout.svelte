<script lang="ts">
	import '../app.css';
	import { untrack } from 'svelte';
	import { page } from '$app/state';
	import { goto, afterNavigate, onNavigate } from '$app/navigation';
	import { ownerView } from '#lib/ownerView.svelte.ts';
	import { activity } from '#lib/activity.svelte.ts';
	import { searchHistory } from '#lib/searchHistory.svelte.ts';
	import { navSearch, ownsSearchText, pageScopeFor } from '#lib/navSearch.svelte.ts';
	import { dismissable } from '#lib/actions/dismissable.ts';
	import ActivityIndicator from '#lib/components/activity/ActivityIndicator.svelte';
	import SearchResultsPanel from '#lib/components/entity/SearchResultsPanel.svelte';
	import QuerySuggestPanel from '#lib/components/entity/QuerySuggestPanel.svelte';
	import QueryHelp from '#lib/components/entity/QueryHelp.svelte';
	import { isQueryMode, isTagQuery } from '#lib/query.ts';
	import { queryAssist } from '#lib/queryAssist.svelte.ts';
	import HotkeySheet from '#lib/components/shared/HotkeySheet.svelte';
	import { guardKeydown, fire, hotkeys, SHEET_KEY } from '#lib/actions/hotkey.svelte.ts';
	import { silenceMediaInDev } from '#lib/devSilence.ts';
	import { reauth, trackEdits } from '#lib/reauth.svelte.ts';
	import { lastNavigation } from '#lib/lastNavigation.ts';
	import SessionExpiredBanner from '#lib/components/activity/SessionExpiredBanner.svelte';
	import { purgeLegacyFilters } from '#lib/listState.ts';

	let { children } = $props();

	$effect(silenceMediaInDev);
	$effect(purgeLegacyFilters);

	let searchInput = $state<HTMLInputElement | null>(null);
	let searchFormEl = $state<HTMLFormElement | null>(null);
	// The box's expanded focus session — history dropdown OR live results panel,
	// never both. Closed only by Escape or a click outside the box (not blur), so Tab
	// can reach the tab row and result rows inside the panel (NS5).
	let boxOpen = $state(false);
	let activeIdx = $state(-1); // keyboard-highlighted history row, -1 = none
	const hasQuery = $derived(navSearch.query.trim() !== '');
	// A focused, empty box shows recent searches and the field hint, or the hint alone (P0-12).
	const showHistory = $derived(boxOpen && !hasQuery);
	// The search help, shared by the recent-searches dropdown and the query panel so it stays
	// open from one to the other. Typing plain words closes it (handoff States).
	let helpOpen = $state(false);
	const showPanel = $derived(boxOpen && hasQuery);
	// F87 query mode (query-language-handoff.md): a field condition, an operator or a
	// parenthesis in the box makes it a video query — suggestions in place of the tabs,
	// and Enter opens browse with it.
	const queryMode = $derived(isQueryMode(navSearch.query));
	const queryError = $derived(queryMode ? queryAssist.errorFor(navSearch.query) : null);
	let queryAnnounce = $state('');
	$effect(() => {
		queryAnnounce = queryMode ? 'Query mode' : '';
		if (!queryMode) queryAssist.reset();
	});
	$effect(() => {
		if (hasQuery && !queryMode) helpOpen = false;
	});
	function assistUpdate() {
		if (queryMode && searchInput) {
			queryAssist.update(navSearch.query, searchInput.selectionStart ?? navSearch.query.length, activity.effectiveOwner, peopleQuery);
		}
	}
	function applySuggestion(i: number) {
		const next = queryAssist.accept(navSearch.query, i);
		if (!next) return false;
		navSearch.setQuery(next.text);
		requestAnimationFrame(() => {
			searchInput?.setSelectionRange(next.caret, next.caret);
			assistUpdate();
		});
		return true;
	}
	// Enter in query mode: parse now; a valid query opens browse with its canonical form, or
	// filters the People list beside its filters and sort (P0-16); an invalid one runs
	// nothing and keeps its error showing.
	async function runQuery(text: string) {
		const people = peopleQuery;
		const r = await queryAssist.parseNow(text, people);
		if (!r.ok) {
			boxOpen = true;
			return;
		}
		searchHistory.record(text.trim());
		closeBox();
		// Read after the parse, so a filter changed meanwhile is kept.
		const params = new URLSearchParams(people ? location.search : '');
		params.set('expr', r.canonical);
		goto(`${people ? '/people' : '/'}?${params}`);
	}

	// NS2: the current page's own scope (null on pages with no single-entity list,
	// e.g. /search or a detail page). In-place is active when the box's selected tab
	// matches it — the page's own grid filters live and the dropdown shows only the
	// tab row (so the owner can still tap another tab to preview it, per the design
	// handoff's Part A) instead of the full results body.
	const pageScope = $derived(pageScopeFor(page.route.id));
	const inPlaceActive = $derived(pageScope !== null && navSearch.activeTab === pageScope);
	// The owner's tag query on the People page filters that list; every other query, and all
	// of a visitor's, searches videos (F87 P0-16).
	const peopleQuery = $derived(
		inPlaceActive && pageScope === 'people' && activity.effectiveOwner && isTagQuery(navSearch.query)
	);

	$effect(() => {
		navSearch.setInPlace(inPlaceActive);
	});

	// Landing on a page gives the box that page's own text and tab (NS7, and NS2's "default
	// tab on load"). Pages without either leave both as they were. A pre-effect, so it runs
	// before the new page mounts and reads the box, and after the old one is gone. Same-page
	// arrivals are the list's own (inPlaceSearch). The address bar, not `page.url`: Back to a
	// filtered list has the URL it first loaded with in `page.url`.
	const pathname = $derived(page.url.pathname);
	$effect.pre(() => {
		const path = pathname;
		untrack(() => {
			if (ownsSearchText(page.route.id) && navSearch.keepAt !== path) navSearch.arrive(pageScope, new URLSearchParams(location.search));
		});
	});

	// Load persisted UI state on mount.
	$effect(() => {
		ownerView.init();
		searchHistory.init();
	});

	// Poll system activity app-wide so the header indicator reflects background
	// work on every page (F21.5); ref-counted with the /status page.
	$effect(() => {
		activity.start();
		return () => activity.stop();
	});

	// Unsaved input holds an auth-proxy re-auth reload instead of wiping it
	// (HOLODEX-502). Moving to another page leaves that input behind, so it no
	// longer counts; a query-string or hash change on the same page doesn't.
	$effect(trackEdits);
	// Before the new page mounts: the Media grid takes its snapshot in its first `$effect`,
	// which can run ahead of afterNavigate and would see the previous navigation's type.
	onNavigate(({ type }) => {
		lastNavigation.type = type;
	});
	afterNavigate(({ from, to }) => {
		// SvelteKit 3 hands the initial `enter` navigation a `from` whose url is null.
		if (from?.url?.pathname !== to?.url.pathname) reauth.dirty = false;
	});

	// Ctrl-/Cmd-K focuses the global search (F4.10).
	$effect(() => {
		function onKey(e: KeyboardEvent) {
			if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') {
				e.preventDefault();
				searchInput?.focus();
			}
		}
		window.addEventListener('keydown', onKey);
		return () => window.removeEventListener('keydown', onKey);
	});

	// Page-scoped hotkeys (F62): the one window listener for every `use:hotkey` button
	// plus the `?` sheet. Bubble phase, so a closer handler that preventDefault()s wins
	// (HOLODEX-249); the rest of the guard order is in `guardKeydown`.
	let sheetOpen = $state(false);
	$effect(() => {
		function onHotkey(e: KeyboardEvent) {
			const key = guardKeydown(
				e,
				document.querySelector('[role="dialog"]:not([data-hotkey-sheet])') !== null,
				sheetOpen
			);
			if (!key) return;
			e.preventDefault();
			if (key === SHEET_KEY) {
				sheetOpen = !sheetOpen;
				return;
			}
			const entry = hotkeys.find(key);
			if (entry) fire(entry);
		}
		window.addEventListener('keydown', onHotkey);
		return () => window.removeEventListener('keydown', onHotkey);
	});

	function closeBox() {
		boxOpen = false;
		activeIdx = -1;
		helpOpen = false; // the help belongs to one focus session
	}

	// Run a search: record it in history, then navigate. Shared by form submit and
	// clicking a history row. Doesn't clear the box's query (matches today's
	// behavior — the submitted term stays visible after navigating to /search).
	function runSearch(term: string) {
		const q = term.trim();
		if (!q) return;
		if (isQueryMode(q)) {
			void runQuery(q);
			return;
		}
		searchHistory.record(q);
		closeBox();
		goto(`/search?q=${encodeURIComponent(q)}`);
	}

	// Enter with nothing else focused submits the typed term natively via the form;
	// a focused history/panel row handles its own activation instead (NS5).
	function submitSearch(e: Event) {
		e.preventDefault();
		runSearch(navSearch.query);
	}

	function openBox() {
		activeIdx = -1;
		boxOpen = true;
		assistUpdate(); // Edit as text lands focused in query mode with no keystroke
	}

	function onSearchInput(e: Event) {
		navSearch.setQuery((e.currentTarget as HTMLInputElement).value);
		activeIdx = -1;
		assistUpdate();
		// Typing always means "show me results" — reopens the box if a prior Escape
		// left it closed while focus stayed in the input (NS5: Escape doesn't clear
		// the query, so the very next keystroke should resume live filtering).
		boxOpen = true;
	}

	function clearSearch() {
		navSearch.clear();
		// NS2: return to the current page's own scope if it has one (so clearing on
		// e.g. /people doesn't strand the box on a mismatched tab), else 'all'.
		navSearch.activeTab = pageScope ?? 'all';
		searchInput?.focus();
	}

	function pickHistory(q: string) {
		navSearch.setQuery(q);
		runSearch(q);
	}

	// ArrowDown from the input moves the roving highlight into the history list
	// (mirrors the tab row's own ArrowDown-into-first-row behavior below). Enter is
	// handled explicitly rather than relying on native implicit form submission —
	// browsers don't reliably treat Enter as a submit trigger once other buttons
	// share the form (EnrichPicker.svelte's input takes the same explicit approach).
	function historyRowAt(i: number) {
		return searchFormEl?.querySelector<HTMLButtonElement>(`[data-history-index="${i}"]`) ?? null;
	}

	function onInputKeydown(e: KeyboardEvent) {
		// Query mode keeps focus in the input (aria-activedescendant): ↑/↓ move the
		// highlight, Tab inserts the highlighted (or first) suggestion.
		if (queryMode && boxOpen && queryAssist.suggestions.length) {
			if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
				e.preventDefault();
				queryAssist.move(e.key === 'ArrowDown' ? 1 : -1);
				return;
			}
			if (e.key === 'Tab' && !e.shiftKey && applySuggestion(queryAssist.highlight)) {
				e.preventDefault();
				return;
			}
		}
		if (showHistory && e.key === 'ArrowDown' && searchHistory.items.length) {
			e.preventDefault();
			activeIdx = 0;
			historyRowAt(0)?.focus();
		} else if (e.key === 'Enter') {
			e.preventDefault();
			runSearch(navSearch.query);
		}
	}

	// Roving tabindex within the history list (NS5) — Tab reaches the highlighted
	// row; ↓/↑ move it; Enter/click activate via the row's own native button
	// behavior, matching EnrichPicker.svelte's established pattern.
	function onHistoryRowKey(e: KeyboardEvent, i: number) {
		const items = searchHistory.items;
		if (e.key === 'ArrowDown') {
			e.preventDefault();
			const next = Math.min(i + 1, items.length - 1);
			activeIdx = next;
			historyRowAt(next)?.focus();
		} else if (e.key === 'ArrowUp') {
			e.preventDefault();
			if (i === 0) {
				activeIdx = -1;
				searchInput?.focus();
			} else {
				activeIdx = i - 1;
				historyRowAt(i - 1)?.focus();
			}
		}
	}
</script>

<!-- `flex-wrap` here and on the nav below is the header's narrow-width guard (HOLODEX-356).
     In owner view the bar carries ~800px of content — logo, search, five content links, the
     activity dot and the three owner controls — against 705px of usable width at 768px. As one
     unwrappable row the only item that could shrink was the search box, which collapsed to its
     42px min-content (an unusable input) and *still* left the nav 47px past the edge, so every
     page scrolled sideways. Wrapping spends vertical space instead: the nav drops to its own row
     and the search box keeps its full `max-w-md`. Both are no-ops at desktop width, where the row
     fits as before. -->
<header class="flex flex-wrap items-center justify-between gap-4 border-b border-rule px-6 py-3">
	<a href="/" class="skin-title text-lg font-semibold tracking-tight text-ink">Holodex</a>

	<form
		bind:this={searchFormEl}
		data-search-box
		onsubmit={submitSearch}
		use:dismissable={{
			enabled: boxOpen,
			inside: '[data-search-box]',
			onclose: (viaEscape) => {
				closeBox();
				if (viaEscape) searchInput?.focus();
			}
		}}
		class="relative max-w-md flex-1"
	>
		<div class="relative">
			<input
				id="global-search-input"
				bind:this={searchInput}
				value={navSearch.query}
				oninput={onSearchInput}
				onfocus={openBox}
				onclick={openBox}
				onkeydown={onInputKeydown}
				onkeyup={(e) => (e.key === 'ArrowLeft' || e.key === 'ArrowRight' || e.key === 'Home' || e.key === 'End') && assistUpdate()}
				aria-label="Search everything"
				placeholder="Search everything…  (Ctrl-K)"
				role={queryMode ? 'combobox' : undefined}
				aria-autocomplete={queryMode ? 'list' : undefined}
				aria-expanded={queryMode ? showPanel : undefined}
				aria-controls={queryMode ? 'query-suggestions' : undefined}
				aria-activedescendant={queryMode && queryAssist.highlight >= 0 ? `query-suggestions-${queryAssist.highlight}` : undefined}
				aria-describedby={queryError ? 'query-error' : undefined}
				class="w-full rounded-theme border bg-surface px-3 py-1.5 text-ink outline-none placeholder:text-muted {queryMode
					? 'pr-[4.5rem] font-mono text-[13px]'
					: 'pr-7 text-sm'} {queryError ? 'border-warn' : 'border-rule focus:border-accent'}"
			/>
			{#if queryMode}
				<span
					aria-hidden="true"
					class="pointer-events-none absolute right-7 top-1/2 -translate-y-1/2 rounded-theme border border-accent px-1 text-xs leading-4 text-accent"
					>query</span
				>
			{/if}
			<span class="sr-only" aria-live="polite">{queryAnnounce}</span>
			{#if hasQuery}
				<button
					type="button"
					onclick={clearSearch}
					aria-label="Clear search"
					class="absolute right-1.5 top-1/2 -translate-y-1/2 rounded-theme px-1 text-muted hover:text-ink"
				>
					×
				</button>
			{/if}
		</div>

		<!-- History dropdown: shown only on a focused, EMPTY box (QW1) — hides the
		     instant the user types, when the live results panel takes over below.
		     Roving tabindex (NS5): the highlighted row is the lone tab stop. -->
		{#if showHistory}
			<!-- A dropdown; the full-width sheet below sm only while the help makes it tall. -->
			<div
				class="absolute left-0 right-0 top-full z-50 mt-1 max-h-[70vh] overflow-y-auto rounded-theme border border-rule bg-surface shadow-lg {helpOpen
					? 'max-sm:fixed max-sm:bottom-0 max-sm:top-[var(--header-height,3.5rem)] max-sm:mt-0 max-sm:max-h-none max-sm:rounded-none max-sm:border-x-0'
					: ''}"
			>
				{#if searchHistory.items.length}
					<ul id="search-history" role="listbox" aria-label="Recent searches">
						{#each searchHistory.items as q, i (q)}
							<li role="presentation">
								<div
									class="flex items-center gap-2 {i === activeIdx ? 'bg-surface-2 text-ink' : 'text-ink hover:bg-surface-2'}"
								>
									<button
										data-history-index={i}
										type="button"
										role="option"
										aria-selected={i === activeIdx}
										tabindex={i === activeIdx ? 0 : -1}
										onclick={() => pickHistory(q)}
										onfocus={() => (activeIdx = i)}
										onmouseenter={() => (activeIdx = i)}
										onkeydown={(e) => onHistoryRowKey(e, i)}
										class="flex-1 truncate px-3 py-1.5 text-left text-sm"
									>
										{q}
									</button>
									<button
										type="button"
										aria-label={`Remove "${q}" from history`}
										class="shrink-0 px-2 text-muted hover:text-ink"
										onclick={() => {
											searchHistory.remove(q);
											activeIdx = -1; // list shifted — drop the (now stale) highlight
										}}
									>
										×
									</button>
								</div>
							</li>
						{/each}
					</ul>
				{/if}
				{#if helpOpen}
					<QueryHelp id="search-help" isOwner={activity.effectiveOwner} />
				{/if}
				<!-- The field hint (P0-12): four built-ins and the way into the full help. -->
				<div class="border-t border-rule px-3 py-1.5 text-xs text-muted">
					<p>Search by field: <span class="font-mono">tag: person: studio: year:</span> and more</p>
					<div class="mt-1 flex items-center justify-between gap-3">
						{#if searchHistory.items.length}
							<button
								type="button"
								class="hover:text-ink"
								onclick={() => {
									searchHistory.clear();
									activeIdx = -1;
								}}
							>
								Clear history
							</button>
						{:else}
							<span></span>
						{/if}
						<button
							type="button"
							class="text-ink underline"
							aria-expanded={helpOpen}
							aria-controls="search-help"
							onmousedown={(e) => e.preventDefault()}
							onclick={() => (helpOpen = !helpOpen)}>{helpOpen ? 'Hide help' : 'What can I search?'}</button
						>
					</div>
				</div>
			</div>
		{:else if showPanel && queryMode}
			<QuerySuggestPanel
				text={navSearch.query}
				error={queryError}
				suggestions={queryAssist.suggestions}
				highlight={queryAssist.highlight}
				heading={queryAssist.heading}
				listId="query-suggestions"
				errorId="query-error"
				isOwner={activity.effectiveOwner}
				enterHint={peopleQuery ? 'Enter filters people' : undefined}
				bind:helpOpen
				onpick={(i) => {
					applySuggestion(i);
					searchInput?.focus();
				}}
				onhover={(i) => (queryAssist.highlight = i)}
			/>
		{:else if showPanel}
			<SearchResultsPanel
				results={navSearch.results}
				loading={navSearch.loading}
				error={navSearch.error}
				query={navSearch.query}
				bind:activeTab={navSearch.activeTab}
				variant="dropdown"
				showResults={!inPlaceActive}
				onnavigate={closeBox}
			/>
		{/if}
	</form>

	<!-- Wraps for the same reason as the header (HOLODEX-356): on a phone the nav alone is wider
	     than the viewport, so it needs a second line of its own. Left-aligned on that line, under
	     the logo — `justify-between` places a lone wrapped item at the start, and matching the
	     logo's edge reads better than a right-aligned orphan row. -->
	<nav class="flex flex-wrap items-center gap-3 text-sm text-muted">
		<a href="/" class="hover:text-ink">Media</a>
		<a href="/people" class="hover:text-ink">People</a>
		<a href="/studios" class="hover:text-ink">Studios</a>
		<a href="/tags" class="hover:text-ink">Tags</a>
		<!-- Playlists (F69 OQ1): the owner always; a visitor only once a playlist is
		     public — a visitor with nothing to see gets no dead nav item. -->
		{#if activity.isOwner || (activity.caps?.public_playlists ?? 0) > 0}
			<a href="/playlists" class="hover:text-ink">Playlists</a>
		{/if}
		{#if activity.caps?.films_enabled}
			<a href="/films" class="hover:text-ink">Films</a>
		{/if}

		<!-- Owner chrome, separated from the content nav so the bar reads in tiers (F35):
		     activity · Owner hub · Owner-view toggle · skin picker. Keys/Status/Trash
		     no longer live in the content nav — they're tabs under the Owner gear. -->
		<span class="flex items-center gap-3 border-l border-rule pl-3">
			<ActivityIndicator />

		<!-- Owner tools hub entry (F35): a single gear in the owner-chrome cluster that
		     opens /owner (Status · Metadata keys · Trash as tabs) — replacing the three
		     former peer links. Gated on effectiveOwner OR needToken, so a signed-out (or
		     not-yet-authenticated) visitor still has a way back to the token prompt on
		     /owner/status — effectiveOwner alone hid this entirely once
		     signed out, since it also requires Owner view to be on. Visitor view (Owner
		     view off) still hides it while genuinely owner, matching F29's intent.
		     Active (on an /owner route) = text-accent + aria-current; never a fill, so
		     the one solid accent stays the Owner-view ON state / a page's primary action.
		     Label hides below `sm`, like the toggle and skin picker. Placed before the
		     toggle to avoid mis-clicks between the two. -->
		{#if activity.effectiveOwner || activity.needToken}
			{@const ownerActive = page.url.pathname.startsWith('/owner')}
			<a
				href="/owner"
				aria-label="Owner tools"
				aria-current={ownerActive ? 'page' : undefined}
				title="Owner tools"
				class="flex items-center gap-1.5 rounded-theme border border-rule px-2 py-1 text-xs transition {ownerActive
					? 'text-accent'
					: 'text-muted hover:text-ink'}"
			>
				<svg
					xmlns="http://www.w3.org/2000/svg"
					fill="none"
					viewBox="0 0 24 24"
					stroke-width="1.5"
					stroke="currentColor"
					class="h-3.5 w-3.5"
					aria-hidden="true"
				>
					<path
						stroke-linecap="round"
						stroke-linejoin="round"
						d="M9.594 3.94c.09-.542.56-.94 1.11-.94h2.593c.55 0 1.02.398 1.11.94l.213 1.281c.063.374.313.686.645.87.074.04.147.083.22.127.324.196.72.257 1.075.124l1.217-.456a1.125 1.125 0 0 1 1.37.49l1.296 2.247a1.125 1.125 0 0 1-.26 1.431l-1.003.827c-.293.241-.438.613-.43.992a7.723 7.723 0 0 1 0 .255c-.008.378.137.75.43.991l1.004.827c.424.35.534.955.26 1.43l-1.298 2.247a1.125 1.125 0 0 1-1.369.491l-1.217-.456c-.355-.133-.75-.072-1.076.124a6.47 6.47 0 0 1-.22.128c-.331.183-.581.495-.644.869l-.213 1.281c-.09.543-.56.94-1.11.94h-2.594c-.55 0-1.019-.398-1.11-.94l-.213-1.281c-.062-.374-.312-.686-.644-.87a6.52 6.52 0 0 1-.22-.127c-.325-.196-.72-.257-1.076-.124l-1.217.456a1.125 1.125 0 0 1-1.369-.49l-1.297-2.247a1.125 1.125 0 0 1 .26-1.431l1.004-.827c.292-.24.437-.613.43-.992a6.932 6.932 0 0 1 0-.255c.007-.378-.138-.75-.43-.991l-1.004-.827a1.125 1.125 0 0 1-.26-1.43l1.297-2.247a1.125 1.125 0 0 1 1.37-.491l1.216.456c.356.133.751.072 1.076-.124.072-.044.146-.086.22-.128.332-.183.582-.495.644-.869l.214-1.28Z"
					/>
					<path stroke-linecap="round" stroke-linejoin="round" d="M15 12a3 3 0 1 1-6 0 3 3 0 0 1 6 0Z" />
				</svg>
				<span class="hidden sm:inline">Owner</span>
			</a>
		{/if}

		<!-- Owner-view toggle (F29, relabeled in F35): a binary switch that hides ALL
		     owner-only controls and data for a faithful visitor preview. Owner-only;
		     presentation only — it never changes the admin token or any server gate
		     (ADR-030). ON = accent fill (the active/primary semantic, doubling as the
		     "powers on" indicator); OFF = muted outline. Icon swaps open-eye/eye-slash
		     so meaning isn't color-only. Label tucks away below `sm`. Backed by the
		     `ownerView` store. -->
		{#if activity.isOwner}
			<button
				type="button"
				role="switch"
				aria-checked={ownerView.enabled}
				aria-label="Owner view"
				title={ownerView.enabled
					? 'Owner view — switch to visitor preview'
					: 'Previewing as visitor — switch to owner view'}
				onclick={() => ownerView.toggle()}
				class="flex items-center gap-1.5 rounded-theme border px-2 py-1 text-xs transition {ownerView.enabled
					? 'border-transparent bg-accent text-accent-ink'
					: 'border-rule text-muted hover:text-ink'}"
			>
				{#if ownerView.enabled}
					<svg
						xmlns="http://www.w3.org/2000/svg"
						fill="none"
						viewBox="0 0 24 24"
						stroke-width="1.5"
						stroke="currentColor"
						class="h-3.5 w-3.5"
						aria-hidden="true"
					>
						<path
							stroke-linecap="round"
							stroke-linejoin="round"
							d="M2.036 12.322a1.012 1.012 0 0 1 0-.639C3.423 7.51 7.36 4.5 12 4.5c4.638 0 8.573 3.007 9.963 7.183.07.207.07.431 0 .639C20.577 16.49 16.64 19.5 12 19.5c-4.638 0-8.573-3.007-9.963-7.178Z"
						/>
						<path stroke-linecap="round" stroke-linejoin="round" d="M15 12a3 3 0 1 1-6 0 3 3 0 0 1 6 0Z" />
					</svg>
				{:else}
					<svg
						xmlns="http://www.w3.org/2000/svg"
						fill="none"
						viewBox="0 0 24 24"
						stroke-width="1.5"
						stroke="currentColor"
						class="h-3.5 w-3.5"
						aria-hidden="true"
					>
						<path
							stroke-linecap="round"
							stroke-linejoin="round"
							d="M3.98 8.223A10.477 10.477 0 0 0 1.934 12C3.226 16.338 7.244 19.5 12 19.5c.993 0 1.953-.138 2.863-.395M6.228 6.228A10.45 10.45 0 0 1 12 4.5c4.756 0 8.773 3.162 10.065 7.498a10.523 10.523 0 0 1-4.293 5.774M6.228 6.228 3 3m3.228 3.228 3.65 3.65m7.894 7.894L21 21m-3.228-3.228-3.65-3.65m0 0a3 3 0 1 0-4.243-4.243m4.242 4.242L9.88 9.88"
						/>
					</svg>
				{/if}
				<span class="hidden sm:inline">Owner view</span>
			</button>
		{/if}
		</span>
	</nav>
</header>

<SessionExpiredBanner />

<!-- Announces Owner-view changes that don't originate from the toggle itself
     (auto-reveal on owner-only routes, F29 P0-6); the switch announces its own
     manual flips via aria-checked. -->
<p class="sr-only" role="status" aria-live="polite">{ownerView.announcement}</p>

{#if sheetOpen}
	<HotkeySheet onclose={() => (sheetOpen = false)} />
{/if}

<main class="px-6 py-6">
	{@render children()}
</main>
