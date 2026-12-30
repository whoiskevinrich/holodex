// Links from a value on a person's page to everyone who shows it (F101,
// docs/design/clickable-attribute-values-handoff.md). The server says which values can be
// links (`filterable`); no page or component has a rule of its own.
import type { ResolvedField } from './types';

/** The People list filtered to one value, or undefined when the value isn't a link. */
export function valueHref(field: ResolvedField, value: string): string | undefined {
	if (!field.filterable?.includes(value)) return undefined;
	return `/people?${new URLSearchParams({ attr: field.canonical, value })}`;
}

/** A value link's accessible name; it starts with the text on screen. */
export const valueLinkName = (value: string, label: string) => `${value}, see everyone with this ${label}`;
export const valueLinkTitle = (value: string, label: string) => `See everyone with ${label} “${value}”`;

/** An attribute's key written as words, for a chip whose name the server didn't give. */
export function keyAsWords(key: string): string {
	const words = key.trim().replace(/_+/g, ' ').trim();
	return words.charAt(0).toUpperCase() + words.slice(1);
}
