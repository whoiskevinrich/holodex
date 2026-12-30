// What the owner reads about a tag and a video's file (F98, HOLODEX-690,
// docs/design/person-tag-writeback-handoff.md): where a tag on a video came from, whether the
// file has it, and what a tag's sync will write.
import type { EntityRef, PersonFileTag, Tag, TagWritebackCounts } from '#lib/types.ts';
import { videoCount } from '#lib/format.ts';

// Tag.source of a tag that is on a video's file only because of an actor. The server never
// sends it: personFileTagChip sets it, so one chip draws both kinds.
export const PERSON_SOURCE = 'person';

export function personFileTagChip(t: PersonFileTag): Tag {
	return {
		id: t.id ?? 0,
		name: t.name,
		source: PERSON_SOURCE,
		from_people: t.people,
		written: t.saved,
		on_file: t.on_file
	} as Tag;
}

function andList(names: string[]): string {
	return names.length < 2 ? names.join('') : `${names.slice(0, -1).join(', ')} and ${names.at(-1)}`;
}

export function actorNames(people: readonly EntityRef[]): string {
	return people.map((p) => p.name).join(', ');
}

// One line per source. Empty where a tag has none: off the media page, except a person's tag that
// a mapping gave (F100). Two mappings can read the same, so repeats are dropped.
export function tagSourceLines(tag: Tag): string[] {
	const lines = [...new Set((tag.mapped_from ?? []).map((m) => `From ${m.label} “${m.value}”`))];
	if (tag.source === 'file') lines.push('From the media file');
	else if (tag.source === 'manual') lines.push('Set in Holodex');
	else if (tag.source?.startsWith('provider:')) lines.push(`From ${tag.source.slice('provider:'.length)}`);
	const people = tag.from_people ?? [];
	if (people.length) {
		lines.push(`From ${andList(people.map((p) => p.name))}, ${people.length === 1 ? 'an actor' : 'actors'}`);
	} else if (tag.source === PERSON_SOURCE) {
		lines.push('Came from an actor');
	}
	return lines;
}

// The file status line; undefined while the file's tags are unknown.
export function tagFileStatus(tag: Tag): string | undefined {
	if (tag.on_file === undefined || tag.written === undefined) return undefined;
	if (tag.written) return tag.on_file ? 'On the file' : 'Pending file write';
	if (!tag.on_file) return 'Kept in Holodex only — writeback is off for this tag';
	return tag.source === PERSON_SOURCE
		? 'No longer saved — the next writeback removes it'
		: 'On the file — writeback is off, so the next writeback removes it';
}

export function syncTotal(c: TagWritebackCounts): number {
	return c.tagged + c.from_actors + c.leaving;
}

// The tag page's Sync to files text. fromPeople is the tag's actor switch: with it off the
// counts say nothing about actors, so the empty line doesn't either.
export function syncScopeText(c: TagWritebackCounts, fromPeople: boolean): string {
	const parts: string[] = [];
	if (c.tagged && c.from_actors) {
		parts.push(
			`Writes ${videoCount(c.tagged + c.from_actors)}: ${c.tagged} with this tag, ${c.from_actors} through their actors.`
		);
	} else if (c.tagged) {
		parts.push(`Writes ${videoCount(c.tagged)} with this tag.`);
	} else if (c.from_actors) {
		parts.push(`Writes ${videoCount(c.from_actors)} through ${c.from_actors === 1 ? 'its' : 'their'} actors.`);
	}
	if (c.leaving) parts.push(`${c.leaving} file${c.leaving === 1 ? '' : 's'} will lose it.`);
	if (parts.length) return parts.join(' ');
	return fromPeople ? 'No video has this tag or an actor who does.' : 'No video has this tag.';
}
