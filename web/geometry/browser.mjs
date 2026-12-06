// The browser half (HOLODEX-349): drive Chromium, hold a page still, measure it.
//
// Everything that can go wrong with automated measurement on this app is handled in
// one place here, because each of these was a real hazard rather than a precaution:
// the app only settles after hydration, the grid mount animation offsets every rect
// by 8px for a quarter second, the metadata fold clips its rows to zero height, and
// column counts come from a localStorage density preference and a resize listener.

import { chromium } from 'playwright';

/**
 * The run matrix: one cell per viewport width. There is no skin axis — Cinémathèque
 * is the only look (ADR-115, HOLODEX-476), so a cell is just a width.
 *
 * Several widths because the app's column counts are width-derived (`density.svelte.ts`)
 * and `.stage-grid` collapses from two columns to one below 1024px, so a single width
 * would leave half the layout unmeasured.
 */
export const WIDTHS = [
	{ key: 'wide', width: 1440, height: 900 },
	// The `lg` breakpoint edge: the narrowest width at which stage-grid is still two
	// columns, so the rail is at its smallest (390px here). Added for HOLODEX-363 after the
	// overview moved into the rail and its first clip — 34px off the `unbroken` rung —
	// turned out to exist only between 1024 and ~1090: `wide` has a 570px rail and `narrow`
	// is one column, so neither could fail. An assertion that cannot fail on the matrix is
	// the vacuous pass §12.2 of the testing strategy warns about.
	{ key: 'lg', width: 1024, height: 768 },
	{ key: 'narrow', width: 768, height: 1024 },
	// A phone (F73, HOLODEX-472): below Tailwind's `sm`, where the list toolbar collapses
	// to icons, the Filters panel becomes a sheet and the A–Z index a right-edge rail. The
	// list-toolbar width budget (design handoff, Responsive) only exists here.
	{ key: 'phone', width: 375, height: 812 }
];

/** @returns {{key: string, widthKey: string, width: number, height: number}[]} */
export function matrix(widths = WIDTHS) {
	return widths.map((w) => ({ key: w.key, widthKey: w.key, width: w.width, height: w.height }));
}

/**
 * open starts a browser context pinned to one cell of the matrix.
 *
 * `reducedMotion: 'reduce'` is not a nicety. The staggered `reel-rise` mount animation
 * on every grid child is gated on `prefers-reduced-motion: no-preference`, and while it
 * runs the element is translated 8px and fully transparent — so a rect measured during
 * it is simply wrong. Emulating the preference removes the race instead of sleeping
 * through it.
 *
 * The init script runs before the app's own scripts on every navigation, which is the
 * only way to have the persisted preferences already correct on first paint.
 *
 * @param {import('playwright').Browser} browser
 * @param {{width: number, height: number}} cell
 */
export async function open(browser, cell) {
	const context = await browser.newContext({
		viewport: { width: cell.width, height: cell.height },
		reducedMotion: 'reduce',
		deviceScaleFactor: 1
	});
	await context.addInitScript(
		() => {
			try {
				// Owner view. The stress profile configures no ADMIN_TOKEN, so the server
				// is default-open (ADR-030) and every request is already an owner — but
				// this flag is a separate, persisted *presentation* switch, and half the
				// surfaces worth measuring (the metadata list, the chip row) do not exist
				// with it off. Pinned rather than assumed.
				localStorage.setItem('holodex-admin-mode', 'true');
				// Column counts are min(preference, cap-for-width). Pinning the preference
				// leaves the width as the only variable, which is the one under test.
				localStorage.setItem('holodex:media-density', '4');
			} catch {
				// A context with storage disabled still renders; it just renders the
				// defaults. Better a measured default than a crashed run.
			}
		}
	);
	const page = await context.newPage();
	// Hover transforms `.person-hero-media` and `.poster-card`, which would move the
	// very boxes being measured. Park the pointer outside anything interactive.
	await page.mouse.move(0, 0);
	return { context, page };
}

/**
 * goto navigates and then waits for the page to actually be still.
 *
 * `networkidle` is deliberately not used: `VideoCard` retries a missing thumbnail up
 * to five times with backoff reaching ~30s, so a freshly seeded fixture can keep the
 * network busy long past the point the layout has settled. The waits below are for
 * the things that actually move.
 *
 * @param {import('playwright').Page} page
 * @param {string} url
 */
export async function goto(page, url) {
	// Registered before the navigation, or the response can land before the wait
	// starts. Owner-gated surfaces — the whole metadata list, the chip row — mount only
	// once `/capabilities` has answered, so measuring before it does silently reports an
	// empty visitor page. This was not theoretical: it is what the first live run did.
	const capabilities = page
		.waitForResponse((r) => r.url().includes('/api/v1/capabilities'), { timeout: 15000 })
		.catch(() => null);
	await page.goto(url, { waitUntil: 'domcontentloaded', timeout: 20000 });
	await capabilities;
	// No `data-theme` wait: Cinémathèque is the only look and nothing sets the attribute
	// any more (ADR-115). The capabilities wait above plus the Loading… wait below are
	// what establish that hydration has run.
	// AsyncState swaps the entire subtree for a "Loading…" paragraph, so a selector
	// query before the data lands matches nothing and reads as a stale selector.
	await page
		.waitForFunction(() => !/(^|\s)Loading…(\s|$)/.test(document.body.innerText), null, { timeout: 15000 })
		.catch(() => {
			// A page that legitimately shows nothing else will time out here; let the
			// probe report what it finds rather than failing the whole cell.
		});
	await settle(page);
}

/**
 * settle waits two animation frames. `.stage-aligned` grids compute their track sizes
 * from a `bind:clientWidth`, i.e. a ResizeObserver, so the first frame after render
 * still has the pre-measurement tracks.
 *
 * @param {import('playwright').Page} page
 */
export async function settle(page) {
	await page.evaluate(
		() => new Promise((resolve) => requestAnimationFrame(() => requestAnimationFrame(() => resolve(null))))
	);
}

/**
 * PREPARATIONS are the named steps an assertion may request before measurement.
 *
 * A named registry rather than arbitrary per-assertion code: the subtrees on this app
 * that exist only after an interaction are few (two folds, a role switch, one dialog),
 * and spelling them out here means an assertion stays a declaration. Each is
 * idempotent — running it on a page that is already open must not close it.
 *
 * @type {Record<string, (page: import('playwright').Page, arg: string) => Promise<void>>}
 */
export const PREPARATIONS = {
	// The metadata field list is collapsed to `max-height: 0` and `inert` by default,
	// so every `#field-*` row inside it measures as zero-height until it is opened.
	//
	// Each step waits for the container first and for the opened state after. The
	// middle click is conditional because an already-open fold relabels its toggle, and
	// a preparation has to be idempotent; the waits either side are what separate
	// "already open" from "never rendered" — without them, a page whose owner surface
	// had not mounted yet looked exactly like a fold that needed no clicking.
	'metadata-fold': async (page) => {
		await page.waitForSelector('#metadata-fields', { state: 'attached', timeout: 10000 });
		const toggle = page.locator('button[aria-label="Show metadata fields"]');
		if ((await toggle.count()) > 0) await toggle.first().click();
		await page.waitForFunction(() => !document.querySelector('#metadata-fields')?.hasAttribute('inert'), null, {
			timeout: 5000
		});
	},
	// A SourceBadge renders its value and a collapsed badge; the per-provider chips
	// exist only while expanded, and only one field may be expanded at a time.
	'source-badge': async (page, field) => {
		const badge = `[data-source-badge="${field}"]`;
		await page.waitForSelector(badge, { state: 'attached', timeout: 10000 });
		const opener = page.locator(`${badge} button[aria-expanded="false"]`);
		if ((await opener.count()) > 0) await opener.first().click();
		await page.waitForSelector(`${badge} [data-seg]`, { state: 'attached', timeout: 5000 });
	},
	// The third kind of hidden subtree is not a fold but a role: the context pins the
	// owner presentation switch ON (addInitScript above) because most measurable surfaces
	// are owner-only, which means anything that renders ONLY for a visitor is invisible to
	// every assertion by default. HOLODEX-363 produced the first such surface worth
	// measuring — ExpandableText's prose render of the overview, whose owner counterpart
	// is a SourceBadge — and its first live check found a 34px clip that no owner-view
	// assertion could see. This flips the header switch off for one page load. Idempotent
	// the same way the folds are: it clicks only when the switch reports checked, and the
	// wait is on the switch's own state, not on an owner landmark leaving the DOM, so a
	// page that has not mounted its owner surface yet cannot pass as already-prepared.
	'visitor-view': async (page) => {
		const sw = page.locator('button[role="switch"][aria-label="Owner view"]');
		await sw.waitFor({ state: 'attached', timeout: 10000 });
		if ((await sw.getAttribute('aria-checked')) === 'true') await sw.click();
		await page.waitForFunction(
			() => document.querySelector('button[role="switch"][aria-label="Owner view"]')?.getAttribute('aria-checked') === 'false',
			null,
			{ timeout: 5000 }
		);
	},
	// The fourth kind of hidden subtree is a dialog. The Enrich picker exists only after
	// the owner clicks a provider's chip, and its "Searched" caption (ADR-095 D6,
	// HOLODEX-369) exists only after a /resolve response carried `searched[]` — so the
	// stressed state the caption's handoff pins (ten entries expanded, the <ol> scrolling
	// inside its cap while the dialog stays under 80vh) was unreachable by any assertion
	// (HOLODEX-372). This opens the picker for one provider (the argument; `flood` by
	// default — the stub persona that opts into every resolve hint), types a query the
	// enrich stub answers with its ten-entry cascade (`searchedFor` in
	// testdata/enrich-stub/stub.js keys on the word "stress"), and expands "+9 more".
	//
	// Idempotent by the same rule as the folds: every step is conditional on the state it
	// would produce not already holding, and every wait is on that state. `fill` fires the
	// input event the picker debounces on, so the caption clears at once and comes back
	// with the stressed response. The toggle wait is on its "+9 more" label (or "show
	// less", already expanded), not on any toggle: the picker fires a seeded search on
	// mount whose two-entry "+1 more" can land in the same window, and its stale-response
	// guard discards that reply only if it arrives AFTER the fill — one that arrived
	// before is a real toggle for the wrong list.
	'enrich-picker-open': async (page, provider) => {
		const name = provider || 'flood';
		if ((await page.locator('#enrich-searched').count()) === 0) {
			const dialog = page.locator('[role="dialog"][aria-labelledby="enrich-title"]');
			if ((await dialog.count()) === 0) {
				const chip = page.locator(`button[title="Enrich from ${name}"]`);
				await chip.waitFor({ state: 'attached', timeout: 10000 });
				await chip.click();
				await dialog.waitFor({ state: 'attached', timeout: 5000 });
			}
			const box = dialog.locator('input[role="combobox"]');
			await box.fill('stress');
			const toggle = dialog.locator('button[aria-controls="enrich-searched"]', { hasText: /\+9 more|show less/ });
			await toggle.waitFor({ state: 'attached', timeout: 10000 });
			if ((await toggle.getAttribute('aria-expanded')) !== 'true') await toggle.click();
		}
		await page.waitForSelector('#enrich-searched li:nth-child(10)', { state: 'attached', timeout: 5000 });
	},
	// The fifth kind is a hover: F68's person card is mounted by PersonLinkChip only
	// while a pointer rests on a person link, and `open()` parks the mouse at (0, 0), so
	// its "no sideways scroll with the card open" and "clamped inside the 16px gutter"
	// invariants were live-only checks (HOLODEX-439). This opens the card on the
	// right-most person tile (PeopleGrid) — the trigger the clamp exists for (its 288px
	// card would otherwise run off the viewport's right edge).
	//
	// `pointerenter` is dispatched on the chip wrapper rather than the mouse moved onto
	// it: a real hover also lifts the tile (`group-hover`), which is not what is being
	// measured, and focusing the link instead needs `document.hasFocus()`. The wait is on
	// the *loaded* card (its Videos link renders only once `/card` answered), so the
	// measure that follows the fetch has run. Idempotent: a card already open is left be.
	// F94's studio card (HOLODEX-654): the same open, on the right-most /studios list row.
	// StudioListRow wraps the whole row in the chip, so the wrapper is the row; the card
	// anchors to the wrapper's left edge. Same dispatch and same wait as the person card.
	'studio-card-open': async (page) => {
		const chips = '[data-hover-chip^="studio-"]';
		if ((await page.locator('.studio-hover-card').count()) === 0) {
			await page.waitForSelector(chips, { state: 'attached', timeout: 10000 });
			const rightmost = await page.$$eval(chips, (els) => {
				let best = 0;
				els.forEach((el, i) => {
					if (el.getBoundingClientRect().right > els[best].getBoundingClientRect().right) best = i;
				});
				return best;
			});
			const chip = page.locator(chips).nth(rightmost);
			await chip.scrollIntoViewIfNeeded();
			await chip.dispatchEvent('pointerenter');
		}
		await page.waitForSelector('.studio-hover-card a[href$="#videos"]', { state: 'attached', timeout: 5000 });
	},
	'person-card-open': async (page) => {
		const chips = 'li.curation-chip [data-hover-chip]';
		if ((await page.locator('.person-hover-card').count()) === 0) {
			await page.waitForSelector(chips, { state: 'attached', timeout: 10000 });
			const rightmost = await page.$$eval(chips, (els) => {
				let best = 0;
				els.forEach((el, i) => {
					if (el.getBoundingClientRect().right > els[best].getBoundingClientRect().right) best = i;
				});
				return best;
			});
			const chip = page.locator(chips).nth(rightmost);
			await chip.scrollIntoViewIfNeeded();
			await chip.dispatchEvent('pointerenter');
		}
		// Past the 250ms hover-intent delay plus the /card round trip.
		await page.waitForSelector('.person-hover-card a[href$="#videos"]', { state: 'attached', timeout: 5000 });
	},
	// The sixth kind is a remembered choice: a list page's view (F82: Media/People/Tags
	// Table, Tags Posters) lives in localStorage, never the URL, so no `urls` entry can
	// reach it. This writes the page's key, reloads, waits for the view's toggle cell to be
	// pressed, then removes the key again: the page read it once at mount, and leaving it
	// would carry the view to every later page in this width cell's shared context. The
	// list comes from the URL, so one assertion can name all three pages. Idempotent: a
	// page already showing the view is left be.
	view: async (page, view) => {
		const list = { '/': 'media', '/people': 'people', '/tags': 'tags' }[new URL(page.url()).pathname];
		if (!list) throw new Error(`view preparation: ${page.url()} is not a list page with views`);
		const key = `holodex:view:${list}`;
		const pressed = `button[aria-label="${view[0].toUpperCase()}${view.slice(1)} view"][aria-pressed="true"]`;
		if ((await page.locator(pressed).count()) === 0) {
			await page.evaluate(([k, v]) => localStorage.setItem(k, v), [key, view]);
			await page.reload({ waitUntil: 'networkidle' });
			await page.locator(pressed).waitFor({ state: 'attached', timeout: 10000 });
		}
		await page.evaluate((k) => localStorage.removeItem(k), key);
	}
};

/**
 * prepare runs an assertion's preparations, then re-settles. A step naming no known
 * preparation is an error rather than a no-op: silently skipping it would measure the
 * closed state and report a confident, wrong answer.
 *
 * @param {import('playwright').Page} page
 * @param {string[]} steps
 */
export async function prepare(page, steps = []) {
	for (const step of steps) {
		const [name, arg = ''] = step.split(':');
		const fn = PREPARATIONS[name];
		if (!fn) throw new Error(`unknown preparation "${step}" — known: ${Object.keys(PREPARATIONS).join(', ')}`);
		await fn(page, arg);
	}
	if (steps.length > 0) {
		// The fold transitions max-height over 200ms; `motion-reduce:transition-none` is
		// on it and the context emulates reduced motion, so this is a frame, not a sleep.
		await settle(page);
	}
}

/**
 * probe measures every element matching a selector, in the page.
 *
 * `:document` measures the document element itself, which is how page-level horizontal
 * overflow is expressed — `scrollWidth - clientWidth` on `<html>` is the number that
 * says "this page scrolls sideways".
 *
 * @param {import('playwright').Page} page
 * @param {string} selector
 * @returns {Promise<{matched: number, elements: import('./evaluate.mjs').Measured[], error?: string}>}
 */
export async function probe(page, selector) {
	if (selector !== ':document') {
		// Give a slow render a chance before concluding the selector is stale, but do
		// not let a genuine miss hang the run — an absent match is a real verdict.
		await page.waitForSelector(selector, { timeout: 3000, state: 'attached' }).catch(() => {});
	}
	try {
		return await page.evaluate((sel) => {
			// `mainTop` is measured from the top of <main>, not the viewport, so the site
			// header's height (which wraps below md) never moves the number.
			const mainTopEdge = document.querySelector('main')?.getBoundingClientRect().top ?? null;
			const nodes =
				sel === ':document'
					? [document.documentElement]
					: Array.from(document.querySelectorAll(sel));
			const elements = nodes.map((el, index) => {
				const rect = el.getBoundingClientRect();
				const style = getComputedStyle(el);
				// scrollWidth/clientWidth are both 0 on a non-scrollable box — an inline <a>
				// or <span>, for instance — so their difference would read as a confident
				// "0, no overflow" for exactly the elements most likely to be overflowing
				// their text. Report it as unmeasurable instead and let evaluate() say so.
				//
				// Per axis, not per element: a box can be collapsed in one axis and
				// measurable in the other. A closed disclosure fold (`max-height: 0` with
				// `overflow-hidden`) has a real clientWidth and a zero clientHeight, so one
				// shared flag would either fabricate an overflowY of the entire content
				// height, or throw away a perfectly good overflowX.
				const measurableX = el.clientWidth > 0;
				const measurableY = el.clientHeight > 0;
				return {
					index,
					tag:
						el.tagName.toLowerCase() +
						(el.id ? `#${el.id}` : '') +
						(typeof el.className === 'string' && el.className
							? `.${el.className.trim().split(/\s+/).slice(0, 3).join('.')}`
							: ''),
					width: Math.round(rect.width * 100) / 100,
					height: Math.round(rect.height * 100) / 100,
					overflowX: measurableX ? el.scrollWidth - el.clientWidth : null,
					overflowY: measurableY ? el.scrollHeight - el.clientHeight : null,
					// window.innerWidth, not clientWidth: it is the width placeCard clamps against.
					gutterRight: Math.round((window.innerWidth - rect.right) * 100) / 100,
				aspect: rect.height > 0 ? Math.round((rect.width / rect.height) * 1000) / 1000 : null,
					mainTop: mainTopEdge === null ? null : Math.round((rect.top - mainTopEdge) * 100) / 100,
					fontSize: parseFloat(style.fontSize) || 0,
					visible: rect.width > 0 && rect.height > 0 && style.visibility !== 'hidden',
					text: (el.textContent || '').trim().replace(/\s+/g, ' ').slice(0, 60)
				};
			});
			return { matched: elements.length, elements };
		}, selector);
	} catch (err) {
		return { matched: 0, elements: [], error: `probe failed: ${/** @type {Error} */ (err).message}` };
	}
}

/** @param {boolean} headed */
export function launch(headed = false) {
	return chromium.launch({ headless: !headed });
}
