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
		personImageURL: vi.fn(() => 'data:,'),
		getPerson: vi.fn<(id: number) => Promise<PersonDetailResponse>>(),
		listMedia: vi.fn(),
		listFilms: vi.fn(),
		enrichSources: vi.fn(),
		enrichRefreshStale: vi.fn<(id: number) => Promise<{ refreshed: string[] }>>(),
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
vi.mock('#lib/activity.svelte.ts', async () => {
	// Reactive, so a test can turn Owner view on and off under a mounted page.
	const { SvelteMap } = await import('svelte/reactivity');
	const owner = new SvelteMap([['on', activity.effectiveOwner]]);
	Object.defineProperty(activity, 'effectiveOwner', {
		get: () => owner.get('on'),
		set: (v: boolean) => owner.set('on', v)
	});
	return { activity };
});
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

beforeEach(() => {
	params.set('id', '1');
	activity.effectiveOwner = false;
	api.getPerson.mockReset();
	api.listMedia.mockReset();
	api.listMedia.mockResolvedValue({ items: [], total: 0 });
	api.listFilms.mockResolvedValue({ items: [], total: 0 });
	api.enrichSources.mockResolvedValue({ sources: [] });
	api.enrichRefreshStale.mockReset();
	api.enrichRefreshStale.mockResolvedValue({ refreshed: [] });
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

	it("paints the banner's fade over the photo, under the header row", async () => {
		// The parallax transform is what once lifted the photo over the fade.
		expect(matchMedia('(prefers-reduced-motion: no-preference)').matches).toBe(true);
		await browserPage.viewport(1280, 800);
		const white = "<svg xmlns='http://www.w3.org/2000/svg' width='8' height='3'><rect width='8' height='3' fill='white'/></svg>";
		api.personImageURL.mockReturnValue(`data:image/svg+xml,${encodeURIComponent(white)}`);
		const images = { roles: { banner: { present: true, version: 1 } }, gallery: [] };
		api.getPerson.mockResolvedValue({ ...detail(1, tags(2)), images });
		const screen = await render(Page);
		await vi.waitFor(() => expect(screen.container.querySelector('.portrait-frame--banner > .is-loaded')).not.toBeNull());
		await new Promise((r) => setTimeout(r, 300)); // the photo's 0.18s fade-in

		const shot = await browserPage.screenshot({ element: document.body, base64: true, save: false });
		const bitmap = await createImageBitmap(await (await fetch(`data:image/png;base64,${shot}`)).blob());
		const ctx = new OffscreenCanvas(bitmap.width, bitmap.height).getContext('2d')!;
		ctx.drawImage(bitmap, 0, 0);
		const body = document.body.getBoundingClientRect();
		const scale = bitmap.width / body.width;
		const pixel = (x: number, y: number) =>
			[...ctx.getImageData(Math.round((x - body.x) * scale), Math.round((y - body.y) * scale), 1, 1).data].slice(0, 3);

		const banner = screen.container.querySelector('.portrait-frame--banner')!.getBoundingClientRect();
		const row = label(screen.container)!.closest('.relative')!.getBoundingClientRect();
		const headshot = screen.container.querySelector('#field-photo-upload img')!.getBoundingClientRect();
		const x = banner.right - 40;
		expect(pixel(x, banner.top + 20)).toEqual([255, 255, 255]);
		expect(row.top).toBeLessThan(banner.bottom);
		expect(Math.max(...pixel(x, row.top - 4))).toBeLessThan(20); // --bg, just above the row's panel
		expect(Math.max(...pixel(x, row.top + 4))).toBeLessThan(20);
		expect(headshot.top + 4).toBeLessThan(banner.bottom);
		expect(pixel(headshot.left + 20, headshot.top + 4)).toEqual([255, 255, 255]);

		// A phone's banner is about as tall as the fade, and no text overlaps it: no fade there.
		await browserPage.viewport(390, 800);
		expect(getComputedStyle(screen.container.querySelector('.portrait-frame--banner')!, '::before').content).toBe('none');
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

describe('/people/[id] refresh on open (F22.6c)', () => {
	const withBio = (id: number, text: string) => detail(id, [], [{ ...bio, values: [text] }]);
	const settle = () => new Promise((r) => setTimeout(r, 50));
	const deferred = <T,>() => {
		let resolve!: (v: T) => void;
		const promise = new Promise<T>((r) => (resolve = r));
		return { promise, resolve };
	};

	it('shows the saved data first, then updates it in place, once', async () => {
		activity.effectiveOwner = true;
		const refresh = deferred<{ refreshed: string[] }>();
		api.getPerson.mockResolvedValueOnce(withBio(1, 'Saved bio.')).mockResolvedValue(withBio(1, 'New bio.'));
		api.enrichRefreshStale.mockReturnValue(refresh.promise);
		const screen = await render(Page);
		await expect.element(screen.getByText('Saved bio.')).toBeInTheDocument();
		await vi.waitFor(() => expect(api.enrichRefreshStale).toHaveBeenCalledWith(1));
		refresh.resolve({ refreshed: ['provider-1'] });
		await expect.element(screen.getByText('New bio.')).toBeInTheDocument();
		await settle();
		expect(api.enrichRefreshStale).toHaveBeenCalledTimes(1);
		expect(api.getPerson).toHaveBeenCalledTimes(2);
		expect(api.listMedia).toHaveBeenCalledTimes(1);
	});

	it('re-reads nothing when nothing was refreshed', async () => {
		activity.effectiveOwner = true;
		api.getPerson.mockResolvedValue(detail(1));
		await render(Page);
		await vi.waitFor(() => expect(api.enrichRefreshStale).toHaveBeenCalledTimes(1));
		await settle();
		expect(api.getPerson).toHaveBeenCalledTimes(1);
	});

	it('never asks for a visitor, and asks once however often Owner view is toggled', async () => {
		api.getPerson.mockResolvedValue(detail(1));
		const screen = await render(Page);
		await expect.element(screen.getByRole('heading', { name: 'Person 1' })).toBeInTheDocument();
		await settle();
		expect(api.enrichRefreshStale).not.toHaveBeenCalled();
		for (const on of [true, false, true]) {
			activity.effectiveOwner = on;
			await settle();
		}
		expect(api.enrichRefreshStale).toHaveBeenCalledTimes(1);
	});

	it('keeps the saved data and shows no error when it fails', async () => {
		activity.effectiveOwner = true;
		api.getPerson.mockResolvedValue(withBio(1, 'Saved bio.'));
		api.enrichRefreshStale.mockRejectedValue(new Error('provider exploded'));
		const screen = await render(Page);
		await vi.waitFor(() => expect(api.enrichRefreshStale).toHaveBeenCalledTimes(1));
		await settle();
		await expect.element(screen.getByText('Saved bio.')).toBeInTheDocument();
		await expect.element(screen.getByText(/provider exploded/)).not.toBeInTheDocument();
		expect(screen.container.querySelector('[role="alert"]')).toBeNull();
		expect(api.enrichRefreshStale).toHaveBeenCalledTimes(1);
	});

	it("drops a refresh that finishes on another person's page, and asks again on return", async () => {
		activity.effectiveOwner = true;
		const first = deferred<{ refreshed: string[] }>();
		api.getPerson.mockImplementation(async (id) => detail(id));
		api.enrichRefreshStale.mockReturnValueOnce(first.promise);
		const screen = await render(Page);
		await vi.waitFor(() => expect(api.enrichRefreshStale).toHaveBeenCalledWith(1));
		params.set('id', '2');
		await expect.element(screen.getByRole('heading', { name: 'Person 2' })).toBeInTheDocument();
		await vi.waitFor(() => expect(api.enrichRefreshStale).toHaveBeenLastCalledWith(2));
		first.resolve({ refreshed: ['provider-1'] });
		await settle();
		expect(api.getPerson.mock.calls).toEqual([[1], [2]]);
		await expect.element(screen.getByRole('heading', { name: 'Person 2' })).toBeInTheDocument();
		params.set('id', '1');
		await vi.waitFor(() => expect(api.enrichRefreshStale.mock.calls).toEqual([[1], [2], [1]]));
	});

	it("doesn't put back older values when an owner's change is re-read first", async () => {
		activity.effectiveOwner = true;
		const stale = deferred<PersonDetailResponse>();
		api.getPerson
			.mockResolvedValueOnce(detail(1, tags(2)))
			.mockReturnValueOnce(stale.promise)
			.mockResolvedValue(detail(1, tags(1)));
		api.enrichRefreshStale.mockResolvedValue({ refreshed: ['provider-1'] });
		api.removePersonTag.mockResolvedValue({});
		const screen = await render(Page);
		await vi.waitFor(() => expect(api.getPerson).toHaveBeenCalledTimes(2));
		await screen.getByRole('button', { name: 'Remove tag tag 2' }).click();
		await expect.element(screen.getByRole('link', { name: 'tag 2' })).not.toBeInTheDocument();
		stale.resolve(detail(1, tags(2)));
		await settle();
		await expect.element(screen.getByRole('link', { name: 'tag 2' })).not.toBeInTheDocument();
	});

	it("still shows an owner's change when the refresh's later re-read fails", async () => {
		activity.effectiveOwner = true;
		const refresh = deferred<{ refreshed: string[] }>();
		const edited = deferred<PersonDetailResponse>();
		api.getPerson
			.mockResolvedValueOnce(detail(1, tags(2)))
			.mockReturnValueOnce(edited.promise)
			.mockRejectedValue(new Error('offline'));
		api.enrichRefreshStale.mockReturnValue(refresh.promise);
		api.removePersonTag.mockResolvedValue({});
		const screen = await render(Page);
		await screen.getByRole('button', { name: 'Remove tag tag 2' }).click();
		await vi.waitFor(() => expect(api.getPerson).toHaveBeenCalledTimes(2));
		refresh.resolve({ refreshed: ['provider-1'] });
		await vi.waitFor(() => expect(api.getPerson).toHaveBeenCalledTimes(3));
		await settle();
		edited.resolve(detail(1, tags(1)));
		await expect.element(screen.getByRole('link', { name: 'tag 2' })).not.toBeInTheDocument();
	});
});
