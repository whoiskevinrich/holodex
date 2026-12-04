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
- [x] backend → `{cmd,internal,providers}/**` — migration 0078 `file_cast`, recorded at `UpsertVideo` from the Artist extra, scanner fill via `StatByPath`, `PersonIdentityKeys`, owner-only actors stamp (shared `applySetSync`), `writebackMedia` recompute, empty cast deletes Artist (no-op when the file has none)
- [/] frontend → `web/src/**` — `isSetRow`/`isCastSetRow`, `setNouns`, one `setRowBody` snippet; built and live-QA'd, waiting on the owner's build-vs-mockup comparison
- [x] testing `testing-strategy` — repo, guard, API (incl. visitor), worker, SPA unit, exiftool integration on MKV+MP4, live QA; stamp and owner gate mutation-checked
- [~] security — no auth, access or infrastructure change

## Up next — ordered (position = priority)

1. [ ] [frontend] Owner compares the built Actors row with the approved mockup (handoff §5), then settle the gate
2. [ ] [testing] Check a Matroska file with two language-tagged Artist tags: does a write leave the second behind? — `internal/metadata/extractor.go` CastFromExtra
3. [ ] [—] Pin writeback.md's "Decided in" to the squash commit after merge

## Session log — newest first (cap: last 8 sessions; older → archive/)

### 2026-12-04 · diagnose the People writeback gap, design the cast set row
- skills: question cards (3 owner answers), Explore subagent (tag set row map), implement, handoff, code-review
- code-review high --fix: 5 findings; fixed the visitor leak of removed people (cast stamp now owner-only) and sync-path duplicate set entries; Matroska two-Artist case left as Up next 2.
- handoff: Backend, frontend and tests are built and pushed on draft PR #617 (full Go suite and web check green); start at the owner's build-vs-mockup comparison of the Actors row, which holds the frontend gate.
