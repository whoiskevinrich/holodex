# Spec: Title Case for a video title (F92)

Jira: [HOLODEX-647](https://whoiskevinrich.atlassian.net/browse/HOLODEX-647). Builds on the
docked-pencil title edit ([unified-name-edit.md](unified-name-edit.md), F56.2) and its in-place
multiline form (HOLODEX-512).

## Problem Statement

Many video titles come off the file in the wrong casing: `the long goodbye at midnight` or
`THE LONG GOODBYE AT MIDNIGHT`. The owner fixes these often, and each fix means opening the title's
pencil and retyping the whole title just to change its letters' case. That's slow and invites typos
in a field that also feeds the composite-key collision check, writeback and file names.

## Goals

1. Fixing a title's casing takes two clicks and no typing.
2. The owner sees the converted title before anything saves.
3. A title in the wrong casing is pointed out on the video's page, so the owner doesn't have to
   spot it.

## Non-Goals

- **Bulk conversion.** One video at a time. A library pass over many titles is deferred
  (see P2).
- **Other names.** Person, Studio, Tag and Film names are out of scope. Tags are always
  lowercase by rule, so they never get this.
- **Automatic conversion.** Nothing changes a title's casing on scan, enrichment or writeback.
  Every conversion is an owner action.
- **A dictionary of words to keep, or language-specific casing rules.** An acronym typed in
  lowercase (`nyc`) becomes `Nyc`, and the owner fixes it by hand in the form.
- **A new way to save.** The save is the same title save as a typed edit.

## Resolved Decisions

| # | Decision | Rejected |
|---|---|---|
| RD1 | **Both a suggestion and a button** (owner's pick, option C, 2026-12-03). An owner-only suggestion under a title in the wrong casing opens the edit form with the converted text. The edit form also has a **Title Case** button for any title. | A, the button alone (the owner still has to spot the title). B, a suggestion that saves in one click (no chance to fix a word before it saves). |
| RD2 | **Short words stay lowercase** unless they're the first or last word, or follow a colon or a dash. Gives `The Long Goodbye at Midnight`. | Capitalizing every word (`At`), which reads as a generated title. |
| RD3 | **A word that already mixes upper and lower case is left alone** when the title as a whole mixes cases. So `the iPhone story` becomes `The iPhone Story`, and `a NYC night` becomes `A NYC Night`. When the whole title is one case (all lowercase or ALL CAPS), every word is converted, because nothing in it tells which capitals were intended. | Converting every word every time, which wrecks names and acronyms the owner already fixed by hand. |
| RD4 | **The suggestion stops showing once the owner has saved the title by hand.** It shows only when no manual title decision stands. Saving `HELLO` on purpose is an answer, and the suggestion doesn't come back. This needs no new stored state. | A per-video "dismiss" that's stored (a schema change for a hint), or a suggestion that never goes away. |
| RD5 | **Nothing saves without Save.** The suggestion and the button change only the text in the field. Save goes through the existing title save, which runs the collision check and records a manual title decision. Writeback and file rename then treat it like any title edit. | A separate "fix casing" action that saves on its own. |
| RD6 | **One video at a time** (owner's pick). | Bulk in this feature. |

## User Stories

- As the owner, when I open a video whose title is `THE LONG GOODBYE AT MIDNIGHT`, I see
  "Use *The Long Goodbye at Midnight*?" under it. I click it, check the text in the form, and
  press Save.
- As the owner, when a title is mostly right but one word is lowercase, I open the pencil, press
  **Title Case**, and only the lowercase words change.
- As the owner, when a title is meant to be all caps, I save it once by hand and stop seeing the
  suggestion.
- As a visitor, I see the title as it's saved and no casing hint.

## Requirements

### Must-Have (P0)

**P0-1 The conversion.** A title converts to its Title Case form like this:

- It splits words on whitespace. Hyphenated parts are each converted (`self-made` → `Self-Made`).
- It capitalizes a word's first letter and lowercases the rest (`don't` → `Don't`, not
  `Don'T`). Leading punctuation is skipped: `(untitled)` → `(Untitled)`.
- These short words stay lowercase except as the first or last word, or right after `:`, `-`,
  `–` or `—`: a, an, the, and, but, or, nor, for, so, yet, as, at, by, in, of, off, on, per, to,
  up, via, vs.
- RD3 decides which words it may touch. In a title that mixes cases, a word that already has a
  capital letter is kept as it is.
- A word starting with a digit is kept as it is (`2nd`, `1080p`).
- It keeps spacing and punctuation exactly, and casing works on Unicode letters (`ÉTÉ` → `Été`).
- It's idempotent: converting a converted title changes nothing.

**P0-2 The suggestion.** The owner sees a one-line suggestion under the video title when all of
these hold:

- the title has at least one letter, and all its letters are lowercase or all are uppercase;
- the converted title differs from the title;
- no manual title decision stands (RD4).

The line names the converted title. Clicking it opens the title's edit form with the converted
text in the field, and doesn't save. Visitors never see it.

**P0-3 The button.** The title's edit form has a **Title Case** button beside Save and Cancel. It
replaces the field's text with its conversion. Pressing it again before any other edit puts back
the text from before the conversion (the undo in the approved mockup). It's on every title, not
only titles in the wrong casing.

**P0-4 The save is unchanged.** Save, Cancel, Esc, the collision verdict and
"Save anyway, keep both" behave exactly as they do for a typed title.

### Nice-to-Have (P1)

- None.

### Future (P2)

- **A library pass** ([HOLODEX-648](https://whoiskevinrich.atlassian.net/browse/HOLODEX-648)). A list of the videos whose titles are all lowercase or ALL CAPS, for
  reviewing and fixing in one place. That needs a multi-select surface the app doesn't have for
  titles.
- **Film titles** on the film page, through the same conversion.

## Success Metrics

- Fixing a title's casing takes two clicks (the suggestion, then Save) and no typing.
- No casing fix ever changes anything but letter case: the unit tests compare the input and
  output with case folded.

## Open Questions

- None. The trigger for hiding the suggestion (RD4) is the one rule picked without asking the
  owner. Reopen it if a stored per-video dismiss turns out to be wanted.

## Timeline Considerations

Small: the conversion, one button and one suggestion line on the video's page. The design gate (a handoff with a committed SVG mockup) comes before the build.
