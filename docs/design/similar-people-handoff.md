# Design handoff: Similar people

**Status:** Awaiting owner approval
**Jira:** [HOLODEX-696](https://whoiskevinrich.atlassian.net/browse/HOLODEX-696)
**Owner:** Project owner
**Date:** 2026-12-26
**Branch:** `HOLODEX-696-similar-people`
**Spec:** [similar-people.md](../specs/similar-people.md)
**Related:** [person-tags-handoff.md](person-tags-handoff.md) (the same People section on a tag's page)

![Mockup: the row above the videos or last under Films, the owner's row, more than 24 people, the owner's empty state, a visitor's row, and the add dialog](similar-people-mockup.svg)

## Overview

A person's page gains a "Similar to <name>" section: small posters of the people linked to them, each
opening that person's page. The owner adds and removes people in place.

## Decisions

| # | Decision | Alternatives rejected |
|---|---|---|
| D1 | **Open: where the section goes.** Drawn both ways: 1a above the videos, 1b last, under Films (the spec's RD3) | To be recorded with the owner's choice |
| D2 | The **80px poster tiles** used for people on video, film and tag pages, wrapping onto new lines | A sideways-scrolling shelf sized like Films: people would be drawn at a size used nowhere else, and most would be out of view |
| D3 | The first **24** show, then **Show all N**, as on a tag's page | Show all: a long list would push everything below it down |

For D1: the person page lists every video in one long list, so anything under it is reached only by
scrolling past them all. The owner put people above the videos on a tag's page for this reason
([person-tags-handoff.md](person-tags-handoff.md), D3).

## Components

| Component | Change |
|---|---|
| `entity/PeopleGrid.svelte` | Draws the section. Today its remove and add controls need a video's role-based attach and detach, so it gains a way for the caller to supply its own add control. Its other callers look and behave as today |
| `entity/SimilarPeoplePicker.svelte` (**new**) | The add dialog, on `PickerShell`, with `AttachedChip` for people already linked. `PersonPicker` doesn't fit: it asks for a role and can create a person |
| `people/[id]/+page.svelte` | Mounts the section at the place D1 settles |

`PosterTile` already gives each person the hover card, the two-line name and the × button.

## States and interactions

### The section

| State | What shows |
|---|---|
| Owner, people linked | The tiles, then a dashed **Add person** tile. A tile's × shows on hover or focus, and always on a touch screen |
| Owner, nobody linked | **+ Add similar person** alone, with no heading |
| Owner, only hidden people linked | As nobody linked. The add dialog doesn't list them either |
| Visitor, people linked | The tiles only |
| Visitor, nobody linked | Nothing |
| More than 24 | The first 24, then **Show all N**. It has no "show less" |
| Removing | The tile's × becomes … until it's done, then the tile goes. There is no confirmation: adding the person back undoes it |
| Remove failed | The tile stays, and the reason shows under the tiles in `text-warn` |
| Moving to another person | The dialog closes, and the list goes back to 24 |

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
**+ Add similar person** and **Show all N**, `border-dashed border-rule` for the add tile, `bg-surface-2` and
`border-accent` for the active result. No new tokens.

## Responsive behaviour

The tiles keep their size and wrap, so a phone shows about four in a row. The dialog behaves as the other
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
- After **Show all N**, focus moves to the first newly shown person.
