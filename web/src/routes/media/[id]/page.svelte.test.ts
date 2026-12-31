import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import type { ActorTag, MediaDetailResponse, Tag } from '#lib/types.ts';
import Page from './+page.svelte';

// F102 (HOLODEX-685, testing-strategy §71): the video page's Tags section, over a server that
// really moves a tag between its lists.
const { api, activity } = vi.hoisted(() => {
	const fns: Record<string, ReturnType<typeof vi.fn>> = {};
	return {
		// Whatever else the page reads on load answers with nothing.
		api: new Proxy(fns, { get: (t, k: string) => (t[k] ??= vi.fn(k.endsWith('URL') ? () => 'data:,' : async () => ({}))) }),
		activity: { data: null, caps: null, error: '', loading: false, effectiveOwner: true, needToken: false, start: () => {}, stop: () => {} }
	};
});
vi.mock('#lib/api.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/api.ts')>()),
	api
}));
vi.mock('#lib/activity.svelte.ts', () => ({ activity }));
vi.mock('$app/state', () => ({ page: { params: { id: '3' }, url: new URL('http://localhost/media/3'), state: {} } }));
vi.mock('$app/navigation', () => ({
	goto: vi.fn(),
	afterNavigate: vi.fn(),
	beforeNavigate: vi.fn(),
	snapshot: vi.fn(),
	replaceState: vi.fn(),
	pushState: vi.fn()
}));

const mara = { id: 1, name: 'Mara Ellison' };
const british = { id: 5, name: 'british', source: 'person', from_people: [mara], written: true, on_file: false } as Tag;
const heist = { id: 6, name: 'heist', source: 'manual', written: true, on_file: true } as Tag;
const hair: ActorTag = { id: 7, name: 'brown hair', people: [mara], on_file: false };

let tags: Tag[];
let suggested: ActorTag[];
let off: ActorTag[];

const detail = () =>
	({
		video: { id: 3, ref: 'video:3', title: 'The Long Con', people: [{ ...mara, role: 'actor' }], tags },
		person_file_tags: [],
		...(activity.effectiveOwner ? { tag_suggestions: suggested, tags_off: off } : {})
	}) as unknown as MediaDetailResponse;

beforeEach(() => {
	activity.effectiveOwner = true;
	tags = [british, heist];
	suggested = [hair];
	off = [];
	api.getMedia = vi.fn(async () => detail());
	api.addVideoTag = vi.fn(async (_: number, name: string) => {
		const t = { id: 7, name, source: 'manual', written: true, on_file: false } as Tag;
		tags = [...tags, t];
		suggested = suggested.filter((s) => s.name !== name);
		return { tag: t };
	});
	api.removeVideoTag = vi.fn(async (_: number, id: number) => {
		if (tags.some((t) => t.id === id && t.from_people)) off = [{ id, name: 'british', people: [mara], on_file: false }];
		tags = tags.filter((t) => t.id !== id);
		suggested = suggested.filter((s) => s.id !== id);
	});
	api.restoreVideoTag = vi.fn(async () => {
		tags = [british, ...tags];
		off = [];
	});
});

const section = (c: HTMLElement) => c.querySelector<HTMLElement>('#field-genres')!;
const labels = (c: HTMLElement) => [...section(c).querySelectorAll('h3')].map((h) => h.textContent);

describe('/media/[id] tags from actors (F102)', () => {
	it('adds a suggestion, takes an Always tag off, and puts it back', async () => {
		const screen = await render(Page);
		const addTag = screen.getByRole('button', { name: '+ Add tag' });
		await screen.getByRole('button', { name: 'Add brown hair to this video' }).click();
		await expect.element(screen.getByRole('button', { name: 'Remove tag brown hair' })).toBeInTheDocument();
		expect(api.addVideoTag).toHaveBeenCalledWith(3, 'brown hair');
		await expect.element(addTag).toHaveFocus();
		expect(labels(screen.container)).toEqual([]);

		await screen.getByRole('button', { name: 'Take british off this video only' }).click();
		const back = screen.getByRole('button', { name: 'Put british back on this video' });
		await expect.element(back).toBeInTheDocument();
		expect(labels(screen.container)).toEqual(['Not on this video']);
		expect(section(screen.container).querySelector('[aria-live]')!.textContent).toBe('british is off this video');

		await back.click();
		await expect.element(screen.getByRole('button', { name: 'Take british off this video only' })).toBeInTheDocument();
		expect(api.restoreVideoTag).toHaveBeenCalledWith(3, 5);
		expect(labels(screen.container)).toEqual([]);
		await expect.element(addTag).toHaveFocus();
	});

	it('dismisses a suggestion', async () => {
		const screen = await render(Page);
		await screen.getByRole('button', { name: "Don't suggest brown hair for this video" }).click();
		await vi.waitFor(() => expect(labels(screen.container)).toEqual([]));
		expect(api.removeVideoTag).toHaveBeenCalledWith(3, 7);
		expect(api.addVideoTag).not.toHaveBeenCalled();
	});

	it('disables every tag control during a change, and says why one failed', async () => {
		off = [{ id: 8, name: 'comedian', people: [mara], on_file: false }];
		const screen = await render(Page);
		await expect.element(screen.getByRole('button', { name: 'Add brown hair to this video' })).toBeInTheDocument();
		let fail!: (e: Error) => void;
		api.restoreVideoTag.mockImplementationOnce(() => new Promise((_, reject) => (fail = reject)));
		await screen.getByRole('button', { name: 'Put comedian back on this video' }).click();
		const buttons = [...section(screen.container).querySelectorAll('button')];
		expect(buttons.length).toBe(6);
		await vi.waitFor(() => expect(buttons.every((b) => b.disabled)).toBe(true));
		fail(new Error('no connection'));
		await vi.waitFor(() => expect(buttons.every((b) => !b.disabled)).toBe(true));
		expect(section(screen.container).textContent).toContain('no connection');
	});

	it('gives a visitor plain chips and no other block', async () => {
		activity.effectiveOwner = false;
		tags = [{ id: 5, name: 'british' }, { id: 6, name: 'heist' }] as Tag[];
		const screen = await render(Page);
		await expect.element(screen.getByRole('link', { name: 'british' })).toBeInTheDocument();
		const s = section(screen.container);
		expect(s.querySelector('button, svg, h3')).toBeNull();
		expect([...s.querySelectorAll('a')].map((a) => a.textContent!.trim())).toEqual(['british', 'heist']);
	});
});
