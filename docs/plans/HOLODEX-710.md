---
key: HOLODEX-710
status: in-progress
profile: full
depends-on: [HOLODEX-709]
release_note: Click a value on a person's page to see everyone who shares it.
---

# HOLODEX-710 · Click a person's attribute value to see everyone who shares it

Done when clicking a short text or chip value on a person's page opens the People list filtered to exactly the people
who show that value, for the owner and for visitors, and Back returns to the person.

**Plan:** [attribute-values-and-filters.md](attribute-values-and-filters.md), slice 3. The coordinator session owns
this worklog.

## Decisions (owner, 2026-12-30)

Q5 to Q10 in the plan. Q8 (visitors may filter People by attribute or tag) holds only if the security review passes.

## Gates — definition of done

- [ ] spec `write-spec` → `docs/specs/**`
- [ ] architecture `architecture` → `docs/architecture/**`
- [ ] design `design-handoff` → `docs/design/**`
- [ ] backend → `{cmd,internal,providers}/**`
- [ ] frontend → `web/src/**`
- [ ] testing `testing-strategy`
- [ ] security `security-review`

## Up next — ordered (position = priority)

1. [ ] [spec] What a click does, for each role, and what a visitor may filter by
2. [ ] [architecture] Exact matching on fields that aren't promoted, and the visitor boundary
3. [ ] [security] Review the visitor boundary on paper, before the owner signs off
4. [ ] [design] Mockups of the clickable values and the filter chip, for the owner's sign-off

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-30 · session
- skills: coordinate
- handoff: Slices 1 and 2 are merged. The design documents are next, written by a child session; no code before the owner's sign-off.
