<script lang="ts">
	// Why a tag's count leaves videos out (HOLODEX-657, unused-tag-visibility-and-delete
	// handoff §1): " · 3 missing · 2 in trash", rendered after the count by the caller
	// (`lead={false}` drops the leading separator for the Table's own Hidden column).
	// Owner only — the caller gates it; inherits the count's size and muted colour, and
	// paints "missing" in warn. Renders nothing when nothing is hidden.
	import { hiddenReason } from '#lib/format.ts';

	let {
		tag,
		lead = true
	}: { tag: { missing_count?: number; trashed_count?: number }; lead?: boolean } = $props();

	const parts = $derived(hiddenReason(tag));
</script>

{#each parts as p, i (p.text)}{lead || i > 0 ? ' · ' : ''}<span class={p.warn ? 'text-warn' : ''}>{p.text}</span>{/each}
