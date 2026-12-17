---
# Flightplan worklog — one epic, one worklog, one definition of done.
key: HOLODEX-666
status: in-progress
profile: feature
depends-on: []
release_note: In a video's provider picker you can now type a provider ID (603, tmdb:603, tt0133093) or paste the provider's page link to find that film in one request, and every provider picker now searches only when you press Enter, not as you type.
approved:
  design:
    on: 2026-12-16
    at: e931328d
---

# HOLODEX-666 · Enrichment picker: search by ID, and search on Enter

Done means the video picker looks up a typed provider ID or pasted provider link in one request, and
every enrichment picker searches only when Enter is pressed.

**Design package:** [spec F96](../specs/enrich-picker-id-search.md) · no architecture (no technology fork) · [design handoff](../design/enrich-picker-id-search-handoff.md) · [testing-strategy §51](../testing-strategy.md)

Design sign-off: the owner chose options B and C from the side-by-side render in the session, then
set the goal "merge a PR with options B plus C. Additionally, treat any entries with numbers as ids.
Example `603` should be functionally equivalent to `tmdb:603`" (2026-12-16).

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**`
- [x] design `design-handoff` → `docs/design/**`
- [x] backend → `{cmd,internal,providers}/**`
- [x] frontend → `web/src/**`
- [x] testing `testing-strategy`

## Up next — ordered (position = priority)

1. [ ] [—] Sweep HOLODEX-666 to In Review on ready and Done on merge — `docs/plans/HOLODEX-666.md`

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-16 · design for search by ID and search on Enter
- skills: holodex-jira, design-handoff, holodex-ship, holodex-preview, code-review, handoff
- handoff: Built, tested, and the owner confirmed the build matches the approved mockup. PR #638 is ready and merges once CI is green; then check HOLODEX-666 reached Done. Follow-up HOLODEX-667 covers the other pickers.
