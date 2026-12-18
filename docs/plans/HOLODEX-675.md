---
# Flightplan worklog — one epic, one worklog, one definition of done.
key: HOLODEX-675
status: in-progress
profile: feature             # new user-facing behaviour; no technology fork, and the new sorts ride
                             # the existing owner-only sort refusal (no new perimeter)
depends-on: []
release_note: "The Write to file dialog now groups fields as To write, To decide and Other values on offer, with To decide matching the Media list's count, the page button reads \"Write N to file\" and counts only the values you picked, and the Media table's Size and To decide columns sort both ways."
approved:
  design:
    on: 2026-12-17
    at: a05fa5e0
---

# HOLODEX-675 · Decide vs write

Done means one video says the same thing everywhere. The Write to file dialog groups its fields as
To write, To decide · N (exactly the list's count) and Other values on offer. The page button reads
"Write N to file". Every Media Table view column sorts both ways. It follows HOLODEX-646 (F91).

**Design package:** [spec F91](../specs/decisions-left.md) (P0-3, P0-8, P0-9, RD11, RD12) ·
[spec F36](../specs/field-source-of-truth.md) · [spec F82](../specs/list-views.md) (RD7) ·
[handoff](../design/decide-vs-write-handoff.md) ·
[testing-strategy §45](../testing-strategy.md#45-decisions-left-on-a-video-f91-holodex-646)
(A6, A7, W4–W6, QA 6–9)

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**` — F91 P0-3/P0-8/P0-9 + RD11/RD12, F36 dialog groups and button wording, F82 RD7
- [x] design `design-handoff` → `docs/design/**` — decide-vs-write handoff + mockup; vocabulary translation recorded
- [x] backend → `{cmd,internal,providers}/**` — `to_decide` on the owner's detail fields (same set as the drain), `decisions_asc`, `size_desc`/`size_asc` owner-only
- [x] frontend → `web/src/**` — dialog groups and captions, page button label (counts picked values only), Size and To decide sort pairs; owner confirmed the build matches the mockup
- [x] testing `testing-strategy` — §45 A6, A7, W4–W6 green; QA 6–8 run (6's list half via the API test); QA 9 is the owner's on the real library

## Up next — ordered (position = priority)

1. [—] After merge: QA §45.9 on the real library (owner, `[human]`) — docs/testing-strategy.md

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-17 · build
- skills: holodex-preview, code-review, holodex-ship, handoff
- handoff: Built and verified; the owner confirmed the build matches the mockup and every gate is settled — PR #650 is ready for review. Next is the owner's real-library check (§45 QA 9) after merge.

### 2026-12-17 · design phase
- skills: holodex-jira, design-handoff, holodex-ship, handoff, implement, holodex-preview, code-review
- handoff: Crossed into build — design signed off at 1664ebf2; the draft PR is open. Start at the backend `to_decide` mark in internal/api/field_state.go.
