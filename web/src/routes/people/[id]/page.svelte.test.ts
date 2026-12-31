import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page as browserPage, userEvent } from 'vitest/browser';
import '../../../app.css';
import * as state from '$app/state';
import type { Person, PersonDetailResponse, ResolvedField, Tag } from '#lib/types.ts';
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
		removePersonTag: vi.fn(),
		setPersonTagAlways: vi.fn(),
		addSimilarPerson: vi.fn(),
		removeSimilarPerson: vi.fn(),
		personCard: vi.fn(() => new Promise(() => {})),
		previewTagMapping: vi.fn(),
		saveTagMapping: vi.fn(),
		deleteTagMapping: vi.fn(),
		previewTagMappingDelete: vi.fn(),
		providers: vi.fn(async () => ({ providers: [] })),
		listFieldTargets: vi.fn(async () => []),
		listFieldPromotions: vi.fn(async () => [])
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
// The page's own hooks, so a test can leave it by a link and come back (F101).
type Snapshot = { capture: () => unknown; restore: (v: unknown) => void };
const nav = vi.hoisted(() => ({ before: [] as ((n: unknown) => void)[], snapshot: null as Snapshot | null }));
vi.mock('$app/navigation', () => ({
	goto: vi.fn(),
	afterNavigate: vi.fn(),
	beforeNavigate: (f: (n: unknown) => void) => nav.before.push(f),
	snapshot: (s: Snapshot) => (nav.snapshot = s),
	replaceState: vi.fn(),
	pushState: vi.fn()
}));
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
		await screen.getByRole('button', { name: 'Show 2 more Suggested tags' }).click();
		await screen.getByRole('button', { name: '+ Add tag' }).click();
		params.set('id', '2');
		await expect.element(screen.getByRole('heading', { name: 'Person 2' })).toBeInTheDocument();
		await expect.element(screen.getByRole('button', { name: '+ Add tag' })).toBeInTheDocument();
		await expect.element(screen.getByRole('button', { name: 'Show 2 more Suggested tags' })).toBeInTheDocument();
	});
});

// F99 (testing-strategy §61): the "Similar to" section and its dialog, wired to the page.
// F102 P0-1 (HOLODEX-685, testing-strategy §71): the owner's two groups, a visitor's one list.
describe('/people/[id] Always and Suggested tags (F102)', () => {
	const mixed = () => tags(3).map((t, i) => ({ ...t, always: i === 1 }));
	const lists = (c: HTMLElement) =>
		[...c.querySelectorAll('h4')].map((h) => [
			h.textContent,
			[...(c.querySelector(`[aria-labelledby="${h.id}"]`)?.querySelectorAll('a') ?? [])].map((a) => a.textContent!.trim())
		]);

	it('groups them for the owner, and a move re-reads the person but not their videos', async () => {
		activity.effectiveOwner = true;
		api.getPerson.mockResolvedValueOnce(detail(1, mixed()));
		const screen = await render(Page);
		await expect.element(screen.getByRole('heading', { name: 'Always on their videos' })).toBeInTheDocument();
		expect(lists(screen.container)).toEqual([
			['Always on their videos', ['tag 2']],
			['Suggested for their videos', ['tag 1', 'tag 3']]
		]);
		await vi.waitFor(() => expect(api.listMedia).toHaveBeenCalled());
		const reads = api.listMedia.mock.calls.length;

		api.setPersonTagAlways.mockResolvedValue({ tag: { id: 3, name: 'tag 3', always: true } });
		api.getPerson.mockResolvedValue(detail(1, tags(3).map((t, i) => ({ ...t, always: i > 0 }))));
		await screen.getByRole('button', { name: 'Move tag tag 3' }).click();
		await screen.getByRole('menuitem', { name: /Move to Always/ }).click();
		await expect.element(screen.getByText('“tag 3” is now on all their videos.')).toBeInTheDocument();
		expect(api.setPersonTagAlways).toHaveBeenCalledWith(1, 3, true);
		expect(api.listMedia.mock.calls.length).toBe(reads);
	});

	it('gives a visitor one list, with no labels and no controls', async () => {
		api.getPerson.mockResolvedValue(detail(1, tags(3)));
		const screen = await render(Page);
		await expect.element(screen.getByRole('link', { name: 'tag 1' })).toBeInTheDocument();
		expect(screen.container.querySelector('h4')).toBeNull();
		expect(screen.container.textContent).not.toMatch(/Always|Suggested/);
		await expect.element(screen.getByRole('button', { name: /tag/ })).not.toBeInTheDocument();
	});
});

describe('/people/[id] similar people (F99)', () => {
	const p = (id: number, name: string) => ({ id, ref: `person:${id}`, name, video_count: id }) as Person;
	const june = p(11, 'June Harlow');
	const orla = p(12, 'Orla Keane');
	const tess = p(13, 'Tess Varga');
	const withSimilar = (id: number, ...similar_people: Person[]) => ({ ...detail(id), similar_people }) as PersonDetailResponse;
	const add = { name: '+ Add similar person' };
	const heading = { name: 'Similar to Person 1' };

	beforeEach(async () => {
		await browserPage.viewport(1280, 800);
		api.addSimilarPerson.mockReset();
		api.removeSimilarPerson.mockReset();
	});

	it('shows a visitor the people, above the videos, with no controls', async () => {
		api.getPerson.mockResolvedValue(withSimilar(1, june, orla));
		const screen = await render(Page);
		await expect.element(screen.getByRole('link', { name: /June Harlow/ })).toHaveAttribute('href', '/people/11');
		const section = screen.getByRole('heading', heading).element();
		const videos = screen.container.querySelector('#videos')!;
		expect(section.compareDocumentPosition(videos) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
		await expect.element(screen.getByRole('button', { name: /Remove|Add/ })).not.toBeInTheDocument();
	});

	it('shows a visitor nothing with nobody linked, and the owner only the add control', async () => {
		api.getPerson.mockResolvedValue(withSimilar(1));
		const visitor = await render(Page);
		await expect.element(visitor.getByRole('heading', { name: 'Person 1' })).toBeInTheDocument();
		await expect.element(visitor.getByRole('button', add)).not.toBeInTheDocument();
		await expect.element(visitor.getByRole('heading', heading)).not.toBeInTheDocument();
		visitor.unmount();

		activity.effectiveOwner = true;
		const owner = await render(Page);
		await expect.element(owner.getByRole('button', add)).toBeInTheDocument();
		await expect.element(owner.getByRole('heading', heading)).not.toBeInTheDocument();
	});

	it('keeps the dialog and its search through the first add, then focuses the new add tile', async () => {
		activity.effectiveOwner = true;
		api.getPerson.mockResolvedValue(withSimilar(1));
		api.search.mockResolvedValue({ people: [june, orla] });
		api.addSimilarPerson.mockResolvedValue({ similar_people: [june] });
		const screen = await render(Page);
		await screen.getByRole('button', add).click();
		await screen.getByRole('combobox', { name: 'Search people by name' }).fill('ne');
		await screen.getByRole('option', { name: /June/ }).click();
		expect(api.addSimilarPerson).toHaveBeenCalledWith(1, 11);

		await expect.element(screen.getByRole('option', { name: /June/ })).toHaveTextContent('June Harlow Linked');
		await expect.element(screen.getByRole('combobox', { name: 'Search people by name' })).toHaveValue('ne');
		await expect.element(screen.getByRole('link', { name: /June Harlow/ })).toBeInTheDocument();
		await screen.getByRole('button', { name: 'Close' }).click();
		await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument();
		await expect.element(screen.getByRole('button', { name: 'Add person' })).toHaveFocus();
	});

	it("moves focus to the next tile's ×, then to the add control, as people are removed", async () => {
		activity.effectiveOwner = true;
		api.getPerson.mockResolvedValue(withSimilar(1, june, orla, tess));
		let left = [june, orla, tess];
		api.removeSimilarPerson.mockImplementation(async (_: number, id: number) => {
			left = left.filter((x) => x.id !== id);
			return { similar_people: left };
		});
		const screen = await render(Page);
		const x = (name: string) => screen.getByRole('button', { name: `Remove ${name}` });
		await x('Orla Keane').click();
		await expect.element(x('Tess Varga')).toHaveFocus();
		await x('Tess Varga').click();
		await expect.element(screen.getByRole('button', { name: 'Add person' })).toHaveFocus();
		await x('June Harlow').click();
		await expect.element(screen.getByRole('button', add)).toHaveFocus();
		expect(api.removeSimilarPerson.mock.calls).toEqual([[1, 12], [1, 13], [1, 11]]);
		expect(api.getPerson).toHaveBeenCalledTimes(1);
	});

	it('shows … while removing, and keeps the tile with the reason when it fails', async () => {
		activity.effectiveOwner = true;
		api.getPerson.mockResolvedValue(withSimilar(1, june));
		let fail!: (e: Error) => void;
		api.removeSimilarPerson.mockImplementation(() => new Promise((_, no) => (fail = no)));
		const screen = await render(Page);
		const x = screen.getByRole('button', { name: 'Remove June Harlow' });
		await x.click();
		await expect.element(x).toHaveTextContent('…');
		fail(new Error('Could not reach the server.'));
		await expect.element(screen.getByText('Could not reach the server.')).toHaveClass('text-warn');
		await expect.element(x).toHaveTextContent('×');
		await expect.element(screen.getByRole('link', { name: /June Harlow/ })).toBeInTheDocument();
	});

	it('keeps a new link when an older re-read of the person lands after it', async () => {
		activity.effectiveOwner = true;
		let late!: (d: PersonDetailResponse) => void;
		const before = { ...detail(1, tags(1)), similar_people: [june] };
		api.getPerson.mockResolvedValueOnce(before).mockImplementationOnce(() => new Promise((r) => (late = r)));
		api.removePersonTag.mockResolvedValue({});
		api.removeSimilarPerson.mockResolvedValue({ similar_people: [] });
		const screen = await render(Page);
		await screen.getByRole('button', { name: 'Remove tag tag 1' }).click();
		await vi.waitFor(() => expect(late).toBeDefined());
		await screen.getByRole('button', { name: 'Remove June Harlow' }).click();
		await expect.element(screen.getByRole('button', add)).toBeInTheDocument();
		late({ ...detail(1), similar_people: [june] });
		await expect.element(screen.getByRole('link', { name: 'tag 1' })).not.toBeInTheDocument();
		await expect.element(screen.getByRole('button', add)).toBeInTheDocument();
	});

	it('keeps a link changed while the refresh on open is re-reading the person', async () => {
		activity.effectiveOwner = true;
		let late!: (d: PersonDetailResponse) => void;
		api.getPerson.mockResolvedValueOnce(withSimilar(1, june)).mockImplementationOnce(() => new Promise((r) => (late = r)));
		api.enrichRefreshStale.mockResolvedValue({ refreshed: ['provider-1'] });
		api.removeSimilarPerson.mockResolvedValue({ similar_people: [] });
		const screen = await render(Page);
		await vi.waitFor(() => expect(late).toBeDefined());
		await screen.getByRole('button', { name: 'Remove June Harlow' }).click();
		await expect.element(screen.getByRole('button', add)).toBeInTheDocument();
		late({ ...detail(1, [], [{ ...bio, values: ['New bio.'] }]), similar_people: [june] });
		await expect.element(screen.getByText('New bio.')).toBeInTheDocument();
		await expect.element(screen.getByRole('link', { name: /June Harlow/ })).not.toBeInTheDocument();
	});

	it('stays open while an add is running, so a failure can show', async () => {
		activity.effectiveOwner = true;
		api.getPerson.mockResolvedValue(withSimilar(1));
		api.search.mockResolvedValue({ people: [june] });
		let fail!: (e: Error) => void;
		api.addSimilarPerson.mockImplementation(() => new Promise((_, no) => (fail = no)));
		const screen = await render(Page);
		await screen.getByRole('button', add).click();
		await screen.getByRole('combobox', { name: 'Search people by name' }).fill('june');
		await screen.getByRole('option', { name: /June/ }).click();
		await screen.getByRole('button', { name: 'Close' }).click();
		fail(new Error('person not found'));
		await expect.element(screen.getByText('person not found')).toBeInTheDocument();
		await screen.getByRole('button', { name: 'Close' }).click();
		await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument();
	});

	it.each(['answer', 'failure'])('drops the late %s for a person already left', async (kind) => {
		let late!: { yes: (d: PersonDetailResponse) => void; no: (e: Error) => void };
		api.getPerson.mockImplementation((id) =>
			id === 1 ? Promise.resolve(withSimilar(1, june)) : new Promise((yes, no) => (late = { yes, no }))
		);
		const screen = await render(Page);
		await expect.element(screen.getByRole('heading', heading)).toBeInTheDocument();
		params.set('id', '2');
		await vi.waitFor(() => expect(late).toBeDefined());
		params.set('id', '1');
		await expect.element(screen.getByRole('heading', heading)).toBeInTheDocument();
		if (kind === 'answer') late.yes(withSimilar(2, orla));
		else late.no(new Error('person not found'));
		await new Promise((r) => setTimeout(r, 50));
		await expect.element(screen.getByRole('heading', heading)).toBeInTheDocument();
		await expect.element(screen.getByText('person not found')).not.toBeInTheDocument();
	});

	it('closes the list and the dialog, and drops a late answer, on another person', async () => {
		activity.effectiveOwner = true;
		const many = Array.from({ length: 30 }, (_, i) => p(20 + i, `Extra ${i}`));
		api.getPerson.mockImplementation(async (id) => withSimilar(id, ...(id === 1 ? many : [...many, orla])));
		let late!: (r: { similar_people: Person[] }) => void;
		api.removeSimilarPerson.mockImplementation(() => new Promise((r) => (late = r)));
		const screen = await render(Page);
		await screen.getByRole('button', { name: 'Show all similar people' }).click();
		await screen.getByRole('button', { name: 'Remove Extra 0' }).click();
		await screen.getByRole('button', { name: 'Add person' }).click();
		await expect.element(screen.getByRole('dialog')).toBeInTheDocument();

		params.set('id', '2');
		await expect.element(screen.getByRole('heading', { name: 'Similar to Person 2' })).toBeInTheDocument();
		await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument();
		await expect.element(screen.getByRole('button', { name: 'Show all similar people' })).toBeInTheDocument();
		late({ similar_people: [] });
		await new Promise((r) => setTimeout(r, 50));
		await expect.element(screen.getByRole('link', { name: /Extra 0/ })).toBeInTheDocument();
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

// F100 (testing-strategy §66 N4): the tag mapping pills and their editor, wired to the page.
describe('/people/[id] tag mappings (F100)', () => {
	const row = (canonical: string, label: string, value: string, extra: Partial<ResolvedField> = {}) =>
		({ canonical, label, values: [value], winning_source: 'provider-1', ...extra }) as ResolvedField;
	const resolved = [
		row('home_town', 'Home town', 'Leeds'),
		row('extra_key', 'Extra key', 'Plain', { auto_registered: true, items: [{ value: 'Plain', sources: ['provider-1'] }] }),
		row('not_mappable', 'Not mappable', '1970')
	];
	const field = (field_key: string, value: string) => ({
		field_key,
		values: [{ value, in_force: 0, options: [{ match_kind: 'whole' as const, value, mapping: null }] }]
	});
	const withFields = (id: number) => ({
		...detail(id, undefined, resolved),
		tag_mapping_fields: [field('home_town', 'Leeds'), field('extra_key', 'Plain')]
	});
	const editor = (label: string) => ({ name: `Map ${label} to a tag` });
	const counts = {
		matches: 3,
		more_specific: 0,
		people: 3,
		add: [{ sent: 'yorkshire', id: null, name: 'yorkshire', gain: 3, already: 0, removed: 0, near_miss: null }],
		remove: [],
		outranked: []
	};
	const saved = { mapping: { id: 9, tags: [{ id: 5, name: 'yorkshire', blocked: false, tagged: 3 }] }, changed: 3 };

	async function open() {
		activity.effectiveOwner = true;
		api.getPerson.mockImplementation(async (n) => withFields(n));
		api.previewTagMapping.mockReset().mockResolvedValue(counts);
		api.saveTagMapping.mockReset().mockResolvedValue(saved);
		const screen = await render(Page);
		await screen.getByRole('button', { name: /Details/ }).click();
		return screen;
	}
	async function pickAndSave(screen: Awaited<ReturnType<typeof open>>) {
		await screen.getByRole('button', editor('Home town')).click();
		await screen.getByRole('combobox', { name: 'Add a tag' }).fill('yorkshire');
		await userEvent.keyboard('{Enter}');
		await screen.getByRole('button', { name: 'Save mapping' }).click();
	}

	it('gives a visitor no pill, and the owner one only on rows that can be mapped', async () => {
		api.getPerson.mockResolvedValue(detail(1, undefined, resolved));
		const visitor = await render(Page);
		await visitor.getByRole('button', { name: /Details/ }).click();
		await expect.element(visitor.getByText('Leeds')).toBeInTheDocument();
		await expect.element(visitor.getByRole('button', { name: /to a tag/ })).not.toBeInTheDocument();
		visitor.unmount();

		const owner = await open();
		await expect.element(owner.getByRole('button', editor('Home town'))).toBeInTheDocument();
		await expect.element(owner.getByRole('button', editor('Extra key'))).toBeInTheDocument();
		await expect.element(owner.getByRole('button', editor('Not mappable'))).not.toBeInTheDocument();
	});

	it('keeps one editor open at a time, across rows, other pills and source choices', async () => {
		const screen = await open();
		const forms = () => [...screen.container.querySelectorAll('[role="form"]')].map((f) => f.getAttribute('aria-label') ?? 'other');
		await screen.getByRole('button', editor('Home town')).click();
		await vi.waitFor(() => expect(forms()).toEqual(['Map Home town to a tag']));
		await screen.getByRole('button', editor('Extra key')).click();
		await vi.waitFor(() => expect(forms()).toEqual(['Map Extra key to a tag']));
		await screen.getByRole('button', { name: 'Use Extra key as source for another field' }).click();
		await vi.waitFor(() => expect(forms()).toEqual(['other']));
		await screen.getByRole('button', editor('Home town')).click();
		await vi.waitFor(() => expect(forms()).toEqual(['Map Home town to a tag']));

		const source = screen.getByRole('button', { name: /^Home town — from/ });
		await source.click();
		await vi.waitFor(() => expect(forms()).toEqual([]));
		await expect.element(source).toHaveAttribute('aria-expanded', 'true');
		await screen.getByRole('button', editor('Home town')).click();
		await expect.element(source).toHaveAttribute('aria-expanded', 'false');
		await vi.waitFor(() => expect(forms()).toHaveLength(1));
	});

	it('re-reads the person after a save, says what happened and returns the focus', async () => {
		const screen = await open();
		await pickAndSave(screen);
		await expect.element(screen.getByText('Saved. 3 more people are tagged “yorkshire”.')).toBeInTheDocument();
		expect(api.getPerson).toHaveBeenCalledTimes(2);
		expect(api.listMedia).toHaveBeenCalledTimes(1);
		await expect.element(screen.getByRole('form')).not.toBeInTheDocument();
		await expect.element(screen.getByRole('button', editor('Home town'))).toHaveFocus();
	});

	it('says nothing on this person about a save made on the one before', async () => {
		const screen = await open();
		let land!: (v: unknown) => void;
		api.saveTagMapping.mockImplementation(() => new Promise((r) => (land = r)));
		await pickAndSave(screen);
		await vi.waitFor(() => expect(land).toBeDefined());
		params.set('id', '2');
		await expect.element(screen.getByRole('heading', { name: 'Person 2' })).toBeInTheDocument();
		land(saved);
		await new Promise((r) => setTimeout(r, 50));
		expect(screen.container.textContent).not.toContain('Saved.');
		expect(api.getPerson.mock.calls.map((c) => c[0])).toEqual([1, 2]);
		// And the new person's rows still open.
		await screen.getByRole('button', { name: /Details/ }).click();
		await screen.getByRole('button', editor('Home town')).click();
		await expect.element(screen.getByRole('form')).toBeInTheDocument();
	});
});

// F101 (testing-strategy §69): which values are links, for whom, and coming back to one.
describe('/people/[id] clickable values (F101)', () => {
	const row = (canonical: string, label: string, values: string[], extra: Partial<ResolvedField> = {}) =>
		({ canonical, label, values, filterable: values, winning_source: 'provider-1', ...extra }) as ResolvedField;
	const auto = (values: string[]) => ({ auto_registered: true, items: values.map((value) => ({ value, sources: ['provider-1'] })) });
	const rows = () => [
		row('nationality', 'Nationality', ['British'], { candidates: [{ source: 'provider-1', value: 'British' }, { source: 'provider-2', value: 'French' }] as unknown as ResolvedField['candidates'] }),
		row('birthdate', 'Born', ['1970-01-02'], { filterable: undefined }),
		row('age', 'Age', ['56'], { filterable: undefined, computed: true }),
		row('skills', 'Skills', ['Piano', 'Archery'], { multi: true, ...auto(['Piano', 'Archery']), auto_registered: undefined }),
		row('extra_text', 'Extra text', ['London, England', 'York'], auto(['London, England', 'York'])),
		row('extra_chips', 'Extra chips', ['One', 'https://example.com'], { display: 'chips', ...auto(['One']), filterable: ['One'] })
	];
	const name = (value: string, label: string) => ({ name: `${value}, see everyone with this ${label}`, exact: true });
	const links = (c: HTMLElement) => [...c.querySelectorAll<HTMLAnchorElement>('#person-details-fields a')].map((a) => a.textContent!.trim());
	const details = (screen: { getByRole: (r: 'button', o: object) => ReturnType<typeof browserPage.getByRole> }) => screen.getByRole('button', { name: /Details/ });

	async function open(owner: boolean, resolved = rows()) {
		activity.effectiveOwner = owner;
		nav.before.length = 0;
		api.getPerson.mockResolvedValue(detail(1, undefined, resolved));
		return render(Page);
	}
	/** Leaves by a value's link as the router does, and returns what it saved for Back. */
	function leaveBy(href: string) {
		for (const f of nav.before) f({ to: { url: new URL(href, location.origin) } });
		return nav.snapshot!.capture();
	}

	it.each([true, false])('links every value the server lists, one by one, and no other (owner: %s)', async (owner) => {
		const screen = await open(owner);
		await details(screen).click();
		expect(links(screen.container)).toEqual(['British', 'Piano', 'Archery', 'London, England', 'York', 'One']);
		const british = screen.getByRole('link', name('British', 'Nationality'));
		await expect.element(british).toHaveAttribute('href', '/people?attr=nationality&value=British');
		await expect.element(british).toHaveAttribute('title', 'See everyone with Nationality “British”');
		await expect
			.element(screen.getByRole('link', name('London, England', 'Extra text')))
			.toHaveAttribute('href', '/people?attr=extra_text&value=London%2C+England');
		expect(screen.container.querySelector('[data-field="extra_text"] dd')!.textContent).toBe('London, England, York');
	});

	it('is underlined at rest, and a finger has 24px to hit', async () => {
		const screen = await open(false);
		await details(screen).click();
		for (const a of screen.container.querySelectorAll<HTMLElement>('#person-details-fields a')) {
			const underlined = a.classList.contains('underline') ? a : a.querySelector<HTMLElement>('.underline')!;
			expect(getComputedStyle(underlined).textDecorationLine).toBe('underline');
			expect(getComputedStyle(underlined).textDecorationStyle).toBe('solid');
			expect(a.getBoundingClientRect().height, a.textContent!).toBeGreaterThanOrEqual(24);
		}
	});

	it("keeps the owner's value a link beside open source choices, which are not links", async () => {
		const screen = await open(true);
		await details(screen).click();
		await screen.getByRole('button', { name: /^Nationality — from/ }).click();
		await expect.element(screen.getByRole('radiogroup')).toBeInTheDocument();
		await expect.element(screen.getByRole('link', name('British', 'Nationality'))).toBeInTheDocument();
		expect(screen.container.querySelector('[role="radiogroup"] a')).toBeNull();
	});

	it('shows a dash, not a link, for a value the owner has none of', async () => {
		const screen = await open(true, [row('nationality', 'Nationality', [], { candidates: [{ source: 'provider-1', value: 'French' }] as unknown as ResolvedField['candidates'], filterable: undefined })]);
		await details(screen).click();
		await expect.element(screen.getByText('—', { exact: true })).toBeInTheDocument();
		expect(links(screen.container)).toEqual([]);
	});

	it('comes back to the value, open and focused, without animating', async () => {
		const first = await open(false);
		await details(first).click();
		const saved = leaveBy('/people?attr=extra_text&value=York');
		expect(saved).toBe('?attr=extra_text&value=York');
		first.unmount();

		const back = await open(false);
		nav.snapshot!.restore(saved);
		await expect.element(back.getByRole('link', name('York', 'Extra text'))).toHaveFocus();
		await expect.element(details(back)).toHaveAttribute('aria-expanded', 'true');
		expect(nav.snapshot!.capture()).toBe(saved);
	});

	it('comes back to the value after a reload, but not when the address is opened afresh', async () => {
		const loadedBy = (type: string) => vi.spyOn(performance, 'getEntriesByType').mockReturnValue([{ type }] as never);
		const unload = async (fold: boolean) => {
			const screen = await open(false);
			nav.snapshot!.restore('?attr=extra_text&value=York');
			await expect.element(screen.getByRole('link', name('York', 'Extra text'))).toHaveFocus();
			if (fold) await details(screen).click();
			for (const f of nav.before) f({ type: 'leave', to: null });
			screen.unmount();
		};
		for (const [type, fold, expanded] of [['reload', false, 'true'], ['navigate', false, 'false'], ['reload', true, 'false']] as const) {
			await unload(fold);
			const spy = loadedBy(type);
			const screen = await open(false);
			await expect.element(details(screen)).toHaveAttribute('aria-expanded', expanded);
			if (expanded === 'true') await expect.element(screen.getByRole('link', name('York', 'Extra text'))).toHaveFocus();
			spy.mockRestore();
			screen.unmount();
		}
	});

	it.each([
		['its row', [row('nationality', 'Nationality', ['French'])]],
		['the heading', [row('extra_text', 'Extra text', ['York'], auto(['York']))]]
	])('opens Details at %s when the value has gone, with the focus on its button', async (_, resolved) => {
		const screen = await open(false, resolved);
		nav.snapshot!.restore('?attr=nationality&value=British');
		await expect.element(details(screen)).toHaveFocus();
		await expect.element(details(screen)).toHaveAttribute('aria-expanded', 'true');
	});

	it('starts folded otherwise, and saves nothing for another link or a fold closed again', async () => {
		const screen = await open(false);
		await expect.element(details(screen)).toHaveAttribute('aria-expanded', 'false');
		await details(screen).click();
		expect(leaveBy('/people?attr=nationality&value=British')).not.toBeNull();
		await details(screen).click();
		expect(nav.snapshot!.capture()).toBeNull();
		params.set('id', '2');
		await expect.poll(() => api.getPerson.mock.lastCall![0]).toBe(2);
		await details(screen).click();
		expect(leaveBy('/people?link=linked')).toBeNull(); // nor for the person before
	});
});
