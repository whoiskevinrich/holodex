# Handoff Spec: Decisions left on a video (F91)

**Spec**: [decisions-left.md](../specs/decisions-left.md) ·
**Story**: [HOLODEX-646](https://whoiskevinrich.atlassian.net/browse/HOLODEX-646) ·
**Builds on**: [provider-and-field-filters-handoff.md](provider-and-field-filters-handoff.md) (F90),
which retires the completeness ring and adds the Enriched column. This handoff assumes F90 has
landed.

Signed off by the owner on 2026-12-03.

![Card chip states, the To decide column and the sort menu](decisions-left-mockup.svg)

## Overview

The owner sees, on every video card and in Media's Table view, whether a video is linked to a
provider and how many field decisions are still theirs to make. Media's sort menu gains **Most to
decide**. What counts as a decision, and what each state means, is in the spec. This doc covers only
what's drawn.

| Spec requirement | Surface |
|---|---|
| P0-3 To decide sort | Sort menu, column header |
| P0-4 The `decisions` condition | Query chips |
| P0-5 To decide column | Media Table view |
| P0-6 Card chip | Video card |

## Layout

### 1. Card chip

The chip goes in the card's bottom-left overlay group, where the ring sat before F90. The part
badge follows it in the same group (`gap-1`).

- **Treatment**: the part badge's: `rounded-theme bg-black/70`, `px-1 py-[3px]`, `text-xs`, with the
  contents `inline-flex items-center gap-1`.
- **Mark**: a 12px (`h-3 w-3`) stroke glyph, `stroke-current`. Linked uses `text-accent`; unlinked and
  dismissed use `text-muted`.
- **After the mark**:

| State | After the mark |
|---|---|
| Linked, count > 0 | the count, `text-accent tabular-nums` |
| Linked, count 0 | a 12px check, `text-ink` |
| Unlinked or dismissed, count > 0 | the count, `text-accent tabular-nums` |
| Unlinked or dismissed, count 0 | nothing; the mark stands alone |

A check only ever follows the link mark, so an unlinked video never reads as done.

### 2. Media Table view column

- **Column**: `to_decide` goes after F90's `enriched` column, owner-only. The header reads
  **To decide**, the column is right-aligned and 6rem wide, and it keeps `keepBelow: 'lg'` like
  Enriched.
- **Cell**: the same 12px mark (`gap-1.5`), then the count in `text-sm tabular-nums`. Counts above 0
  are `text-ink` and 0 is `text-muted`, matching Enriched's rule. A cell never shows a check: this is
  a column of numbers.

### 3. Sort menu

`MEDIA_SORTS`' owner optgroup gains **Most to decide** (14 characters) after F90's Least enriched.
There's no Least to decide, because the owner's job is the top of the list. The column header
selects it, shows `↓` while it's active, and does nothing when clicked while active.

### 4. Query chips

`decisions:` conditions render as `FilterChip`s with the owner-only key glyph, like F90's `has`
chips:

| Query | Chip |
|---|---|
| `decisions:>0` | Decisions left |
| `decisions:0` | No decisions left |
| `decisions:>2`, `decisions:3` | Decisions left: more than 2 / Decisions left: 3 |
| `-decisions:>0` | No decisions left (the NOT folds into the wording, as F90's `-has` does) |

## Design tokens used

Only existing tokens; no new ones.

| Token | Usage |
|---|---|
| `--accent` | Link mark when linked; a count above 0 on the card; the active column header |
| `--ink` | Check; column counts above 0 |
| `--muted` | Unlinked and dismissed marks; 0 in the column |
| `--radius` (`rounded-theme`) | Chip |
| `bg-black/70` | Chip background, shared with the part and duration badges over a poster |

## Components

| Component | Change |
|---|---|
| New `curation/DecisionsMark.svelte` | The mark plus the count or check. Props: link state, count, `variant: 'card' \| 'cell'`. The card variant draws the badge chrome and the cell variant is bare. It owns the three glyphs and the accessible text (below), so both surfaces say the same thing |
| `video/VideoCard.svelte` | Mounts `DecisionsMark` (card) in the bottom-left overlay group when the item carries the owner-only decisions summary, followed by the part badge. Appends the accessible text to the card link's `sr-only` tail, next to ", watched" |
| `listColumns.ts` / `ListTable` | Adds the `to_decide` column; its cell mounts `DecisionsMark` (cell) |
| `filters.ts` / `listState.ts` | Adds Most to decide to the owner sorts |
| `FilterChip` / `query.ts condLabel` | Adds the `decisions` labels |

Add `DecisionsMark` to `curation/CLAUDE.md`'s table in the same change.

## States and interactions

| Element | State | Behaviour |
|---|---|---|
| Card chip | Any | Not a control. It sits in the overlay's `pointer-events-none` group with no `pointer-events-auto`, so a click lands on the card link like the part badge. No hover state and no tooltip |
| Card chip | Visitor, or the owner previewing as a visitor | Not rendered; the part badge takes the corner as in F90 |
| Card chip | Count changes after a decision | Shows the new count on the next list read; no live update or animation |
| Column cell | Hover | `title` = the accessible text |
| Column header | Click while inactive | Sorts Most to decide; the URL's `sort` updates like other sorts |
| Column header | Click while active | No change |
| Most to decide | Ties | No marker; default order |

## Responsive behaviour

| Breakpoint | Changes |
|---|---|
| All | Card chip unchanged at every card size; it never wraps (at most a mark plus three characters) |
| Below `lg` | The To decide column hides, as Enriched does; the sort stays in the menu |

## Edge cases

- **Count of 100 or more**: shows `99+`. The accessible text keeps the real number.
- **Part badge and chip together**: both fit on the narrowest card (mark, "99+" and "Part 12" come to
  about 100px).
- **No thumbnail**: the chip sits over the placeholder frame exactly as over a poster.
- **Video in a Film with no provider link**: the unlinked mark, then the count. See the fourth card
  in the mockup.
- **Loading**: the chip arrives with the list item, so there's no skeleton of its own.

## Animation / motion

None.

## Accessibility notes

The glyphs are `aria-hidden`. The text below is the card link's `sr-only` tail and the cell's
`sr-only` content and `title`:

| State | Text |
|---|---|
| Linked, n > 0 | Linked, n decisions left (1 → "1 decision left") |
| Linked, 0 | Linked, no decisions left |
| Unlinked, 0 | Not linked |
| Unlinked, n > 0 | Not linked, n decisions left |
| Dismissed, 0 | No provider has this video |
| Dismissed, n > 0 | No provider has this video, n decisions left |

- The chip adds no focus stop.
- The To decide header announces its sort through `aria-sort="descending"` while active, as other
  sortable headers do.

## Cinémathèque QA checklist

1. [agent] As the owner on Media's grid, find a linked video with decisions left. Its chip shows the
   accent link mark and the count. Clicking the chip opens the video.
2. [agent] Decide that video's last differing field, then go Back. Its chip shows the link mark and a
   check.
3. [agent] An unlinked video with a Film value that differs from the file shows the muted unlinked
   mark and a count. An unlinked video with no differences shows the mark alone.
4. [agent] A video with every provider dismissed shows the dismissed mark.
5. [agent] A card with a part badge shows the chip first and the badge after it, with neither
   clipped on the narrowest grid.
6. [agent] Table view at `lg` and up shows To decide after Enriched. Clicking the header sorts most
   first, and clicking again changes nothing. Below `lg` the column hides.
7. [agent] Under Most to decide, a linked and an unlinked video with equal counts keep the default
   order.
8. [agent] `decisions:>0` shows the "Decisions left" chip with the key glyph.
9. [agent] Visitor, and the owner's visitor preview: no chip, no column, no sort and no
   `decisions:` chip.
10. [agent] Every chip's accessible text matches the table above (read the card link's name).
11. [human] Scanning a shelf of cards, link state and count read at a glance without opening
    anything.
