import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { userEvent } from 'vitest/browser';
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
	await render(WritebackFormDialog, {
		fields: Array.isArray(field) ? field : [field],
		videoId: 7,
		filePath: '/media/clip.mkv',
		providers: ['provider-1'],
		onclose: () => {},
		onenqueued: () => {},
		writeback
	});
	return { writeback };
}
const status = (canonical: string) => document.getElementById(`wb-status-${canonical}`)?.textContent?.trim();
const button = (text: string) => [...document.querySelectorAll('button')].find((b) => b.textContent?.trim() === text);
const seg = (key: string) => document.querySelector<HTMLElement>(`[data-seg="${key}"]`)!;

describe('WritebackFormDialog Poster row', () => {
	it('writes a decided upload: Will write, counted in the footer, its token sent unchanged', async () => {
		const { writeback } = await mount(poster());
		const upload = document.querySelector<HTMLElement>('[data-seg="local:upload"]')!;
		expect(upload.getAttribute('aria-checked')).toBe('true');
		expect(status('poster_url')).toBe('Will write');
		const write = button('Write 1 field')!;
		expect(write).toBeTruthy();
		// The `no poster` group for a matched provider with no candidate.
		expect(document.querySelector('[data-tile-group="provider:provider-1"]')?.textContent).toContain('no poster');

		write.click();
		await vi.waitFor(() => expect(writeback).toHaveBeenCalled());
		expect(writeback).toHaveBeenCalledWith(7, {
			decisions: [],
			fields: [{ field: 'poster_url', values: ['local:upload#bb'], source: 'local:upload:poster_url' }]
		});
	});

	it('sends a re-pick and its value together', async () => {
		const { writeback } = await mount(poster());
		document.querySelector<HTMLElement>('[data-seg="local:frame"]')!.click();
		await vi.waitFor(() => expect(document.querySelector('[data-seg="local:frame"]')?.getAttribute('aria-checked')).toBe('true'));
		button('Save and write')!.click();
		await vi.waitFor(() => expect(writeback).toHaveBeenCalledTimes(1));
		expect(writeback).toHaveBeenCalledWith(7, {
			decisions: [{ field: 'poster_url', source: 'local:frame' }],
			fields: [{ field: 'poster_url', values: ['local:frame#aa'], source: 'local:frame:poster_url' }]
		});
	});

	it('shows no upload note and no cover art / in file placeholder', async () => {
		await mount(poster({ candidates: [{ source: 'file', value: '' }, { source: 'local:upload', value: 'local:upload#bb', image_url: IMG }] }));
		const text = document.body.textContent ?? '';
		expect(text).not.toContain('Your uploaded poster stays on the page');
		expect(text).not.toContain('in file');
		expect(document.querySelector('[data-seg=file]')?.textContent).toContain('no cover');
	});

	// testing-strategy §75 W2 (HOLODEX-730).
	const onlyAutomatic = () =>
		poster({
			values: [],
			winning_source: undefined,
			decision: { source: 'file', standing: false },
			in_sync: true,
			candidates: [
				{ source: 'file', value: '' },
				{ source: 'local:automatic', value: 'local:automatic#cc', image_url: IMG }
			]
		});

	it('opens the only image, the automatic one, already picked; Write alone saves and writes it', async () => {
		const { writeback } = await mount(onlyAutomatic());
		expect(seg('local:automatic').getAttribute('aria-checked')).toBe('true');
		expect(status('poster_url')).toBe('Will write');
		expect(document.getElementById('wb-picked-poster_url')?.textContent).toBe('picked for you');
		button('Save and write')!.click();
		await vi.waitFor(() => expect(writeback).toHaveBeenCalledTimes(1));
		expect(writeback).toHaveBeenCalledWith(7, {
			decisions: [{ field: 'poster_url', source: 'local:automatic' }],
			fields: [{ field: 'poster_url', values: ['local:automatic#cc'], source: 'local:automatic:poster_url' }]
		});
	});

	it('writes nothing once the owner picks the file with no cover art instead', async () => {
		const { writeback } = await mount(onlyAutomatic());
		seg('file').click();
		await vi.waitFor(() => expect(status('poster_url')).toBe('Keeps file value'));
		button('Save')!.click();
		await vi.waitFor(() => expect(writeback).toHaveBeenCalledWith(7, { decisions: [{ field: 'poster_url', source: 'file' }], fields: [] }));
	});

	it('opens an undecided poster with no tile chosen, and the first one reachable by Tab', async () => {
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
		expect(document.querySelector('[aria-checked=true]')).toBeNull();
		expect(file.getAttribute('tabindex')).toBe('0');
		expect(file.getAttribute('aria-label')).toBe('Poster from file');
		expect(status('poster_url')).toBe('Not decided');
		expect(document.body.textContent).not.toContain('pending');
		expect([...document.querySelectorAll('img')].every((i) => !i.getAttribute('src')?.startsWith('file#'))).toBe(true);
		const write = button('Write')! as HTMLButtonElement;
		expect(write).toBeTruthy();
		expect(write.disabled).toBe(true);
		expect(writeback).not.toHaveBeenCalled();
	});

	it('says On file for a written local poster, never showing the token', async () => {
		await mount(poster({ in_sync: true }));
		const text = document.body.textContent ?? '';
		expect(status('poster_url')).toBe('On file');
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
		expect(captions()).toEqual(['Nothing to write - Up to date', 'Other values on offer']);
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
	const chip = seg;
	const label = () => document.body.textContent?.includes('picked for you');

	it('opens picked under To write; Write alone saves the decision and writes it', async () => {
		const { writeback } = await mount(studio());
		expect(captions()).toEqual(['To write']);
		expect(label()).toBe(true);
		expect(chip('provider:provider-1').getAttribute('aria-checked')).toBe('true');
		expect(chip('provider:provider-1').getAttribute('aria-label')).not.toContain('pending');
		const described = document.querySelector('[role=radiogroup]')!.getAttribute('aria-describedby')!;
		expect(described.split(' ').map((id) => document.getElementById(id)?.textContent?.trim())).toEqual(['Will write', 'picked for you']);
		button('Save and write')!.click();
		await vi.waitFor(() => expect(writeback).toHaveBeenCalled());
		expect(writeback).toHaveBeenCalledWith(7, { decisions: [{ field: 'studio', source: 'provider:provider-1' }], fields: [{ field: 'studio', values: ['Example Pictures'], source: 'provider-1:studio' }] });
	});

	it('keeps the file as it is when the empty file choice is clicked', async () => {
		const { writeback } = await mount(studio());
		chip('file').click();
		await vi.waitFor(() => expect(button('Save')).toBeTruthy());
		expect(status('studio')).toBe('Keeps file value');
		expect(label()).toBe(false);
		expect(captions()).toEqual(['To write']); // the row stays put
		button('Save')!.click();
		await vi.waitFor(() => expect(writeback).toHaveBeenCalledWith(7, { decisions: [{ field: 'studio', source: 'file' }], fields: [] }));
	});

	// HOLODEX-694: the server names the tag of a field kept empty, so the row must not write an
	// empty value, and changing your mind must write.
	it('shows a field kept empty as matching the file, and writes a source picked there', async () => {
		const { writeback } = await mount(
			studio({ values: [], winning_source: undefined, decision: { source: 'file', standing: true } })
		);
		expect(captions()).toEqual(['Nothing to write - Up to date', 'Other values on offer']);
		expect(document.body.textContent).toContain('→ Publisher');
		expect(document.body.textContent).not.toContain('no file tag for this container');
		expect(status('studio')).toBe('On file');
		chip('provider:provider-1').click();
		await vi.waitFor(() => expect(button('Save and write')).toBeTruthy());
		expect(captions()).toEqual(['Other values on offer']); // no longer nothing to write
		button('Save and write')!.click();
		await vi.waitFor(() => expect(writeback).toHaveBeenCalled());
		expect(writeback).toHaveBeenCalledWith(7, { decisions: [{ field: 'studio', source: 'provider:provider-1' }], fields: [{ field: 'studio', values: ['Example Pictures'], source: 'provider-1:studio' }] });
	});

	it('saves and writes nothing on Cancel', async () => {
		const { writeback } = await mount(studio());
		button('Cancel')!.click();
		expect(writeback).not.toHaveBeenCalled();
	});

	it('picks the provider, not a filename guess that would have won', async () => {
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
		expect(document.querySelector('fieldset')!.getAttribute('aria-describedby')).toBe('wb-status-overview wb-picked-overview');
	});
});

// testing-strategy §62 W2 (HOLODEX-699, docs/design/writeback-one-pick-handoff.md).
describe('WritebackFormDialog one pick', () => {
	const chipIn = (canonical: string, key: string) =>
		document.querySelector<HTMLElement>(`[data-wb-row="${canonical}"] [data-seg="${key}"]`)!;
	const summary = () => document.querySelector('p[aria-live]')?.textContent?.trim();

	it('opens undecided chips and stacked rows with nothing chosen, first choice focused', async () => {
		await mount([
			textField('title', 'Title', { to_decide: true }),
			textField('overview', 'Overview', { to_decide: true, display: 'long_text' })
		]);
		expect(document.querySelector('[aria-checked=true]')).toBeNull();
		expect(document.querySelector('input[type=radio]:checked')).toBeNull();
		expect(status('title')).toBe('Not decided');
		expect(status('overview')).toBe('Not decided');
		expect(document.body.textContent).not.toContain('pending');
		expect(document.body.textContent).not.toContain('matches the file');
		expect(document.activeElement).toBe(chipIn('title', 'file'));
		expect((button('Write') as HTMLButtonElement).disabled).toBe(true);
	});

	it('decides and selects with one click each, then sends one request, leaving an untouched row out', async () => {
		const { writeback } = await mount([
			textField('title', 'Title', { to_decide: true }),
			textField('studio', 'Studio', { to_decide: true }),
			textField('director', 'Director', { to_decide: true, write_target: undefined }),
			textField('collection', 'Collection', { to_decide: true })
		]);
		chipIn('title', 'provider:provider-1').click();
		chipIn('studio', 'file').click();
		chipIn('director', 'provider:provider-1').click();
		await vi.waitFor(() => expect(summary()).toBe('1 to the file, 1 kept as is, 1 in Holodex only'));
		expect(['title', 'studio', 'director', 'collection'].map(status)).toEqual([
			'Will write',
			'Keeps file value',
			'Holodex only',
			'Not decided'
		]);
		expect(writeback).not.toHaveBeenCalled();
		button('Save and write')!.click();
		await vi.waitFor(() => expect(writeback).toHaveBeenCalledTimes(1));
		const [, req] = writeback.mock.calls[0] as unknown as [number, { decisions: { field: string }[]; fields: unknown[] }];
		expect([...req.decisions].sort((a, b) => a.field.localeCompare(b.field))).toEqual([
			{ field: 'director', source: 'provider:provider-1' },
			{ field: 'studio', source: 'file' },
			{ field: 'title', source: 'provider:provider-1' }
		]);
		expect(req.fields).toEqual([{ field: 'title', values: ['Provider Value'], source: 'provider-1:title' }]);
	});

	it('follows Custom as it is typed, and Escape puts the choice back', async () => {
		await mount(textField('title', 'Title', { to_decide: true }));
		seg('custom').click();
		const input = await vi.waitFor(() => {
			const el = document.querySelector<HTMLInputElement>('[data-wb-row=title] input');
			if (!el) throw new Error('no input');
			return el;
		});
		await userEvent.fill(input, '');
		await vi.waitFor(() => expect(status('title')).toBe('Type a value'));
		expect((button('Write') as HTMLButtonElement).disabled).toBe(true);
		await userEvent.fill(input, 'Mine');
		await vi.waitFor(() => expect(status('title')).toBe('Will write'));
		expect(button('Save and write')).toBeTruthy();
		await userEvent.keyboard('{Escape}');
		await vi.waitFor(() => expect(status('title')).toBe('Not decided'));
		expect((button('Write') as HTMLButtonElement).disabled).toBe(true);
	});

	it('keeps the picks and says why when nothing was saved', async () => {
		const { writeback } = await mount(textField('title', 'Title', { to_decide: true }));
		writeback.mockRejectedValueOnce(new Error('already matches another video: Harbor Light'));
		seg('provider:provider-1').click();
		await vi.waitFor(() => expect(button('Save and write')).toBeTruthy());
		button('Save and write')!.click();
		await vi.waitFor(() => expect(summary()).toContain('Harbor Light'));
		expect(seg('provider:provider-1').getAttribute('aria-checked')).toBe('true');
		expect((button('Save and write') as HTMLButtonElement).disabled).toBe(false);
	});
});
