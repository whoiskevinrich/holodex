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
- [ ] backend → `{cmd,internal,providers}/**`
- [ ] frontend → `web/src/**`
- [ ] testing `testing-strategy`
- [ ] security `security-review`

## Up next — ordered (position = priority)

1. [ ] [backend] Accept, compile and suggest `tag` inside `person:( … )`, and keep smart playlists valid on rename and merge — `internal/query`, `internal/repo/query_compile.go`
2. [ ] [frontend] Suggestions, chips and help for the bracket's `tag` — `web/src/lib/queryAssist.svelte.ts`
3. [ ] [testing] Cover every P0-15 line — `docs/testing-strategy.md`
4. [ ] [security] Review the new visitor-readable condition
5. [ ] [—] Owner compares the built page with the mockup, then merges

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-24 · design
- skills: handoff, implement
- handoff: Crossed into build. The owner signed off the design at 61309e41, and a child session is building P0-15 for this branch. Next: check its report against the diff, then the security review and the owner's look at the built page. The People page (P0-16) is HOLODEX-689.

## Dropped — newest first (the reason is the point)

- [~] [frontend] Tag dropdown in the People Filters panel — dropped 2026-12-24, the owner chose a typed query on the People page
