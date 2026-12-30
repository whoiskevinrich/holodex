import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { userEvent, type Locator } from 'vitest/browser';
import type { EnrichCandidate } from '#lib/types.ts';
import { rowsAppearUnderPointer } from '#lib/test/restingPointer.ts';
import EnrichPicker from './enrichment/EnrichPicker.svelte';
import CategoryPicker from './entity/CategoryPicker.svelte';
import EntityPicker from './entity/EntityPicker.svelte';
import EntityPickerDialog from './entity/EntityPickerDialog.svelte';
import PersonPicker from './entity/PersonPicker.svelte';
import StudioPicker from './entity/StudioPicker.svelte';
import TagAddInput from './entity/TagAddInput.svelte';
import FilmAttachDialog from './film/FilmAttachDialog.svelte';
import FilmStudioCascadeDialog from './film/FilmStudioCascadeDialog.svelte';
import FieldConditions from './sort/FieldConditions.svelte';

// HOLODEX-713 (testing-strategy §68): in every picker, rows that appear under a resting pointer
// leave the highlight alone, so the keyboard takes the row it would with no mouse; moving the
// pointer still highlights. The nav box's lists are in routes/layout.svelte.test.ts.
const { api } = vi.hoisted(() => ({
	api: { search: vi.fn(), listCategories: vi.fn(), listFilms: vi.fn(), assignCategoryTags: vi.fn(), cascadeFilmStudio: vi.fn() }
}));
vi.mock('#lib/api.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/api.ts')>()),
	api
}));

const rows = [
	{ id: 1, name: 'Har One' },
	{ id: 2, name: 'Har Two' }
];
const took = vi.fn();
const noop = () => {};

beforeEach(() => {
	took.mockReset();
	api.search.mockResolvedValue({ people: rows, studios: rows, tags: rows });
	api.listCategories.mockResolvedValue({ items: rows.map((r) => ({ ...r, tag_count: 1 })) });
	api.listFilms.mockResolvedValue({ items: rows });
	api.assignCategoryTags.mockImplementation(async (id: number) => took(id));
	api.cascadeFilmStudio.mockImplementation(async (_: number, req: { manual_value: string }) => {
		took(req.manual_value);
		return { results: [], batch_id: '' };
	});
});

type Screen = Pick<Locator, 'getByRole' | 'getByText'>;
interface Case {
	mount: () => Promise<Screen>;
	/** Which row is highlighted when the rows appear; null for none. */
	first?: string | null;
	/** Brings the rows up / takes them away. Typing alone, unless given. */
	show?: (box: Locator) => Promise<unknown>;
	hide?: (box: Locator) => Promise<unknown>;
	/** The keys that take a row, from the search box. */
	keys?: string;
	/** What the keys took: the callback's argument, or else what the screen then shows. */
	takes?: string | number;
	shows?: (screen: Screen) => Locator;
}

const provider = 'provider-1';
let searchText = '';
const candidates = rows.map((r) => ({ external_id: `x${r.id}`, namespace: provider, label: r.name, confidence: 1 }) as EnrichCandidate);

const cases: Record<string, Case> = {
	EnrichPicker: {
		mount: () =>
			render(EnrichPicker, {
				entityName: 'har',
				entityType: 'person',
				provider,
				resolve: async () => ({ candidates }),
				apply: async (_: string, id: string) => (took(id), { enriched: [] }),
				dismiss: async () => {},
				onclose: noop,
				onapplied: noop
			}),
		// Enter searches, and only text other than the last search's.
		show: async (box) => {
			await box.fill((searchText = searchText === 'har' ? 'harr' : 'har'));
			await userEvent.keyboard('{Enter}');
		},
		takes: 'x1'
	},
	CategoryPicker: {
		mount: () => render(CategoryPicker, { tagIds: [9], mode: 'add', onclose: noop, onapplied: noop }),
		takes: 1
	},
	EntityPicker: {
		mount: () => render(EntityPicker, { entityType: 'person', canonicalId: 9, canonicalName: 'Mara', onclose: noop, onmerged: noop }),
		shows: (screen) => screen.getByText(/“Har One” becomes an alias/)
	},
	EntityPickerDialog: {
		mount: () => render(EntityPickerDialog, { kind: 'person', seedQuery: '', onclose: noop, onselect: (name: string) => took(name) }),
		takes: 'Har One'
	},
	PersonPicker: {
		mount: () => {
			const attach = async (name: string) => (took(name), { ok: true as const });
			return render(PersonPicker, { people: [], hasPeople: false, isOwner: true, open: true, attach, detach: attach });
		},
		takes: 'Har One'
	},
	StudioPicker: {
		mount: async () => {
			const decide = async (_: string, name?: string) => (took(name), { ok: true as const });
			const screen = await render(StudioPicker, { hasStudio: false, isOwner: true, decide });
			await screen.getByRole('button', { name: '+ Add studio' }).click();
			return screen;
		},
		takes: 'Har One'
	},
	'TagAddInput, Enter': {
		mount: () => render(TagAddInput, { exclude: new Set<number>(), onpick: (name: string) => took(name), onclose: noop }),
		first: null,
		takes: 'har'
	},
	'TagAddInput, Tab': {
		mount: () => render(TagAddInput, { exclude: new Set<number>(), onpick: (name: string) => took(name), onclose: noop }),
		first: null,
		keys: '{Tab}',
		takes: 'Har One'
	},
	FilmStudioCascadeDialog: {
		mount: () =>
			render(FilmStudioCascadeDialog, {
				filmId: 1,
				filmName: 'Film',
				attachedVideoCount: 1,
				currentStudios: [],
				videoTitles: new Map<number, string>(),
				onclose: noop,
				onviewprogress: noop
			}),
		takes: 'Har One'
	},
	// Enter in this search box takes nothing; Tab goes past "+ Create" to the highlighted row.
	FilmAttachDialog: {
		mount: () => render(FilmAttachDialog, { videoId: 1, onclose: noop, onattached: noop }),
		keys: '{Tab}{Tab}{Enter}',
		shows: (screen) => screen.getByRole('heading', { name: 'Har One' })
	},
	FieldConditions: {
		mount: () =>
			render(FieldConditions, {
				fields: rows.map((r) => ({ key: `k${r.id}`, label: r.name })),
				conds: [],
				onchange: (conds) => took(conds[0].key)
			}),
		hide: (box) => box.fill('zzz'),
		takes: 'k1'
	}
};

describe('rows appearing under a resting pointer', () => {
	it.each(Object.entries(cases))('%s', async (_, { mount, first = 'Har One', show, hide, keys = '{Enter}', takes, shows }) => {
		const screen = await mount();
		const box = screen.getByRole('combobox');
		const row = (name: string) => screen.getByRole('option', { name: new RegExp(name) });
		const back = () => (show ? show(box) : box.fill('har'));
		await back();
		await rowsAppearUnderPointer(row('Har Two'), () => (hide ? hide(box) : box.fill('')), back);

		const lit = [...document.querySelectorAll('[role=option][aria-selected=true]')].map((o) => o.textContent?.trim());
		expect(lit).toEqual(first ? [expect.stringContaining(first)] : []);

		// Moving the pointer within the row it already rests on highlights it.
		await row('Har Two').hover({ position: { x: 3, y: 3 } });
		await expect.element(row('Har Two')).toHaveAttribute('aria-selected', 'true');

		// Again, for the keys.
		await rowsAppearUnderPointer(row('Har Two'), () => (hide ? hide(box) : box.fill('')), back);
		await userEvent.keyboard(keys);
		if (shows) await expect.element(shows(screen)).toBeInTheDocument();
		else await expect.poll(() => took.mock.calls).toEqual([[takes]]);
	});
});
