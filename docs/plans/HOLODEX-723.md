---
key: HOLODEX-723
status: in-progress
profile: infra
depends-on: []
release_note: The metadata filters now list and find the values your pages show, not ones you replaced or removed, and search, film and "More with" cards show your edited titles.
---

# HOLODEX-723 · Filters and titles use the values the pages show

Done means a visitor can't list or filter by a file value the owner replaced or removed, and no visitor read or MCP
result carries a replaced title. The filters also work for sources written with a `file:` or provider prefix.

**Design package:** rules SEC-8 and SEC-21 in [security-perimeter.md](../architecture/security-perimeter.md) · the
index in [field-resolution.md](../architecture/field-resolution.md) · spec F20.4 to F20.6 in
[phase-2-mcp-polish.md](../specs/phase-2-mcp-polish.md)

## Gates — definition of done

- [x] architecture `architecture` → `docs/architecture/**` — SEC-8, SEC-21 and the index's drain rule
- [x] backend → `{cmd,internal,providers}/**`
- [x] testing `testing-strategy` — §72
- [x] security `security-review` — nothing found in the change

## Up next — ordered (position = priority)

1. [ ] [—] Owner merges the PR
2. [ ] [—] Title search and the title sort still read the file's title → HOLODEX-725

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2027-01-01 · session
- skills: code-review, security-review
- handoff: Built, reviewed and tested. Next is the owner merging the PR.

## Dropped — newest first (the reason is the point)
