# Design handoff: Similar people

**Status:** Approved (owner, 2026-12-26)
**Jira:** [HOLODEX-696](https://whoiskevinrich.atlassian.net/browse/HOLODEX-696)
**Owner:** Project owner
**Date:** 2026-12-26
**Branch:** `HOLODEX-696-similar-people`
**Spec:** [similar-people.md](../specs/similar-people.md)
**Related:** [person-tags-handoff.md](person-tags-handoff.md) (the same People section on a tag's page)

![Mockup: the row above the videos, the owner's row, more than one row closed and open, the owner's empty state, a visitor's row, and the add dialog](similar-people-mockup.svg)

## Overview

A person's page gains a "Similar to <name>" section: small posters of the people linked to them, each
opening that person's page. The owner adds and removes people in place.

## Decisions

| # | Decision | Alternatives rejected |
|---|---|---|
| D1 | The section sits **above the videos**, after the person's details (owner, 2026-12-26). It matches a tag's page ([person-tags-handoff.md](person-tags-handoff.md), D3) | Last, under Films: the page lists every video in one long list, so the section would be reached only by scrolling past them all |
| D2 | The **80px poster tiles** used for people on video, film and tag pages, wrapping onto new lines | A sideways-scrolling shelf sized like Films: people would be drawn at a size used nowhere else, and most would be out of view |
| D3 | **One row shows. When there are more people than fit, a chevron under the row opens the rest and closes them again** (owner, 2026-12-26). It is the chevron long text already has (`ExpandableText`) | The first 24, then **Show all N**, as on a tag's page: up to 24 posters would push the videos down, and it can't be closed again |

## Components

| Component | Change |
|---|---|
| `entity/PeopleGrid.svelte` | Draws the section. Today its remove and add controls need a video's role-based attach and detach, so it gains a way for the caller to supply its own add control, and a one-row mode with the chevron. Its other callers look and behave as today |
| `entity/SimilarPeoplePicker.svelte` (**new**) | The add dialog, on `PickerShell`, with `AttachedChip` for people already linked. `PersonPicker` doesn't fit: it asks for a role and can create a person |
| `people/[id]/+page.svelte` | Mounts the section between the person's details and the videos |

`PosterTile` already gives each person the hover card, the two-line name and the × button.

## States and interactions

### The section

| State | What shows |
|---|---|
| Owner, people linked | The tiles, then a dashed **Add person** tile, which stays in the first row when the list is closed. A tile's × shows on hover or focus, and always on a touch screen |
| Owner, nobody linked | **+ Add similar person** alone, with no heading |
| Owner, only hidden people linked | As nobody linked. The add dialog doesn't list them either |
| Visitor, people linked | The tiles only |
| Visitor, nobody linked | Nothing |
| Everyone fits in one row | No chevron |
| More than one row, closed | As many people as fit in one row, then the chevron pointing down. This is how the page opens |
| More than one row, open | Everyone, on as many rows as it takes, then the chevron pointing up |
| Adding someone while closed | The list stays closed. If their name falls past the first row, their chip in the dialog shows they were added |
| Removing | The tile's × becomes … until it's done, then the tile goes. There is no confirmation: adding the person back undoes it |
| Remove failed | The tile stays, and the reason shows under the tiles in `text-warn` |
| Moving to another person | The dialog closes, and the list closes |

The section loads with the rest of the page, so it has no loading state of its own.

### The add dialog

| State | What shows |
|---|---|
| Open | "Similar to <name>", a chip for each person linked, and the search box, focused |
| Fewer than two letters | "Type at least two characters to search." |
| Searching | "Searching…" |
| Results | "3 matches", then each person's name and video count. This page's own person is left out |
| Someone already linked | Their name in `text-muted` with "Linked" in place of the count. Choosing them does nothing |
| Choosing someone | They join the chips and the section behind. The dialog and the search stay as they are, so another can be added |
| Chip's × | Removes that person, as the tile's × does |
| No results | No matches for "har". There is no offer to create a person |
| Add or remove failed | The reason in `text-warn` under the results. Nothing else changes |

## Design tokens used

Existing classes only: `text-xs uppercase tracking-wide text-muted` for the heading, `btn-quiet` for
**+ Add similar person** and the chevron (`h-7 w-7`, as in `ExpandableText`), `border-dashed border-rule` for the add tile, `bg-surface-2` and
`border-accent` for the active result. No new tokens.

## Responsive behaviour

The tiles keep their size and wrap, so a phone shows about four in a row. How many fit is worked out again when
the width changes, and the chevron comes and goes with it. The dialog behaves as the other
pickers do.

## Edge cases

- **No poster:** the tile shows the usual placeholder with the person's initials.
- **A long name in a tile** takes two lines, then is cut off. The full name is in the tooltip and hover card.
- **A long name in the heading** wraps.
- **Two people with the same name** are told apart by video count in the search, and by poster in the row.

## Accessibility

- The dialog keeps the other pickers' keyboard use: arrow keys move through results, Enter adds, Escape
  closes, and focus returns to the control that opened it.
- A result that is already linked has `aria-disabled`.
- Each × is labelled "Remove <name>".
- After a tile is removed, focus moves to the next tile's ×, or to the add control after the last.
- The chevron has `aria-expanded` and is labelled "Show all similar people" or "Show fewer similar people".
  Focus stays on it when it is used.
- People hidden while the list is closed can't be reached with Tab.
