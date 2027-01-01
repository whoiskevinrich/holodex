---
key: HOLODEX-720
status: in-progress
profile: ui
depends-on: []
release_note: The × on a video's tag no longer warns that the tag may come back, and a tag's page no longer says no video has the tag when one has it from an actor.
---

# HOLODEX-720 · Wording left over from Always and Suggested tags

Done means that two texts left untrue by HOLODEX-685 are corrected: the tooltip on a file tag's ×, and the sync line
on a tag's page while its actor switch is off.

**Design package:** [person-tag-writeback-handoff.md](../design/person-tag-writeback-handoff.md) ·
[tag-link-chip-handoff.md](../design/tag-link-chip-handoff.md) · no technology fork

## Gates — definition of done

- [~] design `design-handoff` → `docs/design/**` — wording only, approved by the owner (2027-01-01)
- [x] frontend → `web/src/**`
- [x] testing `testing-strategy` — one case for each text; both failed before the change

## Up next — ordered (position = priority)

1. [ ] [—] The duplicates preview's count of tags that come off has no design → HOLODEX-722

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2027-01-01 · session
- skills: code-review
- handoff: Both texts are changed and tested. Next, the owner merges the PR.
