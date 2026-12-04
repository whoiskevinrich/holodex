---
key: HOLODEX-641
status: in-progress          # DERIVED from the Gates below; only `done` and `released` are read from here.
profile: backend             # behaviour change with no UI surface: a refusal goes away (2026-12-03)
depends-on: []
release_note: Trimming no longer refuses a Matroska file whose cover image was saved as an extra video track. The trimmed file keeps every cover image unchanged.
---

# HOLODEX-641 · Trim carries cover images stored as video tracks

Done means a trim no longer refuses a Matroska file whose cover image an ffmpeg remux saved as an
ordinary one-frame video track (a "still track"), and the trimmed file keeps each such track, and
the real attachment, unchanged. Found in the owner's library: 3 of 8 local files, one with four
copies. The owner chose carrying the tracks as they are (option A) over de-duplicating them, a
separate clean-up action, or a clearer refusal, on 2026-12-03.

**Package:** [spec F88 R3](../specs/video-trimming.md) ·
[file-maintenance.md, trim](../architecture/file-maintenance.md) ·
[testing-strategy §41 K10, U13](../testing-strategy.md)

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**`. `video-trimming.md` R3: a cover image saved as a video track is not a second video track, and the trimmed file keeps it unchanged.
- [x] backend → `{cmd,internal,providers}/**`. `isCoverArt`/`isStillTrack` (still codec plus an `image/*` MIME tag). `MainVideo` skips still tracks; the trim preflight doesn't count them (Matroska only); the Matroska cut leaves them out and the rebuild takes them whole from the original as a third mkvmerge input; the gate compares them by stream hash.
- [x] testing `testing-strategy` → `docs/testing-strategy.md` §41. Unit U13 (`TestIsCoverArt`, `TestTrimMKVArgsCarryStillTracksWhole`, `TestVerifyTrimStillTrack`); real-file K10 (`TestTrim_RealFiles_StillTrack`, plus K10 in `TestTrim_RealFiles`) in `holodex:test-image`. Mutation: with `stillTracks` returning nothing, all three K10 cuts fail.

## Up next — ordered (position = priority)

1. [x] [—] By-hand, after merge on the testbed's `edge` (owner's choice, 2026-12-03): trim a copy of one of the library's affected films (local ids 207, 209, 210) and confirm the covers survive. Passed on the testbed, 2026-12-03 (HOLODEX-642).
2. [x] [—] After the squash merge, pin a HOLODEX-641 "Decided in" line for the still-track bullet in `file-maintenance.md` (the trim section's pin names HOLODEX-613's commit). Pinned to `3cb3174d`.
3. [x] [—] At merge, move HOLODEX-641 to Done by hand if jira-sync doesn't. jira-sync moved it.

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-03 · testbed QA and pin
- skills: —
- handoff: The owner trimmed an affected film on the testbed's `edge` and it worked as expected, so HOLODEX-642 is Done; the still-track decision is pinned to `3cb3174d`, and nothing is left on this epic.

### 2026-12-03 · merge for testbed QA
- skills: —
- handoff: `edge` is built only from main, so the owner chose to merge #604 and run the by-hand trim of an affected film on the testbed afterwards, as HOLODEX-613 did.

### 2026-12-03 · diagnose and build
- skills: code-review
- handoff: The "second video track" refusal came from cover images saved as one-frame mjpeg video tracks by an outside ffmpeg remux; trim now treats those as cover art and carries them through unchanged in Matroska (MP4 still refuses one). Unit and real-file tests pass in `holodex:test-image`; the by-hand check on a real affected film is still open.
