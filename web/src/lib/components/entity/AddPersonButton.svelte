<script lang="ts">
	// What opens a people picker from a PeopleGrid: the dashed ghost tile beside real poster
	// tiles, or the text CTA when the grid is empty (a lone dashed box read as less fluid than
	// text, HOLODEX-289). Shared by PersonPicker and the person page's similar people (F99).
	let {
		hasPeople,
		cta = '+ Add person',
		onclick,
		button = $bindable(null)
	}: {
		hasPeople: boolean;
		// The empty grid's text; the tile always reads "Add person".
		cta?: string;
		onclick: () => void;
		// For a caller that returns focus here after the tile and the CTA swap.
		button?: HTMLButtonElement | null;
	} = $props();
</script>

{#if hasPeople}
	<button
		bind:this={button}
		type="button"
		aria-haspopup="dialog"
		{onclick}
		class="flex aspect-[2/3] w-full flex-col items-center justify-center gap-1 rounded-theme border border-dashed border-rule text-muted hover:border-accent hover:text-accent"
	>
		<svg class="h-5 w-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true">
			<path stroke-linecap="round" stroke-linejoin="round" d="M12 5v14M5 12h14" />
		</svg>
		<span class="text-xs">Add person</span>
	</button>
{:else}
	<button bind:this={button} type="button" aria-haspopup="dialog" {onclick} class="btn-quiet px-3 py-1.5 text-sm">
		{cta}
	</button>
{/if}
