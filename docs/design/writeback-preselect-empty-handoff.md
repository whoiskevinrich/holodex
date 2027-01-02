# Design handoff: fields the file is missing open already picked (HOLODEX-693)

**Spec**: [F36 field-source-of-truth.md](../specs/field-source-of-truth.md) P1-7 (which fields, and
when); [F91 decisions-left.md](../specs/decisions-left.md) P0-8 (the groups).
**Builds on**: [decide-vs-write-handoff.md](decide-vs-write-handoff.md) (the three groups),
[writeback-cockpit-handoff.md](writeback-cockpit-handoff.md) (choosers and gutter glyphs).
**Surface**: `web/src/lib/components/writeback/WritebackFormDialog.svelte`, with its row rules in
`web/src/lib/writebackCockpit.ts`.

![Panel A: the Write metadata to file dialog as it opens. Release date, Studio and Overview sit under "To write", each with provider-1's value picked and the words "picked for you" beside its name; the footer reads "Write 3 fields to file". Title, which differs from the file, waits under "To decide · 1". Panels B to F: clicking the empty file choice keeps the file as it is; two providers that disagree, a tag Holodex can't read back, and a filename guess are not picked; picking something else removes the label](writeback-preselect-empty-mockup.svg)

## Overview

When the file has no release date, overview or studio and a provider offers one, the dialog opens
with that value picked. Pressing Write is the only step left. Before this, each of those fields
needed its own click on a choice that was already highlighted.

## A. The row

> The gutter icon, the source name in the header and the footer wording are superseded by
> [writeback-one-pick-handoff.md](writeback-one-pick-handoff.md) (HOLODEX-699). The rest holds.

| Part | Picked for the owner | Compared with today |
|---|---|---|
| Group | **To write**, after the rows the owner decided earlier | was Other values on offer |
| Gutter | `↧` | was `○` |
| Header | names the picked source, then the words `picked for you` after the file tag, `text-[0.65rem] text-ink` | new |
| Chooser | the provider's choice filled in, as any picked choice | was dashed, reading "pending" |
| Footer | the row counts in `Write N fields to file` | wasn't counted |

Everything else about the row is unchanged, including the stacked chooser for Overview.

## B. Changing your mind

| The owner does | The row | On Write |
|---|---|---|
| Nothing | stays picked | saves the choice and writes the value |
| Clicks the empty file choice (`— ·file`) | cylinder, label gone | saves "keep the file's value" in Holodex and writes nothing |
| Picks another source, or types a Custom value | `↧`, label gone | saves and writes that value |
| Clicks the choice that is already picked | `↧`, label gone | same as doing nothing |
| Presses Cancel | dialog closes | nothing is saved or written |

The label goes on the first click in the row and doesn't come back while the dialog is open. The
row never changes group while the dialog is open.

To put one field off without deciding it, the owner cancels. There is no per-field skip.

## C. When a row isn't picked

It stays under Other values on offer with a dashed choice, exactly as today:

- two providers, or a provider and the Film, offer different values (panel C)
- only the Film offers a value
- the owner removed that value on the video's page
- Holodex can't read that tag back, so it can't tell that the file is empty (panel D)
- only the filename offers a value (panel E); beside a provider's value, the guess is just another
  choice and the provider's is picked
- this container has no tag for the field

Title and every other text field never open picked, and neither does a field where the file has a
value.

The Poster row follows the same pattern with its own condition (HOLODEX-730,
[F85 P0-7](../specs/writeback-poster-sources.md)): the `·automatic` tile opens picked, with the same
label and group, only when it is the one image in the row.

## States

- **Only picked-for-you rows**: To write shows them, and Write is enabled as soon as the dialog opens.
- **Busy, enqueue error**: unchanged. After an error the picks and labels are still there.
- **Video page button**: unchanged. It counts values the owner has picked, so it can read
  `Write to file` for a video whose dialog opens with rows picked.
- **To decide count**: unchanged. These fields never counted, in the list or the dialog.
- **Visitor**: no dialog, as today.
- **Narrow widths**: the label wraps with the header line, so the header needs `flex-wrap`.

## Accessibility

- `picked for you` is visible text in the row header. The chooser's group takes it as its
  description (`aria-describedby`), so a screen reader hears it on entering the choices.
- The picked choice reports `aria-checked="true"` and drops ", pending" from its name.
- Focus opens on the first row's checked choice, as today.
