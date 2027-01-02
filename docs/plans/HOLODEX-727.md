---
key: HOLODEX-727
status: in-progress
profile: backend
depends-on: []
release_note: On a person's page, choosing another provider's value for a field you promoted now saves, instead of showing "unknown field".
---

# HOLODEX-727 · Person page: picking a provider for a promoted field

Done means the source picker on a promoted person field (a provider field the owner added to the page) saves the chosen
provider's value and the page shows it. The decision endpoint knew only the built-in person fields, so it answered 404.

## Gates — definition of done

- [~] spec `write-spec` → `docs/specs/**` — no rule changed: `promote-override-fields.md` already gives a promoted field the full source picker
- [x] backend → `{cmd,internal,providers}/**`
- [x] testing `testing-strategy` — `TestPromotion_PersonDecision`, the promoted merge field case, and the invariant in `testing-strategy.md`

## Up next — ordered (position = priority)

1. [ ] [—] Merge PR 689 once CI passes (the owner asked for this)

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2027-01-01 · session
- skills: code-review, handoff
- handoff: Fixed, reviewed, tested, and checked in the running app on the stress fixture. PR 689 passed CI, then took in main after PR 690 landed. Next is merging it once CI passes again.

## Dropped — newest first (the reason is the point)
