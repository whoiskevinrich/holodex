<script lang="ts">
	// Reusable tag display (HOLODEX-292, design handoff tag-link-chip-handoff.md):
	// linked name + optional remove control, one chip per tag.
	// Owner vs. read-only is decided by whether the caller passes `onremove` — no
	// separate isOwner boolean to keep in sync with it, since both known call sites
	// (Media, Film) only ever need those two states.
	//
	// The owner chip leads with an on-file glyph (HOLODEX-401, tag-set-writeback-handoff.md §2):
	// whether the tag is written to the file and whether the file has it now. No glyph while
	// the file's tags are unknown (`on_file` absent) or off the media page (`written` absent).
	//
	// On the media page its hover card, and its hidden text on every device, say where the tag
	// came from and that status (F98, person-tag-writeback-handoff.md). `marked` is the owner
	// chip without a remove button, for a tag the video doesn't have.
	// On a person, only a tag that a mapping gave has a card (F100).
	//
	// F102 (always-suggested-tags-handoff.md): a person mark leads a tag that the video has from
	// its actors, and on a person `onmove` adds the ⋯ menu that moves the tag between the groups.
	import type { Tag } from '#lib/types.ts';
	import { PERSON_SOURCE, tagFileStatus, tagSourceLines } from '#lib/tagSource.ts';
	import PageActions from '../sort/PageActions.svelte';
	import EntityHoverChip from './EntityHoverChip.svelte';
	import TagFileGlyph from './TagFileGlyph.svelte';
	import TagSourceCard from './TagSourceCard.svelte';

	let {
		tag,
		busy = false,
		marked = false,
		onremove,
		onmove
	}: {
		tag: Tag;
		busy?: boolean;
		marked?: boolean;
		onremove?: (tagId: number) => void;
		onmove?: (tag: Tag) => void;
	} = $props();

	const sources = $derived(tagSourceLines(tag));
	const status = $derived(tagFileStatus(tag));
	// With no source there is no card either, and the text beside the chip says it all.
	const hiddenText = $derived(sources.length ? [...sources, ...(status ? [status] : [])].join(', ') : '');
	const leaving = $derived(marked && !tag.written);
	const fromActor = $derived(!marked && tag.source === PERSON_SOURCE);
	const face = 'inline-flex items-center gap-1 py-1 pl-2.5';
</script>

{#snippet label()}
	{#if fromActor}
		<svg
			class="h-3.5 w-3.5 shrink-0 text-accent"
			viewBox="0 0 16 16"
			fill="none"
			stroke="currentColor"
			stroke-width="1.6"
			stroke-linecap="round"
			stroke-linejoin="round"
			aria-hidden="true"
			data-from-actor
		>
			<circle cx="8" cy="5" r="3" />
			<path d="M2.5 14.5c.5-3.5 2.6-5 5.5-5s5 1.5 5.5 5" />
		</svg>
	{/if}
	<TagFileGlyph written={tag.written} on_file={tag.on_file} />
	<span class="wrap-anywhere">{tag.name}{#if hiddenText}<span class="sr-only">, {hiddenText}</span>{/if}</span>
{/snippet}

{#snippet link()}
	{#if tag.id}
		<a
			href={`/tags/${tag.id}`}
			data-chip-trigger
			class="{face} {marked ? 'pr-2.5' : ''} hover:text-accent focus-visible:text-accent"
		>
			{@render label()}
		</a>
	{:else}
		<!-- The tag was deleted while a file still holds its name. -->
		<span data-chip-trigger class="{face} {marked ? 'pr-2.5' : ''}">{@render label()}</span>
	{/if}
{/snippet}

{#if onremove || marked}
	<!-- The chip's vertical and leading padding sit on the link, not the wrapper, so the
	     link fills the chip's height and clears the 24px target (HOLODEX-357). The glyph
	     rides inside it for the same reason: a two-letter tag is narrower than 24px alone. -->
	<span
		class="curation-chip group relative inline-flex items-center gap-1 rounded-full border border-rule text-sm {marked
			? ''
			: 'bg-surface-2 pr-2.5'} {leaving ? 'text-muted' : 'text-ink'}"
	>
		{#if sources.length}
			<EntityHoverChip
				key={`tag:${tag.id}`}
				load={() => ({ promise: Promise.resolve(true), release: () => {} })}
				wrapClass="relative inline-flex"
				trigger="[data-chip-trigger]"
				describe={false}
				children={link}
			>
				{#snippet card(_: boolean | null, cardId: string)}
					<TagSourceCard {sources} {status} {cardId} />
				{/snippet}
			</EntityHoverChip>
		{:else}
			{@render link()}
		{/if}
		{#if onremove}
			<span class="curation-actions ml-0.5 inline-flex items-center {onmove ? '-mr-1.5' : ''}">
				{#if onmove}
					<PageActions
						items={[
							{
								label: tag.always ? 'Move to Suggested' : 'Move to Always',
								hint: tag.always
									? 'Offered on each video. You choose where it goes'
									: 'Counts on every video they act in',
								onselect: () => onmove(tag)
							}
						]}
						label={`Move tag ${tag.name}`}
						align="left"
						disabled={busy}
						triggerClass="h-6 w-6 rounded text-muted hover:text-accent focus-visible:text-accent aria-expanded:text-accent"
					/>
				{/if}
				<!-- `after:` widens the target to 24px without moving anything. -->
				<button
					type="button"
					data-remove
					onclick={() => onremove?.(tag.id)}
					disabled={busy}
					aria-label={fromActor ? `Take ${tag.name} off this video only` : `Remove tag ${tag.name}`}
					title={tag.source === 'file'
						? 'Removing a file-sourced tag may reappear on the next rescan'
						: undefined}
					class="rounded text-muted hover:text-accent focus-visible:text-accent {onmove
						? 'h-6 w-6'
						: 'relative p-0.5 -m-0.5 after:absolute after:-inset-x-1.5 after:inset-y-0'}"
				>
					×
				</button>
			</span>
		{/if}
	</span>
{:else}
	<a
		href={`/tags/${tag.id}`}
		class="wrap-anywhere rounded-full border border-rule bg-surface-2 px-2.5 py-1 text-sm text-ink hover:text-accent focus-visible:text-accent"
	>
		{tag.name}
	</a>
{/if}
