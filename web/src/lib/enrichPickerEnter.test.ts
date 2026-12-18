import { describe, expect, it } from 'vitest';
import { canSearch, enterAction, searchButtonEnabled } from './enrichPickerEnter.ts';

// F96 (testing-strategy §51 W1).
describe('canSearch', () => {
	it('needs two characters, or digits of any length', () => {
		expect(canSearch('a')).toBe(false);
		expect(canSearch(' ab ')).toBe(true);
		expect(canSearch('7')).toBe(true);
		expect(canSearch('  ')).toBe(false);
	});
});

describe('enterAction', () => {
	it('searches text that has not been searched yet', () => {
		expect(enterAction('Film title 1999', 'Film title', false)).toBe('search');
		expect(enterAction('603', '', false)).toBe('search');
	});
	it('applies once results show for this text', () => {
		expect(enterAction(' 603 ', '603', false)).toBe('apply');
	});
	it('does nothing while a search runs', () => {
		expect(enterAction('603', '', true)).toBe('none');
		expect(enterAction('603', '603', true)).toBe('none');
	});
	it('does nothing for one non-digit character', () => {
		expect(enterAction('a', '', false)).toBe('none');
		expect(enterAction('', '', false)).toBe('none');
	});
});

describe('searchButtonEnabled', () => {
	it('searches exactly when Enter would search', () => {
		expect(searchButtonEnabled('Film title 1999', 'Film title', false, false)).toBe(true);
		expect(searchButtonEnabled('603', '', false, false)).toBe(true);
	});
	it('never applies: disabled where Enter applies or does nothing', () => {
		expect(searchButtonEnabled(' 603 ', '603', false, false)).toBe(false);
		expect(searchButtonEnabled('603', '', true, false)).toBe(false);
		expect(searchButtonEnabled('a', '', false, false)).toBe(false);
	});
	it('is "Search again" for a dismissed provider, like Enter', () => {
		expect(searchButtonEnabled('603', '603', false, true)).toBe(true);
		expect(searchButtonEnabled('603', '', true, true)).toBe(false);
		expect(searchButtonEnabled('a', '', false, true)).toBe(false);
	});
});
