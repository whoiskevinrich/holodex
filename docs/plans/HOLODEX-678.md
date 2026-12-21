---
key: HOLODEX-678
status: in-progress
profile: feature
depends-on: []
release_note: Search queries can now say starts with and ends with, using a star, such as title:star* or tag:*wars.
approved:
  design:
    on: 2026-12-21
    at: 4cd42bfc
---

# HOLODEX-678 · Starts with and ends with in the query language

Adds star patterns to F87: `star*`, `*wars`, `*star*`, `star*hope`, on text and list fields, Person
fields, and tag, person, studio and category names. Done when each example in the spec matches as
written, a pattern survives chips and Edit as text, and the search help explains the star.

**Design package:** [query-language.md P0-14](../specs/query-language.md) ·
[query-language-handoff.md, "star patterns"](../design/query-language-handoff.md) + SVG

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**` — query-language P0-14, RD9, RD10
- [x] design `design-handoff` → `docs/design/**` — star patterns section + mockup, chips option A
- [ ] backend → `{cmd,internal,providers}/**`
- [ ] frontend → `web/src/**`
- [ ] testing `testing-strategy` — §53 written; tests to land with the build

## Up next — ordered (position = priority)

1. [ ] [—] Build grammar, matching and web in parallel, then merge them here
2. [ ] [—] End-to-end tests, the MCP `expr` description, and a run in the app
3. [ ] [—] On merge: confirm HOLODEX-678 reaches Done

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-21 · session
- skills: implement
- handoff: Design approved by the owner on the rendered mockup (chips option A); the contract types are in, so next is the three parallel pieces.

## Dropped — newest first (the reason is the point)
