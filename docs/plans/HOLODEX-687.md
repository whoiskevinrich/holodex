---
key: HOLODEX-687
status: in-progress
profile: backend
depends-on: []
release_note: Holodex can work out the names your rename templates give tagged files you have not imported yet, ready for the holo title command.
---

# HOLODEX-687 · Names for files outside the library

Done means `POST /api/v1/rename/names` answers for up to 200 files with the name the rename templates
give each one, or the reason it can't have one, using the server's own tag, alias and naming rules.
It is step 1 of `holo title` in the holodex-cli repo (`docs/specs/holo-title.md`, S1).

**Design package:** [spec F86 P0-16](../specs/file-rename.md) · [API](../reference/rename-names-api.md) · no architecture (no technology fork) · [security-perimeter](../architecture/security-perimeter.md) · no design (no UI change) · [testing-strategy §39.5](../testing-strategy.md)

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**`
- [x] backend → `{cmd,internal,providers}/**`
- [x] testing `testing-strategy`

## Up next — ordered (position = priority)

1. [ ] [—] Merge the PR once CI is green — `docs/plans/HOLODEX-687.md`

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-24 · names endpoint
- skills: code-review, handoff
- Added the two bench films whose edition is only in the filename (Commando, 300) as test cases.
- handoff: The endpoint, tests and docs are done; the PR needs CI and a merge. The owner decided that an edition or part found only in the filename is kept. A read-only run over the 221 files of the holo title test bench matched the spec's tables and totals. holo's side (reading files, clashes, renaming) and clean imports (S2 of the holo title spec) are separate work.

## Dropped — newest first (the reason is the point)
