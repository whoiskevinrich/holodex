import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import QueryChipGroup from './QueryChipGroup.svelte';

// P0-11, owner's pick A: a person:( … ) bracket is the OR group's box led by its lead text.
const members = [
	[
		{ label: 'Age: >30', negated: false, path: [1, 0, 0] },
		{ label: 'Age: <40', negated: false, path: [1, 0, 1] }
	]
];

describe('QueryChipGroup as a person bracket', () => {
	it('leads with "one person:", drops the ( ) of its lone AND set, and names itself', async () => {
		const onremove = vi.fn();
		const onremovemember = vi.fn();
		const screen = await render(QueryChipGroup, { members, lead: 'one person:', onremove, onremovemember });
		const box = screen.container.querySelector('[role="group"]')!;
		expect(box.getAttribute('aria-label')).toBe('one person: Age: >30 and Age: <40');
		expect(box.textContent).not.toContain('(');
		expect(box.className).toContain('border-rule');
		await screen.getByRole('button', { name: 'Remove filter: Age: <40' }).click();
		expect(onremovemember).toHaveBeenCalledWith([1, 0, 1]);
		await screen.getByRole('button', { name: 'Remove one person: Age: >30 and Age: <40' }).click();
		expect(onremove).toHaveBeenCalledOnce();
	});

	it('outlines a negated bracket in accent', async () => {
		const screen = await render(QueryChipGroup, { members: [[members[0][0]]], lead: 'no one:', negated: true });
		const box = screen.container.querySelector('[role="group"]')!;
		expect(box.className).toContain('border-accent');
		expect(screen.container.querySelector('.text-accent')!.textContent).toBe('no one:');
	});

	it('keeps the plain OR group as it was', async () => {
		const screen = await render(QueryChipGroup, { members: [members[0], [{ label: 'action', negated: false, path: [2] }]] });
		const box = screen.container.querySelector('[role="group"]')!;
		expect(box.getAttribute('aria-label')).toBe('Any of: Age: >30 and Age: <40, or action');
		expect(box.textContent).toContain('(');
	});
});
