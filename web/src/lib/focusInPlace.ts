// After an item leaves a list: focuses the match of `selector` that took its place, or calls
// `onlast` when none did. `pressed` is the button that was used, and gets the focus back when it is
// still there, because the change failed. Leaves the focus alone if the owner has moved it out of
// `root` meanwhile. Call it once the DOM is up to date.
export function focusInPlace(
	root: HTMLElement | null,
	selector: string,
	at: number,
	onlast: () => void,
	pressed?: HTMLElement
): void {
	const now = document.activeElement;
	if (now && now !== document.body && !root?.contains(now)) return;
	const next = pressed?.isConnected ? pressed : root?.querySelectorAll<HTMLElement>(selector)[at];
	if (next) next.focus();
	else onlast();
}
