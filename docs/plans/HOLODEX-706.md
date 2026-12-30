---
key: HOLODEX-706
status: in-progress
profile: feature
depends-on: []
release_note: An attribute used as a source for a person's Bio or a video's Overview can now always be picked there, and Restore row gives it its own row back.
approved:
  design:
    on: 2026-12-29
    at: d9048aa4
---

# HOLODEX-706 · Restore an attribute that became a source

Done means an attached attribute is always a source the owner can pick, the pencil dialog can give it its
own row back with Undo, and the attach step says beforehand that the row will disappear.

**Design package:** [spec F49 P1.2](../specs/claimed-provider-keys.md) ·
[design DD1, DD4, DD10](../design/claimed-provider-keys-handoff.md) ·
[mockup](../design/attached-source-undo-mockup.svg) · no technology fork; the decision grammar is recorded in
[field-resolution.md](../architecture/field-resolution.md)

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**` — F49 P1.2, P1.2a
- [x] design `design-handoff` → `docs/design/**` — option 2A, chosen by the owner on 2026-12-29
- [x] backend → `{cmd,internal,providers}/**` — `provider:<name>#<key>` for attached keys only
- [x] frontend → `web/src/**` — checked in the running app; the owner confirmed on 2026-12-29 that it matches the mockup
- [x] testing `testing-strategy` — §65

## Up next — ordered (position = priority)

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-29 · design and build
- skills: holodex-jira, holodex-ship, code-review, handoff
- Found in the app check: attaching a person's only extra row also hid the confirmation with its Undo. Fixed here.
- Known limit: a choice saved before this change as the provider alone, whose only value was the attached one, goes blank when the row is restored; picking a source again fixes it.
- handoff: Every gate is settled and the owner confirmed the build matches mockup 2A; PR #676 is ready for review. Next: the owner merges it.

## Dropped — newest first (the reason is the point)
