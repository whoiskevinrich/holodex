# Spec: Query language — AND, OR and NOT over Tags, people, studio, duration and provider match (F87)

**Status**: Draft
**Phase**: F46 (queryable fields), the boolean layer over its typed conditions. Touches the resolver,
enrichment and writeback seams **not at all**.
**Owner**: Project owner
**Date**: 2026-10-31
**Feature block**: **F87**. One way to ask for a set of videos that can say AND, OR and NOT, with
grouping, across Tags, people, studio, duration and the existing browse facets. It is typed into the
nav search box or built with chips on browse, by owners and visitors alike, and it is the form smart
playlists store.

**Epic**: [HOLODEX-178](https://whoiskevinrich.atlassian.net/browse/HOLODEX-178) (F46) · story
[HOLODEX-611](https://whoiskevinrich.atlassian.net/browse/HOLODEX-611). Sibling epic
[HOLODEX-15](https://whoiskevinrich.atlassian.net/browse/HOLODEX-15) (Search & discovery).

**Changes other specs** (edited in place in the same PR):
- F73 [list-toolbar.md](list-toolbar.md): the Non-Goal *Tag, studio or person pickers on Media* is
  lifted for the conditions this spec adds.
- F75 [smart-playlists.md](smart-playlists.md): a smart playlist stores **this spec's query**; F75's
  "AND/NOT and cross-entity rules" Non-Goal is resolved here.

**Depends on** (all shipped): browse filters in the URL and the list-state model (F73); smart
playlists (F75); the unified nav search box ([nav-search-live-filter.md](nav-search-live-filter.md));
tag aliases and the tag hierarchy (a Tag condition includes its descendant Tags, as browse does today).

**Architecture**: [browse-and-list-state.md, "Boolean queries"](../architecture/browse-and-list-state.md#boolean-queries-an-expr-key-parsed-once-in-go-compiled-through-the-builders-fragments)
(the query is text, parsed once on the server) and [security-perimeter.md, "Query
expressions"](../architecture/security-perimeter.md#query-expressions-are-untrusted-input-bounded-before-any-lookup). **Test plan**: [testing-strategy §38](../testing-strategy.md#38-query-language--and-or-and-not-over-browse-f87-holodex-611).
**Design handoff**: [query-language-handoff.md](../design/query-language-handoff.md) +
[mockup](../design/query-language-mockup.svg), approved 2026-10-31: OR groups as one inset box with
parentheses around AND sets, NOT as an outlined chip. **Security review**: design phase signed
off 2026-11-01 (HOLODEX-611 comment); re-review the compiler, parse endpoint and MCP argument at build.

---

## Problem Statement

Browse can only narrow. Every chosen Tag, person and studio must *all* match, so the owner can't ask for
"either of these", "anything but this", or a mix of the two. The owner's real questions look like:

1. Videos tagged (*science-fiction* and *fantasy*) or *action*, not *comedy*, with Harrison Ford.
2. Videos from Paramount that aren't matched to any provider.
3. Videos tagged *comedy* under 2 minutes.

Only the third is possible today, and only by clicking through two separate controls. The first can't
be expressed at all, the second needs a provider-match condition that doesn't exist, and none of
them can be typed. Smart playlists (F75) were built to inherit whatever browse can express, so the
gap also caps what a playlist can be. A future natural-language tool (the CLI project's MCP server)
needs a well-defined query to translate into, and today there isn't one.

## Goals

1. **All three motivating queries work**, each as one typed line, and each returns exactly the
   videos it describes.
2. **One query, many front ends.** Typed text, browse chips and a saved smart playlist are the
   same query. Any of them can be turned into the others with no loss, except where the chips can't
   draw it (Goal 4).
3. **Visitors can use it too**, with the same syntax and chips, and they can never reach a condition
   or a value that's hidden from visitors.
4. **The simple stays simple.** A query with no OR or NOT looks and behaves like today's browse
   filters. Grouping appears only when the owner writes it.
5. **Ready for natural language without building it.** The query has a documented, stable form a
   tool can produce and Holodex can validate, so the MCP tool later is a translation job, not a new
   query feature.

## Non-Goals

- **Natural-language search and the MCP tool.** *Why*: the CLI project owns it. This spec only
  guarantees a target for it (P2-1).
- **"Starring" and other role-aware person conditions.** A person condition here means any credit.
  *Why*: billing order isn't stored yet ([HOLODEX-180](https://whoiskevinrich.atlassian.net/browse/HOLODEX-180)).
- **Provenance conditions beyond "matched to a provider".** For example, "this field has no provider
  value" or "the file is the source of this field". *Why*: they depend on resolved values, which
  aren't stored; and the owner's real query only needs the match.
- **Querying studios or Tags as results.** Results are videos, or people for a Tag query typed on
  the People page (P0-16). *Why*: entity lists have their own toolbar (F73), and the People page's
  Tags are the one thing it can't narrow by.
- **A visual query builder.** Chips can't draw everything; anything they can't draw is edited as
  text. *Why*: a drag-and-drop group editor is a large UI for a rare need, and F75 already chose
  "browse is the only editor".
- **Ranking by relevance.** Results use the list's chosen sort, as today. *Why*: unrelated to
  expressiveness.
- **Named saved searches apart from smart playlists.** *Why*: a smart playlist *is* a saved query;
  a second kind would split them.

## Concepts

- **Condition**: one test on a video, written `field:value`. Fields:
  - **tag**: the video has this Tag or one of its descendants. That is a Tag of its own, or one that is Always on
    an actor in it ([F102](always-suggested-tags.md)). A Tag's aliases are accepted.
  - **person**: anyone credited on the video is this person (any credit).
  - **person:( … )**: anyone credited on the video (any credit) matches every condition inside the
    brackets, e.g. `person:(age:<30)`. The conditions inside are about the person, not the video:
    any Person field the owner has mapped or promoted, the fields Holodex calculates for a
    person, such as age, and the person's own Tags (P0-15). One pair of brackets is one person. Two `person:( … )` conditions may be met by two
    different people.
  - **studio**: one of the video's studios is this studio.
  - **category**, **resolution**, **year**, **duration**: today's browse facets. *year* and
    *duration* take a comparison or a range.
  - **Mapped and promoted fields**: any video field the owner has mapped, or promoted from a
    provider, is searched by its name (`field:value`), as P0-13 describes.
  - **matched**: the video is matched to a provider (`matched:any`, or a specific provider by its
    name). Owner-only. "Matched" means *linked* as [F90](provider-and-field-filters.md) defines it:
    a video's filename parse doesn't count.
  - **has**: the video has a value for a field (`has:director`, `-has:poster`). Owner-only; F90 owns
    the rules.
  - **decisions**: how many field decisions are left on the video, with a comparison
    (`decisions:>0`, `decisions:0`). Owner-only; [F91](decisions-left.md) owns the rules.
  - **Bare words** (no `field:`): a video matches when its title contains the word **or** it has
    the Tag whose name or alias is exactly that word (with that Tag's descendants). A bare word
    never matches a person or a studio; those need `person:` and `studio:`. Quote a phrase to
    treat it as one word: `"science-fiction"`.
  - **Star patterns**: in a text, list or name condition, a star outside quotes stands for any
    text: `title:star*` starts with, `title:*wars` ends with (P0-14).
- **Combining**: conditions next to each other must all match (AND). `OR` between two parts means
  either may match. A leading `-` (or `NOT`) means the part must not match. Parentheses group.
- **The query**: the whole expression. It is stored by identity (Tag, person and studio by their
  identity, not their name), so renaming any of them never breaks a query.

The three motivating queries, as the owner types them:

```
((tag:science-fiction tag:fantasy) OR tag:action) -tag:comedy person:"Harrison Ford"
studio:Paramount -matched:any
tag:comedy duration:<2m
```

AND binds tighter than OR, so the outer parentheses in the first query matter: without them,
`-tag:comedy person:"Harrison Ford"` would apply only to the *action* side. The chip view (P0-6)
makes the grouping visible.

## User Stories

**Owner**
- As the owner, I want to type a query with AND, OR and NOT into the search box so that I can find
  exactly the set I'm thinking of without clicking through filters.
- As the owner, I want to find videos not matched to any provider within a studio so that I can
  clean up a part of the library at a time.
- As the owner, I want to save any query as a smart playlist so that it stays true as the library
  grows.
- As the owner, I want a mistyped Tag or person name to be pointed out, not to silently return
  nothing, so that I trust an empty result.
- As the owner, I want to find videos by what their people are like, not just who they are, so
  that I can ask for "videos with someone under 30 in them" without naming anyone.

**Visitor**
- As a visitor, I want to combine Tags, people, studio and duration so that I can find what I'm in
  the mood for.
- As a visitor, I want suggestions as I type `tag:` or `person:` so that I don't have to know the
  exact names or the syntax.
- As a visitor, I want a link to a query to open the same results for anyone so that I can share it.

**Edge cases**
- As anyone, when my query matches nothing, I want to see the query I ran and a way to edit it,
  not a blank grid.
- As anyone, I want the search box to tell me which fields I can search, so that I can tell an
  empty result from a field that can't be searched.
- As a visitor, if a shared link contains an owner-only condition, I want a clear message that part
  of it isn't available, not someone else's private result set.

## Requirements

### P0: must have

**P0-1 Conditions.** Every field in *Concepts* is supported, including the existing browse facets, so
everything browse can do today can be written as a query.
- [ ] Each field above is accepted; any other field name is an error naming the field (P0-7).
- [ ] A Tag condition includes descendant Tags, exactly as browse does today.
- [ ] A Tag can be named by any of its aliases; casing and runs of whitespace don't matter, as with
      Tags everywhere.
- [ ] `duration` accepts `<`, `>`, `<=`, `>=` and a range `a..b`, with units s, m and h
      (`duration:<2m`, `duration:20m..1h`). `year` accepts the same comparisons on whole years.
- [ ] A bare `comedy` returns videos with "comedy" in the title plus videos tagged *comedy*;
      `tag:comedy` returns only the tagged ones. A bare word that's only part of a Tag's name
      (`science` against *science-fiction*) matches titles only.

**P0-2 Logic.** AND (adjacency), OR, NOT (`-` or `NOT`) and parentheses, nested to any depth up to the
limits in P0-9.
- [ ] Given motivating query 1 with the outer parentheses, it returns exactly the videos credited to
      Harrison Ford, not tagged *comedy*, and tagged *action* or tagged both *science-fiction* and
      *fantasy*.
- [ ] `OR` binds looser than AND; `-` applies to the single condition or group right after it.
- [ ] A query that is only negations (`-tag:comedy`) means "every video except these".
- [ ] Two conditions on the same field with no operator between them both have to match, as today
      (`tag:a tag:b` = both Tags).

**P0-3 Provider match (owner-only).** `matched:any` is true when the video is matched to at least one
provider; `matched:<provider>` when it is matched to that one. `-matched:any` finds unmatched videos.
- [ ] Given motivating query 2, it returns Paramount's videos that have no provider match.
- [ ] For a visitor, a `matched` condition is refused by the server, not just hidden in the UI (P0-8).

**P0-4 Typing a query in the nav search box.** Plain words keep today's live, tabbed search unchanged.
As soon as the text contains a field condition, an operator or a parenthesis, the box treats it as a
video query: pressing Enter opens browse with that query applied.
- [ ] `harrison` still shows today's live grouped results.
- [ ] `tag:comedy duration:<2m` + Enter opens browse showing motivating query 3's results.
- [ ] The query text is in the page URL, so Back, reload and sharing behave as browse filters do
      today (F73's list-state rules).

**P0-5 Suggestions while typing.** After `field:` the box suggests matching values (Tags with their
aliases, people, studios, categories, providers for the owner). Before a colon it suggests field
names. Choosing a suggestion inserts it, quoted if it contains spaces.
- [ ] Typing `tag:sci` suggests *science-fiction*.
- [ ] A visitor is never suggested a value hidden from visitors, or the `matched` field.
- [ ] Suggestions are keyboard-navigable, like the rest of nav search.

**P0-6 The query as chips on browse.** Browse shows the active query as chips, one per condition,
with NOT shown on the chip and OR groups shown as one group. Removing a chip removes that condition.
Adding a Tag, person or studio from browse adds a chip (an AND). F73's toolbar facets (duration, year,
resolution, category) stay as they are, and setting one adds or updates its chip. A bare word's chip
says it matches title or Tag.
- [ ] A query the chips can draw round-trips: chips → text → chips gives the same query.
- [ ] A query the chips can't draw shows as a single *Advanced query* row with **Edit as text**,
      and never as a simplified or wrong chip set.
- [ ] Setting a duration range in the toolbar and typing `duration:` produce the same condition.

**P0-7 Errors you can act on.** A query that can't run says why, in the box, and points at the part
that's wrong: an unknown field, an unknown Tag/person/studio name, unbalanced parentheses, a bad
range.
- [ ] `tag:sciencefiction` (no such Tag or alias) reports the name and suggests the closest Tags;
      it does **not** run and show an empty grid.
- [ ] A name that matches two people asks which one is meant.
- [ ] A query that runs and matches nothing shows the query and **Edit**, not a bare empty grid.

**P0-8 Visitors.** Visitors have the same syntax, suggestions and chips. The server enforces what
they may ask.
- [ ] An unknown or ambiguous name reports the same way to a visitor as to the owner. (No Tag,
      person or studio is hidden from visitors today; if one ever is, it must behave as unknown.)
- [ ] A visitor query or shared link containing `matched` is refused with a message that part of
      the query is owner-only; nothing runs.
- [ ] Results never include a video a visitor couldn't see by browsing.

**P0-9 Limits.** A query has a maximum nesting depth, a maximum number of conditions and a maximum
length. Past a limit it is refused with a message saying which one (P0-7). The values are set in the
security review, high enough that no hand-written query reaches them.
- [ ] The length limit covers the query as typed and the form Holodex stores and puts in the URL,
      which can be longer (`1h` becomes `3600s`). A query over the limit in either form is refused
      when it is typed or saved, never accepted and then unreadable.
- [ ] A smart playlist already saved over the length limit, or pushed over it by a merge, still opens.

**P0-10 Smart playlists store the query.** Save as smart playlist (F75) saves the query. Opening the
playlist re-runs it; *Edit filter* edits it on the playlist page ([F89](smart-playlist-rules.md) P0-4).
- [ ] Every smart playlist saved before this feature opens with the same results after it.
- [ ] Renaming a Tag, person or studio in a saved query changes how the query reads, not what it
      matches.
- [ ] One deliberate exception: F90's corrected meaning of "matched" drops videos with only a filename
      parse from saved `matched` queries ([F90](provider-and-field-filters.md) P0-9).

**P0-11 Conditions on a person's fields.** `person:( … )` matches a video when at least one person
credited on it, in any role, meets every condition inside the brackets.
- [ ] Inside the brackets, AND, OR, NOT and parentheses work as they do outside. Only Person fields
      and `tag` are allowed there; a video field inside (`person:(duration:<2m)`) is an error naming
      the field (P0-7), and so is a `person:( … )` inside another.
- [ ] A condition tests the person's **resolved** value: the one the person's page shows after the
      owner's source choices and corrections, never a single provider's raw value.
- [ ] Calculated fields work inside the brackets. `age` is the age the person's page shows: the
      current age for a living person, the age at death for one who has died.
- [ ] `person:(age:<30) person:(age:>60)` returns videos with someone under 30 **and** someone over
      60 (two people); `person:(age:>30 age:<40)` needs one person in their thirties.
- [ ] A person with no value for a field never meets a condition on it. `-person:(age:<30)` keeps
      videos whose people's ages are unknown.
- [ ] A visitor can use only the Person fields shown to visitors on a person's page; any other is
      refused by the server as owner-only (P0-8).
- [ ] The brackets count toward the nesting and condition limits (P0-9).

**P0-12 Syntax help that can't go out of date.** The search box shows what can be searched, built
from the same list of fields the server accepts, so a new field appears in the help the day it can be
searched.
- [ ] While the box is empty it shows a short hint that fields can be searched, naming a few.
- [ ] The full help is one click away in the search panel, in plain mode as well as query mode. It
      lists every field the viewer may use (video fields, Person fields for `person:( … )`, the
      owner's mapped fields), the operators, and example queries.
- [ ] Each Person field in the help says how often it is known ("age: known for 64% of people"), so
      a thin result reads as thin data, not a broken search. Owner and visitors both see it.
- [ ] A visitor's help never lists an owner-only field.
- [ ] A term with an unknown field (`foo:bar`) says the field can't be searched and offers the help
      (P0-7), never an empty result.

**P0-13 Promoted fields can be searched.** A provider may start or stop sending a field at any time,
including values it calculates itself. Once the owner promotes one, it can be searched by its name,
on videos and inside `person:( … )`, with no change to Holodex. The list of searchable fields is
read from the promotions as they stand.
- [ ] Promoting a video field makes `field:value` match the videos whose page shows that value; a
      promoted Person field works the same way inside `person:( … )`.
- [ ] A condition tests the **resolved** value the page shows, never a single provider's raw value
      (as P0-11).
- [ ] A promoted field is matched as text, as a mapped text field is: the value contains every word
      of the condition, ignoring case. A field shown as chips matches when one of its values is
      exactly the condition.
      Comparisons (`<`, `>`, ranges) aren't offered for promoted fields.
- [ ] A promoted field appears in the help (P0-12) as soon as it is promoted, with the label the
      owner gave it.
- [ ] While promoting, the owner is told how the field will be searched and how it will match for
      the render mode they pick, or that it can't be searched (an image, or a studio field).
- [ ] Un-promoting a field makes a query that names it report an unknown field (P0-7); a smart
      playlist that names it reads as out of date and never runs with the condition silently
      dropped.
- [ ] A provider that stops sending a promoted field doesn't change what can be searched: the field
      stays searchable, and the value the provider last sent still matches until the owner removes
      that provider from the entity.
- [ ] A field the owner has not promoted can't be searched, even if a provider sends it.
- [ ] A promoted field follows the same visitor rule as the page that shows it (P0-8).

**P0-14 Starts with and ends with.** A star outside quotes stands for any text, so the side it is on is
the open side. It works in the owner's text and list fields (mapped or promoted), in the text and list
fields inside `person:( … )`, and in `tag`, `person`, `studio` and `category` names, aliases included.

| Query | Matches | Doesn't match |
|---|---|---|
| `title:star*` | Star Wars, Starship | A Star Is Born |
| `title:*wars` | Star Wars | Wars of the Roses |
| `title:"star wars"*` | Star Wars: A New Hope | Starship |
| `title:star*hope` | Star Wars: A New Hope | Star Wars |
| `title:"the "*` | The Matrix | Theory of Everything |
| `director:*nolan` | Christopher Nolan | Nolan Ryan |
| `tag:sci*` | a video with any Tag starting with "sci", or a descendant of one | |

- [ ] The pattern is measured against the whole value; in a list field, against each item. `*star*`
      means contains.
- [ ] Case and runs of spaces don't matter, as far as the exact condition on that field ignores them.
      Tag and category names also ignore spaces. Person, studio and category names ignore case for
      unaccented letters only, exact or pattern: `person:él*` doesn't find "Élise".
- [ ] A star inside quotes is a literal star: `title:"m*a*s*h"`. A query saved or bookmarked before
      stars had a meaning is read by today's rule too, so an unquoted star in it is now a pattern.
- [ ] `-title:the*` keeps every video whose title doesn't start with "the".
- [ ] A name pattern that matches nothing returns no videos, not an error, so a saved smart playlist
      picks up a name added later. It is stored as the pattern, not by identity: a rename can move a
      Tag, person, studio or category in or out of it.
- [ ] A star with no text beside it, and more than 3 stars in one value, are refused with a message (P0-7).
- [ ] `playlist:`, dates, numbers and the other fixed-value fields don't take a star. In a bare word a
      star is ignored.
- [ ] Visitor rules follow the field (P0-8): a pattern on an owner-only field is refused.

**P0-15 A person's Tags inside `person:( … )`.** `person:(tag:comedian)` matches a video when someone
credited on it has that Tag on them, Always or Suggested ([F97](person-tags.md)). Outside the brackets, `tag:`
means the video's Tags, which include its actors' Always Tags ([F102](always-suggested-tags.md)).
- [ ] `tag:comedian` returns the same videos before and after a person is given that Tag, until the owner sets it to
      Always.
- [ ] A person with a descendant Tag matches, as a video does. Aliases, patterns (`tag:com*`), unknown
      names and suggestions work as they do for `tag:` outside the brackets.
- [ ] `person:(tag:comedian age:<40)` needs one person who meets both. `person:(tag:comedian)
      person:(age:<40)` may be met by two people.
- [ ] `-person:(tag:comedian)` keeps videos where nobody credited has the Tag.
      `person:(-tag:comedian)` needs someone who doesn't have it.
- [ ] Visitors can use it, because they can see a person's Tags.
- [ ] Smart playlists can store it. Renaming the Tag, or merging it into another, keeps the playlist
      matching.
- [ ] A suggestion inside the brackets says how many people have the Tag, and a Tag no person has
      isn't suggested. The help lists `tag` with the Person fields.

**P0-16 A Tag query on the People page finds people.** While the search box is set to
People on the People page, a query made only of `tag` conditions filters that list.
- [ ] `tag:"story time"` + Enter shows the people with that Tag or a descendant of it.
- [ ] `tag:a tag:b` needs both. OR, NOT, parentheses, aliases and patterns work as in P0-2 and P0-14.
- [ ] It returns the same people `person:( … )` would match with the same conditions, so the two can't
      disagree. People the list hides stay hidden.
- [ ] It narrows together with the list's Filters and keeps its sort.
- [ ] The query is in the page URL, so Back, reload and a bookmark restore it.
- [ ] Any other query typed there, such as `studio:Paramount`, `tag:a duration:<2m` or one with a bare
      word, searches videos as it does today. The box says which one Enter will do before it is pressed.
- [ ] It works the same for a visitor ([F101](clickable-attribute-values.md) P0-6). A link that also holds
      an owner-only filter is refused by the server, never shown as a list without that filter.

### P1: nice to have

- **P1-1 Syntax help.** Now a must-have: P0-12.
- **P1-2 Editable OR groups in chips.** Add a value to an existing OR group, or turn a chip into an
  OR with a new value, without going to text.
- **P1-3 Recent queries.** Field queries go into search history like plain searches, shown as the
  query text.

### P2: future (design so these stay possible)

- **P2-1 Natural-language queries (CLI MCP tool).** A tool turns a sentence into the query and runs
  it. The query's machine form and a name-to-identity lookup must be documented and stable enough
  for a tool outside Holodex to produce, and every query a tool sends gets the same validation,
  visitor rules and limits as a typed one.
- **P2-2 Role-aware person conditions** (`starring:`), once billing order is stored (HOLODEX-180).
- **P2-3 More F46 conditions**: age in media (a person's age when the video was released) and other
  person-and-video fields as F46 phases add them, with no change to the logic layer. A person's own
  fields are already covered by P0-11.

## Success Metrics

A personal library has no analytics, so success is checked, not measured:

- **Leading (at launch):** all three motivating queries return correct results when typed (P0-2,
  P0-3); every existing smart playlist returns the same set before and after (P0-10); no visitor test
  can reach an owner-only condition or hidden value (P0-8).
- **Lagging (a month on):** the owner has saved at least one smart playlist that uses OR or NOT, and
  reaches for the typed query instead of clicking through browse filters for multi-condition finds.
  If the owner still clicks through filters, the syntax or suggestions are too hard. Revisit P0-12
  and P1-2.

## Open Questions

None open. The P0-9 limits were confirmed and a rate limit rejected in the security review
(2026-11-01, [security-perimeter.md](../architecture/security-perimeter.md#query-expressions-are-untrusted-input-bounded-before-any-lookup)).
`person:( … )` (P0-11) adds a new condition the security review hasn't seen
([HOLODEX-638](https://whoiskevinrich.atlassian.net/browse/HOLODEX-638)).

## Decisions

- **RD1 Bare words match title or exact Tag** (2026-10-31). *Why*: forgiving for visitors; creating
  a Tag later only widens a query, never flips its meaning. Exact name or alias only, and never
  people or studios, so bare words stay predictable. *Rejected*: title only (strict but makes
  everyone learn `tag:`); "Tag if one exists" (meaning flips when a Tag is created); title, Tag,
  person or studio (least predictable).
- **RD2 Toolbar facets stay and write chips** (2026-10-31). *Why*: smallest change to F73, and
  visitors keep the controls they can see. *Rejected*: folding facets into the chip row.
- **RD3 Person fields are asked through nested brackets** (2026-12-01). *Why*: one bracket is
  unambiguously one person, so "someone in their thirties" and "someone over 30 and someone under 40"
  can both be written. *Rejected*: dotted fields (`person.age:<30`), which can't tell the two apart.
- **RD4 Any credit, for now** (2026-12-01). *Why*: billing order isn't stored, and the plain
  `person:` condition already means any credit. Role-aware conditions stay P2-2.
- **RD5 Person conditions test the resolved value, calculated fields included** (2026-12-01).
  *Why*: search must agree with what the person's page shows. *Rejected*: matching any provider's
  value, which would return people whose page shows something else.
- **RD6 The help is built from the fields the server accepts** (2026-12-01). *Why*: the hand-written
  help fell behind the parser and named 9 of its fields. *Rejected*: restoring the hand-written list.
- **RD7 The help shows how often each Person field is known, to everyone** (2026-12-01). *Why*: a
  field known for few people returns few videos, and without the share that looks like a broken
  search. *Rejected*: field names only; coverage for the owner only.
- **RD8 A provider's own fields become searchable by promotion, and match as text** (2026-12-02).
  *Why*: providers add and drop fields over time, so the searchable list has to follow the owner's
  promotions rather than a fixed list; promoting is already how the owner says a field matters. A
  promotion doesn't say what kind of value a field holds, so text is the one safe match.
  *Rejected*: searching every field any provider sends (unreviewed, and would match values the page
  doesn't show); Holodex calculating new fields to order (each needs its own formula, so it can't
  follow a provider). Number and date comparisons wait for the owner to be able to say a promoted
  field's kind.
- **RD9 Starts with and ends with are a star, literal inside quotes** (2026-12-21). *Why*: the star is
  the wildcard people already know, and quotes keep a real star findable. *Rejected*: `^star` and
  `wars$` (less familiar, and suggests full regex works); `starts(star)` (longest to type).
- **RD10 A pattern is measured against the whole value, and works on names too** (2026-12-21). *Why*:
  matching any word would be close to contains and couldn't ask for titles that begin with "The".
  *Rejected*: text fields only; `playlist:` patterns (loop, depth and privacy checks for little use).
- **RD11 A person's Tag is asked for inside the brackets; a plain `tag:` asks about the video**
  (2026-12-23, changed 2026-12-30). *Why*: the two questions differ. A video has its own Tags and its actors'
  Always Tags, so a saved query changes only when the owner sets a Tag to Always, or at the F102 upgrade.
- **RD12 People are found by typing a Tag query on the People page** (2026-12-24). *Why*: it is the box
  and chips the owner already uses on Media. *Rejected*: a Tag dropdown in the People Filters panel,
  for one Tag or for several.
- **RD13 The People page takes only Tag conditions** (2026-12-24; opened to visitors by
  [F101](clickable-attribute-values.md), 2026-12-30). *Why*:
  finding people by Tag is the need; other fields can follow with no change to this one. Anything else
  typed there still searches videos, so nothing that works today stops.

## Timeline Considerations

- **No hard deadline.**
- **Gates before build:** architecture (the query's form and grammar), design handoff (search box
  query mode, chips, errors, at 375px), testing strategy, security review.
- **Suggested slicing within one epic:** (1) the query and its server evaluation with P0-1–3, P0-8,
  P0-9; (2) the search box, suggestions and errors (P0-4, P0-5, P0-7); (3) chips and smart-playlist
  storage (P0-6, P0-10). Ship them together: the query without its front ends can't be used, and
  the front ends need the server rules.
- **Person conditions and generated help (P0-11, P0-12) are a later slice**
  ([HOLODEX-638](https://whoiskevinrich.atlassian.net/browse/HOLODEX-638)) with their own gates:
  architecture ([field-resolution.md](../architecture/field-resolution.md)), a design handoff for
  the help, testing strategy, and a security review of the new condition.
