---
# Flightplan worklog — one epic, one worklog, one definition of done.
# Copy to <worklog.dir>/<KEY>.md (SessionStart scaffolds this automatically if missing).
# Schema + design: see the Flightplan plugin's own README and ADR-001 (in the plugin repo).
key: HOLODEX-620             # the tracker key; must match the branch key regex
status: in-progress          # DERIVED from the Gates below — nothing settled is todo, some movement
                             # is in-progress, all settled with a release_note is in-review. Only
                             # `done` and `released` are read from here (a merge and a release are
                             # facts the checklist can't see). Any other value is ignored, so this
                             # field cannot drift. If the status looks wrong, a gate is wrong.
profile: backend             # the gate posture (see flightplan.yaml `postures:`). Which gates this
                             # epic HAS — a judgment, so no hook sets it. SessionStart prompts every
                             # session until it does, and the Gates rows below are matched to it.
depends-on: []               # [KEY-…] cross-epic deps that must land first
release_note: In the On writeback rename mode, writing metadata to a file whose Holodex-given name is out of date now renames it in the same step.  # the ONE user-facing sentence; authored once by /handoff, flows to the
                             # Release-Note: git trailer → release notes. An epic can't close with all
                             # gates [x] but this empty.
---

# HOLODEX-620 · Rename media files: On-writeback and Job modes (F86 second slice)

Done means the two file-rename modes the File names tab already offers actually act: On writeback
renames a drifted file inside the write job, and Job sweeps drifted names after the settle window.

**Design package:** [spec F86](../specs/file-rename.md) (P0-7) · [architecture](../architecture/file-rename.md) · [testing-strategy §39](../testing-strategy.md#39-rename-media-files-from-a-template-f86-holodex-602)

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**` — P0-7 already states both modes; the open question now gates Job only
- [/] backend — On writeback landed; Job's sweep is still to build
- [/] testing `testing-strategy` — R23 unit-tested; R14 and the sweep half of R24 wait on Job

## Up next — ordered (position = priority)

1. [ ] [backend] Job mode: a settle-window sweep over `video_file_names.desired_*` (R14, sweep half of R24) — `internal/rename/`  ⛔ blocked on the owner's media-server rename test (spec Open Questions, QA 21)
2. [ ] [testing] R23's `make test-integration` case against a real MKV (write, rename, read-back) — `internal/writequeue/`
3. [ ] [testing] QA 15 on the owner's own library and the workbench instance (passed on a scratch MP4 library; not yet on real media)

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-06 · QA 15 on a scratch library
- skills: —
- handoff: QA 15 passed from the media details page on two ffmpeg-made MP4s: a never-named file wrote its title and kept its name; after a Manual rename, a changed title written back renamed `Alpha One.mp4` → `Alpha Two.mp4` (journal trigger `writeback`), and the page showed the rename and History (2).

### 2026-12-06 · On writeback rename built
- skills: code-review
- handoff: On writeback now renames out-of-date files inside the write job (`Executor.OnWriteback`, wired in main.go); Job mode is next and still waits on the owner's media-server test.

## Dropped — newest first (the reason is the point)
