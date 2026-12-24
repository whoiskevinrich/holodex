import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page as browserPage } from 'vitest/browser';
import '../../../app.css';
import * as state from '$app/state';
import type { PersonDetailResponse, ResolvedField, Tag } from '#lib/types.ts';
import Page from './+page.svelte';

// F97 (testing-strategy §55): the person header's tags column, by who is looking.
const { api, activity } = vi.hoisted(() => ({
	api: {
		personImageURL: () => 'data:,',
		getPerson: vi.fn<(id: number) => Promise<PersonDetailResponse>>(),
		listMedia: vi.fn(),
		listFilms: vi.fn(),
		enrichSources: vi.fn(),
		search: vi.fn(),
		addPersonTag: vi.fn(),
		removePersonTag: vi.fn()
	},
	activity: { data: null, caps: null, error: '', loading: false, effectiveOwner: false, needToken: false, start: () => {}, stop: () => {} }
}));
vi.mock('#lib/api.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/api.ts')>()),
	api
}));
vi.mock('#lib/activity.svelte.ts', () => ({ activity }));
vi.mock('$app/state', async () => {
	const { SvelteMap } = await import('svelte/reactivity');
	const params = new SvelteMap([['id', '1']]);
	return {
		params,
		page: {
			get params() {
				return { id: params.get('id') };
			},
			url: new URL('http://localhost/people/1')
		}
	};
});
vi.mock('$app/navigation', () => ({ goto: vi.fn(), afterNavigate: vi.fn(), beforeNavigate: vi.fn(), replaceState: vi.fn(), pushState: vi.fn() }));
const params = (state as unknown as { params: Map<string, string> }).params;

const bio = { canonical: 'bio', label: 'Bio', display: 'long_text', values: ['A short bio.'], winning_source: 'record' } as ResolvedField;
const tags = (n: number) => Array.from({ length: n }, (_, i) => ({ id: i + 1, ref: `tag:${i + 1}`, name: `tag ${i + 1}` }) as Tag);
const detail = (id: number, t?: Tag[], resolved: ResolvedField[] = []) =>
	({ person: { id, ref: `person:${id}`, name: `Person ${id}`, tags: t }, resolved }) as PersonDetailResponse;
const label = (c: HTMLElement) => [...c.querySelectorAll('h3')].find((h) => h.textContent?.trim() === 'Tags');
const banner = { roles: { banner: { present: true, version: 1 } }, gallery: [] };

// Contrast of el's text over a white photo, through every background between el and `row`.
function contrastOverWhite(el: Element, row: Element) {
	const ctx = new OffscreenCanvas(1, 1).getContext('2d')!;
	const paint = (color: string) => {
		ctx.fillStyle = color;
		ctx.fillRect(0, 0, 1, 1);
		const [r, g, b] = [...ctx.getImageData(0, 0, 1, 1).data].map((v) => {
			const c = v / 255;
			return c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
		});
		return 0.2126 * r + 0.7152 * g + 0.0722 * b;
	};
	const layers: string[] = [];
	for (let e = el; ; e = e.parentElement!) {
		layers.unshift(getComputedStyle(e).backgroundColor);
		if (e === row) break;
	}
	const back = ['white', ...layers].map(paint).at(-1)!;
	const text = paint(getComputedStyle(el).color);
	return (Math.max(back, text) + 0.05) / (Math.min(back, text) + 0.05);
}

beforeEach(() => {
	params.set('id', '1');
	activity.effectiveOwner = false;
	api.getPerson.mockReset();
	api.listMedia.mockReset();
	api.listMedia.mockResolvedValue({ items: [], total: 0 });
	api.listFilms.mockResolvedValue({ items: [], total: 0 });
	api.enrichSources.mockResolvedValue({ sources: [] });
	api.search.mockResolvedValue({ tags: [] });
});

describe('/people/[id] tags (F97)', () => {
	it('shows a visitor linked tags above the bio, and no controls', async () => {
		api.getPerson.mockResolvedValue(detail(1, tags(2), [bio]));
		const screen = await render(Page);
		await expect.element(screen.getByRole('link', { name: 'tag 1' })).toHaveAttribute('href', '/tags/1');
		await expect.element(screen.getByRole('button', { name: '+ Add tag' })).not.toBeInTheDocument();
		await expect.element(screen.getByRole('button', { name: /Remove tag/ })).not.toBeInTheDocument();
		const block = screen.container.querySelector('#field-bio')!;
		expect(label(screen.container)!.compareDocumentPosition(block) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
	});

	it('keeps the Tags and Bio labels readable over a white banner, on sm and up only', async () => {
		await browserPage.viewport(1280, 800);
		api.getPerson.mockResolvedValue({ ...detail(1, tags(2), [bio]), images: banner });
		const screen = await render(Page);
		await expect.element(screen.getByRole('link', { name: 'tag 1' })).toBeInTheDocument();
		const tagsLabel = label(screen.container)!;
		const labels = [tagsLabel, screen.container.querySelector('#field-bio h3')!];
		const row = tagsLabel.closest('.relative')!;
		for (const l of labels) expect(contrastOverWhite(l, row)).toBeGreaterThanOrEqual(4.5);

		await browserPage.viewport(390, 800);
		for (const l of labels) expect(getComputedStyle(l).backgroundColor).toBe('rgba(0, 0, 0, 0)');
	});

	it('leaves the Tags and Bio labels plain without a banner', async () => {
		await browserPage.viewport(1280, 800);
		api.getPerson.mockResolvedValue(detail(1, tags(2), [bio]));
		const screen = await render(Page);
		await expect.element(screen.getByRole('link', { name: 'tag 1' })).toBeInTheDocument();
		for (const l of [label(screen.container)!, screen.container.querySelector('#field-bio h3')!])
			expect(getComputedStyle(l).backgroundColor).toBe('rgba(0, 0, 0, 0)');
	});

	it('leaves the column out for a visitor when there are no tags and no bio', async () => {
		api.getPerson.mockResolvedValue(detail(1));
		const screen = await render(Page);
		await expect.element(screen.getByRole('heading', { name: 'Person 1' })).toBeInTheDocument();
		expect(label(screen.container)).toBeUndefined();
		expect(screen.container.querySelector('.bg-rule.w-px')).toBeNull();
	});

	it('offers the owner + Add tag with nothing set', async () => {
		activity.effectiveOwner = true;
		api.getPerson.mockResolvedValue(detail(1));
		const screen = await render(Page);
		await expect.element(screen.getByRole('button', { name: '+ Add tag' })).toBeInTheDocument();
		expect(label(screen.container)).toBeDefined();
	});

	it('re-reads the person, not their videos, after a removal', async () => {
		activity.effectiveOwner = true;
		api.getPerson.mockResolvedValueOnce(detail(1, tags(2))).mockResolvedValue(detail(1, tags(1)));
		api.removePersonTag.mockResolvedValue({});
		const screen = await render(Page);
		await screen.getByRole('button', { name: 'Remove tag tag 2' }).click();
		await expect.element(screen.getByRole('link', { name: 'tag 2' })).not.toBeInTheDocument();
		expect(api.removePersonTag).toHaveBeenCalledWith(1, 2);
		expect(api.listMedia).toHaveBeenCalledTimes(1);
	});

	it('drops a reload that lands after moving to another person', async () => {
		activity.effectiveOwner = true;
		let late!: (d: PersonDetailResponse) => void;
		api.getPerson
			.mockResolvedValueOnce(detail(1, tags(2)))
			.mockImplementationOnce(() => new Promise((r) => (late = r)))
			.mockResolvedValue(detail(2, tags(1)));
		api.removePersonTag.mockResolvedValue({});
		const screen = await render(Page);
		await screen.getByRole('button', { name: 'Remove tag tag 2' }).click();
		await vi.waitFor(() => expect(api.getPerson).toHaveBeenCalledTimes(2));
		params.set('id', '2');
		await expect.element(screen.getByRole('heading', { name: 'Person 2' })).toBeInTheDocument();
		late(detail(1, tags(2)));
		await new Promise((r) => setTimeout(r, 50));
		await expect.element(screen.getByRole('heading', { name: 'Person 2' })).toBeInTheDocument();
		await expect.element(screen.getByRole('link', { name: 'tag 2' })).not.toBeInTheDocument();
	});

	it('closes the form and goes back to 8 on another person', async () => {
		activity.effectiveOwner = true;
		api.getPerson.mockImplementation(async (id) => detail(id, tags(10)));
		const screen = await render(Page);
		await screen.getByRole('button', { name: 'Show 2 more tags' }).click();
		await screen.getByRole('button', { name: '+ Add tag' }).click();
		params.set('id', '2');
		await expect.element(screen.getByRole('heading', { name: 'Person 2' })).toBeInTheDocument();
		await expect.element(screen.getByRole('button', { name: '+ Add tag' })).toBeInTheDocument();
		await expect.element(screen.getByRole('button', { name: 'Show 2 more tags' })).toBeInTheDocument();
	});
});
