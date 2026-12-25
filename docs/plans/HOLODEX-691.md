---
key: HOLODEX-691
status: in-progress
profile: feature
depends-on: []
release_note: When choosing a thumbnail frame, A and D now step back and forward like the arrow keys, and E uses the frame shown.
---

# HOLODEX-691 · A / D / E keys in the thumbnail frame picker

Done means that in "Choose a thumbnail frame", A and D step one frame like ← and →, E does what
Use this frame does, and everything else behaves as before.

**Design package:** [spec F84 P0-4, P1-1](../specs/thumbnail-frame-picker.md) ·
[handoff "Scrub bar"](../design/thumbnail-frame-picker-handoff.md) · no architecture (no technology fork) ·
[testing-strategy §36.2](../testing-strategy.md)

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**` — F84 P0-4 and P1-1
- [~] design `design-handoff` → `docs/design/**` — no mockup: nothing on screen changes; the handoff's Keys line is updated
- [~] backend → `{cmd,internal,providers}/**` — no backend change
- [x] frontend → `web/src/**` — `ThumbnailFramePicker`; checked live on a real 25 fps clip
- [x] testing `testing-strategy` — §36.2 C5, C6

## Up next — ordered (position = priority)

1. [ ] [—] Owner merges the PR once CI is green — `docs/plans/HOLODEX-691.md`

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-25 · session
- skills: code-review, handoff
- handoff: A, D and E work in the frame picker, built and tested. The hint line under the scrub bar still names only ← →, since the request was keys only. The PR just needs CI and a merge.

## Dropped — newest first (the reason is the point)
