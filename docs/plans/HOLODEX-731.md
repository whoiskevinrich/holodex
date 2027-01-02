---
key: HOLODEX-731
status: in-progress
profile: infra
depends-on: []
release_note: Visitors can no longer filter by a value you replaced or removed when something can't be read while the filters are updated.
---

# HOLODEX-731 · The filter index when a read fails

Done means a failed read while the index behind the filters is updated never stores a value the owner replaced or
removed.

**Design package:** rule SEC-8 in [security-perimeter.md](../architecture/security-perimeter.md)

## Gates — definition of done

- [x] architecture `architecture` → `docs/architecture/**` — SEC-8
- [x] backend → `{cmd,internal,providers}/**`
- [x] testing `testing-strategy` — §74, T10
- [x] security `security-review` — nothing found in the change

## Up next — ordered (position = priority)

1. [ ] [—] Owner merges the PR

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2027-01-01 · session
- skills: security-review, code-review, handoff
- decisions: a failed read stops the index update, as it already did for removals and choices; the entity keeps waiting
- handoff: Built, reviewed and tested; the PR is open. Next is the owner merging it once CI passes.
