---
key: HOLODEX-702
status: in-progress
profile: backend
depends-on: []
release_note: Flipping a video no longer moves the picture out of step with its sound.
---

# HOLODEX-702 · A flip keeps the video's start time

Done means every frame of a flipped file shows at the time it had in the original, on ffmpeg 7.1 (the
image) and 9.1 (Windows), and the gate refuses a flip that moves the video's start.

**Design package:** spec [video-file-maintenance.md](../specs/video-file-maintenance.md) rule 7 · no
technology fork; the ffmpeg flags are recorded in
[file-maintenance.md](../architecture/file-maintenance.md)

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**` — output contract rule 7 names the first video frame's time
- [x] backend → `{cmd,internal,providers}/**` — `-copyts` and the source's encoder clock on both containers; `Verify` compares the first decoded frame's time
- [x] testing `testing-strategy` — "Start times" fixture row; the package passes with `-tags integration` on Windows and in the image

## Up next — ordered (position = priority)

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-29 · build
- skills: holodex-jira, holodex-ship, code-review, handoff
- Cause: ffmpeg moves its input so the container starts at zero. A longer AAC priming moved the video three frames, and a file whose tracks all start late lost the whole offset on 9.1 too. ffmpeg also rounds frames to the frame-rate clock.
- MP4 was affected less: its tracks move together, so sync held, but a late start was lost and a start between two frame ticks was rounded.
- The gate reads the first frame ffmpeg decodes, not ffprobe's `start_time`, which counts leading packets no decoder can show.
- Spun out: an ffmpeg-written MKV whose tracks all start late is refused on length → HOLODEX-703. A variable-frame-rate MP4 is refused on frame rate, as before → HOLODEX-704.
- handoff: Every gate is settled and the PR is open. Next: the owner merges it; HOLODEX-703 and HOLODEX-704 are separate work.
