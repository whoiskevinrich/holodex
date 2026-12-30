<script lang="ts">
	// The "Map to tag" pill on a person's row (F100, docs/design/provider-value-tags-handoff.md, "The
	// row"). Once a value is mapped it shows the tag that value gets. It opens and closes
	// TagMappingEditor, and takes the focus back when the editor closes.
	import type { TagMapping, TagMappingValue } from '#lib/types.ts';

	let {
		label,
		values,
		open,
		onclick
	}: {
		label: string;
		values: TagMappingValue[];
		open: boolean;
		onclick: () => void;
	} = $props();

	let button = $state<HTMLButtonElement | null>(null);

	const mapped = $derived(
		values.flatMap((v) => {
			const mapping = v.options.find((o) => o.mapping && o.mapping.id === v.in_force)?.mapping;
			return mapping ? [{ value: v.value, mapping }] : [];
		})
	);
	// Two values can lead to one tag, which then shows by name.
	const tagCount = $derived(new Set(mapped.map((m) => m.mapping.tag.id)).size);
	const only = $derived<TagMapping | undefined>(tagCount === 1 ? mapped[0].mapping : undefined);

	const name = $derived.by(() => {
		if (!tagCount) return `Map ${label} to a tag`;
		if (!only) return `${label} is mapped to ${tagCount} tags. Change mappings`;
		return `${label} ${mapped.map((m) => m.value).join(', ')} is mapped to ${only.tag.name}${only.blocked ? ', blocked' : ''}. Change mapping`;
	});
	const tone = $derived(
		open ? 'border-accent text-accent' : only?.blocked ? 'border-rule text-warn' : tagCount ? 'border-rule text-ink' : 'border-rule text-muted'
	);

	// The closing editor drops the focus; an owner who moved on keeps theirs.
	let wasOpen = false;
	$effect(() => {
		if (wasOpen && !open && (!document.activeElement || document.activeElement === document.body)) button?.focus();
		wasOpen = open;
	});
</script>

<button
	bind:this={button}
	type="button"
	{onclick}
	aria-expanded={open}
	aria-label={name}
	class="inline-flex min-h-6 items-center gap-1 rounded-full border px-2 py-0.5 text-left text-xs hover:border-accent hover:text-accent focus-visible:text-accent {tone}"
>
	<svg class="h-3 w-3 shrink-0" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"><path stroke-linejoin="round" d="M3 11V4a1 1 0 011-1h7l10 10-8 8z"/><path stroke-linecap="round" stroke-width="3" d="M7.5 7.5h.01"/></svg>
	<span class="wrap-anywhere">{#if only}{only.tag.name}{only.blocked ? ' blocked' : ''}{:else if tagCount}{tagCount} tags{:else}Map to tag{/if}</span>
</button>
