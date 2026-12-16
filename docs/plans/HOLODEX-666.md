---
# Flightplan worklog — one epic, one worklog, one definition of done.
key: HOLODEX-666
status: in-progress
profile: feature
depends-on: []
release_note:
approved:
  design:
    on: 2026-12-16
    at: PENDING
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
- [ ] backend → `{cmd,internal,providers}/**`
- [ ] frontend → `web/src/**`
- [ ] testing `testing-strategy`

## Up next — ordered (position = priority)

1. [ ] [backend] ID reading in enrich.Service.Resolve, video handler flag, TMDB unknown-ID — `internal/enrich/idquery.go`
2. [ ] [frontend] Enter searches, idSearch placeholder — `web/src/lib/components/enrichment/EnrichPicker.svelte`
3. [ ] [—] Sweep HOLODEX-666 to In Review on ready and Done on merge — `docs/plans/HOLODEX-666.md`

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-16 · design for search by ID and search on Enter
- skills: holodex-jira, design-handoff, holodex-ship
- handoff: Spec F96, the handoff and its mockup, and testing §51 have landed. Follow-up HOLODEX-667 covers the other pickers. Build is next.
