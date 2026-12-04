---
# Flightplan worklog — one epic, one worklog, one definition of done.
# Copy to <worklog.dir>/<KEY>.md (SessionStart scaffolds this automatically if missing).
# Schema + design: see the Flightplan plugin's own README and ADR-001 (in the plugin repo).
key: HOLODEX-646                 # the tracker key; must match the branch key regex
status: in-progress                 # DERIVED from the Gates below — nothing settled is todo, some movement
                             # is in-progress, all settled with a release_note is in-review. Only
                             # `done` and `released` are read from here (a merge and a release are
                             # facts the checklist can't see). Any other value is ignored, so this
                             # field cannot drift. If the status looks wrong, a gate is wrong.
profile: full                # the gate posture (see flightplan.yaml `postures:`). Which gates this
                             # epic HAS — a judgment, so no hook sets it. SessionStart prompts every
                             # session until it does, and the Gates rows below are matched to it.
depends-on: []               # [KEY-…] cross-epic deps that must land first
release_note: "Owner view shows how many field decisions are left on each video: a chip on every card, a To decide column, a Most to decide sort and a decisions: search condition."  # the ONE user-facing sentence; authored once by /handoff, flows to the
                             # Release-Note: git trailer → release notes. An epic can't close with all
                             # gates [x] but this empty.
# approved:                  # the owner's sign-offs on `approve: true` gates (ADR-007). [x] means the
#   design:                  # artifact is committed; THIS means the owner looked and said yes. Written
#     on: 2026-09-20         # only by /implement (which asks) or /handoff (for a yes given this session);
#     at: 3f2a9c1            # `at` is the commit the yes was given against — change the artifact after it
                             # and the sign-off is stale: re-confirmed with the diff, never revoked.
approved:
  design:
    on: 2026-12-04
    at: 42e3db4e
---

# HOLODEX-646 · Decisions left on a video (F91)

Done means the owner can sort and filter Media by how many field decisions are still theirs to make,
and every video card and list row shows the video's provider link state and that count. It's a
follow-up to F90 (HOLODEX-626) and lands after F90 merges.

**Design package:** [spec](../specs/decisions-left.md) · [architecture](../architecture/field-resolution.md) (undecided conflicts, in the `entity_field_state` section) · [handoff](../design/decisions-left-handoff.md) · [testing-strategy §45](../testing-strategy.md#45-decisions-left-on-a-video-f91-holodex-646)

## Gates — definition of done

<!-- These rows are GENERATED at scaffold time from flightplan.yaml `gates:`, filtered to the
     `postures:` default; an empty roster leaves no rows at all, and status then comes from the
     release note alone. The rows below are only the unscaffolded template's. Once `profile:` is set,
     match them to that posture, adding rows as well as removing them. States: [ ] not started · [/] in progress · [~] deliberately
     skipped · [x] done. [~] and [x] both count as SETTLED — an epic can reach a full count with a
     documented skip (ADR-004). PostToolUse(Skill) flips a gate to [/] when its skill runs; ONLY
     /handoff writes [~] or [x]. -->

- [x] spec `write-spec` → `docs/specs/**`
- [x] architecture `architecture` → `docs/architecture/**`
- [x] design `design-handoff` → `docs/design/**`
- [x] backend → `{cmd,internal,providers}/**` — 0078 + the drain's `undecided` flag (RD10: a removed file value settles it); `decisions_desc` sort, owner-only `decisions:` condition, `decisions {left, link}` on owner tiles, drained on playlist reads too
- [x] frontend → `web/src/**` — `curation/DecisionsMark` on every owner card (grid, Film page, related shelves) and in Media's To decide column; Most to decide sort; `decisions` chip words + syntax help; QA'd live on the stress fixture in Cinémathèque
- [x] testing `testing-strategy` — §45: query, drain, migration, link-state, API (incl. visitor refusal at every entry point) and card tests, each mutation-checked; Film page by QA
- [x] security `security-review` — 2026-12-04, no findings: the sort, condition and card field are refused or absent for visitors at every entry point, SQL binds every value, the new drain runs on owner paths only; SEC-12 and SEC-15 extended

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

1. [ ] [—] On merge, move HOLODEX-646 to Done if CI doesn't — Jira

## Session log — append-only (cap: last 8 sessions; older → archive/)

<!-- One entry per session, newest at the top. PostToolUse(Skill) creates the entry + appends the
     `- skills:` line mechanically; /handoff writes the `- handoff:` sentence the next SessionStart
     banner echoes. Shape:
### 2026-07-10 · what happened this session
- skills: write-spec, architecture
- handoff: the sentence the next session should wake up to
-->

### 2026-12-04 · merged as 4d0d780e
- skills: —
- handoff: F91 is merged to main as 4d0d780e (PR #616) and its architecture "Decided in" line is pinned; nothing is left but confirming Jira reads Done.

### 2026-12-04 · F90 merged; architecture + cross-spec edits
- skills: handoff, implement, code-review, security-review
- handoff: Every gate is settled (security review: no findings; testing §45 written, mutation-checked) and PR #616 is marked ready for review. Next, review and squash-merge, then pin the `undecided` "Decided in" line.

### 2026-12-03 · session
- skills: handoff, design-handoff
- handoff: F91 spec, design (signed off at e8c2bd79) and storage choice (a flag on F90's field-state rows; images never count, RD9) are settled; everything left waits on F90 (HOLODEX-626) merging. Then write the architecture section, make the two spec edits and /implement.

## Dropped — newest first (the reason is the point)

<!-- Up-next items decided AGAINST, moved here by /handoff when dropped (ADR-010). Done items are
     deleted instead — git and the session log already record them; a dropped item has no other
     record, so its reason lives here. Shape:
- [~] [testing] <thing you decided not to do> — dropped 2026-07-29, <why>
-->
