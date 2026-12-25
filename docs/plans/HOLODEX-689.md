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
- [ ] backend → `{cmd,internal,providers}/**`
- [ ] frontend → `web/src/**`
- [ ] testing `testing-strategy`
- [ ] security `security-review`

## Up next — ordered (position = priority)

1. [ ] [backend] Filter `GET /people` by a Tag query, owner only — `internal/api`, `internal/repo/repo.go`
2. [ ] [frontend] Query mode, chips and hint line on the People page — `web/src/routes/people/+page.svelte`
3. [ ] [testing] Cover every P0-16 line — `docs/testing-strategy.md`
4. [ ] [security] Review the owner check on `GET /people?expr=`
5. [ ] [—] Owner compares the built page with mockup panel 3, then merges

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-24 · session
- handoff: The owner approved this design with slice 2's, and it merged in PR 662. A child session is building P0-16 for this branch. Next: check its report against the diff, then the owner's look at the built page.

## Dropped — newest first (the reason is the point)
