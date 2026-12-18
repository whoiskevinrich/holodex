---
# Flightplan worklog — one epic, one worklog, one definition of done.
key: HOLODEX-677
status: in-progress
profile: feature             # a product rule changed (the lock no longer hides the match), so it needs
                             # a little backend as well as the row; no technology fork
depends-on: []
release_note: ""
---

# HOLODEX-677 · File name row on one status line

Done means the video page's File name row always answers two questions on one line: does the name
match the templates, and is it locked. Every action is a text link, and the new name, the reason and
the latest rename show in a hover card. It follows HOLODEX-602 (F86).

**Design package:** [spec F86](../specs/file-rename.md) (P0-13, P1-2) ·
[handoff](../design/file-rename-handoff.md#video-page-file-name-row) ·
[mockup](../design/file-rename-video-mockup.svg) ·
[testing-strategy §39](../testing-strategy.md#39-rename-media-files-from-a-template-f86-holodex-602)

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**` — P0-13: the lock never hides the match; P1-2: the latest rename only
- [x] design `design-handoff` → `docs/design/**` — status line, hover cards, fourteen-panel mockup; hover card vocabulary entry
- [ ] backend → `{cmd,internal,providers}/**`
- [ ] frontend → `web/src/**`
- [ ] testing `testing-strategy`

## Up next — ordered (position = priority)

1. [ ] [design] Owner sign-off on the mockup, then `/implement` — `docs/design/file-rename-video-mockup.svg`
2. [ ] [backend] Report the name state of a locked or held video, counting a clash's id name as a match — `internal/rename/plan.go`
3. [ ] [frontend] Rebuild the row to the state tables, with the hover card opening from a button or text — `web/src/lib/components/rename/FileNameRow.svelte`
4. [ ] [testing] Rewrite §39 W5 and W6 for the new states, and add the locked-and-matching plan cases — `docs/testing-strategy.md`

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-18 · design phase
- skills: design-critique, design-handoff, holodex-jira, holodex-ship, handoff
- handoff: Design and spec are written and waiting on the owner's sign-off (labelled fp:ready-to-build). The owner chose the layout, text links and Rename's hover card in mockups, but hasn't yet seen the states drawn last: Plan mode, held, refused, failed, undo refused and 375 px. Next is that yes, then `/implement`.
