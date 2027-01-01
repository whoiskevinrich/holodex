---
key: HOLODEX-718
status: in-progress
profile: infra
depends-on: []
release_note: Visitors no longer receive a video's file size, its raw file tags through MCP, or values you removed from it.
---

# HOLODEX-718 · The visitor rule for the other video reads

Done means a visitor's read of a video carries no file size anywhere, no raw file tags through MCP, and no value the
owner removed from it in the detail read, and the owner's reads are unchanged. Covers HOLODEX-719 too: the same rule and the same handler.

**Design package:** rule SEC-21 in [security-perimeter.md](../architecture/security-perimeter.md) · spec
[phase-2-mcp-polish.md](../specs/phase-2-mcp-polish.md) F10.3 now says which `get_video` fields are the owner's

## Gates — definition of done

- [x] architecture `architecture` → `docs/architecture/**` — SEC-21 and the field redaction rule
- [x] backend → `{cmd,internal,providers}/**`
- [x] testing `testing-strategy` — §70, D4, D7 and D8
- [x] security `security-review` — nothing found in the change

## Up next — ordered (position = priority)

1. [ ] [—] Owner merges the PR
2. [ ] [—] Filters and video titles that still use replaced file values → HOLODEX-723

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2027-01-01 · session
- skills: code-review, security-review
- handoff: Built, reviewed and tested. The review found two older gaps, filed as HOLODEX-723. Tag sources in lists, the third item on the ticket, were already removed by PR 684. Next is the owner merging the PR.

## Dropped — newest first (the reason is the point)
