---
# Flightplan worklog — one epic, one worklog, one definition of done.
key: HOLODEX-657
status: in-progress
profile: full
depends-on: []
release_note: On Tags, a tag whose videos are missing from disk or in Trash now says so ("0 · 3 missing"), and you can delete any tag from its ⋯ menu or its page, optionally blocking the name so a rescan doesn't bring it back.
approved:
  design:
    on: 2026-12-06
    at: b3b34019
---

# HOLODEX-657 · Why a tag shows 0, and deleting a tag by hand

Done means:
- the owner sees why a tag reads 0 ("N missing", "N in trash") on every `/tags` view and the tag page;
- the owner can delete any tag from the Manage-mode ⋯ menu or the tag page. The confirmation offers to deny
  the term when files carry it, so a rescan doesn't re-create the tag.

The bug report was "unused tags aren't trashed". On production (2026-12-06) 34 of 43 zero-count tags were
tied only to videos missing from disk. Those still hold their tags by design. The unused-tag sweep runs
(22 runs), and Trash empties itself (7 days).

**Design package:**
- [tag-governance-and-video-enrichment.md](../specs/tag-governance-and-video-enrichment.md): "Why a tag
  shows 0" and "Deleting a tag by hand"
- [unused-tag-visibility-and-delete-handoff.md](../design/unused-tag-visibility-and-delete-handoff.md)
- [testing-strategy.md §47](../testing-strategy.md)

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**`
- [~] architecture `architecture` → `docs/architecture/**` — no technology fork (it reuses the merge's cleanup steps and the existing deny-list)
- [x] design `design-handoff` → `docs/design/**`
- [x] backend → `{cmd,internal,providers}/**`
- [x] frontend → `web/src/**`
- [x] testing `testing-strategy`
- [x] security `security-review`

## Up next — ordered (position = priority)

1. [ ] [design] Re-confirm the handoff's one-line change since b3b34019 (Hidden column hidden below `sm`, like Parent), then re-pin `at:` — `docs/design/unused-tag-visibility-and-delete-handoff.md`
2. [ ] [—] Mark PR #624 ready once CI is green and the sign-off is current — `gh pr ready`
3. [ ] [—] After merge: reseed the local stress fixture (QA marked videos missing/trashed and deleted two tags) — `go run ./testdata/stressseed`
4. [ ] [—] Sweep HOLODEX-657 to Done on merge if CI doesn't — Jira

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-06 · session (build)
- skills: code-review, security-review
- note: Code review fixed two nits (Manage chip's reason gated on owner view; vocabulary translation recorded) and kept the Hidden column hidden below `sm`, written into the handoff. Security review found nothing (owner gate, bound SQL, integer image path, visitor clearing, SameSite=Strict).
- handoff: Built and QA'd on the stress fixture; every gate settled. The design sign-off is stale by one handoff line, so re-confirm it before marking PR #624 ready.

### 2026-12-06 · session (design)
- skills: implement
- note: Dropped "trashed videos count as gone" (option D part 1). Production showed all 34 hidden-only tags tied to missing files, with Trash emptying itself in 7 days, so the trash clock would gain nothing.
- note: The owner approved the handoff with the reason showing whenever a hidden count is non-zero, not only at 0.
- handoff: Crossed into build — design signed off at b3b34019; draft PR open. Start at the backend hidden counts and the delete endpoint.

## Dropped — newest first (the reason is the point)

- [~] [backend] Trashed videos release their tags at once (start the 30 days on trash, stop on restore) — dropped 2026-12-06. Trash empties itself after 7 days, which already releases them. On production, 0 of the 34 hidden-only tags were trash-only.
