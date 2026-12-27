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

**Design package:** [similar-people.md](../specs/similar-people.md) ·
[entity-relationships.md](../architecture/entity-relationships.md) ·
[similar-people-handoff.md](../design/similar-people-handoff.md) + SVG

## Decisions (owner, 2026-12-26)

- Links only: no suggestions, nothing automatic. The other defaults are RD2 and RD4 to RD6 in the spec.
- The section sits above the videos (D1, RD3).
- One row of people shows, and a chevron opens the rest (D3).
- Suggestions were spun out to HOLODEX-697.

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/similar-people.md` (F99)
- [x] architecture `architecture` → `docs/architecture/entity-relationships.md`, "A link between similar people is stored as two mirrored rows"
- [/] design `design-handoff` → `docs/design/similar-people-handoff.md` + SVG, waiting on the owner's sign-off
- [ ] backend
- [ ] frontend
- [ ] testing `testing-strategy`
- [ ] security `security-review`

## Up next — ordered (position = priority)

1. [ ] [design] owner approves the design, then record the sign-off here and in the handoff's status — `docs/design/similar-people-handoff.md`
2. [ ] [—] `/implement` once the owner approves the design

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-26 · ticket and spec
- skills: write-spec, handoff, design-handoff, architecture
- handoff: Every design question is settled (the section goes above the videos) and pushed; no code exists. Next, get the owner's explicit approval of the design, then `/implement`.
