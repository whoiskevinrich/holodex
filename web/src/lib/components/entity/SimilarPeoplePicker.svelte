<script lang="ts">
	// The add dialog of a person's "Similar to" section (F99, HOLODEX-696,
	// docs/design/similar-people-handoff.md): chips for the people already linked, whose × removes
	// the link, and a search that links the person chosen. PersonPicker's sibling, not a mode of
	// it: a link has no role, and nothing here creates a person. The page owns the list, the
	// writes and the one busy gate the tiles share; it mounts this outside PeopleGrid, so the
	// first add's swap from CTA to grid can't drop the search.
	import { onDestroy, onMount, tick } from 'svelte';
	import { api } from '#lib/api.ts';
	import { personKey, toMessage, videoCount } from '#lib/format.ts';
	import { ServerSearch } from '#lib/serverSearch.svelte.ts';
	import type { Person } from '#lib/types.ts';
	import AttachedChip from './AttachedChip.svelte';
	import PickerShell, { focusOptionIn } from './PickerShell.svelte';

	let {
		personId,
		personName,
		people,
		busyKey,
		add,
		remove,
		onclose
	}: {
		personId: number;
		personName: string;
		// The people linked now.
		people: Person[];
		busyKey: string | null;
		// Both reject when the write fails; the reason shows here.
		add: (p: Person) => Promise<void>;
		remove: (p: Person) => Promise<void>;
		onclose: () => void;
	} = $props();

	const MIN_LETTERS = 2;
	// Above the server's default of 10: the people left out below come off the same limit.
	const SEARCH_LIMIT = 50;

	let query = $state('');
	let active = $state(0);
	let commitError = $state('');
	let input = $state<HTMLInputElement | null>(null);
	let dialogEl = $state<HTMLElement | null>(null);

	const search = new ServerSearch<Person>(async (q) => (await api.search(q, undefined, SEARCH_LIMIT)).people ?? []);
	const typed = $derived(query.trim());
	const linked = $derived(new Set(people.map((p) => p.id)));
	// Someone with no videos to watch is hidden from the section, so linking them would show nothing.
	const results = $derived(search.items.filter((p) => p.id !== personId && p.video_count));

	$effect(() => search.set(typed.length < MIN_LETTERS ? '' : typed));
	$effect(() => {
		void search.items;
		active = 0;
	});
	onDestroy(() => search.cancel());
	onMount(() => input?.focus());

	const shownName = (p: Person) => p.display_name ?? p.name;

	async function commit(write: (p: Person) => Promise<void>, p: Person) {
		if (busyKey) return;
		commitError = '';
		try {
			await write(p);
		} catch (e) {
			commitError = toMessage(e);
		}
	}

	async function removeChip(p: Person) {
		await commit(remove, p);
		await tick();
		// The chip took focus with it.
		if (document.activeElement === document.body) input?.focus();
	}

	function pick(p: Person | undefined) {
		if (p && !linked.has(p.id)) void commit(add, p);
	}

	function onSearchKey(e: KeyboardEvent) {
		if (e.key === 'ArrowDown' && results.length) {
			e.preventDefault();
			focusOption(0);
		} else if (e.key === 'Enter') {
			e.preventDefault();
			// Never pick from an older query's rows while the typed one is in flight.
			if (search.answered === typed) pick(results[active]);
		}
	}

	function onOptionKey(e: KeyboardEvent, i: number) {
		if (e.key === 'Enter' || e.key === ' ') {
			e.preventDefault();
			pick(results[i]);
		} else if (e.key === 'ArrowDown') {
			e.preventDefault();
			focusOption((i + 1) % results.length);
		} else if (e.key === 'ArrowUp') {
			e.preventDefault();
			if (i === 0) input?.focus();
			else focusOption(i - 1);
		}
	}

	function focusOption(i: number) {
		active = i;
		focusOptionIn(dialogEl, 'similar-opt', i);
	}
</script>

<PickerShell titleId="similar-picker-title" {onclose} bind:dialogEl>
	{#snippet header()}
		<h2 id="similar-picker-title" class="skin-title min-w-0 wrap-anywhere text-lg font-semibold text-ink">
			Similar to {personName}
		</h2>
	{/snippet}

	{#if people.length}
		<!-- Scrolls on its own, so a long list never squeezes the results out. -->
		<ul class="mb-3 flex max-h-[25vh] shrink-0 flex-wrap gap-1.5 overflow-y-auto">
			{#each people as p (p.id)}
				<AttachedChip
					label={shownName(p)}
					removeLabel={`Remove ${shownName(p)}`}
					busy={busyKey === personKey(p)}
					disabled={busyKey !== null}
					onremove={() => removeChip(p)}
				/>
			{/each}
		</ul>
	{/if}

	<!-- svelte-ignore a11y_role_has_required_aria_props -->
	<input
		bind:this={input}
		bind:value={query}
		onkeydown={onSearchKey}
		role="combobox"
		aria-expanded={results.length > 0}
		aria-controls="similar-options"
		aria-label="Search people by name"
		placeholder="Search people by name…"
		class="w-full rounded-theme border border-rule bg-surface px-3 py-1.5 text-sm text-ink outline-none placeholder:text-muted focus:border-accent"
	/>

	<p class="mt-2 text-xs text-muted" aria-live="polite">
		{#if typed.length < MIN_LETTERS}
			Type at least two characters to search.
		{:else if search.loading}
			Searching…
		{:else if search.error}
			<span class="text-warn">{search.error}</span>
		{:else if results.length}
			{results.length} match{results.length === 1 ? '' : 'es'}
		{:else}
			No matches for "{typed}".
		{/if}
	</p>

	<ul id="similar-options" role="listbox" aria-label="People" class="mt-2 flex-1 overflow-y-auto">
		<!-- The rows take the highlight on mousemove, not mouseenter: mouseenter also fires when a row
		     appears under a resting pointer, and Enter would then link that person. -->
		{#each results as p, i (p.id)}
			{@const isLinked = linked.has(p.id)}
			<li
				id="similar-opt-{i}"
				role="option"
				tabindex={i === active ? 0 : -1}
				aria-selected={i === active}
				aria-disabled={isLinked || busyKey !== null}
				onclick={() => pick(p)}
				onkeydown={(e) => onOptionKey(e, i)}
				onfocus={() => (active = i)}
				onmousemove={() => (active = i)}
				class="flex items-center justify-between gap-2 rounded-theme border-l-2 px-3 py-2 {isLinked
					? 'cursor-default'
					: 'cursor-pointer'} {i === active ? 'border-accent bg-surface-2' : 'border-transparent'}"
			>
				<span class="truncate text-sm {isLinked ? 'text-muted' : 'text-ink'}" title={shownName(p)}
					>{shownName(p)}{!isLinked && busyKey === personKey(p) ? '…' : ''}</span
				>
				<span class="shrink-0 text-xs text-muted">{isLinked ? 'Linked' : videoCount(p.video_count ?? 0)}</span>
			</li>
		{/each}
	</ul>

	{#if commitError}
		<p class="mt-2 text-sm text-warn" aria-live="polite">{commitError}</p>
	{/if}
</PickerShell>
