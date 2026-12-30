---
key: HOLODEX-710
status: in-progress
profile: full
depends-on: [HOLODEX-709]
release_note: Click a value on a person's page to see everyone who shares it.
approved:
  design:
    on: 2026-12-30
    at: ba413af8
---

# HOLODEX-710 · Click a person's attribute value to see everyone who shares it

Done when clicking a short text or chip value on a person's page opens the People list filtered to exactly the people
who show that value, for the owner and for visitors, and Back returns to the person.

**Design package:** [clickable-attribute-values.md](../specs/clickable-attribute-values.md) (F101) ·
[clickable-attribute-values-handoff.md](../design/clickable-attribute-values-handoff.md) ·
[mockup](../design/clickable-attribute-values-mockup.svg) · [choices](../design/clickable-attribute-values-options.svg) ·
[SEC-16 to SEC-20](../architecture/security-perimeter.md)

**Plan:** [attribute-values-and-filters.md](attribute-values-and-filters.md), slice 3. The coordinator session owns
this worklog.

## Decisions (owner, 2026-12-30)

Q5 to Q10 in the plan. Q8 (visitors may filter People by attribute or tag) holds only if the security review passes.

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**`
- [x] architecture `architecture` → `docs/architecture/**`
- [x] design `design-handoff` → `docs/design/**`
- [ ] backend → `{cmd,internal,providers}/**`
- [ ] frontend → `web/src/**`
- [ ] testing `testing-strategy`
- [ ] security `security-review`

## Up next — ordered (position = priority)

1. [ ] [backend] Build it, then the frontend
2. [ ] [testing] New cases, and the old visitor rule in section 57 of `docs/testing-strategy.md`
3. [ ] [security] Review the code against SEC-16 to SEC-20; the design passed on paper

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-30 · session
- skills: coordinate, write-spec, architecture, security-review, design-handoff, implement
- handoff: Crossed into build. The owner approved the design with option A for all three choices, at ba413af8; the draft PR is open. The visitor filters passed the security review on paper, and the code is reviewed again. The build starts at item 1.
