# Design handoff: Person tags

**Status:** Approved (owner, 2026-12-23)
**Jira:** [HOLODEX-39](https://whoiskevinrich.atlassian.net/browse/HOLODEX-39)
**Owner:** Project owner
**Date:** 2026-12-23
**Branch:** `HOLODEX-39-person-tags`
**Spec:** [person-tags.md](../specs/person-tags.md)
**Related:** [media-tag-input-handoff.md](media-tag-input-handoff.md) (the add form),
[tag-link-chip-handoff.md](tag-link-chip-handoff.md) (the chip),
[unused-tag-visibility-and-delete-handoff.md](unused-tag-visibility-and-delete-handoff.md) (the 0 count
and the delete dialog)

![Mockup: the person header with tags above the bio, adding a tag, many tags, a visitor without a bio, a tag page's People section, 0 counts and the delete dialog](person-tags-mockup.svg)

**Changed by F102:** [always-suggested-tags-handoff.md](always-suggested-tags-handoff.md) splits the owner's tags
in the person header into two groups. The visitor's list, the add form and the tag page are as drawn here.

## Overview

Tags join the bio in the right-hand column of the person header. A tag's page gains a People section.
A tag used only by people says so wherever it would show a bare 0.

## Decisions

| # | Decision | Alternatives rejected |
|---|---|---|
| D1 | Tags sit **above** the bio (owner, 2026-12-23) | Below: tags would move with the bio's length and jump when it expands. A card under the header: less visible. Under the name: crowds the images |
| D2 | At most **8** chips at rest, then **+N more** | Show all: a heavily tagged person would push the bio and page down |
| D3 | People sit directly **above** the videos on a tag's page | Below, with Films: out of sight under a long video grid |

## Components

| Component | Change |
|---|---|
| `entity/TagEditor.svelte` (**new**) | The chips, `+ Add tag`, the open form, the near-miss offer and the error line, moved out of `media/[id]/+page.svelte`. Takes the tags, `isOwner`, attach and detach functions, and an optional `limit` (D2). The caller keeps the heading and the chip order |
| `media/[id]/+page.svelte` | Uses `TagEditor` with no `limit`. **Looks and behaves exactly as today** |
| `people/[id]/+page.svelte` | Mounts `TagEditor` above the bio with `limit={8}`, chips in name order |
| `TagLinkChip`, `TagAddInput` | No change, except that a long name wraps inside its chip and a refused name closes the suggestion list, on every page that uses them. A person's chips carry no on-file glyph, because the chip draws one only when it knows the file's tags |
| `tags/[id]/+page.svelte` | People section and the people count in the header line |
| `PeopleGrid.svelte` | Reused read-only, titled "People". Gains an optional `limit` with a **Show all N** button |
| `TagHiddenReason` and its callers | People counted beside a 0 |
| `TagDeleteDialog.svelte` | Names the people |

## Layout

**Person header column.** Tags block, then bio, `gap-3` between them. "Tags" uses the bio label's
classes. The column shows when there are tags, a bio, or an owner. The divider goes with it.

The column wrapper has `overflow-hidden` today, which would cut off the suggestion list. Move the clipping
to the bio block alone.

The header grows to fit its content. With a poster, one row of tags fits beside the images. With only a
headshot, the header gets about 64px taller when the bio fills its four lines. Eight tags can take three
rows, which adds about 75px.

**Tag page.** The People section is the last block before the videos. It uses the same 80px poster tiles as
a video's People section, wrapping, with the first **24** shown.

## States and interactions

### Person header

| State | What shows |
|---|---|
| Owner, no tags | "Tags" label and `+ Add tag` |
| Owner, 1 to 8 tags | Every chip, then `+ Add tag`. A chip's × shows on hover or focus, and always on a touch screen, as on the video page |
| More than 8 | The first 8, **+N more**, then `+ Add tag`. **+N more** shows every chip and becomes **Show less** |
| Adding | The form replaces `+ Add tag`, as on the video page. Every chip shows while the form is open, so a tag just added is always visible |
| Near-miss, error, busy | As on the video page. The near-miss card and error line sit under the chips, above the bio |
| Name refused (deny-list, or used by a category) | The error line says why, as on the video page. The suggestion list closes so it doesn't cover the reason, and typing reopens it |
| Visitor with tags | Plain chips, no × and no `+ Add tag`. **+N more** works |
| Visitor, no tags | No Tags block. With no bio either, no column |
| Moving to another person | The form closes, and the list goes back to 8 |

### Tag page

| State | What shows |
|---|---|
| People and videos | "8 videos · 4 people" under the name |
| People, no videos | "0 videos · 4 people", the People section, then the usual "No videos for this tag." |
| No people | Exactly as today |
| More than 24 people | The first 24, then **Show all N**. It has no "show less" |

The owner's "missing" and "in trash" notes stay next to the video count: "0 videos · 3 missing · 4 people".

### Counts of 0

| Where | What shows |
|---|---|
| `/tags` chips and posters | "0 · 3 people" (posters: "0 videos · 3 people"), everyone. The owner's hidden-video notes come first |
| `/tags` table | "3 people" in `text-xs text-muted` after the tag's name. The Videos column stays a number |
| Suggestions in the add-tag list | "3 people" in place of the 0 |

A tag with at least one video shows its video count alone, as today.

### Delete dialog

| The tag is on | Copy |
|---|---|
| Videos and people | "It comes off 8 videos and 4 people, along with its aliases, image and settings." |
| People only | "It comes off 4 people, along with its aliases, image and settings." |
| Nothing | "It isn't on any videos or people. It goes with its aliases, image and settings." |

The rest of the dialog doesn't change. One person reads "1 person".

## Design tokens used

Existing classes only: the chip and form from the video page, `text-xs uppercase tracking-wide text-muted`
for labels, `btn-quiet` for `+ Add tag`, **+N more**, **Show less** and **Show all N**. `btn-quiet` has no
border, although the mockup draws one on the first two. No new tokens.

## Responsive behaviour

| Breakpoint | Change |
|---|---|
| `sm` and up | Tags and bio in the right-hand column |
| Below `sm` | Tags, then bio, full width under the name. The divider is hidden. The suggestion list keeps its viewport clamp |

## Edge cases

- **Banner behind the header:** the column sits on the header's dark panel, which alone is too light over a
  pale image. From `sm` up, the bottom of every person's banner fades to the page background, so the
  labels, buttons and bio stay readable over any image (owner, 2026-12-23). Below `sm` there is no fade:
  the text sits under the banner, and the fade would hide the picture.
- **A long tag name** wraps inside its chip rather than widening the column.
- **Expanding the bio** never moves the tags (D1).

## Accessibility

- **+N more** is a button with `aria-expanded` and the label "Show N more tags".
- After **Show all N**, focus moves to the first newly shown person.
- Removing a chip moves focus to the next chip's ×, or to `+ Add tag` after the last. The video page gains
  this too, since the code is shared. It is the one change there.
