# Spec: Save person tags to files (F98)

**Status**: Draft
**Phase**: Phase 3 (curation). Extends [person tags (F97)](person-tags.md) and
[tag writeback exclusion](tag-writeback-exclusion.md).
**Owner**: Project owner
**Date**: 2026-12-25
**Jira**: [HOLODEX-690](https://whoiskevinrich.atlassian.net/browse/HOLODEX-690)
**Feature block**: **F98**. The owner chooses, tag by tag, whether a person's tag is saved to the files
of the videos that person acts in. Only a tag that is Always on the person is saved
([F102](always-suggested-tags.md)).

**Design**: [person-tag-writeback-handoff.md](../design/person-tag-writeback-handoff.md)

## Problem Statement

A person's tags live only in Holodex. Some, such as "british", are worth having on the video files, where
other players and tools can use them. Others, such as "blonde", are only useful inside Holodex. Today none
can be saved, short of tagging every video by hand.

## Goals

1. The owner decides once per tag, and the decision covers every person who has it as Always.
2. No file gains a tag from a person until the owner turns that tag on.
3. Turning a tag off, or taking it off a person, lets the next writeback remove it from the file.
4. Saving a tag to a file never turns it into the video's own tag.

## Non-Goals

- **Videos matching a person's tag in Holodex.** [F102](always-suggested-tags.md) owns it.
- **A file choice per person or per video.** The switch is per tag. Setting a tag to Suggested on one person, or
  taking it off one video, keeps it out of those files because it is no longer on those videos.
- **Credits other than actors.** A director's tags are never saved.
- **Writing files automatically.** As today, a file changes only when the owner writes it.
- **Telling a person's tags apart in other tools.** In the file they sit with the video's own tags,
  unmarked.

## Resolved Decisions (owner, 2026-12-25)

- **RD1. File writeback becomes two independent switches.** One saves the tag when the video has it, the
  other when an actor does. Neither overrides the other. The actor switch is off by default, so no tag
  already on a person is saved until the owner asks.
- **RD2. Saved with the video's own tags,** so other players and tools show them.
- **RD3. The switch is about files only** (changed 2026-12-30). Whether the tag counts on the video inside Holodex is
  the Always setting's job ([F102](always-suggested-tags.md)). Either way it never becomes the video's own.
- **RD4. Actors only.**

## Definitions

- **Own tag**: a tag on the video itself, whether the owner, the file or a provider put it there.
- **Saved person tag**: a tag that should be on the video's file because of its actors. An actor on the
  video has the tag or one of its child tags as Always, that tag wasn't taken off the video, and the saved tag's
  actor switch is on (P0-1).

## User Stories

- As the owner, I want to save "british" but not "blonde", so my files carry only the traits I choose.
- As the owner, I want nothing to change in my files until I ask.
- As the owner, I want to see that a tag on a file came from a person, so I know where to change it.
- As the owner, I want to stop saving a tag and have it come off the files it was saved to.

## Requirements

### Must-Have (P0)

**P0-1 Two File writeback switches on each tag.** The tag's page asks when to save the tag to a video's
file, and names the tag in both answers:

> **File writeback**
> Save "british" to a video's file:
> - when the video is tagged "british" (the **video switch**)
> - when "british" comes from one of its actors (the **actor switch**)

The tag is saved if either switch that is on applies to the video:

| Video switch | Actor switch | Saved to the files of |
|---|---|---|
| On | Off | videos with the tag, as today |
| On | On | videos with the tag, and videos with an actor who has it as Always |
| Off | On | only videos with an actor who has it as Always |
| Off | Off | no videos |

- [ ] The video switch is today's File writeback switch. Every tag keeps its current setting.
- [ ] The actor switch is off for every existing and every new tag.
- [ ] Either can be changed whatever the other is set to. Changing one never changes the other.
- [ ] With the video switch off and the actor switch on, a video that has the tag itself still gets it if
      one of its actors has it as Always too.
- [ ] Changing either writes no files.
- [ ] Each tag follows its own switches, parents included. With the actor switch on for "british" and off
      for its parent "european", only "british" is saved from an actor.
- [ ] The existing actions that turn writeback on or off for several tags change only the video switch, and
      say so.
- [ ] Only the owner sees or changes them.
- [ ] Merging two tags keeps the surviving tag's settings.

**P0-2 A writeback saves the tags.** Writing a video's tags writes its own tags, as today, plus its saved
person tags.

- [ ] A tag that is both the video's own and a person's is written once.
- [ ] Two actors with the same tag write it once.
- [ ] Every actor on the video counts, including one the owner added. An actor the owner removed doesn't.
- [ ] A video with no tags of its own still gets its saved person tags.
- [ ] Undoing a writeback restores the file's earlier tags.

**P0-3 A saved person tag never becomes the video's own.** Holodex reads a file's tags back after each
write, and on every rescan. It remembers which tags it wrote only because of a person.

- [ ] After a write, a rescan, a refresh or a provider enrichment, the video's own tags are the same as
      before.
- [ ] This still holds if the person loses the tag, or the actor switch is turned off, before the file is
      next written.
- [ ] It still holds after a writeback is undone, and after the file is renamed or moved.
- [ ] A tag that was already the video's own stays its own when an actor also has it.
- [ ] A tag that another tool put on the file is still read as the video's own, as today.

**P0-4 A tag that is no longer saved comes off.** The next time the video's tags are written, a tag saved
from a person is removed if any of these happened. It stays if it is also the video's own tag and the
video switch is on.

- [ ] The tag was taken off the person, or moved to Suggested.
- [ ] The tag was taken off the video.
- [ ] The person was removed from the video's actors.
- [ ] The actor switch was turned off.
- [ ] The tag was deleted.

**P0-5 The switch changes nothing else about videos.** After the actor switch is turned on or off, and after the
files are written:

- [ ] `tag:` search, the tag filter and smart playlists return the same videos.
- [ ] Tag video counts are the same.
- [ ] Video completeness scores are the same.
- [ ] `person:(tag:british)` still finds videos as it did.

**P0-6 The owner sees where a tag comes from.**

- [ ] The video page shows whether each tag from an actor is on the file yet, and names the actors it comes from.
- [ ] Each tag is listed once. An Always tag is among the video's tags, and one taken off is with the others taken
      off ([F102](always-suggested-tags.md)). What is left is listed apart: a parent saved through a child tag, and
      a tag still on the file that no actor saves any more.
- [ ] Hovering anywhere on a tag says where it came from, then whether it is on the file:
      - "From the media file"
      - "From Mara Ellison, an actor", naming every actor it comes from
      - "From provider-1", with the provider's name
      - "Set in Holodex", for any other tag of the video's own
      - both sources, when it is the video's own and also saved from an actor
- [ ] For any tag that will be added to the file on the next writeback, the hover text says
      "Pending file write". So does the line beside a tag saved from an actor.
- [ ] The same text shows on keyboard focus and is read by screen readers.
- [ ] A tag still on the file that is no longer saved shows that the next writeback removes it. Its hover
      text says it came from an actor.
- [ ] Tags listed apart can't be removed on the video page. Each links to its tag.
- [ ] The writeback dialog includes them in what will be written, marked as coming from a person.
- [ ] A video whose saved person tags differ from its file shows as having something to write.
- [ ] Visitors don't see the tags listed apart, or any tag's file status or source.

**P0-7 Sync covers people's videos.** "Sync writeback now" on a tag also writes:

- [ ] videos with an actor whose tags save it, and
- [ ] videos whose file still has it from a person, so turning the actor switch off and syncing
      cleans up.
- [ ] Each video is written once. The count shown before confirming includes them all.
- [ ] It is available for a tag used only by people.

### Nice-to-Have (P1)

- **P1-1** Turn the actor switch on or off for several selected tags on the Tags page.
- **P1-2** On a person's page, the owner sees which of their tags are saved to files.

## Example

Actor One has "british" and "blonde", both Always. The actor switch is on for "british" only. Their video has one
tag of its own, "heist".

1. The owner writes the video. The file has "heist" and "british".
2. After a rescan, the video's own tag is still only "heist". `tag:british` finds the video because of Actor One.
3. The owner takes "british" off Actor One. The video page says the next writeback removes it.
4. The owner writes the video again. The file has only "heist".

## Known Limits

- Holodex's record of which tags came from people isn't in the file. A new library that scans these files
  reads "british" as the video's own tag.
- If another tool also adds "british" to a file after Holodex saved it from a person, Holodex can't tell
  the two apart. It treats the tag as the person's.
- Undoing the first writeback of a file that had no tags leaves the saved tags on it, as it does for any tag
  today (HOLODEX-495). They still don't become the video's own.

## Success Metrics

- Every P0-5 check gives identical results before and after a tag is saved.
- Turning a tag's actor switch off and syncing leaves none of its person-saved copies on any file.
- Upgrading changes no file and no pending write.

## Open Questions

- **Design, settled**: where saved person tags sit on the video page is in the
  [design handoff](../design/person-tag-writeback-handoff.md).
- **Engineering, settled**: how Holodex remembers which file tags came from people (P0-3) is in
  [writeback.md](../architecture/writeback.md#tags-written-because-of-an-actor-are-recorded-per-video-and-never-linked-from-the-file).
