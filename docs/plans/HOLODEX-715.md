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
- [ ] backend → `{cmd,internal,providers}/**`
- [ ] testing `testing-strategy` — §70
- [/] security `security-review`

## Up next — ordered (position = priority)

1. Failing tests for the four reads, as owner and visitor
2. One shared filter, called by the four handlers
3. Compare visitor pages before and after in a browser

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-30 · session
- skills: code-review, security-review, handoff

## Dropped — newest first (the reason is the point)
