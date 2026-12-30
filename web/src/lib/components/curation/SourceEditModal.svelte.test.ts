// SourceEditModal's Restore row (HOLODEX-706): an attribute the owner added as a source of the
// field gets its own row back, at once and for every entity, with Undo in the source's place.
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import type { ResolvedField } from '#lib/types.ts';

const api = vi.hoisted(() => ({ claimField: vi.fn(), unclaimField: vi.fn() }));
vi.mock('#lib/api.ts', () => ({ api }));

import SourceEditModal from './SourceEditModal.svelte';

const own = { source: 'provider:provider-1', provider: 'provider-1', value: 'June is an actor.' };
const story = {
	source: 'provider:provider-1#story',
	provider: 'provider-1',
	attached_key: 'story',
	value: 'June grew up above a cinema.'
};
const bio = (picked: string, ...candidates: object[]) =>
	({
		canonical: 'bio',
		label: 'Bio',
		display: 'long_text',
		values: ['x'],
		candidates: [{ source: 'record', value: '' }, ...candidates],
		decision: { source: picked, standing: true }
	}) as unknown as ResolvedField;

beforeEach(() => {
	api.claimField.mockResolvedValue({});
	api.unclaimField.mockResolvedValue({});
});
afterEach(() => vi.clearAllMocks());

it('restores the row at once, moves the pick to what the field now uses, and undoes it', async () => {
	const decide = vi.fn();
	const onchanged = vi.fn();
	const attachable = { entityType: 'person' as const, noun: 'people', onchanged };
	const props = { decide, baselineKey: 'record', attachable, onclose: vi.fn() };
	const screen = await render(SourceEditModal, { ...props, field: bio(story.source, own, story) });
	onchanged.mockImplementationOnce(() => screen.rerender({ ...props, field: bio(own.source, own) }));

	await expect.element(screen.getByRole('radio', { name: /provider-1 · story/ })).toBeChecked();
	await screen.getByRole('button', { name: /^Restore row/ }).click();

	expect(api.unclaimField).toHaveBeenCalledExactlyOnceWith('person', 'provider-1', 'story');
	await expect.element(screen.getByText('“story” has its own row again, for all people.')).toBeVisible();
	await expect.element(screen.getByRole('radio', { name: /provider-1/ })).toBeChecked();
	const undo = screen.getByRole('button', { name: /^Undo/ });
	await expect.element(undo).toHaveFocus();
	expect(decide).not.toHaveBeenCalled();

	onchanged.mockImplementationOnce(() => screen.rerender({ ...props, field: bio(story.source, own, story) }));
	await undo.click();
	expect(api.claimField).toHaveBeenCalledExactlyOnceWith('person', 'provider-1', 'story', 'bio');
	await expect.element(screen.getByRole('button', { name: /^Restore row/ })).toBeVisible();
	await expect.element(screen.getByText(/has its own row again/)).not.toBeInTheDocument();
	await expect.element(screen.getByRole('radio', { name: /provider-1 · story/ })).toBeChecked();
});

it('keeps the source and says why when the restore fails', async () => {
	api.unclaimField.mockRejectedValueOnce(new Error('offline'));
	const screen = await render(SourceEditModal, {
		field: bio(own.source, own, story),
		decide: vi.fn(),
		baselineKey: 'record',
		attachable: { entityType: 'person', noun: 'people', onchanged: vi.fn() },
		onclose: vi.fn()
	});
	await screen.getByRole('button', { name: /^Restore row/ }).click();
	await expect.element(screen.getByText('offline')).toBeVisible();
	await expect.element(screen.getByRole('button', { name: /^Restore row/ })).toBeEnabled();
});

it('offers no Restore row where the page takes no attributes', async () => {
	const screen = await render(SourceEditModal, {
		field: bio(own.source, own, story),
		decide: vi.fn(),
		baselineKey: 'record',
		onclose: vi.fn()
	});
	await expect.element(screen.getByRole('radio', { name: /provider-1 · story/ })).toBeVisible();
	await expect.element(screen.getByRole('button', { name: /^Restore row/ })).not.toBeInTheDocument();
});
