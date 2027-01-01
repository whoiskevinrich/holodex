# Design handoff: Save person tags to files

**Status:** Signed off by the owner, 2026-12-25
**Jira:** [HOLODEX-690](https://whoiskevinrich.atlassian.net/browse/HOLODEX-690)
**Spec:** [person-tag-writeback.md](../specs/person-tag-writeback.md) (F98). It owns every rule; this doc
owns what the owner sees
**Mechanism:** [writeback.md](../architecture/writeback.md#tags-written-because-of-an-actor-are-recorded-per-video-and-never-linked-from-the-file)
**Builds on:** [tag-writeback-exclusion-handoff.md](tag-writeback-exclusion-handoff.md) (the Details card),
[tag-set-writeback-handoff.md](tag-set-writeback-handoff.md) (chip glyphs, the dialog's Tags row),
[tag-link-chip-handoff.md](tag-link-chip-handoff.md)

![Mockup: the tag page's two switches on and off, the video page with a tag from an actor, the same tag no longer saved, and the hover text for each source](person-tag-writeback-mockup.svg)

![Mockup: the Details card at phone width with a failed save, the writeback dialog, the bulk menu, a video with many tags from actors, and the hover text of a tag from two sources](person-tag-writeback-states-mockup.svg)

**Changed by F102:** [always-suggested-tags-handoff.md](always-suggested-tags-handoff.md) owns three things drawn here.
A saved tag that is on the video sits among its chips, so "Saved to the file from actors" lists only what has no other place. The tag page's second
line is reworded, and so is its empty sync line.

## Overview

The tag page's File writeback row becomes two switches. The video page lists the tags its actors add to the
file, and every tag there says where it came from on hover. The writeback dialog marks tags that come from an
actor.

## Decisions

| # | Decision | Alternatives rejected |
|---|---|---|
| D1 | One "File writeback" heading, two parallel lines that name the tag (owner, 2026-12-25) | "Save from people" as a second heading; a nested "Include videos with…" line |
| D2 | A tag not on the file yet reads "Pending file write" (owner, 2026-12-25) | "Not on the file yet — added on the next writeback" |
| D3 | Each line uses the shared `Switch`, labelled On or Off | The boxed On/Off buttons in the first drawing: no such control exists. Today's icon button: its icon doesn't say which state it is in |
| D4 | Hover text is a small hover card, not a browser tooltip | `title`: it never shows on keyboard focus |
| D5 | One line per tag from an actor, five at rest, then **+N more** | Chips in a wrapped row: the actors' names would have nowhere to go |

## Components

| Component | Change |
|---|---|
| `tags/[id]/+page.svelte` | The Details card's File writeback row (D1, D3) and the Sync to files text |
| `shared/Switch.svelte` | Reused as is |
| `entity/TagLinkChip.svelte` | Its link gains the hover card. An owner chip without a remove button is new, for tags from actors: glyph, no fill, no × |
| `entity/TagSourceCard.svelte` (**new**) | The hover card's body: one line per source, then the status line |
| `entity/EntityHoverChip.svelte` | Reused as the trigger, with an already-resolved `load`. Gains a way to skip `aria-describedby`, because the chip's hidden text already says the same thing |
| `entity/ActorTagList.svelte` (**new**) | The "Saved to the file from actors" block |
| `media/[id]/+page.svelte` | Mounts `ActorTagList` under `TagEditor`, for the owner only |
| `writeback/WritebackFormDialog.svelte` | The Tags row's marker and summary line |
| `writeback/WritebackBatchDialog.svelte` | Copy only |
| `tags/+page.svelte` | Two labels in the Manage menu |

## Tag page: Details card

- "File writeback" (`text-ink`), then "Save “british” to a video's file:" (`text-xs text-muted`).
- Two lines, indented one step: "when the video is tagged “british”" and "when an actor in it is tagged
  “british”". Each has its switch at the right edge.
- A long name wraps inside its line, and the switch stays centred beside it (panel 6).

| State | What shows |
|---|---|
| Saving | Both switches are disabled until the save lands. There is no confirm step, as today |
| Save failed | The switch returns to its old state, with the reason under both lines in `text-warn` (panel 6) |
| Visitor | No Details card, as today |

**Sync to files.** The text says what the button will write, and updates after either switch changes:

| Videos to write | Text |
|---|---|
| Tagged videos only | "Writes 5 videos with this tag." |
| Tagged videos and through actors | "Writes 41 videos: 12 with this tag, 29 through their actors." |
| Actors only | "Writes 29 videos through their actors." |
| Files that still hold it from an actor | Adds "3 files will lose it." |
| None | "No video has this tag, itself or from an actor." With the actor switch off, "No video has this tag itself.", because a video may still have it from an actor. The button is disabled |

A video that has the tag and also has an actor with it counts once, under "with this tag".

The sync dialog keeps its steps. Its "nothing to do" line becomes "Nothing to sync — no file would change."
For a bulk sync its first line becomes "This will sync every video these tags are saved to, or still need to
come off."

## Video page

**Tags from actors.** Under the chips and `+ Add tag`: a divider, then "Saved to the file from actors"
(`text-xs text-muted`), then one line per tag: the chip, then the actors and the status in `text-xs
text-muted`. The chip links to its tag.

| State | Chip | Text beside it |
|---|---|---|
| Not on the file yet | file-plus, `text-accent` | "Mara Ellison · Pending file write" |
| On the file | file-check, `text-muted` | "Mara Ellison · On the file" |
| No longer saved, still on the file | file-minus in `text-warn`, name in `text-muted` | "No longer saved · removed on the next writeback" |
| File's tags never read | No glyph | "Mara Ellison" |
| Several actors | As above | Every name, comma-separated, wrapping under the chip when it must |

- Order: pending, then no longer saved, then on the file, each by name. That is the order the chips above use.
- More than five: the first five, then **+N more**, which becomes **Show less** (panel 9). It works as it does
  on a person's tags.
- A tag the video has itself stays among its own chips and isn't repeated here.
- No tags from actors: no divider and no heading. A visitor never sees the block.

**Hover text.** On every tag chip the owner sees on this page:

| Line | Text |
|---|---|
| Each source, `text-xs text-ink` | "From the media file" · "From Mara Ellison, an actor" · "From provider-1" · "Set in Holodex" |
| Status, `text-xs text-muted` | "On the file" · "Pending file write" · "On the file — writeback is off, so the next writeback removes it" · "Kept in Holodex only — writeback is off for this tag" |

- Two actors: "From Mara Ellison and Jon Reyes, actors". A tag no longer saved: "Came from an actor", then "No
  longer saved — the next writeback removes it".
- A file whose tags were never read has no status line.
- It opens after the hover card's usual delay, at once on keyboard focus, and Escape closes it. The glyph's
  own tooltip goes away. The ×'s tooltip about rescans stays.

## Writeback dialog: Tags row

- A tag that comes only from an actor adds "from an actor" after its marker, in the marker's size and
  `text-muted`. Groups, borders and order don't change (panel 7).
- The summary counts them apart: "Writes the 2 applied tags and 1 from an actor." With none of the video's own:
  "Writes 1 tag from an actor."
- The "never read" line does the same: "Not read from this file yet — writes the 2 applied tags and 1 from an
  actor."
- In sync, the row is unchanged.

## Tags page: Manage menu

"Turn off writeback" and "Turn on writeback" become "Turn off writeback for tagged videos" and "Turn on
writeback for tagged videos" (panel 8). They change only the first switch.

## Responsive

- At phone width the switches stay at the right edge and the text wraps beside them.
- An actor line that doesn't fit wraps its text under the chip.
- Touch screens get no hover card. Tags from actors already show their source in the line; the video's own tags
  don't.

## Accessibility

- Each switch's accessible name is the whole sentence: "Save british to a video's file when an actor in it is
  tagged british".
- The error line is announced (`role="alert"`).
- A chip's hidden text is the full hover text, so a screen reader hears "british, From Mara Ellison, an actor,
  Pending file write" on any device.
- "Saved to the file from actors" labels its list.
- Colour never carries a state alone: every glyph has words beside it or in its hidden text.

## Not drawn

- The sync dialog: its layout is unchanged.
- Loading: both pages show nothing until their data arrives, as today.
- P1-1 and P1-2 in the spec. They need their own drawing if they are built.
