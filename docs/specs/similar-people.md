# Spec: Similar people (F99)

**Status**: Draft
**Phase**: Phase 3 (curation)
**Owner**: Project owner
**Date**: 2026-12-26
**Jira**: [HOLODEX-696](https://whoiskevinrich.atlassian.net/browse/HOLODEX-696)
**Feature block**: **F99**. The owner links people who are alike, and each person's page shows a
"Similar to <name>" row of the people linked to them.

## Problem Statement

Someone who likes one person's videos has no way to get from that person to others like them. The owner
often knows who those people are, but has nowhere to record it. A shared [tag](person-tags.md) says two
people have a trait in common, not that someone who likes one would like the other.

## Goals

1. From a person's page, a viewer can reach similar people in one click.
2. The owner can add or remove a similar person without leaving the page.
3. A link the owner made is never lost or changed by anything but the owner.

## Non-Goals

- **Suggested people**, such as people who share tags. Accepting a suggestion would make the same link, so
  this can be added later (P2-1).
- **Automatic links**, worked out from tags, videos or anything else. People who appear in the same videos
  worked together, which doesn't make them alike.
- **Similar people from a provider or a file.** Links are never written to files either.
- **A reason, a strength or a kind of link.** Two people are linked or they aren't.
- **Similar videos, films, studios or tags.**

## Resolved Decisions

Owner, 2026-12-26:

- **RD1. Links only.** Every link is made by the owner.

Defaults the owner accepted on 2026-12-26 when asking for this spec:

- **RD2. Anyone can be linked**, not only actors.
- **RD3. The row sits at the bottom of the person's page, beside Films.**
- **RD4. The row is in name order**, as a person's tags are.
- **RD5. A link goes both ways, and links don't chain.** Linking A to B and B to C says nothing about A and C.
- **RD6. Everyone sees the row; only the owner changes it.**

## User Stories

- As a viewer, I want to see people similar to this one so that I can find more I'd like.
- As the owner, I want to link two people once and see it on both their pages.
- As the owner, I want to remove a link that no longer fits.

## Requirements

### Must-Have (P0)

**P0-1 Add a similar person.** On a person's page, the owner searches for another person and links them.

- [ ] Search finds people by any of their names, as other people searches do.
- [ ] Only people already in the library can be linked. Nothing here creates a person.
- [ ] A person can't be linked to themselves, and the search doesn't offer them.
- [ ] The search shows who is already linked. Linking them again changes nothing.
- [ ] The owner can link several people in a row without starting again.
- [ ] If a link can't be saved, the page says so and the row is unchanged.

**P0-2 A link shows on both pages.** After A is linked to B, B is in A's row and A is in B's row.

**P0-3 Remove a similar person.** The owner can remove a link from either person's page, and it goes from
both. The people themselves are unchanged.

**P0-4 Show the row.** The row is headed "Similar to <name>", using the name the page shows.

- [ ] Each person shows their picture and name, and opens their page.
- [ ] People are in name order.
- [ ] Everyone linked is reachable, however many there are.
- [ ] A person the People list hides, because none of their videos can be watched, is hidden here too, for
      everyone. The link is kept, and they return when they have a video to watch.
- [ ] With nobody to show, visitors see no row at all. The owner sees a way to add someone.

**P0-5 Only the owner can change links.** Visitors see no add or remove controls, and a visitor's attempt to
change a link is refused.

**P0-6 Links survive.**

- [ ] A rescan, a provider refresh or a rename never changes a link.
- [ ] Merging two people keeps the links of both, once each. If the two were linked to each other, that
      link goes.
- [ ] A linked person is never deleted by the 30-day cleanup of people with no videos.
- [ ] When a person is deleted, their links go with them.

**P0-7 Nothing else changes.** Adding or removing a link leaves every search result, count, completeness
score and file as it was.

### Future Considerations (P2)

- **P2-1** Suggest people to link, for example by shared tags, with a way to dismiss a suggestion
  (HOLODEX-697).

## Success Metrics

- A link shows on both pages after one action.
- No link is ever lost to a rescan, a refresh, a merge or a cleanup.
- Every P0-7 check gives identical results before and after linking two people.

## Open Questions

None that block the design. The design decides how the row looks beside Films when a person has both, and
how the owner removes someone.
