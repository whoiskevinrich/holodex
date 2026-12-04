import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { userEvent } from 'vitest/browser';
import type { Component } from 'svelte';
import Generic from './NameEditControl.svelte';

// F92 (docs/design/video-title-case-handoff.md): the opt-in Title Case button and its undo.

// The control is generic over its conflict payload, which render() can't infer; pin it.
const NameEditControl = Generic as unknown as Component<
	ReturnType<typeof props>,
	{ open: (start?: string) => void }
>;

function props(name: string, titleCase = true) {
	return {
		name,
		isOwner: true,
		label: 'video',
		headingClass: 'text-2xl',
		multiline: true,
		titleCase,
		onCommit: vi.fn(async () => ({ ok: true as const }))
	};
}

describe('NameEditControl Title Case', () => {
	it('converts, then undoes, then drops the undo after an edit', async () => {
		const screen = await render(NameEditControl, props('the iPhone story at dusk'));
		await screen.getByRole('button', { name: 'Rename this video' }).click();
		const field = screen.getByRole('textbox');

		await screen.getByRole('button', { name: 'Title Case' }).click();
		await expect.element(field).toHaveValue('The iPhone Story at Dusk');

		await screen.getByRole('button', { name: 'Undo Title Case' }).click();
		await expect.element(field).toHaveValue('the iPhone story at dusk');

		await screen.getByRole('button', { name: 'Title Case' }).click();
		await userEvent.type(field, '!');
		await expect.element(screen.getByRole('button', { name: 'Title Case' })).toBeInTheDocument();
		// Deleting the edit doesn't bring the undo back.
		await userEvent.type(field, '{Backspace}');
		await expect.element(screen.getByRole('button', { name: 'Title Case' })).toBeInTheDocument();
	});

	it('does not save until Save', async () => {
		const p = props('THE LONG GOODBYE');
		const screen = await render(NameEditControl, p);
		await screen.getByRole('button', { name: 'Rename this video' }).click();
		await screen.getByRole('button', { name: 'Title Case' }).click();
		expect(p.onCommit).not.toHaveBeenCalled();

		await screen.getByRole('button', { name: 'Save' }).click();
		expect(p.onCommit).toHaveBeenCalledWith('The Long Goodbye');
	});

	it('opens holding converted text with the original as the undo', async () => {
		const screen = await render(NameEditControl, props('THE LONG GOODBYE'));
		screen.component.open('The Long Goodbye');
		const field = screen.getByRole('textbox');
		await expect.element(field).toHaveValue('The Long Goodbye');

		await screen.getByRole('button', { name: 'Undo Title Case' }).click();
		await expect.element(field).toHaveValue('THE LONG GOODBYE');
	});

	it('has no button unless opted in', async () => {
		const screen = await render(NameEditControl, props('the long goodbye', false));
		await screen.getByRole('button', { name: 'Rename this video' }).click();
		await expect.element(screen.getByRole('button', { name: 'Title Case' })).not.toBeInTheDocument();
	});
});
