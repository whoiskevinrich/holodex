---
key: HOLODEX-726
status: in-progress
profile: infra
depends-on: []
release_note: Visitors no longer see or filter by a value you just replaced or removed while your library is still catching up.
---

# HOLODEX-726 · Visitors and values that are out of date or missing

Done means a visitor isn't offered, and can't match on, a value the owner just replaced or removed, and a failed read
never sends them a replaced title.

**Design package:** rules SEC-8 and SEC-21 in [security-perimeter.md](../architecture/security-perimeter.md)

## Gates — definition of done

- [x] architecture `architecture` → `docs/architecture/**` — SEC-8 and SEC-21; the 503 was rejected
- [x] backend → `{cmd,internal,providers}/**`
- [x] testing `testing-strategy` — §74
- [x] security `security-review` — nothing found in the change

## Up next — ordered (position = priority)

1. [ ] [—] Owner merges the PR
2. [ ] [—] Suggestions and `person:( … )` can still be out of date → HOLODEX-728
3. [ ] [—] Person, studio and film pages when a read fails → HOLODEX-729

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2027-01-01 · session
- skills: code-review, security-review, handoff
- decisions: with no title to show, visitors keep getting the file's title (owner's choice over "Untitled video")
- handoff: Built, reviewed and tested; the PR is open. Next is the owner merging it.

## Dropped — newest first (the reason is the point)

- [~] [backend] Send visitors "Untitled video" when there is no title to show — dropped 2027-01-01, the owner prefers the file's title
