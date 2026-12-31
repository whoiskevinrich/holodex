<script lang="ts">
	// "Saved to the file from actors" on the media page, owner only (F98, HOLODEX-690,
	// docs/design/person-tag-writeback-handoff.md): the tags on, going onto or coming off this
	// video's file only because of an actor, and shown nowhere else on the page (F102 D5). Read-only,
	// one line per tag so each names its actors; five at rest, then "+N more" as TagEditor does.
	// Nothing to list: nothing drawn. The page draws the divider above.
	import type { PersonFileTag } from '#lib/types.ts';
	import { tagStatusRank } from '#lib/tagInput.ts';
	import { actorNames, personFileTagChip } from '#lib/tagSource.ts';
	import TagLinkChip from './TagLinkChip.svelte';

	let { tags }: { tags: PersonFileTag[] } = $props();

	const LIMIT = 5;
	const headingId = $props.id();
	let expanded = $state(false);

	const rows = $derived(
		tags
			.map((t) => ({ t, chip: personFileTagChip(t) }))
			.sort((a, b) => tagStatusRank(a.chip) - tagStatusRank(b.chip) || a.t.name.localeCompare(b.t.name))
	);
	const hidden = $derived(expanded ? 0 : Math.max(0, rows.length - LIMIT));
	const shown = $derived(hidden ? rows.slice(0, LIMIT) : rows);

	function detail(t: PersonFileTag): string {
		if (!t.saved) return 'No longer saved · removed on the next writeback';
		const names = actorNames(t.people);
		if (t.on_file === undefined) return names;
		return `${names} · ${t.on_file ? 'On the file' : 'Pending file write'}`;
	}
</script>

{#if rows.length}
	<div class="space-y-1.5">
		<h3 id={headingId} class="text-xs text-muted">Saved to the file from actors</h3>
		<ul role="list" aria-labelledby={headingId} class="space-y-1.5">
			{#each shown as { t, chip } (t.name)}
				<li class="flex flex-wrap items-center gap-x-2 gap-y-1">
					<TagLinkChip tag={chip} marked />
					<span class="text-xs text-muted wrap-anywhere">{detail(t)}</span>
				</li>
			{/each}
		</ul>
		{#if rows.length > LIMIT}
			<button
				type="button"
				onclick={() => (expanded = !expanded)}
				aria-expanded={expanded}
				aria-label={hidden ? `Show ${hidden} more tags from actors` : undefined}
				class="btn-quiet px-3 py-1.5 text-sm">{hidden ? `+${hidden} more` : 'Show less'}</button
			>
		{/if}
	</div>
{/if}
