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

// The line left under a row after a save. Nothing to add when nobody needed the tag.
export function savedLine(tag: string, existing: 'now' | 'refresh', taggedNow: number): string {
	if (existing === 'refresh') return 'Saved. Each match is tagged when it is next refreshed.';
	if (!taggedNow) return 'Saved.';
	return `Saved. ${taggedNow} more ${taggedNow === 1 ? 'person is' : 'people are'} tagged “${tag}”.`;
}

export function deletedLine(tag: string, lost: number): string {
	return `Mapping deleted.${lost ? ` ${peopleCount(lost)} lost “${tag}”.` : ''}`;
}
