<script lang="ts">
	// Delete-tag confirmation (HOLODEX-657, unused-tag-visibility-and-delete handoff §2).
	// Reads the tag's detail for its full link count, children and file-carried count,
	// then offers "Also deny", ticked by default exactly when a file carries the tag (a
	// rescan would re-create it otherwise). Shared by the /tags Manage menu and the tag
	// page; the caller decides what happens after (re-fetch, or navigate to /tags).
	import { onMount } from 'svelte';
	import ConfirmDialog from '#lib/components/shared/ConfirmDialog.svelte';
	import { api } from '#lib/api.ts';
	import { peopleCount, toMessage, videoCount } from '#lib/format.ts';
	import type { Tag } from '#lib/types.ts';

	let {
		id,
		name,
		ondeleted,
		oncancel
	}: { id: number; name: string; ondeleted: () => void; oncancel: () => void } = $props();

	let tag = $state<Tag | null>(null);
	let deny = $state(false);
	let busy = $state(false);
	let error = $state('');

	const links = $derived(
		tag ? (tag.video_count ?? 0) + (tag.missing_count ?? 0) + (tag.trashed_count ?? 0) : 0
	);
	const people = $derived(tag?.tagged_people_count ?? 0);
	// "8 videos and 4 people", leaving out whichever is zero (F97).
	const on = $derived([links && videoCount(links), people && peopleCount(people)].filter(Boolean).join(' and '));
	const children = $derived(tag?.children?.length ?? 0);
	const fileTagged = $derived(tag?.file_tagged_count ?? 0);
	// The tag's mappings lose it, and one that gives no other tag goes too (F100).
	const mappingLine = $derived.by(() => {
		const all = tag?.tag_mapping_count ?? 0;
		const only = tag?.tag_mapping_only_count ?? 0;
		const mappings = `${all} tag mapping${all === 1 ? '' : 's'}`;
		if (!all) return '';
		if (only === all) return `${mappings} ${all === 1 ? 'is' : 'are'} deleted too.`;
		if (!only) return `It is taken out of ${mappings}.`;
		return `It is taken out of ${mappings}, and ${only} of them ${only === 1 ? 'is deleted because it gives' : 'are deleted because they give'} no other tag.`;
	});

	onMount(async () => {
		try {
			tag = (await api.getTag(id)).tag;
			deny = (tag.file_tagged_count ?? 0) > 0;
		} catch (e) {
			error = toMessage(e);
		}
	});

	async function confirm() {
		busy = true;
		error = '';
		try {
			await api.deleteTag(id, deny);
			ondeleted();
		} catch {
			error = "Couldn't delete the tag. Try again.";
			busy = false;
		}
	}
</script>

<ConfirmDialog
	title={`Delete “${name}”?`}
	confirmLabel="Delete"
	{busy}
	{error}
	onconfirm={tag ? confirm : undefined}
	{oncancel}
>
	{#snippet body()}
		{#if !tag}
			<p class="text-muted">Checking…</p>
		{:else}
			<p>
				{on ? `It comes off ${on}, along with` : "It isn't on any videos or people. It goes with"} its
				aliases, image and settings.
				{#if children}Its {children} child tag{children === 1 ? '' : 's'} move{children === 1 ? 's' : ''} to the
					top level.{/if}
				{mappingLine}
				This can't be undone.
			</p>
			<label class="flex items-start gap-2">
				<input type="checkbox" class="mt-1" bind:checked={deny} disabled={busy} />
				<span>Also deny “{name}” so a rescan doesn't bring it back</span>
			</label>
			{#if fileTagged}
				<p class="ml-6 text-xs text-muted">
					{#if links === 1}That video has it in its file.{:else}{fileTagged} of those videos
						{fileTagged === 1 ? 'has it in its file' : 'have it in their files'}.{/if}
				</p>
			{/if}
		{/if}
	{/snippet}
</ConfirmDialog>
