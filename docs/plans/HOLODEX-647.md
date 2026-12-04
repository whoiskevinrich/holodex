---
# Flightplan worklog — one epic, one worklog, one definition of done.
# Copy to <worklog.dir>/<KEY>.md (SessionStart scaffolds this automatically if missing).
# Schema + design: see the Flightplan plugin's own README and ADR-001 (in the plugin repo).
key: HOLODEX-647                 # the tracker key; must match the branch key regex
status: done                        # DERIVED from the Gates below — nothing settled is todo, some movement
                             # is in-progress, all settled with a release_note is in-review. Only
                             # `done` and `released` are read from here (a merge and a release are
                             # facts the checklist can't see). Any other value is ignored, so this
                             # field cannot drift. If the status looks wrong, a gate is wrong.
profile: feature             # the gate posture (see flightplan.yaml `postures:`). Which gates this
                             # epic HAS — a judgment, so no hook sets it. SessionStart prompts every
                             # session until it does, and the Gates rows below are matched to it.
depends-on: []               # [KEY-…] cross-epic deps that must land first
release_note: "A video whose title is all lowercase or ALL CAPS now offers its Title Case form under the title, and the title's edit form has a Title Case button."  # the ONE user-facing sentence; authored once by /handoff, flows to the
                             # Release-Note: git trailer → release notes. An epic can't close with all
                             # gates [x] but this empty.
approved:
  design:
    on: 2026-12-03
    at: 36a6a164   # #609's squash commit on main; docs/design/** is byte-identical to 9018ef8c, the branch-only merge commit the owner's yes was re-pinned to
# approved:                  # the owner's sign-offs on `approve: true` gates (ADR-007). [x] means the
#   design:                  # artifact is committed; THIS means the owner looked and said yes. Written
#     on: 2026-09-20         # only by /implement (which asks) or /handoff (for a yes given this session);
#     at: 3f2a9c1            # `at` is the commit the yes was given against — change the artifact after it
                             # and the sign-off is stale: re-confirmed with the diff, never revoked.
---

# HOLODEX-647 · Title Case for a video title (F92)

The owner can fix a video title's casing in two clicks: a suggestion under an all-lowercase or ALL
CAPS title opens the edit form already converted, and a Title Case button in the form converts any
title. Nothing saves until Save.

**Design package:** [spec](../specs/video-title-case.md) · no architecture (no technology fork) · [handoff](../design/video-title-case-handoff.md) + [mockup](../design/video-title-case-mockup.svg) · testing-strategy § (to write)

## Gates — definition of done

<!-- These rows are GENERATED at scaffold time from flightplan.yaml `gates:`, filtered to the
     `postures:` default; an empty roster leaves no rows at all, and status then comes from the
     release note alone. The rows below are only the unscaffolded template's. Once `profile:` is set,
     match them to that posture, adding rows as well as removing them. States: [ ] not started · [/] in progress · [~] deliberately
     skipped · [x] done. [~] and [x] both count as SETTLED — an epic can reach a full count with a
     documented skip (ADR-004). PostToolUse(Skill) flips a gate to [/] when its skill runs; ONLY
     /handoff writes [~] or [x]. -->

- [x] spec `write-spec` → `docs/specs/**`
- [x] design `design-handoff` → `docs/design/**`
- [~] backend → `{cmd,internal,providers}/**` — no backend change: the save reuses the existing title decision and its collision check
- [x] frontend → `web/src/**`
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

1. [ ] [testing] Human QA 9 on main: the suggestion reads as a quiet hint — `docs/design/video-title-case-handoff.md`
2. [ ] [frontend] Hide the suggestion while a title collision verdict shows (review nit, skipped) — `web/src/routes/media/[id]/+page.svelte`

## Session log — append-only (cap: last 8 sessions; older → archive/)

<!-- One entry per session, newest at the top. PostToolUse(Skill) creates the entry + appends the
     `- skills:` line mechanically; /handoff writes the `- handoff:` sentence the next SessionStart
     banner echoes. Shape:
### 2026-07-10 · what happened this session
- skills: write-spec, architecture
- handoff: the sentence the next session should wake up to
-->

### 2026-12-03 · drop the bulk follow-up
- skills: none
- handoff: #609 merged as 36a6a164; the owner ruled bulk title fixing out of scope, so HOLODEX-648 is Won't Do and the spec no longer lists it — left: human QA 9 on main and the collision-verdict nit.

### 2026-12-03 · session
- skills: design-handoff, implement, code-review
- handoff: Built, QA'd in Cinémathèque (agent QA 1–8 pass), owner confirmed the build matches the mockup and re-signed the design at 1d7f2e83; every gate is settled and #609 is marked ready for review — next is the merge, then human QA 9 against main.

## Dropped — newest first (the reason is the point)

<!-- Up-next items decided AGAINST, moved here by /handoff when dropped (ADR-010). Done items are
     deleted instead — git and the session log already record them; a dropped item has no other
     record, so its reason lives here. Shape:
- [~] [testing] <thing you decided not to do> — dropped 2026-07-29, <why>
-->

- [~] [—] Library pass for one-case titles (HOLODEX-648, Won't Do) — dropped 2026-12-03, the owner ruled bulk title fixing out of scope (RD6); it was never a deferral