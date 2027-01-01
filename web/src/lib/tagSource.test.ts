import { describe, expect, it } from 'vitest';
import type { PersonFileTag, ResolvedField, Tag } from '#lib/types.ts';
import { personFileTagChip, suggestionLines, suggestionRows, syncScopeText, syncTotal, tagFileStatus, tagSourceLines } from '#lib/tagSource.ts';
import { setWrites, tagSetDiff } from '#lib/writebackCockpit.ts';

// F98 (HOLODEX-690, testing-strategy §58): the words the owner reads.
const mara = { id: 1, name: 'Mara Ellison' };
const jon = { id: 2, name: 'Jon Reyes' };
const tag = (over: Partial<Tag>) => ({ id: 5, name: 'british', ...over }) as Tag;
const person = (over: Partial<PersonFileTag>) =>
	personFileTagChip({ id: 5, name: 'british', people: [mara], saved: true, on_file: true, ...over });

describe('tagSourceLines', () => {
	it.each([
		[tag({ source: 'file' }), ['From the media file']],
		[tag({ source: 'manual' }), ['Set in Holodex']],
		[tag({ source: 'provider:provider-1' }), ['From provider-1']],
		[tag({ source: 'file', from_people: [mara] }), ['From the media file', 'From Mara Ellison, an actor']],
		[person({}), ['From Mara Ellison, an actor']],
		[person({ people: [mara, jon] }), ['From Mara Ellison and Jon Reyes, actors']],
		[person({ people: [mara, jon, { id: 3, name: 'Ana' }] }), ['From Mara Ellison, Jon Reyes and Ana, actors']],
		[person({ people: [], saved: false }), ['Came from an actor']],
		[tag({ mapped_from: [{ label: 'Nationality', value: 'British' }] }), ['From Nationality “British”']],
		[
			tag({ mapped_from: [{ label: 'Nationality', value: 'UK' }, { label: 'Nationality', value: 'UK' }], source: 'manual' }),
			['From Nationality “UK”', 'Set in Holodex']
		],
		[tag({}), []] // off the media page a tag has no source
	])('%#', (t, want) => expect(tagSourceLines(t)).toEqual(want));
});

describe('tagFileStatus', () => {
	it.each([
		[tag({ written: true, on_file: true }), 'On the file'],
		[tag({ written: true, on_file: false }), 'Pending file write'],
		[tag({ written: false, on_file: true }), 'On the file — writeback is off, so the next writeback removes it'],
		[tag({ written: false, on_file: false }), 'Kept in Holodex only — writeback is off for this tag'],
		[person({ people: [], saved: false }), 'No longer saved — the next writeback removes it'],
		[tag({ source: 'person', written: true, on_file: false }), 'Pending file write'],
		[tag({ source: 'person', written: false, on_file: false }), 'Not saved from actors'],
		[person({ on_file: undefined }), undefined]
	])('%#', (t, want) => expect(tagFileStatus(t)).toBe(want));
});

// F102 (HOLODEX-685, testing-strategy §71).
describe('suggestions', () => {
	const from = (id: number, people: { id: number; name: string }[], on_file?: boolean) => ({ id, name: `tag ${id}`, people, on_file });
	it('names every actor, and what + does or that the file still has it', () => {
		expect(suggestionLines(from(1, [jon, mara], false))).toEqual({
			source: 'Suggested from Jon Reyes and Mara Ellison',
			status: 'Adds it to this video'
		});
		expect(suggestionLines(from(1, [jon], true)).status).toBe('No longer saved — the next writeback removes it');
	});
	it("groups by actor in the page's order, a shared tag under its first only", () => {
		const rows = suggestionRows([from(1, [mara]), from(2, [jon, mara]), from(3, [jon])], [jon, { id: 9 }, mara]);
		expect(rows.map((r) => [r.person.name, r.tags.map((t) => t.id)])).toEqual([
			['Jon Reyes', [2, 3]],
			['Mara Ellison', [1]]
		]);
	});
	it('keeps two actors with one name apart', () => {
		const twin = { id: 7, name: 'Jon Reyes' };
		expect(suggestionRows([from(1, [jon]), from(2, [twin])], [jon, twin])).toHaveLength(2);
	});
});

describe('syncScopeText', () => {
	const text = (tagged: number, from_actors: number, leaving: number, on = true) =>
		syncScopeText({ tagged, from_actors, leaving }, on);
	it('says what a sync writes', () => {
		expect(text(5, 0, 0)).toBe('Writes 5 videos with this tag.');
		expect(text(1, 0, 0)).toBe('Writes 1 video with this tag.');
		expect(text(12, 29, 0)).toBe('Writes 41 videos: 12 with this tag, 29 through their actors.');
		expect(text(0, 29, 0)).toBe('Writes 29 videos through their actors.');
		expect(text(5, 0, 3)).toBe('Writes 5 videos with this tag. 3 files will lose it.');
		expect(text(0, 0, 1)).toBe('1 file will lose it.');
	});
	it('claims nothing about actors while their switch is off', () => {
		expect(text(0, 0, 0)).toBe('No video has this tag, itself or from an actor.');
		expect(text(0, 0, 0, false)).toBe('No video has this tag itself.');
		expect(syncTotal({ tagged: 1, from_actors: 2, leaving: 3 })).toBe(6);
	});
});

describe('setWrites', () => {
	const row = (own: number, actors: number) =>
		({
			canonical: 'genres',
			values: [],
			items: [
				...Array.from({ length: own }, (_, i) => ({ value: `own ${i}`, sources: ['tags'] })),
				...Array.from({ length: actors }, (_, i) => ({ value: `actor ${i}`, sources: ['person'] }))
			]
		}) as unknown as ResolvedField;
	it.each([
		[2, 0, 'the 2 applied tags'],
		[1, 1, 'the 1 applied tag and 1 from an actor'],
		[2, 2, 'the 2 applied tags and 2 from actors'],
		[0, 1, '1 tag from an actor'],
		[0, 3, '3 tags from actors']
	])('%i own, %i from actors', (own, actors, want) => {
		const f = row(own, actors);
		expect(setWrites(f, tagSetDiff(f))).toBe(want);
	});
});
