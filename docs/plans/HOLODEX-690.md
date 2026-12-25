---
key: HOLODEX-690
status: in-progress
profile: full
depends-on: []
release_note: You can now choose which of a person's tags are saved to the files of the videos they act in.
---

# HOLODEX-690 · Save chosen person tags to files

File writeback on each tag becomes two independent switches: save it when the video is tagged with it (today's
switch), and save it when an actor in the video is. Done when every P0 line of the spec has a test and no existing file or pending write
changes on upgrade.

**Design package:** [person-tag-writeback.md](../specs/person-tag-writeback.md) ·
[person-tag-writeback-mockup.svg](../design/person-tag-writeback-mockup.svg) (proposal, no handoff yet)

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

## For the architecture gate

Holodex must remember which tags it wrote to a file only because of a person. These are
the places that go wrong without that record, or that must allow for the actor switch:

| Where | What goes wrong |
|---|---|
| The re-read after a write, and any rescan (`replaceAssociations`) | Links every name in the file's tag keys to the video |
| Enrichment (`MaterializeVideoTags`) | Attaches the resolved `genres`, which can include the file's own Genre |
| The next write (`genreWritebackItemsFrom`) | Adds the file's raw genres back, so a tag no longer saved never leaves |
| Dropping tags whose video switch is off (`genreWritebackItemsFrom` and the other tag keys) | Must not drop one that the actor switch saves |
| Undoing a writeback (`Queue.Revert`) | Restores the file's names, so the record must go back with them |
| Moving or folding a video (`video_move.go`, `video_fold.go`) | The record must follow the video, as `file_tags` does |

Completeness and the video page also read the write set, so they need the person tags kept apart from it.

## Gates — definition of done

- [/] spec `write-spec` → `docs/specs/**`
- [ ] architecture `architecture` → `docs/architecture/**`
- [ ] design `design-handoff` → `docs/design/**`
- [ ] backend → `{cmd,internal,providers}/**`
- [ ] frontend → `web/src/**`
- [ ] testing `testing-strategy`
- [ ] security `security-review`

## Up next — ordered (position = priority)

1. [ ] [spec] Owner reviews the revised spec and mockup — `docs/specs/person-tag-writeback.md`
2. [ ] [—] `/architecture`: how the record above is kept
3. [ ] [—] `/design-handoff` from the approved mockup

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-25 · session
- skills: write-spec, handoff
- handoff: Spec and mockup revised to the owner's layout: two independent File writeback switches per tag, and hover text that names a tag's source. Next: the owner's review of both, then `/architecture` for how Holodex remembers which file tags came from people.
