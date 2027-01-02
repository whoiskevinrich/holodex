---
key: HOLODEX-730
status: in-progress
profile: backend
depends-on: []
release_note: The automatic poster is now written to the file when you pick it, and opens already picked when the file has no cover art and there is no other image.
---

# HOLODEX-730 · The automatic poster reaches the file

Done means that picking the automatic image in the Write metadata to file dialog writes it, and that it
opens already picked when it is the only image there is.

**Design package:** [spec F85 P0-7](../specs/writeback-poster-sources.md) · no new design (the row reuses
the "picked for you" state, [handoff](../design/writeback-preselect-empty-handoff.md)) · no architecture
(no technology fork)

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**` — F85 P0-7; the owner asked for both cases on 2027-01-01
- [x] backend → `{cmd,internal,providers}/**` — `offersPoster`, `SetCoverArtCheck`; the dialog's pick is `onlyAutomaticPoster` in `web/`
- [x] testing `testing-strategy` — §75; written from the dialog to a real MP4 and a real MKV

## Up next — ordered (position = priority)

1. [ ] [—] Owner merges the PR

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2027-01-01 · build
- skills: code-review, handoff
- decisions: the only image opens picked and is written by Write, never in the background; a file whose cover art Holodex can't read refuses the automatic image
- handoff: Built and checked on real files, and every gate is settled. origin/main is merged in through #694, keeping both sides where docs/testing-strategy.md conflicted (section 74 rows, then section 75), and all Go tests pass on the result. Next: the owner merges the PR (squash).

## Dropped — newest first (the reason is the point)
