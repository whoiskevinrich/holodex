<script lang="ts">
	// "Not on this video" on the media page, owner only (F102, HOLODEX-685,
	// docs/design/always-suggested-tags-handoff.md): the actors' Always tags that the owner took off
	// this video, one line each, with Put back. Nothing taken off: nothing drawn.
	import { tick } from 'svelte';
	import type { ActorTag, Tag } from '#lib/types.ts';
	import { focusInPlace } from '#lib/focusInPlace.ts';
	import { actorNames } from '#lib/tagSource.ts';
	import TagLinkChip from './TagLinkChip.svelte';

	let {
		tags,
		busy = false,
		onputback,
		onlast
	}: {
		tags: ActorTag[];
		busy?: boolean;
		// Resolves once `tags` is up to date, also when the change failed.
		onputback: (tag: ActorTag) => Promise<unknown>;
		// Takes the focus when no line follows the one that went.
		onlast: () => void;
	} = $props();

	const headingId = $props.id();
	let list = $state<HTMLElement | null>(null);

	// Only the file-minus glyph is drawn here: a tag that isn't on the file has nothing to say.
	const chip = (t: ActorTag) =>
		({ id: t.id, name: t.name, ...(t.on_file ? { written: false, on_file: true } : {}) }) as Tag;

	async function putBack(e: MouseEvent, tag: ActorTag) {
		const button = e.currentTarget as HTMLElement;
		const at = tags.findIndex((t) => t.id === tag.id);
		await onputback(tag);
		await tick();
		focusInPlace(list, '[data-put-back]', at, onlast, button);
	}
</script>

{#if tags.length}
	<div class="space-y-1">
		<h3 id={headingId} class="text-xs text-muted">Not on this video</h3>
		<ul bind:this={list} role="list" aria-labelledby={headingId} class="space-y-1.5">
			{#each tags as t (t.id)}
				<!-- The invisible copy keeps the button's place on the first line, so text that doesn't fit
				     there goes under the chip at full width, and the button still follows it in the DOM. -->
				<li class="relative flow-root">
					<span class="invisible float-right py-1 pl-2 text-sm" aria-hidden="true">Put back</span>
					<span class="mr-1 inline-flex max-w-full align-middle"><TagLinkChip tag={chip(t)} marked /></span>
					<span class="inline-block max-w-full align-middle text-xs text-muted wrap-anywhere"
						>{actorNames(t.people)}{#if t.on_file}{' · Comes off the file on the next writeback'}{/if}</span
					>
					<button
						type="button"
						data-put-back
						disabled={busy}
						onclick={(e) => putBack(e, t)}
						aria-label={`Put ${t.name} back on this video`}
						class="btn-quiet absolute right-0 top-px py-1 text-sm">Put back</button
					>
				</li>
			{/each}
		</ul>
	</div>
{/if}
