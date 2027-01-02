---
key: HOLODEX-728
status: in-progress
profile: infra
depends-on: []
release_note: Visitors no longer get search suggestions, or person search results, from a value you just replaced or removed.
---

# HOLODEX-728 · Suggestions and person conditions that are out of date

Done means a visitor isn't suggested a value the owner just replaced or removed, and can't find a video by a credited
person's old value.

**Design package:** rule SEC-8 in [security-perimeter.md](../architecture/security-perimeter.md)

## Gates — definition of done

- [x] architecture `architecture` → `docs/architecture/**` — SEC-8
- [x] backend → `{cmd,internal,providers}/**`
- [x] testing `testing-strategy` — §74, T5 and T6
- [x] security `security-review` — nothing found in the change

## Up next — ordered (position = priority)

1. [ ] [—] Owner merges PR #691
2. [ ] [—] Person, studio and film pages when a read fails → HOLODEX-729

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2027-01-01 · session
- skills: security-review, code-review, handoff
- decisions: same rule as HOLODEX-726, leave the video out for visitors; no 503
- handoff: Built, reviewed and tested; PR #691 is open with main (#689) merged in. Next is the owner merging it once CI passes.
