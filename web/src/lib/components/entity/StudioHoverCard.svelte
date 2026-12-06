<script lang="ts">
	// The studio hover card (F94, HOLODEX-653, docs/design/studio-hover-card-handoff.md):
	// mounted only by StudioLinkChip, which owns open/close and placement. The person
	// card's frame (layout A, "person parity") with the headshot slot holding the
	// studio's logo box. Header block (logo + name + meta + aliases) is the studio link;
	// the link row is Videos · Films · provider badges. Absent facts leave no trace (no
	// "—"), and `card` null is the loading state: name line + empty logo footprint.
	import type { StudioCard } from '#lib/types.ts';
	import { videoCount, sortExternalLinks } from '#lib/format.ts';
	import ProviderLinkBadge from '#lib/components/enrichment/ProviderLinkBadge.svelte';
	import StudioLogoBox from './StudioLogoBox.svelte';
	import { cardStudio } from './studioCard';

	let {
		id,
		name,
		card,
		cardId
	}: {
		id: number;
		/** The chip's own name — drawn while `card` is still loading. */
		name: string;
		card: StudioCard | null;
		cardId: string;
	} = $props();

	const shownName = $derived(card?.display_name ?? card?.name ?? name);
	const meta = $derived.by(() => {
		if (!card) return [];
		const parts = [videoCount(card.video_count)];
		if (card.film_count > 0) parts.push(`${card.film_count} film${card.film_count === 1 ? '' : 's'}`);
		return parts;
	});
	const aliases = $derived(card?.aliases?.slice(0, 3) ?? []);
	const links = $derived(sortExternalLinks(card?.external_links ?? []));
</script>

<!-- The typography resets matter: a trigger can sit inside styled text, and the card must
     not inherit its case, tracking or weight. -->
<div
	id={cardId}
	role="group"
	aria-label={shownName}
	class="studio-hover-card w-72 max-w-[calc(100vw-2rem)] rounded-theme border border-rule bg-surface p-3 text-left text-sm font-normal normal-case tracking-normal text-ink shadow-lg"
>
	<div class="flex items-start gap-3">
		<!-- Named group: the Studios list row hosting this card is itself a hover target. -->
		<a href={`/studios/${id}`} class="group/card flex min-w-0 flex-1 gap-3" title={shownName}>
			{#if card}
				<StudioLogoBox studio={cardStudio(card)} size="card" decorative />
			{:else}
				<!-- Loading: hold the md footprint; mounting the box before the payload would
				     request an image without knowing which role wins. -->
				<span class="h-12 w-12 shrink-0" aria-hidden="true"></span>
			{/if}
			<span class="min-w-0 flex-1">
				<span class="skin-title block truncate font-display text-sm font-semibold group-hover/card:text-accent">
					{shownName}
				</span>
				{#if meta.length}
					<span class="block text-xs text-muted">{meta.join(' · ')}</span>
				{/if}
				{#if aliases.length}
					<span class="block truncate text-xs italic text-muted">also known as {aliases.join(', ')}</span>
				{/if}
			</span>
		</a>
	</div>
	{#if card}
		<div class="mt-2 flex flex-wrap items-center gap-x-3 gap-y-1 border-t border-rule pt-2 text-xs">
			<a href={`/studios/${id}#videos`} class="text-accent hover:text-ink">Videos</a>
			{#if card.film_count > 0}
				<a href={`/studios/${id}#films`} class="text-accent hover:text-ink">Films</a>
			{/if}
			{#each links as link (link.provider)}
				<ProviderLinkBadge {link} entityName={shownName} />
			{/each}
		</div>
	{/if}
</div>
