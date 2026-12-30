#!/usr/bin/env node
// The navigation behaviour harness (HOLODEX-475).
//
//   npm --prefix web run nav -- <flags>     (from the repository root; no cd)
//
// The geometry harness measures one page at a time and never moves between pages, so
// the parts of ADR-114 that only exist *across* a navigation were live-QA only
// (testing-strategy §20.3 items 1–5). Each scenario below drives one of them in a real
// browser and asserts on the URL, localStorage and scroll position:
//
//   - a same-route nav click re-derives state from the URL, so filters clear (D2) —
//     SvelteKit reuses the component there, which no unit test can reproduce
//   - arriving by a link writes no storage (D3) — the `$effect` mutant in §20.4 that
//     survives every unit test
//   - Back restores filters, sort and scroll (R7/R8)
//   - a removal exit goes Back when in-app and to the bare list otherwise (D4)
//   - two tabs keep independent views
//
// Prerequisites are the geometry harness's 2–4 (seeded fixture, `backend-stress`,
// `web`); nothing here reads the manifest, so any owner-default-open library with a
// screenful of videos and people works. Deletes are intercepted and answered 204 in
// the browser, so the removal scenarios never touch the fixture.

import { parseArgs } from 'node:util';
import { WIDTHS, open, goto, settle, launch } from './browser.mjs';

let values;
try {
	({ values } = parseArgs({
		options: {
			base: { type: 'string', default: 'http://localhost:5173' },
			only: { type: 'string', multiple: true, default: [] },
			headed: { type: 'boolean', default: false },
			list: { type: 'boolean', default: false },
			help: { type: 'boolean', default: false }
		}
	}));
} catch (err) {
	console.error(`${/** @type {Error} */ (err).message}\nrun with --help for the flags`);
	process.exit(2);
}

if (values.help) {
	console.log(`nav — ADR-114 navigation behaviour against a running app (HOLODEX-475)

  --base <url>   app under test          (default http://localhost:5173)
  --only <key>   run one scenario; repeatable
  --headed       watch it run
  --list         print the scenarios and exit
`);
	process.exit(0);
}

const base = values.base;
const MEDIA_CARD = 'main a[href^="/media/"]';
const PERSON_ROW = 'main a[href^="/people/"]';
const CHIP = '[data-list-chips] button[aria-label^="Remove "]';
const SORT = '[data-list-toolbar] select';

/** A failed expectation; the scenario stops at the first one. */
class Broken extends Error {}

/** @param {unknown} cond @param {string} message */
function expect(cond, message) {
	if (!cond) throw new Broken(message);
}

/** @param {import('playwright').Page} page */
const here = (page) => {
	const u = new URL(page.url());
	return u.pathname + u.search;
};

/** @param {import('playwright').Page} page */
const sortKeys = (page) =>
	page.evaluate(() =>
		Object.fromEntries(Object.entries(localStorage).filter(([k]) => k.startsWith('holodex:sort:')))
	);

/**
 * clickNav follows a header link the way a person does — a client-side navigation, so
 * SvelteKit keeps the page component and only afterNavigate can re-derive its state.
 *
 * @param {import('playwright').Page} page
 * @param {string} href
 * @param {(u: URL) => boolean} arrived
 */
async function clickNav(page, href, arrived) {
	await page.locator(`header nav a[href="${href}"]`).click();
	await page.waitForURL(arrived, { timeout: 5000 });
	await settle(page);
}

/**
 * scrollTo scrolls and waits until the page is actually there: a list still loading
 * rows is too short to reach the target, and the assertion after Back would then
 * compare against a position the page never had.
 *
 * @param {import('playwright').Page} page
 * @param {number} y
 */
async function scrollTo(page, y) {
	await page.evaluate((to) => window.scrollTo(0, to), y);
	await page.waitForFunction((to) => Math.abs(window.scrollY - to) <= 1, y, { timeout: 5000 }).catch(() => {});
	const at = await page.evaluate(() => window.scrollY);
	expect(Math.abs(at - y) <= 1, `could not scroll to ${y} (stuck at ${at}) — the list is too short to test scroll restore`);
}

/**
 * openVisible clicks the first row link fully inside the viewport, so the click never
 * scrolls the page and moves the position Back is supposed to restore. Deep in a
 * whole-list scroll the rows in view are placeholders until their page arrives, so it waits
 * for one first.
 *
 * @param {import('playwright').Page} page
 * @param {string} selector
 * @param {RegExp} detail
 */
async function openVisible(page, selector, detail) {
	// The first such link's index + 1, so none (0) is falsy for waitForFunction.
	const firstInView = (sel) =>
		[...document.querySelectorAll(sel)].findIndex((el) => {
			const r = el.getBoundingClientRect();
			return r.height > 0 && r.top >= 0 && r.bottom <= window.innerHeight;
		}) + 1;
	await page.waitForFunction(firstInView, selector, { timeout: 5000 }).catch(() => {});
	const i = (await page.evaluate(firstInView, selector)) - 1;
	expect(i >= 0, `no ${selector} fully in view to click`);
	await page.locator(selector).nth(i).click();
	await page.waitForURL((u) => detail.test(u.pathname), { timeout: 5000 });
	await settle(page);
}

/**
 * back presses Back and waits for the list to be where it was: URL first, then scroll.
 * The scroll wait is a poll because restoration lands after the rows re-render.
 *
 * @param {import('playwright').Page} page
 * @param {string} url  path + search expected after Back
 * @param {number} y    scroll position expected after Back
 */
async function backTo(page, url, y) {
	await page.goBack({ waitUntil: 'commit' });
	await page.waitForURL((u) => u.pathname + u.search === url, { timeout: 5000 }).catch(() => {});
	expect(here(page) === url, `Back landed on ${here(page)}, expected ${url}`);
	await page.waitForFunction((to) => Math.abs(window.scrollY - to) <= 2, y, { timeout: 5000 }).catch(() => {});
	const at = await page.evaluate(() => window.scrollY);
	expect(Math.abs(at - y) <= 2, `Back restored scrollY ${at}, expected ${y}`);
}

/** The nav box's text. @param {import('playwright').Page} page */
const boxText = (page) => page.locator('#global-search-input').inputValue();

/**
 * typeText types in the nav box and waits for the list to answer: the URL carries the text,
 * and the request that asked for it is done.
 *
 * @param {import('playwright').Page} page
 * @param {string} text
 */
async function typeText(page, text) {
	const answered = page
		.waitForResponse((r) => new URL(r.url()).searchParams.get('q') === text, { timeout: 5000 })
		.catch(() => {});
	await page.locator('#global-search-input').fill(text);
	await answered;
	await page.keyboard.press('Escape');
	await settle(page);
	expect(new URL(page.url()).searchParams.get('q') === text, `typing "${text}" left the URL at ${here(page)}`);
}

/**
 * keepsItsText is spec NS7 on one list: open an entry, type something else there, come Back,
 * reload, and open the address cold. The list keeps its own text throughout and the details
 * page never gets it.
 *
 * @param {import('playwright').Page} page
 * @param {{path: string, text: string, y: number, row: string, detail: RegExp}} list
 */
async function keepsItsText(page, { path, text, y, row, detail }) {
	await goto(page, `${base}${path}`);
	await typeText(page, text);
	const url = here(page);
	await scrollTo(page, y);
	/** @type {string[]} */
	const leaked = [];
	const watch = (/** @type {import('playwright').Request} */ q) => {
		const u = new URL(q.url());
		if (u.pathname === '/api/v1/media' && u.searchParams.get('q')) leaked.push(u.search);
	};
	page.on('request', watch);
	await openVisible(page, row, detail);
	await page.waitForTimeout(400); // past the box's typing pause
	page.off('request', watch);
	expect((await boxText(page)) === '', `${here(page)}, opened from ${url}, has "${await boxText(page)}" in the box`);
	expect(leaked.length === 0, `${here(page)}, opened from ${url}, filtered its videos: ${leaked[0]}`);

	await page.locator('#global-search-input').fill('zzq');
	await page.waitForTimeout(400);
	await backTo(page, url, y);
	expect((await boxText(page)) === text, `Back to ${url} has "${await boxText(page)}" in the box, expected "${text}"`);

	for (const [how, arrive] of /** @type {const} */ ([
		['a reload', () => page.reload({ waitUntil: 'networkidle' })],
		['a cold open', async () => { await goto(page, 'about:blank'); await goto(page, `${base}${url}`); }]
	])) {
		/** @type {(string | null)[]} */
		const asked = [];
		const api = `/api/v1/${path === '/' ? 'media' : path.slice(1)}`;
		const list = (/** @type {import('playwright').Request} */ q) => {
			const u = new URL(q.url());
			if (u.pathname === api) asked.push(u.searchParams.get('q'));
		};
		page.on('request', list);
		await arrive();
		await settle(page);
		page.off('request', list);
		expect((await boxText(page)) === text, `${how} of ${url} has "${await boxText(page)}" in the box`);
		expect(here(page) === url, `${how} of ${url} moved to ${here(page)}`);
		expect(asked.length > 0 && asked.every((q) => q === text), `${how} of ${url} asked for ${JSON.stringify(asked)}`);
	}
}

const TEXT_LISTS = [
	{ path: '/people', text: 'stress b', y: 600, row: PERSON_ROW, detail: /^\/people\/\d+$/ },
	{ path: '/studios', text: 'stress b', y: 600, row: 'main a[href^="/studios/"]', detail: /^\/studios\/\d+$/ },
	{ path: '/tags', text: 'stress b', y: 300, row: 'main a[href^="/tags/"]', detail: /^\/tags\/\d+$/ },
	{ path: '/', text: 'stress', y: 600, row: MEDIA_CARD, detail: /^\/media\/\d+$/ }
];

/**
 * trash deletes the open video through the real UI with the DELETE answered in the
 * browser, so the app runs its whole removal exit and the fixture is untouched.
 *
 * @param {import('playwright').Page} page
 */
async function trash(page) {
	await page.route(/\/api\/v1\/media\/\d+(\?.*)?$/, (route) =>
		route.request().method() === 'DELETE' ? route.fulfill({ status: 204 }) : route.continue()
	);
	await page.locator('[data-delete-split] > button').first().click();
	await page.locator('[role="dialog"] button', { hasText: 'Move to Trash' }).click();
}

/**
 * filterValue picks a Media resolution filter that matches something, so the scenarios
 * that open a card have one to open. Resolved once from the API, not hardcoded: the
 * stress fixture is all FHD, a real library is mostly not.
 */
async function filterValue() {
	const counts = await Promise.all(
		['SD', 'HD', 'FHD', '4K'].map(async (value) => {
			const res = await fetch(`${base}/api/v1/media?resolution=${value}&limit=1`);
			const { total = 0 } = res.ok ? await res.json() : {};
			return { value, total };
		})
	);
	const best = counts.reduce((a, b) => (b.total > a.total ? b : a), { value: '', total: 0 });
	if (!best.value) throw new Error('no resolution filter matches any video — is the library empty?');
	return best.value;
}

/**
 * The scenarios, one per §20.3 live-QA item they replace. Each gets a fresh browser
 * context (empty storage) and throws Broken at its first unmet expectation.
 *
 * @type {{key: string, qa: string, run: (ctx: {context: import('playwright').BrowserContext, page: import('playwright').Page, filter: string}) => Promise<void>}[]}
 */
const SCENARIOS = [
	{
		key: 'same-route-nav-clears-filters',
		qa: '§20.3 item 1 · ADR-114 D2',
		run: async ({ page, filter }) => {
			await goto(page, `${base}/?resolution=${filter}`);
			expect((await page.locator(CHIP).count()) === 1, `no filter chip on /?resolution=${filter}`);
			await clickNav(page, '/', (u) => u.pathname === '/' && !u.searchParams.has('resolution'));
			expect(here(page) === '/', `nav click to Media left ${here(page)}, expected a bare /`);
			expect((await page.locator(CHIP).count()) === 0, 'the filter chip survived a same-route nav click');

			// Tags carries its query in the URL too (`type`), and is a second page component.
			await goto(page, `${base}/tags?type=categories`);
			await clickNav(page, '/tags', (u) => u.pathname === '/tags' && !u.searchParams.has('type'));
			expect(here(page) === '/tags', `nav click to Tags left ${here(page)}, expected a bare /tags`);
		}
	},
	{
		key: 'shared-link-writes-nothing',
		qa: '§20.3 item 4 · ADR-114 D3',
		run: async ({ page }) => {
			await goto(page, `${base}/people`);
			await page.locator(SORT).selectOption('name');
			expect((await sortKeys(page))['holodex:sort:people'] === 'name', 'choosing a sort did not save it');
			const before = await sortKeys(page);

			await goto(page, `${base}/people?sort=count`);
			expect((await page.locator(SORT).inputValue()) === 'count', 'a ?sort=count link did not apply its sort');
			const after = await sortKeys(page);
			expect(
				JSON.stringify(after) === JSON.stringify(before),
				`arriving by link wrote storage: ${JSON.stringify(before)} → ${JSON.stringify(after)}`
			);

			// The saved preference, not the link, is what a nav click comes back to.
			await clickNav(page, '/people', (u) => u.pathname === '/people' && !u.searchParams.has('sort'));
			expect((await page.locator(SORT).inputValue()) === 'name', 'a nav click after the link did not restore A–Z');
		}
	},
	{
		key: 'back-restores-filter-sort-scroll',
		qa: '§20.3 item 2 · R7/R8',
		run: async ({ page, filter }) => {
			const list = `/?resolution=${filter}&sort=title_asc`;
			await goto(page, `${base}${list}`);
			await scrollTo(page, 600);
			await openVisible(page, MEDIA_CARD, /^\/media\/\d+$/);
			await backTo(page, list, 600);
			expect((await page.locator(CHIP).count()) === 1, 'Back lost the filter chip');
			expect((await page.locator(SORT).inputValue()) === 'title_asc', 'Back lost the sort');
		}
	},
	{
		// F87: a query typed in the nav box opens browse as ?expr=; Back from a video brings
		// the expr URL, its chips and the scroll back (testing-strategy §38.4).
		key: 'query-back',
		qa: '§38.4 · P0-4 · R7/R8',
		run: async ({ page }) => {
			await goto(page, `${base}/`);
			const box = page.locator('#global-search-input');
			await box.click();
			await box.fill('-resolution:4K');
			await box.press('Enter');
			await page.waitForURL((u) => u.searchParams.has('expr'), { timeout: 5000 }).catch(() => {});
			const list = here(page);
			expect(new URL(list, base).searchParams.get('expr') === '-resolution:4K', `Enter landed on ${list}, expected ?expr=-resolution:4K`);
			await settle(page);
			expect((await page.locator(CHIP).count()) === 1, 'the query drew no chip');
			await scrollTo(page, 600);
			await openVisible(page, MEDIA_CARD, /^\/media\/\d+$/);
			await backTo(page, list, 600);
			expect((await page.locator(CHIP).count()) === 1, 'Back lost the query chip');
		}
	},
	{
		// F89 P0-4: Edit definition is a mode of the playlist page, in the fragment, so Back from
		// a preview tile brings it back. With a changed draft the tile asks first, and Keep
		// editing keeps the draft with nothing saved. The scenario brings its own playlist.
		key: 'playlist-edit-back',
		qa: '§40.7 · P0-4',
		run: async ({ page, filter }) => {
			const res = await page.request.post(`${base}/api/v1/playlists`, {
				data: { name: 'nav playlist-edit-back', query: `resolution=${filter}` }
			});
			expect(res.ok(), `could not create the playlist: ${res.status()}`);
			const { playlist } = await res.json();
			const api = `${base}/api/v1/playlists/${playlist.id}`;
			try {
				const field = page.locator('input[aria-label="Definition query"]');
				const open = async () => {
					await page.getByRole('button', { name: 'Edit definition' }).click();
					await field.waitFor({ timeout: 5000 });
				};
				await goto(page, `${base}/playlists/${playlist.id}`);
				await open();
				const editing = here(page);
				expect(new URL(page.url()).hash === '#edit', `the mode isn't in the fragment: ${page.url()}`);
				await page.locator(MEDIA_CARD).first().waitFor({ timeout: 5000 });

				await page.locator(MEDIA_CARD).first().click();
				await page.waitForURL((u) => /^\/media\/\d+$/.test(u.pathname), { timeout: 5000 });
				await settle(page);
				await page.goBack();
				await page.waitForURL((u) => u.hash === '#edit', { timeout: 5000 }).catch(() => {});
				await field.waitFor({ timeout: 5000 }).catch(() => {});
				expect((await field.count()) === 1, `Back didn't bring the mode back: ${page.url()}`);
				expect(here(page) === editing, `Back landed on ${here(page)}, expected ${editing}`);

				const cap = page.getByRole('combobox', { name: 'Cap' });
				await cap.selectOption('10');
				await page.locator(MEDIA_CARD).first().waitFor({ timeout: 5000 });
				await page.locator(MEDIA_CARD).first().click();
				const ask = page.getByText(/^Discard changes to /);
				await ask.waitFor({ timeout: 5000 }).catch(() => {});
				expect((await ask.count()) === 1, 'opening a tile with a changed draft asked nothing');
				expect(new URL(page.url()).hash === '#edit', `the tile navigated anyway: ${page.url()}`);

				await page.getByRole('button', { name: 'Keep editing' }).click();
				await ask.waitFor({ state: 'detached', timeout: 5000 }).catch(() => {});
				expect((await cap.inputValue()) === '10', 'Keep editing lost the draft');
				const saved = await (await page.request.get(api)).json();
				expect(saved.playlist.cap == null, `the draft was saved: cap ${saved.playlist.cap}`);
			} finally {
				await page.request.delete(api);
			}
		}
	},
	{
		// F86: the File names plan's reason filter lives in the URL (?reason=), so Back from a
		// video brings the filter and the scroll back (testing-strategy §39.6 W7). The fixture
		// starts at Off, which shows no plan, so the setup turns Plan on and restores it after.
		key: 'file-names-filter-survives-back',
		qa: '§39.6 W7',
		run: async ({ page }) => {
			const settings = await (await fetch(`${base}/api/v1/admin/settings`)).json();
			const put = (key, value) =>
				fetch(`${base}/api/v1/admin/settings/${key}`, {
					method: 'PUT',
					headers: { 'Content-Type': 'application/json' },
					body: JSON.stringify({ value })
				});
			await put('rename.mode', 'plan');
			if (settings['rename.templates'] === '[]') await put('rename.templates', '["{title}"]');
			try {
				// Clash when the library has one; the stress fixture's videos have no files, so it may not.
				const plan = await (await fetch(`${base}/api/v1/rename/plan?limit=1`)).json();
				const reason =
					plan.counts.clash > 0 ? 'clash' : Object.entries(plan.counts).sort((a, b) => b[1] - a[1])[0][0];
				const list = `/owner/file-names?reason=${reason}`;
				await goto(page, `${base}${list}`);
				await page.waitForSelector('[data-plan-video]', { timeout: 10000 });
				await scrollTo(page, 600);
				await openVisible(page, '[data-plan-video]', /^\/media\/\d+$/);
				await backTo(page, list, 600);
				const active = await page.locator('[aria-label="Filter by reason"] button[aria-pressed="true"]').count();
				expect(active === 1, 'Back lost the active reason filter');
			} finally {
				await put('rename.mode', settings['rename.mode'] ?? 'off');
				await put('rename.templates', settings['rename.templates'] ?? '[]');
			}
		}
	},
	{
		// An owner-only sort resolves only once the page knows it's the owner. If that lands
		// after mount, the list key flips, spends Back's snapshot and restarts at the top.
		// HOLODEX-675 added Least to decide and both Size sorts (testing-strategy §45 QA 8).
		key: 'back-restores-owner-only-sort-scroll',
		qa: 'R7/R8 · EL7 · §45.8',
		run: async ({ page }) => {
			for (const sort of ['enriched_asc', 'decisions_asc', 'size_desc']) {
				const list = `/?sort=${sort}`;
				await goto(page, `${base}${list}`);
				await scrollTo(page, 3000);
				await openVisible(page, MEDIA_CARD, /^\/media\/\d+$/);
				await backTo(page, list, 3000);
			}
		}
	},
	{
		// F90: People under Most enriched with Birthdate missing. Back from a person brings the
		// filter, its chip, the sort and the scroll back (testing-strategy §44.7).
		key: 'people-filter-back',
		qa: '§44.7 · P0-3',
		run: async ({ page }) => {
			await goto(page, `${base}/people?missing=birthdate&sort=enriched_desc`);
			const list = here(page);
			const q = new URL(list, base).searchParams;
			expect(q.get('missing') === 'birthdate' && q.get('sort') === 'enriched_desc', `the list landed on ${list}`);
			expect((await page.locator(CHIP).count()) === 1, 'the filter drew no chip');
			await scrollTo(page, 600);
			await openVisible(page, PERSON_ROW, /^\/people\/\d+$/);
			await backTo(page, list, 600);
			expect((await page.locator(CHIP).count()) === 1, 'Back lost the filter chip');
			expect((await page.locator(SORT).inputValue()) === 'enriched_desc', 'Back lost the sort');
		}
	},
	{
		key: 'removal-exit-in-app',
		qa: '§20.3 item 3 · ADR-114 D4',
		run: async ({ page, filter }) => {
			const list = `/?resolution=${filter}`;
			await goto(page, `${base}${list}`);
			await openVisible(page, MEDIA_CARD, /^\/media\/\d+$/);
			await trash(page);
			await page.waitForURL((u) => u.pathname === '/', { timeout: 5000 }).catch(() => {});
			expect(here(page) === list, `trashing a video opened from ${list} landed on ${here(page)}`);
		}
	},
	{
		key: 'back-after-write-refreshes-grid',
		qa: 'HOLODEX-190',
		run: async ({ page, filter }) => {
			// The grid snapshot was saved before the trash, so Back must swap in the server's
			// current list, keeping the scroll. The intercepted DELETE never reaches the
			// fixture, so the list answer is the one that leaves the card out.
			const list = `/?resolution=${filter}&sort=title_asc`;
			await goto(page, `${base}${list}`);
			await scrollTo(page, 600);
			await openVisible(page, MEDIA_CARD, /^\/media\/\d+$/);
			const id = Number(new URL(page.url()).pathname.split('/').pop());
			// Answer as the server would after the delete: one more row asked for, the trashed
			// one dropped, trimmed back to the page size.
			await page.route(/\/api\/v1\/media\?/, async (route) => {
				const url = new URL(route.request().url());
				const limit = Number(url.searchParams.get('limit') ?? 50);
				url.searchParams.set('limit', String(limit + 1));
				const res = await route.fetch({ url: url.toString() });
				const body = await res.json();
				const items = body.items.filter((/** @type {{id: number}} */ v) => v.id !== id);
				const total = body.total - (body.items.length - items.length);
				await route.fulfill({ response: res, json: { ...body, items: items.slice(0, limit), total } });
			});
			// The refetch Back must make. Waiting only for the card to be absent passes vacuously
			// in the instant after Back, before the restored grid has rendered (HOLODEX-574).
			const refetched = page
				.waitForResponse((r) => /\/api\/v1\/media\?/.test(r.url()) && r.url().includes(`resolution=${filter}`), {
					timeout: 5000
				})
				.then(() => true, () => false);
			await trash(page);
			await page.waitForURL((u) => u.pathname === '/', { timeout: 5000 }).catch(() => {});
			expect(await refetched, 'Back restored the grid without refetching it after the trash');
			const gone = `main a[href="/media/${id}"]`;
			await page
				.waitForFunction(
					([card, sel]) => document.querySelector(card) && !document.querySelector(sel),
					[MEDIA_CARD, gone],
					{ timeout: 5000 }
				)
				.catch(() => {});
			expect((await page.locator(MEDIA_CARD).count()) > 0, 'the grid rendered no cards after Back');
			expect((await page.locator(gone).count()) === 0, `Back still shows the trashed /media/${id}`);
			expect(here(page) === list, `trashing landed on ${here(page)}, expected ${list}`);
			const at = await page.evaluate(() => window.scrollY);
			expect(Math.abs(at - 600) <= 2, `the refreshed grid moved the scroll to ${at}, expected 600`);
			await page.unrouteAll({ behavior: 'ignoreErrors' });
		}
	},
	{
		key: 'removal-exit-direct',
		qa: '§20.3 item 3 · ADR-114 D4',
		run: async ({ page, filter }) => {
			// Find a card, then arrive at it cold — as a new tab or a pasted link does.
			await goto(page, `${base}/?resolution=${filter}`);
			const href = await page.locator(MEDIA_CARD).first().getAttribute('href');
			await goto(page, `${base}${href}`);
			await trash(page);
			await page.waitForURL((u) => u.pathname === '/', { timeout: 5000 }).catch(() => {});
			expect(here(page) === '/', `trashing a directly-opened video landed on ${here(page)}, expected a bare /`);
		}
	},
	{
		key: 'two-tabs-independent',
		qa: '§20.3 item 5',
		run: async ({ context, page }) => {
			// Both targets stay inside the 50-row first page (F80 paging); on the stress
			// fixture it scrolls to about 737px, so 800 is out of reach.
			const tabs = [
				{ page, list: '/people?sort=count', y: 400 },
				{ page: await context.newPage(), list: '/people?sort=random', y: 600 }
			];
			for (const t of tabs) {
				await goto(t.page, `${base}${t.list}`);
				// Random carries its seed into the URL on arrival; Back must return to that.
				t.list = here(t.page);
				await scrollTo(t.page, t.y);
			}
			for (const t of tabs) await openVisible(t.page, PERSON_ROW, /^\/people\/\d+$/);
			for (const t of tabs) await backTo(t.page, t.list, t.y);
			// A fresh context saved nothing, and neither tab chose a sort — both arrived by link.
			const saved = await sortKeys(page);
			expect(Object.keys(saved).length === 0, `two linked tabs wrote the saved sort: ${JSON.stringify(saved)}`);
		}
	},
	{
		key: 'back-after-reload-restores-scroll',
		qa: 'HOLODEX-477 · ADR-118',
		run: async ({ page }) => {
			// A full reload on the detail page (a re-auth redirect, a deploy) empties JS memory;
			// the scroll snapshot has to come back from sessionStorage.
			await goto(page, `${base}/people`);
			await scrollTo(page, 600);
			await openVisible(page, PERSON_ROW, /^\/people\/\d+$/);
			// Wait for the reloaded page to hydrate, as a user sees it before pressing Back.
			await page.reload({ waitUntil: 'networkidle' });
			await settle(page);
			await backTo(page, '/people', 600);
		}
	},
	{
		key: 'link-arrival-starts-fresh',
		qa: 'HOLODEX-573',
		run: async ({ page }) => {
			// A header link back to a list visited earlier is a fresh visit, not a return: it must
			// not restore the scroll (or, on Media, the loaded pages) left by the last visit.
			for (const { list, card, detail } of [
				{ list: '/people', card: PERSON_ROW, detail: /^\/people\/\d+$/ },
				{ list: '/', card: MEDIA_CARD, detail: /^\/media\/\d+$/ }
			]) {
				await goto(page, `${base}${list}`);
				await scrollTo(page, 600);
				await openVisible(page, card, detail);
				await clickNav(page, list, (u) => u.pathname === list);
				// A restore lands a tick after the list renders, so wait for the rows, then a frame.
				await page.locator(card).first().waitFor({ timeout: 5000 });
				await settle(page);
				const at = await page.evaluate(() => window.scrollY);
				expect(at === 0, `a header link back to ${list} restored scrollY ${at}, expected 0`);
			}
		}
	},
	{
		// HOLODEX-601 EL7: People is one whole-list scroll that fetches only the pages in view,
		// so Back has to re-fetch where you were and land on the same entry, not just restore a
		// scrollY over a list that is still empty there. Deep in a non-name sort, where A–Z can't
		// help: the case the whole-list scroll exists for.
		key: 'whole-list-back-lands-on-same-entry',
		qa: '§32.1 · HOLODEX-601 EL7',
		run: async ({ page }) => {
			const entry = 'main [role="list"] [data-index]';
			/** The first entry at least half below the top of the viewport, once real (not a placeholder). */
			const firstInView = () =>
				page.evaluate((sel) => {
					const cells = [...document.querySelectorAll(sel)].filter((c) => !c.closest('.sr-only'));
					const top = cells.find((c) => {
						const r = c.getBoundingClientRect();
						return r.top + r.height / 2 > 0;
					});
					return top && top.getAttribute('aria-busy') !== 'true' ? Number(top.dataset.index) : null;
				}, entry);
			const waitForReal = async () => {
				await page.waitForFunction((sel) => {
					const cells = [...document.querySelectorAll(sel)].filter((c) => {
						const r = c.getBoundingClientRect();
						return !c.closest('.sr-only') && r.bottom > 0 && r.top < innerHeight;
					});
					return cells.length > 0 && cells.every((c) => c.getAttribute('aria-busy') !== 'true');
				}, entry, { timeout: 5000 }).catch(() => {});
				return firstInView();
			};

			await goto(page, `${base}/people?sort=count`);
			await page.locator(entry).first().waitFor({ timeout: 5000 });
			const total = await page.$$eval(entry, (els) => Number(els[0].getAttribute('aria-setsize')));
			expect(total >= 500, `People has ${total} entries — reseed with -big; a short list can't show a whole-list Back`);
			const height = await page.evaluate(() => document.documentElement.scrollHeight - innerHeight);
			await scrollTo(page, Math.round(height / 2));
			const before = await waitForReal();
			expect(before != null && before > total / 4, `the middle of the list showed entry ${before}, not real entries near ${total / 2}`);
			const y = await page.evaluate(() => window.scrollY);

			await openVisible(page, PERSON_ROW, /^\/people\/\d+$/);
			await backTo(page, '/people?sort=count', y);
			const after = await waitForReal();
			expect(after === before, `Back showed entry ${after} first, expected ${before}`);
		}
	},
	{
		key: 'hash-anchor-lands',
		qa: 'HOLODEX-459',
		run: async ({ page }) => {
			// The F68 hover card's #videos / #films links. Neither section is reachable until the
			// grid's first page lands, so the router's own fragment scroll finds nothing.
			const res = await fetch(`${base}/api/v1/people?sort=count&limit=1`);
			const [person] = (await res.json()).items ?? [];
			expect(person, 'no person in the library to open');
			const path = `/people/${person.id}`;
			/** @param {string} id */
			const landed = (id) =>
				page
					.waitForFunction(
						(el) => {
							const top = document.getElementById(el)?.getBoundingClientRect().top;
							const max = document.documentElement.scrollHeight - innerHeight;
							// 64 is scroll-mt-16; a section near the page's end stops at the max scroll.
							// scrollY > 0: a page too short to scroll would pass without any jump.
							const atEnd = scrollY > 0 && Math.abs(scrollY - max) <= 1 && top < 64 + innerHeight;
							return top != null && (Math.abs(top - 64) <= 2 || atEnd);
						},
						id,
						{ timeout: 5000 }
					)
					.then(() => true, () => false);

			await goto(page, `${base}${path}#videos`);
			expect(await landed('videos'), `a cold load of ${path}#videos did not land on #videos`);

			// A link back to an entity visited earlier carries a stale scroll snapshot; the anchor
			// wins over it. Only Back restores the snapshot.
			await goto(page, `${base}${path}`);
			await settle(page);
			await page.evaluate(() => window.scrollTo(0, 300));
			await clickNav(page, '/people', (u) => u.pathname === '/people');
			await page.evaluate((href) => {
				const a = document.createElement('a');
				a.href = href;
				document.querySelector('main')?.append(a);
				a.click();
			}, `${path}#videos`);
			expect(await landed('videos'), `a link to ${path}#videos (visited before) did not land on #videos`);

			// Back to that #videos entry restores where the grid was, not the anchor.
			const y = (await page.evaluate(() => window.scrollY)) + 300;
			await scrollTo(page, y);
			await openVisible(page, MEDIA_CARD, /^\/media\/\d+$/);
			await backTo(page, path, y);

			// The shelf has its own fetch; wait for it rather than skip on a race.
			const hasFilms = await page.waitForSelector('#films', { timeout: 5000 }).then(() => true, () => false);
			if (hasFilms) {
				await goto(page, `${base}${path}#films`);
				expect(await landed('films'), `a cold load of ${path}#films did not land on #films`);
			} else console.log(`      (${path} has no films; #films not checked)`);
		}
	},
	{
		key: 'search-text-stays-with-its-list',
		qa: '§67.3 · NS7',
		run: async ({ page }) => {
			for (const list of TEXT_LISTS) await keepsItsText(page, list);
		}
	},
	{
		// The same with Owner view off: search text is for everyone.
		key: 'search-text-stays-with-its-list-visitor',
		qa: '§67.3 · NS7',
		run: async ({ page }) => {
			await page.addInitScript(() => localStorage.setItem('holodex-owner-view', 'false'));
			for (const list of TEXT_LISTS) await keepsItsText(page, list);
		}
	},
	{
		key: 'search-text-back-under-owner-only-sort',
		qa: '§67.3 · NS7',
		run: async ({ page }) => {
			for (const list of TEXT_LISTS.filter((l) => l.path !== '/tags')) {
				await goto(page, `${base}${list.path}?sort=enriched_asc`);
				await typeText(page, list.text);
				const url = here(page);
				await scrollTo(page, 600);
				await openVisible(page, list.row, list.detail);
				await backTo(page, url, 600);
				expect((await boxText(page)) === list.text, `Back to ${url} lost the text`);
				expect((await page.locator(SORT).inputValue()) === 'enriched_asc', `Back to ${url} lost the sort`);
			}
		}
	},
	{
		// The videos on a person's page keep their own text too, and moving on to another
		// person's page neither carries it nor rewrites that page's address.
		key: 'entity-page-keeps-its-own-text',
		qa: '§67.3 · NS7',
		run: async ({ page }) => {
			const people = (await (await fetch(`${base}/api/v1/people?sort=count&limit=2`)).json()).items;
			const path = `/people/${people[0].id}`;
			const videos = await (await fetch(`${base}/api/v1/media?person=${people[0].id}&limit=1`)).json();
			const text = videos.items[0].title.slice(0, 12).trim();
			await goto(page, `${base}${path}`);
			await typeText(page, text);
			const url = here(page);
			await page.locator(MEDIA_CARD).first().click();
			await page.waitForURL((u) => /^\/media\/\d+$/.test(u.pathname), { timeout: 5000 });
			await settle(page);
			expect((await boxText(page)) === '', `the video opened from ${url} has "${await boxText(page)}" in the box`);
			await page.goBack();
			await page.waitForURL((u) => u.pathname === path, { timeout: 5000 });
			await page.locator('#videos').waitFor({ timeout: 5000 }); // the video page has media cards too
			expect(here(page) === url && (await boxText(page)) === text, `Back landed on ${here(page)} with "${await boxText(page)}"`);
			await page.reload({ waitUntil: 'networkidle' });
			await settle(page);
			expect((await boxText(page)) === text, `a reload of ${url} has "${await boxText(page)}" in the box`);
			const count = `${videos.total.toLocaleString()} videos`;
			expect((await page.getByText(count, { exact: true }).count()) > 0, `a reload of ${url} lost the person's "${count}"`);

			const other = `/people/${people[1].id}`;
			await page.evaluate((href) => {
				const a = document.createElement('a');
				a.href = href;
				document.querySelector('main')?.append(a);
				a.click();
			}, other);
			await page.waitForURL((u) => u.pathname === other, { timeout: 5000 });
			await page.locator(MEDIA_CARD).first().waitFor({ timeout: 5000 });
			await page.waitForTimeout(400);
			expect(here(page) === other && (await boxText(page)) === '', `the next person opened at ${here(page)} with "${await boxText(page)}"`);

			await page.goBack();
			await page.waitForURL((u) => u.pathname === path, { timeout: 5000 });
			const counted = await page.getByText(count, { exact: true }).first().waitFor({ timeout: 5000 }).then(() => true, () => false);
			expect(counted, `Back from ${other} to ${url} lost the person's "${count}"`);
		}
	},
	{
		// The results page's term is in its address too, so Back leaves it there to edit.
		key: 'search-results-keep-their-term',
		qa: '§67.3 · NS7',
		run: async ({ page }) => {
			await goto(page, `${base}/people`);
			await page.locator('#global-search-input').fill('stress b');
			await page.keyboard.press('Enter');
			await page.waitForURL((u) => u.pathname === '/search', { timeout: 5000 });
			await settle(page);
			await page.locator(PERSON_ROW).first().click();
			await page.waitForURL((u) => /^\/people\/\d+$/.test(u.pathname), { timeout: 5000 });
			await settle(page);
			expect((await boxText(page)) === '', `${here(page)} has "${await boxText(page)}" in the box`);
			await page.goBack();
			await page.waitForURL((u) => u.pathname === '/search', { timeout: 5000 });
			await settle(page);
			expect((await boxText(page)) === 'stress b', `Back to ${here(page)} has "${await boxText(page)}" in the box`);
		}
	},
	{
		// A run that moves on by itself opened nothing the reader asked for, so half-typed text,
		// its tab and its open panel stay. Next is the reader's own move, so it empties the box.
		key: 'run-advance-keeps-the-text',
		qa: '§67.3 · NS7',
		run: async ({ page }) => {
			await goto(page, `${base}/`);
			await page.getByRole('button', { name: '▶ Play all', exact: true }).first().click();
			await page.waitForURL((u) => /^\/media\/\d+$/.test(u.pathname), { timeout: 5000 });
			const next = page.getByRole('link', { name: 'Next', exact: true });
			await next.waitFor({ timeout: 5000 });
			await page.locator('#global-search-input').fill('stress');
			await page.locator('[data-search-box]').getByRole('tab', { name: 'People', exact: true }).click();
			await page.locator('#global-search-input').focus();
			const first = new URL(page.url()).pathname;
			await page.locator('main video').first().dispatchEvent('ended');
			await page.waitForURL((u) => u.pathname !== first, { timeout: 5000 });
			await page.waitForTimeout(700);
			expect((await boxText(page)) === 'stress', `the run moved to ${here(page)} and left "${await boxText(page)}" in the box`);
			const tab = page.locator('[data-search-box]').getByRole('tab', { name: 'People', exact: true });
			expect((await tab.count()) > 0, 'the run moving on closed the search panel');
			expect((await tab.getAttribute('aria-selected')) === 'true', 'the run moving on changed the search tab');
			await page.keyboard.type('n'); // also the Next hotkey, once the box has lost focus
			await page.waitForTimeout(500);
			expect((await boxText(page)) === 'stressn', `typing on after the run moved left "${await boxText(page)}" at ${here(page)}`);
			await page.keyboard.press('Escape');

			const second = new URL(page.url()).pathname;
			await next.click();
			await page.waitForURL((u) => u.pathname !== second, { timeout: 5000 });
			await page.waitForTimeout(700);
			expect((await boxText(page)) === '', `Next to ${here(page)} left "${await boxText(page)}" in the box`);
		}
	},
	{
		key: 'search-text-does-not-cross-lists',
		qa: '§67.3 · NS7 · R7',
		run: async ({ page }) => {
			await goto(page, `${base}/people`);
			await typeText(page, 'stress p');
			for (const path of ['/studios', '/tags', '/']) {
				await clickNav(page, path, (u) => u.pathname === path);
				await page.waitForTimeout(400);
				expect(here(page) === path && (await boxText(page)) === '', `${path} opened at ${here(page)} with "${await boxText(page)}"`);
				await clickNav(page, '/people', (u) => u.pathname === '/people');
				await typeText(page, 'stress p');
			}
			await clickNav(page, '/people', (u) => u.pathname === '/people' && !u.search);
			await page.waitForTimeout(400);
			expect(here(page) === '/people' && (await boxText(page)) === '', `People's own link kept ${here(page)}`);

			// "View all" for the list already open, from another tab of the panel.
			await page.locator('#global-search-input').fill('stress p');
			await page.getByRole('tab', { name: 'All', exact: true }).click();
			await page.locator('a[href="/people?q=stress%20p"]').click();
			await page.waitForTimeout(700);
			expect((await boxText(page)) === 'stress p', `View all left "${await boxText(page)}" in the box`);
			const { total } = await (await fetch(`${base}/api/v1/people?q=stress%20p&limit=1`)).json();
			expect((await page.getByText(`${total.toLocaleString()} people`, { exact: true }).count()) > 0, `View all did not show the ${total} matches`);
		}
	},
	{
		// F82: Back from a video opened out of Media's Table view returns to the Table,
		// with every row Load more had added and the scroll where it was.
		key: 'table-back-restores-view-rows-scroll',
		qa: '§33.4 · F82 P0-2/P0-3',
		run: async ({ page }) => {
			const rows = 'main tbody tr';
			const tableOn = 'button[aria-label="Table view"][aria-pressed="true"]';
			await goto(page, `${base}/`);
			await page.locator('button[aria-label="Table view"]').click();
			await page.waitForSelector(tableOn, { timeout: 5000 });
			const first = await page.locator(rows).count();
			await page.getByRole('button', { name: /^Load more/ }).click();
			await page.waitForFunction(
				([sel, n]) => document.querySelectorAll(sel).length > n,
				[rows, first],
				{ timeout: 10000 }
			);
			const loaded = await page.locator(rows).count();
			const y = await page.$$eval(rows, (els) => Math.round(els[Math.min(59, els.length - 1)].getBoundingClientRect().top + window.scrollY - 200));
			await scrollTo(page, y);
			await openVisible(page, 'main tbody a[href^="/media/"]', /^\/media\/\d+$/);
			await backTo(page, '/', y);
			expect((await page.locator(tableOn).count()) === 1, 'Back did not return to the Table view');
			const after = await page.locator(rows).count();
			expect(after === loaded, `Back restored ${after} rows, expected the ${loaded} loaded before`);
		}
	},
	{
		// F82 P0-5: a header click is the toolbar's one sort — the select, the URL and the
		// saved sort all move together, and the header announces the direction.
		key: 'table-header-sets-the-one-sort',
		qa: '§33.4 · F82 P0-5 · HOLODEX-473',
		run: async ({ page }) => {
			await goto(page, `${base}/people`);
			await page.locator('button[aria-label="Table view"]').click();
			await page.waitForSelector('main thead', { timeout: 5000 });
			await page.locator('main thead th button', { hasText: /^Videos/ }).click();
			await page.waitForURL((u) => u.searchParams.get('sort') === 'count', { timeout: 5000 }).catch(() => {});
			await settle(page);
			expect(new URL(page.url()).searchParams.get('sort') === 'count', `the URL sort is ${here(page)}, expected sort=count`);
			expect((await page.locator(SORT).inputValue()) === 'count', 'the Sort select did not follow the header click');
			expect((await sortKeys(page))['holodex:sort:people'] === 'count', 'the header click did not save the sort');
			const aria = await page.locator('main thead th', { hasText: /^Videos/ }).getAttribute('aria-sort');
			expect(aria === 'descending', `the Videos header reads aria-sort=${aria}, expected descending`);
		}
	}
];

const unknown = values.only.filter((k) => !SCENARIOS.some((s) => s.key === k));
if (unknown.length > 0) {
	console.error(`unknown --only: ${unknown.join(', ')} — known: ${SCENARIOS.map((s) => s.key).join(', ')}`);
	process.exit(2);
}
const scenarios = values.only.length ? SCENARIOS.filter((s) => values.only.includes(s.key)) : SCENARIOS;

if (values.list) {
	for (const s of scenarios) console.log(`${s.key.padEnd(34)} ${s.qa}`);
	process.exit(0);
}

// Preflight: the geometry harness's reasoning, minus the manifest. Not an owner means
// the Trash control never renders; a dead server means every scenario would "fail".
let filter;
try {
	const caps = await fetch(`${base}/api/v1/capabilities`).then(
		(r) => (r.ok ? r.json() : Promise.reject(new Error(`GET /api/v1/capabilities → ${r.status}; is the backend up?`))),
		(err) => Promise.reject(new Error(`${base} is not answering (${err.message}); is the \`web\` dev server running?`))
	);
	if (!caps.owner) throw new Error(`${base} does not treat this client as an owner; the removal scenarios need the Trash control`);
	filter = await filterValue();
} catch (err) {
	console.error(`preflight failed: ${/** @type {Error} */ (err).message}`);
	process.exit(2);
}

const browser = await launch(values.headed);
let failed = 0;
let errored = 0;
try {
	for (const s of scenarios) {
		const { context, page } = await open(browser, WIDTHS[0]);
		try {
			await s.run({ context, page, filter });
			console.log(`pass  ${s.key}`);
		} catch (err) {
			// Broken is a verdict; anything else (a timeout, a missing element) means the
			// scenario could not run to one, which is reported apart so it never reads as a pass.
			if (err instanceof Broken) failed++;
			else errored++;
			console.log(`${err instanceof Broken ? 'FAIL ' : 'ERROR'} ${s.key}  (${s.qa})\n      ${/** @type {Error} */ (err).message.split('\n')[0]}`);
		} finally {
			await context.close();
		}
	}
} finally {
	await browser.close();
}

console.log(`\n${scenarios.length - failed - errored} passed, ${failed} failed, ${errored} could not run`);
process.exit(errored > 0 ? 2 : failed > 0 ? 1 : 0);
