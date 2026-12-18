# Design Handoff: Search by ID, and search on Enter, in the Enrich picker (HOLODEX-666)

**Spec**: [enrich-picker-id-search.md](../specs/enrich-picker-id-search.md) (F96) — what counts as an
ID, and when Enter searches. This doc covers only what the owner sees.

![The video Enrich picker in three states](enrich-picker-id-search-mockup.svg)

## Overview

No new control. `EnrichPicker` keeps its one search box. It changes in two ways:

1. **Typing no longer searches.** Enter does. The status line tells the owner so.
2. **Every picker's box also takes an ID or a provider page link** (video, then person, studio and
   film in HOLODEX-667). Its placeholder says so, and the existing "Searched" caption reads the
   looked-up ID back.

The mockup draws the video picker. A person, studio or film picker is the same control with that
kind's candidate slot, so it needs no drawing of its own.

Approved by the owner on 2026-12-16 as options B and C. The options were drawn side by side in
the session: A was a separate ID control, B the ID-aware box, and C search on Enter.

## Components and props

- `EnrichPicker.svelte` (`web/src/lib/components/enrichment/`): no new props. The placeholder reads
  "Search {provider} by name or ID…" in every mount: the media, person, studio and film pages, and
  the enrichment review queue's rows.
- Everything else is reused as it is: the status line, the "Searched" caption (`searchedCaption`),
  the candidate rows, and the dismissed notice with "Search {provider} again".

## States

| State | Status line (`text-xs text-muted`, aria-live) | Enter in the box |
|---|---|---|
| **Open** (nothing searched yet; the box holds the opening text, selected) | **"Press Enter to search {provider}."** | **searches** |
| Search running | "Searching {provider}…" | — |
| Results shown for the box's text | "{n} match(es) — … press Enter to apply" | applies the highlighted match |
| **Box edited, not searched** (mockup 1) | **"Press Enter to search {provider}."** | **searches** |
| Under two characters, not all digits | "Type at least two characters to search." | nothing |
| ID looked up (mockup 2) | "1 match — click or press Enter to apply"; caption "Searched provider-1:603" | applies |
| ID with no record (mockup 3) | "No matches for "…"."; caption names the ID | — |
| Error | the provider error line, `text-warn` | searches again |
| Dismissed | unchanged notice and button | the button, as before |

**The edited state keeps the previous list.** Rows stay clickable and ↓ still moves into them, so an
owner who sees the right row while still typing doesn't need to search again. The "Searched" caption
clears on the first keystroke, as it does today, so nothing claims the list matches the new text.

## Interaction

- Enter's meaning depends on one thing only: whether the box's trimmed text is the text the current
  results were found for. While a search is running, Enter does nothing.
- Opening the picker searches nothing (HOLODEX-672), on a detail page or a review-queue row. It
  opens in the **Open** state above, with an empty list, and no match ever applies itself: a lone
  strong match is still labelled "Strong match" and waits for a click or Enter.

## Search button (HOLODEX-673)

![Search button states](enrich-picker-search-button-mockup.svg)

A **Search** button sits right of the box on the same row, the box taking the rest of the width. It
is `btn-accent`, at the box's own size (`px-3 py-1.5 text-sm`), so both are one height. Its
accessible name is "Search {provider}"; the visible label stays "Search" so a long provider name
never squeezes the box.

- **Enabled** exactly when Enter would search: the **Open**, **Box edited, not searched** and
  **Error** states, and **Dismissed** (where it is "Search {provider} again", as Enter is).
- **Disabled** (the `btn-accent` withdrawn look, label at full contrast) while a search runs, under
  two characters, and while results show for the box's text. Enter applies there; the button never
  does.
- A click puts focus back in the box, so ↓ and Enter carry on from there.
- The "Search {provider} again" button under the dismissed notice stays as it is.

## Tokens

No new tokens or classes. It uses the existing status-line, caption and row treatments, and
`btn-accent` for the Search button.

## Accessibility

The new prompt rides the existing `aria-live="polite"` status line, so a screen reader hears "Press
Enter to search {provider}" once the owner edits the box. The placeholder isn't the only cue: the
status line repeats it.
