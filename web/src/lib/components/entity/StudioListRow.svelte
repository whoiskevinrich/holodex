<script lang="ts">
	import type { Studio } from '#lib/types.ts';
	import StudioLinkChip from './StudioLinkChip.svelte';
	import StudioLogoBox from './StudioLogoBox.svelte';
	import { showName as showNameFor, type Wordmark } from './studioLogo';

	// One /studios index row (HOLODEX-432, docs/design/studio-list-logo-handoff.md): the
	// StudioLinkCard image box (logo → icon → monogram, bare + the owner's halo choice, aspect-following) in front
	// of the name, then the video count. Same caption rule as
	// the card: a wordmark logo already says the name, so the text is dropped and the name moves
	// to the image alt + link title — announced once either way. A component rather than inline
	// `{#each}` markup only because the wordmark decision is per-row state.
	//
	// Row shape (F65.8): a positioned wrapper carries the border, the <a> is stretched over it
	// via ::after so the whole row still navigates.
	let { studio, eager = true }: { studio: Studio; eager?: boolean } = $props();

	let wordmark = $state<Wordmark>(null);
	const showName = $derived(showNameFor(Boolean(studio.logo_url), wordmark));
</script>

<!-- F94: the hover-card chip wraps the WHOLE row, never the <a> alone: the row's own
     `relative` must stay the ::after's containing block, or the stretch shrinks to the link
     and the row stops navigating from its padding. -->
<StudioLinkChip id={studio.id} name={studio.display_name ?? studio.name} wrapClass="relative block">
	<div
		class="relative flex items-center gap-3 rounded-theme border border-rule bg-surface px-4 py-2.5 text-ink hover:border-accent has-[a:focus-visible]:border-accent group-focus-visible:border-accent"
	>
		<a
			href={`/studios/${studio.id}`}
			class="flex min-w-0 flex-1 items-center gap-3 after:absolute after:inset-0 after:content-['']"
			title={showName ? undefined : studio.name}
		>
			<StudioLogoBox {studio} {eager} bind:wordmark />
			<span class="min-w-0 flex-1 truncate">{#if showName}{studio.name}{/if}</span>
		</a>
		<span class="text-xs text-muted">{studio.video_count}</span>
	</div>
</StudioLinkChip>
