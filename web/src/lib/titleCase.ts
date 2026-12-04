// Title Case for a video title (F92, docs/specs/video-title-case.md P0-1). Pure, so the media
// page's suggestion line and NameEditControl's Title Case button share one conversion.

// Stay lowercase unless first, last, or right after a colon or dash (spec RD2).
const SMALL = new Set([
	'a', 'an', 'the', 'and', 'but', 'or', 'nor', 'for', 'so', 'yet', 'as', 'at', 'by', 'in',
	'of', 'off', 'on', 'per', 'to', 'up', 'via', 'vs'
]);

const LOWER = /\p{Ll}/u;
const UPPER = /\p{Lu}/u;
const BREAK_AFTER = /[:\-–—]$/;

/** True when the title has cased letters and they are all lowercase or all uppercase. */
export function isOneCase(title: string): boolean {
	return LOWER.test(title) !== UPPER.test(title);
}

function convertPart(part: string, keepCapitals: boolean, small: boolean): string {
	const lead = part.match(/[\p{L}\p{N}]/u)?.[0];
	// No letters (punctuation, a dash) or a leading digit (`2nd`, `1080p`): kept as is.
	if (!lead || /\p{N}/u.test(lead)) return part;
	// In a title that already mixes cases, a capital marks a word the owner fixed (`iPhone`,
	// `NYC`), so it is kept (spec RD3).
	if (keepCapitals && UPPER.test(part)) return part;
	const lower = part.toLowerCase();
	if (small && SMALL.has(lower.replace(/^[^\p{L}]+|[^\p{L}]+$/gu, ''))) return lower;
	return lower.replace(/\p{L}/u, (c) => c.toUpperCase());
}

/** Converts a title to Title Case. Idempotent; changes letter case only. */
export function toTitleCase(title: string): string {
	const keepCapitals = !isOneCase(title);
	const tokens = title.split(/(\s+)/);
	const words = tokens.map((t, i) => (i % 2 === 0 && t !== '' ? i : -1)).filter((i) => i >= 0);
	return tokens
		.map((token, i) => {
			const at = words.indexOf(i);
			if (at < 0) return token;
			const edge = at === 0 || at === words.length - 1 || BREAK_AFTER.test(tokens[words[at - 1]]);
			// A word joined by a hyphen or an unspaced en/em dash converts every part
			// (`self-made` → `Self-Made`, `end—a` → `End—A`); the separators are kept as parts
			// of their own, and the small-word rule is for whole words only.
			const parts = token.split(/([-–—])/);
			return parts
				.map((p) => convertPart(p, keepCapitals, parts.length === 1 && !edge))
				.join('');
		})
		.join('');
}

/** The suggestion's condition from the title alone (spec P0-2; the caller adds the decision check). */
export function suggestTitleCase(title: string): string | null {
	if (!isOneCase(title)) return null;
	const next = toTitleCase(title);
	return next === title ? null : next;
}
