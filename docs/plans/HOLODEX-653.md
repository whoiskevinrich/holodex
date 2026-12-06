---
key: HOLODEX-653
status: in-progress
profile: full
depends-on: []
release_note: "Hovering a studio now opens a card with its logo, video and film counts, other names and links to its provider pages, and the studio logo looks the same on every page that shows a studio."
approved:
  design:
    on: 2026-12-06
    at: 63e7a0b7
---

# HOLODEX-653 · Studio hover card (F94) and one studio logo box everywhere

The studio sibling of the F68 person hover card. Every studio link gets the same pop-out card as a
person link, and every page that shows a studio draws its image through the one `StudioLogoBox`.
Owner decisions (2026-12-05/06): layout A (person parity); a card-only 128 px logo cap; clickable
provider chips; the card on media/film link cards, `/studios` rows and table, `/search` page rows;
the logo box also on search rows (dropdown included), the `/studios` table, the studio page hero and
the completeness queue.

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**` — `docs/specs/studio-hover-card.md` (F94), RD1–RD11, no open questions
- [~] architecture `architecture` → `docs/architecture/**` — no technology fork (rides F68's card pattern)
- [x] design `design-handoff` → `docs/design/**` — `studio-hover-card-handoff.md` + `studio-hover-card-mockup.svg`; owner signed off 2026-12-06 ("Yes, build it")
- [/] backend → `{cmd,internal,providers}/**` — `GET /studios/{id}/card` + `CountFilmsForStudio` built and tested; queue `logo_url`/`image_halo` and search-row images still to do
- [ ] frontend → `web/src/**`
- [/] testing `testing-strategy` — `docs/testing-strategy.md` §46 written; tests to land with the build
- [ ] security — new public read endpoint, same posture as `/people/{id}/card`

## Up next — ordered (position = priority)

1. [ ] [backend] Completeness queue rows carry `logo_url` + per-role `image_halo`; search studio rows carry images
2. [ ] [frontend] Shared `EntityHoverChip` + `hoverCard.svelte.ts`; `PersonLinkChip` rides it; `StudioHoverCard` + `StudioLinkChip`
3. [ ] [frontend] `StudioLogoBox` `size` (`md`/`sm`/`card`) + `decorative`; mount on every site in the handoff tables
4. [ ] [testing] §46 tests W1–W4, Go A1+; live QA items 1–19
5. [ ] [security] `/security-review` on the card endpoint

## Session log — newest first (cap: last 8 sessions; older → archive/)

### 2026-12-06 · design F94, build the card endpoint, cross into build
- skills: Explore subagent (person card + studio sites map), show_widget mockups (layout A/B, wordmark cap), question cards (layout, scope, wordmark cap, sign-off), general-purpose subagents (spec + handoff + SVG; backend endpoint; doc revisions), implement
- handoff: Crossed into build — design signed off at 63e7a0b7; backend endpoint is in the working tree. Start at Up next 1.
