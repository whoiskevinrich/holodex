# Design handoff: Tags from provider values

**Status:** Built, with several tags per mapping approved by the owner (2026-12-30)
**Jira:** [HOLODEX-707](https://whoiskevinrich.atlassian.net/browse/HOLODEX-707),
[HOLODEX-709](https://whoiskevinrich.atlassian.net/browse/HOLODEX-709) (several tags per mapping)
**Spec:** [provider-value-tags.md](../specs/provider-value-tags.md) (F100). It owns every rule; this doc owns
what the owner sees
**Builds on:** [claimed-provider-keys-handoff.md](claimed-provider-keys-handoff.md) (the inline editor and the
Attached keys list), [person-tags-handoff.md](person-tags-handoff.md),
[media-tag-input-handoff.md](media-tag-input-handoff.md)

![Mockup: the attribute row at rest, mapped to two tags, to many tags and with a blocked tag; the editor for a new mapping, a value with commas, picking another tag, a saved mapping, adding and removing in one save, the last tag taken off, deleting, nobody to change and a refused name; the hover card; phone width; deleting a tag; and the owner list](provider-value-tags-mockup.svg)

**Changed by F102:** the editor's file line (item 5 under the editor) goes. A mapping adds tags as Suggested, which are
never saved to files ([always-suggested-tags-handoff.md](always-suggested-tags-handoff.md)).

## Overview

An attribute on a person's page gains a **Map to tag** pill. It opens an inline editor under the
row, where the owner picks one or more tags and says what to do about everyone who already matches. A tab in the
owner area lists every mapping.

## Decisions

| # | Decision | Alternatives rejected |
|---|---|---|
| D1 | Map one value, from the row where it shows (owner, 2026-12-29) | A table of all of an attribute's values. It is P1-1 in the spec |
| D2 | An inline editor in the same shell as "Use as source for…" | A dialog: it would cover the value being mapped |
| D3 | Once mapped, one pill names every tag, separated by commas (owner, 2026-12-30) | The first tag and a count, or a count only: both hide what the value does. A second line under the row: every mapped row would grow |
| D4 | Picked tags show as chips, and nothing happens until **Save mapping** | Saving as soon as a tag is picked: the count and the choice would come too late |
| D5 | Deleting asks first, inside the editor | A dialog on top of the editor. An Undo afterwards: the spec wants the number shown first |
| D6 | One question for the whole save, below a line of numbers for each changed tag (owner, 2026-12-30) | A question for each tag |
| D7 | A tag taken off leaves the editor at once, and its line says who loses it | A struck-through chip: a second state for each chip to learn, for something Cancel already undoes |
| D8 | The tag input stays after the picked tags (owner, 2026-12-30; [options](provider-value-tags-options.svg), choice 1) | A button that brings it back: one more click for each tag after the first |
| D9 | The Tag mappings list shows a mapping's tags together, with one count (owner, 2026-12-30; [options](provider-value-tags-options.svg), choice 2) | A line and a count per tag: a mapping with five tags would be five lines tall |

## Components

| Component | Change |
|---|---|
| `curation/TagMappingEditor.svelte` | The editor in panels 3 to 11 and 16. A sibling of `ClaimFieldEditor`, with the same shell. **Changes:** a list of tags where it holds one, a line per changed tag, and the new wording of the choice |
| `curation/TagMappingPill.svelte` | The pill, unmapped and mapped. **Changes:** every tag's name, `text-warn` on a blocked one only, and `rounded-xl` for `rounded-full`. One line looks the same, and the corners of a pill of several lines no longer cut into its text |
| `curation/AutoFieldRows.svelte` | A third pill, after "Use as source for…" and "Promote". Still only one editor open at a time |
| `people/[id]/+page.svelte` | The pill after each eligible row's `SourceBadge` or `CurationFieldRow`, and the editor under the row, across both columns |
| `entity/TagAddInput.svelte` | Its suggestions and keys are reused through `onpick`. **Changes:** `onpick` also hands back the tag when there is one, so that its id can join `exclude` and a picked tag isn't suggested again |
| `entity/TagLinkChip.svelte`, `entity/TagSourceCard.svelte` | A new source line, and the hover card on a person's tags too |
| `entity/TagDeleteDialog.svelte` | One sentence on the mappings. **Changes:** it tells mappings that lose the tag from those that are deleted |
| `owner/mappings/+page.svelte` | The list. It follows `owner/fields/+page.svelte`. **Changes:** the tag column takes the free width and wraps its chips |
| `tagMapping.ts` | **Changes:** the lines left after a save or a delete |
| `owner/+layout.svelte` | A **Tag mappings** tab after Attached keys |

## The row

| State | What shows |
|---|---|
| Not mapped | The tag glyph and "Map to tag", in the muted pill (panel 1) |
| Editor open | The pill in accent. Opening the row's source choices closes the editor, and the other way round |
| Mapped | The glyph and the name of every tag in `text-ink`, by name, separated by commas (panel 2). When more than one mapping matches the value, it names the tags of the one that applies. Clicking it opens the editor on that mapping |
| Many or long names | The pill moves to its own line, then wraps inside, up to the row's width. Nothing is cut off or counted (panel 13) |
| A tag is blocked by the deny-list | That name in `text-warn`, then "blocked". The others stay in `text-ink` (panel 14) |
| Several values | One pill for the row. It names every tag the row's values give, each once (panel 14). The editor shows which value gives which |
| No value, or an attribute that can't be mapped | No pill |
| Visitor | No pill |

After saving, a muted line under the row says what happened, until the owner leaves the page:

- One tag added: "Saved. 39 more people are tagged “british”."
- Anything else: "Saved. Tags changed on 42 people." Both are just "Saved." when nobody changed.
- When refreshed: "Saved. Each match is tagged when it is next refreshed.", or "Saved. Each match changes when it is
  next refreshed." when a tag was taken off.
- "Mapping deleted. 39 people lost “british”.", or "Mapping deleted. 42 people lost a tag." when it gave several.

## The editor

Top to bottom:

1. **What matches.** For a value with no commas, one sentence: "Tag every person whose Nationality is
   “British”" (panel 3). With commas, radio buttons offer the whole value, then each ending from longest to
   shortest (panel 4). A choice that is already mapped shows its tags: "→ british, english". Picking it changes that
   mapping, and picking any other makes a new one, so a mapped row can still get a closer or a wider mapping.
   The mapping in force is picked at first, or else the whole value.
2. **Tags.** A chip for each tag, then the usual tag input and its suggestions, wrapping (panel 5). Picking a tag
   adds a chip before the input, which empties and keeps the focus. A chip's × takes it off. Saved tags come by
   name, and new ones after them in the order picked. A tag that is already a chip, by name or alias, adds nothing.
3. **The count.** It appears once a tag is added or taken off, and updates with every change (below).
4. **The choice.** Picked at first: "Tag them now". Otherwise "Tag each one when it is next refreshed". Once a tag is
   taken off, "Change them now" and "Change each one when it is next refreshed" (panel 7).
5. **The file line**, only for an added tag that is saved to files: "“european” is saved to files. The next writeback
   adds it to the videos these people act in." Several share one: "“british” and “european” are saved to files. …
   adds them …".
6. **Cancel** and **Save mapping**.

**The count** says who changes:

- One tag added and nothing else reads as it did with one tag: "42 people match. 3 already have this tag.", and the
  choice reads "Tag the other 39 now".
- Anything else: "42 people match.", then a line per changed tag, added ones first. Unchanged tags have no line.
  - Added: "“british”: 39 gain it, 3 already have it."
  - Taken off: "“european”: 37 lose it. 3 keep it, because you added it yourself.", or "for another reason".
  - Lost to this mapping: "“islander”: 5 lose it, because a less specific mapping gave it." It comes last, and shows
    after "42 people match. …" even when one tag is added and nothing else.

An attribute with several values has a **Value** select above step 1. It lists the row's values and starts on
the first one that isn't mapped.

| State | What shows |
|---|---|
| No tag picked yet | Steps 1, 2 and 6. Save mapping puts the focus in the tag input and says "Pick a tag first." |
| The last tag of a saved mapping taken off | No count. Save mapping puts the focus in the tag input and says "A mapping needs at least one tag. To stop tagging, delete the mapping." (panel 8) |
| Text left in the input on Save mapping | Nothing is saved. The focus goes to the input: "Press Enter to add “euro”, or clear it." Losing it silently would look like a bug |
| Everything put back as it was | The same as nothing changed. Save mapping just closes the editor |
| Counting | "Counting…" in place of the count. Save mapping waits for it |
| The count failed | The reason in `text-warn`, and **Try again** |
| Some matches have a more specific mapping | "12 others match a more specific mapping and keep its tags." |
| The owner removed a tag from some matches | At the end of that tag's line: "You removed it from 2, so it stays off there." They don't count in the number who gain it. With one tag added and nothing else: "You removed this tag from 2 of them, so it stays off there." |
| Nobody would change | No choice. For one added tag, "Everyone who matches already has “european”." (panel 10), or "Nobody else to tag." and the line above when there are removals. For more, the lines, which say 0: "“british”: nobody gains it, 42 already have it." |
| Name refused | The chip goes, its name returns to the input, and the reason shows in `text-warn` under it. The other tags stay picked (panel 11) |
| New name close to an existing tag | The usual "Looks a lot like…" offer, before saving. With several, one at a time, in the order picked. **Use existing** swaps that chip |
| Saving | The editor dims, and its controls do nothing until the save lands |
| Save failed | The reason in `text-warn` beside the buttons. Everything the owner picked stays |

**Changing a mapping** (panel 6). The same editor on a choice that is already mapped, with its tags as chips. With one
tag it says "42 people have this tag because of this mapping." With several, a line each: "“british”: 42 people have
it because of this mapping." **Delete mapping** sits at the left of the buttons. Adding a tag or taking one off brings
the count and the choice in place of those lines (panel 7). Swapping a tag is one of each.

**Deleting** (panel 9). The question replaces the editor's content. With one tag it says "39 people lose “british”.",
and with several, a line for each tag. A tag taken off earlier that some people still have counts as one of them.
"3 keep it" shows only when somebody does,
and says why: "because you added it yourself", or "for another reason" when another mapping gives it or
the reasons differ. **Keep it** goes back to the editor.

## Tag chips

The owner sees where a mapped tag came from on hover (panel 12). Each tag of a mapping has its own card:

- The new line reads "From Nationality “British”".
- On a person, only a tag with a mapping gets a hover card. A tag the owner added has nothing to explain.
- Removing a mapped tag works as it does now, with no question. The mapping's other tags stay.

## Owner area: Tag mappings

- One list, headed with its count. Inside, a line per attribute, then its mappings by value (panel 18).
- A row reads: what matches, its tags as links, how many people have at least one of them, then **Change** and
  **Delete** (`btn-ghost`). The tags wrap in their own column, and the rest stays level with the first line.
- A blocked tag has a line under the tags: "“scots” is blocked: this name is on the deny-list". Several share it:
  "“scots” and “welsh” are blocked: these names are on the deny-list".
- **Change** opens the editor under the row. There the match is fixed: to map something else, the
  owner starts from a page that shows the value. **Delete** opens the editor on its question.
- After a delete the row goes, and the line that starts "Mapping deleted." takes its place.
- Loading, error and empty use the owner area's shared look. Empty names where to start (panel 20).

**Deleting a tag** that mappings give adds a sentence to its confirmation (panel 17):

| The mappings | The sentence |
|---|---|
| All have other tags | "It is taken out of 2 tag mappings." |
| None has another tag | "2 tag mappings are deleted too." |
| Some do | "It is taken out of 3 tag mappings, and 1 of them is deleted because it gives no other tag." |

## Responsive

- At phone width the badge and pill wrap under the value (panel 15), and the editor is as wide as the row (panel 16).
- A list row wraps: match, then tags, then count, then the buttons (panel 19).
- Long values and tag names wrap rather than being cut off.
- Touch screens get no hover card, as today. The source is in the chip's hidden text.

## Accessibility

- The pill's accessible name says what it does: "Map Nationality to a tag", or "Nationality British is mapped
  to british, european. Change mapping". A blocked tag is followed by "blocked". With several values it starts
  "Nationality British, Irish is mapped to…".
- Each chip's × is named "Take off british". Taking a tag off moves the focus to the next chip's ×, or to the input
  after the last. Picking a tag is announced ("Added european"), since the focus doesn't move.
- Opening the editor moves the focus to its first control. Escape closes the suggestion list first, then the
  editor, and the focus goes back to the pill.
- The radio buttons sit in two named groups: "What matches" and "People who already match".
- The count, the saved line and errors are announced. The blocked state has its word, not only its colour.

## Not drawn

- The row's third pill in `AutoFieldRows`: the same pill, wrapping with the other two.
- The Value select: a standard select, as in "Use as source for…".
- The "Looks a lot like…" offer, "Counting…", a failed count and a failed save: as built, in the same places.
- P1-1 in the spec.
