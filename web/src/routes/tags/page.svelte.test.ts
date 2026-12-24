import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import type { Tag } from '#lib/types.ts';
import Page from './+page.svelte';

// F97 P0-5 (testing-strategy §55): a tag only people have never shows a bare 0 on /tags.
const { api, activity } = vi.hoisted(() => ({
	api: { listTags: vi.fn(), pageCategories: vi.fn(), duplicates: vi.fn(async () => ({ groups: [] })) },
	activity: { data: null, caps: null, error: '', loading: false, effectiveOwner: false, needToken: false, start: () => {}, stop: () => {} }
}));
vi.mock('#lib/api.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/api.ts')>()),
	api
}));
vi.mock('#lib/activity.svelte.ts', () => ({ activity }));
vi.mock('$app/state', () => ({ page: { params: {}, url: new URL('http://localhost/tags'), state: {} } }));
vi.mock('$app/navigation', () => ({ goto: vi.fn(), afterNavigate: vi.fn(), beforeNavigate: vi.fn(), replaceState: vi.fn(), pushState: vi.fn() }));

const rows = [
	{ id: 1, ref: 'tag:1', name: 'comedian', people_count: 3 },
	{ id: 2, ref: 'tag:2', name: 'both', video_count: 8, people_count: 4 },
	{ id: 3, ref: 'tag:3', name: 'hidden', people_count: 1, missing_count: 3 },
	{ id: 4, ref: 'tag:4', name: 'unused' }
] as Tag[];
const text = (c: HTMLElement, id: number) => c.querySelector(`a[href="/tags/${id}"]`)!.textContent!.replace(/\s+/g, ' ').trim();

beforeEach(() => {
	localStorage.clear();
	activity.effectiveOwner = false;
	api.listTags.mockResolvedValue({ items: rows, total: rows.length });
	api.pageCategories.mockResolvedValue({ items: [], total: 0 });
});

describe('/tags people beside a 0 (F97)', () => {
	it('counts them on a chip for a visitor, and only beside a 0', async () => {
		const { container, getByRole } = await render(Page);
		await expect.element(getByRole('link', { name: /comedian/ })).toBeInTheDocument();
		expect(text(container, 1)).toBe('comedian 0 · 3 people');
		expect(text(container, 2)).toBe('both 8');
		expect(text(container, 4)).toBe('unused');
	});

	it("puts the owner's hidden-video notes first", async () => {
		activity.effectiveOwner = true;
		const { container, getByRole } = await render(Page);
		await expect.element(getByRole('link', { name: /hidden/ })).toBeInTheDocument();
		expect(text(container, 3)).toBe('hidden 0 · 3 missing · 1 person');
	});

	it('says so on a poster and in the table', async () => {
		const screen = await render(Page);
		await screen.getByRole('button', { name: 'Posters view' }).click();
		await expect.element(screen.getByText('0 videos · 3 people')).toBeInTheDocument();
		await expect.element(screen.getByText('8 videos', { exact: true })).toBeInTheDocument();

		await screen.getByRole('button', { name: 'Table view' }).click();
		const row = screen.getByRole('row', { name: /comedian/ });
		await expect.element(row).toHaveTextContent('comedian 3 people0');
		await expect.element(screen.getByRole('row', { name: /both/ })).toHaveTextContent('both8');
	});
});
