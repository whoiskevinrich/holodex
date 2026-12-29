# Design handoff: one pick decides and selects (HOLODEX-699)

**Spec**: [F36 field-source-of-truth.md](../specs/field-source-of-truth.md) P1-8.
**Builds on**: [decide-vs-write-handoff.md](decide-vs-write-handoff.md) (the three groups),
[writeback-cockpit-handoff.md](writeback-cockpit-handoff.md) (the choosers),
[writeback-preselect-empty-handoff.md](writeback-preselect-empty-handoff.md) (rows picked for the owner).
**Surface**: `web/src/lib/components/writeback/WritebackFormDialog.svelte`, with its row rules in
`web/src/lib/writebackCockpit.ts`.

![Panel A: the dialog as it opens. Director, decided earlier, says "Will write". Title and Studio sit under "To decide · 2" with no choice filled in, and each says "Not decided". The button reads "Write 1 field". Panel B: after one click on each, Title says "Will write" and Studio says "Keeps file value"; the footer reads "2 to the file, 1 kept as is" beside "Save and write". Panel C lists the five statuses](writeback-one-pick-mockup.svg)

## Overview

The dialog's icons said what Write would do to the file, but not whether the owner had decided. A
field nobody had decided opened with a filled choice, an `=` icon and "matches the file". Now a
filled choice means a decision, and each row says in words what Write will do.

## A. Row status

The status sits at the right end of the row's header line. It replaces the icon column on the left,
the "matches the file" line, and the source name in the header of a row that has choices (each choice
already names its source).

| Status | When | Icon | Colour |
|---|---|---|---|
| **Will write** | chosen, and the file doesn't have it | file with an arrow | `text-accent` |
| **Not decided** | nothing chosen | dashed circle | `text-ink` |
| **Keeps file value** | just chosen, and the file already has it | file with a check | `text-ink` |
| **On file** | decided earlier (or a Tags or cast row in step), and the file matches | file with a check | `text-muted` |
| **Holodex only** | chosen, and this container has no tag for the field | cylinder | `text-accent` when just chosen, `text-muted` when decided earlier |
| **Type a value** | Custom is open with nothing typed | dashed circle | `text-ink` |

- Text is `text-xs`. Icons are 14px, stroke only, and decorative (`aria-hidden`), because the words
  carry the meaning.
- A row with nothing to choose and nothing to write (a merge field, or one with no tag for this
  container) has no status. Its existing sentence says why.

## B. Choices

- **An undecided row opens with nothing filled in.** This holds for chips, stacked rows and image
  tiles. The dashed "pending" look is gone from this dialog.
- **One click fills the choice, sets the status and adds the row to the footer.** Nothing is saved
  until Write.
- **Rows picked for the owner** still open filled in, with `picked for you` beside the name.
- The video page's own source control is unchanged, including its pending look.

## C. Footer

| State | Summary (left) | Button |
|---|---|---|
| Only values decided earlier | none | `Write N fields` |
| New choices, at least one for the file | `2 to the file, 1 kept as is, 1 in Holodex only` (zero parts left out) | `Save and write` |
| New choices, none for the file | the same summary | `Save` |
| Nothing to do | none | `Write`, disabled |
| Busy | `Saving…` | `Saving…`, disabled |

Cancel, Escape and the backdrop discard every choice.

When no earlier decision waits to be written, the first group is one line, `Nothing to write - Up to date`.
It shows only while nothing will be written: a new choice below that says "Will write" hides it, and
undoing that choice brings it back.

## States

- **Write fails to start**: the error shows in the footer, and every choice is still there. Nothing
  was saved.
- **A choice that would duplicate another video**: the same, with the message naming that video.
- **Narrow widths**: the header line wraps, and the status stays at the right end.
- **Visitor**: no dialog, as today.

## Accessibility

- Each chooser is described by its row's status (`aria-describedby`), and by `picked for you` when shown.
- With nothing chosen, Tab lands on the row's first choice. Arrow keys still move and choose.
- Statuses never rely on colour or icon alone.
