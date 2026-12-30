# Spec: Click a value to see who shares it (F101)

**Status**: Draft, waiting for the owner's sign-off
**Phase**: Phase 3 (browse). Extends [person tags (F97)](person-tags.md), the
[query language (F87)](query-language.md) on the People page and [Filters on People (F90)](provider-and-field-filters.md).
**Owner**: Project owner
**Date**: 2026-12-30
**Jira**: [HOLODEX-710](https://whoiskevinrich.atlassian.net/browse/HOLODEX-710)
**Feature block**: **F101**. A value on a person's page opens the People list, filtered to everyone who shows that
same value.

**Design**: [clickable-attribute-values-handoff.md](../design/clickable-attribute-values-handoff.md)
**Architecture**: [browse-and-list-state.md](../architecture/browse-and-list-state.md#a-clicked-value-is-its-own-pair-of-people-list-keys-never-an-expr-condition),
[security-perimeter.md](../architecture/security-perimeter.md#people-filters-a-visitor-may-use-an-attribute-value-and-a-tag-query)

## Problem Statement

A person's page says they are British, but there is no way to ask "who else is?". The owner can map the value to
a tag and open the tag, one value at a time. A visitor can't ask at all: every filter on the People list is the
owner's.

## Goals

1. From any short value on a person's page, one click shows everyone who shares it.
2. The list is exact: everyone in it shows that value, and nobody who shows it is left out.
3. Visitors can do it too, and learn nothing that people's pages don't already show them.
4. Going back returns to where the click was made.

## Non-Goals

- **Bios, images, links, full dates and calculated values such as age.** They aren't clickable for now.
- **Values on a video's, studio's or film's page.** People only.
- **Typing an attribute that isn't promoted.** Clicking one works. The search box still knows only promoted
  attributes.
- **Combining several clicked values.** A click always starts a fresh list.
- **A count beside a value**, such as "British (42)".
- **Provider link, has and missing filters for visitors.** They stay owner-only.

## Resolved Decisions (owner, 2026-12-30)

- **RD1. Short text and chips are clickable.** Nothing else is (Non-Goals).
- **RD2. The whole value, ignoring case.** "British" doesn't find "British Indian".
- **RD3. A clickable value is underlined.**
- **RD4. Visitors may open a People list filtered by an attribute or a tag**, as long as the security review passes.
  It passed on paper on 2026-12-30, on the conditions in P0-5.
- **RD5. An attribute needn't be promoted to be clicked.**
- **RD6. A click opens a list with that filter alone**, shown as a chip that can be removed. The saved sort applies.

## Definitions

- **Attribute**: a field shown in Details on a person's page.
- **Shows a value**: the value is on the person's page now. A value a provider sent that the page doesn't use, or one
  the owner removed, isn't shown.

## User Stories

- As a visitor, I want to click "British" on a person's page, so I can see the other British people here.
- As the owner, I want the same from an attribute I never promoted.
- As the owner, I want to narrow the list further with my own filters.
- As anyone, I want Back to take me to the value I clicked, so I can try the next one.
- As the owner, I want to send someone the filtered list as a link.

## Requirements

### Must-Have (P0)

**P0-1 Which values are clickable.**

- [ ] Every value of an attribute shown as short text or chips is clickable, for the owner and visitors alike,
      whether a provider sent it or the owner typed it.
- [ ] Each value of an attribute with several is clickable by itself. A value with commas in it, such as
      "London, England, United Kingdom", is one value.
- [ ] Not clickable: the name, long text, images, links, dates and calculated values. A web address or a full date
      inside a short text attribute isn't either. A year alone is.
- [ ] A value longer than 1,000 bytes isn't clickable.
- [ ] Otherwise, the values that can be clicked are the ones that can be [mapped to a tag](provider-value-tags.md)
      (F100 P0-1), so there is one rule to learn. An attribute hidden from visitors is never clickable, for anyone.

**P0-2 What a click does.** It opens the People list with only that filter.

- [ ] The list holds everyone whose page shows that value for that attribute, and nobody else. Upper and lower case, and
      extra spaces, don't matter. Otherwise the whole value must match.
- [ ] It doesn't matter which source the value came from.
- [ ] One exception: if two providers send the same attribute, one as short text and one as long text, people whose page
      shows it as long text may be left out.
- [ ] As always, people with no video in the library aren't listed. Clicking a value on the page of such a person
      can lead to an empty list.
- [ ] The person clicked from is in the list, in their usual place.
- [ ] The search box is empty and no other filter is on. The saved sort applies.
- [ ] A change to a person's values shows in the next list opened, for visitors too. When Holodex can't be sure the
      list is up to date, such as just after an update, it says so and asks to try again. It never shows an old list.
- [ ] It is an ordinary link: it can be opened in a new tab, copied and shared.

**P0-3 The filter on the People list.**

- [ ] It shows as a chip with the attribute's name and the value, such as "Nationality: British". Removing it shows
      everyone again, with the search text and any other filter kept.
- [ ] It works together with the search text, the A–Z index, the sorts and the views, and for the owner with Filters
      and a tag query. Everything must match.
- [ ] **Clear** removes it with the other filters, and keeps the search text.
- [ ] Reload, Back and a shared link restore it.
- [ ] When nobody matches, the list says so and offers to clear the filters.
- [ ] An address with a filter that is incomplete or can't be used says so. It never shows everyone instead.

**P0-4 Back returns to the value.**

- [ ] Back from the list opens the person's page with Details open and the value in view, not folded as on a fresh
      visit. Reload does the same.
- [ ] If the value has gone from the page since, Details is open all the same.
- [ ] Opening the page any other way leaves Details folded, as today.

**P0-5 What visitors may do.** These are the security review's conditions.

- [ ] A visitor can filter only by attributes that people's pages show to visitors.
- [ ] A visitor never finds a person by a value that person's page doesn't show: not one the owner replaced or
      removed, and not one from a source that isn't in use.
- [ ] People who have only trashed or missing videos don't appear, and don't change the count.
- [ ] An attribute that can't be used is refused the same way whether or not the library has it. One that can be
      used but that nobody has gives an empty list, whatever the reason nobody has it.
- [ ] An owner-only filter refuses the whole People list for a visitor, alone or together with an allowed one. The
      page says that part of the list is the owner's. It never shows the list with that part left out, as it does
      today for a link with an owner-only filter.
- [ ] A link with an owner-only sort still opens for a visitor, in their own sort, as today. A sort leaves nobody out.
- [ ] The list never tells a visitor how many people it leaves out, or why.

**P0-6 Tag queries on the People page for visitors.** Changes F87 P0-16.

- [ ] A visitor who opens a People link holding a tag query sees the list, with its chips.
- [ ] A visitor can type a tag query on the People page and filter the list, as the owner can. *Open choice 3 in the
      design: typing could stay owner-only.*

**P0-7 It stays out of the owner's way.**

- [ ] Clicking a value never opens the row's source choices, edits a chip or opens **Map to tag**, and none of those
      open the list.
- [ ] A value the owner is choosing between, and a removed value, isn't clickable.

### Nice-to-Have (P1)

None.

### Future Considerations (P2)

- **P2-1** Clicking a birth year or an age to see people of that age.
- **P2-2** The same on videos, studios and films.

## Changes to Other Specs

- **F87** P0-16 and RD13: the People page's tag query is no longer only the owner's.
- **F90**: a visitor's People link holding one of its filters is refused on the page, not shown unfiltered.

## Success Metrics

- For any clickable value, the list and the set of listed people whose page shows that value are the same, apart from
  P0-2's exception.
- No test as a visitor reaches a person through a value their page doesn't show.

## Open Questions

None in behaviour. The design has three choices for the owner's sign-off.
