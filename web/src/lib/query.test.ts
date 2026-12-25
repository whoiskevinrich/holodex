import { describe, expect, it } from 'vitest';
import {
	caretContext,
	condLabel,
	coverageText,
	echoParts,
	exprWithout,
	fieldsFor,
	groupLabel,
	hasFieldCondition,
	helpGroups,
	insertAt,
	isQueryMode,
	isTagQuery,
	libraryFields,
	printNames,
	printTree,
	quoteValue,
	toChips,
	type QueryNode
} from './query';

// Display-tree builders shaped like /query/parse's output (internal/query DisplayNode).
const tag = (id: number, label: string): QueryNode => ({ kind: 'cond', field: 'tag', op: '=', value: String(id), id, label, expr: `tag:${id}` });
const person = (id: number, label: string): QueryNode => ({ kind: 'cond', field: 'person', op: '=', value: String(id), id, label, expr: `person:${id}` });
const not = (x: QueryNode): QueryNode => ({ kind: 'not', items: [x], expr: '' });
const and = (...items: QueryNode[]): QueryNode => ({ kind: 'and', items, expr: '' });
const or = (...items: QueryNode[]): QueryNode => ({ kind: 'or', items, expr: '' });
const fill = (n: QueryNode): QueryNode => {
	n.items?.forEach(fill);
	if (n.kind !== 'cond' && n.kind !== 'word') n.expr = printTree(n);
	return n;
};

const sf = tag(1, 'science-fiction');
const fantasy = tag(2, 'fantasy');
const action = tag(3, 'action');
const comedy = tag(4, 'comedy');
const ford = person(7, 'Harrison Ford');
// Motivating query 1: ((sf fantasy) OR action) -comedy ford
const query1 = () => fill(and(or(and(sf, fantasy), action), not(comedy), ford));

describe('F89 chip labels', () => {
	it('words dates and playlist references from the server label', () => {
		const added: QueryNode = { kind: 'cond', field: 'added', op: '<', value: '<30d', label: 'last 30 days', expr: 'added:<30d' };
		const pl: QueryNode = { kind: 'cond', field: 'playlist', op: '=', value: '4', id: 4, label: 'Favourites', expr: 'playlist:4' };
		expect(condLabel(added)).toBe('added: last 30 days');
		expect(condLabel(pl)).toBe('in: Favourites');
		expect(toChips(fill(not(pl)))).toMatchObject({ kind: 'chips', items: [{ kind: 'chip', chip: { label: 'not in: Favourites', negated: true, path: [] } }] });
	});
});

describe('toChips (W1)', () => {
	it('draws a plain AND as plain chips', () => {
		const m = toChips(fill(and(comedy, { kind: 'cond', field: 'duration', op: '<', lo: 120, expr: 'duration:<120s' })));
		expect(m).toMatchObject({
			kind: 'chips',
			items: [
				{ kind: 'chip', chip: { label: 'comedy', negated: false, path: [0] } },
				{ kind: 'chip', chip: { label: 'Duration < 2 min', negated: false, path: [1] } }
			]
		});
	});

	it('draws query 1 as one group, a NOT chip and a person chip', () => {
		const m = toChips(query1());
		expect(m.kind).toBe('chips');
		if (m.kind !== 'chips') return;
		expect(m.items).toHaveLength(3);
		const [group, notChip, fordChip] = m.items;
		expect(group.kind).toBe('group');
		if (group.kind === 'group') {
			expect(group.members.map((s) => s.map((c) => c.label))).toEqual([['science-fiction', 'fantasy'], ['action']]);
			expect(groupLabel(group.members)).toBe('science-fiction and fantasy, or action');
		}
		expect(notChip).toMatchObject({ kind: 'chip', chip: { label: 'not comedy', negated: true, path: [1] } });
		expect(fordChip.kind === 'chip' && fordChip.chip.label).toBe('Harrison Ford');
	});

	it('shows only the Advanced row past one OR level', () => {
		const deep = fill(and(or(and(or(sf, fantasy), action), comedy), ford));
		expect(toChips(deep)).toEqual({ kind: 'advanced', text: deep.expr });
		const notGroup = fill(not(or(sf, action)));
		expect(toChips(notGroup).kind).toBe('advanced');
	});

	it('labels a bare word as title or Tag', () => {
		const m = toChips({ kind: 'word', label: 'comedy', expr: 'comedy' });
		expect(m.kind === 'chips' && m.items[0].kind === 'chip' && m.items[0].chip.label).toBe('comedy · title or Tag');
	});
});

describe('exprWithout (W2)', () => {
	it('removes a member of an AND set, dropping its parentheses', () => {
		expect(exprWithout(query1(), [0, 0, 1])).toBe('(tag:1 OR tag:3) -tag:4 person:7');
	});
	it('collapses a group left with one member into a plain chip', () => {
		const q = exprWithout(query1(), [0, 1]);
		expect(q).toBe('tag:1 tag:2 -tag:4 person:7');
	});
	it('removes the whole group with its ×', () => {
		expect(exprWithout(query1(), [0])).toBe('-tag:4 person:7');
	});
	it('removes a NOT chip, and the last chip leaves an empty query', () => {
		expect(exprWithout(query1(), [1])).toBe('(tag:1 tag:2 OR tag:3) person:7');
		expect(exprWithout(comedy, [])).toBe('');
	});
});

describe('echoParts (W3)', () => {
	it('slices at UTF-16 offsets into three runs', () => {
		const text = 'é person:"Zoë A" tag:sciencefiction';
		const start = text.indexOf('sciencefiction');
		expect(echoParts(text, { start, end: start + 14 })).toEqual(['é person:"Zoë A" tag:', 'sciencefiction', '']);
	});
	it('clamps offsets past the text', () => {
		expect(echoParts('abc', { start: 2, end: 99 })).toEqual(['ab', 'c', '']);
	});
});

describe('query-mode lexer (W4)', () => {
	it('keeps plain words in plain search', () => {
		for (const s of ['harrison', 'harrison ford', 'or not', 'well-known', '-']) expect(isQueryMode(s)).toBe(false);
	});
	it('switches on a field, a negation, an operator or a parenthesis', () => {
		for (const s of ['tag:', 'a -x', 'a OR b', '(a', 'NOT a', '-tag:comedy']) expect(isQueryMode(s)).toBe(true);
	});
	it('reports the field under the caret', () => {
		const t1 = 'tag:sci';
		expect(caretContext(t1, t1.length)).toEqual({ kind: 'value', field: 'tag', prefix: 'sci', start: 4, end: 7 });
		const t2 = 'tag:a person:"Harrison F';
		expect(caretContext(t2, t2.length)).toMatchObject({ kind: 'value', field: 'person', prefix: 'Harrison F' });
		const t3 = 'person:"Harrison Ford"';
		expect(caretContext(t3, t3.length)).toEqual({ kind: 'none' });
		expect(caretContext('a pers', 6)).toEqual({ kind: 'field', prefix: 'pers', start: 2, end: 6 });
		expect(caretContext('-tag:co', 7)).toMatchObject({ kind: 'value', field: 'tag', prefix: 'co', start: 5 });
	});
	it('inserts a suggestion with a trailing space', () => {
		expect(insertAt('tag:sci', 4, 7, 'science-fiction')).toEqual({ text: 'tag:science-fiction ', caret: 20 });
	});
	it('keeps a bracket that closes right after the replaced part', () => {
		expect(insertAt('person:(tag:sto) x', 12, 15, '"story time"')).toEqual({ text: 'person:(tag:"story time" ) x', caret: 25 });
	});
	it('never offers matched to a visitor', () => {
		expect(fieldsFor(false)).not.toContain('matched');
		expect(fieldsFor(true)).toContain('matched');
	});
});

describe('mapped fields and the F89 dates', () => {
	const cond = (x: Partial<QueryNode>): QueryNode => ({ kind: 'cond', expr: '', ...x });
	it('labels a mapped field by its own label, a date in the server\'s words', () => {
		expect(condLabel(cond({ field: 'actors', field_label: 'Actors', label: 'Ann Lee' }))).toBe('Actors: Ann Lee');
		expect(condLabel(cond({ field: 'updated', label: 'last 30 days' }))).toBe('updated: last 30 days');
		expect(condLabel(cond({ field: 'released', label: '2026' }))).toBe('released: 2026');
		expect(condLabel(cond({ field: 'director', label: 'gone', missing: true }))).toBe('director: gone');
	});
	it('takes the key glyph from the server, with no list of fields', () => {
		const chipFor = (x: QueryNode) => (toChips(x) as { items: { kind: string; chip: { ownerOnly?: boolean } }[] }).items[0].chip;
		expect(chipFor(cond({ field: 'container', label: 'x', owner_only: true })).ownerOnly).toBe(true);
		expect(chipFor(cond({ field: 'director', label: 'x' })).ownerOnly).toBeUndefined();
	});
	it('offers the reader\'s mapped fields after the built-ins', () => {
		expect(fieldsFor(false, ['director'])).toContain('director');
		expect(fieldsFor(false)).toContain('released');
		expect(fieldsFor(false)).not.toContain('matched');
	});
});

describe('the watch conditions', () => {
	const cond = (x: Partial<QueryNode>): QueryNode => ({ kind: 'cond', expr: '', ...x });
	it('labels them from the handoff table', () => {
		expect(condLabel(cond({ field: 'watched', value: 'yes' }))).toBe('watched');
		expect(condLabel(cond({ field: 'watched', value: 'no' }))).toBe('unwatched');
		expect(condLabel(cond({ field: 'plays', label: '3 or more' }))).toBe('plays: 3 or more');
		expect(condLabel(cond({ field: 'played', label: 'last 7 days' }))).toBe('played: last 7 days');
	});
	it('offers them to the owner alone', () => {
		for (const f of ['watched', 'plays', 'played']) {
			expect(fieldsFor(true)).toContain(f);
			expect(fieldsFor(false)).not.toContain(f);
		}
	});
});

// F91 handoff "Query chips": the decisions condition's chip words.
describe('the decisions condition', () => {
	const cond = (x: Partial<QueryNode>): QueryNode => ({ kind: 'cond', expr: '', field: 'decisions', ...x });
	it('labels it from the handoff table', () => {
		expect(condLabel(cond({ op: '>', lo: 0, label: '1 or more' }))).toBe('Decisions left');
		expect(condLabel(cond({ op: '=', lo: 0, label: '0' }))).toBe('No decisions left');
		expect(condLabel(cond({ op: '>', lo: 2, label: '3 or more' }))).toBe('Decisions left: more than 2');
		expect(condLabel(cond({ op: '=', lo: 3, label: '3' }))).toBe('Decisions left: 3');
		expect(condLabel(cond({ op: '..', lo: 1, hi: 3, label: '1 to 3' }))).toBe('Decisions left: 1 to 3');
	});
	it('folds -decisions:>0 into No decisions left, with the key glyph', () => {
		const chip = (toChips(not(cond({ op: '>', lo: 0 }))) as { items: { chip: { label: string; negated: boolean; ownerOnly?: boolean } }[] }).items[0].chip;
		expect(chip.label).toBe('No decisions left');
		expect(chip.ownerOnly).toBe(true);
		const zero = (toChips(not(cond({ op: '=', lo: 0 }))) as { items: { chip: { label: string } }[] }).items[0].chip;
		expect(zero.label).toBe('Decisions left');
	});
	it('offers it to the owner alone', () => {
		expect(fieldsFor(true)).toContain('decisions');
		expect(fieldsFor(false)).not.toContain('decisions');
	});
});

// §42.7 W2: the caret inside a person:( … ) bracket is on a Person field.
describe('the caret inside a person bracket', () => {
	it('switches to query mode as the bracket opens', () => {
		expect(isQueryMode('person:(')).toBe(true);
	});
	it('marks a field or value inside the bracket, nested parentheses included', () => {
		const at = (text: string) => caretContext(text, text.length);
		expect(at('person:(ag')).toEqual({ kind: 'field', prefix: 'ag', start: 8, end: 10, inPerson: true });
		expect(at('tag:x -person:(age:<30 nat')).toMatchObject({ kind: 'field', prefix: 'nat', inPerson: true });
		expect(at('person:((age:<30 OR nat')).toMatchObject({ kind: 'field', inPerson: true });
		expect(at('person:(age:<')).toMatchObject({ kind: 'value', field: 'age', prefix: '<', inPerson: true });
		expect(at('PERSON:(ag')).toMatchObject({ inPerson: true });
	});
	it('leaves a term outside any bracket, or after one closes, unmarked', () => {
		const at = (text: string) => caretContext(text, text.length);
		expect(at('person:(age:<30) ta')).toEqual({ kind: 'field', prefix: 'ta', start: 17, end: 19 });
		expect(at('(tag:a OR ta')).not.toHaveProperty('inPerson');
		// A space between person: and ( is the name condition, not a bracket.
		expect(at('person: (ta')).not.toHaveProperty('inPerson');
		expect(at('studio:(ta')).not.toHaveProperty('inPerson');
	});
});

// P0-11, owner's pick A: a person:( … ) bracket is an inset box of its conditions.
describe('person brackets in the chips', () => {
	const age = (op: string, n: number): QueryNode => ({
		kind: 'cond',
		field: 'age',
		field_label: 'Age',
		op,
		lo: n,
		label: `${op}${n}`,
		expr: `age:${op}${n}`
	});
	const nat: QueryNode = { kind: 'cond', field: 'nationality', field_label: 'Nationality', label: 'iceland', expr: 'nationality:iceland' };
	const person = (x: QueryNode): QueryNode => ({ kind: 'person', expr: `person:(${printTree(x)})`, items: [x] });
	const and = (...items: QueryNode[]): QueryNode => ({ kind: 'and', expr: '', items });
	const or = (...items: QueryNode[]): QueryNode => ({ kind: 'or', expr: '', items });
	const not = (x: QueryNode): QueryNode => ({ kind: 'not', expr: '', items: [x] });
	const tag: QueryNode = { kind: 'cond', field: 'tag', id: 5, label: 'comedy', expr: 'tag:5' };

	it('draws a bracket of one AND as one box beside the other chips', () => {
		const tree = and(tag, person(and(age('>', 30), age('<', 40))));
		const m = toChips(tree);
		expect(m.kind).toBe('chips');
		if (m.kind !== 'chips') return;
		const box = m.items[1];
		expect(box).toMatchObject({ kind: 'person', negated: false, path: [1] });
		if (box.kind !== 'person') return;
		expect(box.members.map((s) => s.map((c) => c.label))).toEqual([['Age: >30', 'Age: <40']]);
		expect(box.members[0].map((c) => c.path)).toEqual([
			[1, 0, 0],
			[1, 0, 1]
		]);
	});

	it('draws a negated bracket and an OR inside one', () => {
		const neg = toChips(not(person(age('<', 30))));
		expect(neg).toMatchObject({ kind: 'chips', items: [{ kind: 'person', negated: true, path: [] }] });
		if (neg.kind === 'chips' && neg.items[0].kind === 'person') expect(neg.items[0].members[0][0].path).toEqual([0, 0]);
		const either = toChips(person(or(age('<', 30), nat)));
		if (either.kind !== 'chips' || either.items[0].kind !== 'person') throw new Error('not a box');
		expect(either.items[0].members.map((s) => s.map((c) => c.label))).toEqual([['Age: <30'], ['Nationality: iceland']]);
	});

	it('falls back to the Advanced row for a bracket deeper than one OR level', () => {
		const deep = person(or(and(age('>', 1), or(nat, age('<', 9))), nat));
		expect(toChips(deep).kind).toBe('advanced');
	});

	it('removes one condition, the last one taking the bracket with it, and reprints', () => {
		const tree = and(tag, person(and(age('>', 30), age('<', 40))));
		expect(exprWithout(tree, [1, 0, 0])).toBe('tag:5 person:(age:<40)');
		expect(exprWithout(tree, [1])).toBe('tag:5');
		const lone = and(tag, not(person(age('<', 30))));
		expect(exprWithout(lone, [1, 0, 0])).toBe('tag:5');
		expect(printTree(lone)).toBe('tag:5 -person:(age:<30)');
	});

	// P0-15: a Tag inside shows its name alone, and Edit as text names it.
	it("draws a person's Tag by its name and names it in Edit as text", () => {
		const story: QueryNode = { ...tag, id: 7, label: 'story time', expr: 'tag:7' };
		const tree = and(tag, person(and(story, age('<', 40))));
		const m = toChips(tree);
		if (m.kind !== 'chips' || m.items[1].kind !== 'person') throw new Error('not a box');
		expect(m.items[1].members.map((s) => s.map((c) => c.label))).toEqual([['story time', 'Age: <40']]);
		expect(m.items[1].members[0][0]).not.toHaveProperty('ownerOnly');
		expect(printNames(tree)).toBe('tag:comedy person:(tag:"story time" age:<40)');
		expect(printNames(not(person(or(story, tag))))).toBe('-person:(tag:"story time" OR tag:comedy)');
		expect(exprWithout(tree, [1, 0, 1])).toBe('tag:5 person:(tag:7)');
	});
});

// §42.7 W1, W4: the help's groups and coverage come from the server's list alone.
describe('the search help', () => {
	it('groups the list, owner-only names last', () => {
		const g = helpGroups([
			{ field: 'matched', group: 'video', owner_only: true },
			{ field: 'tag', group: 'video' },
			{ field: 'age', group: 'person', known: 1, of: 2 },
			{ field: 'container', group: 'library', owner_only: true },
			{ field: 'director', group: 'library' }
		]);
		expect(g.video).toEqual({ open: ['tag'], ownerOnly: ['matched'] });
		expect(g.person.map((f) => f.field)).toEqual(['age']);
		expect(g.library).toEqual({ open: ['director'], ownerOnly: ['container'] });
	});
	it('words coverage in whole percent, under 1% for a share that rounds to nothing', () => {
		expect(coverageText({ known: 64, of: 100 })).toBe('known for 64% of people');
		expect(coverageText({ known: 2, of: 3 })).toBe('known for 67% of people');
		expect(coverageText({ known: 1, of: 300 })).toBe('known for under 1% of people');
		expect(coverageText({ known: 0, of: 300 })).toBe('known for 0% of people');
		expect(coverageText({ known: 0, of: 0 })).toBe('');
		expect(coverageText({})).toBe('');
	});
});

describe('libraryFields', () => {
	it('keeps only the mapped video fields from the server list', () => {
		const got = libraryFields([
			{ field: 'tag', group: 'video' },
			{ field: 'age', group: 'person', kind: 'number', known: 5, of: 8 },
			{ field: 'director', group: 'library', kind: 'text', label: 'Director' }
		]);
		expect(got.map((f) => f.field)).toEqual(['director']);
	});
});

// §53.2 W1. The nodes are the server's own JSON (internal/query DisplayNode).
describe('star patterns (P0-14)', () => {
	const phrase: QueryNode = { kind: 'cond', expr: 'title:"star wars"*', field: 'title', op: '*', value: '"star wars"*', label: 'star wars*', field_label: 'Title' };
	const sci: QueryNode = { kind: 'cond', expr: 'tag:sci*', field: 'tag', op: '*', value: 'sci*', label: 'sci*' };
	const named = (field: string, v: string): QueryNode => ({ kind: 'cond', expr: `${field}:${v}`, field, op: '*', value: v, label: v });
	const labels = (n: QueryNode) => {
		const m = toChips(n);
		if (m.kind !== 'chips') throw new Error('not chips');
		return m.items.flatMap((i) => (i.kind === 'chip' ? [i.chip.label] : i.members.flat().map((c) => c.label)));
	};

	it('shows the pattern as typed, a Tag or person chip naming its field', () => {
		expect(condLabel(phrase)).toBe('Title: star wars*');
		expect(condLabel(sci)).toBe('Tag: sci*');
		expect(condLabel(named('person', 'har*'))).toBe('Person: har*');
		expect(condLabel(named('studio', 'para*'))).toBe('Studio: para*');
		expect(condLabel(named('category', 'sci*'))).toBe('Category: sci*');
		expect(labels(fill(and(phrase, not(named('person', '*ford')), not(sci))))).toEqual(['Title: star wars*', 'not Person: *ford', 'not Tag: sci*']);
	});

	it('leaves the chip of an exact name with a real star as the name alone', () => {
		expect(condLabel(tag(9, 'm*a*s*h'))).toBe('m*a*s*h');
	});

	it('keeps the server text in Edit as text, quotes included', () => {
		const tree = fill(and(phrase, or(sci, action), not(named('person', '"harrison f"*'))));
		expect(printNames(tree)).toBe('title:"star wars"* (tag:sci* OR tag:action) -person:"harrison f"*');
		// A phrase pattern on a name: its label alone would come back as the literal "star wars*".
		expect(printNames({ ...sci, expr: 'tag:"star wars"*', value: '"star wars"*', label: 'star wars*' })).toBe('tag:"star wars"*');
	});

	it('keeps a real star literal in Edit as text and in a suggestion', () => {
		expect(printNames(tag(9, 'm*a*s*h'))).toBe('tag:"m*a*s*h"');
		expect(printNames({ kind: 'cond', expr: 'title:"star*"', field: 'title', op: '=', value: 'star*', label: 'star*', field_label: 'Title' })).toBe('title:"star*"');
		expect(quoteValue('m*a*s*h')).toBe('"m*a*s*h"');
		expect(quoteValue('mash')).toBe('mash');
	});

	it('draws and prints a pattern inside a person bracket', () => {
		const name: QueryNode = { ...named('name', '"harrison f"*'), label: 'harrison f*', field_label: 'Name' };
		const born: QueryNode = { ...named('birthplace', '*york'), field_label: 'Birthplace' };
		const tree = fill(and(comedy, { kind: 'person', expr: '', items: [and(name, not(born))] }));
		expect(labels(tree)).toEqual(['comedy', 'Name: harrison f*', 'not Birthplace: *york']);
		expect(printNames(tree)).toBe('tag:comedy person:(name:"harrison f"* -birthplace:*york)');
		expect(exprWithout(tree, [1, 0, 1])).toBe('tag:4 person:(name:"harrison f"*)');
	});

	it('suggests nothing in a pattern, wherever the caret is in its value', () => {
		const at = (text: string, caret = text.length) => caretContext(text, caret);
		for (const s of ['tag:sci*', 'tag:*', '-person:*ford', 'tag:"star wars"*', 'tag:*"star wars', 'tag:"m*a"*', 'person:(name:har*']) {
			expect(at(s), s).toEqual({ kind: 'none' });
		}
		expect(at('tag:sci*', 6)).toEqual({ kind: 'none' }); // before the star
		expect(at('tag:"star wars"*', 9)).toEqual({ kind: 'none' });
	});

	it('still suggests for a quoted star, and for a term beside a pattern', () => {
		expect(caretContext('tag:"m*a', 8)).toMatchObject({ kind: 'value', field: 'tag', prefix: 'm*a' });
		expect(caretContext('title:star* tag:co', 18)).toMatchObject({ kind: 'value', field: 'tag', prefix: 'co' });
	});
});

// §57 W1 (P0-16): People leaves a query out of its name search, but a name can look like one.
describe('hasFieldCondition', () => {
	it.each(['tag:', 'tag:a duration:<2m', '(tag:a', '-tag:a', 'person:(age:<30)'])('%s has one', (q) =>
		expect(hasFieldCondition(q)).toBe(true)
	);
	it.each(['', 'jane', 'Jane (II)', '-jane', 'Jane OR', '"tag:a"'])('%s has none', (q) => expect(hasFieldCondition(q)).toBe(false));
});

// §57 W1 (P0-16): on the People page a query of `tag:` alone filters that list.
describe('isTagQuery', () => {
	it.each([
		'tag:"story time"',
		'tag:sto',
		'tag:',
		'TAG:a -tag:b',
		'(tag:a OR tag:b*) AND NOT tag:"c d"',
		'-(tag:a tag:b)',
		'tag:"duration:<2m"'
	])('%s is only Tags', (q) => expect(isTagQuery(q)).toBe(true));
	it.each([
		'',
		'story',
		'()',
		'tag:a story',
		'tag:a - tag:b',
		'tag:a duration:<2m',
		'tag:a OR studio:b',
		'person:(tag:a)',
		'tag:a "tag:b"',
		'tag:a or tag:b',
		'tags:a'
	])('%s is not', (q) => expect(isTagQuery(q)).toBe(false));
});
