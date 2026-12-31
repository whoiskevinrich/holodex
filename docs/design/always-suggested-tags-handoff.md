# Design handoff: Always and Suggested person tags

**Status:** Signed off by the owner, 2026-12-30
**Jira:** [HOLODEX-685](https://whoiskevinrich.atlassian.net/browse/HOLODEX-685)
**Spec:** [always-suggested-tags.md](../specs/always-suggested-tags.md) (F102). It owns every rule; this doc owns what
the owner sees
**Mechanism:** [entity-relationships.md](../architecture/entity-relationships.md#a-videos-full-tag-set-is-a-view-over-its-own-tags-and-its-actors-always-tags)
**Builds on:** [person-tags-handoff.md](person-tags-handoff.md) (the person header),
[person-tag-writeback-handoff.md](person-tag-writeback-handoff.md) (file glyphs, hover text, tags saved from actors),
[tag-link-chip-handoff.md](tag-link-chip-handoff.md)

![Mockup: the person page's two groups with the menu that moves a tag, after a move, with many tags, with none and as a visitor; the video page with tags from actors and suggestions, after removing one and adding one, with many suggestions and with tags leaving the file; hover text; the visitor's video page and the tag page's switches; and both pages at phone width](always-suggested-tags-mockup.svg)

## Overview

On a person's page the owner sees two groups of tags and moves a tag between them from a menu on its chip. On a
video's page, tags from actors sit among the video's own with a person mark. Suggestions and the tags taken off
follow below.

## Decisions

| # | Decision | Alternatives rejected |
|---|---|---|
| D1 | Two labelled groups on the person's page, and a menu on the chip (owner, 2026-12-30) | One row with dashed chips: the dash has to be learned |
| D2 | An Always tag sits among the video's own chips with a person mark. Its × takes it off this video only | A separate "From actors" row: it counts like any other tag, so it belongs with them |
| D3 | Suggestions are named by actor, with **+** to add and **×** to dismiss | One unnamed list: the actor is the reason to say yes or no |
| D4 | "Not on this video" lists Always tags taken off, each with **Put back** | A short-lived Undo: it is gone when the owner notices the mistake later |
| D5 | Each tag shows in one place only. "Saved to the file from actors" keeps just the tags with no other place | Leaving that block whole: every Always tag that is saved would show twice |
| D6 | A visitor sees one list on the person's page, as today | Two groups for everyone: visitors never see suggestions, so "Suggested" would explain nothing |
| D7 | At most 8 of each group at rest on the person's page, and 8 suggestions in all on a video's page | 8 across both groups: a person with 8 Always tags would hide every suggestion |

## Components

| Component | Change |
|---|---|
| `entity/TagEditor.svelte` | A new optional `onmove`. With it, tags are drawn in two labelled groups, each with its own `limit`, sharing one add form after the Suggested group. Without it, nothing changes |
| `entity/TagLinkChip.svelte` | The person mark, the ⋯ menu (only with `onmove`), and the × label below |
| `sort/PageActions.svelte` | Reused as the chip's menu through `face` and `triggerClass`. Gains a left-aligned option, because a chip can sit at the left edge, and shows `hint` on its own line there |
| `entity/TagSuggestions.svelte` (**new**) | The "Suggested from" rows |
| `entity/TagsTakenOff.svelte` (**new**) | The "Not on this video" lines |
| `entity/ActorTagList.svelte` | Same component, shorter list (D5) |
| `entity/TagSourceCard.svelte`, `tagSource.ts` | Reused. New hover lines below |
| `people/[id]/+page.svelte` | Passes `onmove` for the owner |
| `media/[id]/+page.svelte` | Mounts the two new components between `TagEditor` and `ActorTagList`, for the owner |
| `tags/[id]/+page.svelte` | Copy of the second File writeback line |
| `curation/TagMappingEditor.svelte` | Loses its line about files: a mapping adds tags as Suggested, which are never saved |

## Person page

- "Tags" stays as the heading. Under it, "Always on their videos" and "Suggested for their videos"
  (`text-xs text-muted`), each above its chips, in name order.
- The chip gains **⋯** before its ×. Both show on hover or focus, and always on a touch screen.
- The menu has one item, with a hint under it:

| The tag is | Item | Hint |
|---|---|---|
| Suggested | Move to Always | Counts on every video they act in |
| Always | Move to Suggested | Offered on each video. You choose where it goes |

- `+ Add tag` follows the Suggested group, because that is where a new tag goes.

| State | What shows |
|---|---|
| No tags | "Tags" and `+ Add tag`, without group labels (panel 4) |
| Only Always tags | The Always group, then "Suggested for their videos" with `+ Add tag` alone |
| Only Suggested tags | No Always label |
| More than 8 in a group | The first 8, then that group's own **+N more** (panel 3) |
| Moving | The chip's controls are disabled until it lands. The chip then changes group, and a line under the chips says "“brown hair” is now on all their videos." or "“brown hair” is now only suggested for their videos." It goes at the next change or on leaving the page |
| Moved to Always, and its actor switch is on | The line adds "The next writeback adds it to their files." |
| Move failed | The chip stays, and the reason shows in the usual error line |
| Adding | Every chip of both groups shows while the form is open, as today |
| Visitor | One list in name order, 8 at rest, no labels or controls (panel 4) |

## Video page

Under "Tags", in this order. A block with nothing in it isn't drawn, and one divider sits above the first block drawn
after the chips.

1. **Chips** and `+ Add tag`. In today's order: pending writes first, then by file status and name.
2. **Suggested from <actor>.** One wrapping row per actor, in the page's People order, with the label at its start.
3. **Not on this video.** One line per tag, by name: the chip, the actors, and **Put back** at the right edge.
4. **Saved to the file from actors.** Unchanged in look.

**Where a tag shows (D5).** The first of these that fits:

| The tag | Shows in |
|---|---|
| Is on the video, its own or an actor's Always tag | Chips |
| Was taken off, and an actor has it as Always | Not on this video |
| Is suggested | Suggested from |
| Is a parent saved through a child tag, or is still on the file though no actor saves it any more | Saved to the file from actors |

**Chips**

| Chip | Looks like | × |
|---|---|---|
| Own tag | As today | As today |
| From an actor | Person mark in `text-accent`, then the file glyph | "Take british off this video only" |
| Own, and an actor has it as Always | As an own tag. The hover text names both | Takes both off this video |

**Suggestions**

- **+ name** is one button. The chip then becomes one of the video's own chips.
- **×** is a second button, always visible, after a thin rule. The suggestion goes, and the owner can still add the tag
  with `+ Add tag`.
- A tag suggested by two actors shows once, under the first. Its hover text names both.
- The first 8 show, counted across all actors, then **+N more**, which becomes **Show less** (panel 7). An actor whose
  suggestions are all hidden has no label until then.

**Files.** A suggestion or a taken-off tag that is still on the file carries the file-minus glyph in `text-warn`
(panel 8). In "Not on this video" the line also says "Comes off the file on the next writeback".

| State | What shows |
|---|---|
| Busy | Every tag control on the page's Tags section is disabled until the change lands |
| × on an Always tag | The chip goes, and the tag appears under "Not on this video" (panel 6) |
| Put back | The line goes, and the chip returns with its person mark |
| A change failed | The reason shows in the usual error line, under the chips |
| No actors, or none with tags | Exactly as today |
| Visitor | One list of plain chips with no marks (panel 10). No other block |

**Hover text**

| Tag | Lines |
|---|---|
| From an actor, waiting to be written | "From Mara Ellison, an actor" · "Pending file write" |
| From an actor, on the file | "From Mara Ellison, an actor" · "On the file" |
| From an actor, actor switch off | "From Mara Ellison, an actor" · "Not saved from actors" |
| Suggested | "Suggested from Jon Reyes and Mara Ellison" · "Adds it to this video" |
| Suggested, still on the file | "Suggested from Jon Reyes" · "No longer saved — the next writeback removes it" |

## Tag page

The second File writeback line reads "when “british” comes from one of its actors" (panel 10). With no video to write,
the sync line reads "No video has this tag, itself or from an actor."

## Design tokens used

Existing classes only: `text-xs text-muted` for labels, `btn-quiet` for `+ Add tag`, **+N more**, **Show less** and
**Put back**, `border-rule`, `bg-surface-2`, `text-accent` for **+** and the person mark, `text-warn` for file-minus. No
new tokens.

## Responsive behaviour

- The video page's side column can be 320px wide, so its blocks are built for that at every size. Rows wrap. A
  "Not on this video" line that doesn't fit puts its text under the chip, with **Put back** staying at the right edge
  (panels 8 and 12).
- On the person's page below `sm`, the groups stack at full width (panel 11). The menu stays inside the screen.
- Touch screens have no hover card. Suggestions and taken-off tags name their actor on the page. A chip with a person
  mark doesn't, as with the other sources today.

## Edge cases

- **A long tag name** wraps inside its chip, and the controls stay centred beside it.
- **A long actor name** wraps in the label, and its chips start on the next line.
- **Two actors with the same name** each keep their own row.
- **A film's page** shows Always tags among its tags, plain and read-only as today.

## Accessibility

- Each group label is a heading that names its list. On the video page, so is each "Suggested from" label.
- The menu button is "Move tag british". It opens with Enter, Space or Down, and Escape returns to it.
- After a move, focus goes to that chip's menu button in its new group. The line about the move is announced.
- The suggestion's buttons are "Add brown hair to this video" and "Don't suggest brown hair for this video". After
  either, focus goes to the next suggestion's **+**, or to `+ Add tag` after the last.
- After × on a chip, focus moves as today. "british is off this video" is announced.
- **Put back** is "Put british back on this video". After it, focus goes to the next **Put back**, or to `+ Add tag`.
- The person mark and the glyphs are hidden from screen readers. The chip's hidden text gives the full hover text.
- Every control is at least 24px, and no state relies on colour alone.

## Not drawn

- The add form, near-miss offer and error line: unchanged.
- The writeback dialog: unchanged. It already marks tags from an actor.
- Loading: both pages show nothing until their data arrives, as today.
