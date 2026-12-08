# Design handoff — Edit and remove a video's part and edition

**Status:** Option A chosen by the owner 2026-12-07 (header pill edit + `×`, plus a Remove chip in the
writeback dialog). The dialog chip was revised 2026-12-08 after a design critique: it was
"None", placed before Custom; it is now "× Remove", last in the row.
**Story:** [HOLODEX-659](https://whoiskevinrich.atlassian.net/browse/HOLODEX-659)
**Spec:** [media-parts.md](../specs/media-parts.md) RD8a ·
[entity-identity-card.md](../specs/entity-identity-card.md) RD6
**Builds on:** [media-parts-handoff.md](media-parts-handoff.md) (the part pill and "+ Set part") ·
[studio-detach-handoff.md](studio-detach-handoff.md) (the `×` that clears a field) ·
[writeback-cockpit-handoff.md](writeback-cockpit-handoff.md) (the dialog's chip rows)
**Theming:** [theming.md](theming.md) — tokens only, QA Cinémathèque.

![Edit and remove part and edition](part-edition-edit-remove-mockup.svg)

## Overview

Once a video has a part or an edition, the owner had no control near it. The header pill was
display-only, and the Metadata row's chips have no "no value" choice. This change makes the
**owner's** pill the control. Clicking its label edits the value in place, and its `×` removes
the value. The writeback dialog gets a **× Remove** chip on the same two rows, so a removal can also
start there. The visitor's pill doesn't change.

The option the owner passed over: a no-value chip in the Metadata row only, which kept the header
display-only and needed the fold opened first.

## 1. Media header — `routes/media/[id]/+page.svelte`

The pill slot already swaps between the pill and the `slotEditor` snippet ("+ Set …" → input).
This change extends that slot. It doesn't add a component.

### 1a. At rest (owner)

The pill keeps its chrome: `rounded-full border border-rule bg-surface px-2 py-0.5 text-xs
text-muted`. Inside it are two buttons:

| Part | Element | Classes / behaviour |
|---|---|---|
| Label | `<button>` "Director's cut" / `partBadgeLabel(part)` | `hover:text-ink`, `focus-visible:ring-1 ring-accent`; `aria-label="Edit edition: {value}"` / `"Edit part: {value}"`; click → 1b |
| Remove | `<button>` `×` | `hover:text-warn`, same focus ring; `aria-label="Remove edition"` / `"Remove part"`; click → 1c |

The visitor's pill stays the plain `<span>`, with no buttons, no `×` and no hover.

### 1b. Editing

`slotEditor`'s input, the same width (`w-40` edition, `w-28` part) and classes, with the current
value already typed in. A part edit prefills the bare number, not "Part 2".

- **Enter** with a value saves a manual decision through the same call "+ Set" uses. The pill
  then shows the new value.
- **Enter** on an emptied input removes the value, the same as `×`.
- **Esc** or blur cancels, and the pill returns unchanged.
- Enter with the value unchanged closes the input and saves nothing.
- On an error the input stays open, with the message after it in `text-xs text-warn`. That's
  the existing `slotError`.

### 1c. Removing

`×` sends the clear at once. There's no confirm step, because re-picking the file value undoes
it. While the clear runs, the pill is inert and the `×` reads `…`. On an error the pill stays,
with the message after it in `text-xs text-warn`.

### 1d. Removed

The slot drops back to the "+ Set edition" / "+ Set part" text CTA, and keyboard focus moves to
it, never to `body`. The field now differs from the file, so the page's Write to file button
lights up the way it does for any decision.

## 2. Writeback dialog — `writeback/WritebackFormDialog.svelte` + `curation/SourceChipRow.svelte`

The Edition and Part rows get a **× Remove** chip, always **last** in the row: after every value
chip, `+ Custom` or a saved `·manual` value included, and set off from them by a hairline divider
(`h-4 w-px bg-rule`). It's a radio in the chip chrome like its siblings, labelled `× Remove` with no
`·source` suffix, muted at rest and accent when staged. It stages like any chip, and Write is the
confirm.

Why a verb and why last: "None" read as a value the dialog would write, and placed before Custom
it split the candidates once a manual value was saved. `Remove` and `×` are the header pill's
words for the same action (1a), so one action reads the same on both surfaces.

| Row state | Remove behaviour |
|---|---|
| File has a value, Remove staged | Row reads `↧` and Write sends a tag delete. The trailing note says "removes the {Edition} tag from the file". |
| File has no value | Remove matches the file (`=`), so there's nothing to write. |
| Already removed on the page (standing clear) | The row opens on Remove, not on a blank Custom. It leads the dialog and writes on open, as any standing decision the file lags. |
| Owner re-picks the file chip | Undo: the decision is re-pointed at the file, as today. |

The Remove chip appears on these rows and the Collection row (2a) only. Studio keeps its own
remove idiom, the picker's Linked now `×` ([studio-clear.md](../specs/studio-clear.md) R4), and no
other field can be cleared.

### 2a. The Collection row (HOLODEX-660)

Collection is written to the file now ([films-entity.md](../specs/films-entity.md) P0-7), so its
row is an ordinary `↧`/`=` row with a `→ Album` target, no longer a saved-in-Holodex-only row. It
gets the same `× Remove` chip, last after the divider, with the same states as the table above and
the note "Removes the Collection tag from the file." Words in the note follow the field's label.

| Collection comes from | Remove |
|---|---|
| The file, or a manual value | Offered |
| The video's film (its sole film decides by default, or the owner picked the film chip) | **Not offered.** The row ends at `+ Custom` with no divider. The film decides; detaching the film on the page is how to remove it. |
| Already removed (standing clear), film attached or not | Offered, and the row opens on it |

## 3. Accessibility

- Both pill buttons are in tab order, label first and then `×`. Their accessible names say the
  field and the action.
- The Remove chip joins the row's roving radiogroup, and the arrow keys reach it like any chip.
  Its accessible name is "Remove {field}", the same as the header pill's `×`. The divider is
  `aria-hidden`.
- After a removal from the header, focus lands on the "+ Set …" CTA (1d).

## 4. QA (Cinémathèque)

1. `[agent]` Owner, edition set: click the label, change it, press Enter. The pill shows the new
   value.
2. `[agent]` Owner: `×` on the edition. The pill is gone, "+ Set edition" has focus, and Write
   to file is lit.
3. `[agent]` Owner: open Write to file after (2). The Edition row opens on Remove. Write, then
   re-scan: no Edition tag remains.
4. `[agent]` Repeat (1)–(3) for part.
5. `[agent]` Dialog: on a part that matches the file, pick Remove. The row turns `↧`, and Write
   deletes the tag.
6. `[agent]` Visitor: the pills render as plain text, with no `×` and no buttons.
7. `[agent]` Dialog: on a part with a saved manual value, Remove is still the last chip, after
   the `·manual` chip and the divider.
8. `[human]` The hover and focus states read on the Cinémathèque surface.
