---
key: HOLODEX-713
status: in-progress
profile: ui
depends-on: []
release_note: In every search box and picker, Enter and Tab now take the row you'd expect even if the mouse pointer is resting over another one.
---

# HOLODEX-713 · A resting pointer moves the highlight in the other pickers

Done means that in every list whose highlight the keyboard acts on, the highlight follows the pointer
only when the pointer really moves.

**Design package:** [testing-strategy §68](../testing-strategy.md) · no technology fork

## Gates — definition of done

- [~] design `design-handoff` → `docs/design/**` — nothing looks different
- [x] frontend → `web/src/**` — `mousemove` in place of `mouseenter` in 12 components and the recent searches
- [x] testing `testing-strategy` — §68; every case failed before the fix

## Up next — ordered (position = priority)

1. [ ] [—] Owner merges the PR once CI is green — `docs/plans/HOLODEX-713.md`

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-30 · session
- skills: holodex-jira, holodex-ship, code-review, handoff
- Found, not fixed → HOLODEX-714: in `EnrichPicker`, clearing the box and retyping the last search says "No matches" and searches nothing.
- handoff: The fix and its tests are done and every gate is settled. Next: the owner merges the PR.

## Dropped — newest first (the reason is the point)
