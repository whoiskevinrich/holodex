# Spec: Tags from provider values (F100)

**Status**: Draft
**Phase**: Phase 3 (curation). Extends [tag governance (F50)](tag-governance-and-video-enrichment.md) and
[person tags (F97)](person-tags.md).
**Owner**: Project owner
**Date**: 2026-12-29 · updated 2026-12-30 (several tags per mapping)
**Jira**: [HOLODEX-707](https://whoiskevinrich.atlassian.net/browse/HOLODEX-707),
[HOLODEX-709](https://whoiskevinrich.atlassian.net/browse/HOLODEX-709) (several tags per mapping)
**Feature block**: **F100**. The owner says which tags a provider's value stands for, and every person
with that value gets them.

**Design**: [provider-value-tags-handoff.md](../design/provider-value-tags-handoff.md)
**Architecture**: [entity-relationships.md](../architecture/entity-relationships.md#mapped-tags-keep-their-reasons-in-a-ledger-beside-the-tag-links)

## Problem Statement

Providers describe people in attributes, and the owner organises them with tags. Nothing joins the two. A
provider may say that 42 people are British, but the owner still has to add "british" to each of
them by hand, and again to each person enriched later.

Videos already have a route: genres become tags, and an alias or a merge turns the provider's wording into
the owner's. People have no equivalent.

## Goals

1. The owner decides once which tags a value means, and never tags for that value by hand again.
2. Only values the owner mapped make tags. Provider wording never enters the tag list on its own.
3. A wrong mapping can be undone completely, leaving no stray tags.
4. The owner's own tagging always wins over a mapping.

## Non-Goals

- **Turning every value of an attribute into a tag.** The owner maps the values that matter.
- **Ranges and calculations**, such as "born before 1960". A mapping matches a value, not a condition. Tags from
  calculated values are a separate feature (HOLODEX-711).
- **Matching part of a value** other than its ending (P0-10). Two free-text values that share a word need two
  mappings.
- **Videos.** An alias or a merge already leads a genre's value to the owner's tag (F50 P0-9).
- **Studios and films.** They don't carry tags.
- **A person's value tagging their videos.** The tag goes on the person as Suggested, so a mapping never tags a
  video or changes a file by itself. The owner can set it to Always on each person
  ([F102](always-suggested-tags.md)).
- **Changing how genres become tags** (F50 P0-9).
- **Writing files automatically.** As today, a file changes only when the owner writes it.

## Resolved Decisions (owner, 2026-12-29; RD1 and RD7 2026-12-30)

- **RD1. A mapping is one value to one or more tags.** Nationality "British" can give both `british` and
  `european`. Each tag comes and goes by itself (P0-11). Values without a mapping do nothing.
- **RD2. People only.** This replaces F97's rule that only the owner adds a person's tags. Videos keep
  genres, aliases and merges.
- **RD3. The tag follows the value.** When the value or the mapping goes away, so does the tag, unless
  something else also put it there.
- **RD4. The owner chooses what happens to existing matches** each time they save a mapping.
- **RD5. A mapping matches the value the page shows**, whichever source it came from. One mapping covers every
  provider, and correcting a wrong value corrects the tag. If two providers use one attribute name for
  different things, a mapping can't tell them apart.
- **RD6. A mapping can match the end of a value**, not only the whole of it (P0-10).
- **RD7. Only the most specific mapping applies to a value.** Tags from two mappings that fit one value don't
  add up. An attribute with several values gets the tags of each value's own mapping.

## Definitions

- **Attribute**: a field shown on a person's page that a provider can supply.
- **Mapping**: "when a person's Nationality is British, add the tags british and european".
- **Match**: a person whose page shows the mapped value for that attribute, or a value with the
  mapped ending (P0-10). A value that a provider sent but the page doesn't show is not a match.
- **Mapped tag**: a tag that is on a person because of a mapping.
- **Waiting**: a match whose tags the owner chose to change only when that person is next refreshed (P0-2).

## User Stories

- As the owner, I want to map "British" to my tag "british", so everyone British is tagged, including
  people I enrich next month.
- As the owner, I want one value to add several tags, so "British" gives both "british" and "european".
- As the owner, I want to add a tag to a mapping, or take one off, without disturbing its other tags.
- As the owner, I want two values to lead to one tag, so "British" and "UK" don't become two tags.
- As the owner, I want to see how many people a mapping will tag before I save it.
- As the owner, I want to delete a wrong mapping and have its tags go with it.
- As the owner, I want to take a mapped tag off one person without the next refresh putting it back.
- As the owner, I want to see why a tag I didn't add is on a person.

## Requirements

### Must-Have (P0)

**P0-1 Map a value to tags.** The owner starts from an attribute on a person's page and picks one or more tags
for its value.

- [x] The owner can pick an existing tag by name or alias, or type a new name. Spelling, the deny-list and
      category names follow the same rules as adding a tag by hand.
- [x] A mapping has at least one tag, and no upper limit. The same tag picked twice, by name or alias, counts
      once.
- [x] Several values can lead to the same tag.
- [x] If one picked name is refused, the owner is told which, and nothing is saved until it is corrected.
- [x] An attribute with several values matches on each value separately.
- [x] Upper and lower case, and spaces at the ends, don't matter. Otherwise the whole value must match, unless
      the owner chose to match its ending (P0-10).
- [x] Not offered for long text, images, links, dates, calculated fields, or fields that name
      people, studios or films.
- [x] Only the owner can see, make or change mappings.

**P0-2 Say what it will do, then ask about existing matches.** Before saving, the owner sees how many people
already match, and what the save does to them for each tag it adds or removes. Then the owner chooses:

- **Now** (the default): every match changes at once, from data Holodex already has. No provider is contacted.
- **As each one is refreshed**: nothing changes now. Each match changes the next time its data is read again: a
  provider refresh, or the owner changing that attribute.

- [x] The choice is asked once per save, and covers every tag added or removed in that save and no other.
- [x] People enriched after the mapping is saved get all its tags either way.
- [x] When nobody would gain or lose a tag, the choice isn't shown.
- [x] For an added tag, the count includes only those who would gain it, and says how many already have it. For a
      removed tag, it includes only those who would lose it, and says how many keep it and why.
- [x] When the mapping takes people over from a less specific one, the owner also sees how many lose that one's tags.
- [ ] Saving a mapping never says that files will change, because the tags it adds are Suggested. When it removes a
      tag that is Always on some people, that tag leaves their videos and files as any other does.

**P0-3 The tags follow the value.** A mapped tag comes off when:

- the page no longer shows that value, after a refresh, a provider being cleared, the owner choosing another
  source, or the owner's own correction
- the owner takes that tag off the mapping (P0-11)
- the mapping is deleted

- [x] It works both ways: when the owner corrects a value or picks another source and the page now shows a
      mapped value, all the mapping's tags are added at once.
- [x] Deleting a mapping first says how many people lose each tag. It takes effect at once for all of them, those
      still waiting included.
- [x] A provider that can't be reached changes nothing: the stored value still stands.
- [x] A tag left on nobody follows the usual 30-day cleanup, unless a mapping still points at it.

**P0-4 A tag stays while any reason for it remains.** The reasons are: the owner added it, or a
mapping gave it.

- [x] Given a person the owner tagged "british" by hand who also matches a mapping, when the mapping is
      deleted, then the tag stays.
- [x] Given two mappings that give a person the same tag, when one is deleted or that tag is taken off it, then the
      tag stays.
- [x] A mapped tag that reached a video's file through one of its actors follows the same rule as any other
      actor's tag: it never becomes the video's own, and the next writeback after it comes off the person
      removes it from the file.

**P0-5 The owner's removal sticks.** Removing a mapped tag from one person keeps it off there. No
refresh or change to the mapping puts it back, and the mapping's other tags stay on that person.

- [x] Adding the tag back by hand undoes this, and the tag then counts as the owner's.
- [x] Everyone else keeps the tag.
- [x] Taking the tag off the mapping and adding it again later doesn't put it back on that person.
- [x] Merging tags or people keeps the removal. If the owner removed "british" from a person and later merges
      "british" into "uk", mappings don't put "uk" on that person. If one had already given them "uk", it comes off.
      A person who results from a merge keeps the removals of both, unless the owner had added that tag to either
      by hand.

**P0-6 Mapped tags are ordinary tags.** Search, filters, counts, child tags, smart playlists and file
writeback treat them like any other tag on that person. Visitors see no difference.

- [x] The owner can see that a tag came from a mapping, and which attribute and value it came from.

**P0-7 See every mapping in one place.** The owner area lists all mappings, grouped by
attribute. Each shows its value, all its tags and how many people have at least one of them because of it. The
owner can change or delete any of them there.

- [x] A mapping whose value nobody has any more is still listed, with a count of 0.

**P0-8 Mappings survive changes to tags and people.**

- [x] Renaming a tag, or merging it into another, keeps its mappings. They give the renamed or surviving tag, and
      their other tags are untouched.
- [x] When two tags of one mapping are merged, the mapping gives the surviving tag once. Whoever had either one
      because of the mapping has the surviving tag at once, even if they were waiting for it, unless P0-5 keeps it
      off them.
- [x] When two people are merged, mapped tags follow the values the remaining person's page shows. Tags the
      owner added to either are kept, as today (F97 P0-7).
- [x] Deleting a tag takes it out of its mappings, and their other tags stay on everyone. A mapping that had no
      other tag is deleted. The confirmation says how many of each.
- [x] Adding a tag's name to the deny-list stops mappings from giving that tag to anyone new. Their other tags go on
      as before. The list marks which tag is blocked. Lifting the denial gives the tag to the matches it skipped.
      A match waiting for a blocked tag goes on waiting. If the mapping has nothing else to give that person, a
      refresh leaves the tags they have, so a swap to a blocked tag never leaves them with neither.
- [x] A mapping with a blocked tag can still be changed: the owner can add and remove other tags, or remove the
      blocked one.

**P0-9 Mapped tags don't keep unused people.** The cleanup of people with no videos spares a person the owner
tagged by hand (F97 P0-7). A mapped tag alone doesn't spare them, or every enriched person would be kept
for good.

**P0-10 Match the end of a value.** Some providers put a place of birth in Nationality, such as "London,
England, United Kingdom". So that the owner doesn't need one mapping per town, a mapping can match every value
that ends with "United Kingdom".

- [x] Offered when the value has commas. The owner picks the whole value, or an ending made of its last part
      or parts: "United Kingdom", or "England, United Kingdom".
- [x] An ending matches whole parts between commas, never part of one. "Guinea" matches "Conakry, Guinea" but
      not "Port Moresby, Papua New Guinea".
- [x] An ending also matches a value that is exactly that text, such as "United Kingdom" alone.
- [x] When several mappings fit one value, only the most specific applies: the whole value first, then the
      longest ending. With "England, United Kingdom" mapped to "english" and "United Kingdom" to "british",
      someone born in London is tagged only "english". To have them tagged "british" too, the owner adds it to the
      closer mapping, or makes it the parent of "english".
- [x] Adding, changing or deleting a mapping can change which one applies to a value. Tags follow (P0-3), and
      the counts shown before saving or deleting allow for it.
- [x] The list of mappings shows which ones match an ending.

**P0-11 Change one tag and leave the rest alone.** The owner can add and remove tags on a mapping in one edit, and
saves once.

- [x] Given Nationality "British" giving `british` and `european`, when the owner takes `european` off, then every
      match keeps `british`, and loses `european` unless P0-4 keeps it.
- [x] Given the same mapping, when the owner adds `islander` and chooses *now*, then only `islander` changes. Someone
      still waiting for `british` goes on waiting for it.
- [x] With *as each one is refreshed*, a match keeps a removed tag, and goes without an added one, until its own
      refresh. That refresh settles every tag it was waiting on, except a blocked one (P0-8).
- [x] Swapping one tag for another is one save: the removal and the addition share the count and the choice.
- [x] Putting back a tag whose removal is still waiting cancels that removal: whoever has it keeps it. Taking off a
      tag that some matches are still waiting for cancels their wait.
- [x] While a match waits on a mapping that took it over from a less specific one, it keeps that one's tags too. They
      come off when the wait ends. If the owner ends it by taking the waited-for tag off the mapping, they come off at
      once, whichever choice was made, and the count shows it.
- [x] The last tag can't be taken off by saving: the owner deletes the mapping instead (P0-3). When a mapping goes, by
      hand or because its last tag was deleted, a less specific mapping that fits takes over at once.
- [x] Mappings made before several tags were possible keep their tag, their matches and their waits.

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

## Success Metrics

- After a mapping is saved with *now*, everyone who matches has the tags added in that save, except where the owner
  removed one.
- Making a mapping and then deleting it leaves every person's tags exactly as they were.
- Adding a tag to a mapping and then taking it off, with *now* both times, leaves every person's tags exactly as
  they were.
- No tag the owner added by hand is ever removed by a mapping.

## Open Questions

None.
