---
key: HOLODEX-644
status: in-progress          # DERIVED from the Gates below; only `done` and `released` are read from here.
profile: backend             # a product-rule change with no UI surface: pairs leave the queue (2026-12-03)
depends-on: []
release_note: The Videos duplicates queue no longer lists two files that already carry different parts or different editions, wherever those labels came from.
---

# HOLODEX-644 · Duplicate videos skips pairs already labeled apart

Done means the Videos lane of the owner Duplicates queue leaves out two files that share a provider
match but already say they differ: both have a part and the parts differ, or both have an edition
and the editions differ. That holds whether the label came from the file's own tag, its file name
or the owner's edit. The owner found a Part 1 / Part 2 pair still listed, and chose leaving such
pairs out (option A) over listing them with a chip and one-click Keep both, or recording keep-both
for them during the scan, on 2026-12-03. Nothing is recorded, so clearing a label brings the pair
back.

**Package:** [spec F76 RD6, P0-1](../specs/duplicate-videos.md) ·
[testing-strategy §24](../testing-strategy.md) · relates to HOLODEX-521

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**`. `duplicate-videos.md` RD6 widened from "labeling from the queue resolves the pair" to "two files that already say they differ are not a pair"; P0-1 gains five acceptance lines.
- [~] architecture — no technology fork (a filter in the API layer, over the resolver that already backs part pills).
- [x] backend → `{cmd,internal,providers}/**`. `videoPairs`/`videoPairListed` filter `ListVideoPairs`/`VideoPairLive` through `labeledApart` (part and edition resolved by `fileFactFor`, generalised from `partsFor`); the list, `duplicateCounts`, compare and both verbs go through it, and keep one and label answer 409 on a labeled-apart pair.
- [x] testing `testing-strategy` → `docs/testing-strategy.md` §24 (risk 6, §24.3, §24.7). `TestVideoDuplicates_LabeledApartNotListed` (7 cases) and `TestVideoDuplicates_LabeledApartGuardsVerbsAndReturns`. Mutation: `labeledApart` always false turns both red.

## Up next — ordered (position = priority)

1. [ ] [—] Owner checks the Part 1 / Part 2 pair from the report has left the queue once this ships.
2. [ ] [—] At merge, move HOLODEX-644 to Done by hand if jira-sync doesn't, and clear its `needs-spec` label.

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-03 · diagnose and build
- skills: code-review
- handoff: The Videos duplicates query only skipped kept-both pairs and never read part or edition; the API now filters out pairs whose two files carry different parts or editions from any source, with spec RD6 widened and the Go suite green. Only the owner's check against the real pair is left.
