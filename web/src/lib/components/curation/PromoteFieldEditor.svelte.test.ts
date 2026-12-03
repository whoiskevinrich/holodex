import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { userEvent } from 'vitest/browser';
import type { PromotionEntityType, PromotionRender } from '#lib/types.ts';
import PromoteFieldEditor from './PromoteFieldEditor.svelte';

// F87 P0-13 (testing-strategy §42.12 P5): the Promote editor says how a promoted field
// is searched, and the line follows the render mode.

async function mount(entityType: PromotionEntityType, render_: PromotionRender = '') {
	const screen = await render(PromoteFieldEditor, {
		entityType,
		fieldKey: 'credited_as',
		mode: 'promote',
		render: render_,
		entityNoun: 'items',
		onchanged: () => {},
		onclose: () => {}
	});
	return screen.container;
}
const note = (el: HTMLElement) => el.querySelector('[data-search-note]')?.textContent?.replace(/\s+/g, ' ').trim();

describe('PromoteFieldEditor search note', () => {
	it('shows the video search and text matching by default', async () => {
		const el = await mount('video');
		expect(note(el)).toBe('Search with credited_as:word. It matches when the value contains every word.');
	});

	it('wraps a Person field in person:( … ) and treats chips as one whole value', async () => {
		const el = await mount('person', 'chips');
		expect(note(el)).toBe('Search with person:(credited_as:value). It matches one whole value.');
	});

	it('follows the render mode as the owner changes it', async () => {
		const el = await mount('video');
		await userEvent.selectOptions(el.querySelector('select')!, 'image_url');
		expect(note(el)).toBe("Images can't be searched.");
		await userEvent.selectOptions(el.querySelector('select')!, 'chips');
		expect(note(el)).toBe('Search with credited_as:value. It matches one whole value.');
	});

	it('shows no note for a studio field', async () => {
		const el = await mount('studio');
		expect(el.querySelector('[data-search-note]')).toBeNull();
	});
});
