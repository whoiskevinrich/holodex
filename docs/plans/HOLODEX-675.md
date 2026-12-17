---
# Flightplan worklog — one epic, one worklog, one definition of done.
key: HOLODEX-675
status: in-progress
profile: feature             # new user-facing behaviour; no technology fork, and the new sorts ride
                             # the existing owner-only sort refusal (no new perimeter)
depends-on: []
release_note: ""
approved:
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
- [ ] backend → `{cmd,internal,providers}/**` — `to_decide` on the owner's detail fields (same set as the drain), `decisions_asc`, `size_desc`/`size_asc` owner-only
- [ ] frontend → `web/src/**` — dialog groups and captions, page button label, Size and To decide sort pairs
- [/] testing `testing-strategy` — §45 A6, A7, W4–W6, QA 6–9

## Up next — ordered (position = priority)

1. [design] owner sign-off on the handoff, then `/implement HOLODEX-675` — docs/design/decide-vs-write-handoff.md
2. [backend] mark `to_decide` from `markUndecided`'s field set on getMedia; add the three sorts — internal/api/field_state.go
3. [frontend] split the dialog's undecided rows on `to_decide`; button label helper; column sorts — web/src/lib/components/writeback/WritebackFormDialog.svelte

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-17 · design phase
- skills: holodex-jira, design-handoff, holodex-ship, handoff
- handoff: Spec and design are settled and pushed (Option A plus every Media column sorting both ways); the epic waits on the owner's sign-off of docs/design/decide-vs-write-handoff.md, then /implement opens the draft PR and the build starts at the backend `to_decide` mark.
