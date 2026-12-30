import { expect } from 'vitest';
import type { Locator } from 'vitest/browser';

/**
 * Highlights `row` by moving the pointer onto it, then takes the rows away with `leave` and
 * brings them back with `back` while the pointer stays put. Returns once the browser has
 * reported the pointer entering a row that appeared beneath it (HOLODEX-712, HOLODEX-713).
 */
export async function rowsAppearUnderPointer(row: Locator, leave: () => Promise<unknown>, back: () => Promise<unknown>) {
	await row.hover();
	await expect.element(row).toHaveAttribute('aria-selected', 'true');
	await leave();
	await expect.element(row).not.toBeInTheDocument();
	const entered = new Promise<Element>((resolve) => {
		document.addEventListener('mouseover', function onOver(e) {
			const option = (e.target as Element).closest('[role=option]');
			if (!option) return;
			document.removeEventListener('mouseover', onOver);
			// After mouseenter, which follows mouseover.
			setTimeout(() => resolve(option));
		});
	});
	await back();
	expect(await entered).toBe(row.element());
}
