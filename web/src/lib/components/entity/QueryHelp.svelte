<script lang="ts">
	// The search help (F87 P0-12, query-language-handoff.md "the search help"): every field
	// the reader may name, in three groups, built from GET /query/fields alone so it can't
	// drift from what the server accepts; then the operators, the star and three examples.
	// One rendering for both mounts, the query panel and the recent-searches dropdown.
	import { coverageText, helpGroups } from '#lib/query.ts';
	import { queryFieldList } from '#lib/queryAssist.svelte.ts';

	let { id, isOwner }: { id: string; isOwner: boolean } = $props();

	$effect(() => {
		void queryFieldList.load(isOwner);
	});
	// The server already leaves owner-only fields out of a visitor's list; the owner previewing
	// the visitor view gets the owner's list, so drop them here too.
	const groups = $derived(
		queryFieldList.list ? helpGroups(isOwner ? queryFieldList.list : queryFieldList.list.filter((f) => !f.owner_only)) : null
	);
	const header = 'px-3 pt-2 pb-1 text-xs font-medium uppercase tracking-wide text-muted';
</script>

{#snippet names(g: { open: string[]; ownerOnly: string[] })}
	<ul class="flex flex-wrap gap-x-[2ch] gap-y-0.5 px-3 pb-1.5 font-mono text-[13px]">
		{#each g.open as f (f)}<li class="text-ink">{f}:</li>{/each}
		{#each g.ownerOnly as f (f)}<li class="text-muted">{f}:</li>{/each}
	</ul>
{/snippet}

<div {id} class="border-t border-rule" data-query-help>
	{#if groups}
		<div class="flex items-baseline justify-between gap-3">
			<h3 class={header}>Video fields</h3>
			{#if groups.video.ownerOnly.length}<span class="shrink-0 px-3 text-xs text-muted">muted: owner only</span>{/if}
		</div>
		{@render names(groups.video)}
		{#if groups.person.length}
			<h3 class={header}>Inside person:( … ) · one person</h3>
			<ul class="pb-1">
				{#each groups.person as f (f.field)}
					<li class="flex items-baseline justify-between gap-3 px-3 py-1.5">
						<span class="min-w-0 break-all font-mono text-[13px] {f.owner_only ? 'text-muted' : 'text-ink'}">{f.field}:</span>
						{#if coverageText(f)}<span class="shrink-0 text-xs text-muted">{coverageText(f)}</span>{/if}
					</li>
				{/each}
			</ul>
		{/if}
		{#if groups.library.open.length || groups.library.ownerOnly.length}
			<h3 class={header}>Your library's fields</h3>
			{@render names(groups.library)}
		{/if}
	{:else if queryFieldList.failed}
		<p class="px-3 py-2 text-xs text-muted">The field list didn't load. Close the help and open it again to retry.</p>
	{:else}
		<p class="px-3 py-2 text-xs text-muted" aria-live="polite">Loading fields…</p>
	{/if}
	<div class="border-t border-rule px-3 py-2 text-xs text-muted">
		<p>
			Next to each other = all must match · <span class="font-mono">OR</span> · <span class="font-mono">-</span> or
			<span class="font-mono">NOT</span> excludes · ( ) groups · quote names with spaces
		</p>
		<p class="mt-0.5">
			<span class="font-mono">*</span> stands for any text: <span class="font-mono">star*</span> starts with,
			<span class="font-mono">*wars</span> ends with
		</p>
		<ul class="mt-1 space-y-0.5 font-mono text-[13px] text-ink">
			<li>person:(age:&gt;30 age:&lt;40) -tag:comedy</li>
			<li>tag:comedy duration:&lt;2m</li>
			<li>title:"star wars"* -tag:sci*</li>
		</ul>
	</div>
</div>
