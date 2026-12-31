<script lang="ts" generics="T">
	// EntityHoverChip (F94, HOLODEX-653; lifted from F68's PersonLinkChip): the one
	// hover-card trigger, under PersonLinkChip and StudioLinkChip. A TRANSPARENT
	// wrapper: the consumer keeps its own <a> (classes, title, handlers, roving
	// tabindex — the search rows need all of it, and a surface's pill shape can carry
	// meaning, like the film page's dashed "billed, in no scene you own" chip) and
	// renders it as this component's children; the chip finds that link in the DOM
	// and adds the hover card beside it:
	//   · opens on hover-intent (250 ms) or immediately on keyboard focus;
	//   · stays open across the gap and the card (150 ms leave grace);
	//   · Escape / outside click close it (use:dismissable), one card app-wide
	//     across every kind (one shared `hoverCard.openToken`);
	//   · one measure on open flips it above / clamps it inside the viewport (RD10);
	//   · never mounts under a coarse pointer — the link is the complete fallback.
	// The card's data is fetched on intent through `load` (aborted on leave) and
	// cached per session by hoverCard.svelte.ts.
	import type { Snippet } from 'svelte';
	import { onDestroy, tick, untrack } from 'svelte';
	import { dismissable } from '#lib/actions/dismissable.ts';
	import {
		cannotHover,
		CLOSE_GRACE_MS,
		hoverCard,
		OPEN_DELAY_MS,
		placeCard,
		type CardLease,
		type Placement
	} from './hoverCard.svelte';

	let {
		key,
		load,
		wrapClass = 'relative inline-block',
		trigger = 'a',
		describe = true,
		keyboardOnly = false,
		children,
		card: cardSnippet
	}: {
		/** `person:12`, `studio:7` — prefixes the card's DOM id. */
		key: string;
		/** The entity's cached fetch (`loadPersonCard(id)`, `loadStudioCard(id)`). */
		load: () => CardLease<T>;
		/** `relative inline-block` for an inline chip; a block consumer passes `relative block`. */
		wrapClass?: string;
		/** Selects the trigger inside `children`, when it isn't a link (the File name row's actions). */
		trigger?: string;
		/** False when the trigger's own text already says what the card does (TagLinkChip). */
		describe?: boolean;
		/** True when a mouse click can move the focus here: only keyboard focus opens the card then. */
		keyboardOnly?: boolean;
		/** The consumer's own `<a>` — the trigger. */
		children: Snippet;
		/** The entity's card, given the payload (null while loading) and the card's DOM id. */
		card: Snippet<[T | null, string]>;
	} = $props();

	// A per-mount token keys the app-wide "one open card" latch; the DOM id ties
	// the link's aria-describedby to its card.
	const token = Symbol('hover-chip');
	const mountId = nextMountId();
	const cardId = $derived(`${key.replace(':', '-')}-card-${mountId}`);
	const noHover = cannotHover();

	const open = $derived(hoverCard.openToken === token);
	let payload = $state<T | null>(null);
	let placement = $state<Placement>({ above: false, shiftX: 0 });
	let wrapEl = $state<HTMLSpanElement>();
	let cardEl = $state<HTMLDivElement>();
	let openTimer: ReturnType<typeof setTimeout> | undefined;
	let closeTimer: ReturnType<typeof setTimeout> | undefined;
	let inflight: CardLease<T> | null = null;

	// A chip that unmounts mid-hover (navigation) must not fire a timer or hold a
	// flight after it is gone.
	onDestroy(() => {
		clearTimers();
		inflight?.release();
		inflight = null;
	});

	// A windowed list (VirtualRows, ListTable's window mode) keys its rows by index, so
	// one mounted chip can be handed another entity on a sort, filter or reload. The
	// payload belongs to the old key: drop it (and any open card or flight) so the next
	// open fetches the new entity instead of showing the previous one's card.
	let shownKey = untrack(() => key);
	$effect.pre(() => {
		const k = key;
		if (k === shownKey) return;
		shownKey = k;
		untrack(() => {
			close();
			payload = null;
		});
	});

	const linkEl = () => wrapEl?.querySelector<HTMLElement>(trigger) ?? null;

	// aria-describedby lives on the consumer's link, so it is set from here rather
	// than in markup; removed again on close.
	$effect(() => {
		const a = linkEl();
		if (!a || !describe) return;
		if (open) a.setAttribute('aria-describedby', cardId);
		else a.removeAttribute('aria-describedby');
	});

	function clearTimers() {
		clearTimeout(openTimer);
		clearTimeout(closeTimer);
		openTimer = closeTimer = undefined;
	}

	async function openNow() {
		clearTimers();
		if (open) return;
		hoverCard.openToken = token;
		fetchCard();
		await tick();
		measure();
	}

	function fetchCard() {
		if (payload || inflight) return;
		const mine = load();
		inflight = mine;
		mine.promise
			.then(async (c) => {
				if (inflight !== mine) return;
				payload = c;
				await tick();
				measure();
			})
			.catch(() => {
				// Quiet: a failed or released fetch closes nothing loudly. With no card to
				// show the chip stays a plain link and the next hover retries (the cache
				// dropped the entry).
				if (inflight === mine && !payload && hoverCard.openToken === token) hoverCard.openToken = null;
			})
			.finally(() => {
				if (inflight === mine) inflight = null;
			});
	}

	function close(returnFocus = false) {
		clearTimers();
		inflight?.release();
		inflight = null;
		if (hoverCard.openToken === token) hoverCard.openToken = null;
		if (returnFocus) linkEl()?.focus();
	}

	function scheduleOpen() {
		if (noHover) return;
		clearTimeout(closeTimer);
		closeTimer = undefined;
		if (open || openTimer) return;
		openTimer = setTimeout(() => void openNow(), OPEN_DELAY_MS);
	}

	function scheduleClose() {
		clearTimeout(openTimer);
		openTimer = undefined;
		if (!open) {
			inflight?.release();
			inflight = null;
			return;
		}
		closeTimer = setTimeout(() => close(), CLOSE_GRACE_MS);
	}

	function onFocusIn(e: FocusEvent) {
		if (noHover) return;
		clearTimeout(closeTimer);
		closeTimer = undefined;
		// The link itself takes focus → open at once, no intent delay (R2). Focus
		// arriving inside the card (Tab into its links) just keeps it open.
		const link = linkEl();
		if (link && e.target === link && (!keyboardOnly || link.matches(':focus-visible'))) void openNow();
	}

	function onFocusOut(e: FocusEvent) {
		const next = e.relatedTarget;
		if (next instanceof Node && wrapEl?.contains(next)) return;
		close();
	}

	function measure() {
		const a = linkEl();
		if (!open || !a || !cardEl) return;
		placement = placeCard(
			a.getBoundingClientRect(),
			cardEl.offsetWidth,
			cardEl.offsetHeight,
			window.innerWidth,
			window.innerHeight
		);
	}
</script>

<script module lang="ts">
	let mountSeq = 0;
	function nextMountId(): number {
		return ++mountSeq;
	}
</script>

<svelte:window onresize={measure} onscroll={measure} />

<!-- The wrapper is presentational: the consumer's link inside is the interactive
     element; the pointer handlers here only run the hover-intent timers. -->
<span
	bind:this={wrapEl}
	role="presentation"
	class={wrapClass}
	data-hover-chip={cardId}
	onpointerenter={scheduleOpen}
	onpointerleave={scheduleClose}
	onfocusin={onFocusIn}
	onfocusout={onFocusOut}
	use:dismissable={{ enabled: open, inside: `[data-hover-chip="${cardId}"]`, onclose: (esc) => close(esc) }}
>
	{@render children()}
	{#if open}
		<div
			bind:this={cardEl}
			class="hover-card-motion absolute left-0 z-50 {placement.above ? 'bottom-full mb-1.5' : 'top-full mt-1.5'}"
			style:transform={placement.shiftX ? `translateX(${placement.shiftX}px)` : undefined}
		>
			{@render cardSnippet(payload, cardId)}
		</div>
	{/if}
</span>
