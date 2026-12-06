# Spec: Studio hover card (F94)

**Status**: Draft
**Phase**: Phase 3 (presentation). The studio sibling of [F68, the person hover card](person-hover-card.md):
same trigger behaviour, studio facts. Rides studio images (F51), studio aliases (F43) and unified
external ids (F60). No new subsystem.
**Owner**: Project owner
**Date**: 2026-12-05
**Jira**: [HOLODEX-653](https://whoiskevinrich.atlassian.net/browse/HOLODEX-653)
**Feature block**: **F94**. Hovering (or focusing) a studio link opens a small floating **hover
card**: the studio's logo, its name, how many videos and films it has, the names it is also known
as, and a link row (Videos · Films · its provider pages). The studio's logo is also drawn the same
way everywhere a studio appears in a row or heading.

**Design handoff**: [studio-hover-card-handoff.md](../design/studio-hover-card-handoff.md).
**Test plan**: [testing-strategy §46](../testing-strategy.md#46-studio-hover-card-f94-holodex-653).
**Architecture**: none. There is no technology fork: the card reuses F68's mechanism, and its data
is one more small public read beside F68's.

---

## Problem Statement

A studio is linked from the media page, the film page, the Studios list and the search page, but
only some of those places show its logo, and none of them tells the viewer anything more than the
name and a video count. To learn what else a studio goes by, whether it has films, or where its
provider page is, the viewer has to open the studio's page and come back. People already have a
hover card for exactly this (F68), so a studio link now feels flatter than the person link beside
it.

The logo is also drawn four different ways. The media and film pages and the Studios list show it
at one size, with one fallback order. The search page shows no logo at all, the studio's own page
shows none beside its name, and the owner's completeness queue draws only the small icon, never
the logo.

## Goals

1. **Recognition without navigation.** From any studio link on the surfaces below, one hover shows
   the logo, the counts and the other names, and offers a hop to the studio's Videos or Films, or
   to a provider page.
2. **Parity with the person card.** A studio card opens, closes, places itself and behaves for
   keyboard and touch exactly as a person card does. Only one card of either kind is open at once.
3. **One logo, drawn one way.** Wherever a studio appears in a row or a heading, its image follows
   the same rule: the logo if there is one, else the icon, else a monogram; never cropped; sized
   for the place it sits.
4. **Cheap.** The card's facts cost one small request per studio per session, and no page's own
   payload grows.

## Non-Goals

- **The nav search dropdown gets no card.** It is itself a floating panel, and F68 already ruled
  out a card inside one (F68 RD6). It does get the logo (P0-6).
- **The studio's own page gets no card.** The page is everything the card would show.
- **Owner actions.** Nothing on the card edits, refreshes or decides. The header is the link to the
  studio's page, where every owner control already is.
- **A studio value with no linked studio.** On the media page, a studio field whose value matches no
  studio record stays plain text: there is no studio to show a card or a logo for.
- **Film and tag cards.** Film may follow with its own facts. Tag has no image.
- **Touch long-press.** No hover, no card; the link works.

## Resolved Decisions

Approved by the owner on 2026-12-05 from the mockup now in the design handoff.

| # | Decision | Rationale |
|---|---|---|
| RD1 | **Layout A, "person parity".** The card is the person card's frame with studio content: the logo at its usual height in the slot where a person's headshot sits, then the name, the counts line and up to three other names, then a link row. | One card shape across entities. The owner picked it over a logo-on-top layout. |
| RD2 | **A wordmark logo keeps the name beside it in the card.** Elsewhere a logo that already spells the studio's name (at least twice as wide as tall) replaces the caption. In the card the name always shows, and screen readers hear it once. | The card is a label: its job is to say the name. |
| RD3 | **Counts line: "N videos · N films".** The films part appears only when the studio has at least one film. | The person card's rule: absent is absent. |
| RD4 | **Link row: Videos · Films · one badge per provider page.** Films only when there is at least one. The header (logo and name) is the link to the studio's page. Each provider badge is clickable, as on the person card: it opens the studio's page on that provider in a new tab. A badge is not clickable only when the provider offers no page for studios, and then it reads "Known to" and the provider's name, e.g. "Known to provider-1" (owner ask, 2026-12-06). | Same as F68 RD4. |
| RD5 | **Trigger behaviour identical to F68.** The F68 timings, focus, dismissal, single-open, touch and placement rules apply unchanged (F68 RD9, RD10, R2, R3). A person card and a studio card never show at once. | One hover-card behaviour in the app ([ui-vocabulary, "Hover card"](../reference/ui-vocabulary.md)). |
| RD6 | **Surfaces with the card:** the studio on the media page, the studio on the film page, the Studios list rows, the Studios table view's name cell, and the studio rows on the search page. | Every place a studio is a link to its page, except the two below. |
| RD7 | **Surfaces without the card:** the nav search dropdown (logo only) and the studio's own page. | F68 RD6; the page is the card. |
| RD8 | **One logo drawn one way, at two sizes.** Full size (48 px tall) on the media and film pages, in the Studios list rows and beside the studio page's heading. A small size (24 px tall) on the search page rows and dropdown, the Studios table view and the completeness queue. In each the logo comes first, then the icon, then the monogram. | The owner asked for the logo everywhere a studio appears. The queue showed only the icon before. |
| RD9 | **The card's facts are public and private to the browser.** A visitor sees the same card as the owner. The browser may keep a card's facts for a few minutes; no shared cache may. | Nothing on the card is owner-only, matching the Studios list. |
| RD10 | **While loading, the card shows the logo's empty slot and the name only.** It fills in where it stands. A failed load closes the card quietly and the next hover tries again. | Same as F68. |
| RD11 | **In the card a logo is at most 128 px wide** (decided 2026-12-06). A 4:1 wordmark draws 128 × 32 and the name keeps about 124 px, roughly fifteen letters. Square logos, icons and the monogram are unchanged, and every full-size logo outside the card keeps its 192 px cap. | At 192 px a wide wordmark left the name only a few letters. |

## User Stories

**Viewer (visitor or owner)**

- As a viewer on a media page, I want to hover the studio and see its logo, its counts and what else
  it is called, so I know who made this without leaving the page.
- As a viewer, I want to jump from the card to the studio's Videos or Films, or to its provider
  page, so the card saves a navigation.
- As a viewer scanning the Studios list or the search results, I want the same card on each row, so
  I can tell similar names apart.
- As a keyboard user, I want the card when I Tab onto the studio link, and to Tab into its links.
- As a viewer on a tablet, I want the link to just work.
- As a viewer, I want each studio's logo drawn the same way wherever it appears, so I recognise it.

**Edge cases**

- A studio with no logo and no icon shows its monogram, in the card and in every row.
- A studio with no films shows no films count and no Films link.
- A studio with no other names shows no "also known as" line.
- A studio with no provider pages shows no badges; the link row still has Videos.
- A very wide wordmark is held to 128 px in the card (RD11); a name longer than the room left
  shortens with an ellipsis and the full name is still in the link's tooltip.

## Requirements

### Must-Have (P0)

**P0-1 The card opens and closes as a person card does.**
- [ ] Hovering a studio link on an RD6 surface for 250 ms opens its card; leaving sooner opens
  nothing.
- [ ] Leaving both the link and the card for 150 ms closes it; coming back within that keeps it.
- [ ] Keyboard focus on the link opens the card at once. Tab moves through the card's links in
  order, and Tab past the last one closes it.
- [ ] Escape or a click outside closes it, and focus goes back to the link if it was in the card.
- [ ] Opening any hover card, person or studio, closes the one already open.
- [ ] Clicking the link always navigates; the card never gets in the way.
- [ ] On a touch screen no card ever opens.

**P0-2 The card is always fully on screen.** It opens below the link, flips above when it doesn't
fit below but does fit above, and moves left rather than run past the window's right edge.
- [ ] A studio row at the bottom right of the window shows a whole card.
- [ ] An open card never gives the page a sideways scroll.

**P0-3 The card says who the studio is (RD1–RD4).**
- [ ] The header shows the logo (or icon, or monogram) at 48 px tall, the name (its chosen display
  spelling if the owner picked one), "N videos" and, when there are any, "N films", and up to three
  other names as "also known as A, B, C".
- [ ] A wordmark logo keeps the name beside it, and a screen reader announces the name once.
- [ ] The header is one link to the studio's page.
- [ ] The link row is Videos, then Films (only with at least one film), then one badge per provider
  page in the app's usual provider order. Videos and Films land on those sections of the studio's
  page, as the person card's do.
- [ ] Clicking a provider badge opens the studio's page on that provider in a new tab, and the app
  stays where it was. A badge is not clickable only when the provider offers no page for studios;
  it then says "Known to" and the provider's name (RD4, owner ask 2026-12-06).
- [ ] A missing fact leaves nothing in its place: no "—", no "0 films", no empty line.

**P0-4 Loading and failure (RD10).**
- [ ] The card opens on time even while its facts are loading, showing the logo's empty slot and
  the name.
- [ ] The facts for a studio are fetched once per session, however often it is hovered.
- [ ] Leaving before the facts arrive cancels the request. A failed request closes the card without
  a message, and the next hover asks again.

**P0-5 The card is on every RD6 surface and no RD7 surface.**
- [ ] Media page studio, film page studio, Studios list row, Studios table name cell, search page
  studio row: each opens a card.
- [ ] The nav search dropdown and the studio's own page never open one.
- [ ] A Studios list row still navigates from anywhere on the row.

**P0-6 One logo, drawn one way (RD8).**
- [ ] Every surface in RD8 draws a studio's image the same way: logo, else icon, else monogram on
  the plate; any image drawn whole, never cropped; the owner's halo choice honoured.
- [ ] The small size is 24 px tall and at most 96 px wide; the full size 48 px tall and at most
  192 px wide, except in the card, where it is at most 128 px wide (RD11).
- [ ] The search page rows, the nav search dropdown, the Studios table view and the completeness
  queue show the logo, at the small size, before the name.
- [ ] The studio's own page shows the logo, at full size, beside its name.
- [ ] Where the name is written beside the image, the image is not announced separately.

**P0-7 The card is public (RD9).** A visitor's card is identical to the owner's. The browser may
reuse a card's facts for five minutes; nothing between the browser and the server may.

**P0-8 Looks.** The card uses the person card's frame, colours and type, in Cinémathèque.

### Nice-to-Have (P1)

- None.

### Future Considerations (P2)

- **A film card** on film links, reusing the same trigger.
- **The card in the nav search dropdown**, once a card-in-a-panel posture exists (shared with F68).
- **Touch long-press.**

## Success Metrics

A single-owner instance, so concrete checks instead of adoption numbers:

- **Leading:** during human QA, the owner reaches for the card on a media page and a Studios list
  row and uses a link from it at least once; no horizontal-overflow regression in the geometry
  harness.
- **Lagging:** a month of use with no bug filed against a studio card or a mis-drawn logo.

## Open Questions

- None. OQ1 (a narrower wordmark cap in the card) was decided on 2026-12-06 as RD11.

## Timeline / routing

| Gate | Artifact | Status |
|---|---|---|
| Spec | this document | drafted |
| Design | [studio-hover-card-handoff.md](../design/studio-hover-card-handoff.md) + [SVG](../design/studio-hover-card-mockup.svg) | drafted; layout approved 2026-12-05 |
| Architecture | none (no technology fork) | `[~]` skip |
| Testing strategy | [§46](../testing-strategy.md#46-studio-hover-card-f94-holodex-653) | drafted |
| Security review | one new public read; check it exposes nothing the Studios list doesn't | pending |
