---
key: HOLODEX-708
status: in-progress
profile: feature
depends-on: []
release_note: Search text you type on a list no longer filters the page you open next, and Back brings your list's filters back.
---

# HOLODEX-708 · Keep each page's filters to itself

Text typed in the search box on a list stays there when a details page opens, and filters that page's videos. Done
when every page keeps its own filters, and Back restores the list as it was left.

**Plan:** [attribute-values-and-filters.md](attribute-values-and-filters.md), slice 1. The coordinator session owns
this worklog.

## Decisions (owner, 2026-12-30)

Q11, Q12 and Q13 in the plan.

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**`
- [~] design — nothing new to look at: the search box empties and lists restore, with no new control or layout
- [~] backend — the list endpoints already take the search text
- [x] frontend → `web/src/**`
- [x] testing `testing-strategy`

## Up next — ordered (position = priority)

1. [ ] [—] Merge the PR, as the owner asked, once CI passes
2. [ ] [—] Start slice 2 (HOLODEX-709) from the merged `main`

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-30 · session
- skills: coordinate, implement, write-spec, testing-strategy, code-review, handoff
- handoff: The leak reproduced on People, Studios and Tags, and the spec is settled as NS7 in nav-search-live-filter.md. The design gate is skipped, so no sign-off was needed. Built, reviewed and tested; the coordinator also decided that a run moving on by itself keeps the text in the box. Next is merging the PR once CI passes.
