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
- [x] backend → `{cmd,internal,providers}/**` — `GET /studios/{id}/card` + `CountFilmsForStudio`; completeness-queue studio rows carry `logo_url` + `image_halo`; search studio hits carry image URLs (one batched read)
- [x] frontend → `web/src/**` — `EntityHoverChip` + `hoverCard.svelte.ts` (PersonLinkChip rides it); `StudioHoverCard` + `StudioLinkChip`; `StudioLogoBox` `size`/`decorative`; mounted on media, film, `/studios` list + table, `/search`, studio hero, completeness queue
- [x] testing `testing-strategy` — §46; W1–W4 + Go card/queue/search tests; 1185 web tests, Go api+repo green; stale-card-on-reused-row test mutation-checked; live QA on the stress fixture
- [x] security — `/security-review` 2026-12-06: no findings; the card is a strict subset of the public `GET /studios/{id}`

## Up next — ordered (position = priority)

1. [x] [human] Owner look in Cinémathèque: "Looks good, ready" (2026-12-06)
2. [ ] [testing] §46.4 geometry rungs (`studio-card-no-page-overflow`, `studio-card-inside-gutter`) and a rerun of `person-card-open` after the `data-hover-chip` rename

## Session log — newest first (cap: last 8 sessions; older → archive/)

### 2026-12-06 · build F94: backend, frontend, review, security
- skills: general-purpose subagents (backend queue/search images; frontend build), live QA on backend-stress (reseeded: the old fixture was dirty at migration 79), code-review high --fix, security-review (subagent)
- code-review: fixed a stale card on index-keyed windowed rows (`EntityHoverChip` resets on a key change, with a test); skipped the wordmark link's `title` tooltip doubling the card (HOLODEX-411's caption rule, and the only name on touch).
- owner approved the built feature ("Looks good, ready"); PR #620 marked ready for review.
- handoff: Ready for review on PR #620; on merge, pin nothing (no architecture section) and take Up next 2 (geometry rungs) as its own small follow-up.

### 2026-12-06 · design F94, build the card endpoint, cross into build
- skills: Explore subagent (person card + studio sites map), show_widget mockups (layout A/B, wordmark cap), question cards (layout, scope, wordmark cap, sign-off), general-purpose subagents (spec + handoff + SVG; backend endpoint; doc revisions), implement, code-review, security-review
- handoff: Crossed into build — design signed off at 63e7a0b7; backend endpoint is in the working tree. Start at Up next 1.
