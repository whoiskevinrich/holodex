---
# Flightplan worklog — one epic, one worklog, one definition of done.
key: HOLODEX-674
status: in-progress
profile: ui
release_note: The darkened edges and film grain that sat over every page are gone, so posters and video show at their true colours.
approved:
  design:
    on: 2026-12-17
    at: 1b356d33
---

# HOLODEX-674 · Remove the atmosphere overlay

Done means no full-screen layer paints over the app: the vignette and grain (`.app-atmosphere::after`)
are gone, the media page no longer toggles a class on `<body>` during playback, and the letterbox
bars on cards stay.

**Design package:** [theming.md](../design/theming.md) (the skin row and shared hook classes) ·
[mockup](../design/atmosphere-overlay-removal-mockup.svg) · no spec (no behaviour change) · no
architecture (no technology fork) · [testing-strategy](../testing-strategy.md) "No full-screen
overlay" row

Owner decision, 2026-12-17: remove all of it (vignette and grain), not the vignette alone.

## Gates — definition of done

- [x] design `design-handoff` → `docs/design/**`
- [x] frontend → `web/src/**`
- [x] testing `testing-strategy`

## Up next — ordered (position = priority)

1. [ ] [—] Squash-merge the PR once CI passes, then check HOLODEX-674 reaches Done — `docs/plans/HOLODEX-674.md`

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-17 · build
- skills: holodex-jira, code-review, holodex-ship, handoff, implement
- handoff: Crossed into build — design signed off at c2b48942 (the owner: "Matches, ship it" against the before/after mockup); every gate is settled and PR #648 is open, with main (#647) merged in; sign-off re-pinned to 27c40efc, then to 1b356d33 after merging #649, each on the owner's yes (the deltas were #647's and #649's own design files). Next: squash-merge once CI passes.
