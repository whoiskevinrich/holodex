---
# Flightplan worklog — one epic, one worklog, one definition of done.
key: HOLODEX-673
status: in-progress
profile: feature
depends-on: [HOLODEX-672]
release_note: The enrich picker has a Search button beside the search box, for every provider; it searches exactly when Enter would.
approved:
  design:
    on: 2026-12-17
    at: 0029859b
---

# HOLODEX-673 · Search button in the Enrich picker

Done means every "Enrich from {provider}" picker shows a **Search** button beside the box that does
what Enter does when Enter searches, is disabled where Enter would apply a match, and leaves Enter's
own behaviour unchanged.

**Design package:** [spec F96](../specs/enrich-picker-id-search.md) (RD4 reworded, RD8, P0-5) · no
architecture (no technology fork) · [design handoff](../design/enrich-picker-id-search-handoff.md)
("Search button", [mockup](../design/enrich-picker-search-button-mockup.svg)) ·
[testing-strategy §51](../testing-strategy.md) risk 8, W1

Owner's ask, 2026-12-17: a button to search the provider, for all providers, intuitive, doing the same
as Enter, with Enter unchanged. Agent's reading: the button is Enter's *search*, disabled where Enter
would apply, because a button labelled Search that applied a match would surprise.

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**`
- [x] design `design-handoff` → `docs/design/**`
- [~] backend → `{cmd,internal,providers}/**` — no backend change; the picker's search calls are unchanged
- [x] frontend → `web/src/**`
- [x] testing `testing-strategy`

## Up next — ordered (position = priority)

1. [ ] [—] Mark the PR ready once CI passes (sweeps HOLODEX-673 to In Review) — `docs/plans/HOLODEX-673.md`
2. [ ] [—] Sweep HOLODEX-673 to Done on merge — `docs/plans/HOLODEX-673.md`

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-17 · build
- skills: holodex-ship, holodex-jira, code-review, implement
- handoff: Built and verified in the browser on all five picker mounts (person, studio, film, media, review queue) across providers alpha/bravo/delta and an erroring one (search by click, Enter unchanged, dismissed retry, error retry, 375px with a 40-character provider name). Crossed into build — design signed off at 0029859b (owner: "Approve, open PR"); draft PR #647 open. Start at marking the PR ready once CI passes.
