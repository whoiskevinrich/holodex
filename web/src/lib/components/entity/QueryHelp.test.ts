import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';
import QueryHelp from './QueryHelp.svelte';

// testing-strategy §53.2 W2: the star line follows the operators, its example comes last.
describe('QueryHelp', () => {
	it('explains the star and gives an example', () => {
		const body = render(QueryHelp, { props: { id: 'h', isOwner: false } }).body;
		const text = (html: string) => html.replace(/<[^>]+>/g, '').replaceAll('&lt;', '<').replaceAll('&gt;', '>').replace(/\s+/g, ' ').trim();
		const lines = [...body.matchAll(/<(p|li)\b[^>]*>(.*?)<\/\1>/gs)].map((m) => text(m[2]));
		expect(lines.slice(-5)).toEqual([
			'Next to each other = all must match · OR · - or NOT excludes · ( ) groups · quote names with spaces',
			'* stands for any text: star* starts with, *wars ends with',
			'person:(age:>30 age:<40) -tag:comedy',
			'tag:comedy duration:<2m',
			'title:"star wars"* -tag:sci*'
		]);
	});
});
