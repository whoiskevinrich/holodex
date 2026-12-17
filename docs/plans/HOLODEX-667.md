---
# Flightplan worklog — one epic, one worklog, one definition of done.
key: HOLODEX-667
status: in-progress
profile: feature
depends-on: [HOLODEX-666]
release_note:
approved:
  design:
    on: 2026-12-16
    at: PENDING
---

# HOLODEX-667 · Search by ID in the person, studio and film pickers

Done means the person, studio and film enrichment pickers read an owner-typed provider ID or pasted
provider link as one lookup, as the video picker does since HOLODEX-666.

**Design package:** [spec F96](../specs/enrich-picker-id-search.md) (RD1, P0-1, P0-6 widened) · no architecture (no technology fork) · [design handoff](../design/enrich-picker-id-search-handoff.md) · [testing-strategy §51](../testing-strategy.md) I5–I6

Design sign-off: an extension of the approved HOLODEX-666 design. The only visible change is the
placeholder in the other pickers. The owner set the goal "implement and merge HOLODEX-667 for the
person, studio and film pickers" (2026-12-16).

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**`
- [x] design `design-handoff` → `docs/design/**`
- [ ] backend → `{cmd,internal,providers}/**`
- [ ] frontend → `web/src/**`
- [ ] testing `testing-strategy`

## Up next — ordered (position = priority)

1. [ ] [backend] ParseID on the person, studio and film resolve handlers; TMDB person and company unknown ids — `internal/api/enrich.go`
2. [ ] [frontend] Drop the idSearch prop, so every picker says "by name or ID" — `web/src/lib/components/enrichment/EnrichPicker.svelte`
3. [ ] [—] Sweep HOLODEX-667 to Done on merge — `docs/plans/HOLODEX-667.md`

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-16 · design for the other pickers
- skills: holodex-jira
- handoff: The spec, handoff, contract row and testing §51 are widened to the person, studio and film pickers. Build is next.
