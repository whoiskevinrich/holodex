---
key: HOLODEX-684
status: in-progress
profile: full
depends-on: []
release_note: Search and smart playlists can find videos by a tag on someone in them, such as person:(tag:comedian).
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
- [ ] backend → `{cmd,internal,providers}/**`
- [ ] frontend → `web/src/**`
- [ ] testing `testing-strategy`
- [ ] security `security-review`

## Up next — ordered (position = priority)

1. [ ] [design] Get the owner's sign-off on the mockup, then run `/implement` — `docs/design/query-language-person-tag-mockup.svg`

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-24 · design
- skills: handoff
- handoff: The spec, architecture and design for finding videos and people by a person's tag are written; nothing is built. Next: get the owner's sign-off on the mockup, then build P0-15 here. The People page (P0-16) is slice 3 in HOLODEX-39, with its own ticket.

## Dropped — newest first (the reason is the point)

- [~] [frontend] Tag dropdown in the People Filters panel — dropped 2026-12-24, the owner chose a typed query on the People page
