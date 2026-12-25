import { afterAll, afterEach, beforeAll, describe, expect, it, onTestFinished, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { userEvent } from 'vitest/browser';
import ThumbnailFramePicker from './ThumbnailFramePicker.svelte';

// The thumbnail frame picker (F84, testing-strategy §36.2): silent, one frame per arrow key,
// a captured JPEG handed to onuse, and failures kept in the dialog. No real video is decoded
// here, so the element is faked to a 100 s, 1280×720 video, and requestVideoFrameCallback is
// hidden so the picker takes its 1/30 s fallback instead of measuring.

const play = vi.spyOn(HTMLMediaElement.prototype, 'play');
const proto = HTMLVideoElement.prototype as Partial<HTMLVideoElement>;
const rvfc = proto.requestVideoFrameCallback;
beforeAll(() => delete proto.requestVideoFrameCallback);
afterAll(() => {
	proto.requestVideoFrameCallback = rvfc;
});

function fakeVideo(v: HTMLVideoElement) {
	const sets: number[] = [];
	let t = 0;
	// The fake src 404s; keep that from reading as a codec failure.
	v.addEventListener('error', (e) => e.stopImmediatePropagation(), true);
	Object.defineProperties(v, {
		duration: { get: () => 100 },
		seeking: { get: () => false },
		videoWidth: { get: () => 1280 },
		videoHeight: { get: () => 720 },
		currentTime: {
			get: () => t,
			set: (x: number) => {
				t = x;
				sets.push(x);
			}
		}
	});
	v.dispatchEvent(new Event('loadedmetadata'));
	return sets;
}

async function mount() {
	const onuse = vi.fn(async (_f: File, _at: number) => {});
	const onreset = vi.fn();
	const onclose = vi.fn();
	const screen = await render(ThumbnailFramePicker, { src: '/no-video.mp4', startAt: 10, onuse, onreset, onclose });
	const video = document.querySelector('video')!;
	const sets = fakeVideo(video);
	await expect.element(screen.getByRole('button', { name: 'Use this frame' })).toBeEnabled();
	return { screen, video, sets, onuse, onreset, onclose };
}

afterEach(() => {
	play.mockClear();
});

describe('ThumbnailFramePicker', () => {
	it('is silent: muted, no controls, never played (C1)', async () => {
		const { video, screen } = await mount();
		expect(video.muted).toBe(true);
		expect(video.volume).toBe(0);
		expect(video.controls).toBe(false);
		expect(video.autoplay).toBe(false);
		screen.getByRole('slider').element().focus();
		await userEvent.keyboard('{ArrowRight}{ArrowLeft}');
		expect(play).not.toHaveBeenCalled();
	});

	it('steps one frame per arrow key, into the middle of the next frame (C2)', async () => {
		const { screen, sets } = await mount();
		sets.length = 0;
		screen.getByRole('slider').element().focus();
		await userEvent.keyboard('{ArrowRight}');
		expect(sets).toHaveLength(1);
		expect(sets[0]).toBeCloseTo(10 + 1.5 / 30, 6);
		await userEvent.keyboard('{ArrowLeft}');
		expect(sets[1]).toBeCloseTo(10 + 0.5 / 30, 6);
	});

	it('still steps with focus on the panel, as after clicking the frame', async () => {
		const { screen, sets } = await mount();
		sets.length = 0;
		screen.getByRole('dialog').element().focus();
		await userEvent.keyboard('{ArrowRight}');
		expect(sets).toHaveLength(1);
	});

	it('hands onuse a JPEG of the frame, and keeps the dialog open on failure (C3)', async () => {
		const draw = vi.spyOn(CanvasRenderingContext2D.prototype, 'drawImage').mockImplementation(() => {});
		onTestFinished(() => draw.mockRestore());
		const { screen, onuse } = await mount();
		onuse.mockRejectedValueOnce(new Error('upload failed: 400'));
		await screen.getByRole('button', { name: 'Use this frame' }).click();
		await expect.element(screen.getByRole('alert')).toHaveTextContent('upload failed: 400');
		const [file, at] = onuse.mock.calls[0];
		expect(file.type).toBe('image/jpeg');
		expect(at).toBeCloseTo(10, 0); // the picked time, for the ·frame tile's title (F85 P1-1)
		expect(screen.getByRole('dialog').element()).toBeTruthy();
	});

	it('steps with A and D like the arrows, but not with Ctrl held (C5)', async () => {
		const { screen, sets } = await mount();
		sets.length = 0;
		screen.getByRole('slider').element().focus();
		await userEvent.keyboard('d');
		expect(sets).toHaveLength(1);
		expect(sets[0]).toBeCloseTo(10 + 1.5 / 30, 6);
		await userEvent.keyboard('A');
		expect(sets).toHaveLength(2);
		expect(sets[1]).toBeCloseTo(10 + 0.5 / 30, 6);
		for (const key of ['a', 'd']) {
			screen.getByRole('slider').element().dispatchEvent(new KeyboardEvent('keydown', { key, ctrlKey: true, bubbles: true }));
		}
		expect(sets).toHaveLength(2);
	});

	it('uses the frame once on E, ignoring key repeat, Ctrl and a focused button (C6)', async () => {
		const draw = vi.spyOn(CanvasRenderingContext2D.prototype, 'drawImage').mockImplementation(() => {});
		onTestFinished(() => draw.mockRestore());
		const { screen, onuse } = await mount();
		const slider = screen.getByRole('slider').element();
		const cancel = screen.getByRole('button', { name: 'Cancel' }).element();
		const press = (el: Element, init: KeyboardEventInit = {}) =>
			el.dispatchEvent(new KeyboardEvent('keydown', { key: 'e', bubbles: true, ...init }));
		press(slider, { repeat: true });
		press(slider, { ctrlKey: true });
		press(cancel);
		// None of those started a save, so the button never left its resting label.
		await expect.element(screen.getByRole('button', { name: 'Use this frame' })).toBeEnabled();
		press(slider);
		await vi.waitFor(() => expect(onuse).toHaveBeenCalled());
		expect(onuse).toHaveBeenCalledOnce();
		expect(onuse.mock.calls[0][0].type).toBe('image/jpeg');
	});

	it('holds the frame while E saves in the middle of a drag (C6)', async () => {
		const draw = vi.spyOn(CanvasRenderingContext2D.prototype, 'drawImage').mockImplementation(() => {});
		onTestFinished(() => draw.mockRestore());
		const { screen, sets, onuse } = await mount();
		const slider = screen.getByRole('slider').element();
		slider.hasPointerCapture = () => true; // a drag in progress
		const drag = () => slider.dispatchEvent(new PointerEvent('pointermove', { clientX: 200, bubbles: true }));
		drag();
		expect(sets.length).toBeGreaterThan(0);
		sets.length = 0;
		slider.dispatchEvent(new KeyboardEvent('keydown', { key: 'e', bubbles: true }));
		drag();
		expect(sets).toHaveLength(0);
		await vi.waitFor(() => expect(onuse).toHaveBeenCalledOnce());
	});

	it("keeps a held E from reaching the page's own E hotkey once the dialog closes (C6)", async () => {
		const draw = vi.spyOn(CanvasRenderingContext2D.prototype, 'drawImage').mockImplementation(() => {});
		onTestFinished(() => draw.mockRestore());
		const { screen, onuse } = await mount();
		const press = (el: Element, repeat = false) => {
			const e = new KeyboardEvent('keydown', { key: 'e', repeat, bubbles: true, cancelable: true });
			el.dispatchEvent(e);
			return e.defaultPrevented; // what the page's hotkey guard checks
		};
		press(screen.getByRole('slider').element());
		await vi.waitFor(() => expect(onuse).toHaveBeenCalledOnce());
		await screen.unmount();
		expect(press(document.body, true)).toBe(true);
		expect(press(document.body)).toBe(false);
	});

	it('does nothing on E when the video cannot be decoded (C6)', async () => {
		const onuse = vi.fn(async (_f: File, _at: number) => {});
		const screen = await render(ThumbnailFramePicker, { src: '/no-video.mp4', onuse, onreset() {}, onclose() {} });
		const video = document.querySelector('video')!;
		video.dispatchEvent(new Event('error')); // before fakeVideo, which swallows errors
		fakeVideo(video);
		await expect.element(screen.getByText("This browser can't decode this file's codec.")).toBeVisible();
		screen.getByRole('slider').element().focus();
		await userEvent.keyboard('e');
		expect(onuse).not.toHaveBeenCalled();
	});

	it('cancels and resets without saving (C4)', async () => {
		const { screen, onuse, onreset, onclose } = await mount();
		await screen.getByRole('button', { name: 'Reset to automatic' }).click();
		await screen.getByRole('button', { name: 'Cancel' }).click();
		expect(onreset).toHaveBeenCalledOnce();
		expect(onclose).toHaveBeenCalledOnce();
		expect(onuse).not.toHaveBeenCalled();
	});
});
