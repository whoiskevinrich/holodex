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
- [x] backend → `{cmd,internal,providers}/**`
- [x] frontend → `web/src/**`
- [x] testing `testing-strategy`
- [x] security `security-review`

## Up next — ordered (position = priority)

1. [ ] [—] Merge the PR, as the owner asked, once CI passes
2. [ ] [—] Owner's checks, items 10 and 11 of the handoff's QA list, on the real library

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-30 · session
- skills: coordinate, write-spec, architecture, security-review, design-handoff, implement, code-review, testing-strategy, handoff
- handoff: Built, reviewed and tested. The security review of the code found nothing, SEC-16 to SEC-20 hold, and the coordinator read the whole change. A config reload that indexed values in the old provider order is fixed too. One spec line stays unticked: the exception for an attribute sent as both short and long text, which no test proves. Known and left: a link with owner-only filters stays on "Loading…" if the capabilities request fails. Next is merging the PR once CI passes.
