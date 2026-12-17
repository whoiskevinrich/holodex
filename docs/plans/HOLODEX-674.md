---
# Flightplan worklog — one epic, one worklog, one definition of done.
key: HOLODEX-674
status: in-progress
profile: ui
release_note: The darkened edges and film grain that sat over every page are gone, so posters and video show at their true colours.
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

- [/] design `design-handoff` → `docs/design/**`
- [x] frontend → `web/src/**`
- [x] testing `testing-strategy`

## Up next — ordered (position = priority)

1. [ ] [design] Owner signs off the build against the before/after mockup — `docs/design/atmosphere-overlay-removal-mockup.svg`
2. [ ] [—] Open the PR with `/implement`, then sweep HOLODEX-674 to Done on merge — `docs/plans/HOLODEX-674.md`

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-17 · build
- skills: holodex-jira, code-review, holodex-ship, handoff
- handoff: The overlay is removed and checked in the browser (no `body::after`, letterbox bars intact); the theming rule no longer lists `.app-atmosphere`. Waiting on the owner's sign-off against the mockup; then `/implement` opens the PR.
