<script module lang="ts">
	import type { Snippet } from 'svelte';

	export interface PageAction {
		label: string;
		onselect: () => void;
		/** Only offered below `sm`, where the toolbar has no room for it inline. */
		compactOnly?: boolean;
		/** A muted suffix after the label ("in order"). */
		hint?: string;
		/** A small leading glyph (the Shuffle icon). */
		icon?: Snippet;
	}
</script>

<script lang="ts">
	// The owner's page-actions menu (⋯) at the far right of the list toolbar (F73): Merge
	// people, Manage tags, Save as playlist… Same trigger/menu markup as the ⋯ menus on
	// EnrichProviderChips and /tags; arrow keys move between items, Escape returns focus.
	import { tick } from 'svelte';
	import { dismissable } from '#lib/actions/dismissable.ts';
	import { placeCard, type Placement } from '../entity/hoverCard.svelte';

	// `label` names the trigger for a ⋯ that isn't the page's own (Tags' manage mode bar).
	// `face` + `triggerClass` replace the ⋯ button's face for a menu that hangs off
	// another control (PlaySplitButton's caret half, F75), so there is one menu, not two.
	// `align="left"` (a tag chip's menu, F102) hangs the menu from the left edge of the nearest
	// positioned ancestor, which the caller provides, shifted or flipped to stay on the screen. An
	// item's hint then has its own line.
	let {
		items,
		label = 'Page actions',
		face,
		triggerClass = 'inline-flex h-8 w-8 items-center justify-center rounded-theme border border-rule bg-surface text-muted hover:text-ink',
		align = 'right',
		disabled = false
	}: {
		items: PageAction[];
		label?: string;
		face?: Snippet;
		triggerClass?: string;
		align?: 'left' | 'right';
		disabled?: boolean;
	} = $props();

	const uid = $props.id();
	let open = $state(false);
	let trigger = $state<HTMLButtonElement | null>(null);
	let menu = $state<HTMLElement | null>(null);
	let placement = $state<Placement>({ above: false, shiftX: 0 });

	function menuItems(): HTMLElement[] {
		return [...(menu?.querySelectorAll<HTMLElement>('[role="menuitem"]') ?? [])].filter(
			(el) => el.offsetParent !== null
		);
	}

	async function show() {
		open = true;
		await tick();
		const host = align === 'left' && menu?.offsetParent;
		if (menu && host) {
			placement = placeCard(
				host.getBoundingClientRect(),
				menu.offsetWidth,
				menu.offsetHeight,
				document.documentElement.clientWidth,
				window.innerHeight
			);
		}
		menuItems()[0]?.focus();
	}

	function close(returnFocus = true) {
		open = false;
		if (returnFocus) trigger?.focus();
	}

	function onkeydown(e: KeyboardEvent) {
		const list = menuItems();
		const i = list.indexOf(document.activeElement as HTMLElement);
		const to =
			e.key === 'ArrowDown' ? (i + 1) % list.length
			: e.key === 'ArrowUp' ? (i <= 0 ? list.length - 1 : i - 1)
			: e.key === 'Home' ? 0
			: e.key === 'End' ? list.length - 1
			: -1;
		if (to < 0) return;
		e.preventDefault();
		list[to]?.focus();
	}

	// Tab (or any focus move) out of the menu closes it, as a menu should.
	function onfocusout(e: FocusEvent) {
		const next = e.relatedTarget;
		if (next instanceof Node && !menu?.parentElement?.contains(next)) close(false);
	}
</script>

<div
	class={align === 'left' ? undefined : 'relative'}
	data-page-actions={uid}
	use:dismissable={{ enabled: open, inside: `[data-page-actions="${uid}"]`, onclose: (viaEscape) => close(viaEscape) }}
>
	<button
		bind:this={trigger}
		type="button"
		{disabled}
		aria-haspopup="menu"
		aria-expanded={open}
		aria-label={label}
		onclick={() => (open ? close() : show())}
		onkeydown={(e) => {
			if (e.key === 'ArrowDown' && !open) {
				e.preventDefault();
				show();
			}
		}}
		class={triggerClass}
	>
		{#if face}{@render face()}{:else}⋯{/if}
	</button>
	{#if open}
		<div
			bind:this={menu}
			role="menu"
			tabindex="-1"
			{onkeydown}
			{onfocusout}
			class="absolute z-20 min-w-max rounded-theme border border-rule bg-surface p-1 shadow-sm {align === 'left'
				? 'left-0'
				: 'right-0'} {placement.above ? 'bottom-full mb-1' : 'top-full mt-1'}"
			style:left={placement.shiftX ? `${placement.shiftX}px` : undefined}
		>
			{#each items as item (item.label)}
				<button
					type="button"
					role="menuitem"
					onclick={() => {
						close();
						item.onselect();
					}}
					class="flex w-full rounded-theme px-3 py-1.5 text-left text-sm text-ink hover:bg-surface-2 {align === 'left'
						? 'flex-col focus:bg-surface-2'
						: 'items-center gap-2'} {item.compactOnly ? 'sm:hidden' : ''}"
				>
					{#if item.icon}{@render item.icon()}{/if}
					{item.label}
					{#if item.hint}<span class="text-xs text-muted">{item.hint}</span>{/if}
				</button>
			{/each}
		</div>
	{/if}
</div>
