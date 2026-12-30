# Design handoff: Tags from provider values

**Status:** Waiting for the owner's sign-off
**Jira:** [HOLODEX-707](https://whoiskevinrich.atlassian.net/browse/HOLODEX-707)
**Spec:** [provider-value-tags.md](../specs/provider-value-tags.md) (F100). It owns every rule; this doc owns
what the owner sees
**Builds on:** [claimed-provider-keys-handoff.md](claimed-provider-keys-handoff.md) (the inline editor and the
Attached keys list), [person-tags-handoff.md](person-tags-handoff.md),
[media-tag-input-handoff.md](media-tag-input-handoff.md)

![Mockup: the attribute row at rest and mapped, the editor for a plain value and for a value with commas, picking a tag, changing and deleting a mapping, nobody else to tag, a refused name, the hover card, phone width, and the owner list](provider-value-tags-mockup.svg)

## Overview

An attribute on a person's or video's page gains a **Map to tag** pill. It opens an inline editor under the
row, where the owner picks a tag and says what to do about everyone who already matches. A new tab in the
owner area lists every mapping.

## Decisions

| # | Decision | Alternatives rejected |
|---|---|---|
| D1 | Map one value, from the row where it shows (owner, 2026-12-29) | A table of all of an attribute's values. It is P1-1 in the spec |
| D2 | An inline editor in the same shell as "Use as source for…" | A dialog: it would cover the value being mapped |
| D3 | Once mapped, the pill shows the tag's name | A second line under the row: every mapped row would grow |
| D4 | The picked tag shows as a chip, and nothing happens until **Save mapping** | Saving as soon as a tag is picked: the count and the choice would come too late |
| D5 | Deleting asks first, inside the editor | A dialog on top of the editor. An Undo afterwards: the spec wants the number shown first |

## Components

| Component | Change |
|---|---|
| `curation/TagMappingEditor.svelte` (**new**) | The editor in panels 3 to 9. A sibling of `ClaimFieldEditor`, with the same shell |
| `curation/TagMappingPill.svelte` (**new**) | The pill, unmapped and mapped. It uses the pill style already in `AutoFieldRows` |
| `curation/AutoFieldRows.svelte` | A third pill, after "Use as source for…" and "Promote". Still only one editor open at a time |
| `people/[id]/+page.svelte`, `media/[id]/+page.svelte` | The pill after each eligible row's `SourceBadge` or `CurationFieldRow`, and the editor under the row, across both columns |
| `entity/TagAddInput.svelte` | Its suggestions and keys are reused. It needs a way to hand back the picked name without adding a tag to anything |
| `entity/TagLinkChip.svelte`, `entity/TagSourceCard.svelte` | A new source line, and the hover card on a person's tags too |
| `entity/TagDeleteDialog.svelte` | One line that counts the mappings |
| `owner/mappings/+page.svelte` (**new**) | The list. It follows `owner/fields/+page.svelte` |
| `owner/+layout.svelte` | A **Tag mappings** tab after Attached keys |

## The row

| State | What shows |
|---|---|
| Not mapped | The tag glyph and "Map to tag", in the muted pill (panel 1) |
| Editor open | The pill in accent. Opening the row's source choices closes the editor, and the other way round |
| Mapped | The glyph and the tag's name in `text-ink` (panel 2). When more than one mapping matches the value, it names the tag the value gets. Clicking it opens the editor on that mapping |
| Mapped, but blocked by the deny-list | The tag's name in `text-warn`, then "blocked" |
| Several values | One pill for the row. It shows a tag's name when one value is mapped, and "3 tags" when more are |
| No value, or an attribute that can't be mapped | No pill |
| Visitor | No pill |

After saving, a muted line under the row says what happened, until the owner leaves the page:

- "Saved. 39 more people are tagged “british”."
- "Saved. Each match is tagged when it is next refreshed."
- "Mapping deleted. 39 people lost “british”."

## The editor

Top to bottom:

1. **What matches.** For a value with no commas, one sentence: "Tag every person whose Nationality is
   “British”" (panel 3). With commas, radio buttons offer the whole value, then each ending from longest to
   shortest (panel 4). A choice that is already mapped shows its tag: "→ english". Picking it changes that
   mapping, and picking any other makes a new one, so a mapped row can still get a closer or a wider mapping.
   The mapping in force is picked at first, or else the whole value. On a video, "person" becomes "video".
2. **Tag.** The usual tag input and suggestions (panel 5). Picking a tag replaces the input with a chip, whose
   × brings the input back.
3. **The count.** It appears once a tag is picked, and updates when the match changes.
4. **The choice.** "Tag the other 39 now", picked at first, or "Tag each one when it is next refreshed".
5. **The file line**, only for a tag that is saved to files. For people: "This tag is saved to files. The next
   writeback adds it to the videos these people act in." For videos: "This tag is saved to files. The next
   writeback adds it to them."
6. **Cancel** and **Save mapping**.

An attribute with several values has a **Value** select above step 1. It lists the row's values and starts on
the first one that isn't mapped.

| State | What shows |
|---|---|
| No tag picked yet | Steps 1, 2 and 6. Save mapping puts the focus in the tag input and says "Pick a tag first." |
| Counting | "Counting…" in place of the count. Save mapping waits for it |
| The count failed | The reason in `text-warn`, and **Try again** |
| Some matches have a more specific mapping | "12 others match a more specific mapping and keep that tag." |
| The owner removed this tag from some matches | "You removed this tag from 2 of them, so it stays off there." They don't count in the number to tag: "Tag the other 37 now" |
| Nobody else to tag | "Everyone who matches already has this tag." and no choice (panel 8). With removals, "Nobody else to tag." and the line above |
| Name refused | The reason in `text-warn` under the input, which keeps the text (panel 9) |
| New name close to an existing tag | The usual "Looks a lot like…" offer, before saving |
| Saving | The editor dims, and its controls do nothing until the save lands |
| Save failed | The reason in `text-warn` beside the buttons. Everything the owner picked stays |

**Changing a mapping** (panel 6). The same editor on a choice that is already mapped, with its tag as a chip and
"42 people have this tag because of this mapping." **Delete mapping** sits at the left of the buttons. Picking another tag brings back
the count and the choice: "Move the 42 people now" or "Move each one when it is next refreshed".

**Deleting** (panel 7). The question replaces the editor's content. "3 keep it" shows only when somebody does,
and says why: "because you added it yourself", "because the file has it", or "for another reason" when the
reasons differ. **Keep it** goes back to the editor.

## Tag chips

The owner sees where a mapped tag came from on hover, on people and videos (panel 10):

- The new line reads "From Nationality “British”". Other sources keep their own lines, as on a video today.
- On a person, only a tag with a mapping gets a hover card. A tag the owner added has nothing to explain.
- Removing a mapped tag works as it does now, with no question.

## Owner area: Tag mappings

- One section for people and one for videos, each headed with its count. Inside, a line per attribute, then its
  mappings by value (panel 12).
- A row reads: what matches, the tag as a link, how many it tags, then **Change** and **Delete** (`btn-ghost`).
- **Change** opens the editor under the row. There the match is fixed: to map something else, the
  owner starts from a page that shows the value. **Delete** opens the editor on its question.
- After a delete the row goes, and "Mapping deleted. 39 people lost “british”." takes its place.
- Loading, error and empty use the owner area's shared look. Empty names where to start (panel 13).

**Deleting a tag** that has mappings adds a line to its confirmation: "2 tag mappings are deleted too."

## Responsive

- At phone width the badge and pill wrap under the value (panel 11), and the editor is as wide as the row.
- A list row wraps: match, then tag and count, then the buttons.
- Long values and tag names wrap rather than being cut off.
- Touch screens get no hover card, as today. The source is in the chip's hidden text.

## Accessibility

- The pill's accessible name says what it does: "Map Nationality to a tag", or "Nationality British is mapped
  to british. Change mapping".
- Opening the editor moves the focus to its first control. Escape closes the suggestion list first, then the
  editor, and the focus goes back to the pill.
- The radio buttons sit in two named groups: "What matches" and "People who already match".
- The count, the saved line and errors are announced. The blocked state has its word, not only its colour.

## Not drawn

- The row's third pill in `AutoFieldRows`: the same pill, wrapping with the other two.
- The Value select: a standard select, as in "Use as source for…".
- The video page: the same row and editor, with "video" in the text.
- P1-1 in the spec.
