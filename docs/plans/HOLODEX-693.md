---
key: HOLODEX-693
status: in-progress
profile: feature
depends-on: []
release_note: When a file has no release date, overview or studio and a provider offers one, the Write to file dialog now opens with it already picked, so you only press Write.
approved:
  design:
    on: 2026-12-26
    at: 7b88c0e1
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
- [x] backend → `{cmd,internal,providers}/**` — the owner's detail read marks a provider value the dialog must not pick (removed, or the saved choices couldn't be read)
- [x] frontend → `web/src/**` — built and tested; the owner confirmed on 2026-12-26 that it matches the mockup
- [x] testing `testing-strategy` — §59; QA 1–3 run on a throwaway library with real MP4s

## Up next — ordered (position = priority)

1. [ ] [—] A field the owner chose to keep empty says "no file tag for this container" → HOLODEX-694

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-26 · design phase
- skills: holodex-jira, design-handoff, holodex-ship, code-review, handoff, implement, holodex-preview
- handoff: Every gate is settled and the owner confirmed the built dialog matches the mockup; PR 666 is ready for review. Next: the owner merges it (squash). Not yet tried on the real library.

## Dropped — newest first (the reason is the point)

- [~] [design] Option B, a "Use provider values" button — dropped 2026-12-26, the owner chose the version with no click
