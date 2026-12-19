---
# Flightplan worklog — one epic, one worklog, one definition of done.
key: HOLODEX-677
status: in-progress
profile: feature             # a product rule changed (the lock no longer hides the match), so it needs
                             # a little backend as well as the row; no technology fork
depends-on: []
release_note: "The video page's File name row now always shows whether the name matches your templates and whether it is locked, on one line."
approved:
  design:
    on: 2026-12-18
    at: d7d7f7b0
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
- [x] backend → `{cmd,internal,providers}/**` — a plan asked for one video reports the name state behind a lock or held original
- [/] frontend → `web/src/**` — built and checked in the app; held for the owner's comparison with the mockup
- [x] testing `testing-strategy` — §39 W5 and W6 rewritten; `TestUnmasked` and the one-video plan case

## Up next — ordered (position = priority)

1. [ ] [frontend] Owner compares the built row with the approved mockup, then tick frontend and mark the PR ready — `docs/design/file-rename-video-mockup.svg`

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-18 · design phase
- skills: design-critique, design-handoff, holodex-jira, holodex-ship, handoff, implement, holodex-preview, code-review
- differs from the mockup (owner to confirm): Undo rename also shows beside Can't rename and No template fits, and on touch beside Rename, because P0-14 keeps undo available and no card opens on touch.
- handoff: The row is built, reviewed and pushed on draft PR #651; only the owner's comparison with the mockup is open. On a yes, tick frontend and mark the PR ready.
