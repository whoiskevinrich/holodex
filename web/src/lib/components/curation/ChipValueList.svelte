<script lang="ts">
	// Renders a `chips`-display field's values (F39, ADR-056) as a read-only pill list.
	// The static, control-free cousin of CurationFieldRow's chips: used by auto-registered
	// non-canonical fields, which are display-only (no ✕/＋, no per-value provenance —
	// the row carries one ProvenanceBadge). Tokens only; `rounded-full` is the intentional
	// pill shape, not a hardcoded radius.
	// F101: a value `href` gives an address for is a link, the whole pill of it.
	import { valueLinkName, valueLinkTitle } from '#lib/valueLinks.ts';

	let {
		values,
		label = '',
		href
	}: {
		values: string[];
		/** The attribute's name, for the links' tooltips and accessible names. */
		label?: string;
		href?: (value: string) => string | undefined;
	} = $props();

	const pill = 'inline-flex items-center rounded-full border border-rule px-2.5 py-0.5 text-sm text-ink';
</script>

<span class="inline-flex flex-wrap gap-1.5 align-middle">
	{#each values as value, i (i)}
		{@const to = href?.(value)}
		{#if to}
			<a
				href={to}
				title={valueLinkTitle(value, label)}
				aria-label={valueLinkName(value, label)}
				class="{pill} underline decoration-muted underline-offset-2 hover:text-accent hover:decoration-accent focus-visible:text-accent focus-visible:decoration-accent focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-accent"
				>{value}</a
			>
		{:else}
			<span class={pill}>{value}</span>
		{/if}
	{/each}
</span>
