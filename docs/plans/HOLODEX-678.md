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
- [x] backend → `{cmd,internal,providers}/**` — grammar, matching, the MCP description
- [/] frontend → `web/src/**` — built and tried in the app; waits on the owner comparing it to the mockup
- [x] testing `testing-strategy` — §53 L1–L6, W1–W2 pass; tried on the stress fixture: counts, chips, Edit as text, help, refusal

## Up next — ordered (position = priority)

1. [ ] [frontend] Owner compares the built search box, help and chips with the approved mockup
2. [ ] [—] Owner decides on queries saved before this change whose text holds a literal star: they now read as patterns
3. [ ] [—] On merge: confirm HOLODEX-678 reaches Done

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-21 · session
- skills: implement, code-review, handoff
- handoff: Built in three parallel sessions, merged, reviewed and tried in the app; next is the owner comparing it with the mockup, then ready and merge. Name lookup gaps found on the way (accented capitals, doubled spaces) are HOLODEX-679.

## Dropped — newest first (the reason is the point)
