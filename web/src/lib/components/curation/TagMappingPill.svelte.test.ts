import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import type { MappedTag, TagMappingValue } from '#lib/types.ts';
import TagMappingPill from './TagMappingPill.svelte';

// F100 (testing-strategy §66 N1): the pill's states and accessible names.
let nextId = 1;
function value(text: string, ...tags: MappedTag[]): TagMappingValue {
	const id = nextId++;
	const mapping = tags.length
		? { id, field_key: 'nationality', label: 'Nationality', match_kind: 'whole' as const, value: text, tags, tagged: 1 }
		: null;
	return { value: text, in_force: mapping ? id : 0, options: [{ match_kind: 'whole', value: text, mapping }] };
}
const british: MappedTag = { id: 1, name: 'british', blocked: false, tagged: 1 };
const european: MappedTag = { id: 3, name: 'european', blocked: false, tagged: 1 };
const scots: MappedTag = { id: 2, name: 'scots', blocked: true, tagged: 1 };

async function mount(values: TagMappingValue[], open = false) {
	const screen = await render(TagMappingPill, { label: 'Nationality', values, open, onclick: () => {} });
	return { screen, button: screen.container.querySelector('button')! };
}

describe('TagMappingPill', () => {
	it.each<[string, TagMappingValue[], string, string, string]>([
		['not mapped', [value('British')], 'Map to tag', 'Map Nationality to a tag', 'text-muted'],
		['mapped', [value('British', british)], 'british', 'Nationality British is mapped to british. Change mapping', 'text-ink'],
		['several tags', [value('British', british, european)], 'british, european', 'Nationality British is mapped to british, european. Change mapping', 'text-ink'],
		['blocked', [value('Scottish', european, scots)], 'european, scots blocked', 'Nationality Scottish is mapped to european, scots blocked. Change mapping', 'text-ink'],
		['one of two mapped', [value('Irish'), value('British', british)], 'british', 'Nationality British is mapped to british. Change mapping', 'text-ink'],
		['two values, a shared tag', [value('Scottish', european, scots), value('British', british, european)], 'british, european, scots blocked', 'Nationality Scottish, British is mapped to british, european, scots blocked. Change mapping', 'text-ink']
	])('%s', async (_, values, text, name, tone) => {
		const { button } = await mount(values);
		expect(button.textContent!.replace(/\s+/g, ' ').trim()).toBe(text);
		expect(button.getAttribute('aria-label')).toBe(name);
		expect(button.classList).toContain(tone);
		expect(button.getAttribute('aria-expanded')).toBe('false');
	});

	it('warns on the blocked name alone', async () => {
		const { screen } = await mount([value('Scottish', european, scots)]);
		expect([...screen.container.querySelectorAll('.text-warn')].map((e) => e.textContent!.trim())).toEqual(['scots blocked']);
	});

	it('names the tags of the mapping in force, not of a wider one', async () => {
		const v = value('London, UK', british);
		const wider = { ...v.options[0].mapping!, id: 999, tags: [european] };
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
