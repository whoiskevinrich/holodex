<script lang="ts">
	import type { Video } from '#lib/types.ts';
	import { activity } from '#lib/activity.svelte.ts';
	import { api } from '#lib/api.ts';
	import { formatDuration, resolutionBucket } from '#lib/format.ts';
	import { sceneBadgeLabel } from '#lib/components/film/sceneNumber.ts';
	import { partBadgeLabel } from '#lib/components/video/partBadge.ts';
	import DecisionsMark from '#lib/components/curation/DecisionsMark.svelte';
	import { decisionsLabel } from '#lib/components/curation/decisionsMark.ts';
	import { ThumbnailLoad } from './thumbnailLoad.svelte.ts';
	import { CardMontage } from './montagePlayback.svelte.ts';

	let {
		video,
		sceneNumber,
		onEditScene
	}: { video: Video; sceneNumber?: number | null; onEditScene?: (video: Video) => void } = $props();

	const bucket = $derived(resolutionBucket(video.width));
	// The API sends the fact to the owner only; Owner view off hides it too, as a visitor sees.
	const watched = $derived(video.watched && activity.effectiveOwner);
	// F91's decisions-left chip: sent to the owner only, and hidden while Owner view is off.
	const decisions = $derived(activity.effectiveOwner ? video.decisions : undefined);

	// Thumbnails are generated in the background (ADR-009): the card attempts the image
	// at once and retries with backoff while it's still generating (thumbnailLoad.svelte.ts).
	// Prefer the server-provided URL — it carries a ?v={mtime} cache-bust token so a
	// writeback that rewrites the cover art isn't masked by a stale browser cache.
	const thumb = new ThumbnailLoad(() => video.thumbnail_url || api.thumbnailURL(video.id));

	// Hover montage (F83, docs/design/moving-thumbnails-handoff.md): armed only once the
	// still has loaded and only when the video has one. The <video> mounts on demand, so a
	// card nobody hovers never requests a montage.
	const montage = new CardMontage(() => (thumb.loaded ? video.montage_url : undefined));
	let montageEl = $state<HTMLVideoElement>();
	let frameEl = $state<HTMLDivElement>();

	$effect(() => {
		if (!montageEl) return;
		if (montage.play) montageEl.play().catch(() => {});
		else montageEl.pause();
	});

	// A playing card scrolled out of view lets go.
	$effect(() => {
		if (!montage.src || !frameEl || typeof IntersectionObserver === 'undefined') return;
		const io = new IntersectionObserver(([e]) => {
			if (!e.isIntersecting) montage.release();
		});
		io.observe(frameEl);
		return () => io.disconnect();
	});

	function onFocusIn(e: FocusEvent) {
		if ((e.target as HTMLElement).matches?.(':focus-visible')) montage.focus();
	}

	// Escape stops a playing montage and claims the key (preventDefault), so the browse
	// page's window-level Escape doesn't also clear the filters. A card that isn't playing
	// leaves Escape to the page.
	function onKeydown(e: KeyboardEvent) {
		if (e.key === 'Escape' && montage.play) {
			e.preventDefault();
			montage.release();
		}
	}
</script>

<!-- The pointer handlers only preview (the montage is decorative); keyboard users get the
     same preview from the link's focus, so the wrapper needs no role. -->
<!-- svelte-ignore a11y_no_static_element_interactions -->
<div
	class="group relative block"
	onpointerenter={(e) => montage.pointerenter(e.pointerType)}
	onpointerleave={montage.release}
>
	<a href={`/media/${video.id}`} class="block" onfocusin={onFocusIn} onfocusout={montage.release} onkeydown={onKeydown}>
		<!-- Cover image with background-generation fallback (ADR-009). `.video-frame`
		     carries the flourishes (letterbox bars) from
		     app.css; the <img> sits beneath them (their z-index is 1). -->
		<div
			bind:this={frameEl}
			class="video-frame flex items-center justify-center transition group-hover:border-accent {!thumb.loaded &&
			!thumb.gaveUp
				? 'thumb-shimmer'
				: ''}"
		>
			{#if !thumb.gaveUp}
				<img
					src={thumb.src}
					alt=""
					class="absolute inset-0 h-full w-full object-cover transition-opacity duration-300 {thumb.loaded
						? 'opacity-100'
						: 'opacity-0'}"
					onload={thumb.onload}
					onerror={thumb.onerror}
				/>
			{/if}
			{#if montage.src}
				<!-- The montage sits where the still sits, under the letterbox bars and badges,
				     and fades in only on its first real frame (handoff state c). Silent, so
				     muted is honest; devSilence.ts still pins dev volume to 0. -->
				<video
					bind:this={montageEl}
					src={montage.src}
					muted
					playsinline
					loop
					preload="auto"
					disablepictureinpicture
					aria-hidden="true"
					tabindex="-1"
					class="pointer-events-none absolute inset-0 h-full w-full object-cover transition-opacity duration-150 {montage.visible
						? 'opacity-100'
						: 'opacity-0'}"
					onplaying={montage.onplaying}
					onerror={montage.onerror}
				></video>
			{/if}
			{#if !thumb.loaded}
				<svg class="h-10 w-10 text-rule" fill="currentColor" viewBox="0 0 24 24" aria-hidden="true">
					<path d="M8 5v14l11-7z" />
				</svg>
			{/if}
			{#if thumb.loaded}
				<!-- "Click to watch" affordance: a play glyph fades in over the cover on hover,
				     and fades back out while a montage plays (F83 handoff state c). -->
				<div
					class="pointer-events-none absolute inset-0 z-[1] flex items-center justify-center bg-black/25 opacity-0 transition-opacity duration-200 {montage.visible
						? ''
						: 'group-hover:opacity-100'}"
				>
					<svg class="h-11 w-11 text-ink drop-shadow-lg" fill="currentColor" viewBox="0 0 24 24" aria-hidden="true">
						<path d="M8 5v14l11-7z" />
					</svg>
				</div>
			{/if}
			<span
				class="absolute bottom-1.5 right-1.5 z-[2] rounded-theme bg-black/70 px-1.5 py-0.5 text-xs tabular-nums text-ink"
			>
				{formatDuration(video.duration_sec)}
			</span>
			{#if video.width > 0}
				<span
					class="absolute left-1.5 top-1.5 z-[2] rounded-theme bg-accent px-1.5 py-0.5 text-[10px] font-semibold text-accent-ink shadow-xs ring-1 ring-black/20"
				>
					{bucket}
				</span>
			{/if}
			{#if watched}
				<!-- The owner's watched mark (F89 P0-9). -->
				<span class="pointer-events-none absolute inset-x-0 bottom-0 z-[2] h-[3px] bg-accent" aria-hidden="true"></span>
			{/if}
		</div>

		<!-- The title box is always two lines (h-10), so every card is one height: the
		     whole-list scroll's row-height contract (F80 EL15, HOLODEX-604). -->
		<div class="p-3">
			<h3 class="skin-title line-clamp-2 h-10 text-sm font-medium text-ink" title={video.title}>
				{video.title}
			</h3>
			{#if watched}<span class="sr-only">, watched</span>{/if}
			{#if decisions}<span class="sr-only">, {decisionsLabel(decisions)}</span>{/if}
		</div>
	</a>
	{#if decisions || video.part}
		<!-- Bottom-left row: the owner's decisions-left chip (F91), then the part badge
		     (HOLODEX-389), both in the duration badge's neutral treatment. A sibling of the <a>,
		     an overlay mirroring .video-frame's box (app.css); nothing in it takes pointer
		     events, so a click falls through to the link (the media page row is still the
		     part's only edit mount, RD8). With no chip, the part badge sits where it always has. -->
		<div class="video-frame-overlay pointer-events-none absolute inset-x-0 top-0 z-[2]">
			<span class="absolute bottom-1.5 left-1.5 flex items-center gap-1">
				{#if decisions}<DecisionsMark {decisions} variant="card" />{/if}
				{#if video.part}
					<span class="part-badge rounded-theme bg-black/70 px-1.5 py-0.5 text-xs text-ink">
						{partBadgeLabel(video.part)}
					</span>
				{/if}
			</span>
		</div>
	{/if}
	{#if sceneNumber !== undefined}
		<!-- Film scenes list (F56, design handoff §2c): numbered scenes get their number;
		     unnumbered scenes get a muted em-dash rather than no badge, so the position in
		     the (unnumbered-last) sort reads as intentional. A sibling of the anchor, not
		     nested inside it, so the owner-only edit affordance (HOLODEX-326) renders as a
		     real <button> (via svelte:element) without nesting interactive elements. When
		     there's no onEditScene (visitor, or a non-owner viewing the scenes grid), the
		     badge stays a plain, non-interactive label -- `pointer-events-none` lets a click
		     on it fall through to the <a> beneath, preserving the pre-HOLODEX-326 behavior
		     where the badge was part of the anchor and clicking it navigated like the rest
		     of the card. -->
		<svelte:element
			this={onEditScene ? 'button' : 'span'}
			type={onEditScene ? 'button' : undefined}
			role={onEditScene ? 'button' : undefined}
			onclick={onEditScene ? () => onEditScene(video) : undefined}
			aria-label={onEditScene ? `Edit scene number for ${video.title}` : undefined}
			class="absolute right-1.5 top-1.5 z-[2] rounded-theme px-1.5 py-0.5 text-[10px] font-semibold shadow-xs ring-1 ring-black/20 {onEditScene
				? 'hover:ring-accent focus-visible:ring-accent'
				: 'pointer-events-none'} {sceneNumber === null ? 'bg-bg text-muted' : 'bg-accent text-accent-ink'}"
		>
			{sceneBadgeLabel(sceneNumber)}
		</svelte:element>
	{/if}
</div>
