---
# Flightplan worklog — one epic, one worklog, one definition of done.
key: HOLODEX-676
status: in-progress
profile: ui
release_note: The image crop editor on a person's page now fits the screen, so Save and the whole frame are always visible, and the banner crop gets a wider canvas.
approved:
  design:
    on: 2026-12-17
    at: 7b06d8d0
---

# HOLODEX-676 · Crop editor fits the viewport

Done means the Person page's "Set as headshot / banner / poster" crop editor shows the whole frame
and Save without scrolling at laptop, desktop and phone heights, and a saved crop still matches the
preview.

**Design package:** no spec (behaviour unchanged) · no architecture (no technology fork) ·
[design handoff](../design/people-images-handoff.md) ("Crop editor sizing",
[mockup](../design/crop-editor-fit-viewport-mockup.svg)) and the
[shared modal](../design/shared-modal-handoff.md) width table ·
[testing-strategy](../testing-strategy.md) "Crop frame holds its ratio in a short modal"

Owner's ask, 2026-12-17: scale the image selection dialogs on the Person page so the submit button
and canvas are never off screen. Agent's reading: the dialogs are the crop editor (core-image Edit
opens the OS file picker); the frame was sized from the dialog width only. Owner approved the
fit-to-height plan in chat ("Build it").

## Gates — definition of done

- [x] design `design-handoff` → `docs/design/**`
- [x] frontend → `web/src/**`
- [x] testing `testing-strategy`

## Up next — ordered (position = priority)

1. [ ] [—] Sweep HOLODEX-676 to Done on merge — `docs/plans/HOLODEX-676.md`

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-17 · build
- skills: holodex-jira, design-handoff, holodex-ship, code-review
- handoff: Built and live-measured the fit-to-height crop editor (all three roles at 1366×650, 1280×720, 375×812 and 1024×420; save produced an exact 2:3 poster; long error keeps the buttons on one line). Code review's one finding (buttons squeezed by a long error) is fixed. Start at sweeping HOLODEX-676 to Done once the PR merges.
