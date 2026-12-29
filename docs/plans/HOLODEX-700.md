---
key: HOLODEX-700
status: in-progress
profile: backend
depends-on: []
release_note: After a poster is written to a video's file, the file's own cover art becomes the chosen poster, so a later change to the provider's poster no longer marks the video out of sync.
---

# HOLODEX-700 · A written poster becomes the file's choice

Done means that once a poster is in the file, "In the file" is the decided poster, and a failed write
or a newer choice is left alone.

**Design package:** [spec F85 P0-5a](../specs/writeback-poster-sources.md) · no technology fork; the
rule is recorded in [writeback.md](../architecture/writeback.md)

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**` — F85 P0-5a; the owner chose "switch to In the file" over keeping the picked source on 2026-12-28
- [x] backend → `{cmd,internal,providers}/**` — the decision moves after the read-back; keeping one of two duplicates leaves a file poster behind
- [x] testing `testing-strategy` — §63

## Up next — ordered (position = priority)

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-29 · build
- skills: holodex-jira, holodex-ship, code-review, handoff
- handoff: Every gate is settled, the poster write is proven on a real MP4 and a real MKV (mkvpropedit), and the PR is ready for review. Next: the owner merges it.

## Dropped — newest first (the reason is the point)

- [~] [spec] A one-time update for posters written before this change — not chosen by the owner, 2026-12-28
