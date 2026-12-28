# Design handoff: decide vs write (HOLODEX-675)

**Spec**: [F91 decisions-left.md](../specs/decisions-left.md) P0-3, P0-8, P0-9, RD11, RD12;
[F36 field-source-of-truth.md](../specs/field-source-of-truth.md) (Writeback, UI);
[F82 list-views.md](../specs/list-views.md) P0-5, RD7.
**Builds on**: [decisions-left-handoff.md](decisions-left-handoff.md) (the To decide mark and column),
[writeback-dialog-always-open-handoff.md](writeback-dialog-always-open-handoff.md) (every chooser
open, no disclosure).

![Mockup](decide-vs-write-mockup.svg)

## Overview

A video showed three different numbers. The Media list said **1 to decide**, the video page's button
said **Write 2 changes**, and the Write to file dialog listed every undecided field under one
"Not yet decided" caption. This design keeps the list's count, makes the dialog show those same
fields as their own group, and gives each question its own word:

- **decide**: a choice you haven't made yet
- **write**: a value you picked that the file doesn't have yet

*Change* is retired from this surface. *Decision* keeps its plain meaning: a choice (made or not).

## A. Write metadata to file dialog (`writeback/WritebackFormDialog.svelte`)

Row statuses and the footer are now in [writeback-one-pick-handoff.md](writeback-one-pick-handoff.md),
which replaced the gutter glyphs named below. Only the grouping and captions change here. Three groups, in this order,
each shown only when it has rows:

| Group | Caption | Holds | Gutter glyphs it can show |
|---|---|---|---|
| **To write** | `To write` | the rows that write on open today (a picked value the file lags, the Tags and cast set rows when out of step), then the rows [picked for the owner](writeback-preselect-empty-handoff.md) | `↧` |
| **To decide** | `To decide · N` | exactly the fields the video's list count includes (F91 Concepts). N is that count | `○` until picked, then `↧` (or the cylinder for a field with no file tag) |
| **Other values on offer** | `Other values on offer` | every other row: the poster, a field the file has no value for (unless it opens picked), a field that matches the file, merge rows with nothing to decide | `○`, `=`, `⊖`, cylinder |

- **Captions** use the existing caption treatment: `text-xs text-muted`. The second and third groups
  get the existing `mt-3 border-t border-rule pt-3` separator. The first has no rule.
- **The mechanism in To decide** is the row's own chooser (chip row, stacked rows or image tiles,
  whichever the row has today). Picking is the confirm; Write records it. No new control.
- **N is fixed when the dialog opens.** A row never leaves its group mid-edit, and the caption doesn't
  count down as you pick: a pick isn't a decision until Write. This matches the existing rule that
  rows sort on their open-time value.
- **Order inside a group** is today's tier order (mapped and differing, then no file tag, then matches
  the file, then nothing to decide).
- **Empty To write** keeps its line, reworded: `Nothing to write — the file has every value you
  picked.` (was "No decisions to write — nothing in this file lags a source you picked."). Mockup C.
- **A settled video** has no To decide group (mockup D). Its list row shows the link mark and a check.
- **Footer** is unchanged: `Write N fields to file`, `Save N decisions`, or both. *Decisions* there are
  picks saved in Holodex only, which is the plain meaning.

## B. Video page write button (`routes/media/[id]/+page.svelte`, Metadata header)

| State | Label | Treatment |
|---|---|---|
| N picked values missing from the file | `Write N to file` | solid `bg-accent` / `text-accent-ink`, the page's one primary action (unchanged) |
| none | `Write to file` | `btn-quiet` (unchanged) |

The download glyph and the `f` hotkey stay. Tooltip: `Write the values you picked to the file`.

## E. Media Table view: every column sorts both ways

Columns are unchanged (`listColumns.ts` `MEDIA_COLUMNS`); two get a full sort pair, and the Sort menu
gains three entries, owner-only like their columns:

| Column | Sort menu entries | Header click |
|---|---|---|
| Size | `Size — largest`, `Size — smallest` | first click largest; clicking again flips |
| To decide | `Most to decide` (exists), `Least to decide` | first click most; clicking again flips |

The header shows the active direction with the existing indicator. Least to decide lists settled
videos first; linked and unlinked both read 0 there, so the link mark in the cell tells them apart.

## States

- **Loading, error**: unchanged; the dialog opens on the media detail already loaded, and an enqueue
  error still shows in the footer.
- **Visitor, or owner previewing as a visitor**: no dialog, no write button, no Size or To decide
  column or sort (unchanged owner gate).
- **Narrow widths**: the dialog's groups stack as rows do today. Size and To decide keep their
  `keepBelow: 'lg'`, so their headers (and sorts) appear at `lg` and up; the Sort menu offers them at
  every width.
- **A video whose list count is stale** (a provider refresh landed moments ago): the dialog reads the
  fresh value, and the list catches up on its next read (F91 P0-2).

## Accessibility

- Each caption is a visible text label above its rows, as today. Rows keep their gutter `<title>`s.
- The To decide caption's count is in the text (`To decide · 1`), so a screen reader hears it.
- Sort headers announce column and direction through the existing `aria-sort`.

## Vocabulary

Recorded in [ui-vocabulary.md](../reference/ui-vocabulary.md): the owner's "changes vs decisions"
lands on **decide** vs **write**.
