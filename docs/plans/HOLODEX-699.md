---
key: HOLODEX-699
status: in-progress
profile: feature
depends-on: []
release_note: In the Write to file dialog, a filled choice now always means you picked it, each field says in words what Write will do, and Write saves your choices and starts the file write together.
approved:
  design:
    on: 2026-12-28
    at: 0c7fa0f1
---

# HOLODEX-699 · One pick decides and selects

Done means that an undecided field opens with nothing chosen, one click both decides it and selects
it for writing, each row says in words what Write will do, and Write saves and queues everything or
nothing.

**Design package:** [spec F36 P1-8](../specs/field-source-of-truth.md) ·
[handoff](../design/writeback-one-pick-handoff.md) · no architecture (no technology fork)

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**` — F36 P1-8
- [x] design `design-handoff` → `docs/design/**` — handoff and mockup; the owner chose option A (saved on Write) over option B (saved on each click) on 2026-12-28
- [x] backend → `{cmd,internal,providers}/**` — decisions and the queue row in one transaction, after the duplicate check
- [/] frontend → `web/src/**` — built and checked on a real MP4; waits on the owner's comparison with the mockup
- [x] testing `testing-strategy` — §62

## Up next — ordered (position = priority)

1. [ ] [frontend] Owner compares the built dialog with the approved mockup, then mark the PR ready — `docs/design/writeback-one-pick-mockup.svg`

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-28 · design and build
- skills: design-critique, holodex-jira, design-handoff, implement, code-review, handoff
- handoff: Built, reviewed and checked on a real MP4, on draft PR 671. Next: the owner compares the dialog with the mockup and confirms the reworded empty-group line; then settle frontend and mark the PR ready.

## Dropped — newest first (the reason is the point)

- [~] [design] Option B, saving each choice as it is clicked — dropped 2026-12-28, the owner chose saving on Write so Cancel still undoes everything
