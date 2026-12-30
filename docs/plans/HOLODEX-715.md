---
key: HOLODEX-715
status: in-progress
profile: infra
depends-on: []
release_note: Visitors are now sent only the details that a person, studio, film or video page shows them.
---

# HOLODEX-715 · Visitors get only what a page draws

Done means a visitor's read of a person, studio, film or video carries no value or marker that only the owner's
controls use, the owner's read is unchanged, and a visitor's pages look the same.

**Design package:** rule SEC-21 in [security-perimeter.md](../architecture/security-perimeter.md) · no spec change:
what each page shows is unchanged

## Gates — definition of done

- [x] architecture `architecture` → `docs/architecture/**` — SEC-21
- [x] backend → `{cmd,internal,providers}/**`
- [x] testing `testing-strategy` — §70
- [x] security `security-review` — nothing found in the change

## Up next — ordered (position = priority)

1. [ ] [—] Owner merges the PR
2. [ ] [—] Owner decides whether a visitor's page should keep marking the values that are not written to the file
3. [ ] [—] The same rule for the other visitor reads → HOLODEX-718

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-30 · session
- skills: code-review, security-review, handoff
- handoff: Built, reviewed and tested. A visitor's four detail reads carry only what the page draws, and the owner's are unchanged. The code review added a film's billed cast to what is withheld. Next is the owner merging the PR.

## Dropped — newest first (the reason is the point)
