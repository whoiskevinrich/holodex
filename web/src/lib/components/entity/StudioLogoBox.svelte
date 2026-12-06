<script lang="ts">
	import { monogram } from '#lib/format.ts';
	import { haloClass } from '#lib/halo.ts';
	import type { Studio } from '#lib/types.ts';
	import { imageAlt, isWordmark, type Wordmark } from './studioLogo';

	// The studio image box shared by StudioLinkCard (Film/Media detail) and the /studios list
	// rows (HOLODEX-432): `logo_url` → `icon_url` → monogram. Any image draws bare — no plate
	// (HOLODEX-411 for logos, HOLODEX-437 for icons) — wearing the owner's per-role, per-palette
	// halo instead (HOLODEX-463, ADR-109: default off; the shown role's choice), in a
	// box that follows its own aspect (fixed 48px height, width clamped to [48, 192]px, never
	// a cover-crop; see entity/CLAUDE.md "Frame follows source aspect"). The `p-1` inset is
	// transparent room for the halo inside the `overflow-hidden` box. Only the monogram keeps
	// the plate (dashed) — it is text and needs a ground.
	//
	// `wordmark` is bound OUT: the caller decides whether to render the name beside the box
	// (studioLogo.ts `showName`). It is read from the loaded image's natural size, so it stays
	// null — and the caller shows nothing beside a bare logo — until the logo has loaded.
	//
	// Knobs (F94, docs/design/studio-hover-card-handoff.md): `size` — `md` (default, 48px
	// tall, ≤ 192px wide), `card` (md with a 128px cap; the hover card only, spec RD11) or `sm`
	// (24px tall, ≤ 96px wide; search rows, the table name cell, the completeness queue).
	// `decorative` — the caller always writes the name beside the box, so `alt=""` whatever
	// the wordmark state.
	let {
		studio,
		wordmark = $bindable(null),
		eager = true,
		size = 'md',
		decorative = false
	}: {
		studio: Studio;
		wordmark?: Wordmark;
		eager?: boolean;
		size?: 'md' | 'card' | 'sm';
		decorative?: boolean;
	} = $props();

	// Literal class strings per size, so Tailwind sees every one.
	const SIZES = {
		md: { box: 'h-12 min-w-12 max-w-48', empty: 'w-12', pad: 'p-1', mono: 'text-sm' },
		card: { box: 'h-12 min-w-12 max-w-32', empty: 'w-12', pad: 'p-1', mono: 'text-sm' },
		sm: { box: 'h-6 min-w-6 max-w-24', empty: 'w-6', pad: 'p-0.5', mono: 'text-xs' }
	} as const;
	const sz = $derived(SIZES[size]);

	const image = $derived(studio.logo_url || studio.icon_url);
	const bare = $derived(Boolean(studio.logo_url));
	const halo = $derived(haloClass(studio.image_halo?.[bare ? 'logo' : 'icon']));

	let img = $state<HTMLImageElement | undefined>();

	// Only a bare logo can be a wordmark; an icon on the plate always keeps its caption.
	function decide() {
		if (!img || !bare) return;
		wordmark = isWordmark(img.naturalWidth, img.naturalHeight);
	}
	// Reset on a studio/image change, and decide immediately for an already-cached image
	// (its `load` event has already fired by the time we bind).
	$effect(() => {
		wordmark = null;
		if (bare && image && img?.complete && img.naturalWidth > 0) decide();
	});
</script>

<span
	class="flex {sz.box} shrink-0 items-center justify-center overflow-hidden rounded-theme {image
		? ''
		: `${sz.empty} border border-dashed border-rule bg-logo-plate`}"
>
	{#if image}
		<!-- `loading` before `src`: a fetch that has already started is not deferred by a
		     later `loading="lazy"`. -->
		<img
			bind:this={img}
			loading={eager ? 'eager' : 'lazy'}
			src={image}
			alt={decorative ? '' : imageAlt(studio.name, bare, wordmark)}
			class="{halo} h-full w-auto max-w-full object-contain {sz.pad}"
			onload={decide}
			onerror={() => (wordmark = false)}
		/>
	{:else}
		<span class="font-display {sz.mono} font-semibold text-logo-plate-ink" aria-hidden="true">
			{monogram(studio.name)}
		</span>
	{/if}
</span>
