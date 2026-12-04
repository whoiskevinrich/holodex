# Design Handoff: Title Case for a video title (HOLODEX-647)

**Spec**: [video-title-case.md](../specs/video-title-case.md) (F92). The spec owns the rules: which
titles get the suggestion, the conversion and when the suggestion hides. This doc covers what the
owner sees and touches.
**Surfaces**: `entity/NameEditControl.svelte` (an opt-in Title Case button in the edit form) and
`routes/media/[id]/+page.svelte` (the suggestion line under the title row). No new component.
**Theming**: tokens only, QA'd in Cinémathèque ([theming.md](theming.md)).
**Mockup**: ![Video title Title Case: the suggestion at rest, the form after it, the button on a mixed title, and a phone](video-title-case-mockup.svg)
**Jira**: [HOLODEX-647](https://whoiskevinrich.atlassian.net/browse/HOLODEX-647)

---

## Decision (C, approved 2026-12-03)

There are two entry points, and both feed the same edit form:

1. **The suggestion line.** It shows at rest for the owner, under a title that's all one case. It
   names the converted title. Clicking it opens the title's edit form with the converted text in the
   field.
2. **The Title Case button.** It sits in the title's edit form for any title and converts the field's
   text in place.

Neither saves. Save does, through the unchanged title save, collision verdict included.

Rejected: **A**, the button alone (the owner still has to notice the title), and **B**, a
suggestion that saves in one click (no chance to fix `Nyc` before it lands).

## Layout

- **Suggestion line**: inside the title's own wrapper in the title + edition row, directly under
  `NameEditControl`. That keeps it right under the title on a phone, where the row wraps and
  "+ Set edition" and "Mark watched" would otherwise come between them (panel 4). While it shows, the
  row aligns `items-baseline` instead of `items-center`, so the pills stay level with the title
  rather than centring on the two-line title block (panel 1). It isn't placed in
  `NameEditControl`'s `trailing` slot, because that row never wraps (see the entity folder's
  CLAUDE.md), and the suggestion has to wrap on a phone.
- **Title Case button**: in the edit form, after Cancel, on the same wrapping line as Save and
  Cancel (`flex flex-wrap items-center gap-2`). The error and hint lines stay beneath, as now.

## Components

| Component | Change | Notes |
|---|---|---|
| `NameEditControl` | A new opt-in prop, e.g. `titleCase`. When it's set, the edit form renders the Title Case button. `open()` takes an optional starting value, so the page can open the form already holding the converted text. | Default off, so Person, Studio and Tag headings and the Film year are unchanged. Only the video title mount sets it. |
| Media page | Renders the suggestion line when the spec's P0-2 conditions hold and the form isn't open. Its click calls the control's `open(converted)` through the existing `bind:this` pattern (as `DisplayNameLine` does). | Owner branch only. |
| Conversion | One pure function in `web/src/lib/`, shared by the line and the button. | Unit tests mirror the spec's P0-1 examples. |

## Tokens

- **Suggestion line**: a `<button type="button" class="btn-quiet text-sm text-muted">`. The text
  reads `Aa  Use “<converted>”`, and the converted title is `text-ink`. Hover and focus take the
  accent like any `btn-quiet`. The label wraps (`wrap-anywhere`) rather than truncating, so the
  whole title can be checked.
- **Button**: `btn-quiet px-3 py-1.5 text-sm`, labelled `Title Case`. It isn't accent: Save stays
  the form's one affirmative action.
- No new tokens and no hardcoded values.

## States and interactions

| Element | State | Behavior |
|---|---|---|
| Suggestion line | Visitor | Not rendered. |
| Suggestion line | Owner, title not all one case, or a manual title decision stands | Not rendered (spec P0-2). |
| Suggestion line | Edit form open | Hidden. It returns after Cancel if the conditions still hold. After a Save the title has a manual decision, so it doesn't return. |
| Suggestion line | Click / Enter / Space | Opens the form holding the converted text, focuses the field and selects all (same as a pencil open). The button inside shows **Undo Title Case**. |
| Title Case button | Pressed | Replaces the field's text with its conversion. If that changed anything, the label becomes **Undo Title Case**. If nothing changed, the label stays and nothing happens. Focus stays on the button. |
| Undo Title Case | Pressed | Puts back the text from just before the conversion (for a form opened from the suggestion, that's the saved title), and the label goes back to **Title Case**. |
| Undo Title Case | Owner edits the field | The undo is dropped and the label goes back to **Title Case**. The undo isn't kept across edits. |
| Form | Busy (saving) | The button is withdrawn like Cancel (`disabled={busy}`). |
| Form | Collision verdict showing | Unchanged. The verdict card works off the text that was submitted. |
| Save / Cancel / Esc / Enter | — | Unchanged ([title-edit-in-place-handoff.md](title-edit-in-place-handoff.md)). |

"Undo Title Case" puts a visible label on the mockup's "click it again to undo", so the second
press says what it does.

## Responsive

| Width | Changes |
|---|---|
| ≥ 640px | As drawn in panels 1–3. |
| 375px | The title wraps as today. The suggestion line wraps under it, and Save, Cancel and Title Case wrap as one row (panel 4). Nothing truncates. |

## Edge cases

- **A long title**: the suggestion wraps over as many lines as it needs, the same as the title.
- **A title with no letters** (`1999`): no suggestion. The button changes nothing.
- **Non-Latin letters**: converted by Unicode case. A script without case (`東京`) never triggers
  the suggestion, because it has no lowercase or uppercase letters.
- **A title the conversion can't improve** (already Title Case): no suggestion. The button changes
  nothing.

## Motion

None. The line and the label swap instantly, matching the rest of the edit control.

## Accessibility

- The suggestion is a real `<button>`. Its accessible name is its visible text
  (`Use “The Long Goodbye at Midnight”`), and the `Aa` glyph is `aria-hidden`.
- Focus order at rest: title pencil → suggestion line → edition pill / slot controls. In the form:
  field → Save → Cancel → Title Case.
- The button's label swap is announced through a polite live region on the button
  (`aria-live="polite"`), so a screen-reader user hears "Undo Title Case" after a conversion.
- Converting doesn't move focus, so a keyboard user can press again to undo.

## QA (Cinémathèque)

1. `[agent]` As the owner on a video titled `THE LONG GOODBYE AT MIDNIGHT`, the suggestion reads `Use “The Long Goodbye at Midnight”`. Clicking it opens the form with that text and makes no network request.
2. `[agent]` Save from there records the title, the suggestion doesn't come back, and a reload agrees.
3. `[agent]` Cancel from there leaves the title unchanged and the suggestion returns.
4. `[agent]` As a visitor on the same video, there's no suggestion line.
5. `[agent]` On `the iPhone story at dusk: a NYC night`, there's no suggestion. Title Case in the form gives `The iPhone Story at Dusk: A NYC Night`. Undo Title Case restores the original, and typing a character drops the undo.
6. `[agent]` Person, Studio and Tag headings and the Film year show no Title Case button.
7. `[agent]` At 375px the suggestion and the form's buttons wrap with no page-level horizontal scroll.
8. `[agent]` Keyboard: Tab reaches the suggestion after the pencil, and Enter on it opens the form with the field focused.
9. `[human]` The suggestion reads as a quiet hint, not as an alert or a second heading.
