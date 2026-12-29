---
key: HOLODEX-705
status: in-progress
profile: backend
depends-on: []
release_note: After a provider's overview is written to a video's file, the file's own overview becomes the chosen one, so a later rewording by the provider no longer marks the video out of sync.
---

# HOLODEX-705 · A written overview becomes the file's choice

Done means that once a provider's overview is in the file and reads back as written, "In the file" is
the decided overview, and every other field, a failed write or a newer choice is left alone.

**Design package:** [spec F36 P1-9](../specs/field-source-of-truth.md) · no technology fork; the rule
is recorded in [writeback.md](../architecture/writeback.md)

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**` — F36 P1-9; the owner chose overview only on 2026-12-29
- [x] backend → `{cmd,internal,providers}/**` — the decision moves after the read-back; keeping one of two duplicates leaves a file overview behind
- [x] testing `testing-strategy` — §64

## Up next — ordered (position = priority)

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-29 · build
- skills: holodex-jira, holodex-ship, code-review, handoff
- Review fix: keeping one of two duplicates still copied the trashed file's own overview or poster choice when that field had another edit; now it never does. A moved file still keeps its choice.
- handoff: Every gate is settled, the overview write is proven on a real MP4 and a real MKV, and the PR is ready for review. Next: the owner merges it.

## Dropped — newest first (the reason is the point)

- [~] [spec] Moving title, release date, original language, studio, film, edition, part or Custom values — not chosen by the owner, 2026-12-29: a provider's correction or a rename there should still show
