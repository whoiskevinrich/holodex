---
key: HOLODEX-688
status: in-progress
profile: backend
depends-on: []
release_note: Files you named from their tags before importing no longer add duplicate people or get another rename proposed.
---

# HOLODEX-688 · Files named outside Holodex import cleanly

Done means a file named by `POST /api/v1/rename/names`, renamed to that name and then scanned adds only
the people its tags name, and the rename plan proposes nothing for it. It is step 2 of `holo title` in
the holodex-cli repo (`docs/specs/holo-title.md`, S2); step 1 was HOLODEX-687.

**Design package:** [spec F86 P0-11, P0-16](../specs/file-rename.md) · [architecture](../architecture/file-rename.md) (no technology fork) · no design (no UI change) · [testing-strategy §39.5](../testing-strategy.md)

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**`
- [x] backend → `{cmd,internal,providers}/**`
- [x] testing `testing-strategy`

## Up next — ordered (position = priority)

1. [ ] [—] Owner merges the PR once CI is green — `docs/plans/HOLODEX-688.md`

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-24 · clean imports
- skills: holodex-jira, code-review, holodex-ship, handoff
- handoff: Built and tested; the PR needs the owner's review and merge. Nothing already stored is changed: a duplicate person or a filename value saved by an earlier scan stays until someone removes it. `holo title --apply` in holodex-cli can follow once this is deployed.

## Dropped — newest first (the reason is the point)
