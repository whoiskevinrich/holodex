# Design handoff: Click a value to see who shares it

**Status:** Approved by the owner on 2026-12-30, with the recommended option for all three choices below
**Jira:** [HOLODEX-710](https://whoiskevinrich.atlassian.net/browse/HOLODEX-710)
**Spec:** [clickable-attribute-values.md](../specs/clickable-attribute-values.md) (F101). It owns every rule; this doc
owns what people see
**Builds on:** [person-details-fold-handoff.md](person-details-fold-handoff.md),
[provider-value-tags-handoff.md](provider-value-tags-handoff.md) (the Map to tag pill),
[list-toolbar-handoff.md](list-toolbar-handoff.md), [query-language-handoff.md](query-language-handoff.md) (the People
page's tag query)

![Mockup: a person's Details for a visitor and the owner; a value at rest, hovered and focused; source choices open; chips with the owner's controls; phone width; then the People list with the filter chip for a visitor and the owner, nobody matching, a refused link, and a phone](clickable-attribute-values-mockup.svg)

"Short text attribute" and "Chips attribute" stand for whatever a provider sends. They aren't real field names.

## Overview

Values in a person's Details become links. A click opens the People list with one chip, such as "Nationality:
British". Nothing is added to the page: no button, icon or count.

## The three choices

![Three choices side by side: a solid or dotted underline, Details open or folded after Back, and a visitor's typed tag query filtering People or searching videos](clickable-attribute-values-options.svg)

| # | Choice | Chosen (owner, 2026-12-30) | Rejected |
|---|---|---|---|
| 1 | The underline | **A solid line** in the muted colour. It reads as a link that leaves the page | Dotted. Quieter, but dotted already marks text that opens something in place |
| 2 | What Back shows | **Details open, at the value.** The next value is one click away | Details folded, as on a fresh visit. No exception to the fold, but each value tried costs a click and finding the place again |
| 3 | A visitor types a tag query on People | **It filters the list**, as for the owner. Links, chips and typing agree | It searches videos, as today. A visitor could then open such a list only from a link, and it would have no **Edit as text** |

The rest of this doc describes the chosen options. The picture shows them as they were offered.

## Decisions

| # | Decision | Alternatives rejected |
|---|---|---|
| D1 | The value itself is the link, underlined (owner, 2026-12-30) | An icon after each value; a menu on the value |
| D2 | Each value is its own link, and the comma between two has no underline | One link for the row. "British, Irish" is two questions |
| D3 | In a read-only chip the whole chip is the link. In a chip with the owner's controls only the text is, so ✕ and the pencil stay separate | The whole chip in both: a near miss on ✕ would leave the page |
| D4 | The filter uses the ordinary filter chip, without the owner key | A scope chip: that is for one entity, and this is a value |
| D5 | Back and reload open Details at the clicked value (choice 2) | See choice 2 |

## Components

| Component | Change |
|---|---|
| `curation/ValueLinks.svelte` | **New.** A row's values separated by commas, each a link when it has an address and plain text when it doesn't. The one rendering for the owner and visitors |
| `curation/SourceBadge.svelte` | An optional snippet for the value at rest, which the person page fills with `ValueLinks`. Other pages pass none and look the same |
| `curation/ChipValueList.svelte` | An optional address per value. The chip becomes the link |
| `curation/CurationFieldRow.svelte`, `curation/CurationChip.svelte` | The same option, passed down. The chip's text becomes the link, as it already does for a person |
| `curation/AutoFieldRows.svelte` | Text values through `ValueLinks`, chips through `ChipValueList` |
| `people/[id]/+page.svelte` | Builds the addresses, and remembers that Details was open and where |
| `people/+page.svelte`, `entityFilters.svelte.ts`, `listState.ts` | The new filter and its chip, for the owner and visitors. The notice in panel 12 |
| `routes/+layout.svelte` | The search box's tag query on People for visitors too (choice 3) |

Media, studio and film pages use some of these components and pass no addresses, so nothing changes there.

## The value

| State | What shows |
|---|---|
| At rest | `text-ink`, underlined in `decoration-muted` with `underline-offset-2` |
| Hovered | Text and underline in `text-accent`. The tooltip says "See everyone with Nationality “British”" |
| Focused by keyboard | As hovered, with the usual `ring-accent` ring. On a read-only chip the ring is the chip's outline |
| Not clickable | As today: no underline. Dates, ages, links and bios don't change |
| Several values | A link each (panel 1). A value with commas is one unbroken underline |
| A chip marked with its provider's icon | The icon stays inside the chip, and isn't underlined |

## With the owner's controls

- The value, the source badge and **Map to tag** stay three controls, in that order (panel 3). Clicking the badge
  still opens the source choices.
- With the choices open, the value at rest stays a link. The choices, and the Custom box, are not links (panel 4).
- On a chip, hovering shows the pencil and ✕ as today, after the text (panel 5). While a chip is being edited it is an
  input. A removed chip isn't a link.
- "Use as source for…" and **Promote** are unchanged (panel 6).
- With no value the row shows its dash, not a link.

## The People list

| State | What shows |
|---|---|
| Arriving | An empty search box, the saved sort, and one chip: "Nationality: British" (panel 9) |
| The attribute's name isn't known yet, or nobody listed has the value | The attribute's key written as words. For Nationality that is the same text |
| With other filters | Query chips, then the value's chip, then the panel's chips (panel 10). Only the panel's chips carry the owner key. The Filters button doesn't count the value |
| Two chips or more | **Clear**, as today. It keeps the search text |
| Nobody matches | "No people match these filters." and **Clear filters** (panel 11). With a tag query too, the same line with both **Clear filters** and **Edit query**, since either can be the cause |
| Nobody matches the search text as well | The same as above: the filters are named first |
| A visitor opens a link with an owner-only filter | "Part of this list is only available to the owner." in the refused notice, with **Clear filters** (panel 12). No list and no count. Today such a link shows a visitor everyone, as if there were no filter |
| The address holds half a filter, or an attribute or value that can't be used | "This filter can't be used." in the same notice, with **Clear filters**. No chip, list or count |
| The list may be out of date, such as just after an update | "This list isn't ready yet." in the same notice, with **Try again** |
| It isn't known yet whether the reader is the owner | "Loading…", with no list and no notice, only when the address holds an owner-only filter |
| Loading, or the list failed | As today, with the chip in place |
| Merge people | Unchanged. The chip stays while people are picked |

## Responsive

- Values wrap like text, underlined on each line. The badge and pill wrap under them (panel 7).
- Links in text get vertical padding, so a finger has at least 24px to hit without the row growing. Read-only chips
  are 26px tall.
- On touch the pencil and ✕ always show, as today, and stay clear of the chip's text.
- The filter chip is cut at the width every filter chip has. The full text is in its tooltip and in its remove
  button's name (panel 13).

## Motion

None beyond the Details fold's own. Returning by Back opens Details without animating it.

## Accessibility

- Each value is a real link, so it can be opened in a new tab, and Tab reaches each in reading order.
- Its accessible name starts with the visible text: "British, see everyone with this Nationality".
- The underline, not colour, marks it as a link.
- After Back the focus returns to the clicked value. If the value has gone, Details is open at its row, or at its heading
  when the row has gone too, and the focus goes to the Details button.
- The list's count line announces the result, as it does for every filter.

## Not drawn

- The Table and Poster views, the A–Z index and the select mode: as today, with the chip above them.
- The "can't be used" and "isn't ready yet" notices: panel 12 with their own words and button.
- The visitor's `Enter filters people` hint on a phone: the same panel as the owner's.

## QA checklist

**Agent**

1. `[smoke]` As a visitor, open Details and click a Nationality. People shows one chip and only people who show it.
2. `[agent]` Compare the list with people's pages for a text value, a chip value and an attribute that isn't promoted.
3. `[agent]` Click a value from a page the nav search was used on. The search box is empty and the saved sort applies.
4. `[agent]` Back opens Details at the value, with the focus on it. A fresh visit still starts folded.
5. `[agent]` As the owner, click the badge, the pencil, ✕ and **Map to tag**. None of them leaves the page.
6. `[agent]` Add Filters and a tag query, then remove each chip in turn, then use **Clear**. The search text stays.
7. `[agent]` As a visitor, open a link that also holds `Linked`. The notice shows, with no list and no count.
8. `[agent]` Remove a value as the owner, then open its list as a visitor. That person is gone.
9. `[agent]` At 375px, a long value wraps and nothing scrolls sideways.

**Owner**

10. `[human]` Read a page with many attributes. The underlines help and don't get in the way.
11. `[human]` On a phone, tap values and chips, and the controls beside them.
