---
key: HOLODEX-645
status: in-progress          # DERIVED from the Gates below; only `done` and `released` are read from here.
profile: feature             # a new detection signal plus its reason in the Videos lane UI (2026-12-03)
depends-on: []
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
- [ ] backend → `{cmd,internal,providers}/**`
- [ ] frontend → `web/src/**`
- [ ] testing `testing-strategy` → `docs/testing-strategy.md`

## Up next — ordered (position = priority)

1. [ ] [—] Owner signs off the design handoff (calls 8–9 and the mockup), then `/implement`.
2. [ ] [backend] File-facts pair query beside `videoSharedMatchSQL`, unioned with it, carrying the reason; `VideoPairLive` and the RD6 filter apply to both signals.
3. [ ] [frontend] Row reason, intro copy, Matched to row and the disagreement line.
4. [ ] [—] Update `entity-identity.md`'s duplicate-videos section and testing-strategy §24.
5. [ ] [—] After ship, the owner works the 18 file-facts pairs; more than about 1 in 3 resolved as Keep both means 0.25% is too loose.
6. [ ] [—] At merge, move HOLODEX-645 to Done by hand if jira-sync doesn't, and clear `needs-spec` / `needs-design`.

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-03 · design
- skills: design-handoff (by hand, mockup via show_widget)
- handoff: Spec and design for the file-facts signal are written and pushed from a hand-checked probe of the live library (13 of 42 near pairs real, tolerance 0.25% with exact duration); the owner chose 2A for the panel, and the design sign-off before /implement is next.
