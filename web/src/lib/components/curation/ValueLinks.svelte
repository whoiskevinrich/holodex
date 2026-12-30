<script lang="ts">
	// A row's values separated by commas (F101): each is a link when `href` gives it an address,
	// and plain text when it doesn't. The one rendering for the owner and visitors. The link's
	// padding widens what a finger can hit without making the line taller.
	import { valueLinkName, valueLinkTitle } from '#lib/valueLinks.ts';

	let {
		values,
		label,
		href
	}: {
		values: string[];
		/** The attribute's name, for the tooltip and the link's accessible name. */
		label: string;
		href?: (value: string) => string | undefined;
	} = $props();
</script>

{#each values as value, i (i)}
	{@const to = href?.(value)}
	{#if i > 0}{', '}{/if}{#if to}<a
			href={to}
			title={valueLinkTitle(value, label)}
			aria-label={valueLinkName(value, label)}
			class="rounded-theme py-1.5 text-ink underline decoration-muted underline-offset-2 hover:text-accent hover:decoration-accent focus-visible:text-accent focus-visible:decoration-accent focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-accent"
			>{value}</a
		>{:else}{value}{/if}
{/each}
