import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import type { TagMapping, TagMappingValue } from '#lib/types.ts';
import TagMappingPill from './TagMappingPill.svelte';

// F100 (testing-strategy §66 N1): the pill's states and accessible names.
let nextId = 1;
function value(text: string, tag?: { id: number; name: string }, over: Partial<TagMapping> = {}): TagMappingValue {
	const id = nextId++;
	const mapping = tag
		? { id, field_key: 'nationality', label: 'Nationality', match_kind: 'whole' as const, value: text, tag, blocked: false, tagged: 1, ...over }
		: null;
	return { value: text, in_force: tag ? id : 0, options: [{ match_kind: 'whole', value: text, mapping }] };
}
const british = { id: 1, name: 'british' };
const welsh = { id: 2, name: 'welsh' };

async function mount(values: TagMappingValue[], open = false) {
	const screen = await render(TagMappingPill, { label: 'Nationality', values, open, onclick: () => {} });
	return { screen, button: screen.container.querySelector('button')! };
}

describe('TagMappingPill', () => {
	it.each<[string, TagMappingValue[], string, string, string]>([
		['not mapped', [value('British')], 'Map to tag', 'Map Nationality to a tag', 'text-muted'],
		['mapped', [value('British', british)], 'british', 'Nationality British is mapped to british. Change mapping', 'text-ink'],
		['blocked', [value('British', british, { blocked: true })], 'british blocked', 'Nationality British is mapped to british, blocked. Change mapping', 'text-warn'],
		['one of two mapped', [value('Irish'), value('British', british)], 'british', 'Nationality British is mapped to british. Change mapping', 'text-ink'],
		['two values, one tag', [value('UK', british), value('British', british)], 'british', 'Nationality UK, British is mapped to british. Change mapping', 'text-ink'],
		['two tags', [value('Welsh', welsh), value('British', british)], '2 tags', 'Nationality is mapped to 2 tags. Change mappings', 'text-ink']
	])('%s', async (_, values, text, name, tone) => {
		const { button } = await mount(values);
		expect(button.textContent!.trim()).toBe(text);
		expect(button.getAttribute('aria-label')).toBe(name);
		expect(button.classList).toContain(tone);
		expect(button.getAttribute('aria-expanded')).toBe('false');
	});

	it('names the tag of the mapping in force, not of a wider one', async () => {
		const v = value('London, UK', british);
		const wider = { ...v.options[0].mapping!, id: 999, tag: welsh };
		v.options = [{ match_kind: 'ending', value: 'UK', mapping: wider }, ...v.options];
		const { button } = await mount([v]);
		expect(button.textContent!.trim()).toBe('british');
	});

	it('is in accent while open, and takes the focus back on closing only if it was lost', async () => {
		const { screen, button } = await mount([value('British')], true);
		expect(button.classList).toContain('text-accent');
		expect(button.getAttribute('aria-expanded')).toBe('true');
		await screen.rerender({ open: false });
		expect(document.activeElement).toBe(button);

		await screen.rerender({ open: true });
		const elsewhere = document.body.appendChild(document.createElement('input'));
		elsewhere.focus();
		await screen.rerender({ open: false });
		expect(document.activeElement).toBe(elsewhere);
		elsewhere.remove();
	});
});
