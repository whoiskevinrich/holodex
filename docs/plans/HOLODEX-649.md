---
key: HOLODEX-649
status: in-progress
profile: backend
depends-on: []
release_note: "Play all on a Missing-field grid, and a smart playlist's count under that filter, no longer include a video whose gap you just filled."
---

# HOLODEX-649 · Missing-field reads drain before they read

Found while testing F90 (HOLODEX-626). `GET /media/ids` and a smart playlist's filter under
`missing_facet` read the missing-facet store without draining the dirty set first, so a gap the owner
had just filled could still show up in Play all, and in the playlist list's count, until some other
read drained. `drainForFilter` now takes the filter's missing facets and drains when any are set.
The input is owner-only, so a visitor never triggers a drain.

## Gates — definition of done

- [~] spec — no product rule changed; the missing-field filter already promises current results
- [x] backend → `{cmd,internal,providers}/**` — `drainForFilter` takes the missing facets (`/media/ids`, smart-playlist filter)
- [x] testing `testing-strategy` — `TestMissingFacetReadsDrainFirst`, mutation-checked at both call sites; §23 `/media/ids` list widened

## Up next — ordered (position = priority)

1. [ ] [—] Squash-merge the PR on green CI, then confirm CI moved HOLODEX-649 to Done

## Session log — newest first (cap: last 8 sessions; older → archive/)

### 2026-12-04 · fix the missing-facet drain
- skills: handoff (review inline: a seven-line change, no findings)
- handoff: Fix, test (both call sites mutation-checked) and the field-resolution "Drain" line landed; every gate settled. Start at squash-merge on green CI.
