---
key: HOLODEX-681
status: in-progress
profile: backend
depends-on: []
release_note: File names built from a template now use a studio's own name, never an alias.
---

# HOLODEX-681 · File rename's {studio} uses the canonical name

Done means a rename template's `{studio}` names the same studio, by the same name, that Write to file
writes, whatever spelling the file tag, a provider or a Custom value uses.

**Design package:** [spec F86 P0-1](../specs/file-rename.md) · no architecture (no technology fork) · no design (no UI change) · [testing-strategy N27](../testing-strategy.md)

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**`
- [x] backend → `{cmd,internal,providers}/**`
- [x] testing `testing-strategy`

## Up next — ordered (position = priority)

1. [ ] [—] Merge the PR once CI is green — `docs/plans/HOLODEX-681.md`

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-23 · {studio} uses the canonical name
- skills: code-review, handoff
- handoff: `loadRenameState` names `{studio}` through `libraryStudioNamer`, the batch form of writeback's `studioNamer`. The PR just needs CI and a merge. Files Holodex already named with an alias show as out of date in the plan; at On writeback mode their next write renames them. `{film}` keeps the display name, as F86 P0-1 decided.

## Dropped — newest first (the reason is the point)
