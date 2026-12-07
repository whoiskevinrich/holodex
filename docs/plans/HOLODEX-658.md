---
# Flightplan worklog — one epic, one worklog, one definition of done.
key: HOLODEX-658
status: in-progress
profile: infra
depends-on: []
release_note: Deleting a tag no longer stalls for many seconds. It used to make the next page load re-score every video's metadata completeness while holding the write lock, and any edit made then waited for it.
---

# HOLODEX-658 · Tag delete waits behind a whole-library completeness re-score

Done means:
- a tag delete, or a deny-list add, flags only the videos whose resolve it can change, never the whole
  library, and no flag ever takes a missing or trashed video;
- the completeness drain holds `writeMu` per 500-id chunk, so a write waits for one chunk, never the
  whole drain.

Found from HOLODEX-657 (Relates). Production, 2026-12-07: 7,676 video rows (about 3,500 active) were all
flagged by a tag delete; the next owner page load drained them at about 140 active videos/s, holding
`writeMu` about 30 s, and a delete queued behind it. Missing indexes, FTS, `getTag` and the `/tags`
list were ruled out by query plans and timings.

## Gates — definition of done

- [x] architecture `architecture` → `docs/architecture/**` — field-resolution.md: chunked `writeMu` holds (whole-drain hold and recompute-outside-the-lock rejected), narrowed tag and deny-list triggers
- [x] backend → `{cmd,internal,providers}/**` — `repo.DrainCompleteness` per-chunk holds; migration 0081
- [x] testing `testing-strategy` — drain interleave + concurrent-drain tests, trigger marks test, enumeration fixture updated; measured on a 3,583-video stress fixture
- [~] security `security-review` — no auth, access or perimeter change: a lock scope and SQLite triggers only

## Up next — ordered (position = priority)

1. [ ] [—] CI green, mark the PR ready, merge — `gh pr`
2. [ ] [—] After the deploy: re-run the dirty-count loop on stargate after a tag delete; expect a handful, not 7,676 — owner
3. [ ] [—] Follow-up worth filing if it bites: a tag edit, an un-deny, deleting an ignored tag, or deleting a tag with children still flag every active video (about 30 s of drain on production, now in 500-video holds)
4. [ ] [—] Sweep HOLODEX-658 to Done on merge if CI doesn't — Jira

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-07 · session (investigate + build)
- skills: code-review (high --fix: alias-deny gap fixed, concurrent-drain test hardened)
- handoff: built both fixes with tests and docs; next session gets CI green and the PR marked ready, then the owner re-runs the dirty-count loop on production after the deploy.
