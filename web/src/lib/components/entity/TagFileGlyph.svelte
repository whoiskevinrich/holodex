<script lang="ts">
	// Whether a tag is written to the video's file (`written`) and is on it now (`on_file`)
	// (HOLODEX-401, tag-set-writeback-handoff.md §2). Draws nothing while either is unknown.
	// Hidden from screen readers: the chip that mounts it says the same in words.
	let { written, on_file }: { written?: boolean; on_file?: boolean } = $props();

	const glyph = $derived.by(() => {
		if (on_file === undefined || written === undefined) return null;
		if (written && on_file) return { mark: 'M5.5 10l2 2 3-4', tone: 'text-muted' };
		if (written) return { mark: 'M8 7.5v5M5.5 10h5', tone: 'text-accent' };
		if (on_file) return { mark: 'M5.5 10h5', tone: 'text-warn' };
		return { mark: 'M1 1l14 14', tone: 'text-muted' };
	});
</script>

{#if glyph}
	<svg
		class="h-3.5 w-3.5 shrink-0 {glyph.tone}"
		viewBox="0 0 16 16"
		fill="none"
		stroke="currentColor"
		stroke-width="1.6"
		stroke-linecap="round"
		stroke-linejoin="round"
		aria-hidden="true"
	>
		<path d="M9 1H3.5A1.5 1.5 0 0 0 2 2.5v11A1.5 1.5 0 0 0 3.5 15h9a1.5 1.5 0 0 0 1.5-1.5V6z" />
		<path d={glyph.mark} />
	</svg>
{/if}
