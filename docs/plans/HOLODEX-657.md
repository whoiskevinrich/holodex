---
# Flightplan worklog — one epic, one worklog, one definition of done.
key: HOLODEX-657
status: in-progress
profile: full
depends-on: []
release_note:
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
- testing-strategy § (to write)

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**`
- [~] architecture `architecture` → `docs/architecture/**` — no technology fork (it reuses the merge's cleanup steps and the existing deny-list)
- [/] design `design-handoff` → `docs/design/**`
- [ ] backend → `{cmd,internal,providers}/**`
- [ ] frontend → `web/src/**`
- [ ] testing `testing-strategy`
- [ ] security `security-review`

## Up next — ordered (position = priority)

1. [ ] [design] Owner sign-off on the handoff and mockup; record it under `approved:` — `docs/design/unused-tag-visibility-and-delete-handoff.md`
2. [ ] [backend] Owner-only hidden counts (missing / in trash) on the tag list and tag detail; `DELETE /tags/{id}?deny=` — `internal/repo`, `internal/api`
3. [ ] [frontend] Reason formatter, chips, posters, Hidden column, hero, ⋯ Delete tag, Manage section, dialog — `web/src/routes/tags`
4. [ ] [testing] Testing-strategy rows and tests — `docs/testing-strategy.md`
5. [ ] [security] Security review of the owner-gated delete — `/security-review`
6. [ ] [—] Sweep HOLODEX-657 to Done on merge if CI doesn't — Jira

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-06 · session (design)
- skills: (none)
- note: Dropped "trashed videos count as gone" (option D part 1). Production showed all 34 hidden-only tags tied to missing files, with Trash emptying itself in 7 days, so the trash clock would gain nothing.
- handoff: Spec and design handoff (with SVG mockup) are committed. Next is the owner's sign-off on the handoff, then the backend counts and delete endpoint.

## Dropped — newest first (the reason is the point)

- [~] [backend] Trashed videos release their tags at once (start the 30 days on trash, stop on restore) — dropped 2026-12-06. Trash empties itself after 7 days, which already releases them. On production, 0 of the 34 hidden-only tags were trash-only.
