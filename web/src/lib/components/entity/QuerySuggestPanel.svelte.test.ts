import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import QuerySuggestPanel from './QuerySuggestPanel.svelte';
import type { QueryFieldInfo } from '#lib/query.ts';

// The help reads GET /query/fields: a visitor's list and an owner's, as the server sends them.
// `newbuiltin` stands for a built-in added after this was written: listed with no web change.
const visitorFields: QueryFieldInfo[] = [
	{ field: 'tag', group: 'video' },
	{ field: 'newbuiltin', group: 'video' },
	{ field: 'age', group: 'person', kind: 'number', known: 64, of: 100 },
	{ field: 'nationality', group: 'person', kind: 'text', known: 1, of: 300 },
	{ field: 'director', group: 'library', kind: 'text', label: 'Director' }
];
const ownerFields: QueryFieldInfo[] = [
	...visitorFields,
	{ field: 'matched', group: 'video', owner_only: true },
	{ field: 'container', group: 'library', kind: 'text', owner_only: true }
];
vi.mock('#lib/api.ts', () => ({
	api: { queryFields: vi.fn(async () => ({ fields: owner.value ? ownerFields : visitorFields })) }
}));
const owner = vi.hoisted(() => ({ value: false }));

// testing-strategy §38.3 W3/W5: the nav box's query-mode panel. The error echo is three
// text nodes sliced at the server's offsets (never HTML from the query), and the list is a
// text combobox's: options aren't focusable and the highlight is aria-selected.
const base = {
	suggestions: [],
	highlight: -1,
	heading: 'Tags',
	listId: 'qs',
	errorId: 'qe',
	isOwner: false,
	onpick: () => {},
	onhover: () => {}
};

describe('QuerySuggestPanel', () => {
	it('echoes a refused query as text, underlining only the bad part', async () => {
		const text = 'é tag:<img src=x onerror=alert(1)> OR tag:a';
		const start = text.indexOf('<img');
		const end = start + '<img src=x onerror=alert(1)>'.length;
		const screen = await render(QuerySuggestPanel, {
			...base,
			text,
			error: { code: 'unknown_name', message: 'No Tag called "x".', start, end }
		});
		const echo = screen.container.querySelector('p.font-mono')!;
		expect(echo.querySelector('img')).toBeNull();
		expect(echo.textContent).toBe(text);
		expect(echo.querySelector('.query-bad')!.textContent).toBe('<img src=x onerror=alert(1)>');
		await expect.element(screen.getByText('No Tag called "x".')).toHaveAttribute('id', 'qe');
	});

	it('renders unfocusable options with the highlight selected, and picks on click', async () => {
		const onpick = vi.fn();
		const screen = await render(QuerySuggestPanel, {
			...base,
			text: 'tag:sci',
			error: null,
			highlight: 1,
			onpick,
			suggestions: [
				{ label: 'science', insert: 'science', start: 4, end: 7 },
				{ label: 'science-fiction', sub: 'alias: sci-fi · 214', insert: 'science-fiction', start: 4, end: 7 }
			]
		});
		const options = screen.container.querySelectorAll('[role="option"]');
		expect(options).toHaveLength(2);
		expect([...options].map((o) => o.getAttribute('aria-selected'))).toEqual(['false', 'true']);
		expect([...options].every((o) => !o.hasAttribute('tabindex'))).toBe(true);
		expect(options[1].id).toBe('qs-1');
		await screen.getByText('science-fiction').click();
		expect(onpick).toHaveBeenCalledWith(1);
	});

	// §42.7 W3–W5: the search help, from the server's field list alone.
	it('opens the help from Syntax, built from the field list, and closes it with Hide help', async () => {
		const screen = await render(QuerySuggestPanel, { ...base, text: 'tag:', error: null });
		const toggle = screen.getByRole('button', { name: 'Syntax' });
		await expect.element(toggle).toHaveAttribute('aria-expanded', 'false');
		await toggle.click();
		await expect.element(screen.getByText('Video fields')).toBeVisible();
		const help = screen.container.querySelector('[data-query-help]')!;
		expect(help.id).toBe('qs-help');
		await expect.element(screen.getByRole('button', { name: 'Hide help' })).toHaveAttribute('aria-controls', 'qs-help');
		// The visitor's list: no owner-only entry and no note.
		expect(help.textContent).toContain('newbuiltin:');
		expect(help.textContent).not.toContain('matched:');
		expect(help.textContent).not.toContain('muted: owner only');
		expect(help.textContent).toContain('known for 64% of people');
		expect(help.textContent).toContain('known for under 1% of people');
		await screen.getByRole('button', { name: 'Hide help' }).click();
		expect(screen.container.querySelector('[data-query-help]')).toBeNull();
	});

	it('mutes the owner-only fields for the owner and says so in words', async () => {
		owner.value = true;
		const screen = await render(QuerySuggestPanel, { ...base, isOwner: true, text: 'tag:', error: null, helpOpen: true });
		await expect.element(screen.getByText('muted: owner only')).toBeVisible();
		const matched = [...screen.container.querySelectorAll('[data-query-help] li')].find((li) => li.textContent === 'matched:')!;
		expect(matched.className).toContain('text-muted');
		expect(screen.container.textContent).toContain('container:');
	});

	it('follows an unknown field with the way into the help', async () => {
		const text = 'tag:comedy genre:drama';
		const start = text.indexOf('genre');
		const screen = await render(QuerySuggestPanel, {
			...base,
			text,
			error: { code: 'unknown_field', message: '"genre" isn\'t something you can search by.', start, end: start + 5, field: 'genre' }
		});
		// The described sentence is the error alone; the link sits beside it.
		await expect.element(screen.getByText('"genre" isn\'t something you can search by.')).toHaveAttribute('id', 'qe');
		await screen.getByRole('button', { name: 'See what you can search' }).click();
		await expect.element(screen.getByText('Video fields')).toBeVisible();
	});

	it('offers no help link for an error that is not an unknown field', async () => {
		const screen = await render(QuerySuggestPanel, {
			...base,
			text: 'tag:x',
			error: { code: 'unknown_name', message: 'No Tag called "x".', start: 4, end: 5 }
		});
		expect(screen.container.textContent).not.toContain('See what you can search');
	});
});
