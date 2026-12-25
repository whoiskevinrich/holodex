---
key: HOLODEX-684
status: in-progress
profile: full
depends-on: []
release_note: Search and smart playlists can find videos by a tag on someone in them, such as person:(tag:comedian).
approved:
  design:
    on: 2026-12-24
    at: 61309e41
---

# HOLODEX-684 · Videos by a person's tag

Done when `person:(tag:comedian)` works in video search and smart playlists, and `tag:comedian` returns
what it did before. It is slice 2 of [HOLODEX-39](HOLODEX-39.md), which holds the plan, the file
ownership and the decisions.

**Design package:** [query-language.md P0-15](../specs/query-language.md) ·
[browse-and-list-state.md, "Boolean queries"](../architecture/browse-and-list-state.md) ·
[security-perimeter.md, "Query expressions"](../architecture/security-perimeter.md) ·
[query-language-handoff.md, "a person's Tags"](../design/query-language-handoff.md) + SVG

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**`
- [x] architecture `architecture` → `docs/architecture/**`
- [x] design `design-handoff` → `docs/design/**`
- [x] backend → `{cmd,internal,providers}/**`
- [x] frontend → `web/src/**`
- [x] testing `testing-strategy`
- [x] security `security-review`

## Up next — ordered (position = priority)

1. [ ] [—] Owner says merge, then squash PR 662 and check the ticket reached Done
2. [ ] [—] Start the People page after the merge → HOLODEX-689

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-24 · design
- skills: handoff, implement
- handoff: P0-15 is built and in PR 662 (4cb1205d). The build session reported passing tests and clean code and security reviews, and the owner confirmed the built page matches the mockup. Next: merge on the owner's yes, then start HOLODEX-689.

## Dropped — newest first (the reason is the point)

- [~] [frontend] Tag dropdown in the People Filters panel — dropped 2026-12-24, the owner chose a typed query on the People page
