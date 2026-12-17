---
# Flightplan worklog — one epic, one worklog, one definition of done.
key: HOLODEX-669
status: in-progress
profile: backend
depends-on: [HOLODEX-671]
release_note: A video whose title looks like an ID, opened from the enrichment review queue, now searches its title instead of looking it up as an ID.
---

# HOLODEX-669 · Review-queue video picker: the opening search can be read as a provider ID

Done means a video's picker, opened from the review queue on the video's own title, searches that
title as words even when it is all digits.

**Design package:** [spec F96](../specs/enrich-picker-id-search.md) RD1 widened · no architecture (no technology fork) · no design (no UI change) · [testing-strategy §51](../testing-strategy.md) I8

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**`
- [x] backend → `{cmd,internal,providers}/**`
- [x] testing `testing-strategy`

## Up next — ordered (position = priority)

1. [ ] [—] Sweep HOLODEX-669 to Done on merge — `docs/plans/HOLODEX-669.md`

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-16 · fix
- skills: code-review, holodex-ship
- handoff: Fixed. The video resolve handler treats the video's own title as the opening search, the same as the person, studio and film pickers. Tested with a mutation check; the PR is next, stacked on HOLODEX-671.
