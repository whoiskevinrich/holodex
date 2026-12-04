---
key: HOLODEX-650
status: in-progress
profile: full
depends-on: []
release_note: "Adding or removing a person on a video now lights the Write button, and the writeback dialog writes the cast like it writes tags: on file, will add, will drop."
approved:
  design:
    on: 2026-12-04
    at: ccce7709
---

# HOLODEX-650 · Cast set row: People edits reach the file

On the media page, People edits (an `actors` curation) never lit the Write button, and the writeback
dialog showed the cast as a read-only merge row. Merge fields carry no `in_sync` (field-source-of-truth
RD1); Tags got a set-valued carve-out in HOLODEX-401 and the cast never did. Confirmed on the stress
backend 2026-12-04. The rename plan already follows People edits, so that part was not a bug.

Owner chose Option A (2026-12-04): an Actors row that copies the Tags set row. Owner answers: Fc is
recorded from the cast write tag itself, whatever the mapping reads; an empty cast clears the file;
the person-tile on-file glyph is deferred to HOLODEX-651 (a sibling, `Relates`).

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**` — F72 extended in place: Cast definitions, P0-6–P0-9, AC 8–13
- [x] architecture `architecture` → `docs/architecture/**` — writeback.md: `videos.file_cast` from the write tag (rejected: mapped `file:` sources, ledger, extractor people list)
- [x] design `design-handoff` → `docs/design/**` — tag-set handoff §5 + `cast-set-writeback-mockup.svg`; owner signed off 2026-12-04 ("Approved, build it")
- [ ] backend → `{cmd,internal,providers}/**` — migration `file_cast`, record at `UpsertVideo`, scanner fill, person identity key, actors stamp after `collapsePersonAliases`, `writebackMedia` recompute + empty-clear
- [ ] frontend → `web/src/**` — generalize the tag set row (f36 `isTagSetRow`, cockpit `rowClass`/`willWrite`/`writeEntry`/diff, dialog snippet with a noun)
- [/] testing `testing-strategy` — planned row added; tests land with the build
- [~] security — no auth, access or infrastructure change

## Up next — ordered (position = priority)

1. [ ] [backend] Migration `file_cast`, record at UpsertVideo, scanner fill, actors stamp, write recompute — `internal/`
2. [ ] [frontend] Generalize the tag set row for actors — `web/src/lib/writebackCockpit.ts`, `WritebackFormDialog.svelte`
3. [ ] [testing] Integration round trip (Cast-read / Artist-write mapping) + live QA on a real MP4
4. [ ] [—] Pin writeback.md's "Decided in" to the squash commit after merge

## Session log — newest first (cap: last 8 sessions; older → archive/)

### 2026-12-04 · diagnose the People writeback gap, design the cast set row
- skills: question cards (3 owner answers), Explore subagent (tag set row map), implement, handoff
- handoff: Crossed into build — design signed off at ccce7709; draft PR open. Start at the backend: migration `file_cast` and recording at UpsertVideo.
