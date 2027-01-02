<script lang="ts">
	// The hover card body of a tag chip on a video (F98, HOLODEX-690,
	// docs/design/person-tag-writeback-handoff.md D4), or of a mapped tag on a person (F100): one
	// line per source, then, on a video, whether the file has the tag. Mounted by TagLinkChip
	// and TagSuggestions. aria-hidden, because their own hidden text already says the same.
	let { sources, status, cardId }: { sources: string[]; status?: string; cardId: string } = $props();
</script>

<!-- The typography resets matter: the trigger can sit inside styled text. -->
<div
	id={cardId}
	aria-hidden="true"
	class="w-max max-w-[min(18rem,calc(100vw-2rem))] space-y-0.5 rounded-theme border border-rule bg-surface px-3 py-2 text-left text-xs font-normal normal-case tracking-normal shadow-lg"
>
	{#each sources as line (line)}
		<p class="text-ink wrap-anywhere">{line}</p>
	{/each}
	{#if status}
		<p class="text-muted">{status}</p>
	{/if}
</div>
