# Spec: Always and Suggested person tags (F102)

**Status**: Draft
**Phase**: Phase 3 (curation). Extends [person tags (F97)](person-tags.md) and
[save person tags to files (F98)](person-tag-writeback.md).
**Owner**: Project owner
**Date**: 2026-12-30
**Jira**: [HOLODEX-685](https://whoiskevinrich.atlassian.net/browse/HOLODEX-685)
**Feature block**: **F102**. Each tag on a person is Always or Suggested for the videos they act in. An Always
tag counts as the video's tag. A Suggested one is offered on the video page. The owner can take an Always tag
off one video.

**Design**: [always-suggested-tags-handoff.md](../design/always-suggested-tags-handoff.md)
**Architecture**: [entity-relationships.md](../architecture/entity-relationships.md#a-videos-full-tag-set-is-a-view-over-its-own-tags-and-its-actors-always-tags)
and [writeback.md](../architecture/writeback.md#tags-written-because-of-an-actor-are-recorded-per-video-and-never-linked-from-the-file)

## Problem Statement

A person's tags say nothing about their videos, so searching for "british" misses the videos of a British actor
unless the owner tags each one. Some traits, such as "british", hold in every video. Others, such as "brown
hair", are true of the person but not in every video, so applying them everywhere would be wrong.

## Goals

1. A trait that always holds is set once, on the person, and finds all their videos.
2. A trait that usually holds takes one click per video, and does nothing until then.
3. One wrong video can be corrected without changing the person.
4. Every tag's count matches the videos listed for it.
5. Upgrading changes no file and no pending write.

## Non-Goals

- **Choosing Always or Suggested on a provider value mapping.** A mapped tag starts as Suggested like any other.
- **Changing many people's tags at once.**
- **Credits other than actors.** A director's tags don't reach the video, as in F98.
- **Studios and films.** They carry no tags of their own.

## Resolved Decisions (owner, 2026-12-30)

- **RD1. An Always tag counts everywhere**: search, filters, tag counts and smart playlists. Taking it off a video
  takes that video out of all of them.
- **RD2. Person tags are Suggested**, existing and new, those from mappings included. The one exception is the
  upgrade rule (P0-9).
- **RD3. Two labelled groups on the person's page**, with a menu on each tag to move it.

## Definitions

- **Own tag**: a tag on the video itself, whether the owner, the file or a provider put it there.
- **Always tag**: a tag set to Always on a person. It is on every video they act in, except where taken off.
- **Suggested tag**: a tag set to Suggested on a person.
- **Taken off**: the owner said this tag isn't on this video. It covers the video and the tag, not the actor.

## User Stories

- As the owner, I want "british" on Mara Ellison to find all Mara's videos, so that I tag once.
- As the owner, I want "brown hair" offered on each of their videos, so that I add it only where it fits.
- As the owner, I want to take "brown hair" off the one video with a wig, and keep it on the others.
- As the owner, I want to undo that when I took off the wrong one.
- As a visitor, I want the tags on a video to match what I searched for.

## Requirements

### Must-Have (P0)

**P0-1 Each person tag is Always or Suggested.**

- [ ] A tag added by hand or by a mapping starts as Suggested.
- [ ] The owner can move it either way at any time, wherever it came from. It takes effect on all of the person's
      videos at once and writes no files.
- [ ] Moving it doesn't change who added it: a mapped tag still follows its value.
- [ ] Adding a tag the person already has leaves its setting alone.
- [ ] A tag that leaves the person and comes back later is Suggested again.
- [ ] Only the owner sees or changes the setting. A visitor sees the person's tags in one list, as before.

**P0-2 An Always tag is on the videos the person acts in.**

- [ ] It applies to every video where they are credited as an actor, including one the owner added them to. It
      goes when the credit goes.
- [ ] A person credited only in another role, such as director, gives the video nothing.
- [ ] If one actor has the tag as Always and another as Suggested, Always wins.
- [ ] A tag that is both the video's own and an actor's Always tag counts once.

**P0-3 It counts everywhere.** With "british" Always on an actor, and not taken off the video:

- [ ] `tag:british`, a bare `british`, a star pattern, the tag filter, a category that holds it and any smart
      playlist using them find the video. `-tag:british` leaves it out.
- [ ] A search or filter on a parent tag finds it too, as with an own tag.
- [ ] The tag's video count includes it wherever that count shows: the Tags page and its sort, the tag's page,
      search, suggestions, merge and duplicate prompts, the library totals, and the list AI tools read.
- [ ] The count is the number of videos that have the tag itself. Opening the tag lists those videos, plus the
      ones with a child tag, as today.
- [ ] The owner's "missing" and "in trash" notes beside a count include such videos.
- [ ] The tag's page lists films with such a video, a film's page lists the tag, and "More with" can use it.
- [ ] `person:(tag:british)` still asks about the person, whatever the setting.

**P0-4 A Suggested tag does nothing until added.**

- [ ] It changes no search, count, playlist or file.
- [ ] The owner sees it on the video's page, with the actor it comes from, and can add it or dismiss it.
- [ ] Adding makes it the video's own. It stays if the person later loses the tag or leaves the video.
- [ ] Dismissing takes it off this video only (P0-5), for every actor who has it.
- [ ] It isn't offered when the video already has the tag, when it was taken off, or when it is on the deny-list.

**P0-5 The owner can take a tag off one video.**

- [ ] It works the same for an own tag, an Always tag and a tag that is both. The tag leaves the video at once, and
      its other videos keep it.
- [ ] It then stays off: a rescan, a refresh, an enrichment or a new actor with the tag doesn't put it back.
- [ ] It also holds if the person's setting changes. A dismissed suggestion that becomes Always stays off, and an
      Always tag that was taken off isn't suggested later.
- [ ] Only that exact tag is taken off. If an actor has a child of it as Always, the child stays, and searching
      for the parent still finds the video.
- [ ] A removal made before this feature shipped doesn't hold back an actor's Always tag.

**P0-6 It can be undone.**

- [ ] The owner sees each tag taken off that an actor on the video has as Always, with that actor's name, and can
      put it back.
- [ ] Putting it back returns the actor's tag. It doesn't make it the video's own.
- [ ] Adding the tag by hand also undoes the removal, and makes it the video's own. This is how a dismissed
      suggestion comes back.

**P0-7 Files follow the video.** This is F98 with the setting added.

- [ ] Only Always tags are saved to files, and only those whose actor switch is on. Parents are saved by their own
      switch, as in F98.
- [ ] A tag taken off a video comes off its file on the next writeback, along with parents that were there only
      because of it.
- [ ] Moving a tag to Suggested does the same for all of the person's videos.
- [ ] Moving a tag to Always, or putting it back, makes those files something to write. Nothing is written until
      the owner does.
- [ ] A saved tag never becomes the video's own (F98 P0-3).

**P0-8 The setting and the removals survive.**

- [ ] Renaming a tag, or a person, changes neither.
- [ ] Merging two people: a tag that was Always on either is Always on the one who remains.
- [ ] Merging two tags: whoever had either as Always has the remaining one as Always. A video that either was taken
      off keeps the remaining one off, unless it is the video's own.
- [ ] Renaming or moving a file keeps its removals. A trim saved as an edition starts with its source's.
- [ ] Keeping one of two duplicates adds the trashed copy's removals to the kept copy. A tag that is the kept
      copy's own stays.
- [ ] Deleting a tag, person or video deletes what was set on it.

**P0-9 Upgrading changes no file and no pending write.** A person's tag becomes Always if its actor switch is on, or
if any of its parent tags has the actor switch on. All other person tags become Suggested.

- [ ] For every video, what the next writeback would write is the same before and after the upgrade.
- [ ] Given "british" with the switch off, its parent "european" with the switch on, and an actor with "british":
      after the upgrade "british" is Always, and "european" is still saved to the file.
- [ ] Those tags now count on these people's videos (P0-3). No other search or count changes.

**P0-10 Visitors.**

- [ ] A visitor sees Always tags among a video's tags, with nothing that sets them apart.
- [ ] A visitor is never sent suggestions, removals, the setting, or which actor a video's tag comes from.

**P0-11 What stays about the video's own tags.**

- [ ] Completeness scores only own tags.
- [ ] Changing a person's tag doesn't move their videos in the Updated order. Adding a tag to one video, taking it
      off or putting it back does, as a tag edit does today.
- [ ] The tag count on a person is still a count of people who have the tag, whatever its setting.

**P0-12 It stays fast.** On the large stress library, each of these takes at most twice its time before the feature,
or under 100 ms: the Tags page, a tag's page, a tag filter, a tag search and a video's page.

### Nice-to-Have (P1)

- **P1-1** When moving a tag to Always, say how many videos it reaches.

### Future Considerations (P2)

- **P2-1** A default setting on a provider value mapping.
- **P2-2** Changing the setting for several people at once.

## Example

Mara Ellison acts in 14 videos and has "british" and "brown hair", both Suggested.

1. The owner moves "british" to Always. `tag:british` finds all 14, and its count rises by 14.
2. One video is dubbed, so the owner takes "british" off there. The count is now 13 of Mara's, and that video lists
   "british" as not on it.
3. On another, the owner adds the suggested "brown hair". It is now that video's own tag.
4. The owner takes "brown hair" off Mara Ellison. The other videos stop suggesting it. The one in step 3 keeps it.

## Changes to Other Specs

These are made with this spec: [F97](person-tags.md) (Non-Goals, RD2, P0-6), [F98](person-tag-writeback.md)
(Non-Goals, RD3, P0-1, P0-5, P0-6), [F100](provider-value-tags.md) (Non-Goals, P0-2),
[F87](query-language.md) (the `tag` condition, P0-15, RD11) and
[duplicate videos](duplicate-videos.md) (P0-5).

## Success Metrics

- For every tag in the library, its count equals the videos that have the tag itself.
- A comparison of every video's next write before and after upgrading finds no difference.
- No removal is lost to a rescan, a merge, a move, a trim or a duplicate.

## Open Questions

None.
