---
# Flightplan worklog — one epic, one worklog, one definition of done.
key: HOLODEX-671
status: in-progress
profile: backend
depends-on: [HOLODEX-667]
release_note: Searching a match picker by ID now shows just the record with that ID, not other search results that hid it.
---

# HOLODEX-671 · Search by ID shows extra results that hide the exact match

Done means an ID typed into a match picker shows only the record with that exact ID whenever the
provider returns it.

**Design package:** [spec F96](../specs/enrich-picker-id-search.md) P0-2 widened · contract §2.3 `hint.external_ids` row · no architecture (no technology fork) · no design (no UI change) · [testing-strategy §51](../testing-strategy.md) I7

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**`
- [x] backend → `{cmd,internal,providers}/**`
- [x] testing `testing-strategy`

## Up next — ordered (position = priority)

1. [ ] [—] Sweep HOLODEX-671 to Done on merge — `docs/plans/HOLODEX-671.md`

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-16 · fix
- skills: code-review, holodex-ship
- handoff: Fixed. A looked-up ID goes to the provider alone, and only an exact-ID candidate is returned when there is one. Tested, including two mutation checks; the PR is next.
