import { describe, it, expect } from 'vitest';
import {
	releaseYear,
	formatYear,
	formatDuration,
	resolutionBucket,
	providerFromWinningSource,
	soleProvider,
	rowProvenance,
	calculatedFrom,
	filmAvailability,
	filterByName,
	sortExternalLinks,
	isHttpUrl
} from './format';
import type { ExternalLink } from './types';

describe('filmAvailability', () => {
	it.each([
		[{ has_full_film: true }, 'Full film'],
		[{ has_full_film: true, video_count: 1 }, 'Full film - 1 scene'],
		[{ has_full_film: true, video_count: 2 }, 'Full film - 2 scenes'],
		[{ video_count: 1 }, '1 scene'],
		[{ video_count: 2 }, '2 scenes'],
		[{}, 'Unavailable']
	])('%o reads "%s"', (film, want) => {
		expect(filmAvailability(film)).toBe(want);
	});
});

describe('formatYear', () => {
	// Regression: recorded_at is a UTC instant. Reading the year in local time made
	// a midnight-UTC date (e.g. a Jan-1 release) roll back a year for viewers west
	// of UTC. getUTCFullYear keeps it stable regardless of the runner's timezone.
	it('reads a midnight-UTC date as its UTC year', () => {
		expect(formatYear('2021-01-01T00:00:00Z')).toBe('2021');
		expect(formatYear('2020-01-01T00:00:00Z')).toBe('2020');
	});

	it('returns empty for missing or unparseable input', () => {
		expect(formatYear(null)).toBe('');
		expect(formatYear(undefined)).toBe('');
		expect(formatYear('')).toBe('');
		expect(formatYear('not-a-date')).toBe('');
	});
});

describe('formatDuration', () => {
	it('renders M:SS under an hour and H:MM:SS at or over an hour', () => {
		expect(formatDuration(2899)).toBe('48:19');
		expect(formatDuration(7092)).toBe('1:58:12');
		expect(formatDuration(0)).toBe('0:00');
	});
});

describe('resolutionBucket', () => {
	it('classifies by width with the ADR-012 boundaries', () => {
		expect(resolutionBucket(854)).toBe('SD');
		expect(resolutionBucket(1280)).toBe('HD');
		expect(resolutionBucket(1920)).toBe('FHD');
		expect(resolutionBucket(3840)).toBe('4K');
	});
});

describe('providerFromWinningSource', () => {
	it('strips baseline namespaces (incl. the F45 computed guard) and keeps provider names', () => {
		expect(providerFromWinningSource('tmdb:bio')).toBe('tmdb');
		expect(providerFromWinningSource('file:Title')).toBe('');
		expect(providerFromWinningSource('record:name')).toBe('');
		expect(providerFromWinningSource('manual:genres')).toBe('');
		// F45: a computed winning source must never resolve to a phantom "computed" provider.
		expect(providerFromWinningSource('computed:age')).toBe('');
		expect(providerFromWinningSource(undefined)).toBe('');
	});
});

describe('soleProvider', () => {
	it('names the provider only when every field resolves from it', () => {
		expect(soleProvider([{ winning_source: 'tmdb:release_date' }])).toBe('tmdb');
		expect(soleProvider([{ winning_source: 'p1:a' }, { winning_source: 'p1:b' }])).toBe('p1');
	});
	it('is empty for mixed providers, a custom/baseline row, or no rows (HOLODEX-95)', () => {
		expect(soleProvider([{ winning_source: 'p1:a' }, { winning_source: 'p2:b' }])).toBe('');
		// A custom row voids the note; otherwise the hoisted note would claim it too.
		expect(soleProvider([{ winning_source: 'p1:a' }, { winning_source: 'manual:b' }])).toBe('');
		expect(soleProvider([{ winning_source: 'manual:release_date' }])).toBe('');
		expect(soleProvider([])).toBe('');
	});
});

describe('rowProvenance', () => {
	it('gives a provider icon, a custom pill, or nothing for a baseline', () => {
		expect(rowProvenance('p1:release_date')).toEqual({ provider: 'p1', manual: false });
		expect(rowProvenance('manual:release_date')).toEqual({ provider: '', manual: true });
		expect(rowProvenance('record:name')).toBeNull();
		expect(rowProvenance(undefined)).toBeNull();
	});
});

describe('calculatedFrom', () => {
	it('builds the "calculated from …" phrase with a serial-comma join', () => {
		expect(calculatedFrom(['Born'])).toBe('calculated from Born');
		expect(calculatedFrom(['Born', 'Died'])).toBe('calculated from Born and Died');
		expect(calculatedFrom(['A', 'B', 'C'])).toBe('calculated from A, B, and C');
		expect(calculatedFrom([])).toBe('');
	});
});

describe('filterByName', () => {
	// HOLODEX-461: a row labelled by its Displayed As spelling must be findable by
	// that spelling, and still by its canonical name (search matches both too).
	const people = [{ name: 'Alpha', display_name: 'Zulu' }, { name: 'Bravo' }];

	it('matches the display spelling or the canonical name', () => {
		expect(filterByName(people, 'zul')).toEqual([people[0]]);
		expect(filterByName(people, 'alph')).toEqual([people[0]]);
		expect(filterByName(people, 'BRAV')).toEqual([people[1]]);
	});
});


describe('sortExternalLinks', () => {
	// HOLODEX-266/ADR-083 D3: the multi-badge row orders by display label, not
	// insertion/backend row order, so it's stable across reloads regardless of
	// which provider ran last.
	it('orders by label alphabetically, independent of input order', () => {
		const links: ExternalLink[] = [
			{ provider: 'x', label: 'X-Provider', url: 'https://x.example/1' },
			{ provider: 'imdb', label: 'IMDb', url: 'https://imdb.example/1' },
			{ provider: 'tmdb', label: 'TMDB', url: 'https://tmdb.example/1' }
		];
		expect(sortExternalLinks(links).map((l) => l.label)).toEqual(['IMDb', 'TMDB', 'X-Provider']);
	});

	it('does not mutate the input array', () => {
		const links: ExternalLink[] = [
			{ provider: 'tmdb', label: 'TMDB' },
			{ provider: 'imdb', label: 'IMDb' }
		];
		const original = [...links];
		sortExternalLinks(links);
		expect(links).toEqual(original);
	});

	it('handles a degraded (no-url) badge the same as a resolved one', () => {
		const links: ExternalLink[] = [
			{ provider: 'tmdb', label: 'TMDB', url: 'https://tmdb.example/1' },
			{ provider: 'unknown', label: 'Unknown' }
		];
		expect(sortExternalLinks(links).map((l) => l.label)).toEqual(['TMDB', 'Unknown']);
	});
});

describe('isHttpUrl', () => {
	// The provider-link badge's XSS gate (ProviderLinkBadge.svelte): only http(s)
	// values may become an `href`, since Svelte doesn't sanitize it and a
	// provider-declared link_template could otherwise emit javascript:/data:/etc.
	it('accepts http and https, case-insensitively', () => {
		expect(isHttpUrl('https://example.com/x')).toBe(true);
		expect(isHttpUrl('HTTP://example.com/x')).toBe(true);
	});

	it('rejects non-http(s) schemes and non-URLs', () => {
		expect(isHttpUrl('javascript:alert(1)')).toBe(false);
		expect(isHttpUrl('data:text/html,x')).toBe(false);
		expect(isHttpUrl('mailto:a@b.com')).toBe(false);
		expect(isHttpUrl('not a url')).toBe(false);
		expect(isHttpUrl('')).toBe(false);
	});
});

// releaseYear must stay in step with filmReleaseYear (internal/api/film_year.go) — the
// server parses release_date to FILL films.year, the client parses it to decide whether
// the year and the release date DISAGREE. If the two ever diverge, the page would report
// a disagreement the server does not see, or stay silent about one it does. The cases
// below mirror TestFilmReleaseYear one for one.
describe('releaseYear', () => {
	const cases: Array<[string, string | null | undefined, number]> = [
		['contract-preferred full date', '2001-07-20', 2001],
		['bare year', '2001', 2001],
		['leading and trailing space', '  1999-01-01  ', 1999],
		['slash-separated date still leads with the year', '2001/07/20', 2001],

		// Everything below must yield 0, not a plausible-looking number.
		['empty', '', 0],
		['undefined', undefined, 0],
		['null', null, 0],
		['too short to hold a year', '201', 0],
		['day-first date would otherwise parse the day as a year', '20-07-2001', 0],
		['non-numeric', 'soon', 0],
		['partially numeric', '20x1-07-20', 0],
		['explicit zero is not a release year', '0000-01-01', 0]
	];

	for (const [name, input, want] of cases) {
		it(name, () => {
			expect(releaseYear(input)).toBe(want);
		});
	}
});

describe('people beside a tag count (F97)', () => {
	it('counts people only where the video count is 0', async () => {
		const { peopleCount, peopleOnly, usageCount } = await import('./format');
		expect(peopleCount(1)).toBe('1 person');
		expect(peopleOnly({ people_count: 3 })).toBe('3 people');
		expect(peopleOnly({ video_count: 1, people_count: 3 })).toBe('');
		expect(peopleOnly({})).toBe('');
		expect(usageCount({ people_count: 3 })).toBe('0 videos · 3 people');
		expect(usageCount({ video_count: 8, people_count: 3 })).toBe('8 videos');
		expect(usageCount({})).toBe('0 videos');
	});
});

describe('hiddenReason', () => {
	it('is empty with nothing hidden', async () => {
		const { hiddenReason } = await import('./format');
		expect(hiddenReason({})).toEqual([]);
		expect(hiddenReason({ missing_count: 0, trashed_count: 0 })).toEqual([]);
	});
	it('names missing (warn) before trash (muted), each only when non-zero', async () => {
		const { hiddenReason } = await import('./format');
		expect(hiddenReason({ missing_count: 3 })).toEqual([{ text: '3 missing', warn: true }]);
		expect(hiddenReason({ trashed_count: 2 })).toEqual([{ text: '2 in trash', warn: false }]);
		expect(hiddenReason({ missing_count: 1, trashed_count: 1 })).toEqual([
			{ text: '1 missing', warn: true },
			{ text: '1 in trash', warn: false }
		]);
	});
});
