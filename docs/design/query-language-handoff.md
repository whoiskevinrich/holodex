# Handoff Spec: Query language — nav search query mode and browse query chips (F87)

**Spec**: [query-language.md](../specs/query-language.md) (behaviour, limits, visitor rules).
**Architecture**: [browse-and-list-state.md, "Boolean queries"](../architecture/browse-and-list-state.md#boolean-queries-an-expr-key-parsed-once-in-go-compiled-through-the-builders-fragments)
(the parse endpoint the chips and errors render from).
**Builds on**: [nav-search-live-filter-handoff.md](nav-search-live-filter-handoff.md) (the panel),
[list-toolbar-handoff.md](list-toolbar-handoff.md) (the chips row), [media-tag-input-handoff.md](media-tag-input-handoff.md)
(the text-input autocomplete pattern), [theming.md](theming.md).
**Story**: [HOLODEX-611](https://whoiskevinrich.atlassian.net/browse/HOLODEX-611); the search
help and `person:( … )` are [HOLODEX-638](https://whoiskevinrich.atlassian.net/browse/HOLODEX-638)
(spec P0-11, P0-12).

## Decided with owner (2026-10-31)

- **OR groups are one inset box**, members joined by `or`, an AND set inside the group wrapped in
  `( … )` with `+` between its chips, and one `×` that removes the whole group. *(Option A, with the
  owner's change: keep the parentheses so AND sets read clearly.)*
- **NOT is an outlined accent chip** whose label starts with `not`. Warn stays reserved for errors.
- **Query mode, error panel and the Advanced query row** approved as drawn.
- Chips draw **one OR level** (whose members may be AND sets). Anything deeper is the Advanced query
  row; the chips never draw a simplified or wrong version of a query.

## Decided with owner (2026-12-01): the search help

- **The hint at rest is a footer on the recent-searches list** (option A): one line naming a few
  fields and a `What can I search?` link that opens the help. The placeholder stays as it is.
  *Rejected*: a hint in the placeholder, which goes as soon as you type and clips at 375px.
- **The help panel and the unknown-field refusal** approved as drawn (mockup panels 2 and 3).

## Decided with owner (2026-12-01): the `person:( … )` chip

- **A bracket is `QueryChipGroup`'s inset box led by `one person:`** (option A): a `FilterChip` per
  condition (`Age: >30`), joined by `+` for AND and `or` for OR, each with its own `×`; the box's `×`
  removes the bracket, and removing its last condition removes it too. A lone AND set drops the
  muted `( )`. `-person:( … )` is the same box with a `border-accent` outline, led by `no one:` in
  `text-accent`. Spoken: `role="group"` named `one person: Age: >30 and Age: <40`; the box `×` is
  `Remove one person: …`. A bracket deeper than one OR level is the Advanced query row.
  *Rejected*: one summary chip (option B), which truncates a long bracket to its first conditions
  and can't remove one; the box with read-only members (option C), which sends a one-condition
  change through Edit as text.

![F87 person bracket chip: one person box with an Age chip per condition, and the accent-outlined no one box](query-language-person-chip-mockup.svg)

## Decided with owner (2026-12-21): star patterns

- **A pattern's chip shows it as typed** (option A): `Title: star*`, `Title: star*hope`. Quotes around a
  phrase are dropped in the chip and kept by `Edit as text`. Tag and person chips, which otherwise show
  only a name, name their field on a pattern: `Tag: sci*`, `not Person: *ford`. *Rejected*: words
  (option B, `Title starts with star`), which is longer, truncates sooner and has no natural wording
  for `star*hope`.
- **The help gains one line and one example**, under the operators sentence: `* stands for any text:
  star* starts with, *wars ends with`, and `title:"star wars"* -tag:sci*`.
- **While the caret is in a pattern no names are suggested**: a suggestion would replace the pattern
  with one exact name.
- **Refused**: `title: needs some text beside the star.` and `title: takes up to 3 stars.`, in the
  error state below.

![F87 star pattern mockup: a pattern in the search box, the help line, a refused star, and the chips as typed](query-language-star-mockup.svg)

## Decided with owner (2026-12-24): a person's Tags

- **Inside `person:( … )`, `tag:` suggests Tags that people have**, each with a people count
  (`9 people`). The chip shows the Tag's name alone, as a video Tag chip does, in the `one person:` box.
- **On the People page, a Tag query filters the People list** (panel 3): the same box, chips and `Edit as
  text` as browse. *Rejected*: a `Tag: Any` dropdown in the People Filters panel, and an `Add a tag…`
  dropdown for several Tags.
- **The panel footer says what Enter does**, for the owner and visitors alike. `Enter filters people` for
  a query of Tags only on the People page; `Enter searches videos` for anything else.
- **On the People page the query chips carry no owner key**, since visitors can use them (F101,
  [clickable-attribute-values-handoff.md](clickable-attribute-values-handoff.md)). The Filters panel's chips keep it.
  The mockup below still draws the key on the query chips.

![F87 person Tag mockup: suggestions inside person brackets, the one person box on browse, and a Tag query filtering the People list](query-language-person-tag-mockup.svg)

| Element | State | Behaviour |
|---|---|---|
| Nav input on People | Tag query, Enter | Filters the list in place; the box keeps its text, the panel closes |
| Chips row on People | query active | Query chips first, then the Filters panel's chips, then `Clear` (at 2+ chips), then `Edit as text` |
| `Clear` | click | Clears the query and the filters, not the sort |
| Filters button | query active | Its count covers the panel's filters only, as on browse |
| People list | query matches nobody | Chips stay; `No people match this query.` and the `Edit query` button |
| People list | query refused (a deleted Tag, or a visitor's link holding an owner-only filter) | Browse's refused-query notice in place of the list |
| A–Z index | query active | Stays: it follows the filtered list, as it does with the Filters panel |

## Mockup

![F87 query language mockup: query mode, error, browse chips, advanced row, empty state, 375px](query-language-mockup.svg)

![F87 search help mockup: field hint under recent searches, the open help with person fields and how often each is known, an unknown field refused](query-language-help-mockup.svg)

Drawn with Cinémathèque tokens at component sizes, text widths measured in the browser.

## Overview

A visitor or the owner types a query into the nav search box (panel 1). Once the text holds a field
condition, operator or parenthesis, the box is in **query mode**: a `query` tag shows in the field and
the panel suggests fields and values instead of showing the All / People / Videos tabs. Enter opens
browse with the query applied. Browse shows the query in F73's chips row (panels 3 to 5), and the same
row on a phone scrolls sideways (panel 6). A query that can't run explains itself in the panel and
does not run (panel 2).

## Layout

- **Nav search box**: unchanged position and size (`max-w-md`, `flex-1`; about 34px tall). Query
  text renders in `font-mono` at 13px while in query mode, so offsets and the error underline line up.
- **`query` tag**: inside the field, left of the clear `×`: `rounded-theme border border-accent px-1
  text-xs text-accent`, 18px tall, vertically centred. The input's right padding grows by the tag's
  width so text never runs under it.
- **Suggestion panel**: the existing dropdown panel (same surface, border, radius, shadow, 70vh max,
  full-width sheet below 640px). Contents top to bottom: group header (`text-xs font-medium uppercase
  tracking-wide text-muted`, as today), suggestion rows (`px-3 py-1.5 text-sm`, sub on the right in
  `text-xs text-muted`), then a footer row (`border-t border-rule px-3 py-1.5 text-xs text-muted`)
  with the key hint on the left and a `Syntax` link on the right.
- **Recent-searches footer** (empty box, focused): under the history rows, a `border-t border-rule px-3
  py-1.5 text-xs text-muted` block. Line 1: `Search by field:` then four field names in
  `font-mono text-xs` and `and more`. Line 2: `Clear history` on the left (as today) and
  `What can I search?` on the right (`text-ink underline`). With no history the footer shows alone.
- **Help** (`Syntax` / `What can I search?` opens it; it sits below any suggestion rows, above the
  footer):
  three groups, each with the panel's group header style, then the operators line and examples.
  - `Video fields`: field names in `font-mono text-[13px] text-ink`, wrapping, two spaces apart.
    Owner-only fields come last in `text-muted`; the header row says `muted: owner only` on the right
    in `text-xs text-muted`. A visitor's list has none, and no note.
  - `Inside person:( … ) · one person`: one row per Person field the viewer may use (`px-3 py-1.5`),
    name in mono on the left, `known for N% of people` on the right in `text-xs text-muted` (the
    suggestion row's sub). Calculated fields (`age`) are listed like stored ones.
  - `Your library's fields`: the owner's mapped video fields, as the first group.
  - Then a `border-t border-rule` block: the operators sentence (today's wording) in `text-xs
    text-muted`, and two examples in mono `text-ink`, one of them a `person:( … )` query.
  - The footer link reads `Hide help` while it's open.
- **Browse chips row**: F73's `data-list-chips` row, unchanged: wraps from `sm` up, one line with
  sideways scroll below `sm`. Query chips come after scope chips and before toolbar-facet chips. After
  the chips: `Clear` (F73, at 2+ chips) then `Edit as text` (`btn-quiet text-xs`, underlined).

## Design tokens used

| Token | Value | Usage |
|---|---|---|
| `--accent` / `text-accent`, `border-accent` | `#e8a33d` | Chip fill; NOT chip outline and text; `query` tag; focused field border |
| `--accent-ink` | `#1a1206` | Text and `×` on a filled chip |
| `--surface` | `#15110e` | Field, panel |
| `--surface-2` | `#181310` | OR group inset; active suggestion row |
| `--rule` | `#2a2622` | Field, panel and OR group borders; dividers |
| `--ink` / `--muted` | `#f3ece1` / `#9b9082` | Text / connectives (`or`, `+`, `( )`), subs, hints |
| `--warn` | `#e2603f` | Error field border, underline, error sentence |
| `--radius` (`rounded-theme`) | 2px | Every box here |
| `font-ui` 12 / 14px, `font-mono` 13px | | Chips and captions / rows / query text |

## Components

| Component | Variant | Props | Notes |
|---|---|---|---|
| `FilterChip` | `filter` (existing) | `label`, `onremove` | Plain query conditions, unchanged |
| `FilterChip` | **`negated`** (new) | `label` (starts with `not `), `onremove` | Transparent fill, 1px `border-accent`, `text-accent`; same 22px height and `×` |
| `QueryChipGroup` (new) | — | `members: (Condition \| Condition[])[]`, `onremove`, `onremovemember`, `lead?`, `negated?` | Inset box `border border-rule bg-surface-2 rounded-theme p-1 gap-1`, 30px tall; members are `FilterChip`s; an AND set is wrapped in muted `(` `)` with muted `+` between; `or` between members; trailing group `×` in `text-ink`. A `person:( … )` bracket sets `lead` (`one person:` in `text-muted`, before the members; a lone AND set drops its `( )`); `negated` makes it `border-accent` with `no one:` in `text-accent` |
| `AdvancedQueryRow` (new) | — | `text`, `onedit` | Same inset box as the group: `Advanced query` in `text-ink text-xs`, then the canonical query in `font-mono text-[13px] text-muted`, truncated with an ellipsis; `Edit as text` link (`text-accent text-xs underline`) after the box |
| Nav search input | query mode | — | Adds the `query` tag and mono text; `role="combobox"`, `aria-activedescendant` (the `TagAddInput` rule: focus stays in the input) |
| Suggestion row | — | `label`, `sub` | Same row as the panel's result rows; a Tag row's sub shows a matched alias and the video count |
| Search help | — | the field list from the server (name, group, owner-only, share known) | The help block of `QuerySuggestPanel`, now fed from the server's field list instead of a hand-written string; rendered by the history dropdown too. Not a new component |

## States and interactions

| Element | State | Behaviour |
|---|---|---|
| Nav input | plain words | Today's live tabbed search, unchanged |
| Nav input | query mode | `query` tag shows; tabs hidden; suggestions for the field under the caret (field names before a `:`, values after) |
| Suggestion | highlighted | `bg-surface-2`; ↑/↓ move the highlight, focus stays in the input |
| Suggestion | Tab or click | Inserts the value at the caret (quoted if it has a space), adds a trailing space, keeps focus |
| Nav input | Enter, valid | Records history, opens browse with the query, closes the panel |
| Nav input | Enter, invalid | Nothing runs; the error stays shown |
| Nav input | error | Border `border-warn`; panel top shows the mono echo with the bad part wavy-underlined in warn, then one sentence in `text-sm text-warn`, then `Did you mean` rows (Tab or click replaces the bad part). Ambiguous name: the rows list each match with a distinguishing sub |
| Nav input | error echo markup | The echo is three text nodes (before, bad part, after) sliced at the parse response's offsets; never `{@html}` |
| Nav input | focused, empty | Recent searches (as today) plus the field-hint footer; with no history, the footer alone |
| `What can I search?` / `Syntax` | click | Opens the help in the same panel, focus stays in the input; the link becomes `Hide help` |
| Help | typing | In query mode the help stays open until hidden (suggestions show above it). Typing plain words closes it and the live results return |
| Help | field list loading | The groups render once the list arrives; the operators and examples show at once |
| Nav input | unknown field | The error state below with the unknown-field copy, followed by `See what you can search` (`underline`) that opens the help |
| Nav input | parse pending | Previous suggestions stay; no spinner under 300ms, then the panel's existing pulse rows |
| Chip `×` (plain or NOT) | click | Removes that condition; focus moves to the next chip, else `Edit as text` |
| Member chip `×` in a group | click | Removes that member. A group left with one member becomes a plain chip; an AND set left with one chip loses its parentheses |
| Group `×` | click | Removes the whole group |
| `Edit as text` | click | Puts the query, with current names, into the nav box in query mode, focused, caret at the end |
| Toolbar facet | changed | Adds or updates its chip (F73 behaviour) |
| `Clear` | click | Clears the query, scope and facets (F73: not the sort) |
| Browse, query matches nothing | — | Chips stay; message `No videos match this query.` (`py-16 text-center text-sm text-muted`) and an `Edit query` button (`btn-ghost px-3 py-1.5 text-sm`) that does what `Edit as text` does. F73's `Clear filters` copy stays for facet-only filters |
| Browse, query refused (shared link with an owner-only part, a stale name, too large) | — | A notice above the grid, `rounded-theme border border-warn bg-surface px-3 py-2 text-sm text-ink`, saying why in one sentence (copy below), with `Edit query`. No grid, no partial results |

**Copy** (sentence case, no "Error:" prefix):
- Unknown name: `No Tag called "sciencefiction".` (and `No person called …`, `No studio called …`)
- Ambiguous: `More than one person is called "Sam Lee". Pick one.`
- Unknown field: `"genre" isn't something you can search by.` then the link `See what you can search`
- A video field inside `person:( … )`: `"duration" isn't a person field. Use it outside the brackets.`
- Field hint: `Search by field: tag: person: studio: year: and more` · link `What can I search?`
- Coverage: `known for 64% of people` (whole percent; `known for under 1% of people` below 1%)
- Brackets: `This query has an unclosed bracket.`
- Range: `Use a range like duration:20m..1h.`
- Owner-only (visitor): `Part of this query is only available to the owner.`
- Too large: `This query is too long to run. Try splitting it.`

## Responsive behaviour

| Breakpoint | Changes |
|---|---|
| ≥ 640px | Panel drops under the box; chips row wraps; group boxes never split across lines (a group wraps as a unit) |
| < 640px (375px frame: 327px content) | Header row 1 = wordmark + search; the query text scrolls inside the field and the `query` tag stays visible. Panel is the full-width sheet. Chips row is one line and scrolls sideways; a group is one unit in the scroll |

## Edge cases

- **Long names**: chip labels truncate at `max-w-[12rem]` with a `title`, inside groups too.
- **Many members**: a group grows; on desktop it wraps as a unit to its own line. No member limit
  in the UI; the spec's limits refuse oversize queries first.
- **Bare words**: a bare word's chip reads `comedy · title or Tag`, all in the chip's own text
  colour (no opacity on text). Not drawn in the mockup; it is a plain `FilterChip` with that label.
- **Only negations**: chips show only NOT chips; the count line reads normally.
- **Names change**: chips show current names (the parse response), never the typed spelling.
- **Slow parse on browse**: the previous chips stay until the new parse returns; the grid uses its
  existing loading state.

## Animation / motion

None new. Chips appear and disappear without transitions, as F73 chips do.

## Accessibility notes

- **Focus order** on browse: toolbar controls → chips left to right (a group: its member chips, then
  the group `×`) → `Clear` → `Edit as text` → count line.
- **ARIA**:
  - Nav input in query mode: `role="combobox"`, `aria-expanded`, `aria-controls` the suggestion
    listbox, `aria-activedescendant` the highlighted row; `aria-describedby` points at the error
    sentence when there is one.
  - The `query` tag is `aria-hidden`; an `sr-only` live region says `Query mode` once on entry.
  - Group: `role="group"` with `aria-label="Any of: science-fiction and fantasy, or action"`; group
    `×`: `aria-label="Remove group: science-fiction and fantasy, or action"`.
  - NOT chip `×`: `aria-label="Remove filter: not comedy"`.
  - Advanced row: the full query text in `aria-label`; `Edit as text` is a button.
  - `What can I search?`, `Syntax` and `Hide help` are buttons with `aria-expanded` and
    `aria-controls` the help block. The help's groups are headed lists (`<h3>`-level text in the
    panel's header style, then a `<ul>`), so a screen reader can jump between groups.
  - Owner-only is said in words (`muted: owner only`), not by colour alone.
- **Not colour alone**: NOT reads `not …`; errors carry a sentence as well as the underline and border.
- **Target size**: chip `×` keeps F73's current size (HOLODEX-593 tracks the 24px fix for all chips).

## Cinémathèque QA checklist

1. `[agent]` Query mode: typing `tag:comedy duration:<2m` shows the `query` tag and Tag suggestions; tabs hidden.
2. `[agent]` Tab inserts `science-fiction` at the caret; Enter opens browse with the query.
3. `[agent]` `tag:sciencefiction` shows the warn border, underline, sentence and `science-fiction` fix; Enter does nothing.
4. `[agent]` Browse for query 1 draws the group box with `( … + … ) or …`, the outlined `not comedy`, and `Harrison Ford`, measured: chips 22px, group 30px.
5. `[agent]` Removing `fantasy` turns `( science-fiction + fantasy )` into `science-fiction`; removing a second member collapses the group into a plain chip.
6. `[agent]` A three-level query shows the Advanced query row only; `Edit as text` fills the nav box.
7. `[agent]` 375px: the chips row scrolls sideways on one line with no page overflow; the `query` tag stays visible in a long query.
8. `[human]` Read query 1's chips aloud with a screen reader; the group label states the logic.
9. `[agent]` Focusing the empty box shows recent searches and the field-hint footer; `What can I search?` opens the help without moving focus.
10. `[agent]` The help lists every field the server accepts (compare with the parser's field list), and a Person field shows `known for N% of people`.
11. `[agent]` As a visitor, the help has no owner-only field and no `muted: owner only` note.
12. `[agent]` `genre:drama` shows the unknown-field sentence and `See what you can search`, which opens the help; Enter does nothing.
13. `[agent]` 375px: the help fits the full-width sheet with no sideways scroll; coverage text doesn't collide with long field names.
14. `[agent]` Browse for `tag:comedy person:(age:>30 age:<40) -person:(age:<30)` draws the `one person:` box (30px, two Age chips joined by `+`, no `( )`) and the accent-outlined `no one:` box; removing `Age: <40` leaves `person:(age:>30)`, and the box `×` removes the bracket.
15. `[agent]` `person:(tag:` suggests only Tags people have, each with `N people`; `person:(tag:"story time" age:<40)` draws the `one person:` box with `story time` and `Age: <40`.
16. `[agent]` On People, `tag:"story time"` shows `Enter filters people`; adding `duration:<2m` changes it to `Enter searches videos`. Enter does what it says.
17. `[agent]` People filtered by a Tag query plus `Linked`: only `Linked` carries the key, `Clear` removes both, Back restores both.
18. `[agent]` As a visitor on People, `tag:"story time"` shows `Enter filters people` and filters the list; opening an owner's link that also holds `Linked` shows the refused notice, not a list without it.
