---
key: HOLODEX-690
status: in-progress
profile: full
depends-on: []
approved:
  design:
    on: 2026-12-25
    at: 7ad53239
release_note: You can now choose which of a person's tags are saved to the files of the videos they act in.
---

# HOLODEX-690 · Save chosen person tags to files

File writeback on each tag becomes two independent switches: save it when the video is tagged with it (today's
switch), and save it when an actor in the video is. Done when every P0 line of the spec has a test and no existing file or pending write
changes on upgrade.

**Design package:** [person-tag-writeback.md](../specs/person-tag-writeback.md) ·
[person-tag-writeback-handoff.md](../design/person-tag-writeback-handoff.md)

## Decisions (owner, 2026-12-25)

- Two independent File writeback switches per tag: when the video is tagged, and when an actor in it is. The
  tag is saved if either applies. The actor switch is off by default. Not a choice per person.
- The two sit under one "File writeback" heading, each line naming the tag (the owner's layout).
- Written to Genre with the video's own tags.
- File only: in Holodex the tag stays the person's. HOLODEX-685 keeps the wider question.
- Actors only.
- Hovering a tag on the video page says where it came from. HOLODEX-401 dropped the visible source label from
  the owner's chips; this brings the source back on hover only.
- A tag not on the file yet reads "Pending file write", in the hover text and beside a tag saved from an actor (the owner's wording).
- "Set in Holodex", not "Added by you": a writeback turns a file tag into a manual one when its video switch is
  off, so a manual tag wasn't always added by the owner.

## Architecture

A per-video record of the names written only because of an actor, checked where file tags become links:
[writeback.md](../architecture/writeback.md#tags-written-because-of-an-actor-are-recorded-per-video-and-never-linked-from-the-file).

For the build:

- `replaceAssociations` is the only place that links file tags. The extractor keeps the tag keys out of
  `video_metadata`, so enrichment and the raw-genres union, listed here earlier as risks, are not.
- The extra tag keys filter and the ignored-tag drop must keep a name the actor switch saves.
- `TestCloneClassifiesEveryTable` covers tables, not columns, so it won't notice if a trim's edition fails to
  copy the record. It needs its own test.
- Today a visitor's media read carries the genres row's `file_only`. It must not name a person's tag.

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**`
- [x] architecture `architecture` → `docs/architecture/**`
- [x] design `design-handoff` → `docs/design/**`
- [ ] backend → `{cmd,internal,providers}/**`
- [ ] frontend → `web/src/**`
- [ ] testing `testing-strategy`
- [ ] security `security-review`

## Up next — ordered (position = priority)

1. [ ] [testing] Map every P0 line of the spec to a test — `docs/testing-strategy.md`
2. [ ] [backend] Migration: the tag's actor switch and the video's record — `internal/db/migrations/`
3. [ ] [backend] Record check where file tags are linked, and the writeback set, job, revert and fold — `internal/repo/`
4. [ ] [backend] Switch, sync counts and tag sources in the API, owner only — `internal/api/`
5. [ ] [frontend] Tag page, video page, writeback dialogs, Manage menu — `web/src/`
6. [ ] [security] `/security-review`: visitors never see a person's tag through a video

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-25 · session
- skills: write-spec, handoff, architecture, design-handoff, implement
- handoff: Crossed into build: the owner signed off the design at 7ad53239, and the draft PR is open. Start at mapping the spec's P0 lines to tests.
