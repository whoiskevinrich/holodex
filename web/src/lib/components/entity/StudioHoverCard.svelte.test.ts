import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import type { StudioCard } from '#lib/types.ts';
import StudioHoverCard from './StudioHoverCard.svelte';

// F94 §46 W2: the card shows only facts the studio has; provider chips are real links to
// the server-built url. The provider directory is stubbed so no request leaves the test.
vi.mock('#lib/providers.svelte.ts', () => ({
	providers: { load: async () => {}, iconUrl: () => undefined }
}));

const full: StudioCard = {
	id: 7,
	ref: 'studio:7',
	name: 'Northlight Pictures',
	video_count: 27,
	film_count: 3,
	aliases: ['Northlight', 'NLP', 'North Light', 'NL Films'],
	external_links: [
		{ provider: 'provider-1', label: 'Provider One', url: 'https://provider-1.example/company/7' },
		{ provider: 'provider-2', label: 'Provider Two' }
	]
};

const mount = (card: StudioCard | null, name = 'Northlight Pictures') =>
	render(StudioHoverCard, { id: 7, name, card, cardId: 'studio-7-card-1' });

describe('StudioHoverCard', () => {
	it('draws the full anatomy: header link, meta, three aliases, Videos and Films', async () => {
		const s = await mount(full);
		const group = s.getByRole('group', { name: 'Northlight Pictures' });
		await expect.element(group).toBeInTheDocument();
		await expect.element(s.getByText('27 videos · 3 films')).toBeInTheDocument();
		await expect.element(s.getByText('also known as Northlight, NLP, North Light')).toBeInTheDocument();
		await expect.element(s.getByRole('link', { name: 'Videos' })).toHaveAttribute('href', '/studios/7#videos');
		await expect.element(s.getByRole('link', { name: 'Films' })).toHaveAttribute('href', '/studios/7#films');
	});

	it('drops absent segments: no films, no aliases, no links — Videos stays', async () => {
		const s = await mount({ id: 7, ref: 'studio:7', name: 'Sparse', video_count: 1, film_count: 0 }, 'Sparse');
		await expect.element(s.getByText('1 video', { exact: true })).toBeInTheDocument();
		await expect.element(s.getByRole('link', { name: 'Videos' })).toBeInTheDocument();
		expect(s.container.querySelector('a[href$="#films"]')).toBeNull();
		expect(s.container.textContent).not.toContain('also known as');
		expect(s.container.textContent).not.toContain('film');
		expect(s.container.querySelector('a[target="_blank"]')).toBeNull();
	});

	it('prefers display_name over name', async () => {
		const s = await mount({ ...full, display_name: 'Northlight' });
		await expect.element(s.getByRole('group', { name: 'Northlight' })).toBeInTheDocument();
	});

	it('loading: the name only, an empty slot, no meta and no link row', async () => {
		const s = await mount(null, 'Chip Name');
		await expect.element(s.getByText('Chip Name')).toBeInTheDocument();
		expect(s.container.querySelector('img')).toBeNull();
		expect(s.container.querySelector('span[aria-hidden="true"].h-12.w-12')).not.toBeNull();
		expect(s.container.querySelector('a[href$="#videos"]')).toBeNull();
		expect(s.container.textContent).not.toContain('videos');
	});

	it('a wordmark logo still shows the name, and the img is decorative', async () => {
		// A 4:1 image, so the box would call it a wordmark.
		const logo =
			'data:image/svg+xml;utf8,' +
			encodeURIComponent('<svg xmlns="http://www.w3.org/2000/svg" width="400" height="100"></svg>');
		const s = await mount({ ...full, logo_url: logo });
		const img = s.container.querySelector('img')!;
		await vi.waitFor(() => expect(img.complete && img.naturalWidth > 0).toBe(true));
		expect(img.getAttribute('alt')).toBe('');
		await expect.element(s.getByText('Northlight Pictures', { exact: true })).toBeInTheDocument();
	});

	it('mounts the logo box at the card size', async () => {
		const s = await mount({ ...full, icon_url: 'data:image/gif;base64,R0lGODlhAQABAAAAACw=' });
		const box = s.container.querySelector('img')!.parentElement!;
		expect(box.classList).toContain('max-w-32');
		expect(box.classList).toContain('h-12');
	});

	it('provider chips: a link to exactly the payload url, or a non-interactive "Known to" pill', async () => {
		const s = await mount(full);
		const a = s.container.querySelector('a[target="_blank"]')!;
		expect(a.getAttribute('href')).toBe('https://provider-1.example/company/7');
		expect(a.getAttribute('rel')).toContain('noopener');
		const pill = s.container.querySelector('[aria-label="Known to Provider Two"]')!;
		expect(pill.tagName).toBe('SPAN');
	});
});
