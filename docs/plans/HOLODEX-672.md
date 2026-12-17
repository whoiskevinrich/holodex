---
# Flightplan worklog — one epic, one worklog, one definition of done.
key: HOLODEX-672
status: in-progress
profile: feature
depends-on: [HOLODEX-671]
release_note: A typed provider ID finds its record again, and the match pickers no longer search until you press Enter, so opening one spends no provider requests.
---

# HOLODEX-672 · Typed ID finds its record; pickers search only on Enter

Done means a typed `<provider>:<id>` or bare `<id>` reaches the provider as its search text as well as
the ID, and no enrichment picker (detail pages or review queue) searches when it opens.

**Design package:** [spec F96](../specs/enrich-picker-id-search.md) (RD1, RD5–RD7, P0-2, P0-5) and
[F47](../specs/enrichment-review-workflow.md) (RD1, P0-2, P0-4 amended) · no architecture (no
technology fork) · [design handoff](../design/enrich-picker-id-search-handoff.md) (Open state,
Interaction) · [contract row 202](../specs/metadata-provider-contract.md) ·
[testing-strategy §51](../testing-strategy.md) I2, I5, I7, I9

Owner decisions, 2026-12-17: option 1D (send the typed text) over 1A (fetch the record by ID);
option 2A (no search on open), on condition that typed title, studio and people searches keep
working; the review queue waits for Enter too.

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**`
- [/] design `design-handoff` → `docs/design/**` — awaiting the owner's build check
- [x] backend → `{cmd,internal,providers}/**`
- [x] frontend → `web/src/**`
- [x] testing `testing-strategy`

## Up next — ordered (position = priority)

1. [ ] [design] Owner compares the built Open state with the 2A mockup and signs off — `docs/design/enrich-picker-id-search-handoff.md`
2. [ ] [—] Sweep HOLODEX-672 to Done on merge — `docs/plans/HOLODEX-672.md`

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-17 · build
- skills: holodex-jira, code-review, holodex-ship
- handoff: Built and verified: the core sends a typed ID as query and external ID, the TMDB sidecar never word-searches that ID, and every picker opens with "Press Enter to search". Waiting on the owner's build check before the PR.
