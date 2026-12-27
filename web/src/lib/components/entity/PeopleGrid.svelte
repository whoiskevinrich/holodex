<script lang="ts">
	// Reusable People grid section, extracted from the Media detail page's People
	// section so the Film detail page's Cast section (a read-only, derived union of
	// its scenes' people) can share the same tile shape instead of hand-rolling its
	// own copy. Owner editing (per-tile remove badge + PersonPicker add tile) only
	// renders when the caller passes attach/detach, or its own `add` control (F99) — Cast has neither, since it
	// isn't an editable relationship (the underlying people come from the film's
	// attached videos, not a direct link).
	//
	// Poster tiles are a FIXED w-20, not a responsive grid (HOLODEX-328): the media
	// detail page sets this section beside the Films chips, and a responsive grid
	// column can't stay the same width as Films' fixed tile across breakpoints. The
	// two poster rows must line up, so both are flex-wrap rows of the same tile. The
	// film page's Cast section rides the same change — accepted deliberately, since
	// two surfaces drawing people posters at two different sizes is the inconsistency
	// one layer up. If a caller ever needs a different size, add a `tileWidth` prop
	// rather than forking the component.
	//
	// An EMPTY editable grid renders the bare "+ Add person" CTA with NO section and
	// NO heading (HOLODEX-328): a heading over nothing reads as a section that failed
	// to load, and the media detail page positions that CTA itself.
	import { tick, type Snippet } from 'svelte';
	import { personKey } from '#lib/format.ts';
	import type { Person, ResolvedPerson, VideoCollisionRef } from '#lib/types.ts';
	import PersonPoster from '#lib/components/person/PersonPoster.svelte';
	import PersonPicker from './PersonPicker.svelte';
	import PosterTile from './PosterTile.svelte';

	let {
		title,
		people,
		isOwner = false,
		attach,
		detach,
		busyKey = $bindable(null),
		onRemove,
		removeError = '',
		limit,
		add,
		oneRow
	}: {
		title: string;
		people: Person[];
		isOwner?: boolean;
		attach?: (name: string, role: 'actor' | 'director') => Promise<{ ok: true } | { conflict: VideoCollisionRef }>;
		detach?: (name: string, role: 'actor' | 'director') => Promise<{ ok: true } | { conflict: VideoCollisionRef }>;
		// Shared with the caller's own grid-remove control — both mutate the same
		// underlying link, so they must share one busy gate (HOLODEX-272).
		busyKey?: string | null;
		onRemove?: (p: Person) => void | Promise<void>;
		removeError?: string;
		// People shown before "Show all N" (F97 D3, the tag page). Absent: all of them.
		limit?: number;
		// The caller's own add control, for people who aren't linked by a video's role (F99): it
		// replaces attach/detach, and is told whether it sits beside tiles. onRemove resolves once
		// the list is updated, so focus can move on from the removed tile.
		add?: Snippet<[hasPeople: boolean]>;
		// Show one row, with a chevron for the rest (F99 D3). The plural noun the chevron names.
		oneRow?: string;
	} = $props();

	const listId = $props.id();
	let showAll = $state(false);
	let list = $state<HTMLUListElement | null>(null);
	const capped = $derived(limit !== undefined && !showAll && people.length > limit);

	const editable = $derived(isOwner && (!!add || (!!attach && !!detach)));

	let expanded = $state(false);
	let listWidth = $state(0);
	// Tiles in one row. Measured, because the tile and gap are rem sizes; the first child is
	// always a tile, and every one has the same width.
	let perRow = $state(Infinity);
	$effect(() => {
		if (!oneRow || !list || !listWidth) return;
		const width = list.getBoundingClientRect().width; // listWidth is rounded, and is the resize signal
		const tile = list.children[0].getBoundingClientRect().width;
		const gap = parseFloat(getComputedStyle(list).columnGap);
		perRow = Math.max(1, Math.floor((width + gap) / (tile + gap)));
	});
	const overflows = $derived(!!oneRow && people.length + (editable ? 1 : 0) > perRow);
	// The add tile keeps its place in the first row.
	const rowLimit = $derived(Math.max(1, perRow - (editable ? 1 : 0)));

	const shown = $derived(
		capped ? people.slice(0, limit) : overflows && !expanded ? people.slice(0, rowLimit) : people
	);

	// The button goes away, so focus moves to the first person it revealed.
	async function revealAll() {
		const first = shown.length;
		showAll = true;
		await tick();
		list?.children[first]?.querySelector('a')?.focus();
	}

	// Editable people always carry a role (attach/detach require one) — cast once here
	// rather than at each PersonPicker call site.
	const editablePeople = $derived(people as ResolvedPerson[]);
	// Owned here (not inside PersonPicker) so it survives the empty↔populated branch
	// swap below: the two PersonPicker mounts are different template positions, so
	// committing the first attach unmounts one instance and mounts the other — without
	// a shared bindable, the popover would reset to closed right after the first add.
	let personPickerOpen = $state(false);

	let emptyAdd = $state<HTMLElement | null>(null);
	// With the caller's own add control, focus goes to the tile that takes the removed one's
	// place, else to the add control, unless the owner has moved it elsewhere meanwhile.
	async function removeAt(p: Person, at: number) {
		await onRemove?.(p);
		if (!add) return;
		await tick();
		if (document.activeElement !== document.body) return;
		(list?.children[at]?.querySelector<HTMLElement>(':scope > button') ?? emptyAdd?.querySelector('button'))?.focus();
	}
</script>

{#snippet addControl(hasPeople: boolean)}
	{#if add}
		{@render add(hasPeople)}
	{:else}
		<PersonPicker
			people={editablePeople}
			{hasPeople}
			{isOwner}
			attach={attach!}
			detach={detach!}
			bind:busyKey
			bind:open={personPickerOpen}
		/>
	{/if}
{/snippet}

{#if people.length}
	<section class="space-y-1.5">
		<h2 class="wrap-anywhere text-xs uppercase tracking-wide text-muted">{title}</h2>
		<!-- F25: 2:3 poster cards (placeholder when a person has no poster). Composite
		     each-key (id + role) since a dual-role attachment on a video is two entries
		     sharing the same id (ADR-072); Cast's people carry no role, so it falls
		     back to id alone. -->
		<ul bind:this={list} bind:clientWidth={listWidth} id={listId} class="flex flex-wrap gap-3">
			{#each shown as p, i (personKey(p))}
				<PosterTile
					href={`/people/${p.id}`}
					name={p.display_name ?? p.name}
					personId={p.id}
					onRemove={editable ? () => void removeAt(p, i) : undefined}
					busy={busyKey === personKey(p)}
				>
					{#snippet poster()}
						<div class="rounded-theme transition group-hover:opacity-90">
							<!-- poster_version is the ?v= cache-buster: the image route is served
							     immutable, so a versionless URL would pin the first poster forever. -->
							<PersonPoster personId={p.id} name={p.display_name ?? p.name} version={p.poster_version} sizes="80px" />
						</div>
					{/snippet}
				</PosterTile>
			{/each}
			{#if editable}
				<li class="w-20 shrink-0">{@render addControl(true)}</li>
			{/if}
		</ul>
		{#if capped}
			<button type="button" onclick={revealAll} class="btn-quiet px-3 py-1.5 text-sm">Show all {people.length}</button>
		{/if}
		{#if overflows}
			<!-- ExpandableText's chevron, with its rule: none when everyone fits. -->
			<button
				type="button"
				onclick={() => (expanded = !expanded)}
				aria-expanded={expanded}
				aria-controls={listId}
				aria-label={expanded ? `Show fewer ${oneRow}` : `Show all ${oneRow}`}
				title={expanded ? 'Show less' : 'Show more'}
				class="btn-quiet flex h-7 w-7 items-center justify-center rounded-theme hover:bg-surface-2"
			>
				<svg
					class="h-4 w-4 transition-transform duration-200 motion-reduce:transition-none"
					class:rotate-180={expanded}
					viewBox="0 0 24 24"
					fill="none"
					stroke="currentColor"
					stroke-width="2"
					aria-hidden="true"
				>
					<path stroke-linecap="round" stroke-linejoin="round" d="M6 9l6 6 6-6" />
				</svg>
			</button>
		{/if}
		{#if removeError}
			<p class="text-sm text-warn" aria-live="polite">{removeError}</p>
		{/if}
	</section>
{:else if editable}
	<!-- No poster-tile box when the grid is empty (HOLODEX-289-style, matching
	     Studio/Tags' "+ Add X" text CTA) — a lone dashed square with nothing beside it
	     read as less fluid than an inline text button. No <section>/<h2> either
	     (HOLODEX-328): an empty section's heading labels nothing, and the caller places
	     this CTA in its own layout flow. removeError isn't rendered here because there
	     are no tiles to remove. -->
	{#if add}
		<div bind:this={emptyAdd}>{@render addControl(false)}</div>
	{:else}
		{@render addControl(false)}
	{/if}
{/if}
