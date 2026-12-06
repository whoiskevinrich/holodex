import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import type { Studio } from '#lib/types.ts';
import StudioLogoBox from './StudioLogoBox.svelte';

// F94 §46 W3: one studio image box at three sizes; `decorative` forces alt="".
const svg = (w: number, h: number) =>
	'data:image/svg+xml;utf8,' +
	encodeURIComponent(`<svg xmlns="http://www.w3.org/2000/svg" width="${w}" height="${h}"></svg>`);
const ICON = svg(50, 50);
const WORDMARK = svg(400, 100);

const studio = (over: Partial<Studio> = {}): Studio => ({ id: 1, ref: 'studio:1', name: 'Northlight', ...over });
const box = (c: HTMLElement) => c.firstElementChild as HTMLElement;

describe('StudioLogoBox sizes', () => {
	it.each([
		['md', ['h-12', 'min-w-12', 'max-w-48'], 'p-1', 'w-12', 'text-sm'],
		['card', ['h-12', 'min-w-12', 'max-w-32'], 'p-1', 'w-12', 'text-sm'],
		['sm', ['h-6', 'min-w-6', 'max-w-24'], 'p-0.5', 'w-6', 'text-xs']
	] as const)('%s', async (size, boxClasses, pad, empty, mono) => {
		const img = await render(StudioLogoBox, { studio: studio({ icon_url: ICON }), size });
		for (const c of boxClasses) expect(box(img.container).classList).toContain(c);
		expect(img.container.querySelector('img')!.classList).toContain(pad);
		// No plate under an image.
		expect(box(img.container).classList).not.toContain('bg-logo-plate');

		const plain = await render(StudioLogoBox, { studio: studio(), size });
		expect(box(plain.container).classList).toContain(empty);
		expect(box(plain.container).classList).toContain('bg-logo-plate');
		expect(box(plain.container).classList).toContain('border-dashed');
		expect(plain.container.querySelector('[aria-hidden="true"]')!.classList).toContain(mono);
	});

	it('defaults to md', async () => {
		const s = await render(StudioLogoBox, { studio: studio({ icon_url: ICON }) });
		expect(box(s.container).classList).toContain('max-w-48');
	});
});

describe('StudioLogoBox order', () => {
	it.each(['md', 'sm'] as const)('logo before icon before monogram (%s)', async (size) => {
		const both = await render(StudioLogoBox, { studio: studio({ logo_url: WORDMARK, icon_url: ICON }), size });
		expect(both.container.querySelector('img')!.getAttribute('src')).toBe(WORDMARK);
		const icon = await render(StudioLogoBox, { studio: studio({ icon_url: ICON }), size });
		expect(icon.container.querySelector('img')!.getAttribute('src')).toBe(ICON);
		const none = await render(StudioLogoBox, { studio: studio(), size });
		expect(none.container.querySelector('img')).toBeNull();
		expect(none.container.textContent).toContain('N');
	});
});

describe('StudioLogoBox alt', () => {
	const loaded = async (c: HTMLElement) => {
		const img = c.querySelector('img')!;
		await vi.waitFor(() => expect(img.complete && img.naturalWidth > 0).toBe(true));
		return img;
	};

	it('without decorative, a wordmark logo carries the name (the caption rule)', async () => {
		const s = await render(StudioLogoBox, { studio: studio({ logo_url: WORDMARK }) });
		const img = await loaded(s.container);
		await vi.waitFor(() => expect(img.getAttribute('alt')).toBe('Northlight'));
	});

	it('decorative forces alt="" even for a wordmark', async () => {
		const s = await render(StudioLogoBox, { studio: studio({ logo_url: WORDMARK }), decorative: true });
		const img = await loaded(s.container);
		// Give the load handler a beat to set `wordmark`; alt must still be empty.
		await new Promise((r) => setTimeout(r, 20));
		expect(img.getAttribute('alt')).toBe('');
	});
});
