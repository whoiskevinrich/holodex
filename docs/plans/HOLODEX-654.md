---
key: HOLODEX-654
status: in-progress
profile: chore
depends-on: []
release_note: ""
---

# HOLODEX-654 · Geometry rungs for the studio hover card

Spun out of HOLODEX-653 (F94). Adds the two studio-card geometry rungs that `docs/testing-strategy.md`
§46.4 planned, and reruns the person-card rungs after F94 renamed the trigger's attribute to
`data-hover-chip`. Test-only: no product change, so the posture is `chore`.

## Gates — definition of done

(posture `chore`: no gates)

## Up next — ordered (position = priority)

1. [ ] Merge the PR; move HOLODEX-654 to Done

## Session log — newest first (cap: last 8 sessions; older → archive/)

### 2026-12-06 · studio card geometry rungs
- skills: geometry harness runs (`--only`, 4 rungs × 4 width cells), two mutation checks, code-review
- `studio-card-open` preparation + `studio-card-no-page-overflow` / `studio-card-inside-gutter` on the right-most /studios row. Both rungs fail on an uncapped 600 px card. They don't exercise the clamp, because no studio trigger sits near the right edge (a `shiftX: 0` mutation still passes; recorded in §46.4). The person rungs pass after the rename and fail under `shiftX: 0`.
- handoff: Ready to merge; nothing follows.
