---
# Flightplan worklog — one epic, one worklog, one definition of done.
# Copy to <worklog.dir>/<KEY>.md (SessionStart scaffolds this automatically if missing).
# Schema + design: see the Flightplan plugin's own README and ADR-001 (in the plugin repo).
key: HOLODEX-659                 # the tracker key; must match the branch key regex
status: in-progress                 # DERIVED from the Gates below — nothing settled is todo, some movement
                             # is in-progress, all settled with a release_note is in-review. Only
                             # `done` and `released` are read from here (a merge and a release are
                             # facts the checklist can't see). Any other value is ignored, so this
                             # field cannot drift. If the status looks wrong, a gate is wrong.
profile: feature             # the gate posture (see flightplan.yaml `postures:`). Which gates this
                             # epic HAS — a judgment, so no hook sets it. SessionStart prompts every
                             # session until it does, and the Gates rows below are matched to it.
depends-on: []               # [KEY-…] cross-epic deps that must land first
release_note: You can now change or remove a video's part and edition from its page, and remove either tag from the file in the Write to file dialog.  # the ONE user-facing sentence; authored once by /handoff, flows to the
                             # Release-Note: git trailer → release notes. An epic can't close with all
                             # gates [x] but this empty.
approved:
  design:
    on: 2026-12-08
    at: dfbd7633
# approved:                  # the owner's sign-offs on `approve: true` gates (ADR-007). [x] means the
#   design:                  # artifact is committed; THIS means the owner looked and said yes. Written
#     on: 2026-09-20         # only by /implement (which asks) or /handoff (for a yes given this session);
#     at: 3f2a9c1            # `at` is the commit the yes was given against — change the artifact after it
                             # and the sign-off is stale: re-confirmed with the diff, never revoked.
---

# HOLODEX-659 · Edit and remove a video's part and edition

Bug: once a video has a part or edition, the owner can't change or remove it from the media page
or the writeback dialog. Done when the owner's header pill edits in place and its `×` removes the
value, the writeback dialog offers None on both rows, and a removal deletes the file tag.

**Design package:** [media-parts.md RD8a](../specs/media-parts.md) ·
[entity-identity-card.md RD6](../specs/entity-identity-card.md) ·
[part-edition-edit-remove-handoff.md](../design/part-edition-edit-remove-handoff.md) ·
`docs/testing-strategy.md` §49

## Gates — definition of done

<!-- These rows are GENERATED at scaffold time from flightplan.yaml `gates:`, filtered to the
     `postures:` default; an empty roster leaves no rows at all, and status then comes from the
     release note alone. The rows below are only the unscaffolded template's. Once `profile:` is set,
     match them to that posture, adding rows as well as removing them. States: [ ] not started · [/] in progress · [~] deliberately
     skipped · [x] done. [~] and [x] both count as SETTLED — an epic can reach a full count with a
     documented skip (ADR-004). PostToolUse(Skill) flips a gate to [/] when its skill runs; ONLY
     /handoff writes [~] or [x]. -->

- [x] spec `write-spec` → `docs/specs/**` — media-parts RD8a, entity-identity-card RD6, studio-clear non-goals
- [x] design `design-handoff` → `docs/design/**` — part-edition-edit-remove-handoff.md + SVG
- [x] backend → `{cmd,internal,providers}/**` — `part` on the clear allowlist; ffmpeg PART_NUMBER delete names `track`; underscore names on bare-tag containers only
- [/] frontend → `web/src/**` — built (header pill edit + ×, None chip); owner pushed back at the build-vs-mockup check 2026-12-08
- [x] testing `testing-strategy` — §49; part_clear integration (MP4, Matroska mkvpropedit + ffmpeg), api lifecycle, partEditionNone vitest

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

1. [ ] [frontend] resolve the owner's push-back on build vs mockup (what diverges: ask) — `web/src/routes/media/[id]/+page.svelte`, `writeback/WritebackFormDialog.svelte`
2. [ ] [—] On ready: move HOLODEX-659 to In Review is CI's; on merge confirm Done

## Session log — append-only (cap: last 8 sessions; older → archive/)

<!-- One entry per session, newest at the top. PostToolUse(Skill) creates the entry + appends the
     `- skills:` line mechanically; /handoff writes the `- handoff:` sentence the next SessionStart
     banner echoes. Shape:
### 2026-07-10 · what happened this session
- skills: write-spec, architecture
- handoff: the sentence the next session should wake up to
-->

### 2026-12-08 · session
- skills: code-review, handoff
- handoff: Build committed on draft PR #628 (backend + testing settled); held short of ready — owner pushed back at the build-vs-mockup check, so start at Up next #1 by asking what diverges.

### 2026-12-07 · bug filed, traced, design phase written
- skills: (none — spec/handoff edited in place), implement
- handoff: Crossed into build — design signed off at dfbd7633; draft PR to open. Start at Up next #1 (part tag-delete proof).

## Dropped — newest first (the reason is the point)

<!-- Up-next items decided AGAINST, moved here by /handoff when dropped (ADR-010). Done items are
     deleted instead — git and the session log already record them; a dropped item has no other
     record, so its reason lives here. Shape:
- [~] [testing] <thing you decided not to do> — dropped 2026-07-29, <why>
-->
