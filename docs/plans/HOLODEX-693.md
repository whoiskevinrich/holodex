---
key: HOLODEX-693
status: in-progress
profile: feature
depends-on: []
release_note: When a file has no release date, overview or studio and a provider offers one, the Write to file dialog now opens with it already picked, so you only press Write.
---

# HOLODEX-693 · Fields the file is missing open already picked

Done means that the Write metadata to file dialog opens with the provider's release date, overview
and studio picked when the file is known to have none, marked "picked for you", and that every other
field still waits for a click.

**Design package:** [spec F36 P1-7](../specs/field-source-of-truth.md) ·
[handoff](../design/writeback-preselect-empty-handoff.md) · no architecture (no technology fork)

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**` — F36 P1-7, F91 P0-8
- [x] design `design-handoff` → `docs/design/**` — handoff and mockup; the owner chose option A (already picked) over option B (a "Use provider values" button) on 2026-12-26
- [ ] backend → `{cmd,internal,providers}/**`
- [ ] frontend → `web/src/**`
- [ ] testing `testing-strategy`

## Up next — ordered (position = priority)

1. [ ] [design] Owner signs off on the committed mockup — `docs/design/writeback-preselect-empty-mockup.svg`
2. [ ] [frontend] The pick rule in `writebackCockpit.ts`, the label and grouping in `WritebackFormDialog.svelte` — `web/src/lib/writebackCockpit.ts`
3. [ ] [backend] Tell the dialog when the owner removed a value (F36 P1-7), if the detail read doesn't already — `internal/api/field_state.go`
4. [ ] [frontend] `writeEntry` sends the winner at open as `source`, not the source picked in the dialog; confirm with a test and fix, or capture it — `web/src/lib/writebackCockpit.ts`

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-26 · design phase
- skills: holodex-jira, design-handoff, holodex-ship, code-review, handoff
- handoff: Spec and design are written and pushed; the owner's sign-off on the committed mockup is outstanding. Then run /implement.

## Dropped — newest first (the reason is the point)

- [~] [design] Option B, a "Use provider values" button — dropped 2026-12-26, the owner chose the version with no click
