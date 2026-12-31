<script lang="ts">
	// "Suggested from <actor>" on the media page, owner only (F102, HOLODEX-685,
	// docs/design/always-suggested-tags-handoff.md): the actors' Suggested tags, one wrapping row
	// per actor, each with + to add it to the video and × to dismiss it. Eight at rest across all
	// actors, then "+N more". Nothing to suggest: nothing drawn.
	import { tick } from 'svelte';
	import type { ActorTag } from '#lib/types.ts';
	import { focusInPlace } from '#lib/focusInPlace.ts';
	import { suggestionLines, suggestionRows } from '#lib/tagSource.ts';
	import EntityHoverChip from './EntityHoverChip.svelte';
	import TagFileGlyph from './TagFileGlyph.svelte';
	import TagSourceCard from './TagSourceCard.svelte';

	let {
		tags,
		people,
		busy = false,
		onadd,
		ondismiss,
		onlast
	}: {
		tags: ActorTag[];
		// The video's people, in the order the page lists them.
		people: readonly { id: number }[];
		busy?: boolean;
		// Both resolve once `tags` is up to date, also when the change failed.
		onadd: (tag: ActorTag) => Promise<unknown>;
		ondismiss: (tag: ActorTag) => Promise<unknown>;
		// Takes the focus when no suggestion follows the one that went.
		onlast: () => void;
	} = $props();

	const LIMIT = 8;
	const uid = $props.id();
	let root = $state<HTMLElement | null>(null);
	let expanded = $state(false);

	const hidden = $derived(expanded ? 0 : Math.max(0, tags.length - LIMIT));
	const rows = $derived.by(() => {
		let room = hidden ? LIMIT : Infinity;
		return suggestionRows(tags, people).flatMap((row) => {
			const shown = row.tags.slice(0, room);
			room -= shown.length;
			return shown.length ? [{ ...row, tags: shown }] : [];
		});
	});

	async function act(e: MouseEvent, change: (tag: ActorTag) => Promise<unknown>, tag: ActorTag) {
		const button = e.currentTarget as HTMLElement;
		const at = rows.flatMap((r) => r.tags).findIndex((t) => t.id === tag.id);
		await change(tag);
		await tick();
		focusInPlace(root, '[data-add]', at, onlast, button);
	}

	// The button moves to another row with the last chip, so it is a new element there.
	async function toggle() {
		expanded = !expanded;
		await tick();
		root?.querySelector<HTMLElement>('[data-more]')?.focus();
	}
</script>

{#if rows.length}
	<div bind:this={root} class="space-y-2">
		{#each rows as row, i (row.person.id)}
			{@const headingId = `${uid}-${row.person.id}`}
			<div class="flex flex-wrap items-center gap-2">
				<h3 id={headingId} class="text-xs text-muted wrap-anywhere">Suggested from {row.person.name}</h3>
				<ul role="list" aria-labelledby={headingId} class="contents">
					{#each row.tags as t (t.id)}
						{@const lines = suggestionLines(t)}
						<li class="inline-flex max-w-full items-center rounded-full border border-rule text-sm text-ink">
							<EntityHoverChip
								key={`suggestion:${t.id}`}
								load={() => ({ promise: Promise.resolve(true), release: () => {} })}
								wrapClass="relative inline-flex min-w-0"
								trigger="[data-add]"
								describe={false}
								keyboardOnly
							>
								<button
									type="button"
									data-add
									disabled={busy}
									onclick={(e) => act(e, onadd, t)}
									aria-label={`Add ${t.name} to this video`}
									aria-describedby={`${headingId}-${t.id}`}
									class="group inline-flex min-w-0 items-center gap-1 py-1 pl-2.5 pr-2 text-left hover:text-accent focus-visible:text-accent"
								>
									<span class="text-accent" aria-hidden="true">+</span>
									<TagFileGlyph written={t.on_file ? false : undefined} on_file={t.on_file} />
									<span class="wrap-anywhere">{t.name}</span>
								</button>
								{#snippet card(_: boolean | null, cardId: string)}
									<TagSourceCard sources={[lines.source]} status={lines.status} {cardId} />
								{/snippet}
							</EntityHoverChip>
							<span id={`${headingId}-${t.id}`} hidden>{lines.source}, {lines.status}</span>
							<span class="h-3.5 w-px shrink-0 bg-rule" aria-hidden="true"></span>
							<button
								type="button"
								disabled={busy}
								onclick={(e) => act(e, ondismiss, t)}
								aria-label={`Don't suggest ${t.name} for this video`}
								class="min-h-6 min-w-6 shrink-0 self-stretch pl-1 pr-1.5 text-muted hover:text-accent focus-visible:text-accent"
							>
								×
							</button>
						</li>
					{/each}
				</ul>
				{#if i === rows.length - 1 && tags.length > LIMIT}
					<button
						type="button"
						data-more
						onclick={toggle}
						aria-expanded={expanded}
						aria-label={hidden ? `Show ${hidden} more suggested tags` : undefined}
						class="btn-quiet px-1 py-1 text-sm">{hidden ? `+${hidden} more` : 'Show less'}</button
					>
				{/if}
			</div>
		{/each}
	</div>
{/if}
