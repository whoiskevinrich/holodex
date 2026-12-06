// The assertion table (HOLODEX-349).
//
// This is the file you edit. Everything else in `web/geometry/` is machinery.
//
// An assertion is a layout invariant written against a *property* of a page rather
// than against a page. That is the whole point (spec D6): the owner says "media 902's
// headshots are unusably small", and what gets written back is not "media 902" but
// "any page with ten or more people" — which covers the rung he happened to look at,
// the two rungs above it, and the rung somebody adds next year.
//
// See README.md in this directory for the shape of one, and `docs/testing-strategy.md`
// for when adding one is the right move.

import { METRICS } from './evaluate.mjs';

/**
 * @typedef {object} Assertion
 * @property {string} key            Stable slug; names the assertion in the report.
 * @property {string} finds          What breaking this invariant looks like to a human.
 * @property {(e: import('./manifest.mjs').Entry) => boolean} [when]
 *   Selects addressed fixture pages by their manifest coordinate. Exactly one of
 *   `when` or `urls` is required.
 * @property {string[]} [urls]       Literal pages, for surfaces the manifest does not
 *   address — the list pages, whose subject is the unaddressed breadth pool.
 * @property {{why: string, met: (m: any) => boolean}} [requires]
 *   Gate on the shape of the seeded fixture. Skipped, with the reason printed, when
 *   unmet — for assertions that can only distinguish right from wrong at `-big`.
 * @property {string[]} [prepare]    Named page preparations to run before measuring.
 * @property {string} selector       CSS selector, or `:document` for the page itself.
 * @property {'each'|'count'} [applies]  Default `each`.
 * @property {'width'|'height'|'overflowX'|'overflowY'|'fontSize'|'gutterRight'|'mainTop'|'aspect'} [measure]
 *   Required for `each`; ignored for `count`.
 * @property {{min?: number, max?: number}} expect
 * @property {string[]} [widths]    Width keys to run at (browser.mjs WIDTHS). Default: every
 *   width. For an invariant that only exists at one width — the phone-only layout — so it
 *   is never measured, and vacuously passed, where the layout does not apply.
 * @property {number} [atLeast]      Minimum matches before the assertion means anything.
 *   Default 1. Set 0 only when an empty page is genuinely one of the valid states.
 * @property {string} [blockedBy]    Ticket key for a bug that is filed and not yet
 *   fixed. The assertion still runs; a failure is reported but does not fail the run,
 *   and a *pass* is reported as news — the marker has gone stale.
 */

/**
 * The rungs whose variant is also the page's long prose: a video's overview (`text`) and a
 * film's description (`filmtext`, HOLODEX-359). Both render through ExpandableText.
 * @param {import('./manifest.mjs').Entry} e
 */
const isProseRung = (e) =>
	(e.entity === 'video' && e.dimension === 'text') ||
	(e.entity === 'film' && e.dimension === 'filmtext');

/** The pages with a Table view (F82), the Tags tab that lists categories included. */
const TABLE_PAGES = ['/', '/people', '/tags', '/tags?type=categories'];

/** The five list pages at rest (F73), and their worst toolbar states. */
const LIST_PAGES = ['/', '/people', '/studios', '/films', '/tags?type=categories'];
const LIST_WORST = [
	'/?sort=resolution_desc&resolution=4K&year_min=2015&duration_min=1',
	'/people?sort=completeness_asc',
	'/people?sort=random'
];

/**
 * The one prepared state the stressed-caption assertions share (HOLODEX-372): the
 * Enrich picker open for `flood` on an un-enriched video, the stub's ten-entry
 * `searched[]` cascade expanded. One page is enough — the video is only the host and
 * the stressed thing is the caption — and `namespaces === 0` is the property that
 * guarantees the provider's chip still opens a picker (a linked provider's chip is
 * "Refresh" and opens nothing). Shared so the five cannot drift onto different pages.
 */
const stressedPicker = {
	when: (e) => e.entity === 'video' && e.dimension === 'enrich' && (e.axes.video?.namespaces ?? 0) === 0,
	prepare: ['enrich-picker-open:flood']
};

/**
 * The person hover card open on the right-most person tile (HOLODEX-439, F68 R3/R8).
 * Media pages, not film pages: a film's Cast grid ends 40px+ short of the clamp zone
 * at every width cell, so there the card never needs clamping and both rungs would
 * pass without exercising it. A media page's People grid with 25+ people runs full
 * rows whose last tile sits within 288 + 16px of the viewport's right edge at all
 * three widths — measured, not assumed. Shared so the two card rungs measure the same
 * open state.
 */
const openPersonCard = {
	when: (e) => (e.axes.video?.people ?? 0) >= 25,
	prepare: ['person-card-open']
};

/**
 * The studio hover card open on the right-most /studios list row (HOLODEX-654, F94 §46.4).
 * Shared so the two studio card rungs measure the same open state. Unlike the person rungs
 * these do NOT exercise placeCard's clamp: the card anchors to the row's left edge and no
 * studio trigger sits within 288 + 16px of the viewport's right edge at any width cell —
 * measured, a placeCard returning `shiftX: 0` still passes both. They guard the card's own
 * width and anchoring instead; the clamp is pinned by hoverCard.test.ts and the person rungs.
 */
const openStudioCard = {
	urls: ['/studios'],
	prepare: ['studio-card-open']
};

/** @type {Assertion[]} */
export const ASSERTIONS = [
	{
		key: 'person-tiles-stay-legible',
		finds:
			'Headshot tiles collapsing as the cast grows, until a face is a smudge. This is the ' +
			'invariant the harness was built around — the owner’s own example was a media page ' +
			'with twelve people. It reads the cast count off whichever half of the coordinate ' +
			'applies, so one assertion covers the `people` rungs on media pages and the ' +
			'`filmcast` rungs on film pages.',
		when: (e) => (e.axes.video?.people ?? e.axes.film?.cast ?? 0) >= 10,
		// `.portrait-frame--2x3` inside a curation chip is the person tile specifically:
		// the film chips beside it on a media page use a plain aspect-ratio box, not a
		// portrait frame. The frame — not the <img> — is what sets the rendered size.
		selector: 'li.curation-chip .portrait-frame--2x3',
		measure: 'width',
		expect: { min: 40 }
	},

	{
		key: 'no-horizontal-page-overflow',
		finds:
			'Text that pushes the whole document wider than the viewport, so every page ' +
			'scrolls sideways. The `unbroken` rung — a 60+ character token with nowhere to ' +
			'wrap — is designed to cause exactly this, and CJK and the bidi pair each cause ' +
			'it differently. Scoped to the text dimensions because that is where a title, an ' +
			'overview or an entity name is the thing under test.',
		when: (e) =>
			['text', 'persontext', 'studiotext', 'tagtext', 'filmtext', 'categorytext'].includes(
				e.dimension
			),
		selector: ':document',
		measure: 'overflowX',
		expect: { max: 0 }
	},

	{
		key: 'person-card-no-page-overflow',
		finds:
			'Hovering a right-most person tile makes the whole page scroll sideways: the person ' +
			'card is absolutely positioned from its trigger and, unclamped, pushes the document ' +
			'past the viewport (the HOLODEX-356 guard, with a card open).',
		...openPersonCard,
		selector: ':document',
		measure: 'overflowX',
		expect: { max: 0 }
	},

	{
		key: 'person-card-inside-gutter',
		finds:
			'The person card’s right edge running into — or past — the viewport’s right edge. ' +
			'placeCard shifts it left by the overshoot past a 16px gutter (handoff RD10); a card ' +
			'closer than 16px means the clamp stopped running or measures the wrong box.',
		...openPersonCard,
		selector: '.person-hover-card',
		measure: 'gutterRight',
		expect: { min: 16 }
	},

	{
		key: 'studio-card-no-page-overflow',
		finds:
			'Hovering the right-most /studios row makes the whole page scroll sideways: the studio ' +
			'card (F94) is absolutely positioned from its row and pushes the document past the ' +
			'viewport.',
		...openStudioCard,
		selector: ':document',
		measure: 'overflowX',
		expect: { max: 0 }
	},

	{
		key: 'studio-card-inside-gutter',
		finds:
			'The studio card’s right edge running into — or past — the viewport’s right edge. The ' +
			'card anchors to the row’s left edge at 288px wide, so this fails when the card grows ' +
			'past its width cap or anchors somewhere further right; the shared clamp itself is ' +
			'proved by the person rungs, since no studio row sits close enough to need it.',
		...openStudioCard,
		selector: '.studio-hover-card',
		measure: 'gutterRight',
		expect: { min: 16 }
	},

	{
		key: 'overview-fits-the-rail',
		finds:
			'The synopsis losing its tail. HOLODEX-363 moved the overview from the subject column ' +
			'into the rail, whose floor is 320px — at the narrowest two-column width that is a ' +
			'390px track, and the `unbroken` rung’s 60-character token overflowed it by 34px on ' +
			'the first live check. Nothing scrolled and nothing poked out: the line clamp’s ' +
			'overflow:hidden simply cut the word off. Measured on the <p> (the visitor render), ' +
			'not the section, because the section is the thing doing the clipping — and under ' +
			'the `visitor-view` preparation, because the harness runs as owner and the owner’s ' +
			'overview is a SourceBadge with no <p> at all: without the switch this matched nothing ' +
			'on all 54 pages and the vacuity guard refused it, correctly.',
		// `empty` is the one text rung with no synopsis at all, so it has no #field-overview
		// to measure and would otherwise report as vacuous on every run.
		when: (e) => e.entity === 'video' && e.dimension === 'text' && e.variant !== 'empty',
		prepare: ['visitor-view'],
		selector: '#field-overview p',
		measure: 'overflowX',
		expect: { max: 0 }
	},

	{
		key: 'field-overview-renders-once',
		finds:
			'A second #field-overview on the page. It is the deep-link anchor the completeness ' +
			'queue jumps to, and HOLODEX-363 rejected a viewport-conditional placement precisely ' +
			'because a media-query branch would have rendered it twice. Two matches means a ' +
			'second render site came back, or the hidden completeness fallback anchor stopped ' +
			'honouring hasPageAnchor. Zero is a valid state (a visitor on a video with no synopsis).',
		when: (e) => e.entity === 'video',
		selector: '#field-overview',
		applies: 'count',
		expect: { max: 1 }
	},

	{
		key: 'prose-chevron-only-when-clamped',
		finds:
			'An expand chevron under prose that already fits (HOLODEX-361). It cannot change what ' +
			'the reader sees, and its aria-expanded announces a collapsed region that is not there. ' +
			'Every prose rung but `lorem` fits the five-line clamp at every width, so any chevron ' +
			'here means ExpandableText stopped measuring against the clamp budget. Video overview ' +
			'and film description both, since they are the two ExpandableText sites the fixture ' +
			'drives.',
		when: (e) => isProseRung(e) && e.variant !== 'empty' && e.variant !== 'lorem',
		selector: '#field-overview button[aria-controls], #field-description button[aria-controls]',
		applies: 'count',
		// Zero matches is the passing state, so the vacuity guard cannot stand behind this
		// one; its partner below proves the selector still finds a chevron when one is due.
		atLeast: 0,
		expect: { max: 0 }
	},

	{
		key: 'prose-chevron-when-clamped',
		finds:
			'The other half of the gate above, and what keeps it from passing vacuously: 1500 ' +
			'characters of `lorem` overflow five lines at any width, so a missing chevron strands ' +
			'the reader with the tail cut off — or means the selector above no longer matches.',
		when: (e) => isProseRung(e) && e.variant === 'lorem',
		selector: '#field-overview button[aria-controls], #field-description button[aria-controls]',
		applies: 'count',
		expect: { min: 1 }
	},

	{
		key: 'tag-chips-stay-tappable',
		finds:
			'Tag chips squeezing below a comfortable touch target once a video carries enough ' +
			'of them to wrap onto several rows.',
		when: (e) => (e.axes.video?.tags ?? 0) >= 5,
		// The inner <a>, not the chip around it, and deliberately so: a target-size
		// bound is a claim about the *actionable* region. TagLinkChip's owner branch
		// (the one the harness runs in, since it pins admin mode) wraps the link in a
		// <span> that also holds the remove ×. Before HOLODEX-357 the padding sat on that
		// span and the link was an unpadded 20px text box; the fix moved it onto the link
		// (28px). Measuring the wrapper would report the chip as compliant even if the
		// padding drifted back off the link, so keep measuring *this* node.
		selector: '#field-genres a[href^="/tags/"]',
		measure: 'height',
		// 24px is WCAG 2.2 AA (SC 2.5.8 Target Size, Minimum), adopted by HOLODEX-357.
		expect: { min: 24 }
	},

	{
		key: 'source-chips-stay-tappable',
		finds:
			'The ADR-051 chip row cramping when several providers compete for one field. The ' +
			'`enrich` dimension exists to give this something to measure: media 902 resolves ' +
			'five competing namespaces on `tagline` with no manual enrichment. The chips only ' +
			'exist once the fold and the badge are open, hence the two preparations.',
		when: (e) => (e.axes.video?.namespaces ?? 0) >= 5,
		prepare: ['metadata-fold', 'source-badge:tagline'],
		selector: '[data-source-badge="tagline"] [data-seg]',
		measure: 'height',
		expect: { min: 24 }
	},

	// --- The Enrich picker's "Searched" caption, stressed (ADR-095 D6, HOLODEX-369/372) ---
	//
	// Five invariants over one prepared state (`stressedPicker`, above the table) — the
	// picker open on an un-enriched video, the stub's ten-entry `searched[]` cascade
	// expanded. Each is its own entry because an assertion bounds one metric; together
	// they are the handoff's stressed-state row and the §11 gap HOLODEX-372 closed.
	{
		key: 'searched-list-scrolls-inside-its-cap',
		finds:
			'The expanded "Searched" list growing with its entries instead of scrolling. Ten ' +
			'4KB queries rendered in full would eat the dialog; the handoff caps the <ol> at ' +
			'max-h-24 and scrolls it. Measured as overflow because a list that fits has ' +
			'nothing to prove — the stub sends ten rows and ten rows do not fit in 96px.',
		...stressedPicker,
		selector: '#enrich-searched',
		measure: 'overflowY',
		expect: { min: 1 }
	},
	{
		key: 'searched-list-holds-its-cap',
		finds:
			'The <ol> at any height but its cap. `max-h-24` is 96px and `shrink-0` keeps it ' +
			'there: with ten rows to show the list is exactly 96px in every cell. Taller means ' +
			'the cap was dropped; shorter means the list is being squeezed by the dialog’s flex ' +
			'column again — HOLODEX-369 measured 49px of the 96 before `shrink-0`, and a ' +
			'ceiling-only bound passes that squeeze (mutation-tested: without either class the ' +
			'flex algorithm lands the list at 46–68px, under the ceiling on every cell).',
		...stressedPicker,
		selector: '#enrich-searched',
		measure: 'height',
		expect: { min: 96, max: 96 }
	},
	{
		key: 'enrich-dialog-content-fits-its-cap',
		finds:
			'The picker dialog overflowing its own max-h-[80vh] box once the caption list is ' +
			'open — content taller than the dialog with nothing scrolling it. The dialog is a ' +
			'flex column whose candidates <ul> is the flex-1 scroller; if the list stops ' +
			'shrinking, or the <ol> stops being capped, the overflow lands here. 80vh is a ' +
			'per-cell number, so the bound is on the dialog’s own overflow rather than its height.',
		...stressedPicker,
		selector: '[role="dialog"][aria-labelledby="enrich-title"]',
		measure: 'overflowY',
		expect: { max: 0 }
	},
	{
		key: 'candidates-list-survives-the-caption',
		finds:
			'The candidates listbox squeezed to nothing under the expanded caption — the ' +
			'picker’s whole purpose gone to make room for a footnote. The <ol> carries shrink-0 ' +
			'so it never takes more than its cap, and flood answers with 25 candidates, so the ' +
			'listbox has plenty to show; two rows (~80px) is the floor below which it is not ' +
			'a usable list.',
		...stressedPicker,
		selector: '#enrich-candidates',
		measure: 'height',
		expect: { min: 80 }
	},
	{
		key: 'enrich-picker-does-not-widen-the-page',
		finds:
			'A 600-character searched entry pushing the document sideways. Every rendered ' +
			'entry is `truncate`d with the full string in `title`; if either the inline line ' +
			'or an <li> loses that, the fixed-position dialog cannot contain it and the ' +
			'page scrolls horizontally at that width.',
		...stressedPicker,
		selector: ':document',
		measure: 'overflowX',
		expect: { max: 0 }
	},

	// --- A candidate's `detail` toggle costs one actions line and nothing more (F61, HOLODEX-380) ---
	//
	// Rides the same prepared state: `flood`'s labels are distinct, so every row carries a
	// `details` toggle and every row starts collapsed. The first cut put an inline-block
	// <button> straight into the <li> and it sat on the baseline with its own descent gap —
	// 74.5px where one 16px line should have made the row 66.6px. The fix is a baseline-
	// aligned flex actions line; the toggle then gained `py-1` for a 24px touch target (QA
	// §4.6, the owner's call), which is the actions line's height now. This is the number
	// both changes moved.
	//
	// F64 (HOLODEX-406) then put a 40×60 thumbnail slot beside the text block, so a row is
	// now max(text stack, 60) + py-2 and 76 is a floor as well as a ceiling — the bound
	// became an equality. That floor also swallowed one of the two mutations this used to
	// catch (a toggle without `py-1` makes the text stack 52, and the slot still holds the
	// row at 76), which is why the text block gets its own assertion right after.
	{
		key: 'collapsed-detail-row-costs-one-line',
		finds:
			'A collapsed candidate row growing past the one actions line its `details` toggle is ' +
			'allowed to add — the "zero cost when unneeded" half of the reveal rule. The row ' +
			'is max(label 20px + disambiguation 16px + the toggle’s line 24px, the 60px ' +
			'thumbnail slot) + py-2 (16px) = 76, and both stacks land on 60 by design, so 76 ' +
			'is the exact height. Above it: the actions line regaining a descent gap (77, ' +
			'mutation-tested) or the slot growing with its image. Below it: the row losing ' +
			'`py-2`. Since HOLODEX-414 the slot is an explicit `w-27 h-15` (no aspect class), ' +
			'so a slot losing `h-15` on a pictured row IS caught here: the `h-full` image ' +
			'takes its intrinsic height at 108 wide and the row balloons. ' +
			'Row 3 rather than row 1 because row 1 is the active row and row 2 carries ' +
			'the 256-char line — neither changes the collapsed height, and a plain row proves ' +
			'the rule alone.',
		...stressedPicker,
		selector: '#enrich-opt-2',
		measure: 'height',
		expect: { min: 76, max: 76 }
	},
	{
		key: 'collapsed-detail-text-block-costs-one-line',
		finds:
			'The text block of a collapsed candidate row drifting off its three lines — the ' +
			'half of the F61 rule the 60px thumbnail floor can no longer see from the row’s ' +
			'own height. Label (20px) + disambiguation (16px) + the toggle’s line (16px text + ' +
			'py-1 = 24px) = 60 exactly. A toggle without `py-1` lands it at 52 (the 24px touch ' +
			'target gone, QA §4.6); a bare <div> actions line lands it at 61 (the descent gap ' +
			'back).',
		...stressedPicker,
		selector: '#enrich-opt-2 > div.min-w-0',
		measure: 'height',
		expect: { min: 60, max: 60 }
	},

	// --- Every candidate row starts its text at the same x (F64, HOLODEX-406) ---
	//
	// The design handoff's alignment rule: the thumbnail slot is always present and always
	// the same size within one picker, so the label of a pictured row and the label of a
	// monogram row share one left edge. The harness bounds one metric on one selector and
	// has no cross-element x comparison, so the parity is asserted by construction — every
	// slot in the list is exactly the kind's width (the `<li>` is `flex items-start
	// gap-3`, so text x = slot width + 12 on every row). Since HOLODEX-414 the width is
	// per kind — `SLOT_CLASS` in candidateImage.ts — and the stressed picker opens on a
	// VIDEO page, so the kind here is `landscape` and the slot is `w-27` = 108. `applies:
	// each` over all 25 `flood` rows; `atLeast: 25` so a selector that stops matching cannot
	// pass vacuously. Mutation-tested: dropping `w-27` leaves the box to take its image’s
	// intrinsic width (the stub’s 80-wide portraits) and every row fails; swapping in an
	// `aspect-*` class is caught the same way because the bound is exact, not a minimum.
	{
		key: 'candidate-slot-is-108-wide-on-every-row',
		finds:
			'A candidate row on a media page whose thumbnail slot is not exactly 108px wide ' +
			'(the `landscape` kind, HOLODEX-414) — the slot shrinking, growing with its image, ' +
			'or collapsing on a monogram row — which shifts that row’s label off the x every ' +
			'other row uses.',
		...stressedPicker,
		selector: '[role="listbox"] > li > div[aria-hidden="true"]',
		applies: 'each',
		atLeast: 25,
		measure: 'width',
		expect: { min: 108, max: 108 }
	},

	{
		key: 'people-list-does-not-render-everything',
		finds:
			'The People list rendering every row it is given — HOLODEX-354, found by this fixture ' +
			'and fixed by F80 paging, now the whole-list scroll (HOLODEX-601): the page is as tall ' +
			'as the library but draws only the entries near the view. Only meaningful on a large ' +
			'fixture: at the default size the whole table fits under any sane page budget, so a ' +
			'small run cannot tell a virtualized list from one that draws everything. The `min` ' +
			'keeps an empty match (a renamed list role or attribute) from passing.',
		urls: ['/people'],
		requires: {
			why: 'needs a large fixture — reseed with `go run ./testdata/stressseed -big`',
			met: (m) => (m.breadth?.tables?.people?.n ?? 0) >= 500
		},
		selector: 'main [role="list"] [data-index]',
		applies: 'count',
		expect: { min: 1, max: 200 }
	},

	{
		key: 'studios-list-does-not-render-everything',
		finds:
			'The Studios list drawing every studio instead of the entries near the view — the ' +
			'People check’s twin (HOLODEX-601), since Studios rides the same whole-list scroll.',
		urls: ['/studios'],
		requires: {
			why: 'needs a large fixture — reseed with `go run ./testdata/stressseed -big`',
			met: (m) => (m.breadth?.tables?.studios?.n ?? 0) >= 500
		},
		selector: 'main [role="list"] [data-index]',
		applies: 'count',
		expect: { min: 1, max: 200 }
	},

	{
		key: 'media-grid-does-not-render-everything',
		finds:
			'The Media grid drawing every video it has paged in instead of the cards near the ' +
			'view — the People check’s twin for the longest list (HOLODEX-604). The Recently ' +
			'added shelf is not a `[role="list"]`, so only the grid counts.',
		urls: ['/'],
		requires: {
			why: 'needs a large fixture — reseed with `go run ./testdata/stressseed -big`',
			met: (m) => (m.breadth?.tables?.videos?.n ?? 0) >= 500
		},
		selector: 'main [role="list"] [data-index]',
		applies: 'count',
		expect: { min: 1, max: 200 }
	},

	{
		key: 'films-list-does-not-render-everything',
		finds: 'The Films poster grid drawing every film instead of the posters near the view (HOLODEX-604).',
		urls: ['/films'],
		requires: {
			why: 'needs a large fixture — reseed with `go run ./testdata/stressseed -big`',
			met: (m) => (m.breadth?.tables?.films?.n ?? 0) >= 500
		},
		selector: 'main [role="list"] [data-index]',
		applies: 'count',
		expect: { min: 1, max: 200 }
	},

	// --- Media parts (HOLODEX-389). The part ladder seeds three files of one media
	// whose only part source is the container tag — the source the list path never
	// used to load — under one shared title, so the browse grid filtered to that
	// title is the identical-triplet surface the field exists for. Addressed by
	// `sort=title_asc`: the ladder's "Stress baseline" titles sort ahead of every
	// coordinate-encoded `STRESS …` name and the breadth pool's `stress bulk …`, so
	// the whole triplet lands on page one. (`/?q=` would be the natural address, but
	// that deep link renders "No videos match" today — HOLODEX-404.) What the harness
	// can express is presence and box size per element; the two-rect checks the
	// design handoff asks for (badge vs duration)
	// need a metric the probe does not have and were measured by hand instead
	// (docs/design/media-parts-handoff.md §3, worklog HOLODEX-389).
	{
		key: 'part-badge-reaches-the-grid',
		finds:
			'Fewer part badges on the browse grid than the part ladder seeded — the ' +
			'container-tag-only regression: the list path resolved parts from the filename ' +
			'candidate and decisions but never loaded the file layer, so a part that lived ' +
			'only as PartNumber/DiskNumber drew nothing on the card.',
		urls: ['/?sort=title_asc'],
		selector: '.video-grid .part-badge',
		applies: 'count',
		atLeast: 3,
		expect: { min: 3 }
	},

	{
		key: 'part-badge-is-a-real-box',
		finds:
			'A part badge collapsed or inflated: it shares the duration badge\'s text-xs + ' +
			'py-0.5 treatment, so its box is the duration badge\'s box — a ' +
			'height outside that band means the two no longer read as a pair along the ' +
			'bottom edge, or a style override reached one and not the other.',
		urls: ['/?sort=title_asc'],
		selector: '.video-grid .part-badge',
		measure: 'height',
		atLeast: 3,
		expect: { min: 18, max: 26 }
	},

	{
		key: 'part-pill-beside-the-title',
		finds:
			'The header part pill missing on a video the ladder gave a part, or rendered ' +
			'twice. Exactly one: the slot shows the pill when a value exists and the owner ' +
			'"+ Set part" control when it does not, never both.',
		when: (e) => e.entity === 'video' && !!e.axes.video?.part,
		selector: '.part-pill',
		applies: 'count',
		expect: { min: 1, max: 1 }
	},

	{
		key: 'part-pill-holds-two-digits',
		finds:
			'The header pill clipping or wrapping "Part 12": the pill is shrink-0 + ' +
			'wrap-anywhere in the title row, so a two-digit ordinal must still be one line ' +
			'at every width.',
		when: (e) => e.entity === 'video' && e.axes.video?.part === '12',
		selector: '.part-pill',
		measure: 'height',
		expect: { min: 18, max: 26 }
	},

	// --- One list toolbar (F73, HOLODEX-472; testing-strategy §20.2). The list pages are
	// literal URLs: ADR-114 puts every toolbar state in the URL, so the worst cases are
	// addressable. The Media worst case is the longest sort label plus a filter count plus
	// three chips; People's owner row carries the Owner optgroup (its widest option sets
	// the select's width) and, on Random, the reroll that moves into ⋯ on a phone.
	{
		key: 'list-toolbar-single-row',
		finds:
			'The list toolbar wrapped to a second row: a sort label over the 20-character ' +
			'budget (a native select is as wide as its widest option), a new slot, or a ' +
			'spacer element eating a gap the 375px budget does not have (design handoff, ' +
			'Responsive).',
		urls: [...LIST_PAGES, ...LIST_WORST],
		selector: '[data-list-toolbar]',
		measure: 'height',
		expect: { max: 40 }
	},

	{
		key: 'list-page-no-horizontal-overflow',
		finds:
			'A list page scrolling sideways — the toolbar, the chips row or the A–Z rail ' +
			'pushing the document past the viewport (HOLODEX-436 came back).',
		urls: [...LIST_PAGES, ...LIST_WORST],
		selector: ':document',
		measure: 'overflowX',
		expect: { max: 0 }
	},

	{
		key: 'list-chips-one-line-phone',
		finds:
			'Active-filter chips wrapping onto a second row on a phone, where they should ' +
			'scroll sideways in one line — the wall of controls above the data, back.',
		urls: [LIST_WORST[0]],
		widths: ['phone'],
		selector: '[data-list-chips]',
		measure: 'height',
		expect: { max: 28 }
	},

	{
		key: 'list-first-row-near-top-phone',
		finds:
			'Something new stacked above a list on a phone: F73 allows the title, one toolbar ' +
			'row, one chip row and the count line before the first row of data, which fits ' +
			'in 200px of <main>. Media is measured sorted, so the Recently Added shelf (itself ' +
			'data) stays out of it.',
		urls: ['/?sort=title_asc', '/people', '/studios'],
		widths: ['phone'],
		selector: ':is(.video-grid > :first-child, main ul > li:first-child)',
		measure: 'mainTop',
		expect: { max: 200 }
	},

	{
		key: 'az-rail-on-phone',
		finds:
			'The A–Z index missing on a phone, or rendered twice — below `sm` it is one fixed ' +
			'rail on the right edge, never the wrapping sticky bar above the rows.',
		urls: ['/people', '/studios'],
		widths: ['phone'],
		selector: 'nav[aria-label="Jump to letter"].fixed',
		applies: 'count',
		expect: { min: 1, max: 1 }
	},

	{
		key: 'az-rail-clear-of-rows',
		finds:
			'The A–Z rail covering row content you can tap: the rail sits 4px in from the ' +
			'right edge and is ~21px wide, so every row must keep 26px clear (`pr-5` below `sm`).',
		urls: ['/people', '/studios'],
		widths: ['phone'],
		selector: 'main ul > li',
		measure: 'gutterRight',
		expect: { min: 26 }
	},

	// --- F82 list views: the shared Table view and Tags Posters (testing-strategy §33.3) ---
	// The view is a remembered choice, not a URL state, so each of these reaches it
	// through the `view` preparation.

	{
		key: 'list-table-no-horizontal-overflow',
		finds:
			'A Table view scrolling sideways: a column that should have dropped at this width, ' +
			'or a long title widening a table that is not fixed-layout.',
		urls: TABLE_PAGES,
		prepare: ['view:table'],
		selector: ':document',
		measure: 'overflowX',
		expect: { max: 0 }
	},
	{
		key: 'list-table-row-height',
		finds: 'A Table row off its 44px: a cell wrapping instead of truncating, or a stray padding.',
		urls: TABLE_PAGES,
		prepare: ['view:table'],
		selector: 'main tbody tr',
		measure: 'height',
		expect: { min: 43, max: 45 }
	},
	{
		key: 'list-table-drops-columns-at-phone',
		finds:
			'A low-priority column still taking width at 375px (Media: res, added, size, done; ' +
			'Tags: parent), the priority rule having regressed.',
		urls: ['/', '/tags'],
		widths: ['phone'],
		prepare: ['view:table'],
		selector: 'main thead th.hidden',
		measure: 'width',
		expect: { max: 0 }
	},
	{
		key: 'list-table-keeps-columns-at-phone',
		finds: 'A Table at 375px showing the name alone: every row needs at least one more column.',
		urls: TABLE_PAGES,
		widths: ['phone'],
		prepare: ['view:table'],
		selector: 'main thead th:not(.hidden)',
		applies: 'count',
		expect: { min: 2 }
	},
	{
		key: 'list-table-visitor-no-owner-columns',
		finds: 'An owner-only column (size, done) reaching a visitor: Media shows four columns to them.',
		urls: ['/'],
		widths: ['wide'],
		prepare: ['view:table', 'visitor-view'],
		selector: 'main thead th',
		applies: 'count',
		expect: { min: 4, max: 4 }
	},
	{
		key: 'az-rail-clear-of-table',
		finds:
			'The A–Z rail covering the People Table’s last column (the Done ring): the table ' +
			'keeps `pr-6` below `sm`, so its cells end at least 26px from the edge.',
		urls: ['/people'],
		widths: ['phone'],
		prepare: ['view:table'],
		selector: 'main tbody td:last-child',
		measure: 'gutterRight',
		expect: { min: 26 }
	},
	{
		key: 'tag-poster-aspect',
		finds: 'A Tags Posters frame drifting off 16:9 — the media thumbnail shape, not People’s 2:3.',
		urls: ['/tags', '/tags?type=categories'],
		prepare: ['view:posters'],
		selector: 'main .poster-card-frame',
		measure: 'aspect',
		expect: { min: 1.76, max: 1.79 }
	}
];

/**
 * validate refuses a malformed assertion at startup rather than at measurement time.
 *
 * A typo in `measure` would otherwise read back as `undefined` for every element and
 * fail every page with an incomprehensible message; a missing `when`/`urls` would
 * select no pages and quietly contribute nothing. Both are much cheaper to catch here.
 *
 * @param {Assertion[]} list
 * @param {string[]} [widthKeys]  The run matrix's width keys, to check `widths` against.
 * @returns {string[]} problems, empty when the table is sound
 */
export function validate(list = ASSERTIONS, widthKeys) {
	const problems = [];
	const seen = new Set();
	for (const [i, a] of list.entries()) {
		const at = a.key ? `assertion "${a.key}"` : `assertion #${i}`;
		if (!a.key) problems.push(`${at}: missing key`);
		else if (seen.has(a.key)) problems.push(`${at}: duplicate key`);
		seen.add(a.key);

		if (!a.finds) problems.push(`${at}: missing "finds" — say what breaking this looks like`);
		if (a.widths && widthKeys) {
			const unknown = a.widths.filter((w) => !widthKeys.includes(w));
			if (unknown.length || a.widths.length === 0) {
				problems.push(`${at}: widths must be a non-empty subset of ${widthKeys.join(', ')}, got ${JSON.stringify(a.widths)}`);
			}
		}
		if (!a.selector) problems.push(`${at}: missing selector`);
		if (Boolean(a.when) === Boolean(a.urls)) {
			problems.push(`${at}: needs exactly one of "when" (manifest-addressed pages) or "urls" (literal pages)`);
		}
		if (!a.expect || (a.expect.min === undefined && a.expect.max === undefined)) {
			problems.push(`${at}: "expect" needs a min, a max, or both`);
		}
		const applies = a.applies ?? 'each';
		if (applies !== 'each' && applies !== 'count') {
			problems.push(`${at}: applies must be "each" or "count", got ${JSON.stringify(a.applies)}`);
		} else if (applies === 'each' && !METRICS.includes(/** @type {string} */ (a.measure))) {
			problems.push(`${at}: measure must be one of ${METRICS.join(', ')}, got ${JSON.stringify(a.measure)}`);
		}
	}
	return problems;
}
