---
key: HOLODEX-694
status: in-progress
profile: backend
depends-on: []
release_note: A field you chose to keep empty no longer says its file type has no tag for it, and picking a source for it later now writes to the file straight away.
---

# HOLODEX-694 · A field kept empty names its file tag

Done means that a field the owner chose to keep as the file's empty value shows its file tag and
"matches the file" in the Write metadata to file dialog, and that picking another source there writes
it. Spun out of HOLODEX-693.

**Design package:** [spec F36 P1-7](../specs/field-source-of-truth.md) ·
[studio-clear R7](../specs/studio-clear.md) · no design (the dialog already has this state) ·
no architecture (no technology fork)

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**` — F36 P1-7 and studio-clear R7
- [x] backend → `{cmd,internal,providers}/**` — `markWriteTargets`, `isKeptEmpty`
- [x] testing `testing-strategy` — §22.2; checked on a real MP4 in the running app

## Up next — ordered (position = priority)

1. [ ] [—] A field Holodex can't read back, or a provider choice whose value is gone, still says "no file tag for this container" → HOLODEX-695

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-26 · build
- skills: code-review, holodex-ship, holodex-jira, handoff
- handoff: Built, reviewed and checked on the throwaway library; every gate is settled and the PR is ready for review. Next: the owner merges it (squash).
