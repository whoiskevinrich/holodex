---
# Flightplan worklog — one epic, one worklog, one definition of done.
# Schema + design: see the Flightplan plugin's own README and ADR-001 (in the plugin repo).
key: HOLODEX-660                 # the tracker key; must match the branch key regex
status: in-progress                 # DERIVED from the Gates below — only `done` and `released` are read from here.
profile: feature             # the gate posture (see flightplan.yaml `postures:`)
depends-on: []               # [KEY-…] cross-epic deps that must land first
release_note:                # the ONE user-facing sentence; authored by /handoff
---

# HOLODEX-660 · × Remove on the Collection row, with Collection written to the file

Spun out of HOLODEX-659 (× Remove on Part and Edition). Holodex never writes Collection to the
file, so the Write to file dialog treats it as saved in Holodex only. Owner decisions 2026-12-08:
make Collection writable, so × Remove deletes the file tag like Part and Edition; and hide Remove
when the video's Collection comes from its film (detaching the film is how to remove it). Done
when Collection writes to and clears from the file on every container it maps to, and the dialog
offers × Remove on the Collection row except for a film-supplied value.

**Design package:** _(to write)_

## Gates — definition of done

- [ ] spec `write-spec` → `docs/specs/**`
- [ ] design `design-handoff` → `docs/design/**`
- [ ] backend → `{cmd,internal,providers}/**`
- [ ] frontend → `web/src/**`
- [ ] testing `testing-strategy`

## Up next — ordered (position = priority)

1. [ ] [backend] map what makes Collection writable and clearable (agent sweep) — `internal/writeback/tags.go`, `internal/api/decisions.go`
2. [ ] [spec] edit the owning spec for Collection writeback + Remove — `docs/specs/`
3. [ ] [design] extend the part/edition handoff §2 + mockup to the Collection row — `docs/design/part-edition-edit-remove-handoff.md`

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-08 · session
- skills: (none yet)
- handoff: Issue filed and branched; owner chose B (write Collection, Remove deletes the tag) and hiding Remove for film-supplied values — start at Up next #1.

## Dropped — newest first (the reason is the point)
