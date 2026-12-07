---
# Flightplan worklog — one epic, one worklog, one definition of done.
key: HOLODEX-522
status: in-progress
profile: full                # migration (data model) + Trash page UI + an owner settings write
depends-on: []
release_note: Videos whose files have been missing for 30 days now go to Trash on their own, except ones you've edited, which wait for you on the Trash page.
approved:
  design:
    on: 2026-12-07
    at: c156e802
---

# HOLODEX-522 · Missing videos go to Trash on their own (F95)

Done when a video missing for longer than the owner's setting (default 30 days) goes to Trash by
itself, videos carrying owner work are held back on the Trash page, purging a missing video never
touches disk, and a folder the scanner couldn't read never starts a clock.

**Scope change (2026-12-07).** The ticket's original scope, scanner move detection plus a one-time
heal of past rename twins, shipped as HOLODEX-568 (F79, #498). A prod probe confirmed it healed:
same-size-and-duration twins fell from 247 to 84, and the 84 left fail F79's strict content rule.
What remained was the 3,532 missing videos that no move explains (3,200 of them in 69 wholly
missing folders), so this epic is now F95.

**Design package:** [spec F95](../specs/missing-videos-to-trash.md) · [media-ingest.md § missing videos](../architecture/media-ingest.md#missing-videos-stamped-by-the-scanner-trashed-by-the-purge-pass) · [design handoff](../design/missing-videos-handoff.md) + [mockup](../design/missing-videos-mockup.svg)

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**` — F95 `missing-videos-to-trash.md`; F24 out-of-scope line points at it
- [x] architecture `architecture` → `docs/architecture/**` — media-ingest.md "Missing videos stamped by the scanner, trashed by the purge pass" + the unreadable-subdirectory guard
- [x] design `design-handoff` → `docs/design/**` — Trash page rule panel, held-back list, Missing chip; owner approved the mockup as shown 2026-12-07
- [ ] backend → `{cmd,internal,providers}/**`
- [ ] frontend → `web/src/**`
- [/] testing `testing-strategy` — §48 written (risks, fixtures, repo/scanner/purge/API/frontend cases, QA, mutation checks); stays open until those tests exist and pass
- [ ] security `security-review` — new owner settings key and Send to Trash path; purge's disk rule changes

## Up next — ordered (position = priority)

1. [ ] [backend] Migration 0080 `missing_since` + upgrade-day stamp; `DeactivateExcept` stamp + unreadable-dir spare; clear on reactivate/Upsert/Repoint/fold (§48.3 R1–R4, §48.4) — `internal/repo`, `internal/scanner`
2. [ ] [backend] Purge pass trash step (owner-work predicate, ENOENT stat, detail counts) + `purgeItem` skips unlink for `active = 0` + restore re-stamps + settings key `missing_trash_after_days` (§48.3 R5–R7, §48.5, §48.6) — `internal/purge`, `internal/settings`
3. [ ] [frontend] Trash page A/B/C per handoff (§48.7) — `web/src/routes/owner/trash/+page.svelte`
4. [ ] [testing] Run §48.10 mutation checks and §48.8 QA items 1–5 on the stress fixture — `docs/testing-strategy.md`
5. [ ] [security] `/security-review` before marking ready
6. [ ] After deploy: re-run the counts probe (missing total, held back ≈ 11) and check 30 days later that the stuck 0-count tags (HOLODEX-657) clear

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-07 · re-scope + design phase
- skills: write-spec, architecture, design-handoff, handoff, implement
- Found that move detection and the twin heal had already shipped as HOLODEX-568. Prod probe (counts only): schema 79, 84 twins left, 3,532 missing videos (3,529 pre-fingerprint; 3,200 in 69 all-missing folders; 11 with owner work, 81 provider-only); last scans hid 0.
- Owner decisions: automatic after N days (not a review page); default 30, on; held back if it carries owner work, and provider data alone doesn't count; clock starts at upgrade for existing rows; setting and held-back list on the Trash page; mockup approved as shown.
- Wrote spec F95, the media-ingest.md section (missing_since stamp, purge-pass trash step, ENOENT-only, no reason column, unreadable-subdir guard), and the design handoff + SVG.
- Crossed into build: design signed off at c156e802; draft PR #625 open; Jira In Progress.
- Testing strategy §48 written: 7 repo, 4 scanner, 5 purge, 4 API, 4 frontend cases, a 6-item QA list, 10 mutation checks. Risk 1 (a present file's video trashed) is covered three ways: unreadable-dir spare, stamp cleared on every reactivation path, ENOENT-only stat.
- handoff: Testing strategy §48 is written and the testing gate stays [/] until its tests pass; build starts at Up next 1 (migration 0080 + scanner stamp/spare).
