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
- [x] backend → `{cmd,internal,providers}/**`
- [/] frontend → `web/src/**`
- [x] testing `testing-strategy`
- [x] security `security-review`

## Up next — ordered (position = priority)

1. [ ] [frontend] Owner compares the built tag page, video page and write dialog with the approved mockup — `docs/design/person-tag-writeback-mockup.svg`
2. [ ] [design] Owner re-confirms the handoff: status line, and "No video has this tag." when the actor switch is off — `docs/design/person-tag-writeback-handoff.md`
3. [ ] [—] Move the epic by hand: In Review when the PR is marked ready, Done on merge

Spun out: HOLODEX-692, a tag with a comma, semicolon or slash in its name never reads as on the file.

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-25 · session
- skills: write-spec, handoff, architecture, design-handoff, implement, code-review, security-review
- handoff: The build is done, tested, reviewed and pushed to the draft PR. Ready is held on the owner: compare the built pages with the approved mockup, and re-confirm two small handoff edits.
