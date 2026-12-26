---
# Flightplan worklog — one epic, one worklog, one definition of done.
key: HOLODEX-696
status: in-progress
profile: full
depends-on: []
release_note: You can now link similar people, and each person's page shows a row of the people similar to them.
---

# HOLODEX-696 · Similar people

The owner links people who are alike. Done when a link made on one person's page shows in the
"Similar to" row on both, and survives rescans, refreshes, merges and cleanup.

**Design package:** [similar-people.md](../specs/similar-people.md)

## Decisions (owner, 2026-12-26)

- Links only: no suggestions, nothing automatic. The other defaults are RD2 to RD6 in the spec.
- Suggestions were spun out to HOLODEX-697.

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/similar-people.md` (F99)
- [ ] architecture `architecture` → `docs/architecture/entity-relationships.md`
- [ ] design `design-handoff` → `docs/design/`
- [ ] backend
- [ ] frontend
- [ ] testing `testing-strategy`
- [ ] security `security-review`

## Up next — ordered (position = priority)

1. [ ] [architecture] how a two-way person link is stored, and how it moves in a merge (a pair table
   beside `person_tags`; `entity_keep_separate` already stores ordered pairs) — `docs/architecture/entity-relationships.md`
2. [ ] [design] the row beside Films, the add search and the remove control, with a mockup for sign-off — `docs/design/`
3. [ ] [—] `/implement` once the owner approves the design

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-26 · ticket and spec
- skills: write-spec, handoff
- handoff: The spec is written and pushed, and no code exists. Next, write the architecture section on storing two-way links, then the design handoff and mockup for the owner to approve.
