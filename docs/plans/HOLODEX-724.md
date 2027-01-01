---
key: HOLODEX-724
status: in-progress
profile: feature
depends-on: []
release_note: Sort the Films page by number of scenes, full film or release year, in either direction.
---

# HOLODEX-724 · Sort the Films page by scenes, full film or release year

Done means everyone can order `/films` by scenes, full film or release year, either way, from the
existing Sort dropdown, with Name and Random working as before.

**Design package:** [films-entity.md P0-6](../specs/films-entity.md) ·
[films-entity-handoff.md §1](../design/films-entity-handoff.md) ·
[mockup](../design/films-sort-mockup.svg) · no architecture (no technology fork)

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**` — films-entity P0-6
- [x] design `design-handoff` → `docs/design/**` — films-entity-handoff §1 and its mockup
- [ ] backend → `{cmd,internal,providers}/**`
- [ ] frontend → `web/src/**`
- [ ] testing `testing-strategy`

## Up next — ordered (position = priority)

1. [ ] [—] Build the six sorts — `internal/repo/films.go`, `web/src/lib/listState.ts`

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2027-01-01 · session
- skills: manager-check, implement
- handoff: the design is written; build the six sorts next.

## Dropped — newest first (the reason is the point)

- Sorting by full release date: the owner chose the year, which is what the card shows (2027-01-01).
- A separate direction button: the owner chose direction in each label, like every other list (2027-01-01).
