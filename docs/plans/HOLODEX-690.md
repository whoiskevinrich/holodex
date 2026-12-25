---
key: HOLODEX-690
status: in-progress
profile: full
depends-on: []
release_note: You can now choose which of a person's tags are saved to the files of the videos they act in.
---

# HOLODEX-690 · Save chosen person tags to files

A second switch on each tag, "Save from people", decides whether it is saved to the files of videos whose
actors have it. Done when every P0 line of the spec has a test and no existing file or pending write
changes on upgrade.

**Design package:** [person-tag-writeback.md](../specs/person-tag-writeback.md) ·
[person-tag-writeback-mockup.svg](../design/person-tag-writeback-mockup.svg) (proposal, no handoff yet)

## Decisions (owner, 2026-12-25)

- A second switch per tag, off by default. Not the File writeback switch, and not a choice per person.
- Written to Genre with the video's own tags.
- File only: in Holodex the tag stays the person's. HOLODEX-685 keeps the wider question.
- Actors only.

## For the architecture gate

Holodex must remember which tags it wrote to a file only because of a person. Without that record, each of
these turns the tag into the video's own, or keeps writing it for good:

| Where | What goes wrong |
|---|---|
| The re-read after a write, and any rescan (`replaceAssociations`) | Links every name in the file's tag keys to the video |
| Enrichment (`MaterializeVideoTags`) | Attaches the resolved `genres`, which can include the file's own Genre |
| The next write (`genreWritebackItemsFrom`) | Adds the file's raw genres back, so a tag no longer saved never leaves |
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

1. [ ] [spec] Owner reviews the spec and mockup — `docs/specs/person-tag-writeback.md`
2. [ ] [—] `/architecture`: how the record above is kept
3. [ ] [—] `/design-handoff` from the approved mockup

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-25 · session
- skills: write-spec, handoff
- handoff: Spec drafted from the owner's four choices, with a mockup. Next: the owner's review of both, then `/architecture` for how Holodex remembers which file tags came from people.
