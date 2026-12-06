import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { createRawSnippet } from 'svelte';
import EntityHoverChip from './EntityHoverChip.svelte';
import { hoverCard, type CardLease } from './hoverCard.svelte';

// F94 §46 W4: the shared trigger under PersonLinkChip and StudioLinkChip — F68's timing,
// focus and single-open contract re-proved after the lift.
const link = (href: string) =>
	createRawSnippet(() => ({ render: () => `<a href="${href}">trigger</a>` }));
const card = createRawSnippet((payload: () => string | null, id: () => string) => ({
	render: () => `<div data-test-card id="${id()}">${payload() ?? 'loading'}</div>`
}));
const lease = (value: string): CardLease<string> => ({ promise: Promise.resolve(value), release() {} });

async function mount(key: string, href = `/${key.replace(':', '/')}`) {
	const s = await render(EntityHoverChip<string>, {
		key,
		load: () => lease(key),
		children: link(href),
		card
	});
	const wrap = s.container.querySelector('[data-hover-chip]') as HTMLElement;
	return { ...s, wrap, a: wrap.querySelector('a')! };
}
const cardIn = (el: HTMLElement) => el.querySelector('[data-test-card]');

beforeEach(() => {
	vi.useFakeTimers();
	hoverCard.openToken = null;
});
afterEach(() => {
	vi.useRealTimers();
	vi.restoreAllMocks();
	hoverCard.openToken = null;
});

describe('EntityHoverChip', () => {
	it('opens only after the 250 ms hover intent', async () => {
		const s = await mount('studio:1');
		s.wrap.dispatchEvent(new PointerEvent('pointerenter'));
		await vi.advanceTimersByTimeAsync(249);
		expect(cardIn(s.wrap)).toBeNull();
		await vi.advanceTimersByTimeAsync(1);
		expect(cardIn(s.wrap)).not.toBeNull();
		expect(s.a.getAttribute('aria-describedby')).toBe(cardIn(s.wrap)!.id);
	});

	it('closes 150 ms after leave; re-entry inside the grace keeps it open', async () => {
		const s = await mount('studio:2');
		s.wrap.dispatchEvent(new PointerEvent('pointerenter'));
		await vi.advanceTimersByTimeAsync(250);
		s.wrap.dispatchEvent(new PointerEvent('pointerleave'));
		await vi.advanceTimersByTimeAsync(100);
		s.wrap.dispatchEvent(new PointerEvent('pointerenter'));
		await vi.advanceTimersByTimeAsync(200);
		expect(cardIn(s.wrap)).not.toBeNull();
		s.wrap.dispatchEvent(new PointerEvent('pointerleave'));
		await vi.advanceTimersByTimeAsync(149);
		expect(cardIn(s.wrap)).not.toBeNull();
		await vi.advanceTimersByTimeAsync(1);
		expect(cardIn(s.wrap)).toBeNull();
		expect(s.a.hasAttribute('aria-describedby')).toBe(false);
	});

	it('focus on the link opens at once', async () => {
		const s = await mount('studio:3');
		s.a.dispatchEvent(new FocusEvent('focusin', { bubbles: true }));
		await vi.advanceTimersByTimeAsync(0);
		expect(cardIn(s.wrap)).not.toBeNull();
	});

	it('one card app-wide: opening a studio chip closes an open person chip', async () => {
		const person = await mount('person:4');
		const studio = await mount('studio:4');
		person.a.dispatchEvent(new FocusEvent('focusin', { bubbles: true }));
		await vi.advanceTimersByTimeAsync(0);
		expect(cardIn(person.wrap)).not.toBeNull();
		studio.a.dispatchEvent(new FocusEvent('focusin', { bubbles: true }));
		await vi.advanceTimersByTimeAsync(0);
		expect(cardIn(studio.wrap)).not.toBeNull();
		expect(cardIn(person.wrap)).toBeNull();
	});

	it('mounts nothing under a coarse pointer', async () => {
		const real = window.matchMedia.bind(window);
		vi.spyOn(window, 'matchMedia').mockImplementation((q: string) =>
			q === '(pointer: coarse)' ? ({ matches: true } as MediaQueryList) : real(q)
		);
		const s = await mount('studio:5');
		s.wrap.dispatchEvent(new PointerEvent('pointerenter'));
		s.a.dispatchEvent(new FocusEvent('focusin', { bubbles: true }));
		await vi.advanceTimersByTimeAsync(500);
		expect(cardIn(s.wrap)).toBeNull();
	});

	it('a chip handed another entity (windowed rows are index-keyed) drops the old card', async () => {
		// The raw card snippet renders once, so the assertion is on the fetches: a kept
		// payload would skip the second load and show studio 6's card for studio 7.
		const load6 = vi.fn(() => lease('studio:6'));
		const load7 = vi.fn(() => lease('studio:7'));
		const s = await render(EntityHoverChip<string>, { key: 'studio:6', load: load6, children: link('/studios/6'), card });
		const wrap = s.container.querySelector('[data-hover-chip]') as HTMLElement;
		const a = wrap.querySelector('a')!;
		a.dispatchEvent(new FocusEvent('focusin', { bubbles: true }));
		await vi.advanceTimersByTimeAsync(0);
		expect(load6).toHaveBeenCalledTimes(1);
		await s.rerender({ key: 'studio:7', load: load7 });
		await vi.advanceTimersByTimeAsync(0);
		expect(cardIn(wrap)).toBeNull();
		a.dispatchEvent(new FocusEvent('focusin', { bubbles: true }));
		await vi.advanceTimersByTimeAsync(0);
		expect(load7).toHaveBeenCalledTimes(1);
		expect(cardIn(wrap)?.id).toMatch(/^studio-7-card-/);
	});
});
