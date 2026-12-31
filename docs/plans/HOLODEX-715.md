---
key: HOLODEX-715
status: in-progress
profile: infra
depends-on: []
release_note: Visitors are now sent only the details that a person, studio, film or video page shows them.
---

# HOLODEX-715 · Visitors get only what a page draws

Done means a visitor's read of a person, studio, film or video carries no value or marker that only the owner's
controls use, the owner's read is unchanged, and a visitor's pages look the same, except that values kept out of the
file are no longer marked (owner's choice, 2026-12-30).

**Design package:** rule SEC-21 in [security-perimeter.md](../architecture/security-perimeter.md) · spec
F30.3d in [metadata-curation.md](../specs/metadata-curation.md)

## Gates — definition of done

- [x] architecture `architecture` → `docs/architecture/**` — SEC-21
- [x] backend → `{cmd,internal,providers}/**`
- [x] testing `testing-strategy` — §70
- [x] security `security-review` — nothing found in the change

## Up next — ordered (position = priority)

1. [ ] [—] Owner merges the PR
2. [ ] [—] The same rule for the other visitor reads → HOLODEX-718

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-30 · session
- skills: code-review, security-review, handoff
- handoff: Built, reviewed and tested. A visitor's four detail reads carry only what the page draws, and the owner's are unchanged. The code review added a film's billed cast to what is withheld, and the owner chose to stop marking values kept out of the file for visitors. Next is the owner merging the PR.

## Dropped — newest first (the reason is the point)
