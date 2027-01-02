---
key: HOLODEX-729
status: in-progress
profile: infra
depends-on: []
release_note: If part of a person, studio, film or video page can't be read, visitors get an error instead of a value you replaced or removed.
---

# HOLODEX-729 · Pages when a read fails

Done means a failed read never sends a visitor a value the owner replaced or removed on a person, studio, film or video page.

**Design package:** rule SEC-21 in [security-perimeter.md](../architecture/security-perimeter.md)

## Gates — definition of done

- [x] architecture `architecture` → `docs/architecture/**` — SEC-21
- [x] backend → `{cmd,internal,providers}/**`
- [x] testing `testing-strategy` — §74, T7 to T9
- [x] security `security-review` — nothing found in the change

## Up next — ordered (position = priority)

1. [ ] [—] Owner merges the PR
2. [ ] [—] The re-index when promoted fields, attached keys or removed tags can't be read → HOLODEX-731

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2027-01-01 · session
- skills: security-review, code-review, implement, handoff
- decisions: same rule as HOLODEX-726, a visitor's request fails and the owner's page degrades
- handoff: Built, reviewed and tested; the PR is open. Next is the owner merging it once CI passes.
