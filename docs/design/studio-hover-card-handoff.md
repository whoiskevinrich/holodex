# Studio hover card, and one studio logo box everywhere — design handoff

**Ticket:** HOLODEX-653 (F94) · **Status:** Layout approved 2026-12-05; pre-build · **Date:** 2026-12-05 ·
**Spec:** [`studio-hover-card.md`](../specs/studio-hover-card.md) P0-1–P0-8, RD1–RD10 ·
**Sibling:** [`person-hover-card-handoff.md`](person-hover-card-handoff.md) (F68), whose interaction,
motion and placement sections this handoff reuses rather than restates.

## Decision

![Studio hover card — media-page trigger with the card open; wordmark, monogram, loading and stressed cards; the shared logo box on five surfaces](studio-hover-card-mockup.svg)

The owner picked **layout A, "person parity"** on 2026-12-05: the person card's frame with the
headshot slot holding the studio's logo box. Two pieces of work ride one ticket:

1. **The card.** `StudioHoverCard.svelte`, mounted only by a new `StudioLinkChip.svelte`. Both chips
   (`PersonLinkChip` and `StudioLinkChip`) become thin shells over one entity-generic trigger, so the
   hover behaviour exists once.
2. **The logo box everywhere.** `StudioLogoBox` gains a `size` knob (`md` default, `sm` and `card` new) and a
   `decorative` knob, and replaces the hand-rolled studio image on four more surfaces.

Cinémathèque is the only look (HOLODEX-476); every state in the mockup is Cinémathèque.

## Surfaces

### Card mounts (spec RD6, RD7)

| Surface | File | Trigger (unchanged) | How the chip mounts |
|---|---|---|---|
| Media page studio | `web/src/routes/media/[id]/+page.svelte` (~:1990) | `StudioLinkCard` (logo box, name, count; wordmark caption rule kept) | `<StudioLinkChip id={s.id} name={s.display_name ?? s.name}><StudioLinkCard studio={s} /></StudioLinkChip>` |
| Film page studio | `web/src/routes/films/[id]/+page.svelte` (~:765) | same `StudioLinkCard` | same wrap |
| Studios list row | `web/src/routes/studios/+page.svelte` → `entity/StudioListRow.svelte` | the bordered row, its `<a>` stretched over the row by `::after` | Wrap the **whole row** (`wrapClass="relative block"`), never the `<a>` alone: the row's own `relative` must stay the `::after`'s containing block, or the stretch shrinks to the link and the row stops navigating from its padding. The card anchors below-start of the link. |
| Studios table name cell | `web/src/routes/studios/+page.svelte` `nameCell` snippet, rendered by `sort/ListTable.svelte` inside the first cell's `<a>` | `ListTable`'s first-cell link | Mount inside `nameCell` is not possible (the chip must wrap the link, and `ListTable` owns it). Give `ListTable` an optional `firstCellWrap` snippet the Studios page fills with `StudioLinkChip`; the name column sets `noClip`, because a `truncate` cell is `overflow: hidden` and would clip the card. The `<a>` keeps its own `truncate`. |
| `/search` page studio rows | `entity/SearchResultsPanel.svelte`, `variant="page"` only | the row's own `<a>` (option role, roving tabindex, handlers untouched) | As F68's people rows: rows carry `studioId`; the page variant wraps them; the dropdown never does |
| Nav search dropdown | same panel, `variant="dropdown"` | — | **No chip.** Logo only (below). |
| Studio's own page | `web/src/routes/studios/[id]/+page.svelte` | — | **No chip.** |

### Logo box mounts (spec RD8)

| Surface | File | Today | After |
|---|---|---|---|
| Media / film `StudioLinkCard` | `entity/StudioLinkCard.svelte` | `StudioLogoBox` md | unchanged |
| Studios list rows | `entity/StudioListRow.svelte` | `StudioLogoBox` md | unchanged |
| `/search` page + dropdown rows | `entity/SearchResultsPanel.svelte` `studioRow()` | text only | `StudioLogoBox size="sm" decorative` before the label (rows carry the `Studio` so the box has `logo_url`/`icon_url`/`image_halo`) |
| Studios table name cell | `routes/studios/+page.svelte` `nameCell` | text only | `StudioLogoBox size="sm" decorative` + the name, `flex items-center gap-2` |
| Studio page hero | `routes/studios/[id]/+page.svelte` `hero` snippet | name only | `StudioLogoBox decorative` (md) beside the `NameEditControl` heading, `flex items-center gap-3`; the heading stays the `h1` |
| Completeness queue | `completeness/CompletenessQueueRow.svelte` (~:96) | hand-rolled `h-[26px] w-10` icon-only `<img>` | `StudioLogoBox size="sm" decorative` — logo first. The queue row must then carry `logo_url` and the per-role `image_halo`, not just `icon_url`/`icon_halo`. |
| Media page studio value with no linked studio | `routes/media/[id]/+page.svelte` | plain text | unchanged: there is no studio record to draw |

## Components

### `entity/EntityHoverChip.svelte` (new) — the shared trigger

Lift `PersonLinkChip`'s plumbing as-is: the transparent wrapper `<span role="presentation">` that
finds the consumer's `<a>` with `querySelector('a')`; the intent and grace timers; focus-in opens at
once; focus-out closes; `use:dismissable`; `aria-describedby` set on the consumer's link while open;
the placement wrapper (`absolute left-0 z-50`, `top-full mt-1.5` or `bottom-full mb-1.5`,
`translateX(shiftX)`) and re-measure on `resize`/`scroll`; never under `pointer: coarse`.

Props: `{ key: string; load: () => CardLease<T>; wrapClass?; children: Snippet; card: Snippet<[T | null, string]> }`.
`key` (`person:12`, `studio:7`) prefixes the DOM ids; `load` is the entity's cached fetch; `card`
renders the entity's card given the payload (null while loading) and the card's DOM id.

The module-level pieces in `person/personCard.svelte.ts` that are not person-specific
(`OPEN_DELAY_MS`, `CLOSE_GRACE_MS`, `placeCard`, `cannotHover`, the single-open `hoverCard.openToken`,
the lease/abort cache) move to `entity/hoverCard.svelte.ts`. One `openToken` for both kinds is what
makes "one card open app-wide" hold across a person and a studio. `loadPersonCard` stays in
`personCard.svelte.ts` over the shared cache; `entity/studioCard.ts` adds `loadStudioCard`.

`PersonLinkChip` and `StudioLinkChip` each become a few lines: `EntityHoverChip` with their `load`
and their card. Their props and every existing mount stay as they are.

### `entity/StudioHoverCard.svelte` (new) — the card

Props `{ id: number; name: string; card: StudioCard | null; cardId: string }`, the same shape as
`PersonHoverCard`. Root classes copied from `PersonHoverCard`, typography resets included:
`w-72 max-w-[calc(100vw-2rem)] rounded-theme border border-rule bg-surface p-3 text-left text-sm font-normal normal-case tracking-normal text-ink shadow-lg`,
`role="group"`, `aria-label={shownName}`.

### `StudioLogoBox` knobs (changed)

| Knob | Values | Effect |
|---|---|---|
| `size` | `'md'` (default) · `'card'` · `'sm'` | **md** = today: `h-12 min-w-12 max-w-48`, image `p-1`, monogram `text-sm`, empty `w-12`. **card** = md with the width cap narrowed to `max-w-32` (`h-12 min-w-12 max-w-32`: 48 px tall, ≤ 128 px wide); used only by `StudioHoverCard` (spec RD11), so a 4:1 wordmark draws 128 × 32. **sm** = `h-6 min-w-6 max-w-24` (24 px tall, ≤ 96 px wide), image `p-0.5`, monogram `text-xs`, empty `w-6`. Same order (logo → icon → monogram), same bare image + halo, same dashed plate under the monogram only, same `object-contain`. |
| `decorative` | `false` (default) · `true` | `true` = the caller always writes the name beside the box, so `alt=""` whatever the wordmark state. The card, the hero, and every `sm` mount set it. `StudioLinkCard` and `StudioListRow` don't: they keep the caption rule, where a wordmark's alt is the name. |

`bind:wordmark` still works with either knob; callers that set `decorative` simply don't bind it.
Update the `StudioLogoBox` row in `entity/CLAUDE.md` with both knobs, and add rows for the three new
files.

## The card — anatomy

```
┌──────────────────────────────────────────────┐  w-72 · p-3 · bg-surface · border-rule · rounded-theme · shadow-lg
│ ┌──────┐  Northlight Pictures                │  ← header = <a href="/studios/{id}">, flex gap-3
│ │ logo │  27 videos · 3 films                │  ← meta: text-xs text-muted, " · " joined
│ │ 48px │  also known as Northlight, NLP      │  ← aliases: text-xs italic text-muted, truncate (max 3)
│ └──────┘                                      │
│ ──────────────────────────────────────────── │  ← mt-2 border-t border-rule pt-2
│ Videos  Films  (◉ provider-1)                 │  ← text-xs; links text-accent hover:text-ink
└──────────────────────────────────────────────┘
```

| Element | Spec | Notes |
|---|---|---|
| Header | `<a href="/studios/{id}" class="group/card flex min-w-0 flex-1 gap-3">` | Named group, as in `PersonHoverCard`: the Studios list row is itself a hover target. `title={shownName}` so a truncated name is still readable. |
| Logo | `StudioLogoBox studio={…} size="card" decorative` (48 px tall, width follows the logo up to 128 px; spec RD11) | Logo → icon → monogram plate. The `Studio` passed in is built from the card payload. |
| Name | `display_name ?? name`; `skin-title truncate font-display text-sm font-semibold group-hover/card:text-accent` | **Always shown, wordmark or not** (spec RD2). |
| Meta | `videoCount(video_count)` · `N film(s)` only when `film_count > 0` | Absent segments dropped, never "—". |
| Aliases | "also known as A, B, C", first three, `block truncate` | Omitted when empty. |
| Link row | `flex flex-wrap items-center gap-x-3 gap-y-1` · Videos `/studios/{id}#videos` · Films `/studios/{id}#films` (only when `film_count > 0`) · `ProviderLinkBadge` per `sortExternalLinks(external_links)` | Rendered only once the payload has landed. Both anchors already exist and land (`EntityVideos`, HOLODEX-459). |
| Provider chip | `ProviderLinkBadge link={…} entityName={shownName}`, unchanged. **Linked branch** (the payload's link has an http(s) `url`, built server-side from the provider's studio link template or its stored `_source_url`): an `<a href={url} target="_blank" rel="noopener noreferrer">`, `aria-label` "View {name} on {provider}'s site (opens in a new tab)", hover and `focus-visible` → `border-accent text-ink` (+ `ring-1 ring-accent` on focus). **Degraded branch** (no url): a non-interactive `<span>` pill, `aria-label` "Known to {provider}", no hover. Shell either way: `rounded-full border-rule px-2 py-0.5 text-xs text-muted`, 16 px `ProviderIcon` + label. | Spec RD4 (owner ask 2026-12-06): clickable like the person card's. Tab order already includes the badges (see "Placement, interaction, motion"). |

The card reads one public endpoint, `GET /api/v1/studios/{id}/card`, through `api.getStudioCard(id, signal)`
and a `StudioCard` type in `types.ts`. Its shape is pinned by the API test in
[testing-strategy §46](../testing-strategy.md#46-studio-hover-card-f94-holodex-653).

## States

| State | What shows | Mockup |
|---|---|---|
| Loaded, square logo | Full anatomy | A |
| Wordmark | Logo up to 128 px wide; name beside it; logo `alt=""` | B |
| No image | Dashed monogram plate (`bg-logo-plate`, `text-logo-plate-ink`) | C |
| Sparse | No films → no segment and no Films link; no aliases → no line; no links → no badges. Videos always shows. | C |
| Loading | An empty `span` at the logo box's md footprint (`h-12 w-12 shrink-0`, no border, `aria-hidden`) + the name from the chip's props; no meta, no link row. Don't mount `StudioLogoBox` before the payload: it would request the image without knowing which role wins. | D |
| Stressed | A 4:1 wordmark capped at 128 px (128 × 32); the name gets ~124 px (about 15 characters) and a longer name and the aliases truncate | E (spec RD11) |
| Error / 404 | Card closes or never opens; not cached, next hover retries | — |
| Touch | Nothing mounts; the link navigates | — |

## Tokens

The person card's set, nothing new: `bg-surface` `border-rule` `rounded-theme` `shadow-lg` (the
floating-panel recipe), `text-ink` `font-display` `skin-title` (name), `text-muted` (meta, aliases),
`text-accent` (links, name on hover), `bg-logo-plate` `text-logo-plate-ink` `border-dashed` (monogram
only), the halo hook classes from `#lib/halo.ts`. The mockup's hex values are Cinémathèque's own
`:root` tokens from `web/src/app.css`.

## Placement, interaction, motion

Identical to F68 — see [person-hover-card-handoff.md](person-hover-card-handoff.md), "Layout &
placement", "Interaction" and "Motion". The shared trigger means there is one implementation, so
nothing here may diverge. The only studio-specific Tab order is: link → header (studio page) →
Videos → Films → provider badges → next item.

## Accessibility

- Card: `role="group"`, `aria-label` = the shown name; not `dialog`, not `tooltip`. The consumer's
  link carries `aria-describedby` while open.
- The name is announced once: the card's logo is `decorative` (`alt=""`) because the name is text
  beside it. The same holds for every `sm` mount and the hero.
- `StudioLinkCard` and `StudioListRow` keep the caption rule: a wordmark there has the name as its
  alt and the link's `title`.
- Coarse pointers get the plain link, which reaches everything the card links to.

## QA checklist

Run on the stress fixture (`backend-stress` + `web`; check `excludedportrange` first and use the
`-9300`/`-9600` pair if needed) in Cinémathèque, with the Browser pane in front. Setup: one studio
with a square logo, ≥1 film, ≥1 alias and a provider link; one with a wide wordmark logo; one with
no image, no films, no aliases. `[agent]` items use `javascript_tool` computed styles and
`getBoundingClientRect`.

1. `[smoke]` `cd web && npm run check && npm run test` pass; `make test` passes.
2. `[agent]` Media page: hovering the studio opens nothing before 250 ms and the card after; its
   `background-color`, `border-color` and `border-radius` match `--surface`, `--rule`, `--radius`.
3. `[agent]` Leave the trigger → closed after 150 ms; leave and enter the card within 150 ms → stays
   open.
4. `[agent]` Open a person card on the media page's Cast tile, then hover the studio: the person card
   closes as the studio card opens (one open app-wide).
5. `[agent]` Tab onto the film page's studio: opens at once; Tab walks header → Videos → Films →
   badge; Escape closes and focus is back on the studio link.
6. `[agent]` Studios list: hover a row → card below-start of the row; click the row's padding (not
   the name) → navigates to the studio.
7. `[agent]` Studios table view: hover the name cell → the card is fully visible (not clipped by the
   cell); the name still truncates.
8. `[agent]` `/search` page: studio rows open the card and keep `role="option"` and roving tabindex;
   the nav dropdown's studio rows show the logo and mount no chip.
9. `[agent]` Studio with no image, no films, no aliases: card shows the monogram plate, "N videos"
   only, Videos only; same width as the full card.
10. `[agent]` Wordmark studio: card shows the logo **and** the name; the card's `img` has `alt=""`;
    the media page's own trigger for that studio still drops its caption.
11. `[agent]` Resize to 400 px wide, hover the right-most Studios list row: card right edge ≤
    `innerWidth − 16`, and `scrollWidth === clientWidth`.
12. `[agent]` Network: repeated hovers of one studio make one `/studios/{id}/card` request; a failed
    one is retried on the next hover.
13. `[agent]` Mobile preset (`pointer: coarse`): no card mounts on any surface; links navigate.
14. `[agent]` Logo box sizes: on `/search`, the table view and the completeness queue the box is 24 px
    tall and ≤ 96 px wide; on the studio page hero, the media page and the list rows it is 48 px tall
    and ≤ 192 px wide; in the card it is 48 px tall and ≤ 128 px wide. The queue shows a studio's
    logo where it used to show only its icon.
15. `[agent]` Studio page: the logo sits beside the heading, the heading is still the `h1`, and no
    card mounts anywhere on the page.
16. `[agent]` Wide-wordmark studio's card: the logo box's `getBoundingClientRect().width` is ≤ 128
    and the name element's is ≥ 120 (spec RD11); the same studio's `StudioLinkCard` box still
    reaches 192.
17. `[human]` Do the small logos on `/search` and in the table read as logos at 24 px, or as noise?
18. `[agent]` Studio with a provider link: the card's provider chip is an `<a>` whose `href` is
    http(s), with `target="_blank"` and a `rel` containing `noopener`; hovering it gives
    `border-color` = `--accent` and `color` = `--ink`. A provider with no studio page renders a
    `<span>` with `aria-label` "Known to {provider}".
19. `[human]` Click the provider-1 chip in a card: the studio's page on provider-1 opens in a new
    tab, and Holodex stays put.
