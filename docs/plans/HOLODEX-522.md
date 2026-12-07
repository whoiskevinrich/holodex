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
    at: 032ceaa0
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
- [x] architecture `architecture` → `docs/architecture/**` — media-ingest.md "Missing videos stamped by the scanner, trashed by the purge pass" + the unreadable-subdirectory guard; updated to the built triggers and owner-work families
- [x] design `design-handoff` → `docs/design/**` — Trash page rule panel, held-back list, Missing chip; owner approved the mockup 2026-12-07, and re-confirmed the counts wording for held-back rows (option B) the same day
- [x] backend → `{cmd,internal,providers}/**` — migration 0080 + triggers, scanner unreadable-dir spare, purge trash step and disk rule, `GET /admin/trash/missing`, settings key
- [x] frontend → `web/src/**` — Trash page A/B/C built and QA'd live; owner compared the build with the approved mockup and said it matches (2026-12-07)
- [x] testing `testing-strategy` — §48 cases green (Go suite, Vitest 1201 + page test 5); 10/10 mutation checks caught; live QA on the stress fixture: outlook, held back, trash tick, restore re-stamps, Send to Trash, purge run detail
- [x] security `security-review` — no finding at confidence ≥ 8: new route and key sit in the requireOwner group, SQL is bound, no new path reaches visitors, purge now touches disk less

## Up next — ordered (position = priority)

1. [ ] After deploy: re-run the counts probe (missing total, every missing row stamped, held back ≈ 11) and check 30 days later that the stuck 0-count tags (HOLODEX-657) clear

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-07 · re-scope + design phase
- skills: write-spec, architecture, design-handoff, handoff, implement, code-review, security-review
- Found that move detection and the twin heal had already shipped as HOLODEX-568. Prod probe (counts only): schema 79, 84 twins left, 3,532 missing videos (3,529 pre-fingerprint; 3,200 in 69 all-missing folders; 11 with owner work, 81 provider-only); last scans hid 0.
- Owner decisions: automatic after N days (not a review page); default 30, on; held back if it carries owner work, and provider data alone doesn't count; clock starts at upgrade for existing rows; setting and held-back list on the Trash page; mockup approved as shown.
- Wrote spec F95, the media-ingest.md section (missing_since stamp, purge-pass trash step, ENOENT-only, no reason column, unreadable-subdir guard), and the design handoff + SVG.
- Crossed into build: design signed off at c156e802; draft PR #625 open; Jira In Progress.
- Testing strategy §48 written: 7 repo, 4 scanner, 5 purge, 4 API, 4 frontend cases, a 6-item QA list, 10 mutation checks.
- Built F95 (032ceaa0): migration 0080 with stamp/clear triggers on `active` (replacing per-call-site writes), scanner spares unreadable/unresolvable subfolders by canonical prefix, purge trash step with ENOENT-only stat and held-back count, purge skips unlink for active = 0, restore re-stamps, `missing_trash_after_days` key, `GET /admin/trash/missing`, Trash page rule panel / Held back / Missing chip. Owner chose counts wording (B) for held-back rows over field names; handoff and SVG updated, sign-off re-pinned at 032ceaa0.
- code-review high --fix: fixed canonical spare on resolve failure, DeactivateExcept leaves soft-deleted rows (so active = 0 on a trashed row means trashed-while-missing), held-original guard on missing purge, grace_days rounds up; skipped UTC-day outlook grouping and per-file stat failures (pre-existing). security-review: nothing at confidence ≥ 8.
- Owner compared the built Trash page with the mockup: matches. Every gate settled; PR #625 marked ready.
- CI's frontend type-check caught a null purge_at in the Trash meta-line join (added after the last local check); widened the type, svelte-check clean, page test green.
- handoff: PR #625 is ready for review with every gate settled; after it merges and deploys, run the post-deploy counts probe (Up next 1).
