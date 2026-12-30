// What the owner reads about tag mappings (F100, docs/design/provider-value-tags-handoff.md),
// shared by the person page and the owner's Tag mappings list.
import type { TagMapping, TagMatch } from '#lib/types.ts';
import { peopleCount } from '#lib/format.ts';

// What TagMappingEditor hands back once a write has landed. `mapping` is null after a delete.
export interface TagMappingResult {
	line: string;
	mapping: TagMapping | null;
}

// "is “British”", or "ends with “United Kingdom”".
export function matchText(m: Pick<TagMatch, 'match_kind' | 'value'>): string {
	return `${m.match_kind === 'ending' ? 'ends with' : 'is'} “${m.value}”`;
}

// "“british”", "“british” and “european”", "“a”, “b” and “c”".
export function quotedList(names: string[]): string {
	const quoted = names.map((n) => `“${n}”`);
	return quoted.length < 2 ? quoted.join('') : `${quoted.slice(0, -1).join(', ')} and ${quoted.at(-1)}`;
}

// The line left under a row after a save. `onlyAdded` is the tag, when adding it was all that
// the save did.
export function savedLine(s: {
	existing: 'now' | 'refresh';
	changed: number;
	onlyAdded?: string;
	tookOff: boolean;
}): string {
	if (s.existing === 'refresh') {
		return `Saved. Each match ${s.tookOff ? 'changes' : 'is tagged'} when it is next refreshed.`;
	}
	if (!s.changed) return 'Saved.';
	if (s.onlyAdded) {
		return `Saved. ${s.changed} more ${s.changed === 1 ? 'person is' : 'people are'} tagged “${s.onlyAdded}”.`;
	}
	return `Saved. Tags changed on ${peopleCount(s.changed)}.`;
}

// `tags` are the names the mapping gave.
export function deletedLine(tags: string[], lost: number): string {
	const what = tags.length === 1 ? `“${tags[0]}”` : 'a tag';
	return `Mapping deleted.${lost ? ` ${peopleCount(lost)} lost ${what}.` : ''}`;
}
