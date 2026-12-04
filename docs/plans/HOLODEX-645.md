---
key: HOLODEX-645
status: in-progress          # DERIVED from the Gates below; only `done` and `released` are read from here.
profile: feature             # a new detection signal plus its reason in the Videos lane UI (2026-12-03)
depends-on: []
approved:
  design:
    on: 2026-12-03
    at: da2a1083
release_note: The Videos duplicates queue now also finds copies of the same encode with different titles or tags, and each pair says why it was listed.
---

# HOLODEX-645 · Duplicate videos by matching file facts

Done means the Videos lane of the owner Duplicates queue also lists two files whose file facts
match: the same duration to the second, the same resolution and video codec, and sizes within 0.25%.
That holds even when the two files are matched to different provider items. Each row says why it
was listed, and the compare panel shows each side's match in a "Matched to" row. The owner reported
a retitled copy (43.9 vs 44.0 MB) that the shared-provider-match signal can't find, chose matching
file facts over a stream fingerprint, and set the tolerance from a hand check of all 42 near pairs
on the live library (13 real, all exact-duration and within 0.25%) on 2026-12-03.

**Package:** [spec F76 RD1, RD10, RD11, P0-1, P0-3](../specs/duplicate-videos.md) ·
[design handoff calls 8–9](../design/duplicate-videos-handoff.md) · relates to HOLODEX-521

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**`. `duplicate-videos.md`: RD1 becomes two signals, new RD10 (the file-facts rule and 0.25%) and RD11 (listed despite disagreeing matches, pair reason), P0-1 gains eight acceptance lines, P0-3 two, the unmatched-copies non-goal narrows to re-encodes, P2-2 rescoped.
- [~] architecture — no technology fork (a second read-time query over `videos` columns already stored; `entity-identity.md` "Duplicate videos are computed on demand" gets its description updated at build).
- [x] design `design-handoff` → `docs/design/**`. Handoff calls 8 (reason per signal) and 9 (Matched to row, option 2A over a note), new intro copy, `duplicate-videos-file-facts-mockup.svg`.
- [x] backend → `{cmd,internal,providers}/**`. `videoSameFactsSQL` (pinned to `idx_videos_duration`) merged with the shared-match pairs in `listVideoPairs`, each `VideoPair` carrying `SharedMatch`/`SameFacts`; `VideoMatches`; the API row's `shared_match`/`same_facts`, compare's per-side `matches` and `matches_differ`.
- [x] frontend → `web/src/**`. `pairReason` in the row, the Videos intro, the Matched to fact row and the disagreement line; live-checked on a seeded stress copy at desktop and 375 px.
- [x] testing `testing-strategy` → `docs/testing-strategy.md` §24 (risk 7, §24.2/.3/.5/.6/.7/.8). `video_pairs_facts_test.go`, `duplicates_video_facts_test.go`, Vitest; four mutations each turned a test red.

## Up next — ordered (position = priority)

1. [ ] [—] After ship, the owner works the 18 file-facts pairs; more than about 1 in 3 resolved as Keep both means 0.25% is too loose.
2. [ ] [—] At merge, move HOLODEX-645 to Done by hand if jira-sync doesn't, and clear `needs-spec` / `needs-design`.

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-03 · carry rule
- skills: code-review, handoff
- handoff: The owner chose not to carry a provider-pinned edit when that provider matched the two copies to different items; `carryDecisionOK` now requires the same current item, spec P0-5 gains two criteria, and every gate is green, the owner confirmed the build matches the approved mockup, and PR #608 is ready for review.

### 2026-12-03 · build
- skills: code-review
- handoff: Backend, frontend and tests for the file-facts signal are in and green; code review pinned the self-join to the duration index and kept the mismatch line off shared-match pairs, and one owner question remains (carrying provider decisions across disagreeing matches) before PR #608 goes ready.

### 2026-12-03 · design
- skills: design-handoff (by hand, mockup via show_widget), implement, code-review
- handoff: Crossed into build — design signed off at da2a1083; draft PR open. Start at the backend file-facts pair query.
