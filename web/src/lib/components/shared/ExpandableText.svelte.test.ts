import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import ExpandableText from './ExpandableText.svelte';

// HOLODEX-668 (metadata-curation spec F30.6d): long text keeps its line breaks.
describe('ExpandableText', () => {
	it('shows a line break as a line break, with no blank line from the template', async () => {
		const screen = await render(ExpandableText, {
			text: 'First paragraph.\n\nSecond paragraph.',
			chevronLabel: 'overview'
		});
		const p = screen.container.querySelector('p')!;
		expect(p.textContent).toBe('First paragraph.\n\nSecond paragraph.');
		// Component tests load no Tailwind CSS, so pin the utility; browser QA checks the look.
		expect(p.classList).toContain('whitespace-pre-line');
	});
});
