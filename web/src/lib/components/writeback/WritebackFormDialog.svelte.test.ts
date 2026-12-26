import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import type { ResolvedField } from '#lib/types.ts';
import WritebackFormDialog from './WritebackFormDialog.svelte';

// F85 testing-strategy §37.4 W5: the Poster row is a cockpit row, and the old upload note and
// `cover art / in file` placeholder are gone.

const IMG = 'data:image/gif;base64,R0lGODlhAQABAAAAACw=';

function poster(over: Partial<ResolvedField> = {}): ResolvedField {
	return {
		canonical: 'poster_url',
		label: 'Poster',
		display: 'image_url',
		values: ['local:upload#bb'],
		winning_source: 'local:upload:poster_url',
		decision: { source: 'local:upload', standing: true },
		in_sync: false,
		write_target: 'cover.jpg',
		candidates: [
			{ source: 'file', value: '', image_url: IMG },
			{ source: 'local:frame', value: 'local:frame#aa', image_url: IMG, frame_at: 12 },
			{ source: 'local:upload', value: 'local:upload#bb', image_url: IMG }
		],
		...over
	};
}

async function mount(field: ResolvedField | ResolvedField[]) {
	const writeback = vi.fn(async () => ({}));
	const decide = vi.fn(async () => ({}));
	await render(WritebackFormDialog, {
		fields: Array.isArray(field) ? field : [field],
		videoId: 7,
		filePath: '/media/clip.mkv',
		providers: ['provider-1'],
		onclose: () => {},
		onenqueued: () => {},
		writeback,
		decide
	});
	return { writeback, decide };
}

describe('WritebackFormDialog Poster row', () => {
	it('writes a decided upload: ↧, counted in the footer, its token sent unchanged', async () => {
		const { writeback, decide } = await mount(poster());
		const upload = document.querySelector<HTMLElement>('[data-seg="local:upload"]')!;
		expect(upload.getAttribute('aria-checked')).toBe('true');
		expect([...document.querySelectorAll('svg title')].map((t) => t.textContent)).toContain('Will be written to the file');
		const write = [...document.querySelectorAll('button')].find((b) => b.textContent?.includes('Write 1 field to file'))!;
		expect(write).toBeTruthy();
		// The `no poster` group for a matched provider with no candidate.
		expect(document.querySelector('[data-tile-group="provider:provider-1"]')?.textContent).toContain('no poster');

		write.click();
		await vi.waitFor(() => expect(writeback).toHaveBeenCalled());
		expect(decide).not.toHaveBeenCalled();
		expect(writeback).toHaveBeenCalledWith(7, {
			fields: [{ field: 'poster_url', values: ['local:upload#bb'], source: 'local:upload:poster_url' }]
		});
	});

	it('decides a re-pick before writing it', async () => {
		const { writeback, decide } = await mount(poster());
		document.querySelector<HTMLElement>('[data-seg="local:frame"]')!.click();
		await vi.waitFor(() => expect(document.querySelector('[data-seg="local:frame"]')?.getAttribute('aria-checked')).toBe('true'));
		[...document.querySelectorAll('button')].find((b) => b.textContent?.includes('Write 1 field'))!.click();
		await vi.waitFor(() => expect(writeback).toHaveBeenCalled());
		expect(decide).toHaveBeenCalledWith('poster_url', 'local:frame', undefined);
	});

	it('shows no upload note and no cover art / in file placeholder', async () => {
		await mount(poster({ candidates: [{ source: 'file', value: '' }, { source: 'local:upload', value: 'local:upload#bb', image_url: IMG }] }));
		const text = document.body.textContent ?? '';
		expect(text).not.toContain('Your uploaded poster stays on the page');
		expect(text).not.toContain('in file');
		expect(document.querySelector('[data-seg=file]')?.textContent).toContain('no cover');
	});

	it('opens an undecided poster on a file with cover art as ·file, in sync (backend 8eb96dba)', async () => {
		const { writeback } = await mount(
			poster({
				values: ['file#ff'],
				winning_source: 'file:poster_url',
				decision: { source: 'file', standing: false },
				in_sync: true,
				candidates: [
					{ source: 'file', value: 'file#ff', image_url: IMG },
					{ source: 'provider:provider-1', provider: 'provider-1', value: IMG }
				]
			})
		);
		const file = document.querySelector('[data-seg=file]')!;
		expect(file.getAttribute('aria-checked')).toBe('true');
		expect(file.getAttribute('aria-label')).toBe('Poster from file');
		expect(document.body.textContent).toContain('file poster');
		expect(document.body.textContent).toContain('— matches the file');
		expect(document.body.textContent).not.toContain('pending');
		expect([...document.querySelectorAll('img')].every((i) => !i.getAttribute('src')?.startsWith('file#'))).toBe(true);
		const write = [...document.querySelectorAll('button')].find((b) => b.textContent?.includes('Write 0 fields'))!;
		expect(write).toBeTruthy();
		expect(write.disabled).toBe(true);
		expect(writeback).not.toHaveBeenCalled();
	});

	it('collapses a written local poster to = with its tile image, never the token', async () => {
		await mount(poster({ in_sync: true }));
		const text = document.body.textContent ?? '';
		expect(text).toContain('— matches the file');
		expect(text).toContain('upload poster');
		expect(text).not.toContain('local:upload#');
		expect([...document.querySelectorAll('img')].every((i) => !i.getAttribute('src')?.startsWith('local:'))).toBe(true);
	});
});

// testing-strategy §45 W5 (HOLODEX-675, F91 P0-8/P0-9): the dialog's groups and their words.
function textField(canonical: string, label: string, over: Partial<ResolvedField> = {}): ResolvedField {
	return {
		canonical,
		label,
		values: ['File Value'],
		winning_source: `file:${label}`,
		decision: { source: 'file', standing: false },
		in_sync: true,
		write_target: label,
		candidates: [
			{ source: 'file', value: 'File Value' },
			{ source: 'provider:provider-1', provider: 'provider-1', value: 'Provider Value' }
		],
		...over
	};
}

// The caption text of each group, in page order.
const captions = () =>
	[...document.querySelectorAll('p.text-xs.text-muted')]
		.map((p) => p.textContent?.trim() ?? '')
		.filter((t) => /^(To write|To decide|Other values on offer|Nothing to write)/.test(t));

describe('WritebackFormDialog groups', () => {
	it('groups To write, To decide · N and Other values on offer, in that order', async () => {
		await mount([
			textField('director', 'Director', {
				values: ['Provider Value'],
				winning_source: 'provider-1:director',
				decision: { source: 'provider:provider-1', standing: true },
				in_sync: false
			}),
			textField('title', 'Title', { to_decide: true }),
			poster({ decision: { source: 'file', standing: false }, in_sync: true })
		]);
		expect(captions()).toEqual(['To write', 'To decide · 1', 'Other values on offer']);
		expect(document.body.textContent).not.toContain('Not yet decided');
	});

	it('says nothing is left to write, and shows no To decide group for a settled video', async () => {
		await mount(textField('title', 'Title'));
		expect(captions()).toEqual(['Nothing to write — the file has every value you picked.', 'Other values on offer']);
	});
});

// testing-strategy §59 W3 (HOLODEX-693, docs/design/writeback-preselect-empty-handoff.md).
describe('WritebackFormDialog fields the file is missing', () => {
	const studio = (over: Partial<ResolvedField> = {}): ResolvedField => ({
		canonical: 'studio',
		label: 'Studio',
		values: ['Example Pictures'],
		winning_source: 'provider-1:studio',
		decision: { source: 'provider:provider-1', standing: false },
		in_sync: true,
		write_target: 'Publisher',
		candidates: [
			{ source: 'file', value: '' },
			{ source: 'provider:provider-1', provider: 'provider-1', value: 'Example Pictures' }
		],
		...over
	});
	const chip = (key: string) => document.querySelector<HTMLElement>(`[data-seg="${key}"]`)!;
	const button = (text: string) => [...document.querySelectorAll('button')].find((b) => b.textContent?.includes(text));
	const label = () => document.body.textContent?.includes('picked for you');

	it('opens picked under To write; Write alone saves the decision and writes it', async () => {
		const { writeback, decide } = await mount(studio());
		expect(captions()).toEqual(['To write']);
		expect(label()).toBe(true);
		expect(chip('provider:provider-1').getAttribute('aria-checked')).toBe('true');
		expect(chip('provider:provider-1').getAttribute('aria-label')).not.toContain('pending');
		const described = document.querySelector('[role=radiogroup]')!.getAttribute('aria-describedby')!;
		expect(document.getElementById(described)?.textContent).toBe('picked for you');
		expect(decide).not.toHaveBeenCalled();
		button('Write 1 field to file')!.click();
		await vi.waitFor(() => expect(writeback).toHaveBeenCalled());
		expect(decide).toHaveBeenCalledWith('studio', 'provider:provider-1', undefined);
		expect(writeback).toHaveBeenCalledWith(7, { fields: [{ field: 'studio', values: ['Example Pictures'], source: 'provider-1:studio' }] });
	});

	it('keeps the file as it is when the empty file choice is clicked', async () => {
		const { writeback, decide } = await mount(studio());
		chip('file').click();
		await vi.waitFor(() => expect(button('Save 1 decision')).toBeTruthy());
		expect(label()).toBe(false);
		expect(captions()).toEqual(['To write']); // the row stays put
		button('Save 1 decision')!.click();
		await vi.waitFor(() => expect(decide).toHaveBeenCalledWith('studio', 'file', undefined));
		expect(writeback).not.toHaveBeenCalled();
	});

	// HOLODEX-694: the server names the tag of a field kept empty, so the row must not write an
	// empty value, and changing your mind must write.
	it('shows a field kept empty as matching the file, and writes a source picked there', async () => {
		const { writeback, decide } = await mount(
			studio({ values: [], winning_source: undefined, decision: { source: 'file', standing: true } })
		);
		expect(captions()).toEqual(['Nothing to write — the file has every value you picked.', 'Other values on offer']);
		expect(document.body.textContent).toContain('→ Publisher');
		expect(document.body.textContent).not.toContain('no file tag for this container');
		expect(document.body.textContent).toContain('matches the file');
		chip('provider:provider-1').click();
		await vi.waitFor(() => expect(button('Write 1 field to file')).toBeTruthy());
		button('Write 1 field to file')!.click();
		await vi.waitFor(() => expect(writeback).toHaveBeenCalled());
		expect(decide).toHaveBeenCalledWith('studio', 'provider:provider-1', undefined);
		expect(writeback).toHaveBeenCalledWith(7, { fields: [{ field: 'studio', values: ['Example Pictures'], source: 'provider-1:studio' }] });
	});

	it('saves and writes nothing on Cancel', async () => {
		const { writeback, decide } = await mount(studio());
		button('Cancel')!.click();
		expect(decide).not.toHaveBeenCalled();
		expect(writeback).not.toHaveBeenCalled();
	});

	it('names the provider in the header when a filename guess would have won', async () => {
		await mount(
			studio({
				values: ['Guess'],
				winning_source: 'filename:studio',
				decision: { source: 'provider:filename', standing: false },
				candidates: [
					{ source: 'file', value: '' },
					{ source: 'provider:filename', provider: 'filename', value: 'Guess' },
					{ source: 'provider:provider-1', provider: 'provider-1', value: 'Example Pictures' }
				]
			})
		);
		expect(chip('provider:provider-1').getAttribute('aria-checked')).toBe('true');
		const header = [...document.querySelectorAll('span')].find((s) => s.textContent === 'Studio')!.parentElement!;
		expect(header.textContent).toContain('·provider-1');
		expect(header.textContent).not.toContain('filename');
	});

	it('lists picked rows after the ones the owner decided', async () => {
		await mount([
			studio(),
			textField('director', 'Director', {
				values: ['Provider Value'],
				winning_source: 'provider-1:director',
				decision: { source: 'provider:provider-1', standing: true },
				in_sync: false
			})
		]);
		const names = [...document.querySelectorAll('[role=radiogroup]')].map((g) => g.getAttribute('aria-label'));
		expect(names).toEqual(['Source of truth for Director', 'Source of truth for Studio']);
	});

	it('describes a stacked chooser too', async () => {
		await mount(studio({ canonical: 'overview', label: 'Overview', display: 'long_text' }));
		const id = document.querySelector('fieldset')!.getAttribute('aria-describedby')!;
		expect(document.getElementById(id)?.textContent).toBe('picked for you');
	});
});
