---
key: HOLODEX-701
status: in-progress
profile: backend
depends-on: []
release_note: Flipping or trimming an MKV with embedded fonts no longer fails because of the fonts' older file types.
---

# HOLODEX-701 · MKV integration tests on Windows with MKVToolNix

Done means `internal/writeback` and `internal/maintenance` pass with `-tags integration` on Windows,
with no product check loosened.

**Design package:** no spec or design change · no technology fork; the mkvmerge flag is recorded in
[file-maintenance.md](../architecture/file-maintenance.md)

## Gates — definition of done

- [~] spec `write-spec` → `docs/specs/**` — no rule changes; the output contract already says attachments are kept
- [x] backend → `{cmd,internal,providers}/**` — mkvmerge is told to keep old-style font types when a file has no `font/*` one
- [x] testing `testing-strategy` — "Font types" fixture row; both packages pass on Windows (MKVToolNix 103) and in the image (92)

## Up next — ordered (position = priority)

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-29 · build
- skills: holodex-jira, holodex-ship, code-review, handoff
- Two tests were wrong: the poster read-back lacked `-ee`, and two fixtures let ffmpeg on Windows store the attachment's full path as its name. The verifier was right to refuse the shortened name, so it is unchanged.
- One real bug sat behind the fixture: mkvmerge rewrites old-style font types on a remux, and the verifier then refuses the file.
- Spun out: flipping an MKV with AAC audio starts the video one frame late under ffmpeg 7.1 → HOLODEX-702.
- handoff: Every gate is settled and the PR is open. Next: the owner merges it; HOLODEX-702 is separate work.
