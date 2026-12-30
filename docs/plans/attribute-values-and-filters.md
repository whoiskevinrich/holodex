# Plan: filters that stay put, several tags per value, clickable values

**Status**: Approved by the owner on 2026-12-30, with the request to build, review and merge all three, then
update the homelab. Checked against `main` at `ac4d46fb`.

Three follow-ups to tags from provider values (F100, HOLODEX-707). Each has its own ticket, branch and PR.
They run **one at a time**: slices 1 and 3 both change how the People list keeps its filters, and slices 2 and 3
both change the rows on the person page.

| # | Slice | Depends on | Posture | Ticket | Status |
|---|---|---|---|---|---|
| 1 | Filters and Back | plan approved | feature | [HOLODEX-708](https://whoiskevinrich.atlassian.net/browse/HOLODEX-708) | done: [whoiskevinrich/holodex#678](https://github.com/whoiskevinrich/holodex/pull/678) |
| 2 | Several tags per value | 1 merged | full | [HOLODEX-709](https://whoiskevinrich.atlassian.net/browse/HOLODEX-709) | done: [whoiskevinrich/holodex#680](https://github.com/whoiskevinrich/holodex/pull/680) |
| 3 | Click a value, see matching people | 1 and 2 merged | full | [HOLODEX-710](https://whoiskevinrich.atlassian.net/browse/HOLODEX-710) | done: [whoiskevinrich/holodex#682](https://github.com/whoiskevinrich/holodex/pull/682) |
| Later | Tags from calculated values | not scheduled | | [HOLODEX-711](https://whoiskevinrich.atlassian.net/browse/HOLODEX-711) | backlog |

## How each slice runs

1. A child session writes the design documents on the slice's branch, with mockups for UI choices, and stops.
2. The owner reviews them. The coordinator records the sign-off and runs `/implement`.
3. The same child builds, tests and reviews. If the design shows the slice is too big, the coordinator re-splits it.
4. The coordinator checks the result and merges once the checks and reviews pass, which the owner approved with
   the plan. Then the next slice starts.

Slice 1 adds nothing new to look at, so its design gate is skipped and it goes straight from spec to build. If it
turns out to need a visible change beyond the decisions below, it stops and asks.

The coordinator owns worklogs, tickets, `/implement`, `/handoff` and merging.

## Owner's decisions (2026-12-30)

Q5 and Q8 were answered directly. The rest are recommendations the owner was shown and did not change.

### Slice 1: filters and Back

- **Q11.** Opening a details page empties the search box.
- **Q12.** Each page keeps its own filters. Back restores the list as the owner or visitor left it. A filter
  typed on a details page never replaces the list's.
- **Q13.** Covers Person, Media, Studio, Tag and Film details. The search text on People, Studios and Tags goes in
  the page address, as it already does on Media, so Back and reload restore it.

### Slice 2: several tags per value

- One value can give several tags: Nationality "British" gives `british` and `european`. This replaces F100's RD1.
- **Q1.** A mapping still matches a whole value or its comma ending. There is no "contains" match, so
  two free-text values that share a word need two mappings.
- **Q2.** Only the most specific mapping applies. Tags from two mappings that fit one value don't add up.
- **Q3.** "Now" or "when refreshed" is asked once per save, and covers only the tags that changed.
- **Q4.** The row names every tag (mockup A).
- Removing one tag from a mapping leaves its other tags in place.
- Mapping stays owner-only and for people only.

### Slice 3: click a value, see matching people

- **Q5.** Short text and chip values are clickable. Bios, images, links, full dates and calculated values are not,
  for now. See "Later" below.
- **Q6.** A click finds the same whole value, ignoring case. "British" doesn't find "British Indian".
- **Q7.** A clickable value is underlined (mockup A).
- **Q8.** Visitors may open People lists filtered by attribute or tag, **pending the security review**. Provider
  link and has/missing filters stay owner-only. If the review fails, the slice stops and goes back to the owner.
- **Q9.** An attribute doesn't have to be promoted for a click to work. Only promoted attributes can be typed in the
  search box.
- **Q10.** Person details only, not Media details.
- A click opens a fresh People list with only that filter, shown as a removable chip. The saved sort still applies.

### Later: tags from calculated values

The owner wants tags on videos, people or both from calculated values. Two examples:

- **Age in a video**: the video's date minus the actor's birthday. It belongs to one person in one video, is worked
  out when the page is read, and isn't stored ([age-in-media](../specs/age-in-media.md)).
- **Tag combinations**: `english` and `comedian` give `british comedian`. The input is tags, not a value.

Neither fits a value mapping, so this is a separate feature with its own spec. No slice here builds it. Slice 2
leaves room in two ways:

- The code that decides *which mapping fits* stays apart from the code that *puts tags on, records why and takes
  them off*, so another kind of rule can use the second part.
- "Added by the owner" stays distinct from "added by a rule", and a tag the owner took off stays off.

Slice 2 adds no rule types, unused columns or settings for it. Its architecture notes say how a calculated rule
would attach, and name anything that would block one.

## Slice 1: filters and Back

**Owns** `web/**`, the specs and design documents for the nav search and list state.

**Start by reproducing it.** From reading the code: the nav search box keeps its text across pages, and
`pageScopeFor` turns that text into the title filter on a person's, studio's or tag's videos. A comment in
`EntityVideos.svelte` says the text resets on navigation, but nothing resets it. Filter chips don't carry over.

**Done when** the leak is shown in a browser before the fix and gone after it; tests cover list to details and back,
a filter typed on the details page, reload, and a direct link, for each page in Q13; `npm run check` and
`npm run test` pass; `/code-review high --fix` is run.

## Slice 2: several tags per value

**Owns** the tag mapping code in `internal/**`, the mapping components and the owner's Tag mappings tab in `web/**`,
and the F100 documents.

**Known constraint.** Migration 0086 holds one tag per mapping (`tag_mappings.tag_id`) and one ledger row per person
and mapping. The ledger also uses its `tag_id` to mark a person waiting for a refresh. Both need a new migration, and
waiting has to be tracked per tag. 0086 is on `main`, so it isn't edited.

**Done when** existing mappings and tagged people come through the migration unchanged; tests cover adding,
removing and replacing one tag of several, both timing choices, tag merge, rename, delete and deny, and undoing a
mapping completely; the Go and web checks pass; `/code-review high --fix` and `/security-review` are run.

## Slice 3: click a value, see matching people

**Owns** the People list filter in `internal/**`, the attribute rows and the People list in `web/**`, and the query
language documents.

**Known constraints.**

- `GET /people?expr=` accepts only tag conditions, and only from the owner.
- Text conditions match when a value contains all the words. Q6 needs an exact match.
- `person_resolved_values` already holds the mappable fields, but the query catalogue refuses fields that aren't
  promoted. Q9 needs a rule for clicked values that doesn't open those fields to typed searches.

**Security review covers** which fields a visitor can filter by (only those shown to visitors), whether a refused
field can be told apart from one with no matches, owner-only filters combined with allowed ones, and query cost.

**Done when** tests cover both roles for every kind of filter; a click shows exactly the people who show that value;
Back returns to the person page; the Go and web checks pass; `/code-review high --fix` and `/security-review` are run.
