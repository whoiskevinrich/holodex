---
key: HOLODEX-682
status: in-progress
profile: backend
depends-on: []
release_note: File names built from a template now use a film's own name, never its Display as name.
---

# HOLODEX-682 · File rename's {film} uses the canonical name

Done means a rename template's `{film}` names the linked film by the name Write to file writes, whatever
the film displays as.

**Design package:** [spec F86 P0-1](../specs/file-rename.md) · no architecture (no technology fork) · no design (no UI change) · [testing-strategy N22](../testing-strategy.md)

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**`
- [x] backend → `{cmd,internal,providers}/**`
- [x] testing `testing-strategy`

## Up next — ordered (position = priority)

1. [ ] [—] Merge the PR once CI is green — `docs/plans/HOLODEX-682.md`

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-23 · {film} uses the canonical name
- handoff: the owner reversed F86 P0-1's display-name choice of 2026-11-10; `loadRenameState` now takes `FilmAttachment.CanonicalName`. The PR just needs CI and a merge. Files Holodex already named with a display name show as out of date in the plan; at On writeback mode or above their next write renames them.

## Dropped — newest first (the reason is the point)
