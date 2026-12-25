---
key: HOLODEX-689
status: in-progress
profile: full
depends-on: [HOLODEX-684]
release_note: Typing a tag search such as tag:"story time" on the People page now filters it to the people with that tag.
approved:
  design:
    on: 2026-12-24
    at: eeb339a3
---

# HOLODEX-689 · Filter the People page with a tag query

Done when the owner can type `tag:"story time"` on the People page and see only the people with that Tag,
and a visitor can't. It is slice 3 of [HOLODEX-39](HOLODEX-39.md), which holds the plan, the file
ownership, the decisions and the notes from slice 2.

**Design package** (merged with PR 662): [query-language.md P0-16](../specs/query-language.md) ·
[browse-and-list-state.md, "Boolean queries"](../architecture/browse-and-list-state.md) ·
[security-perimeter.md, "Query expressions"](../architecture/security-perimeter.md) ·
[query-language-handoff.md, "a person's Tags"](../design/query-language-handoff.md) + SVG panel 3

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**`
- [x] architecture `architecture` → `docs/architecture/**`
- [x] design `design-handoff` → `docs/design/**`
- [x] backend → `{cmd,internal,providers}/**`
- [x] frontend → `web/src/**`
- [x] testing `testing-strategy`
- [x] security `security-review`

## Up next — ordered (position = priority)

1. [ ] [—] Owner says merge, then squash PR 663, check the ticket reached Done, and move HOLODEX-39 to Done by hand

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-24 · session
- handoff: P0-16 is built and in PR 663 (cb3fb472). The build session reported passing tests, clean code and security reviews, and a repeat check in the running app; the owner confirmed the built page matches the mockup. Next: merge on the owner's yes, then close HOLODEX-39.

## Dropped — newest first (the reason is the point)
