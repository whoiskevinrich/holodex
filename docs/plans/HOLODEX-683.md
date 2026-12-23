---
key: HOLODEX-683
status: in-progress
profile: feature
depends-on: []
release_note: The Films list now says when you have the full film, and shows Unavailable for a film with no files.
---

# HOLODEX-683 · Films list says when the full film is available

Done means each card on `/films` reads `Full film`, `Full film - 2 scenes`, `2 scenes` or
`Unavailable`, matching the files the library holds.

**Design package:** [films-entity.md P0-6](../specs/films-entity.md) ·
[films-entity-handoff.md §1](../design/films-entity-handoff.md) · no architecture (no technology fork) ·
[testing-strategy §54](../testing-strategy.md)

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**` — films-entity P0-6
- [~] design `design-handoff` → `docs/design/**` — no mockup: one text label changes, with the owner's exact wording from the request; the handoff's card line is updated
- [x] backend → `{cmd,internal,providers}/**` — `has_full_film` on the film payload
- [x] frontend → `web/src/**` — `filmAvailability`; all four labels seen on the stress fixture, desktop, and the two full-film ones at mobile width
- [x] testing `testing-strategy` — §54

## Up next — ordered (position = priority)

1. [ ] [—] Merge the PR once CI is green — `docs/plans/HOLODEX-683.md`

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-23 · session
- skills: code-review, handoff
- handoff: the films list label is built and tested; a missing or trashed file doesn't count as available. The PR just needs CI and a merge.

## Dropped — newest first (the reason is the point)
