---
# Flightplan worklog — one epic, one worklog, one definition of done.
# Schema + design: see the Flightplan plugin's own README and ADR-001 (in the plugin repo).
key: HOLODEX-660                 # the tracker key; must match the branch key regex
status: in-progress                 # DERIVED from the Gates below — only `done` and `released` are read from here.
profile: feature             # the gate posture (see flightplan.yaml `postures:`)
depends-on: []               # [KEY-…] cross-epic deps that must land first
release_note: Write to file now writes a video's collection into the file, and you can remove it there with × Remove, except while the video's film supplies it.  # the ONE user-facing sentence; authored by /handoff
approved:
  design:
    on: 2026-12-08
    at: 07093487
---

# HOLODEX-660 · × Remove on the Collection row, with Collection written to the file

Spun out of HOLODEX-659 (× Remove on Part and Edition). Holodex never writes Collection to the
file, so the Write to file dialog treats it as saved in Holodex only. Owner decisions 2026-12-08:
make Collection writable, so × Remove deletes the file tag like Part and Edition; and hide Remove
when the video's Collection comes from its film (detaching the film is how to remove it). Done
when Collection writes to and clears from the file on every container it maps to, and the dialog
offers × Remove on the Collection row except for a film-supplied value.

**Design package:** [films-entity.md P0-7](../specs/films-entity.md) (HOLODEX-660 amendment) ·
[part-edition-edit-remove-handoff.md §2a](../design/part-edition-edit-remove-handoff.md) + SVG

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**` — films-entity P0-7 amendment; studio-clear follow-up note
- [x] design `design-handoff` → `docs/design/**` — handoff §2a + mockup section 2a
- [x] backend → `{cmd,internal,providers}/**` — collection → Album in the tag table (+ ffmpeg `album` key) and the clear allowlist; write + delete proven on MP4, Matroska mkvpropedit and ffmpeg in the image
- [x] frontend → `web/src/**` — × Remove on Collection unless `filmSupplied`; owner confirmed the build matches 2026-12-08
- [x] testing `testing-strategy` — §50; collection_clear integration, api lifecycle + film case, partEditionNone vitest, 5 mutations caught

## Up next — ordered (position = priority)

1. [ ] [—] On ready: In Review is CI's; on merge confirm HOLODEX-660 reaches Done

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-08 · session
- skills: implement, code-review, handoff
- handoff: All gates settled — Collection writes to Album and clears from the dialog (hidden for film-supplied values), proven on every writer; build confirmed and PR #629 marked ready, so next is confirming Done on merge.

## Dropped — newest first (the reason is the point)
