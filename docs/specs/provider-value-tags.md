# Spec: Tags from provider values (F100)

**Status**: Draft
**Phase**: Phase 3 (curation). Extends [tag governance (F50)](tag-governance-and-video-enrichment.md) and
[person tags (F97)](person-tags.md).
**Owner**: Project owner
**Date**: 2026-12-29
**Jira**: [HOLODEX-707](https://whoiskevinrich.atlassian.net/browse/HOLODEX-707)
**Feature block**: **F100**. The owner says which tag a provider's value stands for, and every person or
video with that value gets the tag.

**Design**: [provider-value-tags-handoff.md](../design/provider-value-tags-handoff.md)
**Architecture**: [entity-relationships.md](../architecture/entity-relationships.md#mapped-tags-keep-their-reasons-in-a-ledger-beside-the-tag-links),
and the file record in [writeback.md](../architecture/writeback.md#tags-written-because-of-a-mapping-are-recorded-per-video-too)

## Problem Statement

Providers describe people and videos in attributes, and the owner organises them with tags. Nothing joins
the two. A provider may say that 42 people are British, but the owner still has to add "british" to each of
them by hand, and again to each person enriched later.

For videos there is a partial route: an attribute used as a source for genres turns each of its values into
a tag. It's all or nothing, it uses the provider's wording, and people have no equivalent.

## Goals

1. The owner decides once that a value means a tag, and never tags for that value by hand again.
2. Only values the owner mapped make tags. Provider wording never enters the tag list on its own.
3. A wrong mapping can be undone completely, leaving no stray tags.
4. The owner's own tagging always wins over a mapping.

## Non-Goals

- **Turning every value of an attribute into a tag.** The owner maps the values that matter.
- **Ranges and calculations**, such as "born before 1960". A mapping matches a value, not a condition.
- **Studios and films.** They don't carry tags.
- **A person's value tagging their videos.** The tag goes on whoever has the value. HOLODEX-685 tracks
  person tags counting toward videos.
- **Changing how genres become tags** (F50 P0-9). To rename a genre's tag, the owner adds an alias or merges.
- **Writing files automatically.** As today, a file changes only when the owner writes it.

## Resolved Decisions (owner, 2026-12-29)

- **RD1. A mapping is one value to one tag.** Values without a mapping do nothing.
- **RD2. People and videos.** This replaces F97's rule that only the owner adds a person's tags.
- **RD3. The tag follows the value.** When the value or the mapping goes away, so does the tag, unless
  something else also put it there.
- **RD4. The owner chooses what happens to existing matches** each time they save a mapping.
- **RD5. A mapping matches the value the page shows**, whichever source it came from. One mapping covers every
  provider, and correcting a wrong value corrects the tag. If two providers use one attribute name for
  different things, a mapping can't tell them apart.
- **RD6. A mapping can match the end of a value**, not only the whole of it (P0-10).

## Definitions

- **Attribute**: a field shown on a person's or video's page that a provider can supply.
- **Mapping**: "for people, when Nationality is British, add the tag british". It belongs to people or to
  videos, never both.
- **Match**: a person or video whose page shows the mapped value for that attribute, or a value with the
  mapped ending (P0-10). A value that a provider sent but the page doesn't show is not a match.
- **Mapped tag**: a tag that is on a person or video because of a mapping.

## User Stories

- As the owner, I want to map "British" to my tag "british", so everyone British is tagged, including
  people I enrich next month.
- As the owner, I want two values to lead to one tag, so "British" and "UK" don't become two tags.
- As the owner, I want to see how many people a mapping will tag before I save it.
- As the owner, I want to delete a wrong mapping and have its tags go with it.
- As the owner, I want to take a mapped tag off one person without the next refresh putting it back.
- As the owner, I want to see why a tag I didn't add is on a person.

## Requirements

### Must-Have (P0)

**P0-1 Map a value to a tag.** The owner starts from an attribute on a person's or video's page and picks a
tag for its value.

- [ ] The owner can pick an existing tag by name or alias, or type a new name. Spelling, the deny-list and
      category names follow the same rules as adding a tag by hand.
- [ ] Several values can lead to the same tag. One value of an attribute leads to one tag.
- [ ] An attribute with several values matches on each value separately.
- [ ] Upper and lower case, and spaces at the ends, don't matter. Otherwise the whole value must match, unless
      the owner chose to match its ending (P0-10).
- [ ] Not offered for long text, images, links, dates, calculated fields, genres, or fields that name
      people, studios or films.
- [ ] Only the owner can see, make or change mappings.

**P0-2 Say what it will do, then ask about existing matches.** Before saving, the owner sees how many people
or videos already match, and chooses:

- **Tag them now** (the default): all of them get the tag, from data Holodex already has. No provider is
  contacted.
- **As each one is refreshed**: nothing changes now. Each match gets the tag the next time its data is read
  again: a provider refresh, a rescan of the video's file, or the owner changing that attribute.

- [ ] People or videos enriched after the mapping is saved get the tag either way.
- [ ] With no existing matches, the choice isn't shown.
- [ ] The count includes only those that would gain the tag, and says how many already have it.
- [ ] When the tag is one that gets saved to files, the owner is told that the next writeback will add it.

**P0-3 The tag follows the value.** A mapped tag comes off when:

- the page no longer shows that value, after a refresh, a rescan, a provider being cleared, the owner choosing
  another source, or the owner's own correction
- the mapping is deleted

- [ ] It works both ways: when the owner corrects a value or picks another source and the page now shows a
      mapped value, the tag is added at once.
- [ ] Deleting a mapping first says how many people or videos lose the tag.
- [ ] A provider that can't be reached changes nothing: the stored value still stands.
- [ ] Pointing a mapping at a different tag offers the P0-2 choice. *Tag them now* swaps the tag on every
      match. *As each one is refreshed* leaves the old tag on each match until then.
- [ ] A tag left on nobody follows the usual 30-day cleanup, unless a mapping still points at it.

**P0-4 A tag stays while any reason for it remains.** The reasons are: the owner added it, the file has it, a
genre gave it, or a mapping gave it.

- [ ] Given a person the owner tagged "british" by hand who also matches a mapping, when the mapping is
      deleted, then the tag stays.
- [ ] Given two mappings that give a person the same tag, when one is deleted, then the tag stays.
- [ ] A tag that Holodex itself wrote to a video's file because of a mapping is not "the file has it". When the
      mapping is deleted, the tag comes off the video, and the next writeback removes it from the file.

**P0-5 The owner's removal sticks.** Removing a mapped tag from one person or video keeps it off there. No
refresh or change to the mapping puts it back.

- [ ] Adding the tag back by hand undoes this, and the tag then counts as the owner's.
- [ ] Everyone else keeps the tag.
- [ ] Merging tags or people keeps the removal. If the owner removed "british" from a person and later merges
      "british" into "uk", mappings don't put "uk" on that person. A person who results from a merge keeps the
      removals of both, unless the owner had added that tag to either by hand.

**P0-6 Mapped tags are ordinary tags.** Search, filters, counts, child tags, smart playlists and file
writeback treat them like any other tag on that person or video. Visitors see no difference.

- [ ] The owner can see that a tag came from a mapping, and which attribute and value it came from.

**P0-7 See every mapping in one place.** The owner area lists all mappings, grouped by people and videos and
then by attribute. Each shows its value, its tag and how many it currently tags. The owner can change or
delete any of them there.

- [ ] A mapping whose value nobody has any more is still listed, with a count of 0.

**P0-8 Mappings survive changes to tags and people.**

- [ ] Renaming a tag, or merging it into another, keeps its mappings. They point at the renamed or
      surviving tag.
- [ ] When two people are merged, mapped tags follow the values the remaining person's page shows. Tags the
      owner added to either are kept, as today (F97 P0-7).
- [ ] Deleting a tag deletes its mappings, and the confirmation says how many.
- [ ] Adding a tag's name to the deny-list stops its mappings from tagging anyone new. The list marks them
      as blocked.

**P0-9 Mapped tags don't keep unused people.** The cleanup of people with no videos spares a person the owner
tagged by hand (F97 P0-7). A mapped tag alone doesn't spare them, or every enriched person would be kept
for good.

**P0-10 Match the end of a value.** Some providers put a place of birth in Nationality, such as "London,
England, United Kingdom". So that the owner doesn't need one mapping per town, a mapping can match every value
that ends with "United Kingdom".

- [ ] Offered when the value has commas. The owner picks the whole value, or an ending made of its last part
      or parts: "United Kingdom", or "England, United Kingdom".
- [ ] An ending matches whole parts between commas, never part of one. "Guinea" matches "Conakry, Guinea" but
      not "Port Moresby, Papua New Guinea".
- [ ] An ending also matches a value that is exactly that text, such as "United Kingdom" alone.
- [ ] When several mappings fit one value, only the most specific applies: the whole value first, then the
      longest ending. With "England, United Kingdom" mapped to "english" and "United Kingdom" to "british",
      someone born in London is tagged only "english". To have them found under "british" too, the owner makes
      it the parent of "english".
- [ ] Adding, changing or deleting a mapping can change which one applies to a value. Tags follow (P0-3), and
      the counts shown before saving or deleting allow for it.
- [ ] The list of mappings shows which ones match an ending.

### Nice-to-Have (P1)

- **P1-1 Map many values at once.** Show all of an attribute's values in the library with their counts, and
  set tags down the list.

### Future Considerations (P2)

- **P2-1** Suggest a mapping when a value has the same name as an existing tag.
- **P2-2** Mappings for ranges, such as decades of birth.

## Changes to Other Specs

These land with this feature:

- **F97**: remove the non-goal "Tags from files or providers". P0-7's "a rescan or a provider refresh never
  changes a person's tags" becomes "never changes the tags the owner added". "Merging two people keeps the tags
  of both" covers only the tags the owner added. The orphan rule gains P0-9.
- **F50**: its removal rule (P0-8b) gains mapped tags.

## Success Metrics

- After a mapping is saved with *Tag them now*, everyone who matches has the tag, except where the owner
  removed it.
- Making a mapping and then deleting it leaves every person's and video's tags exactly as they were.
- No tag the owner added by hand is ever removed by a mapping.

## Open Questions

None.
