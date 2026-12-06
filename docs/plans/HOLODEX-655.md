---
# Flightplan worklog — one epic, one worklog, one definition of done.
# Copy to <worklog.dir>/<KEY>.md (SessionStart scaffolds this automatically if missing).
# Schema + design: see the Flightplan plugin's own README and ADR-001 (in the plugin repo).
key: HOLODEX-655                 # the tracker key; must match the branch key regex
status: in-progress                 # DERIVED from the Gates below — nothing settled is todo, some movement
                             # is in-progress, all settled with a release_note is in-review. Only
                             # `done` and `released` are read from here (a merge and a release are
                             # facts the checklist can't see). Any other value is ignored, so this
                             # field cannot drift. If the status looks wrong, a gate is wrong.
profile: backend             # the gate posture (see flightplan.yaml `postures:`). Which gates this
                             # epic HAS — a judgment, so no hook sets it. SessionStart prompts every
                             # session until it does, and the Gates rows below are matched to it.
depends-on: []               # [KEY-…] cross-epic deps that must land first
release_note: Renamed files now stay short enough to write metadata back into, and a template whose name would be too long falls through to the next one in your list.
# approved:                  # the owner's sign-offs on `approve: true` gates (ADR-007). [x] means the
#   design:                  # artifact is committed; THIS means the owner looked and said yes. Written
#     on: 2026-09-20         # only by /implement (which asks) or /handoff (for a yes given this session);
#     at: 3f2a9c1            # `at` is the commit the yes was given against — change the artifact after it
                             # and the sign-off is stale: re-confirmed with the diff, never revoked.
---

# HOLODEX-655 · Rename makes names writeback can't write (231–255 bytes)

Done means rename never gives a name over the writeback budget (230 bytes, derived from the working-
file suffixes), a too-long template name falls through to the next template, writeback refuses a
too-long name up front with a plain message, and trim's edition names keep to the same budget.

**Design package:** [file-rename.md](../specs/file-rename.md) P0-2 / P0-3 / P0-4 ·
[fire-and-forget-writeback.md](../specs/fire-and-forget-writeback.md) R2.1b · testing-strategy § (to write)

## Gates — definition of done

<!-- These rows are GENERATED at scaffold time from flightplan.yaml `gates:`, filtered to the
     `postures:` default; an empty roster leaves no rows at all, and status then comes from the
     release note alone. The rows below are only the unscaffolded template's. Once `profile:` is set,
     match them to that posture, adding rows as well as removing them. States: [ ] not started · [/] in progress · [~] deliberately
     skipped · [x] done. [~] and [x] both count as SETTLED — an epic can reach a full count with a
     documented skip (ADR-004). PostToolUse(Skill) flips a gate to [/] when its skill runs; ONLY
     /handoff writes [~] or [x]. -->

- [x] spec `write-spec` → `docs/specs/**`
- [x] backend → `{cmd,internal,providers}/**`
- [x] testing `testing-strategy`

<!-- Deliberate-skip example — always say why; `until:` records what would reopen the concern later
     (as a fresh up-next item or its own issue — the gate itself stays settled):
- [~] security `security-review` — until: a mutation endpoint exists (read-only slice so far) -->

## Up next — ordered (position = priority)

<!-- Numbered queue. Position is the priority — no P1/P2 tags. Each item: [gate] one-liner — file path.
     ⛔ marks blocked (say on what). → KEY promotes a separable item to its own issue.
     The top item is surfaced in the SessionStart banner, clipped if long (the trailing path
     survives; the middle is dropped) — so keep it to one line.
     The CHECKBOX settles an item and nothing else does: [x] done, [~] dropped, same states as a gate
     row. A strikethrough is emphasis, not a state — `~~half~~ now do the rest` is a live item
     (ADR-008). This queue holds LIVE work only: delete a done item, move a dropped one to
     ## Dropped at the end of this file (ADR-010). The banner counts any settled item left here. -->

1. [ ] [—] Open the PR (draft, then ready) and get CI green — `gh pr`
2. [ ] [—] After merge: walk the owner through reordering their rename templates (drop `{film?}`, then the cast) and preview the plan
3. [ ] [—] Sweep HOLODEX-655 to Done on merge if CI doesn't — Jira

## Session log — append-only (cap: last 8 sessions; older → archive/)

<!-- One entry per session, newest at the top. PostToolUse(Skill) creates the entry + appends the
     `- skills:` line mechanically; /handoff writes the `- handoff:` sentence the next SessionStart
     banner echoes. Shape:
### 2026-07-10 · what happened this session
- skills: write-spec, architecture
- handoff: the sentence the next session should wake up to
-->

### 2026-12-06 · session (build)
- skills: code-review, handoff, implement
- note: the posture stays `backend`; the web/src change is copy only (two refusal lines, unit-tested), not a UI change. Trim editions get their own limit (222 bytes): a Matroska edition is built at `.holodex-new` and written through `.holodex-tmp.tags.xml`, 33 bytes in all.
- handoff: Crossed into build (backend posture, no sign-off gate) and built; every gate settled, PR open and marked ready. Next: CI green and merge, then walk the owner through reordering their rename templates.

### 2026-12-06 · session
- skills: code-review, handoff
- handoff: Bug confirmed (names over 230 bytes fail writeback; 2 prod files) and the spec fix is committed (230-byte cap, too-long falls through to the next template, writeback refuses up front); next is the testing-strategy rows, then the rename cap and fall-through in `internal/rename`.

## Dropped — newest first (the reason is the point)

<!-- Up-next items decided AGAINST, moved here by /handoff when dropped (ADR-010). Done items are
     deleted instead — git and the session log already record them; a dropped item has no other
     record, so its reason lives here. Shape:
- [~] [testing] <thing you decided not to do> — dropped 2026-07-29, <why>
-->

- [~] [backend] Cut the cast short with "et al." — dropped 2026-12-06, rename's read-back check would refuse it and the file-name cast source would hold only part of the cast
- [~] [backend] Shorter writeback temp names — dropped 2026-12-06, both broken files came from rename; the up-front refusal covers files named elsewhere
