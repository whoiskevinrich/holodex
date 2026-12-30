---
key: HOLODEX-712
status: in-progress
profile: ui
depends-on: []
release_note: When adding a similar person, Enter now picks the first match even if the mouse pointer is resting over another one.
---

# HOLODEX-712 · A resting pointer moves the highlight in the similar-people picker

Done means the highlight follows the pointer only when the pointer really moves, so results that
appear under a resting pointer leave the first match highlighted and Enter links that person.

**Design package:** [spec F99](../specs/similar-people.md) (unchanged) ·
[testing-strategy §61.2 W2](../testing-strategy.md) · no technology fork

## Gates — definition of done

- [~] design `design-handoff` → `docs/design/**` — nothing looks different; the handoff doesn't describe the highlight
- [x] frontend → `web/src/**` — `SimilarPeoplePicker` rows use `mousemove` in place of `mouseenter`
- [x] testing `testing-strategy` — §61.2 W2; the new test failed before the fix

## Up next — ordered (position = priority)

1. [ ] [—] Owner merges the PR once CI is green — `docs/plans/HOLODEX-712.md`

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-30 · session
- skills: holodex-jira, holodex-ship, code-review, handoff
- Other pickers set the highlight on `mouseenter` too and were left alone → HOLODEX-713. Enter can take the wrong row in `EnrichPicker`, `CategoryPicker`, `EntityPicker`, `EntityPickerDialog`, `PersonPicker`, `StudioPicker`, `TagAddInput`, `FilmStudioCascadeDialog` and `FieldConditions`; Tab can in `QuerySuggestPanel`. Read from the code, not reproduced.
- Review found one thing, fixed: the new test could catch a late `mouseover` from outside the rows. It now waits for one inside a row.
- handoff: The fix and its test are done and every gate is settled. Next: the owner merges the PR.

## Dropped — newest first (the reason is the point)
