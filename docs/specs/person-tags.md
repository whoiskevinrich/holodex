# Spec: Person tags (F97)

**Status**: Draft
**Phase**: Phase 3 (curation). Extends [tag governance (F50)](tag-governance-and-video-enrichment.md),
which reserved this as P2-1.
**Owner**: Project owner
**Date**: 2026-12-23
**Jira**: [HOLODEX-39](https://whoiskevinrich.atlassian.net/browse/HOLODEX-39)
**Feature block**: **F97**. A person carries tags of their own, from the same tag vocabulary as videos.
The owner adds and removes them on the person's page, and a tag's page shows the people who have it.
[F100](provider-value-tags.md) also adds them from values the owner mapped, and [F102](always-suggested-tags.md)
says when one counts on the person's videos.

**Design**: [person-tags-handoff.md](../design/person-tags-handoff.md)
**Architecture**: [entity-relationships.md](../architecture/entity-relationships.md), "Person tags are
their own join"

## Problem Statement

The owner can describe a video with tags but not a person. Something true of the person, such as
"comedian", has nowhere to live: tagging their videos says something else, and has to be repeated on
every one. There is also no way to see everyone who shares a trait.

## Goals

1. The owner can add or remove a person's tag without leaving the person's page.
2. A tag's page answers "who has this tag?"
3. A tag means the same thing on a person and on a video: one name, one set of aliases, one page.
4. Adding or removing a person's tag changes nothing about their videos, unless the owner has set it to Always
   ([F102](always-suggested-tags.md)).

## Non-Goals

- **How a person's tag reaches their videos.** [F102](always-suggested-tags.md) owns it.
- **Finding people or videos by a person's tag.** The query language owns it:
  [F87 P0-15 and P0-16](query-language.md).
- **Tagging many people at once.** The owner tags one person at a time.
- **Tags on studios or films.**

## Resolved Decisions (owner, 2026-12-23)

- **RD1. One vocabulary.** Restates F50 RD1: there is no separate list of person tags.
- **RD2. No effect on videos until the owner says so** (changed 2026-12-30). A tag starts as Suggested, which
  changes nothing. Setting it to Always puts it on the person's videos ([F102](always-suggested-tags.md)), and
  [F98](person-tag-writeback.md) saves chosen ones to files.
- **RD3. Visitors see a person's tags**, read-only, as they do a video's.

## User Stories

- As the owner, I want to tag a person so that a trait is recorded once, not on every video.
- As the owner, I want to remove a tag that no longer fits.
- As a visitor, I want to open a tag and see its people.
- As the owner, I want to know what a tag is used for before I delete or merge it.

## Requirements

### Must-Have (P0)

**P0-1 Add a tag to a person.** The owner types a name on the person's page.

- [ ] A name or alias of an existing tag adds that tag. Any other name creates a tag.
- [ ] Spelling follows the same rules as a video's tags.
- [ ] A name on the deny-list is refused, and the page says why. So is a name already used by a category.
- [ ] Adding a tag the person already has changes nothing.
- [ ] A new tag that looks like an existing one is still added, and the owner is offered the existing one
      instead.

**P0-2 Remove a tag from a person.** Removing it leaves the tag itself, and any videos it is on, alone.

**P0-3 Show a person's tags.** Everyone sees them on the person's page, in name order. Each links to the
tag's page. Only the owner can change them.

**P0-4 Show a tag's people.** The tag's page lists its people in name order and counts them.

- [ ] People with a child tag are included, as videos with a child tag already are.
- [ ] A person the People list hides, because none of their videos can be watched, is hidden here too.
- [ ] A tag with no people to show has no People section.

**P0-5 A tag used only by people doesn't look unused.** Wherever a tag shows a count of 0 videos and has
people, the people are counted beside it: "0 · 3 people". This is for everyone, not only the owner. The
number counts people who have that exact tag, as the video count beside it does.

- [ ] People the People list hides aren't counted. A tag held only by hidden people shows a plain 0, and the
      owner still sees them counted when deleting it (P0-8).
- [ ] The tag list that AI tools read gives the people count for every tag, 0 included.

**P0-6 A Suggested tag changes nothing about videos.** After a person tag is added, or a Suggested one is removed:

- [ ] `tag:` search, the tag filter and smart playlists return the same videos.
- [ ] Every tag's video count is the same, and so is the sort by count.
- [ ] Tags written to files are the same.
- [ ] No video's completeness is worked out again. This holds for an Always tag too.

**P0-7 Person tags survive.**

- [ ] A tag on any person counts as used, so the 30-day cleanup of unused tags never deletes it. When its
      last video and last person are gone, the 30 days start.
- [ ] A person the owner tagged is never deleted by the cleanup of people with no videos. A tag that only
      a mapping gave them doesn't spare them ([F100 P0-9](provider-value-tags.md)).
- [ ] Merging two people keeps the tags the owner added to either, once each. Mapped tags follow
      [F100 P0-8](provider-value-tags.md).
- [ ] Merging two tags moves the people too, once each.
- [ ] A rescan or a provider refresh never changes the tags the owner added.

**P0-8 Deleting a tag names its people.** The confirmation says how many people it comes off, along with
the videos. That number includes people the People list hides.

### Future Considerations (P2)

- **P2-1** Tags on the person hover card.

## Success Metrics

- Every P0-6 check gives identical results before and after tagging a person.
- No tag the owner added to a person is ever lost to a rescan, a merge or a cleanup.

## Open Questions

None.
