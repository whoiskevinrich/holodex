# Holodex Testing Strategy

**Status**: Draft (plan); Phase-1 implementation status below  
**Date**: 2026-06-05 (plan) · updated 2026-06-14 (Quick Wins batch: ADR-031/032) · 2026-06-29 (Owner tooling hub F35) · 2026-07-12 (F47 enrichment review workflow, ADR-066) · 2026-07-14 (F48 on-demand metadata extraction, ADR-067) · 2026-07-28 (F49 claimed provider keys, ADR-074) · 2026-07-29 (F50 tag governance & video enrichment, ADR-075) · 2026-07-31 (tag writeback exclusion, ADR-077, HOLODEX-239; tag categories, ADR-078, HOLODEX-240) · 2026-08-01 (tag & category create affordance, HOLODEX-243) · 2026-08-04 (unified nav search live filter, HOLODEX-249, pre-implementation) · 2026-08-05 (F52 owner-mode video editing: commentary field, poster upload, studio placement, file-metadata gating; F40 implementation begins) · 2026-08-05 (F53 two-tier video poster resolution, HOLODEX-253, pre-implementation) · 2026-08-05 (F54 configurable provider search patterns, ADR-080, HOLODEX-254, pre-implementation) · 2026-08-05 (F55 Poster View for the People list page, HOLODEX-255, [design handoff](design/people-poster-view-handoff.md), pre-implementation) · 2026-08-07 (tag detail hierarchy & categories, HOLODEX-259, epic HOLODEX-240) · 2026-08-09 (Entity Completeness Score, F55/HOLODEX-260, ADR-081/082, [design handoff](design/entity-completeness-handoff.md)) · 2026-08-10 (Two-tier field editing model, F56/HOLODEX-268, epic HOLODEX-267, [design handoff](design/two-tier-field-editing-handoff.md), pre-implementation) · 2026-08-11 (Video composite-key collision check, F56.3/HOLODEX-270, [spec](specs/video-composite-key-collision.md), [design handoff](design/video-collision-verdict-handoff.md)) · 2026-08-11 (Studio relationship-edit popover, F56.4/HOLODEX-271, [spec](specs/studio-relationship-popover.md), [design handoff](design/studio-picker-handoff.md)) · 2026-08-13 (Writeback hides the target file tag, HOLODEX-216, parent epic HOLODEX-167, [design handoff](design/writeback-target-visibility-handoff.md)) · 2026-08-16 (Core file-metadata fields manually editable + writable, HOLODEX-115, epic HOLODEX-167: `overview`'s `long_text` branch now renders `SourceBadge` like every other replace field; the bespoke `commentary` field (F52) is retired — a system owner maps whatever they want the file's Comment tag to mean via `metadata-mappings.yaml`, not a hardcoded facet) · 2026-09-02 (alias collapse, ADR-088/HOLODEX-306 — provider `also_known_as` values become real `entity_aliases` rows; plan written ahead of implementation) · 2026-09-04 (F59 film provider enrichment, ADR-089) · 2026-09-06 (Fire-and-forget writeback, ADR-091/HOLODEX-323, [spec](specs/fire-and-forget-writeback.md), pre-implementation — supersedes **ADR-073 D4 only**; the D1/D2/D3 rows below stand) · 2026-09-09 (geometry assertion harness, HOLODEX-349/epic HOLODEX-342 — see §12; first automated frontend coverage of rendered layout, and the regression mechanism for the stress fixture) · 2026-09-10 (Manage split button, HOLODEX-362, [design handoff](design/manage-split-button-handoff.md) — destructive-action hierarchy on the media detail page; verified by the §5 computed-token method, **not** the §12 geometry harness, per §12.2's colour/focus exclusion) · 2026-09-10 (Media detail stage layout, HOLODEX-363, [design handoff](design/media-detail-stage-layout-handoff.md) — File joins the enrichment group, More-with shelves break `max-w-stage`, visitors regain read-only field values, overview moves to the rail; the geometry harness gains an `lg` (1024) width cell, a `visitor-view` preparation and two assertions, one of which caught a real clip on the first live check — see §12.4) · 2026-09-11 (Structured resolve hints, ADR-095/HOLODEX-367, [spec FR6–FR9](specs/configurable-provider-search-patterns.md), [contract §4.10](specs/metadata-provider-contract.md), [design handoff](design/structured-resolve-hints-searched-caption-handoff.md), pre-implementation — extends the F54 rows below; the F54 §5 row's "optional P1 caption" clause is superseded by the `searched[]` caption row) · 2026-09-13 (F61 `candidates[].detail`, HOLODEX-380, [spec](specs/candidates-detail.md), [contract §2.3/§5](specs/metadata-provider-contract.md), [design handoff](design/candidates-detail-handoff.md), [QA checklist](design/candidates-detail-qa-checklist.md) — written **after** implementation, reconciling the checklist with what could actually be automated: the §4 and §5 rows below, one new §12 assertion that was mutation-tested on the way in, and the harness-less component items recorded as live `[agent]` measurements) · 2026-09-18 (Writeback dialog as cockpit, HOLODEX-400, [design handoff](design/writeback-cockpit-handoff.md) — pure row-class/decision helpers under Vitest, chooser + focus behaviour live-verified; see the §5 row) · 2026-09-19 (Poster row as an image-tile chooser + ledger-witnessed image sync, HOLODEX-403, [ADR-101](architecture/archive/ADR-101-ledger-witnessed-image-sync.md), [design handoff](design/writeback-poster-chooser-handoff.md) — resolver/repo witness under Go test, cockpit helpers under Vitest, tiles live-verified end to end; see the §5 row) · 2026-09-19 (Provider traffic contract + entity refresh sweep, F66, [ADR-103](architecture/archive/ADR-103-provider-traffic-contract-and-enrich-sweep.md), [design handoff](design/entity-refresh-sweep-handoff.md) — pacer/pause/breaker/sweep under Go test on a fake clock, `sweepLine` under Vitest, the UI live-verified on three skins against a real TMDB sweep; see the §4 and §5 rows)  
**Date**: 2026-06-05 (plan) · updated 2026-06-14 (Quick Wins batch: ADR-031/032) · 2026-06-29 (Owner tooling hub F35) · 2026-07-12 (F47 enrichment review workflow, ADR-066) · 2026-07-14 (F48 on-demand metadata extraction, ADR-067) · 2026-07-28 (F49 claimed provider keys, ADR-074) · 2026-07-29 (F50 tag governance & video enrichment, ADR-075) · 2026-07-31 (tag writeback exclusion, ADR-077, HOLODEX-239; tag categories, ADR-078, HOLODEX-240) · 2026-08-01 (tag & category create affordance, HOLODEX-243) · 2026-08-04 (unified nav search live filter, HOLODEX-249, pre-implementation) · 2026-08-05 (F52 owner-mode video editing: commentary field, poster upload, studio placement, file-metadata gating; F40 implementation begins) · 2026-08-05 (F53 two-tier video poster resolution, HOLODEX-253, pre-implementation) · 2026-08-05 (F54 configurable provider search patterns, ADR-080, HOLODEX-254, pre-implementation) · 2026-08-05 (F55 Poster View for the People list page, HOLODEX-255, [design handoff](design/people-poster-view-handoff.md), pre-implementation) · 2026-08-07 (tag detail hierarchy & categories, HOLODEX-259, epic HOLODEX-240) · 2026-08-09 (Entity Completeness Score, F55/HOLODEX-260, ADR-081/082, [design handoff](design/entity-completeness-handoff.md)) · 2026-08-10 (Two-tier field editing model, F56/HOLODEX-268, epic HOLODEX-267, [design handoff](design/two-tier-field-editing-handoff.md), pre-implementation) · 2026-08-11 (Video composite-key collision check, F56.3/HOLODEX-270, [spec](specs/video-composite-key-collision.md), [design handoff](design/video-collision-verdict-handoff.md)) · 2026-08-11 (Studio relationship-edit popover, F56.4/HOLODEX-271, [spec](specs/studio-relationship-popover.md), [design handoff](design/studio-picker-handoff.md)) · 2026-08-13 (Writeback hides the target file tag, HOLODEX-216, parent epic HOLODEX-167, [design handoff](design/writeback-target-visibility-handoff.md)) · 2026-08-16 (Core file-metadata fields manually editable + writable, HOLODEX-115, epic HOLODEX-167: `overview`'s `long_text` branch now renders `SourceBadge` like every other replace field; the bespoke `commentary` field (F52) is retired — a system owner maps whatever they want the file's Comment tag to mean via `metadata-mappings.yaml`, not a hardcoded facet) · 2026-09-02 (alias collapse, ADR-088/HOLODEX-306 — provider `also_known_as` values become real `entity_aliases` rows; plan written ahead of implementation) · 2026-09-04 (F59 film provider enrichment, ADR-089) · 2026-09-06 (Fire-and-forget writeback, ADR-091/HOLODEX-323, [spec](specs/fire-and-forget-writeback.md), pre-implementation — supersedes **ADR-073 D4 only**; the D1/D2/D3 rows below stand) · 2026-09-09 (geometry assertion harness, HOLODEX-349/epic HOLODEX-342 — see §12; first automated frontend coverage of rendered layout, and the regression mechanism for the stress fixture) · 2026-09-10 (Manage split button, HOLODEX-362, [design handoff](design/manage-split-button-handoff.md) — destructive-action hierarchy on the media detail page; verified by the §5 computed-token method, **not** the §12 geometry harness, per §12.2's colour/focus exclusion) · 2026-09-10 (Media detail stage layout, HOLODEX-363, [design handoff](design/media-detail-stage-layout-handoff.md) — File joins the enrichment group, More-with shelves break `max-w-stage`, visitors regain read-only field values, overview moves to the rail; the geometry harness gains an `lg` (1024) width cell, a `visitor-view` preparation and two assertions, one of which caught a real clip on the first live check — see §12.4) · 2026-09-11 (Structured resolve hints, ADR-095/HOLODEX-367, [spec FR6–FR9](specs/configurable-provider-search-patterns.md), [contract §4.10](specs/metadata-provider-contract.md), [design handoff](design/structured-resolve-hints-searched-caption-handoff.md), pre-implementation — extends the F54 rows below; the F54 §5 row's "optional P1 caption" clause is superseded by the `searched[]` caption row) · 2026-09-13 (F61 `candidates[].detail`, HOLODEX-380, [spec](specs/candidates-detail.md), [contract §2.3/§5](specs/metadata-provider-contract.md), [design handoff](design/candidates-detail-handoff.md), [QA checklist](design/candidates-detail-qa-checklist.md) — written **after** implementation, reconciling the checklist with what could actually be automated: the §4 and §5 rows below, one new §12 assertion that was mutation-tested on the way in, and the harness-less component items recorded as live `[agent]` measurements) · 2026-09-17 (F64 `candidates[].image_url`, HOLODEX-406, [spec](specs/candidates-image.md), [contract §2.3/§5/§6](specs/metadata-provider-contract.md), [design handoff](design/candidates-image-handoff.md), [QA checklist](design/candidates-image-qa-checklist.md) — the candidate thumbnail rides ADR-056's `assetHostAllowed` gate as one more caller, so the riskiest-assumption test is a 16-row sanitizer table plus a mutation-tested service round-trip; the picker slot re-based the F61 row assertion to an equality and, because the 60px slot now masks the `py-1` mutation, split the text-block height out into its own assertion; a third asserts every slot is 40 wide, which is the x-offset parity the harness can express without a cross-element metric)   · 2026-09-18 (F65 completeness score v2, HOLODEX-412, ADR-099, [design handoff](design/completeness-ring-badge-handoff.md) — required-band score + separate extras, trigger-invalidated materialized store, ring badge) · 2026-09-20 (F65.8 ring button, HOLODEX-435, [spec F65.8/RD9](specs/entity-completeness-score.md), [design handoff § F65.8](design/completeness-ring-badge-handoff.md) — the ring fires the single-entity sweep step and re-reads its own bands; one new owner-gated read under HTTP test, the button's pure helpers under Vitest, the four hoisted mounts live-verified by hit-testing since `web/` has no component harness; see the §4 row) · 2026-09-20 (F68 person hover card, HOLODEX-431, [spec](specs/person-hover-card.md) R1–R8, [design handoff](design/person-hover-card-handoff.md) — one new public read under HTTP test, the placement maths under Vitest pinned to the OQ1 probe, the chip's open/close/focus/single-open/clamp contract live-verified across four surfaces; see the §4 row) · 2026-09-27 (completeness boot fingerprint + background drain, HOLODEX-469, [ADR-112](architecture/archive/ADR-112-completeness-boot-fingerprint.md) — supersedes ADR-099 D4's boot hook only; see the §4 row below the trigger-set row)
**Scope**: Phases 1–3. Grounded in the ADRs (`docs/architecture/`) and phase specs (`docs/specs/`).

---

## 0. Implementation status — Phase 1 (2026-06-10)

The plan below is the target. What actually exists today:

**Automated tests (Go, `go test ./...`, real SQLite + temp-FS, no external binaries needed):**
- `internal/config` — precedence + **CLI overrides** (CLI > env > yaml > default), DB-path derivation.
- `internal/metadata` — resolution classifier boundaries; **pure exiftool/ffprobe mappers** (title/people/tags/date/raw-capture, dimension/duration) via inline fixture JSON.
- `internal/repo` — upsert idempotency, filtered list + person filter, FTS prefix search, deactivate-missing, and **concurrent-writer safety** (no `SQLITE_BUSY`).
- `internal/scanner` — walk + media filter, add/skip/remove reconciliation, change detection, and the **fs-watcher** indexing a newly created file.
- `internal/api` — list/detail/search/people/tags handlers, 404s, and **Range (206)** streaming via `httptest`.
- `internal/repo`/`internal/api` — **Tag Categories** (HOLODEX-240, ADR-078): CRUD, cross-table name collision with tags (both directions, create + rename), bulk assign/unassign idempotency, delete's cascade to `category_tags` (tags survive), the browse-facet expansion, `ListCategories`' `tag_count`/`tag_ids` fields, and `ResolveOrCreateTag`/`POST /tags` (owner-gated, no video attach, sharing the deny-list/length-cap/category-collision checks every other tag-creation path enforces).

**Verified by driven browser QA (not yet automated):** the SvelteKit UI end-to-end (scan → browse → filter → detail → Range playback), the facet autocomplete + pagination, and **all three theme skins** (per `.claude/CLAUDE.md`). The frontend builds on **Tailwind v4** (CSS-first config, ADR-025); because the theme is a runtime `[data-theme]` swap, skin QA also covers computed-token verification (`--accent`/`--radius`/`--font-*` resolve per skin) — the migration was checked this way, not just by eye.

**Deferred from the plan (known gaps, not silent):**
- The full **golden-fixture corpus** (`testdata/gen.sh` + `*.golden.json`) and `//go:build integration` tests that exercise *real* `exiftool`/`ffprobe`/`mkvpropedit` — the mapping logic is currently unit-tested against captured JSON instead. MKV target-level selection (HOLODEX-536) is covered: unit tests build EBML in memory (`matroska_test.go`: levels, UID binding, Cluster skipping, unknown-size and truncated files, every selection rule), and `matroska_integration_test.go` runs real exiftool on a synthesized file, asserting both that exiftool alone picks the wrong title and that `Extract` picks the right one.
- **Cache** tests — the in-process backend is deferred (ADR-022), so only Noop passthrough applies.
- Frontend **Vitest** component tests — the harness exists (HOLODEX-223, browser mode, see §5 and [stack.md](architecture/stack.md#frontend-component-tests-in-vitest-browser-mode)); coverage grows per change, not retroactively. The **Playwright E2E** suite is still manual.
- **Perf** (50k dataset, p95 budget) and **a11y/axe** automation — WCAG AA contrast was verified by computation across all three skins (F8.3), not yet wired into CI.

---

## 1. Principles

1. **Metadata correctness is the product.** Holodex's promise is "the file's tags are the source of truth" (goal + ADR-004). A silently wrong title or mis-bucketed resolution is the worst class of bug — it corrupts the user's trust invisibly. Extraction, precedence, and classification get the deepest, most adversarial testing.
2. **Test behavior against acceptance criteria, not implementation.** Every spec requirement (`F*`) has a Given/When/Then; tests map to those.
3. **Fast feedback by default, fidelity on demand.** Pure logic runs in milliseconds with no binaries; tests needing `exiftool`/`ffprobe`/SQLite/Docker are separated so the inner loop stays fast.
4. **Real dependencies over mocks where they're cheap and deterministic.** Use real SQLite (it's embedded) and real media fixtures (they're tiny). Mock only slow/non-deterministic externals (Phase 3 IMDB/TMDB HTTP).
5. **Don't chase a single coverage number.** Set per-layer expectations; weight effort by risk and blast radius.

---

## 2. The Pyramid for Holodex

```
            ┌─────────────────────┐
            │   E2E (Playwright)   │   ~10 flows: compose up → browse → search → play
            ├─────────────────────┤
            │  Integration         │   real SQLite + real media fixtures + real binaries
            │  (Go + testcontainer)│   scanner, extraction, API, MCP, migrations, cache
            ├─────────────────────┤
            │   Unit / component   │   pure logic (Go) + Svelte components (Vitest)
            └─────────────────────┘
```

- **Unit (many, ms):** merge/precedence logic, resolution classifier, filter→SQL builder, cache keys, mapping resolver, config precedence, Svelte components.
- **Integration (some, sub-second each):** anything touching SQLite, the filesystem, or `exiftool`/`ffprobe`. The bulk of *confidence* lives here for a data app.
- **E2E (few, seconds):** the real container serving the real UI, driven by a browser.

---

## 3. Test Fixtures — the critical enabler

Because extraction spans MP4/MKV and encoder variance (ADR-004) and MKV target-level precedence (ADR-010), a **deterministic fixture corpus is the foundation of the whole suite.** Fixtures are tiny synthetic media generated by a script (committed as a generator + small outputs), each paired with a **golden JSON** of expected extraction output.

### 3.1 Generation (CI-reproducible)
A `testdata/gen.sh` produces 1-second synthetic clips and writes tags via *different* tools to simulate the real fragmentation Holodex must absorb:

```bash
# MP4 with iTunes atoms via ffmpeg
ffmpeg -f lavfi -i testsrc=duration=1:size=1920x1080:rate=1 \
  -metadata title="Blade Runner" -metadata artist="Harrison Ford" \
  -metadata genre="Sci-Fi" -metadata date="2019-10-04" \
  testdata/mp4/fhd_full.mp4

# MP4 with atoms written by exiftool (different key surface)
exiftool -Title="Studio Test" -Publisher="Acme Pictures" testdata/mp4/publisher.mp4

# Cinematic 4K scope (height < 2160 — must classify 4K+, ADR-012)
ffmpeg -f lavfi -i testsrc=duration=1:size=3840x1606:rate=1 testdata/mp4/scope4k.mp4

# Near-miss FHD (1888 wide — must classify FHD via 10% tolerance, ADR-012)
ffmpeg -f lavfi -i testsrc=duration=1:size=1888x1062:rate=1 testdata/mp4/nearmiss_fhd.mp4

# MKV with tags at MULTIPLE target levels via mkvpropedit (ADR-010)
ffmpeg -f lavfi -i testsrc=duration=1:size=1280x720:rate=1 testdata/mkv/multilevel.mkv
mkvpropedit testdata/mkv/multilevel.mkv --tags global:testdata/mkv/multilevel_tags.xml
# tags.xml carries TITLE at level 50 (episode), a different TITLE at level 70 (collection),
# ACTOR at level 50, and a TITLE on a track (level 30) that must be IGNORED.

# Unicode / diacritics (search folding, ADR-017)
ffmpeg ... -metadata title="Amélie" testdata/mp4/unicode.mp4
```

### 3.2 Required fixture matrix
| Fixture | Exercises |
|---------|-----------|
| Full MP4 (all 6 core fields) | Happy-path extraction (F2.1–F2.6) |
| MP4 with `Publisher` only | Mapping source key (ADR-013), extended capture (F2.9) |
| MP4 no metadata | Filename/mtime fallback (F2.7) |
| MKV multi-target-level | Level-50 precedence; ignore track/collection (ADR-010) |
| MKV with cover art / MP4 without | Tier-1 embedded art vs. generate (ADR-009) |
| 4K scope (3840×1606) | Width-based classification (ADR-012) |
| Near-miss FHD (1888w) / HD (1152w) | 10% tolerance boundaries (ADR-012) |
| Unicode title "Amélie" | FTS diacritic folding (ADR-017) |
| Corrupt / truncated file | Skipped + logged, scan continues (NFR) |
| Zero-byte / zero-duration | No divide-by-zero; graceful skip |
| Filename with spaces/quotes/unicode | Path handling, no shell injection into subprocess |

### 3.3 Golden-file pattern
Each fixture has `*.golden.json`. Extraction tests compare output to golden; a `-update` flag regenerates goldens on intentional changes:
```go
if *update { os.WriteFile(goldenPath, got, 0644) }
want, _ := os.ReadFile(goldenPath)
assert.JSONEq(t, string(want), string(got))
```

---

## 4. Backend Strategy by Component

| Area | Type | Critical things to cover | Target |
|------|------|--------------------------|--------|
| **Metadata merge/precedence** (ADR-004) | Unit | exiftool value wins over ffprobe; ffprobe fills gaps; per-field fallback order | ~95% |
| **MKV target precedence** (ADR-010) | Unit + Integration | Level-50/untargeted authoritative; track(30) ignored; people/genre NOT inherited from 60/70; title MAY fall back | ~95% |
| **Resolution classifier** (ADR-012) | Unit (table-driven) | Every boundary: 1151/1152, 1727/1728, 3455/3456; scope content; portrait video | 100% |
| **Admin rescan — no media path** ([HOLODEX-563](https://whoiskevinrich.atlassian.net/browse/HOLODEX-563)) | Unit | `TriggerRescan` with an empty media path returns `ErrNoMediaPath`, while a held `scanMu` is still `false, nil`; `POST /admin/rescan` maps the error to **503** carrying the reason, never `202 started:false` | behavior |
| **Scanner — incremental** (ADR-018) | Integration | New→insert; unchanged→skip (zero extraction calls); size/mtime change→re-extract; missing→active=false; mid-copy (young mtime) skipped | behavior |
| **Scanner — reactivation & empty-walk guard** (ADR-018, [issue #26](https://github.com/whoiskevinrich/holodex/issues/26)) | Integration | A deactivated row whose file reappears **unchanged** is reactivated via the fast-path with **no re-extract** (counts as `updated`, not `skipped`); a walk that sees **zero media files** skips `DeactivateExcept` entirely so a transiently empty/unreadable media root never mass-hides the library; `StatByPath` surfaces `active`; repo `Reactivate(id)` flips one row | behavior |
| **Scanner — failed-run recording** ([HOLODEX-560](https://whoiskevinrich.atlassian.net/browse/HOLODEX-560)) | Unit | A per-file failure records the pass as `error`, while the good files are still indexed; `error_message` names the file **relative to the media root**, with the absolute path also scrubbed from the reason; named files are capped at `maxReportedFailures` with "+N more"; a missing media root (follow and no-follow) returns an error row with the OS reason and **no configured path**; an empty walk with active videos counts as `error`, but an empty library is `success` | behavior |
| **Scanner — symlinks** (ADR-011) | Integration | Follow + canonical dedup (one card for 2 symlinks); loop doesn't hang; target outside MEDIA_PATH indexed; FOLLOW_SYMLINKS=false skips | behavior |
| **Repository / SQLite** | Integration | Real DB w/ migrations; junction integrity; WAL concurrent read during write; pagination envelope | ~85% |
| **Search / FTS5** (ADR-017) | Integration | Title FTS; diacritic fold ("amelie"→"Amélie"); global mixed-entity grouping incl. films gated on `films_enabled` (HOLODEX-283); bm25 ordering sanity. **Bounded pickers (HOLODEX-586):** the exact name survives a small per-group `limit` ahead of longer prefix matches, and entity hits carry their active-video count (`TestSearchExactNameFirstWithCounts`); `ListCategories` with a `CategoryFilter.Query` keeps names containing the text, ranked exact > prefix > word start > other substring, capped at `CategoryQueryCap` with member tags still attached, and a blank query lists everything (`TestListCategoriesQuery`, plus public `GET /categories?q=` in `TestCategoryEndpoints`); the SPA's `ServerSearch` debounce and stale-answer guard under Vitest. The four picker surfaces (merge picker, add-tag input, tag parent field, category picker) are live-verified on the stress fixture: one bounded request per settled query, no whole-table read | ~85% |
| **Filter→SQL builder** (ADR-006) | Unit | Each param; combinations; tag order-independence (`tags=1,2`==`2,1`); injection-safe params | ~90% |
| **Cache** (ADR-008) | Unit + Integration | Hit/miss; key normalization; **invalidation on reindex** (no stale list/detail); prefix invalidation; NoopCache passthrough | ~90% |
| **Metadata mapping** (ADR-013) | Unit + Integration | Many-to-one normalize; source precedence order; `multi:true` split; facet distinct values; reload endpoint | ~90% |
| **Config precedence** (ADR-014) | Unit | CLI > env > yaml > default; DATA_PATH-derived paths | ~90% |
| **Migrations** (ADR-016) | Integration | Up from empty; up/down round-trip; **data preserved** across a representative migration; abort on failure | behavior |
| **API handlers** (ADR-006) | Integration | Each endpoint happy+error; 404 unknown id; pagination; OpenAPI contract conformance | ~85% |
| **Range serving** (ADR-015) | Integration | Full 200; `Range:` → 206 + correct `Content-Range`; open-ended/suffix ranges; bad range → 416; serve-by-ID only (no path input) | ~90% |
| **Thumbnail pipeline** (ADR-009) | Unit + Integration | Queue dedup + high-priority-first ordering; state machine (NULL→embedded/generated/failed, failed retried by sweep only); scanner hook (art→ExtractEmbedded, else Enqueue); serve 404→200 contract; regenerate 202 + reset + enqueue; Tier-3 enqueues only NULL-state visible items; disabled → no-op; `nice` skipped on Windows; **real-ffmpeg frame gen** (`-tags integration` — catches argv/muxer breakage the stubbed seam can't); **two-tier poster resolution** (F53, HOLODEX-253, planned): `extractCoverArt`/`generateFrame` each produce `{id}.jpg` (ThumbnailWidth) and `{id}-poster.jpg` (PosterWidth) from a single extraction/seek — Tier 2 must not double-seek; `GET .../poster` falls back to thumbnail-tier bytes when the poster tier doesn't exist yet (lazy-backfill safety net, RD6) | ~90% |
| **Hover montages** (F83, [§35](#35-moving-thumbnails--the-hover-montage-f83-holodex-578)) | Unit + Integration + Vitest | Mode gating (off/manual/automatic) and the default of manual with 1 worker; montages wait behind stills; owner-only request route; serve 404→200 with Range; `montage_url` only when the file exists; the still pipeline never reaching montage code; **real-ffmpeg single-pass concat** (`-tags integration`) | ~90% |
| **MCP tools** (ADR-005) | Integration | 4 tools return schema-valid output; **parity with REST** (same filter → same ids); unknown id error; mapped-field params (Phase 2) | ~90% |
| **Observability** (ADR-019) | Unit | /healthz always 200; /readyz 503→200 after bootstrap; scan summary log shape; graceful-shutdown drains | smoke |
| **Activity read-model** (ADR-028, F21.1–F21.3) | Unit + Integration | `GET /admin/activity` shape; scanner `Status()` reflects idle/running + correct `trigger` + last-run counts (no hot-path lock); `job_runs` insert per pass + **30-day prune** + history survives restart; library counts via cache seam; **no-secrets invariant** (no absolute paths/env/tokens — incl. history `error_message`; a scan's media-root-relative failing files are the one allowed path form) | ~90% |
| **Job-run attribution** (ADR-071, HOLODEX-207) | Unit + Integration | Migration 0028 **up and down** against a table that already holds rows (pre-migration rows default to unattributed; down drops the index and all three columns but **no data**); `entity_type`/`entity_id` recorded at each attributing path (writeback → its video, refresh → `report.VideoID`, enrich → its entity pair); library-wide kinds stay **zero-valued**, not sentinel; `batch_id` round-trips a **non-numeric** `merge-person-N-M` id — the shape the retired `/· batch (\d+)/` regex could not match, which left Revert unavailable for merge propagation; **no foreign key** (a run outlives the entity it names, so `entity_id` may dangle) | ~90% |
| **Job-history digest** (ADR-071 D3, HOLODEX-210) | Unit + Integration | `GROUP BY kind` roll-up (run count, error count, most-recent `last_run`); **`last_status` is the newest run's status** (SQLite bare-column-with-MAX), asserted against a kind whose older run succeeded but newest failed; **shape is invariant to run count** — seeding 500 more clean runs leaves `kinds` and `failures` lengths unchanged; a **clean window** returns an empty (non-nil) `failures`; failure list **capped** at `digestFailureCap` while each kind still reports its true error count; digest included in the **no-secrets** invariant (its `failures` carry full rows incl. `error_message`) | ~90% |
| **Owner gating seam** (ADR-030, F21.7) | Unit + Integration | Open (no token) vs gated (token set) on every owner route; **constant-time** token compare; **fail-loud** on non-loopback bind + no token; **CSRF** rejection of cross-site admin POST; frontend capability-flag toggle hides controls | ~95% |
| **Owner session cookie** (ADR-046) | Unit + Integration | `POST /session` exchange sets cookie on valid token / **401 + no cookie** on wrong; cookie value is **signed, not the raw token**; cookie carries `HttpOnly` + `SameSite=Strict`; gated route + `/capabilities owner` authorized **by cookie** *and* (no regression) **by header**; **tampered/expired cookie → 401 + expiring `Set-Cookie`**; `DELETE /session` sign-out (idempotent); **"trust this device" longer `Max-Age`** (server-set, not client-forgeable); sliding renewal same-class never resurrecting expired; gate-open exchange is a no-op (no cookie); `Secure` set except plain-HTTP loopback | ~90% |
| **Related-media endpoint** (ADR-031, QW2/QW3) | Unit + Integration | Person key = highest **global** video count (tie-break lowest id); tag key = **most distinctive** by `c·(1−c/N)` (a **near-universal tag is demoted** below a mid-frequency one; tie-break higher `c`, then lowest id); items **exclude current item**, **active-only**, **≤5**; `items:[]` valid when no siblings; `person`/`tag` null when the item has none; **404** unknown/inactive id; attached people/tags present (**no N+1**). Selection is **deterministic** (pin the chosen key); only the item *draw* is `RANDOM()` — assert **set membership / exclusion / count**, never order. **Stability** (client fetch-once-per-view) is a page-level test (§5), not the endpoint's | ~90% |
| **Provider client + contract** (ADR-033, F22.1) | Unit + Integration | `ProviderClient` against the **in-process fake**: `/describe` capability parse + `protocol_version` mismatch rejected; `/resolve` candidate ranking; `/enrich` field+asset shape; timeout/5xx/garbage → single fetch fails, server survives; **mocked, never live** | ~90% |
| **Provider registry / config** (ADR-033, F22.2) | Unit | Load `metadata-sources.yaml` (missing file → empty, no error); enable/disable; **atomic reload** (mirrors mapping store); disabled/unreachable provider skipped not fatal | ~90% |
| **Unified field resolution** (ADR-033, F22.3) | Unit | `sources` list **interleaving `file:` keys and providers** resolves first-present-wins; provider never overwrites a file-extracted first-class field unless ordered ahead of `file:`; pure re-interpretation (precedence change needs no re-fetch) | ~95% |
| **Shadow enrichment store** (ADR-033, F22.4) | Integration | `entity_enrichment` upsert keyed by (entity_type,entity_id,provider,field_key); confirmed `external_id` persists → re-enrich skips identity; **re-scan does not touch shadow rows**; clearing a provider removes only its rows | ~90% |
| **Matching paths** (ADR-033, F22.5b) | Unit + Integration | Embedded-ID present → deterministic auto-resolve; absent → name-search candidates returned for manual confirm; ambiguous/no-result handled; confidence surfaced advisory (never auto-applied in v1 — **superseded by F47/ADR-066's threshold-gated auto-apply, see below**) | ~90% |
| **Enrichment security** (ADR-033, F22.9) | Unit + Integration | Enrich endpoints behind `requireOwner` (401 without token); **SSRF allowlist** — core calls only configured `base_url`s, ignores provider-supplied redirect hosts; **untrusted response** values length-capped/sanitized, asset downloads size+content-type limited; **no upstream API key** in config/logs/read-model | ~95% |
| **MCP enriched fields** (ADR-033, F22.5f) | Integration | `get_person`/`list_people` return enriched fields **with provenance**; parity with REST | ~85% |
| **Enrichment dismissals** (ADR-066, F47 S1/P0-4) | Integration | `enrichment_dismissals` upsert keyed `(entity_type, entity_id, provider)`; dismiss is idempotent (re-dismiss = no-op, not a duplicate row); undismiss ("Try again") deletes the row and nothing else; a dismissed pair **blocks** `/resolve` from being called again for it until cleared; **`ON DELETE CASCADE`** removes dismissals with the entity, mirroring `entity_enrichment`/`entity_aliases` cleanup. **`retry: true` (HOLODEX-467)** searches past the block and clears it **only when candidates come back** — a zero-result retry leaves the dismissal (`TestEnrichResolveRetryClearsDismissalOnlyOnMatch`, person + video since the video handler differs); `api.test.ts` pins that `retry` is omitted from the body unless set. The picker's dismissed state (409 → notice, typing doesn't search, Enter = retry) has no component harness — browser QA in the handoff | ~90% |
| **Auto-apply routing** (ADR-066 D1, F47 P0-2/P0-3) | Unit + Integration | A `/resolve` returning **exactly one** `confidence >= 0.85` candidate routes straight to `apply()` (no picker, same code path as a manual pick); **two-or-more** strong, or only possible/weak candidates, never auto-applies; an auto-applied field is **indistinguishable** from a manual one in `field_source_decisions` (same `provider:<name>` provenance) — Keep/Revert (F36) works unmodified, no new undo table; **the decision is the pure `autoApplyPick(candidates, allowed)`** (`web/src/lib/autoApply.ts`, vitest) and `allowed` is false for every ⋯ "Re-match…" open (HOLODEX-418) — a linked provider's lone strong candidate is listed, never re-applied unattended | ~95% |
| **Enrich-picker provider-unreachable line** (HOLODEX-87, [handoff](design/metadata-enrichment-handoff.md) "Provider unreachable", QA 3.20) | Unit | The pure `providerErrorLine(e, provider)` (`web/src/lib/providerError.ts`, vitest): a 502 (with or without the server's "provider lookup failed" body) and a 504 read `{provider} is unavailable right now.`; a 503 keeps the server's rate-limit line (it carries the wait); any other failure passes through `toMessage`. `EnrichPicker` uses it for both provider calls (search and apply), never for the 409 dismissal or `dismiss` | ~100% |
| **Refresh / Refresh-all** (ADR-066, F47 P0-5/P1-2) | Unit + Integration | `refresh` calls `apply()` directly with the **stored** `external_id` — **zero** `/resolve` calls; **400** if the provider isn't linked; `refresh-all` fans out over only that entity's configured providers (small fixed N, not the catalog), each independently refreshed/auto-applied/surfaced-for-review per D1's routing — an ambiguous provider is **never silently dropped** from the response; one provider's failure/unreachable state doesn't abort the others' results | ~90% |
| **Enrich-queue listing** (ADR-066, F47 P0-1/P0-6) | Integration | `GET /owner/enrich-queue` membership = missing an `entity_enrichment` row for ≥1 provider whose `entity_types` includes the entity's type, **excluding** dismissed `(entity, provider)` pairs; **zero provider calls** on load (assert fake provider call-count stays 0); rows carry **one state per provider** (`unreviewed`/`auto_applied`/`needs_review`/`not_matched`), never a single collapsed flag; `requireOwner`-gated (401 without token) | ~90% |
| **`profile_url` scheme validation** (ADR-066, F47 P1-1) | Unit | A candidate's `profile_url` is served only when `http`/`https`; a hostile scheme (`javascript:`, `data:`) is **dropped server-side** before the response reaches the client — never forwarded as-is; absent/malformed URL → field omitted, not an error | ~95% |
| **Filename pattern parsing** (ADR-067, F48.1) | Unit | Table-driven parse over a fixture filenames × patterns matrix, no I/O; first-full-match-wins ordering, no match falls through to tag-only resolution unchanged; unmapped bracketed tokens (`{resolution}`) consumed for matching but produce no field value; multi-value `{people}` splits on the configurable delimiter; **a bare 4-digit year matched into the `{people}` position is dropped, not surfaced as a person** (F48.1f, HOLODEX-196 #3 — a name containing digits is kept); owner-edited pattern list validated on save (rejects unparseable token grammar), takes effect without redeploy (F41/ADR-060) | ~95% |
| **`filename:` shadow-store integration** (ADR-067, F48.2) | Unit + Integration | Parsed values write into the existing `entity_enrichment` under a new `filename` namespace, identical shape to `file:`/`tmdb:`, no migration needed; `filename:<field>` slotted into a field's `sources` list is picked up by the **unchanged** F27 `orderedSources` iteration (regression guard: no resolver code touched) | ~90% |
| **Extraction confidence scoring** (ADR-067, F48.3) | Unit | Entity-field 3-component rubric (source agreement/value specificity/entity resolution) and non-entity 2-component rubric each reproduce every named scenario (exact+entity-exists, exact+no-entity, fuzzy, garbled, conflict) at their specified score; entity resolution reuses F43's `nameKey` loose-key detector (imported, not reimplemented); a field carrying an existing `manual:` source always routes to review on re-extraction, regardless of score | ~95% |
| **Exact-match auto-apply gate** (ADR-067 D1, F48.3d/F48.4a) | Unit | A candidate scoring at/above its tier's `AutoApplyThreshold` **and** passing the exact-loose-key-match gate on the entity-resolution component enqueues a write via the existing F30 `WriteBatch`; a fuzzy-only entity match scoring above threshold still routes to review (routing asserted, not just the score) — mirrors F43/ADR-061's "near-miss never auto-merges" invariant for a second candidate source | ~95% |
| **Auto-apply / review-queue routing** (F48.4) | Integration | `metadata_extraction_review` carries one row per `(video_id, field_key)` (`UNIQUE … WHERE status='pending'`); re-running extraction on an already-pending field updates it in place, never duplicates; resolving a row (accept filename/accept tag/pick suggested entity/edit manually/dismiss) enqueues the write the same way F48.4a does and marks the row resolved without a refetch; dismissal is durable (F48.4d, mirrors F47 RD4) — it doesn't resurface until extraction is re-triggered for that file | ~90% |
| **Extraction triggers — one code path** (F48.5) | Integration | On-demand (single video), batch ("Extract all", `kind=extraction` observable via System Activity/ADR-028), and scan-time (import) triggers all call the same extraction function; the fixture-corpus regression guard asserts identical input produces an identical routing outcome via all three entry points; the scan-time trigger stays bounded by the existing `WRITEBACK_CONCURRENCY` queue limit — no new concurrency knob (F48.10d) | ~90% |
| **Rollback — snapshot + revert** (ADR-067 §2, F48.9) | Integration | Every write through the F30 queue snapshots the field's prior on-disk value into `file_writeback_snapshots` (grouped by `batch_id`) **before** the write lands; a "Revert" restores every snapshotted field to its prior value byte-for-byte via a normal writeback job — the revert is itself snapshotted, so it can be re-reverted with no special-cased write path; snapshot + job record share the write's transaction (crash-safety, composes with F30's copy→write→rename) | ~95% |
| **Merge → writeback propagation** (F48.8) | Integration | Completing a Person (or Studio) merge enqueues exactly one writeback job per affected video, rewriting the loser's name to the canonical name in the tag; **N** affected videos → **N** writeback jobs; no second confirm beyond the merge's own informed-confirm (F43 RD8); merge-triggered writes are snapshotted the same as any other write (revertible via F48.9); the filename itself is **not** rewritten by a merge (Non-Goals boundary) | ~90% |
| **Extraction resolve materializes entities** (ADR-068 D1 — gate superseded by ADR-073, F48.6g, HOLODEX-196 #4) | Unit + Integration | `refresh.ReExtract` is the **file half of a refresh only** — re-extracts + relinks studios, but does **not** re-enrich providers and records **no** activity row (asserted via fakes: zero provider calls, zero `RecordJobRun`); a missing/soft-deleted target errors before any write. The post-write *gate* is gone (see the ADR-073 row) — the hook now fires for every write | ~90% |
| **Post-write baseline resync + queued-write status** (ADR-073, HOLODEX-214) | Unit + Integration | The write-queue post-write hook fires after **every** successful write — table-driven over a plain replace field, an entity field, a `merge`-sourced write, and a `revert` — so the DB's stored copy of the file's tags (the ADR-052 baseline `in_sync` is computed against) never describes the pre-write file; the synchronous `writebackMedia` branch does the same read-back, so neither write path can drift. `GET /writeback/jobs/{id}` is `requireOwner`-gated (**401** without owner auth, **200** with it, **400** bad id) and reports `pending`/`running` in flight, `failed` **carrying the queue's own error message**, and `done` for an absent row — the deleted-on-success case, asserted explicitly so the "absent means done" contract is deliberate rather than incidental. The SPA poll (`#lib/writebackJob.ts`, pure + injected fetcher) keeps polling through a **failed status fetch** (unreadable ≠ failed write), throws only on a `failed` job, **resolves** rather than throwing at the timeout (a write still in flight is not a failure), and stops when cancelled | ~90% |
| **Fire-and-forget writeback — per-video status, retry, dismiss** (ADR-091, HOLODEX-323, [spec](specs/fire-and-forget-writeback.md), planned) | Unit + Integration | **This row supersedes the *SPA-poll* half of the ADR-073 row above (D4 only) — D1/D2/D3 and their tests stand unchanged, and D1's unconditional post-write read-back is the precondition this feature depends on, so its existing coverage becomes a load-bearing regression guard rather than incidental.** New per-video status query over `writeback_queue.video_id`, table-driven across the four states that matter: pending only, failed only, **both at once** (a retry queued while an older failure is undismissed), and neither. `TestRetryWriteback_ResetsFailedToPending` — the reset plus `kick()`; the gap it fills is real, not defensive: `ClaimNextWriteback` selects `WHERE status = 'pending'` and `RecoverRunningWritebacks` resets only `running`, so **nothing** moves `failed` → `pending` today and `attempts` never exceeds 1 in practice — a test asserting auto-retry would be asserting a behaviour that does not exist. `TestDismissWriteback_DeletesRow` — the row goes, the `job_runs` row stays (RD2: the audit trail lives there, so the queue stays a work queue, not a log). `TestEnqueueWriteback_ClearsPriorFailedForVideo` — RD5's supersede rule, scoped to **that video only**, asserted with a second video's failed row surviving untouched. Retry and Dismiss are `requireOwner`-gated (**401** without the token, matching every other mutation in this table); Retry against an absent or already-`pending` row is a **safe no-op, not a 404** — the same derived-aggregate posture as `GET /writeback/batches/{batchID}/status` returning 200 with zero counts (line 191) | ~90% |
| **Page-level writeback wait has no time cap** (HOLODEX-419, spec R2.5a, `web/src/lib/writebackJob.test.ts`) | Unit + live | `waitForVideoWriteback` with `timeoutMs: Infinity` (the media detail page's call) keeps polling past `JOB_POLL_TIMEOUT_MS` until the status settles — 40 pending answers under fake timers, ~167 s of backoff clock, 41 fetches; mutation-checked: the default cap resolves `{pending: true}` at ~30 fetches and fails the assertion. The defect it pins: the page's `$effect` returned on a timed-out (`pending: true`) result without reloading or re-arming, and nothing else re-runs the effect, so a write slower than 120 s (every multi-GB MKV without `mkvpropedit` — copy + full ffmpeg remux) left *writing to file* + *out of sync* and a stale poster until a manual reload. Reproduced and re-verified live on `backend-amv` by shrinking the helper cap to 400 ms: before the fix two poll ticks then silence while the server reported `pending:false`; after it, seven ticks, badge cleared, poster `?v=` advanced | 100% |
| **Per-person review candidates + multi-value resolve** (ADR-068 D2, F48.6f, HOLODEX-196 #1) | Unit + Integration | `ExtractionQueue` splits an entity field's `", "`-joined value into per-value candidates, each resolved against the identity spine (existing entity → canonical name + id, case-insensitive; else new); a non-entity field carries no candidates even when its value contains `", "`; `ResolveReviewAction` on a multi-value field (People) splits the owner's edited manual value back into the full cast (editing one name never collapses the field), while a scalar field (Title/Studio) keeps a comma-bearing value intact | ~90% |
| **Job-run dismissals** (ADR-100, [spec](specs/job-history-digest-and-search.md) P0-7, HOLODEX-416) | Unit + Integration | `job_runs` stays an insert-then-prune audit table: a dismissal is a `job_run_dismissals` row, never an `UPDATE`. `TestDismissJobRun_DigestAndHistory` — dismissing a kind's **newest** error leaves `runs` at 2 and `errors` at 1 (triage, not erasure), `last_status` **still reads `error`** and `last_dismissed` is true (handoff D5 — the digest never shows an older `ok` for a kind whose latest run failed), the failure list drops to the older undismissed run, history returns all three with `dismissed_at` on exactly one; a **fresh failure an hour later** is a new undismissed run — `errors` 2, `last_dismissed` false, it heads the failure list — the owner's "I only care about failures after dismissal" pinned as the load-bearing case. Double dismiss, an `ok` run and an absent id are all `false, nil` (`INSERT OR IGNORE … SELECT` guarded on `status`), never an error. `TestDismissJobFailures_WindowAtRequestTime` — bulk dismiss counts only rows it wrote (an already-dismissed run is not re-counted), touches no `ok` run, is `0` on repeat, and a failure recorded **after** the call is not in it (no client id list; the window is evaluated server-side from the rows that exist). `TestPruneJobRuns_CascadesDismissal` — a dismissed run back-dated past the window is swept by `PruneJobRuns` and its dismissal goes **with it through the FK** (`ON DELETE CASCADE`, no code at either sweep site); the test doubles as the guard that `foreign_keys(ON)` stays on the DSN, since the cascade does not exist without it. `last_dismissed` rides the same bare-column-with-`MAX(started_at)` rule as `last_status`, so the test asserts **both** from the newest-run case — a rewrite of that query (say to a window function) must not break one silently. HTTP (`TestDismissJobRuns_OwnerGatedAndIdempotent`): both `POST` routes 401 without the token; row dismiss `{dismissed:true}` then `{dismissed:false}` (200, never 409); dismiss all `{dismissed:n}`; the digest afterwards excludes what was dismissed while history still carries it | ~90% |
| **Page-level writeback wait settles on an HTTP-status refusal** (HOLODEX-420, spec R2.5b, `web/src/lib/writebackJob.test.ts`) | Unit | `waitForVideoWriteback` answers a status fetch that throws with an HTTP `status` (404: video trashed / re-indexed mid-write; 5xx) by **resolving** the not-pending zero value after that one fetch — not the last-known `pending: true` (which would tell the page to do nothing) and not a rejection; mutation-checked: restoring the rethrow fails exactly this case. The defect it pins is in the caller, which no page harness can exercise: the media page chains guard-clearing + `reloadDetail()` onto the resolved promise with no `.catch`, so a rejection left `pollingGeneration` set for the page's lifetime and every later `reloadDetail()` that came back `pending: true` returned without re-arming the poll — *writing to file* until navigation. Fixing the helper's contract (its doc already promised "never throws"; the page is its only caller) makes the rejection path unreachable rather than handled; the page additionally applies the settled state before the reload so a reload that fails (the same 404) cannot leave the badge on the stale pending object | 100% |
| **Provider traffic contract + entity refresh sweep** (F66, [spec](specs/entity-refresh-sweep.md) RD7–RD9 / P0-2…P0-4 / P0-8, [ADR-103](architecture/archive/ADR-103-provider-traffic-contract-and-enrich-sweep.md), HOLODEX-421; `internal/enrich/pacer_test.go`, `refresh_pair_test.go`, `sweep_test.go`, `internal/api/enrich_review_test.go`, `providers/tmdb/tmdb_test.go`) | Unit + Integration | **Pacer on a fake clock** (`pacer_test.go`, injected `now`/`sleep` — D5): the default `2 req/s` burst `4` admits four at once and makes the fifth wait exactly one token interval (500 ms); `setLimit` adjusts the *live* bucket (after a drain at 2/s, `SetLimit(10/s)` puts the next token 100 ms away — never a re-created limiter); a pause returns `*ErrProviderPaused{provider, remaining}` **immediately with zero sleeps** (the load-bearing D2/D4 assertion — the pacer never sleeps through a pause), a shorter pause never cuts a longer one, and a cancelled context hands its reservation back (the next caller waits one interval, not two). `RateLimit.Normalize` is table-driven over the contract's §4.13 rules (zero key → default for that key; `0.01 → 0.1`, `500 → 50`, `1000 → 100` clamped *and* reported; negative → malformed); a tolerant `UnmarshalJSON` pins that a non-object or wrong-typed `/describe.rate_limit` marks the value malformed **instead of failing the whole manifest** (the review finding — `"fast"` or `"burst": 4.5` must not make a provider unusable). `parseRetryAfter` covers absent / `0` / negative / HTTP-date → 30 s and `9000` → 300 s cap. Precedence is a three-tier walk on a real `Store` (`TestRateLimitPrecedence`: undeclared → default; `/describe` `{10, 200}` → `{10, 100}` clamped and logged naming the provider; operator yaml `{1,1}` outranks a `/describe` `{10,20}`; an absent key clears the cache; a malformed object is ignored), and `TestServiceClientIsPacedPerProvider` pins one pacer per provider name shared across clients and never shared across providers. The transport is the only place that reads `Retry-After` (`TestHTTPClient429IsTyped`: `429` + `17` → `errRateLimited{17s}`, absent → 30 s); the paced decorator turns it into the pause + typed error, passes `Describe` through unpaced, and lets every other error through unchanged **without** pausing (`TestPacedClientOtherErrorsPassThrough`). **`RefreshPair`** (`refresh_pair_test.go`, fake + real repo): unlinked single strong match → `auto_applied`, link stored, **both** job runs (enrich + searched) carry the batch id; a linked pair fetched 3 h ago is `stale_skipped` without dialing, `Force` refreshes it, 25 h ago refreshes on its own; a dismissed pair is `dismissed` with zero calls (F47 RD4 inside the sweep); two strong candidates → `needs_review` and nothing stored; a `429` on the apply is `failed` **with the typed error intact**, the resolve is still recorded under the batch, and the now-paused bucket fails the next linked refresh fast — proved by clearing the fake's error so a dial *would* have succeeded. **Sweep runner** (`sweep_test.go`, injected sleep): two seeded people → summary `person / 2 / linked 1 / no_candidates 1` with one `enrich-sweep` row plus ≥ 2 `enrich` rows under one batch and the P0-4 `Detail` line verbatim; a second non-forced sweep skips the just-linked pair (`stale_skipped 1`), a forced one refreshes it; `TestSweepSingleFlightAcrossKinds` holds a sweep mid-flight behind a gated fake and pins `started:false, err:nil` for the **other** kind and for a second of the same kind, with `Status()` reading `running / person / total 1 / done 0`; a dead provider (`502` on every resolve) fails exactly `breakerFailures` (5) pairs then skips the rest with `skipped_providers = [{fake, stopped responding}]`; a studio-only provider is never dialed for a people sweep (`TestSweepSkipsProvidersThatDoNotSupportTheKind`, P0-2); a `429`-answering provider is waited out **once per pair** (`slept` has exactly `breakerPauses` entries), each pair fails on the second pause, and the third pause trips the `rate-limited` breaker. Two review findings are pinned by test: `skipped_providers` serialises as `[]` never `null` after `Status()`'s copy, and a shutdown `context canceled` does not count toward the breaker. **API** (`enrich_review_test.go`): `TestEnrichRateLimitedFailsFast` — `/enrich/resolve` on a `429`-answering fake is `503` with body `{error: "fake is rate-limiting — try again in 42 s", retry_after: 42}` and the `Retry-After` header; the paused bucket then answers `503` **without reaching the provider** (a `LastHint` sentinel — `Calls` is not usable because `/describe` is unpaced and counts); refresh-all while paused is `200` with one `rate_limited` row. `TestEnrichSweepEndpoint` — `401` without a token, `404` for `/sweep/films`, `202 {started:true}`, poll `/admin/activity` to `sweep.state idle` with `last_run{kind person, total 1, linked 1, batch_id}`, `history?batch=` returns only that batch, `library.studios` present. **Sidecar** (`TestRateLimitedPassThrough`): an upstream TMDB `429` is `429` + `Retry-After` on both `/resolve` and `/enrich` — `17` forwarded, absent / HTTP-date → `30`. Standing gap: the breaker and the pause are unit-tested against fakes; handoff QA item 8 (a fixture sidecar answering `429 Retry-After: 120` end to end) and item 11 (stop a sidecar mid-sweep) are still open — filed in the worklog, not the doc | ~90% |
| **Clear / Dismiss report a prior writeback** (HOLODEX-370, [spec](specs/enrichment-review-workflow.md#api)) | Integration | `TestVideoClearAndDismissReportWrittenBack`: `DELETE /media/{id}/enrich/{provider}` and `POST …/dismiss` answer `200 {written_back}` — false with no audit rows; **still false** with rows from another provider, a same-prefix lookalike (`fakery:` vs `fake:`), `manual` and `revert` sources (the attribution is an exact `<provider>:` prefix, not LIKE); true on both once one `fake:` row exists; undismiss stays 204. Person and film dismiss assert `written_back:false` (no file). Detection only — no revert is triggered, by design (a batch can hold several sources; per-provider revert would need per-field snapshots) | ~95% |
| **Extraction security** (F48.10) | Unit + Integration | Extraction/review/revert endpoints `requireOwner`-gated (401 without token, controls absent from the SPA DOM); filename-derived values are length-capped/sanitized before storage/write, same posture as F30.6b's manual-value handling; **no new outbound network surface** — extraction is local parsing only (asserted by a zero-HTTP-calls check over the extraction path); the scan-time auto-trigger is bounded by the existing queue concurrency limit, no unbounded write pressure | ~95% |
| **Person aliases — store** (ADR-036, F23.1–F23.3) | Integration | `person_aliases` CRUD: add (trim, non-empty, ≤200 chars); **per-person case-insensitive uniqueness** (`COLLATE NOCASE`, idempotent add — no dup, no error); same alias allowed on two people; delete by id scoped to person (404 on unknown/foreign id); **`ON DELETE CASCADE`** removes aliases with the person | ~90% |
| **Person aliases — search** (ADR-036, F23.5) | Integration | `person_aliases_fts` MATCH surfaces the person by any alias; **diacritic fold** ("beyonce"→alias "Beyoncé"); **dedup** — a person matching both its name and an alias appears **once**; per-group `LIMIT` respected; canonical-name first. **Search videos include the matched person's media** (via `VideoFilter.PersonIDsAny`, OR-semantics) so searching a name *or* alias returns their library even when no video title matches; title matches still included + video-id de-duped. **Studios and tags too** (F43 P0-9, HOLODEX-511): `StudioIDsAny`/`TagIDsAny` (tag sub-tree-inclusive) fold a matched studio's or tag's media in, specific → broad — title, person, studio, tag — with the limit cutting from the end (`TestSearchReturnsStudioAliasMedia`, `TestSearchReturnsTagAliasMedia`, `TestSearchVideoOrdering`; all three failed before the fix). **Every tag hit carries its aliases** (HOLODEX-612) so the media add-tag input can match and label it, including a name hit's dashed spelling (`TestSearchStampsTagAliasHits`, plus `suggestTags`' alias rank, dashed-alias and stale-row cases and `namesTag` under Vitest; the search and rank cases failed before the fix) | ~90% |
| **Person aliases — scan-time resolution** (ADR-036, F23.8) | Integration | the scanner write path resolves an extracted name **name → alias → create**: a file tagged with an alias links to the **canonical** person (no duplicate created) and a **re-scan keeps it merged** (cardinal merge invariant); name-hit fast path unchanged | ~90% |
| **Person merge** (ADR-036, F23.9) | Integration | `MergePersons` moves `video_people` as a **de-duped union** (a file under both names collapses to one); merged name → alias; prior aliases re-point to canonical; shadow enrichment dropped; duplicate row deleted; **self-merge & unknown-id error** | ~90% |
| **Alias/merge collision** (ADR-036, F23.10) | Integration | `PersonConflict` detects a name already owned by a *different* person (by name or another's alias), returns it with context, ignores the self case; add endpoint returns **409 with the conflict person** (never a silent merge) | ~90% |
| **Person aliases/merge — endpoints** (ADR-036, F23.2–F23.4/F23.9–F23.11) | Integration | `GET /people/{id}` includes `aliases`; `POST …/aliases` + `DELETE …/{aliasId}` + `POST …/merge` **behind `requireOwner`** (401 without token when gated); `400` empty/over-long alias, missing `from_id`, self-merge; `404` unknown person/alias; `409` colliding alias | ~90% |
| **Soft-delete — visibility seam** (ADR-037, F24.1–F24.2) | Integration | After `SoftDelete`, the item is absent from **every** read surface in one sweep: `ListVideos`/count, `GetVideo`→`ErrNotFound`, `PathByID` (stream)→`ErrNotFound`, `Search`, `Related` (subject), `ListPeople`/`ListTags` counts, `FacetValues`, `MetadataKeys`, `LibraryCounts.VideosActive`, `VideoVisible`→false; `Trash` shows exactly it. Soft-delete idempotent (re-delete keeps `deleted_at`); unknown id → `ErrNotFound` | ~95% |
| **Soft-delete — scanner survival** (ADR-037, F24.3) | Integration | A soft-deleted row whose file is still on disk survives a re-scan: not reactivated (guards the #26 fast-path), not re-extracted (upsert count unchanged), not deactivated (recorded as seen), `deleted_at` not cleared by `UpsertVideo`'s `ON CONFLICT`; counted skipped not added/updated | ~95% |
| **Soft-delete — restore / purge** (ADR-037, F24.4–F24.6) | Integration | `Restore` clears `deleted_at` (item returns to all views), `ErrNotFound` on a live item; `ExpiredSoftDeleted(cutoff)` selects only rows past the grace cutoff; `HardDelete` removes the row and **cascades** junctions/FTS; `PurgePath` reads a soft-deleted row's path (the one read that ignores `deleted_at`) | ~90% |
| **Purge job** (ADR-037, F24.4/F24.8) | Unit | `Sweep` purges expired + records a `job_runs` (`kind=purge`) row (Removed/Errors counts); **grace=0 → no-op** (no expiry query, no run); `purgeItem` treats a **missing file as success** (finish row delete) but a **permission/read-only failure leaves the row** (no `HardDelete`, error run, retry); `RemoveFiles=false` purges DB-only and keeps the file; `PurgeNow` soft-deletes-then-removes and `ErrNotFound` propagates | ~90% |
| **Film soft-delete — visibility seam** (F78 RD5/P0-5, `internal/repo/film_delete_test.go`) | Integration | Films have no filter builder, so every film read carries the predicate by hand and this test is the enumeration: after `SoftDeleteFilm`, `GetFilm`→`ErrNotFound`, `FilmVisible`→false, `ListFilms`, `SearchFilms`, `ListFilmsForEntity` (person row), `CountFilmsForPerson`, `FilmsForVideos` (media chips, resolver candidates, completeness, pickers), `EntityExists(film)` and global `Search` all drop it; both linked videos stay; its full-film file reappears in browse (`HideFullFilmVideos`) and a video linked only to it counts as unattached. Restore is lossless (scene number + full-film flag back); soft-delete idempotent, unknown id `ErrNotFound`; one `Trash` list newest-first with `kind`, a film titled "Name (Year)" | ~90% |
| **Film soft-delete — key held + purge** (F78 RD6/RD3/RD10) | Integration | A trashed film keeps its (name, year): `CreateFilm` onto it → `ErrFilmTrashed` + its id, `SetFilmYear` → a `Trashed` collision, `RenameEntity` → `ErrNameTaken` naming it; it is never a no-year alias-routing target. `HardDeleteFilm` leaves the videos, and migration 0062's `films_ad_entity_rows` clears the film's own decisions and every video's `provider:film:<id>` choice; `ExpiredSoftDeletedFilms` selects only past-cutoff rows. Purger: films ride the same `Sweep` and run (Removed counts both kinds), the image dir goes before the row even with `RemoveFiles=false`, `PurgeFilmNow` trashes first and `ErrNotFound` propagates (`internal/purge/purge_test.go`) | ~90% |
| **Film soft-delete — endpoints** (F78 P0-2/P0-3/P0-9, `internal/api/film_delete_test.go`) | Integration | `DELETE /films/{id}` (204, idempotent), `?purge=true` (works on a live or trashed film; 404 once gone), `POST …/restore` (200 with the film / 404 on a live one) behind `requireOwner`; a trashed film's page and year edit 404 while its linked video stays 200; `/admin/trash` film row has `kind: "film"`, no `path`, a `purge_at`; create and rename onto the trashed key answer 409 with the film under `trashed`. SPA client: `createFilm` / `renameEntity('film')` return `{trashed}` on that 409 (`web/src/lib/api.test.ts`) | ~90% |
| **Soft-delete — endpoints** (ADR-037, F24.9–F24.10) | Integration | `DELETE /media/{id}` (soft, 204 + idempotent), `?purge=true` (hard now), `POST …/restore` (200/404), `GET /admin/trash` (purge_at computed) **behind `requireOwner`** (401 without token, nothing mutated); `404` unknown id / restore-of-live; purge-now disk failure surfaces a path-free message and leaves the item in Trash | ~90% |
| **Derived-field engine — formulas + `Derive`** (ADR-063, F45) | Unit | `deriveAge`/`deriveAgeAtDeath` present/absent/**unparseable** input, deathdate-branch (⇒ no running age), `floor`, **leap-day boundary** (2000-02-29 crosses once); `Derive(resolved, now)` **purity** (fixed `now` → deterministic, no I/O), stamping (`Computed`, `computed:` source, **nil** Decision), **mutual exclusion** (exactly one of age/age-at-death), ordering (row adjacent to `birthdate`); **grep guard**: no `time.Now` in `internal/resolver/` (AC-8) | 100% (formulas) |
| **Computed provenance token + guard** (ADR-063, F45, §D3) | Unit + Integration | `fieldsource.ForComputed`/`IsComputed`; `computed` **excluded from `Valid()`/`ForNamespace()`** (`Valid("computed:age")==false`); decision endpoint **rejects 400** a `Computed` canonical / any `computed:` source, writes nothing to `field_source_decisions` | ~95% |
| **Derived person fields — API** (ADR-063, F45, FR5/FR7) | Integration | `personResolved` (with a fixed `Handlers.now`) emits derived rows in `resolved[]` for a birthdate-bearing person, **omits** otherwise; **owner == visitor** payload (D3); row carries `computed:true`, `winning_source:"computed:age"`, `derived_from:["Birthdate"]`, **no** decision/candidates/in_sync; **time-varying** — advancing `now` increments Age with **no DB write**; golden no-op when no birthdate | ~90% |
| **Tag provenance + rescan-safe sync** (ADR-075 D3, F50 P0-1) | Integration | `video_tags` gains `source TEXT NOT NULL DEFAULT 'file'`; `replaceAssociations()` narrows from unconditional `DELETE ... WHERE video_id=?` to `DELETE ... WHERE video_id=? AND source='file'`, reinserting only the file-derived set (`INSERT OR IGNORE`, so a file tag colliding with an existing manual/provider row on the same `tag_id` is a no-op, not an error); the single highest-value test in this spec: seed a video with one `file`, one `manual`, one `provider:tmdb` tag, rescan, assert only the `file` row was touched and the other two are byte-identical rows (same `created_at`) | ~95% |
| **Tag deny-list enforcement** (ADR-075 D2, F50 P0-2/P0-3) | Integration | `denied_tags(term_key PK, term, created_at)`; the guard sits *inside* `resolveOrCreateByName` gated on `entityType==tag`, so it's enforced identically at all three callers — table-driven over scanner (`replaceAssociations`, denied term **skipped silently**, scan continues), manual attach endpoint (`ErrTagDenied` → **422**), and the materialization pass (skipped silently, no partial failure of the enrich-apply). Exact-string case-insensitive **not substring**: denying `gnome` must not block `garden gnome` or `Gnomes`; denying `Gnome` must still catch `GNOME`/`gnome ` (nameKey fold) | ~95% |
| **Tag hierarchy** (ADR-075 D1, F50 P0-4/P0-5) | Unit + Integration | Cycle guard walks the proposed parent's full ancestor chain before commit and rejects if the tag being reparented appears in it (table-driven: direct parent-of-self, grandparent-of-self, and a same-tree sibling that is *not* an ancestor must succeed); `WITH RECURSIVE` descendant expansion for tag-filtered browse/search returns a tag **and every descendant**, computed fresh per query (no denormalized cache to go stale); merge-driven reparenting — merging a tag with children reparents the children onto the survivor **in the same transaction** as the existing alias-registration + `video_tags` move, asserted atomically (a failed merge leaves children on the original parent, never orphaned) | ~90% |
| **Enrichment tag materialization** (ADR-075 D4, F50 P0-6) | Integration | Resolved `genres` values materialize into real `tags` rows via `resolveOrCreateByName(tag, name, source='provider:<name>')`, `INSERT OR IGNORE` into `video_tags`; **idempotent** — re-enriching the same video N times leaves exactly the same `video_tags` rows (no duplicate inserts, no duplicate alias chains); **alias-canonicalizing** — a provider value that is an existing alias (e.g. `"azure"`) attaches under its canonical name (`"blue"`), asserted by inspecting the inserted row's `tag_id`, never a second `azure` tag; a denied term in the resolved `genres` set is skipped the same as any other deny-list path (not a special case) | ~90% |
| **Tag attach/detach endpoints** (F50 P0-7/P0-8) | Integration | New `POST/DELETE /api/v1/videos/{id}/tags`, `requireOwner`-gated (**401** unauth); attach routes through `resolveOrCreateByName(source='manual')` — same near-miss/collision surface `/tags`' own rename/alias flow already exercises, so this reuses that test fixture rather than duplicating it; detach removes only the one `(video_id, tag_id)` row (a tag shared by other videos is untouched); denied-term attach returns **422** with the term named, not a generic error | ~90% |
| **Genre writeback — ancestor chain + dual-filter** (F50 P0-9/P0-10) | Integration | Writeback assembles the full ancestor chain per tag (`"Animal; Dog; German Shepherd"`, ADR-041's existing `genres`→`Genre` container mapping unchanged — this only changes what feeds the field); the **union of curated tags and raw TMDB genres** is deny-list-filtered on **both** sides before assembly — the regression case is a denied term present only in the raw TMDB `genres` value (never materialized as a `tags` row) reaching the file if only the curated side were filtered; table-driven over "denied in curated only", "denied in TMDB-raw only", "denied in both" | ~90% |
| **Tag writeback exclusion — flat filter** (ADR-077 D1, migration 0033) | Integration | `TagNamesForVideo`'s final projection gains `WHERE t.writeback_enabled = 1`, the recursive ancestor walk itself untouched — `TestTagNamesForVideo_WritebackFlagFlat` seeds a 4-level chain (`Animal > Mammal > Dog > GermanShepherd`), disables the mid-chain "Dog", and asserts Dog alone drops while **both** further ancestors (`Animal`/`Mammal`) and the descendant leaf (`GermanShepherd`) survive — re-enabling restores all 4; `ListTags`/`GetTag` continue to return the disabled tag (it stays searchable, only Genre writeback is affected) | ~95% |
| **Tag writeback exclusion — manual sync + batch status** (ADR-077 D2/D3, HOLODEX-239) | Integration | `TestSyncTagWriteback_RecomputesFullUnion`: a sync enqueues the video's **current full** `genres` writeback value (every still-enabled tag on the video), not just the synced tag in isolation; `TestSyncTagWritebackBulk_DedupsSharedVideo`: a video carrying two selected tags is enqueued **once** via `VideoIDsForTags`' deduplicated union, not twice; `TestSetTagWriteback`/`TestSetTagsWritebackBulk_AppliesRegardlessOfPriorState`: the flag-flip endpoints (`PATCH /tags/{id}/writeback`, bulk) never enqueue (proved via a nil write queue that would panic on any accidental `Enqueue` call), only the sync endpoints do; `TestWritebackBatchStatusEndpoint`: `GET /writeback/batches/{batchID}/status` aggregates `writequeue`/`job_runs` rows sharing a `batch_id` into `pending`/`running`/`done`/`failed` counts end to end over HTTP, including the pending→done transition and an **unknown batch id returning 200 with zero counts** (not 404, since a batch is a derived aggregate, not a stored entity); all four endpoints are `requireOwner`-gated (401 without token) | ~95% |
| **Tag Categories — entity + cross-table collision** (HOLODEX-240, ADR-078 D1/D3) | Unit + Integration | `CreateCategory`/`RenameCategory`/`DeleteCategory` same-table collision (`ErrNameTaken`) and no-op self-rename; **cross-table collision both directions** — a category can't take an existing tag's name and a tag can't take an existing category's name, using the **tag-style fold** on both sides (`"Sci Fi"`==`"SciFi"`) so the comparison is meaningful (ADR-078 Forces); covered at both insert (`CreateCategory`, `AttachTagToVideo`) and rename (`RenameCategory`) call sites; the scanner path (`UpsertVideo`→`replaceAssociations`) **silently skips** a category-colliding tag rather than failing the whole upsert (mirrors the F50 deny-list precedent) | ~95% |
| **Tag Categories — junction + cascade + facet** (HOLODEX-240, ADR-078 D2) | Integration | `AssignTagsToCategory`/`UnassignTagsFromCategory` are **idempotent, batched** (`INSERT OR IGNORE` — re-assigning an already-member tag alongside a new one is a no-op for that tag, not an error); `DeleteCategory` cascades to `category_tags` via `ON DELETE CASCADE` with **zero application cleanup code** — the category's member tags are unaffected and still resolve; `ListCategories`' `TagCount`/`TagIDs` fields (S5 addition) derive from one pass over `category_tags`, asserted against a populated **and** an empty category; the browse-facet `VideoFilter.CategoryIDs` expansion matches every video tagged with **any** member tag, reusing `TagIDs`' existing `EXISTS(...)` clause shape with no new primitive | ~90% |
| **Tag detail — children & category-membership queries** (HOLODEX-259, extends ADR-075/ADR-078) | Integration | `ChildrenForTag` returns a tag's **direct children only** (one level, name-ordered) — deliberately narrower than the existing `WITH RECURSIVE` descendant expansion browse/search already use, not a duplicate of it; a childless tag returns an empty (non-nil) slice, never an error. `CategoriesForTag` returns a tag's category memberships (name-ordered) via the existing `category_tags` junction — the read-direction mirror of `AssignTagsToCategory`'s write direction, no new table or index. Both wired into `GetTag`'s previously-absent `Children`/`Categories` fields; covered by `TestChildrenForTag` (`internal/repo/tag_hierarchy_test.go`) and `TestCategoriesForTag` (`internal/repo/categories_test.go`) | ~90% |
| **Configurable search-query patterns** (F54, ADR-080, HOLODEX-254, planned) | Unit | `internal/enrich/query.go`'s `BuildQuery`: three-tier precedence (operator `Source.SearchPattern` > provider-advertised `Manifest.PreferredSearchPattern` > `fileConfig.DefaultSearchPattern` > raw-title floor) table-driven over every tier combination; `{name}` vs `{name?}` token rendering — an optional token with no resolved value is **omitted**, a required token with no value **fails the whole tier through** to the next-lower tier (not rendered with a gap); `performers` = top-3 actors **only** (no director, per the spec's resolved open question) space-joined; `year` derived from `release_date`'s year component; an unknown token name is **rejected at config-load time** (warning logged) without disabling the provider, falling to the next tier at render time; `sanitizeTitle` (unconditional, no config gate) strips `[](){},`, strips `\b\d{3,4}p\b`/`\b[48]k\b` word-bounded case-insensitive (asserting `Agent 007`/`Suite 1080` are **unaffected** — the false-positive guard), collapses whitespace, and **falls back to the raw unsanitized input when the stripped result is empty or whitespace-only** (spec FR4/AC-8a, the empty-sanitization gap found during design handoff); a golden test asserts `POST /resolve`'s request-body shape is byte-identical to pre-F54 for a video with no pattern configured — only `hint.query`'s *content* changes, never the wire contract (D1) | ~95% |
| **Structured resolve hints — opt-in `hint.fields`/`hint.filename`/`hint.query_source`, residue rule, `searched[]`** (ADR-095, HOLODEX-367/368, F54 FR6–FR8, planned) | Unit + Integration | **Manifest gate (D1)** — golden: a provider whose `/describe` has no `resolve_hints` receives a `POST /resolve` body **byte-identical** to the ADR-080 golden above (the request grows only for a provider that asked); `["fields"]` adds `hint.fields` only, `["filename"]` adds `hint.filename` only, either adds `hint.query_source`; unknown list entries ignored. **Operator deny** — `Source` deny flag set ⇒ `hint.filename` **absent** (not `""`), `hint.fields` unaffected; unset ⇒ present (default allow asserted explicitly, since an inverted default would pass every "present" test with the flag set). **`hint.fields` (D2)** — keys = the five search fields (`title`/`studio`/`actors`/`director`/`release_date`) ∩ the provider's advertised `fields` (a video with resolved `actors` and a provider advertising only `title`/`studio` never sees `actors`; a provider advertising `overview`/`homepage`/`external_provider_id` never receives them however the video resolves — the security-review finding, asserted with a provider that advertises all of §4.2a); values are the **resolved** slice — a standing ADR-051 decision preferring provider X's `studio` changes the value sent; multi-valued fields carry every surviving value (no `performersCap`); `/enrich`-shaped `{key: [values]}`; sent as-is (a title with brackets arrives with brackets — no sanitizer on `fields`); omitted when the intersection is empty. **`hint.filename` (D3)** — `filepath.Base(v.FilePath)` verbatim: extension, brackets, parens and commas intact; a path with three directory components yields a value with **no** separator; never the sanitized form. **`hint.query_source` (D4)** — derived in `enrichVideoResolve` by re-rendering `BuildQuery` from the same resolved slice: equal ⇒ `"pattern"`, one-character edit ⇒ `"user"`, the sanitized-title floor ⇒ `"pattern"`, a client-supplied `query_source` in the request body **ignored**, a field edited between render and submit ⇒ `"user"`; batch path always `"pattern"`. **Residue rule (D5)** — table-driven in `query.go`: title exactly studio + performers + date ⇒ `{title}` renders **empty** and the pattern still renders from the other tokens (required `{title}` does **not** fall the tier through — assert the render, not the floor); any residue ⇒ the **whole** title kept, duplication included (all-or-nothing, never a rewrite to the residue); case folding; each date-token shape (`YYYY`, `YYYY-MM-DD`, `YY.MM.DD`, `DD.MM.YY`); a non-ASCII word is residue; strips against **all** resolved performers (actors + director), not the `{performers}` top-3; **pattern-aware** — `{title} {year?}` keeps the studio/cast words (no token in that tier said them), `{studio} {title}` keeps a title whose only residue is the cast; floor tier untouched; `hint.fields` untouched. **Both paths (D8)** — refresh-all across two providers with different patterns sends two different `hint.query` strings each with its own opted-in keys, asserted inside the fan-out (the ADR-080 AI5 shared-hint regression guard). **`searched[]` ingest (D6)** — >10 entries ⇒ first 10 kept; an entry >4096 chars truncated; control characters stripped and newlines rejected (the `candidates[].label` treatment); empty-string entries dropped; missing key ⇒ nil, not empty slice; on the batch path the entries land in `job_runs.detail` as `searched: a · b` with **no** `/` or `\` anywhere in the appended text | ~95% |
| **`candidates[].detail` — ingest, caps, unattended audit segment** (F61, HOLODEX-380, spec FR1/FR2/FR5, contract §2.3/§5; **shipped 2026-09-13**, `internal/enrich/candidate_detail_test.go` + `internal/api/enrich_hints_test.go`) | Unit + Integration | **Sanitizer** (`sanitizeDetail`, table-driven): > 8 entries ⇒ first 8; an entry > 256 bytes cut **on a rune boundary** (a 2-byte rune straddling byte 256 is dropped whole, never split into invalid UTF-8 — asserted with `utf8.ValidString` on every output); control characters stripped, `\n`/`\r` collapsed so one entry is one rendered line; blank entries dropped; nil ⇒ nil and `[]` ⇒ nil (the client never sees an empty list — asserted on the marshalled JSON: no `"detail"` key). **Wire ingest** — one candidate with `detail` reaches the caller sanitized and in provider order while its `label`/`disambiguation`/`profile_url`/`confidence` are untouched; a sibling with `[]` and one with no key both decode to nil. **Unattended audit (FR5)** — `RecordSearched(…, applied *Candidate)`: written when `searched[]` **or** an applied candidate's `detail` is present (today's no-op on empty `searched[]` is narrowed, asserted on the detail-only case); format `… (N candidates) · searched: … · applied: <label> — <line> · <line>`; a `needs_review` outcome (two equal candidates) adds no `applied:` segment; an applied candidate **without** `detail` and no `searched[]` writes no entry (unchanged from today). **`applied:` only after a successful apply** — a lone strong candidate whose `/enrich` then fails (`Fake.EnrichErr`) leaves a resolve entry with `searched:` only plus the enrich job's own `(failed)` entry, never `applied:` (the `/code-review` finding on the first cut, which logged before `Enrich` ran). No `/` or `\` anywhere in the appended text. `Fake` gains per-record `Detail` and the `EnrichErr` knob so both paths are drivable from `internal/api` | ~95% |
| **`candidates[].image_url` — host gate, wire shape, sidecar rendition** (F64, HOLODEX-406, spec FR1/FR2/FR4, contract §2.3/§5/§6; **shipped 2026-09-17**, `internal/enrich/candidate_image_test.go` + `internal/api/enrich_hints_test.go` + `providers/tmdb/tmdb_test.go`) | Unit + Integration | **Sanitizer** (`sanitizeImageURL`, 16-row table — the feature's riskiest-assumption test, that the allowlist is the whole perimeter): base host over http kept; an `asset_hosts` entry over https kept; the same entry over **http** cleared (checkHost's https-off-base rule); foreign host, suffix spoof of the base host and prefix spoof of the asset host cleared; `ftp:`, `javascript:`, `data:`, protocol-relative, relative, malformed (`http://[::1`), empty, whitespace cleared; a control character stripped and the remainder allowed; over `maxFieldLen` **cleared, not truncated** (a truncated image URL is never useful — this is the one place the candidate sanitizers diverge from `label`'s truncation). **Gate is the existing one**: `sanitizeImageURL` calls `assetHostAllowed`, the function `Service.ImageURLAllowed` (ADR-056's render gate) wraps — one allowlist, one more caller; `sanitizeCandidates` now takes the provider `Source` to reach it. **Service round-trip** (`TestServiceResolveGatesImageURL`, `Fake` with `FakePerson.ImageURL`): own-host image round-trips unchanged; foreign host arrives cleared with `label`/`profile_url` intact; absent stays absent. **Mutation-tested**: with the `sanitizeImageURL` step removed the foreign-host row fails. **Wire** (`TestEnrichVideoResolve_ImageURLGatedOnTheWire`, `hintServer`): the JSON carries `image_url` for the own-host candidate and **no key** for the foreign-host one (`omitempty` after clearing — never `""`, which the picker would otherwise have to special-case). The person, film and studio handlers pass `res.Candidates` through identically, so the video handler is the wire proof for all four. **Sidecar** (`TestTMDBResolveImageURL`): person search + by-id, movie search (with poster → `w185` URL; without → key absent, asserted on the marshalled JSON), studio search — `tmdbThumbURL` is `w185`, never `original`; `tmdbPerson`/`movieSearchEntry` gained the `profile_path`/`poster_path` fields the search structs never decoded. Regression: the existing candidate-sanitizer rows for `label`/`disambiguation`/`profile_url`/`detail` unchanged |
| **`ResolveOrCreateTag` / `POST /tags`** (HOLODEX-240, ADR-078, S5) | Unit + Integration | Backs `/categories/{id}`'s "+ Add tag" control and `/tags`' own "+ New" pill (HOLODEX-243) — resolve-or-create **with no video attach**, sharing `resolveOrCreateByName`'s deny-list (422)/length-cap (400)/category-collision (409) checks with `AttachTagToVideo`; idempotent on a case/whitespace-variant re-resolve (same id, no duplicate); owner-gated (401 without token) | ~90% |
| **`ListTags` left join / zero-video tag visibility** (HOLODEX-243, resolves a HOLODEX-240 known gap) | Unit + Integration | `namedCountQuery` gained an `includeZero` parameter — `ListTags` passes `true` (left join), `ListStudios` keeps `false` (inner join, unchanged; no empty-creation path exists for studios, so nothing exercises the difference there). A tag created bare (via `/categories/{id}`'s "+ Add tag" or `/tags`' "+ New" pill) now appears in `GET /tags` immediately with `VideoCount=0` (`video_count,omitempty` — a zero count is an *absent* JSON key, not a `0`), instead of being invisible until some video is tagged with it. `TestResolveOrCreateTag` (repo) and `TestResolveOrCreateTagEndpoint` (api) both flipped from asserting the old exclusion to asserting the new inclusion | ~90% |
| **`ListPeople` poster version** (F93, HOLODEX-255, [handoff](design/people-poster-view-handoff.md) Surface 6, planned) | Unit + Integration | `TestListPeoplePosterVersion` mirrors the existing `TestListPeopleHeadshotVersion` (`internal/repo/person_images_test.go`) exactly, for the new `poster_id` correlated subquery: `poster_version` is `0` for a freshly seeded person with no images; inserting a `role: model.PersonImageHeadshot` image leaves `poster_version` at `0` (**the specific regression P0-6 exists to prevent** — a naive implementation that read `headshot_id` for both fields would show `poster_version` flip on a headshot-only upload); inserting a separate `role: model.PersonImagePoster` image then sets `poster_version` to that image's id while `headshot_version` is unaffected by it. Table-driven over the 2×2 (headshot present/absent × poster present/absent) matrix in one test, not four | 100% |
| **Detail-read cast poster version** (HOLODEX-415, `internal/repo/person_images_test.go`) | Integration | `TestDetailCastPosterVersion`: `GetVideo`'s `people[]` and `FilmCast` carry `poster_version` exactly as `ListPeople` does — `0` with no poster, the image id once one is inserted, and **advancing on a replace** (asserted as a strictly new id). The regression this guards: `PeopleGrid` built a versionless poster URL for the media/film Cast grids, and the image route's `immutable` cache pinned the first poster forever | 100% |
| **Video image URL token = image file mtime** (HOLODEX-415, `internal/api/video_poster_test.go`) | Integration | `TestMediaImageURLsVersionOffImageFileMtime`: `thumbnail_url`/`poster_url` carry the served **image file's** mtime (nanoseconds) as `?v=`, not the video's — no file yet → falls back to the video mtime; the file appearing changes the token; an overwrite **inside the same second** (`os.Chtimes` +500ms) still advances it (the edge `no-cache` + `If-Modified-Since` cannot see: `ServeContent` compares at one-second granularity); a poster file gets its own token while the thumbnail's is untouched, and with no poster file the poster token tracks the thumbnail's exactly as `servePoster` falls back. Mutation-checked: always-fallback `imageVersion` fails at "file existed" | 100% |
| **Completeness queue video row `thumbnail_url`** (HOLODEX-415, `internal/api/completeness_queue_test.go`) | Integration | `TestRemediationQueue_VideoRowThumbnailURL`: a video row in the remediation queue carries the same versioned `/media/{id}/thumbnail?v=` URL the browse grid emits — `completenessForVideos` hands back bare repo rows and the queue used to copy the empty `ThumbnailURL` through, so `CompletenessQueueRow` fell back to the bare route with no cache-buster. Mutation-checked: dropping the `setThumbnailURL` call fails it | 100% |
| **Completeness facet model** (F55/HOLODEX-260, F65 ADR-099 D1; score retired by F90 P0-6, `internal/resolver/complete_test.go`) | Unit | `Complete` returns the facet list only. Per-facet payload: tier, `Actionable`+`Provider` on a missing facet with a cached candidate, not-applicable listing, and `Missing()` returning only scored applicable facets with their band (`TestComplete_Facets`); nothing missing when the one facet is present (`TestComplete_NoMissingFacets`); a field with no `registry.FieldDef.Criticality` tag (e.g. `deathdate`) is unlisted (`TestComplete_UnscoredFieldNotListed`); a `Computed:true` field is never listed (`TestComplete_ComputedFieldNeverScored`); a missing **merge** field is never actionable (`TestComplete_MergeFieldMissingIsNeverActionable`); only a plain-text replace field is curatable (`TestComplete_CuratableIsPlainTextReplaceOnly`); an `optional` facet is listed but never missing or actionable (`TestComplete_OptionalFacetListedNeverScored`) | 100% |
| **Completeness computation + asset-facet injection** (F55/HOLODEX-260, `internal/api/completeness_test.go`) | Integration | `completenessForVideos` finds a seeded video missing actors and poster_url (`TestCompletenessForVideos_ScoresCriticalFacets`); a facet marked not-applicable is listed as such and leaves the missing set (`TestCompletenessForVideos_NotApplicableExcluded`); person `photo` and studio `branding_image` have no row from the normal `ResolveFields` pass and are synthesized via `injectAssetFacet` — missing before an image is on file and present after, so the missing set moves `bio,birthdate,photo → bio,birthdate` and `branding_image → none` (`TestCompletenessForPeople_PhotoInjection`, `TestCompletenessForStudios_BrandingImageInjection`) | ~90% |
| **Browse filter + facet summary** (F55/HOLODEX-260, `internal/api/completeness_browse_test.go`) | Integration | The owner-only store-backed inputs — an enriched sort (F90) and `missing_facet` — are refused to a visitor with 401 and honored for the owner, on **all three** entity lists (`TestListMedia/People/Studios_OwnerSortAndFilterGated`); the "Missing {facet}" filter narrows to entities where that canonical is unresolved (`TestListMedia_MissingFacetFilter`); `GET /completeness/facets` returns the per-facet missing counts (`TestCompletenessFacets`). The filter is an `EXISTS` over `entity_completeness_missing` and the summary a `GROUP BY`, so these tests double as the drain's end-to-end proof | ~90% |
| **Remediation queue** (F55/HOLODEX-260, `internal/api/completeness_queue_test.go`) | Integration | Facet groups sort critical-criticality-first, then by missing-count descending within a tier (`TestSortFacetGroups_CriticalFirstThenCountDesc`); the queue groups rows by missing facet across entity types (`TestRemediationQueue_GroupsByFacet`); each group splits candidate-ready (has a cached, unapplied provider value) from needs-research (`TestRemediationQueue_ActionableSplit`) — the split the frontend's Apply-vs-Search/Upload row rendering depends on | ~90% |
| **Detail-page `completeness` field** (F55/HOLODEX-260, `internal/api/completeness_detail_test.go`) | Integration | `getMedia`/`getPerson`/`getStudio` each expose an owner-gated `completeness` field on the detail response — present (non-nil, populated) for an owner request, **absent** (`omitempty`, not null/empty) for a visitor request, computed from the same resolve pass the handler already runs for `resolved[]` rather than a second query (`TestGetMedia/Person/Studio_Completeness`) | ~90% |
| **Not-applicable mutation** (F55/HOLODEX-260, DD8, `internal/api/facet_not_applicable_test.go` + `internal/repo/facet_not_applicable_test.go`) | Integration | `PUT`/`DELETE /media/{id}/fields/{canonical}/not-applicable` round-trips set-then-clear (`TestFacetNotApplicableAPI_SetThenClear`); an unknown canonical (`registry.IsKnown` false) or a request against a non-existent video is rejected, not silently accepted (`TestFacetNotApplicableAPI_Validation`); the mutation is `requireOwner`-gated — 401 without the token (`TestFacetNotApplicableAPI_OwnerGated`); the repo layer's set/get/clear and its **batch** read across multiple entities (used by `completenessForVideos`, not a per-entity N+1) are covered independently of the HTTP layer (`TestFacetNotApplicable_SetGetClear`, `TestFacetsNotApplicableForEntities_Batch`) | ~95% |
| **Completeness store — trigger set** (F65/HOLODEX-412, ADR-099 D4, migration 0049, `internal/db/completeness_triggers_test.go`) | Integration (migration) | The enumerating test the ADR calls for: `completenessInputs` lists every input table with one write each, and each write must leave exactly one `completeness_dirty` row for the owning entity (`TestMigration0049_EveryCompletenessInputDirtiesItsEntity`, 21 subtests); the table list is cross-checked **both ways** against the migrated schema's live `cd_*` triggers in `sqlite_master` (0049, extended by 0058), so an input table can be added neither to the migration without a test row nor to the test without a trigger (`TestMigration0049_TriggerSetMatchesEnumeratedInputs`); the `videos` update trigger fires only on a real change to `title`/`active`/`deleted_at` — a scan-shaped rewrite (`SET title = title, file_size = …`) dirties nothing, a soft-delete dirties the row (`TestMigration0049_VideoUpdateDirtiesOnlyOnScoredColumnChange`); trigger bodies survive the firing statement's conflict clause — an `INSERT OR REPLACE` and an `ON CONFLICT DO UPDATE` upsert against an already-dirty entity neither fail nor duplicate (`TestMigration0049_TriggersSurviveUpsertConflictPolicy`); deleting a `people` row drops its `entity_completeness`, `_missing` and dirty rows (`TestMigration0049_EntityDeleteDropsDerivedRows`); `video_people` / `video_studios` writes flag **both** sides — no person facet reads a link, but listability does, and a person with no active video has no store row, so re-linking must re-flag them (`TestMigration0049_LinkTablesDirtyBothSides`); shadow-table writes for an entity type nothing scores (a film's overview, a tag's alias) leave no dirty row at all (`TestMigration0049_UnscoredEntityTypesNeverDirty`); **HOLODEX-515 / migration 0058:** each input to a film's display spelling (rename, `name` decision insert/update/delete, provider `title` insert/update/delete) dirties every linked video and no `film` row, while a same-name rewrite or an unlinked film's rename dirties nothing (`TestMigration0058_FilmNameInputsDirtyLinkedVideos`); upgrading re-dirties film-linked videos (`TestMigration0058_DirtiesFilmLinkedVideosOnUpgrade`); and `completenessForVideos` scores a film-only Film present with `films_enabled` on and missing with it off (`TestCompletenessForVideos_FilmSourcesCount`) | 100% of the trigger set |
| **Completeness store — boot re-score** (HOLODEX-469, ADR-112, `cmd/holodex/completeness_boot_test.go` + `internal/api/completeness_boot_drain_test.go`) | Unit + Integration | D1: the first boot marks every entity dirty and records a fingerprint; an unchanged restart marks nothing; a new executable, an edited mappings file, and a sources file created or deleted each re-dirty exactly once (`TestMarkCompletenessDirtyIfInputsChanged`); an unknown executable path falls back to marking every boot and records nothing, and a failed mark records nothing so the next boot retries (`TestMarkCompletenessDirtyIfInputsChanged_FailuresReScore`). D2: the background drain empties the dirty set and the owner's next list serves the stored bands (`TestDrainCompletenessInBackground_FillsStoreBeforeFirstRead`); while the boot drain runs an owner read leaves the dirty set untouched, and drains again once it is done (`TestListMedia_SkipsDrainWhileBootDrainRuns`). Mutation-checked: removing the request-path skip fails the second | 100% |
| **Completeness store — drain chunks and tag marks** (HOLODEX-658, migration 0081, `internal/repo/completeness_test.go` + `internal/repo/tag_completeness_marks_test.go`) | Integration (repo) | The drain releases `writeMu` between chunks: a write started during chunk 1 of a 1,200-id drain has finished before chunk 3 computes, and the id it re-flagged after chunk 1 cleared stays dirty for the next drain (`TestDrainCompleteness_WritesInterleaveBetweenChunks`); two drains in flight compute each id once (`TestDrainCompleteness_ConcurrentDrainsScoreEachIDOnce`). Narrowed marks: a tag delete flags only the linked video and the one whose indexed genres name the tag; a deny-list add flags only the video whose genres hold the term, matched by the tag name key so a differently spaced term still matches, and two spellings of one key in one video flag it once; denying a tag's alias flags the video whose genres hold that tag's name, which is how the union stores a raw value spelled as the alias; an un-deny, deleting an ignored tag and a tag edit flag every active video; no mark takes a missing or trashed video (`TestTagCompletenessMarks_NarrowedToAffectedActiveVideos`). Mutation-checked: the interleave test fails on the whole-drain lock, the concurrent test fails without the still-dirty filter, and the marks test fails without migration 0081. Measured on a 3,583-video stress fixture: a tag delete flags 2 videos instead of 3,583, the next owner list falls from 3.46 s to 24 ms, and a delete during a whole-library drain waits 0.70 s instead of 3.14 s | 100% |
| **Completeness store — repo** (F65/HOLODEX-412, ADR-099 D3/D4, `internal/repo/completeness_test.go`) | Integration | `DrainCompleteness` hands each dirty `(type, ids)` chunk to the compute callback under `writeMu`, stores the missing facets that come back, clears the flags, and an id compute does not return loses its rows — while `StoreCompleteness` (the detail self-heal) rewrites the rows but **never** touches the dirty flag (`TestDrainCompleteness_StoresComputedAndClearsUnscored`); `NamedListFilter`'s missing-facet predicate and id restriction compose with the people list's active-video join (`TestListPeopleFiltered_MissingFacetAndIDs`); a retired Completeness sort key is not a valid sort and reads as the default on every list (`TestValidSortMatchesOrderBy`, F90 §44.3 Q3) | ~90% |
| **Completeness store — list surfaces** (F65/HOLODEX-412, ADR-099 D3–D4; F90 P0-6, `internal/api/completeness_store_test.go`) | Integration (HTTP) | No list item carries `completeness` for anyone; a retired Completeness sort in a link reads as the default order with 200 for the owner and a visitor on all three lists; the ring's `GET /{media}/{id}/completeness` is gone; the detail `completeness` object carries `facets` and no `score`, `extras` or `actionability` (`TestCompletenessScoreIsRetired`, §44 Q3/A8); an input-table write (a provider poster) leaves the stored missing set on the next owner read with no restart — trigger → dirty → drain (`TestListMedia_StoreRecomputesAfterMutation`); a corrupted stored missing set is rewritten by one detail view (`TestGetMedia_SelfHealsStoredCompleteness`); `GET /completeness/facets?entity_type=person` counts come from the missing rows with the band as `criticality` and never offer an optional facet (`TestCompletenessFacets_FromStore`); a visitor read never drains (`TestListMedia_VisitorReadNeverDrains`) | ~90% |
| **Person hover card** (F68/HOLODEX-431, spec R1–R8 + RD1–RD12, `internal/api/person_card_test.go`, `web/src/lib/components/entity/hoverCard.test.ts` (moved from `person/personCard.test.ts` by F94)) | Integration (HTTP) + Vitest + live `[agent]` | **Endpoint (R5):** `GET /people/{id}/card` on `personDerivedServer`'s pinned clock — `age` is the resolver's derived row (36 for 1990-03-14 at 2026-07-08, never a client subtraction), `nationality` the resolved values, `video_count` from `GetPerson`, `ref` = `person:{id}`; a visitor's card has **no** `completeness` key and no `display_name` when no name decision stands; the owner's carries the ring bands; unknown id 404 (`TestPersonCard`); a person with no birthdate/aliases/links/headshot omits every one of those keys rather than nulling them, and `film_count` is 0 with films disabled (`TestPersonCard_SparseOmitsKeys`). The card reuses `personResolve`, so no new resolve code is under test — the profile's own age/nationality tests cover it. **Placement (R3/RD10, pure):** `placeCard` opens below-start with room, flips above only when the card cannot fit below *and* above has more room, clamps x by the overshoot past the 16 px gutter — the OQ1 probe's numbers pinned verbatim (trigger at 120, 288 wide, 400 px viewport → −24) — never past the left gutter, and counts the 6 px gap in the fit test (6 cases). **Component contract — live `[agent]` on the films testbed 2026-09-20 (no component harness):** nothing opens before 250 ms and the card is there after; leaving closes after 150 ms, re-entering within the grace keeps it; entering a second chip swaps the card (one open, app-wide); Escape closes and returns focus to the link; keyboard focus opens at once (requires `document.hasFocus()` — the pane needs a real click first) with `aria-describedby` set on the consumer's own `<a>`; Tab order inside the card is header → ring → Videos → Films → provider badge; focus leaving the wrapper closes it; a right-column Cast tile's card is clamped (`translateX(−135.8px)`, right edge 1264 at 1280) with no horizontal scroll; two hovers of one person issue one `/card` request; the ring press inside the card fires `refresh-all` → `completeness` → `/card` and the card stays open; the `/search` page rows keep `role="option"` + roving tabindex under the wrapper while the header dropdown mounts zero chips; the visitor's card opens without a ring; under `pointer: coarse` neither hover nor focus mounts a card and the link navigates; three skins resolve the card to their own `--surface/--rule/--accent/--radius`. **Not exercised live:** the film page's billed-absent chips — the testbed's films have no billed-but-absent cast (film enrichment needs review there); same wrapper as the shelf title, left to the human pass on the real library. **Geometry harness rungs (HOLODEX-439, §12.4):** `person-card-no-page-overflow` and `person-card-inside-gutter` open the card under the `person-card-open` preparation on the right-most People tile of the `people >= 25` media pages and assert no horizontal page scroll and a ≥ 16 px right gutter — mutation-tested (clamp removed → all cells fail). The flip-above half (card below a bottom-edge trigger) stays a live check | ~90% of the backend + placement; clamp + no-scroll by harness rung, rest by live check |
| **Provider-link badge projection** (HOLODEX-266, ADR-083, `internal/api/external_links_test.go`) | Integration | `externalLinksForEntity` (the HTTP-layer projection both `getPerson` and `getStudio` call) and `Service.BuildProviderLink`/`verifiedClient`'s link-template persistence are exercised together against a fake HTTP provider, since `persistLinkTemplates` only fires as a side effect of a real provider action (`Resolve`) — a direct repo write would skip the D2 wiring under test. `TestExternalLinks_MultiBadge`: two distinct namespaced ids attached to the same person (via two `ReconcileVideoPeople` calls, additive across namespaces per `attachExternalID`'s `INSERT OR IGNORE`) round-trip as **two** independently namespace-split, labeled, resolved badges (ADR-083 D3, "one badge per stored id, 0..N"). `TestExternalLinks_Studio` mirrors this on the studio wiring with a **mixed** resolved+degraded pair, proving both `externalLinksForEntity` call sites share one projection. `TestExternalLinks_TemplateMismatch` table-drives the degraded state (ADR-083 D2): no `link_templates` declared, a template declared for a different namespace, for a different entity kind, and enrichment disabled entirely (`h.enrich == nil`) — all four yield a **label-only** badge (`url` key omitted, not empty-string or an error), never a broken link. `TestExternalLinks_MalformedIDSkipped` proves a stored external id without a `namespace:id` separator (the column has no format constraint) is silently dropped from the response, not surfaced as a partial/broken entry. `TestExternalLinks_Film` (HOLODEX-393, F63 P0-6) is the third call site on the same projection: a film created via `CreateFilm` with `tmdb:`/`imdb:` ids attached through `AttachExternalID` (the write `Service.Enrich`'s identity step uses) renders a linked `tmdb` pill from a `film`-kind template and a label-only `imdb` pill, and a film with no ids projects no entries — the person/studio `null` contract the page's `?? []` already tolerates, so the year line stays byte-identical. `TestExternalLinks_Video` (HOLODEX-394, F63 P0-7, ADR-098 D4) is the fourth call site and the only one **off** `entity_external_ids`: `externalLinksForVideo` reads the resolver's winning `external_provider_id` (the env now wires a mapping store with `fake:external_provider_id, file:ExternalId` sources so `getMedia` actually resolves it) and runs the same `ProviderLink` precedence keyed on that value's namespace — table-driven over a provider value with a `video` template (linked), a provider value with only its own stored `_source_url` (linked to the stored page, via `SourceURLsFromRows` over the rows `getMedia` already fetched), a stored page under a **foreign** namespace (degraded — RD3 holds on video too), and a file-layer `imdb:` winner with no template (degraded); a video with no value projects `null`, so the header meta row stays byte-identical. **HOLODEX-424 (spec P0-7b)** widens the same table to the second input, the provider match stamped on the video's enrichment rows (`match` column, `want` is now a namespace→url map so cardinality is asserted, not assumed): match only with no field value (linked through the `video` template), match + foreign-namespace file tag (**two** pills), match in the file tag's namespace (one pill, keyed on the resolved value — first wins), match with neither template nor `_source_url` (degraded, never dropped), extraction-style rows with `ExternalID == ""` (`null`), and a **re-match** case that backdates the first match's rows and re-upserts under a new id with a smaller payload — the pill must follow the newest row, not the alphabetically-first leftover (`ORDER BY provider, field_key` would otherwise hand `backdrop_url`'s stale id the dedup). Mutation-checked: dropping the row loop fails three cases, replacing the newest-row rule with first-row-wins fails the re-match case | ~90% |
| **Locked curation-relink commit** (ADR-084, HOLODEX-277) | Integration | `SetCurationChecked`'s optional `commit func()` runs under the same `writeMu` lock as the curation write, immediately after it succeeds — closes a race where two concurrent edits to different person-typed fields (`actors`/`director`) on the same video could each pass `check()` before either's relink landed, then interleave their check-write-relink cycles so the second `ReconcileVideoPeople` full-replace silently dropped the first's link; `ReconcileVideoPeopleLocked` is the locked core `commit` calls directly (no locking of its own — callable only from inside a `SetCurationChecked` callback), `ReconcileVideoPeople` a thin locking wrapper for callers outside one. `TestCurationAPI_PeopleConcurrentDifferentFields_NoLostUpdate` (`internal/api/curation_concurrency_test.go`) runs 20 rounds of genuinely concurrent HTTP requests adding to `actors`+`director` on the same video, asserting both links survive `video_people` every round | ~90% |
| **Films entity — CRUD, attach/detach, scene numbering** (F56, HOLODEX-279, ADR-085) | Unit + Integration | `internal/repo/films_test.go`: `TestCreateFilm`/`TestListAndSearchFilms` (`UNIQUE(name, year)` identity, not a bare-name unique like `studios.name`); `TestAttachFilmVideoCollisions` — attaching at an already-taken scene number **rejects naming the current occupant**, no silent swap/auto-bump (RD5); `TestBulkAttachFilmVideos` — the film-side multi-select attach sequentially auto-numbers from a caller-supplied start; `TestFilmsForVideo` — a video's film memberships read back correctly for the video-side picker. `internal/api/films_test.go`: `TestFilmsDisabled_RoutesUnregistered` — `films_enabled=false` means the routes don't exist (404), not merely 403-gated (spec's "server-side and real" requirement); `TestCreateFilm_GetOrCreate`, `TestFilmVideoAttachDetach`, `TestFilmVideoSceneCollision` (HTTP-layer mirror of the repo collision test, asserting the 409 shape) | ~90% |
| **Films entity — baseline union-of-scenes** (F56 RD2, `internal/resolver/film_baseline_test.go`) | Unit | `filmBaseline` mirrors `studioBaseline`'s shape: `TestFilmBaseline_NilFilmIsEmptyBaseline` (no film → no baseline, not a panic or a zero-value struct); `TestFilmBaseline_NameResolvesFromRecord` (the film's own `name`/`year`/`description` feed the `record:` baseline directly, not derived from scenes); `TestFilmBaseline_RD6Additivity` — cast/tags are the **union** of the film's scenes' resolved values, set semantics (no double-counting a person credited on two scenes); `TestFilmBaseline_RecordBlankPinSuppressesProvider` — an owner-blanked record field stays blank even when a provider candidate exists, the same suppression semantics every other baseline source already honors | ~95% |
| **Films entity — resolver source injection, suspend, disambiguation** (F56 RD7, `internal/resolver/film_source_test.go` + `internal/api/film_injection_test.go` + `internal/api/film_links_test.go`) | Unit + Integration | `TestResolveDecided_FilmSourceWins` — a film registers as an ordinary namespaced `provider:film:<id>` competitor for `album`/`title` under the existing `field_source_decisions` precedence. **ADR-122 (HOLODEX-513) replaced "never auto-wins"** with tests for the new default. `TestResolveUndecided_SoleFilmBeatsFile` checks that a sole film wins over the `Album` tag with an implicit non-standing `provider:film:<id>` marker, and that it reports out of sync. `…SoleFilmMatchingFileIsInSync` covers the in-sync case. `…SeveralFilmsStayRecordFirst` checks that two films are ambiguous, so the file stands. `TestResolveDecided_FileDecisionBeatsSoleFilm` and `TestResolveUndecided_ManualAddBeatsSoleFilm` check that owner input still wins. `…DetachedFilmFallsBackToFile` covers detach. End to end, `TestFilmSourceInjection_LinkedFilmDecidesByDefault` checks the full-film title for an undecided video: it follows the film, then a canonical rename, then a film display-name decision, and falls back to the file tag on detach. HOLODEX-514 adds `TestFilmSourceInjection_TileTitleFollowsFilm`, which checks that a playlist tile shows the film's display spelling and shows the file title with `films_enabled` off. The browse injection was mutation-tested. It also adds `TestFilmVideoCandidatesNameOtherFilmByDisplaySpelling`, which checks that the picker's `already_attached` carries the display spelling; `TestResolveDecided_MultiFilmDisambiguatesByNamespace` — two films attached to the same video are two distinct sources, not a collision; `TestResolveDecided_FilmSourceSuspendedDropsField` — **the RD7/ADR-085 §5 suspend mechanism**: with `films_enabled=false` the candidate is never injected, so a decision pointing at it resolves via the pre-existing "decided source currently unmatched → falls back to file chip" path (the same edge case `field-source-of-truth-handoff.md` already documents) rather than a bespoke "unavailable" state — the decision row itself is untouched, so re-enabling restores it automatically without a resolve/relink cycle. `TestFilmSourceInjection_SceneVsFullFilm` — a scene file writes `album` only, a full-film file writes `title`+`album` (writeback eligibility keyed per-file, not per-film). `TestFilmVideosSurviveFullRelinkCycle` — **the single highest-risk invariant (spec P0-2)**: `film_videos` links are user assertions, never derived; a full `RelinkVideoEntity` pass (the same cycle that prunes derived `video_studios`/`video_people` links on an empty resolve) leaves every film attachment untouched, attached or not | ~90% |
| **Film-studio cascade — `decideStudioForVideo` extraction** (ADR-087 D1, HOLODEX-285, planned) | Unit + Integration | `decideStudioForVideo` is a pure extraction of `setFieldDecision`'s existing Studio branch (`internal/api/decisions.go:124-155`) — behavior must be **bit-for-bit unchanged** for the single-video path (spec P0-1's own acceptance criterion): the existing Studio-decision test suite (composite-key collision gate, `SetDecisionChecked`'s TOCTOU re-check, `relinkStudiosWithContext`) must pass unmodified against the extracted function, proving the refactor introduced no behavior drift; a new `TestDecideStudioForVideo_OverrideBypassesCollisionGate`/`_NoOverrideBlocksOnCollision` pair pins the `override` bool's effect directly on the extracted signature (the single-video handler still honors `body.Override`; the cascade below always passes `false`, since RD4's unconditional overwrite applies to a video's *prior decision*, not to this safety gate) | ~90% |
| **Film-studio cascade — `cascadeFilmStudio` + `VideoIDsForFilm` + endpoint** (ADR-087 D2/D3, HOLODEX-285, planned) | Integration | `TestCascadeFilmStudio_BestEffortPerVideo` — **the P0 invariant this feature exists to prove**: seed a film with 3 attached videos, force video 2 into a composite-key collision, assert videos 1 and 3 both land in `results` as `"enqueued"` with jobs in the shared batch while video 2 alone reports `"collision"` — the deliberate opposite of ADR-077's abort-on-first-error posture (line 191 above), so the test's own doc comment states why (a decision-set is a commit, not a read, per ADR-087 Forces) or a future reader could "fix" it into aborting. `TestCascadeFilmStudio_ValueReuseNoRecompute` — the writeback job's `Values` are exactly the `names` `decideStudioForVideo` returned, not a second read of the freshly-set decision. `TestCascadeFilmStudio_EmptyBatchWhenAllFail` — every video collides/errors → `batch_id == ""`, **zero** `EnqueueMany` calls (a nil write queue that would panic on any call, mirroring `TestSetTagWriteback`'s existing no-enqueue proof pattern at line 191). `TestCascadeFilmStudio_ZeroAttachedVideosIsCleanNoOp` — a film with no `film_videos` rows returns `{batch_id: "", results: []}`, not an error (ADR-087 Action Item 7's explicit ask). `TestVideoIDsForFilm` mirrors `VideoIDsForTag`'s existing shape (active/non-deleted only). `TestCascadeFilmStudioEndpoint_OwnerGated` — 401 without the owner token, matching every other `requireOwner` mutation in this table | ~90% |
| **`StudiosForVideos`/`FilmStudios` icon + video-count extension** (HOLODEX-290, [design handoff](design/studio-link-card-handoff.md), done) | Unit + Integration | `IconURL` is a computed serving URL (F51/ADR-079), not a stored column, so both queries widen their `SELECT` with a shared `studioActiveVideoCountSubquery` scanned into `Studio.VideoCount`, and populate `Studio.ImageVersions` via the existing `studioImageVersions`/`attachStudioImages` batch helpers; both API call sites (`internal/api/handlers.go`, `internal/api/films.go`) then call `setStudioImageURLs()` before serializing, converting `ImageVersions` into `IconURL` — no schema/migration change. `TestStudiosForVideos_IncludesIconAndCount`/`TestFilmStudios_IncludesIconAndCount` assert both fields round-trip for a studio with an icon and a nonzero count, **and** that a studio with no icon scans to a nil `ImageVersions`/empty `IconURL` rather than erroring or panicking; the count reflects live `video_studios`/film-scene participation at query time, not a stored/stale counter. **Shared-query regression guard**: `StudiosForVideos` is also called by `mergeEntity`'s writeback propagation (`internal/api/entity_identity.go:185`), which reads only `.Name` off each result — the widened `SELECT` must not change that call's behavior, proven by re-running the existing merge-writeback test suite unmodified against the widened query rather than only adding new icon/count-specific assertions | ~90% |
| **Provider aliases → the identity spine** (ADR-088 D1/D3, HOLODEX-306, planned) | Integration | Enriching a person whose provider payload carries `also_known_as` writes real `entity_aliases` rows with `source='tmdb'` — asserted through the enrich apply path against a fake provider (next to `TestServiceResolveEnrichClear`, `internal/enrich/enrich_test.go:202`), never by calling the repo helper directly, since the write exists only as a side effect of apply; `resolvePeopleCredits` (`internal/enrich/service.go:648`) is the existing precedent for a side-effecting write off a provider payload and the shape to copy. **The payoff assertion is a pair, and both halves must hold or the collapse shipped the old bug in a new place**: after enrich, (a) `r.Search` surfaces the person by the provider name (the `TestSearchMatchesAlias` route, `internal/repo/aliases_test.go:230`) and (b) a file tagged with that name links to the **existing** person rather than creating a second one (the `TestScanResolvesAliasToCanonical` route, `:316`) — both existing tests already prove the spine does this for an owner-typed alias, so the new test's whole job is proving a provider-authored row is *the same kind of row*. Re-enrich is idempotent (`INSERT OR IGNORE` on the generated `alias_key` — N runs, same row ids; `entity_aliases` has no `created_at`, so row identity is the id); the entity's own `nameKey` is skipped, so a provider echoing the canonical name never self-aliases; a value trimming to empty or over the 200-char cap is dropped, not stored. **Spec RD6's near-duplicate filter is table-driven and its narrowness is the assertion**: against a canonical `Hayao Miyazaki`, the candidates `Hayao-Miyazaki` and `Hayao  Miyazaki` are dropped while `H. Miyazaki`, `Miyazaki, Hayao`, and `宮崎駿` are all **kept** — the false-positive half matters more than the true-positive half, since an over-eager filter silently costs the entity reach. The filter is computed in Go at import time and must never touch the stored `alias_key` (a generated column, `lower(trim(alias))`); a test asserting the two folds stay distinct guards the F43 uniqueness semantics this spec explicitly does not reopen. Spec RD5: a second enrich whose payload **omits** a previously supplied AKA leaves that row in place — provider input is additive, and only the owner or a merge removes an alias. Studio parity in the same test — `entity_aliases` is polymorphic and `AliasPanel` is reused verbatim, so a person-only test leaves half the shipped surface unproven. **Two existing tests must be rewritten, not merely kept green**, and their edits are the D1 regression guard: `TestEnrichmentShadowStore` (`internal/repo/enrichment_test.go:13`) currently seeds `fields = {"aliases": [...]}` and asserts the multi-value split, and `TestPersonFields_Synthesis` (`internal/api/person_fields_test.go:12`) asserts `aliases` is the person's merge field — after D1 neither statement is true, and `resolved[]` must carry no `aliases` entry at all | ~90% |
| **Alias suppression durability** (ADR-088 D4, HOLODEX-306, planned) | Integration | Deleting a provider-sourced alias writes an `entity_alias_suppressions` row and a **second full enrich pass does not resurrect it** — the user-trust invariant the table exists for, asserted across a real re-apply rather than by unit-testing the skip predicate. This is the single-store analogue of `TestResolve_SuppressSurvivesReenrich` (`internal/resolver/resolver_test.go:331`), which proves the same guarantee for the merge-field curation path being retired; the new test should say so, or a reader will assume one supersedes the other by accident. Three deliberate asymmetries, each asserted so a later reader cannot "fix" them: deleting an **owner-authored** alias (`source=''`) writes **no** suppression (nothing would re-add it); suppression is keyed `(entity_type, entity_id, alias_key)`, so suppressing a name on person 12 leaves person 40 free to receive or add it; and an owner **manually re-typing** a suppressed name succeeds, creating an owner row alongside the standing suppression — the suppression gates the enrich path only, never the owner | ~95% |
| **Provider-alias collision → review queue** (ADR-088 D5, HOLODEX-306, planned) | Integration | A provider name whose `alias_key` is already held by **another** entity cannot be inserted (`UNIQUE (entity_type, alias_key)`, ADR-061 RD1). Enrich **skips it and still succeeds** — asserted by checking the person's bio/birthdate/photo all landed in the same run, since the real failure mode is one awkward AKA costing an entity its entire enrichment — and inserts the pair into the existing `identity_review_queue` with `variation='provider-alias'` (still written, but **no longer listed** by the Duplicates queue since ADR-108 — see §18), `id_lo`/`id_hi` ordered so the same pair reached from either direction is one row, not two. The alias is **absent** from the enriching entity afterwards; no code path merges the two entities (extends F43's "near-miss never auto-merges" to a second, non-owner-initiated candidate source). A candidate colliding with the **same** entity's existing alias is a plain no-op — no queue row, no error — asserted alongside, so the two collision shapes can never be conflated. The skipped set surfaces on the person and studio detail reads as `skipped_aliases`, **derived from the queue rather than stored per-entity, and returned to the DENIED side only**. The queue row is a pair and reads from both ends, but the panel's sentence ("<name> already belongs to another {noun}") is only true for the entity that was *refused* the name — on the entity that owns it, the same line asserts the opposite of the truth. The side is not stored, so it is derived: the row belongs to the caller when the **other** entity holds `detail`, by canonical name or as an alias, the same two routes `entityConflict` walks. Phrasing it as "the other side holds it" rather than "this side does not" also makes a stale pair silent on both pages once the holder frees the name. `TestSkippedAliasesForEntity` covers both holder routes, the denied side, the holder's silence, and the stale-pair case and that resolving the pair clears the line with no extra bookkeeping, and that a near-miss pair with no `detail` never leaks into it. `TestPersonDetail_AliasSourceAndSkipped` covers the HTTP shape and the owner gate: for a visitor the key is **absent**, not null or empty, so a visitor never learns a collision exists. `TestAliasSourceRoundTrips` pins `source` on both the per-entity and the batch alias read, which are separate SELECTs that could otherwise drift — a dropped `Scan` target would make every provider alias look owner-typed and the badge would simply never render. **A guard the plan missed and the implementation added**: `FlagNearMiss` consults `entity_keep_separate` before queueing, and a provider-alias collision must too — otherwise every re-enrich re-proposes a pair the owner already dismissed, which is F43 RD5's "a kept-separate pair never nags" violated by a source that repeats on a schedule rather than on an owner action (`TestProviderAliasCollisionRespectsKeepSeparate`; the pair is still *skipped*, just not re-queued). **Delivered** as `internal/repo/provider_aliases_test.go` — `TestApplyProviderAliases_{LiveOnArrival,Filters,AdditiveAndIdempotent,Studio,UnknownEntity}`, `TestProviderAlias{SuppressionIsDurable,CollisionQueuesReview,CollisionRespectsKeepSeparate}` — plus `TestEnrich{WritesProviderAliasesToSpine,SurvivesAliasWriteFailure}` (`internal/enrich/enrich_test.go`) for the wiring and its best-effort posture | ~90% |
| **Films on the identity spine — composite key** (ADR-096 D3, F60 RD4/RD5, HOLODEX-376) | Unit + Integration | Film identity is `(lower(trim(name)), year)`, not the name: two same-title films under different years are two rows (`ux_films_namekey` rejects only a same-title **and** same-year duplicate, folded case/whitespace). `CreateFilm` is the one film resolve path (films are never scanner-created) and its routing is the assertion: a title matching another film's canonical name or alias routes there **only** when the year matches, or when no year is given and exactly one film answers to the title; a disagreeing year, or two same-title films and no year, creates a new film and queues a non-fuzzy `same-title` review pair with every same-title film — never a silent fold, and never for a kept-separate pair. A rename onto a same-title/other-year title is free (composite key) but queues the same pair; onto the same title **and** year it is `ErrNameTaken` naming the occupant; a rename keeps the old title as an alias and leaves the year untouched. `DELETE FROM films` clears aliases, suppressions, keep-separate and queue rows (trigger). Provider alternative titles land as `source='provider'` aliases through the same `ApplyProviderAliases` path, with a same-title collision skipped and queued rather than attached. Film merge moves every scene link — a scene number the survivor already uses falls to NULL, never a dropped membership — plus cast roles and the loser's title as an alias. Film refs carry `year` on review pairs and near-miss so two "Dune"s read apart. **Delivered** as `internal/repo/film_identity_test.go` (`TestFilm{CompositeKey,AliasRoutingByYear,AmbiguousNoYearQueues,DeleteCleansSpine}`, `TestRenameFilmKeepsOldTitleAsAlias`, `TestApplyProviderAliases_Film`, `TestMergeFilms`) + `internal/api/film_identity_test.go` (routes under the films gate, 401/409-with-year, merge, dismiss) + `TestBuildMovieEnrichResponse_FilmAliases` (sidecar) | ~90% |
| **Edition as a resolved video field** (ADR-096 D4, F60 RD6–RD8/RD11/RD12, HOLODEX-377) | Unit + Integration | Edition is a file fact on the ordinary resolver: the container tag is the baseline, the F48 filename marker the only candidate, custom the override — no edition-specific resolver code, which the resolver test proves by declaring the field with `stubField` alone. The parser **lifts** the strict Plex `{edition-<text>}` marker out of the stem before pattern matching (RD7): a marked file still matches the library's `^…$` patterns, the marker alone is a match when none fit, text is trimmed with case kept, an empty marker yields nothing, and loose forms (`- Final Cut`) are never parsed. `edition` is `TierHigh`, so a lone filename value (0.30 + 0.50) clears the auto-apply threshold under the existing flag and a tag conflict never does. The write keys are the RD8 evidence pinned as a test: an edition written through `writeback.Write` on a generated MKV **and** MP4 reads back through the scanner's own extractor as bare `Edition` (integration-tagged, skips without ffmpeg/exiftool); `TestExampleMappingCoversWriteTargets` fails if the example ever drops the `Edition` read-back source (ADR-093). The film detail stamps `edition` on full-film rows only, through the same pure resolver as the media page, and `FacetScore.Curatable` is true for plain-text replace fields alone so the media page's deep-linked empty row is never synthesised for an image, long-text or merge field. `edition` is `CriticalityOptional`: the facet is listed (tier, label, `Curatable`) but adds nothing to the weight sum, the missing count, actionability or the remediation queue — a library where most files have no edition must not read as incomplete. **Delivered** as `TestMatchFirst_EditionMarker`, `TestAutoApplyThreshold` (+edition), `TestResolve_Edition_TagBeatsFilename`, `TestMapExiftoolMatroskaLangSuffix` (+`Edition-und`), `TestEditionRoundTrip_BothContainers` (`-tags integration`), `TestGetFilm_FullFilmCarriesEdition`, `TestComplete_CuratableIsPlainTextReplaceOnly`, `TestComplete_OptionalFacetListedNeverScored`. Live-QA'd: filename → candidate → film pill; `+ Set edition` → landing expanded → Custom → decision → pill; `WritebackFormDialog` lists Edition; three skins; visitor sees pills, no link | ~90% |
| **Multi-value genre writeback round trip** (HOLODEX-464) | Unit + Integration | A container genre tag is **one comma-delimited string**, and every writeback backend writes that shape through the shared `fileValue` (`internal/writeback/writeback.go`). exiftool keeps only the **last** of repeated `-QuickTime:Genre=` assignments, so the old one-value-per-assignment write cut every MP4 to its last tag, and the next rescan then dropped the file-sourced tags from the video. `TestGenreRoundTrip_MultiValue` (`internal/writeback/genre_integration_test.go`, `-tags integration`) writes 3 tags over a seeded `Horror, Thriller` on MKV and MP4 and asserts the scanner's own extractor reads back exactly those 3, which proves both the shape and the replace. It fails on MP4 without the fix. `TestMergeTagsXML` pins the mkvpropedit path to one comma-joined `<Simple>` per field. |
| **The file tag contract — a genres writeback makes every tag key match the UI** (ADR-110, HOLODEX-465/466) | Unit + Integration | **Worker** (`internal/writequeue/tagkey_filter_test.go`, file reads faked via `SetFileReaders`): a genres job filters the file's extra tag keys to the written set. Keywords `Drama, Heist` becomes `Drama`; Category `Heist` becomes a **delete**; a case-only match is left unwritten; an **alias** of a written tag is kept; an empty genres set deletes Genre; a Genre delete with nothing on file writes **nothing** (no Matroska remux); a **revert** isn't filtered; a forged `tagkey:System:FileName` never reaches the writer. `TestTagKeyFilter_IgnoredFileTagSurvivesRescan` proves D4 by re-running `UpsertVideo` without the tag and asserting it's still attached; it fails when `PromoteIgnoredFileTags` is disabled. **API**: the raw-genres side drops ignored tags; a tag sync whose union is empty still enqueues a clearing job; a client `tagkey:` field is a 400. **Writer unit**: `ValidTagKeyName`, `FilterTagKeys`, delete validation, a mkvpropedit delete that empties a Tag emits no Tag. **Scanner unit**: `TestMapExiftoolListValuedTagKey` (a JSON-array Keywords is several tags, not `[Drama Heist]`). **Integration** (`genre_integration_test.go`, `-tags integration`, real ffmpeg + exiftool): the full filter round trip on MKV **and** MP4 (seeded by ffmpeg and exiftool respectively, since MP4 Keywords lands in the `Keys` group) reads back only the written set with Category gone; Genre delete; every `ExtraTagKeys` key is read as a tag by the scanner (this is what caught D7); an MP4 tagline with a comma adds no tags. |
| **Tag set writeback — the dialog's Tags row and on-file chip glyphs** (F72, ADR-111, HOLODEX-401) | Unit + API + live QA | **Repo** (`internal/repo/file_tags_test.go`): `UpsertVideo` records every extracted name as `videos.file_tags`, including a **denied** one (it is still on the file). An untagged file records `[]`, and a `NULL` row reads **unknown**, never "no tags". `TagIdentityKeys` makes a canonical name, a case variant and an alias one identity, and gives an unknown name its name key. The writer's `tagKeeper` now calls the same helper, so the existing `tagkey_filter_test.go` alias case covers the shared rule. **API** (`internal/api/tag_set_sync_test.go`, real repo): with the file holding `Drama, Noir, heist, Sci-Fi`, `crime` attached, and `noir` set to writeback-off, the genres row reports per-item `on_file` and `file_only: [Noir]` (file spelling). `Sci-Fi`, an alias, is on the file and is **not** a drop. `in_sync` is false, and every `video.tags[i]` carries the right `written`/`on_file` pair. A matching set reads `in_sync: true`. With every tag ignored, the row **survives** an empty write set, since that write clears Genre. **SPA unit** (`web/src/lib/tagSetRow.test.ts`): the tag set row writes on open when lagging **or unknown**, never when matching, and never without a write target. It counts in the header only when known to differ. `tagSetDiff` splits the chips. **Live QA** (2026-09-27, `backend-amv`, a real MP4): unknown before a re-extract, known after. The dialog showed on file / will add / will drop, then Write → exiftool read `Genre: action, heist`, and the row read `=` and the ignored tag's chip showed file-slash. Glyph and suffix contrast was ≥ 4.5:1 in all three skins. Standing gap: no `-tags integration` test drives write → re-extract → `in_sync: true` end to end (the live QA did); the dialog has no component-test harness (HOLODEX-395). |
| **File-tags fill for unchanged pre-0054 files** (ADR-111 D1 follow-up, HOLODEX-468) | Unit | **Repo** (`TestStatByPathFileTagsKnown`): `StatByPath` reports `FileTagsKnown` true after an upsert (an untagged file records `[]`) and false once `file_tags` is `NULL`. **Scanner** (`TestUnknownFileTagsReextractedOnce`, fake repo): an unchanged file whose row has unknown file tags is re-extracted **once** and counted as updated. The next scan takes the fast path again, so the fill ends by itself. The fill skips the thumbnail and filename-extraction hooks, because the file is unchanged. The existing fast-path tests (`TestScanAddsSkipsAndRemoves`, `TestReactivatesUnchangedFile`) still pass unchanged, since an upserted row is always known. | ~95% |
| **Cast set writeback — the dialog's Actors row** (F72 P0-6–P0-9, HOLODEX-650) | Unit + API + Integration + live QA | **Repo** (`internal/repo/file_cast_test.go`): `UpsertVideo` records `videos.file_cast` from the `Artist` extra only (a `Cast` tag beside it is ignored), split and deduped; no Artist records `[]`; a `NULL` row reads unknown and makes `StatByPath` report the file sets unknown, so the scanner's one-time fill re-reads it. `PersonIdentityKeys` makes a canonical name, a case variant and an alias one person. **Guard** (`internal/writeback/cast_tag_test.go`): every container's `formatMap` actors target reads back as `metadata.CastTagKey`. **API** (`internal/api/cast_set_sync_test.go`, real repo, a mapping that reads only `file:Cast`): a matching cast is `in_sync: true`; adding Person Three and removing Person Two gives per-item `on_file`, `file_only: [Person Two]`, `in_sync: false`; an alias of Person One on the file is on file and not a drop; an empty Wc with Artist on file keeps the row; an unknown Fc omits all three. `writebackMedia` writes the server's Wc to `QuickTime:Artist`, not the client's stale list. Mutation-checked: dropping the stamp fails the API tests. **Worker** (`TestEmptyActorsDeletesCastTag`): an empty cast deletes `QuickTime:Artist`, and writes nothing on a file with no cast. **SPA unit** (`web/src/lib/castSetRow.test.ts`): the cast set row writes on open when lagging or unknown, never when matching or without a write target, counts toward `outOfSyncCount`, sends the whole cast, splits the chips like tags and uses the people nouns. **Integration** (`cast_integration_test.go`, `-tags integration`, real ffmpeg + exiftool, MKV and MP4): a written cast replaces the seeded one and reads back through `CastFromExtra`; a delete leaves no cast. **Live QA** (2026-12-04, stress fixture, `web-9600`): with a recorded file cast and two People adds, the Write button read "Write 1 change", the dialog showed on file / will add / will drop and the summary line, and Write enqueued the server's cast (the job failed on the fixture's fake path, as expected). **Visitor** (`TestGetMedia_CastSetSync_VisitorGetsNoMarkers`): a token-gated visitor read carries no `in_sync`, `file_only` or `on_file` on the actors row, since `file_only` names the people the owner removed; mutation-checked. Standing gaps: no end-to-end write → re-extract → `in_sync: true` through the API on a real file (the integration test covers the writer and reader halves); the queued handler's empty-cast enqueue is covered only by the worker test; a Matroska file with two language-tagged Artist tags is untested (HOLODEX-650 worklog). | — |
| **Media parts — `part` as a resolved video field** (HOLODEX-389, [spec](specs/media-parts.md) RD1–RD10, [design handoff](design/media-parts-handoff.md)) — **pre-implementation, target coverage; the edition row above is the template, and every test below is the edition test with the field swapped unless marked *new*** | Unit + Integration (+ Vitest for the one helper) | **Lifter (RD4)**: `liftEdition` generalises to lift both markers, each at most once, in either order; `TestMatchFirst_PartMarker` table-drives `{part-2}`/`{part-02}` → `"2"`, marker-only stem (no pattern fits, still a match carrying only `part`), `{edition-X} {part-2}` and `{part-2} {edition-X}` both yielding both keys, a marker inside a `^…$` pattern still matching, and the four rejected bodies (`{part-2of3}`, `{part-}`, `{part-two}`, `{part-0}`) **left in the stem** so the pattern fails (`wantOK:false`, no `part` key) — plus the mixed case `{edition-X} {part-2of3}` where edition lifts and the part literal stays and breaks the match, proving one bad marker never poisons the other. `TestMatchFirst_EditionMarker` runs **unmodified** as the regression guard on the generalisation. `part` joins `TestAutoApplyThreshold` at edition's tier; **found in build**: the analogy failed at the specificity step — `classifySpecificity` rated a one- or two-digit value *partial*, so a lone marker scored 0.55 and every `{part-N}` file queued a review row — fixed as a general rule (a bare integer is full specificity, `TestClassifySpecificity` +3 rows) and pinned at the routing level by `TestProcess_PartMarker_RoutesLikeEdition` (lone marker → `OutcomeAutoApplied`, no review row; tag conflict → `OutcomeQueued` naming both values); no `part` branch exists in `process.go`/`confidence.go` beyond the tier row. **Resolver (RD6)**: `TestResolve_Part_TagBeatsFilename` declares the field with `stubField("part", false, "PartNumber", "DiskNumber", "filename:part")` alone — tag wins with `file:PartNumber`, two candidates so both chips render, filename-only resolves the ordinal, a manual decision wins. **Extractor**: `TestMapExiftoolMatroskaLangSuffix` gains a `PartNumber-und` row (count 5→6); *new* per OQ1 (extractor recommended) a table over the leading-integer normalisation — `2 of 3`/`2/3` → `2`, bare `2` unchanged, empty stays empty, a non-numeric value passes through untouched — applied to both `PartNumber` and `DiskNumber` and to no other key. **Mapping loader (RD2/RD3, *new behaviour, no precedent* — `parseSources` validates nothing today)**: `TestLoadRejectsProviderPartSource` feeds an inline YAML with `tmdb:part` and asserts `mapping.Load` errors naming `part`; needs a registry-level "file-only" fact on the `part` `FieldDef`, not a string match on the canonical. `TestExampleMappingNoSharedFileSource` parses the shipped `.example` and asserts no `file:` key feeds two fields (RD3's invariant, so a future un-commenting of `episode` cannot silently reclaim `PartNumber`). **Writeback (RD5)**: `TestTagForField` gains `part` → `PART_NUMBER` (Matroska, WebM), `disk` (MP4), `!ok` for mp3/flac; `TestPartRoundTrip_BothContainers` (`-tags integration`, ffmpeg-synthesised samples, skips without tools) writes `"2"` and re-extracts to `PartNumber`/`DiskNumber` == bare `"2"` — the MP4 case is the ADR-093 `in_sync` claim, so it must assert the read-back is **not** `2 of 0`; `TestExampleMappingCoversWriteTargets` extends for free once both read-back keys are in the example. `TestMergeTagsXML` (foreign `PART_NUMBER` survives a Genre write) stays unmodified; *new* `TestMergeTagsXML_ReplacesPartNumber` proves a `part` write **replaces** the existing SimpleTag rather than appending a second — survival and replacement are different invariants. **Completeness (RD7)**: `part` joins `TestComplete_OptionalFacetListedNeverScored` and `TestComplete_CuratableIsPlainTextReplaceOnly` (true). **Payload (RD9, the load-bearing gap)**: `part` is a field on `model.Video` filled by one batch pass on the list path, so cards, `FilmVideo.Video` (scenes *and* full-film rows — unlike edition, which stamps full-film only, because the scenes grid renders `VideoCard`), and queue rows all inherit it. `applyBrowseTitles` passes `extra=nil` and only walks `Browse` fields — today's list path **cannot see a container-tag baseline**, so `TestListVideos_CarriesPart` seeds three videos whose only source is, respectively, a `PartNumber` extra-metadata row, a `filename`-namespace enrichment row, and a manual decision, and asserts each summary row's `part`; the **container-tag-only** case is the one that failed until the list path loaded the file layer — **delivered** as `partsFor`/`applyParts` (`internal/api/parts.go`): one pass per list through the real resolver over `ExtraMetadataForVideosByKey` (a key-scoped variant of the batch loader F55 already had) + `EnrichmentForVideosField` + the existing curation/decision batches, wired into browse, completeness sort, search, related shelves, person/tag/studio pages, film candidates, both queues, and the detail's `video` object; tests are `TestListMedia_CarriesPart`, `TestListSurfaces_CarryPart`, `TestGetMedia_VideoCarriesPart`, `TestGetFilm_CarriesPartOnScenesAndFullFilms`, `TestQueues_CarryPart`, `TestEnrichment_NeverWritesPart`. `TestGetFilm_FullFilmCarriesPart` mirrors edition's; `TestEnrichQueueEntities_VideoCarriesPart` and the extraction-review-row equivalent cover the handoff's "most likely to be forgotten" surface, with a no-part video omitting the key. **Triplet invariance (RD10)**: `TestApplyEnrichment_NeverWritesPart` seeds three videos with distinct tag parts, applies the same fake-provider candidate to all three where the fake's payload **includes** a `part: 9` key, and asserts the provider fields resolve identically while each video's resolved `part` is unchanged — the mapping has no provider source, so the shadow row is inert even if stored. **P1 tiebreak (OQ2, only if built)**: `TestListVideos_TitleSortTiebreakOnPart` inserts same-title videos in reverse part order and asserts ascending part under title-sort, with `v.id` order preserved when no part exists. **Frontend**: Vitest `partBadge.test.ts` — `partBadgeLabel(2)` → `Part 2`, `' 02 '` → `Part 02`, `'two'` → `Part two` (RD8 verbatim, no normalisation in the label). No component harness in `web/`, so the handoff's §2.2–2.4 "smoke" items (card badge inside the `<a>` with no `button` role, edition-before-part pill order, queue pill as `shrink-0` sibling of the truncating link) are **agent live QA**, not automated — run with the §3 computed-style checks (badge/duration rect disjointness at the 8- and 16-column tiers, Brutalist reel-counter clearance, 375px header wrap, ≥4.5:1 contrast) and §4 human items on all three skins; visitor sees every pill and no `#field-part` link or custom chip. **Human pass found two (2026-09-16)**: (1) the `#field-<canonical>` deep-link landing — F60's "+ Set edition" and the new "+ Set part" — had scrolled to a row inside the Metadata fold, collapsed at rest and `inert` while closed since HOLODEX-320, and SvelteKit runs no `afterNavigate` for a same-page hash change, so the page's own "same-page" branch was dead code; every DOM measurement had been fooled because the row exists while clipped — **the QA rule that came out of it: a landing assertion must check `elementFromPoint` hits the row and `document.activeElement` is the input, not that the row exists**; the landing now opens the fold, keys on `$page.url.hash`, opens the Custom input for an empty row and focuses it after SvelteKit's focus reset. (2) header search results carried no part — added to the row's `sub` slot. **Fixtures — two tools, two halves, delivered**: the stress seeder (`testdata/stressseed`, HOLODEX-342) has a `part` dimension (block 1000): rungs `00`/`01`/`02`/`12` seeded as the container tag only — the source the list path never used to load — under one shared title (`ownsTitle`), pinned by `TestPartRungsAreATripletOnOneTitle` (one `PartNumber` row per rung, none on `00`, exactly one title across the dimension, manifest `axes.video.part`) and a `part not mapped at all` refusal case; the seeder's `mappings.yaml` declares `part`. Four geometry-harness assertions (`part-badge-reaches-the-grid`, `part-badge-is-a-real-box` on `/?sort=title_asc`; `part-pill-beside-the-title`, `part-pill-holds-two-digits` on the manifest's part pages) pass across the 3 skins × 3 widths. **Narrowed from the plan**: the handoff's two-rect checks (badge vs duration, badge vs Brutalist reel counter) need a metric the probe does not have — per-element scalars only — so they stay hand-measured (worklog 2026-09-16) rather than pinned; and the source × value matrix was cut to the tag source, since the filename and decision sources are the API tests' job and the seeder has no scanner. The scanner half rides `testdata/demo/generate.mjs`: three "Live at the Observatory" items — two named `{part-N}` (an item `filename` override), one with only the `disc` atom (`-metadata disc=N`; ffmpeg's mov muxer maps `disc`, not `disk`) — scanned by a real backend to parts 1/2/3 with zero errors | ~90% |
| **Tagline and original language round-trip on MP4** (HOLODEX-336) | Integration | `TestLanguageAndTaglineRoundTrip_BothContainers` (`-tags integration`) writes each field through `writeback.Write` on a generated MKV **and** MP4 and reads it back through the scanner's own extractor: `original_language` under `Language` on both (MP4 now writes `XMP-dc:Language`; the old `QuickTime:MediaLanguage` is undefined in exiftool and the MP4 case failed with that error before the fix), `tagline` under `Subtitle` (Matroska) and `Description` (MP4), and neither as content tags. Both exemptions are gone from `UnreadableWriteTargets`, so `TestExampleMappingCoversWriteTargets` now holds the example's new `Subtitle`/`Description`/`Language` sources to the write targets. Green locally and in the production image (ffmpeg 7.1, exiftool 13.25) | ~95% |
| **Display name as a decision on `name`** (ADR-096 D5, F60 RD9/RD10, HOLODEX-378) | Unit + Integration | A decision on `name` is display-only: the three `name` guards are gone and the resolver honours the row with no new code, so the tests pin the *invariants* rather than the mechanism. Person/Studio/Film: a provider or manual decision changes `resolved[name].values[0]` and nothing else — the canonical column and the detail payload's `person.name`/`film.name` stay canonical, and clearing (or confirming `record`) returns the resolved value to canonical. Search matches canonical, display and alias spellings, and its rows carry `display_name` **beside** a canonical `name` (the pickers read the same endpoint and send `name` back for linking); after a clear the display spelling no longer matches and `display_name` is omitted. `repo.DisplayNames` is a narrow SQL mirror of the resolver's decided-replace rule, tested on its own edge cases — manual literal (trimmed), the decided provider's spelling and no other provider's, a decided provider with no stored spelling omitted (the resolver drops the row → canonical), a `file` decision omitted, and film read under the sidecar's `title` key — and pinned to the resolved payload by the API search test. Writeback: a person's display decision never reaches a file — the video's resolved `actors` still carries the canonical spelling and the captured tag write receives it. Film `name` sources are the record baseline first, then one `<provider>:title` per provider (the ADR-089 D3 guard retargeted: it now asserts the shape, since D5 admits the provider spelling as a display candidate while the column stays unwritten). **Delivered** as `TestPersonNameDisplayDecision`, `TestWriteback_PersonDisplayNameNeverReachesFile`, `TestDisplayNames` (repo), `TestFilmFields_NameSourcesAreBaselineThenProviderTitle`, and the flipped `TestFilmFieldDecision` / `TestPersonDecisionAPI_Validation` / `TestStudioDecisionAuth`. No component-test harness in `web/`, so the frontend contract — pencil prefills canonical (`NameEditControl editValue`), the "In files as" line only when resolved ≠ canonical and only for the owner (a visitor sees the heading alone), focus hand-off across the link↔badge swap, three skins, no overflow at 375px — was verified live (handoff QA 3.6) | ~85% |
| **Curation → alias promotion migration** (ADR-088 D6, HOLODEX-306, planned) | Integration | Reuses `openAt` (`internal/db/fold_test.go:19`) — migrate to N-1, seed pre-migration rows, migrate up, assert on transformed **data**. `TestMigration0022FoldsCaseDuplicates` (`:67`) is the directly copyable template and the only other migration test in the repo that asserts on data rather than schema shape. `metadata_curation` rows with `field_key='aliases'`: `add` actions become owner alias rows (`source=''`, `INSERT OR IGNORE`), `suppress` actions become `entity_alias_suppressions` rows, and the curation rows are then deleted — an owner who curated the old display-only row keeps the result, now searchable. **The failure the `INSERT OR IGNORE` guards, seeded explicitly**: a curated `add` whose value collides with an alias another entity already holds must not abort the migration and take the whole upgrade down with it — assert the migration completes and the colliding value is simply absent. Pre-existing `entity_aliases` rows take `source=''` from the column default with no `UPDATE`, and their id/alias pair is unchanged afterwards. `down` is exercised for schema reversibility only; promoted data is **not** un-promoted, which is documented in the migration rather than silently lossy. **Two things the implementation pass added that the plan had missed**, both now covered: (a) `entity_alias_suppressions` is polymorphic like `entity_aliases`, so no FK can express "a suppression never outlives its entity" — it needs the same three `AFTER DELETE` cleanup triggers 0022 gave aliases (`TestMigration0044SuppressionsDieWithTheirEntity`, asserting both the cleanup and its per-entity scoping); (b) those triggers live on `people`/`studios`/`tags`, **not** on the dropped table, so the `down` migration must `DROP TRIGGER` them explicitly or the next `DELETE FROM people` fails on a missing table — `TestMigration0044Down` deletes a person after migrating down, and that assertion was verified non-vacuous by removing the `DROP TRIGGER` lines and watching it fail. **Delivered** as `internal/db/migrations/0044_alias_source_and_suppressions.{up,down}.sql` + `internal/db/alias_collapse_test.go` | ~95% |
| **Registry removal + synthetic alias facet** (ADR-088 D1/D7, HOLODEX-306, planned) | Unit + Integration | Deleting the `aliases` `FieldDef` removes a `CriticalityNiceToHave` scored facet, so its replacement is asserted the way the existing asset facets are — `injectAssetFacet` (`internal/api/completeness.go:59`) is the seam, and the `TestCompletenessForStudios_BrandingImageInjection` / `TestCompletenessForPeople_PhotoInjection` / detail-endpoint / browse-filter quartet (lines 200–203 above) is the pattern to copy wholesale. The facet is synthesized by querying `entity_aliases` directly — the resolver never produces it — and is present for an entity with **≥1 alias of any source**, absent for one with none. Provenance must not leak into scoring: a person whose only aliases are provider-sourced scores identically to one who typed them (`source` is provenance, not privilege, D2). Guard on the denominator: removing a registry field changes every other facet's share of the weight sum, so pinned arithmetic is re-derived deliberately, never nudged until green — in the event it was `TestCompletenessForStudios_BrandingImageInjection` (3 facets → 4, so 33 → 25), since studio gains a facet it never had while person swaps one for another. **The row as planned was wrong about what "delete the FieldDef" achieves**, and the correction is the most valuable thing here: a stored `entity_enrichment` row does not vanish when its canonical is retired, it is **demoted**, and F39 auto-registration then renders the now non-canonical key as a display-only "Aliases" row — the second list surviving the collapse through a different door. Three further tests follow from that: the enrich path must stop storing the key (`TestServiceResolveEnrichClear` inverted to assert `aliases` is *absent* from resolved fields), the hardcoded `personFields` synthesis must stop emitting it (`TestPersonFields_Synthesis`, which also now asserts **no** synthesized field is `Multi` — a stray one would put the second list back), and a one-time backfill must promote-and-clear rows written before the upgrade (`TestPromoteEnrichmentAliases`, asserting the guards apply to old data, unrelated keys survive, and a second run is a no-op). **Delivered** as `TestCompleteness_AlternateNamesFacet` + `TestCompletenessForStudios_AlternateNamesFacet` (both assert the facet is blind to `source`, and that retired `aliases` is not *also* still scored — two facets for one concept would double-count the very duplication being removed) | ~95% |
| **Film cast lands film-level, never on the videos** (ADR-089 D1, HOLODEX-310, planned) | Integration | **The invariant this feature exists to prove, and the one a future refactor is most likely to break.** Seed a film with N attached videos, apply a provider cast, then assert every attached video's `video_people`, `field_source_decisions` **and** `file_writebacks` rows are byte-identical to their pre-apply state — not merely "no new person link", since the plausible wrong implementation reuses ADR-087's `cascadeFilmStudio` and would write decisions *and* enqueue writebacks. The test's doc comment must state why films deliberately diverge from ADR-087 here (cast is many-valued and per-scene; cascading it makes the union report back what the film wrote, destroying the coverage signal D2 depends on) or a reader will "fix" the asymmetry into consistency. Provenance round-trip: clearing the provider deletes that provider's `film_people_roles` rows and leaves owner-entered rows standing, mirroring every other cleared-field path. `film_people_roles` uses the `''` role sentinel migration 0043 inherited from 0037's lesson (line 40) — a provider cast credit with no role must land as `''`, never NULL, or the PK silently permits duplicates | ~95% |
| **Cast difference is a set operation on identity, not strings** (ADR-089 D2, HOLODEX-310, planned) | Unit + Integration | With a scene union of 10 and a billed list of 14 sharing 10 names, the detail payload carries 10 union entries and **4** difference entries — never 24, and never a name in both collections. The arithmetic is the assertion; a naive implementation returns both lists in full and the bug stays invisible until a real film renders. Difference is computed by **resolved person identity**, so an alias (`entity_aliases`, ADR-088) or a case variant of a union member is *not* reported missing — the false-positive half matters more than the true-positive half, since a phantom "missing" entry tells the owner their complete rip is incomplete. A billed name with **no** Person row at all is a genuine miss and must appear. Degenerate shapes asserted alongside so a later reader cannot conflate them: empty difference → the group is omitted, not rendered empty; empty union with credits present → the difference is the full billed list; no credits at all → no difference collection and no coverage counts in the payload | ~90% |
| **Year is a gated identity write** (ADR-089 D3, HOLODEX-311, done) | Unit + Integration | `films.year` is half `UNIQUE(name, year)` (migration 0043, films-entity RD8), so filling it from a provider's `release_date` is an identity change, not a field write. **Delivered** as `internal/api/film_year_test.go` + `film_year_internal_test.go`. `TestFilmEnrichApply_FillsYearFromReleaseDate` — a yearless film picks up the parsed year (the fake cans `2001-07-20`, so the assertion is on 2001, not on the string being copied). `TestFilmEnrichApply_NeverOverwritesAnExistingYear` — pins the fill-only rule against an owner-asserted year the provider disagrees with; without it, an overwrite would be a one-way door, since no prior value is stored to restore on clear. `TestFilmEnrichApply_YearCollisionWithheldAndNamed` — **the load-bearing test, and it asserts two things that must both hold**: both films' identity columns are unchanged and the occupant is named, *and* the provider's `description` still resolves. Asserting only the first would pass against an implementation that discarded the whole enrich — the exact over-reach ADR-089 D3 was amended to remove. `TestFillFilmYear` covers the repo states the HTTP path cannot reach: non-positive years are a no-op rather than a write of 0; a second fill is silently idempotent (so a refresh-all cannot flip a year); a same-name film collides only on the *taken* year and is free to take another. `TestFilmReleaseYear` fails closed on every unparseable shape — a garbage parse would claim `(name, <nonsense>)` as an identity, so `20-07-2001` and `0000-01-01` must yield 0, not a plausible-looking number. `TestFilmFields_NameHasNoProviderSource` pins the other half of the pair: `filmFields` synthesizes `name` from the baseline alone, and is handed a non-empty provider list so the assertion cannot pass vacuously — a future provider source appended there is an ungated rename and must fail here. **Non-vacuity verified** by deleting the collision guard and watching `TestFilmEnrichApply_YearCollisionWithheldAndNamed` and `TestFillFilmYear` both fail | ~95% |
| **`banner` in, `thumb` out** (ADR-089 D4, HOLODEX-312, planned) | Unit + Integration | `assetRoleFor("film", "banner")` and `("film", "backdrop")` both map to `model.FilmImageBanner`; `assetRoleFor("film", "thumb")` returns `ok == false` after the retirement, and `model.FilmImageThumb` no longer exists — a compile-time guarantee reinforced by a role-validator test rejecting `"thumb"`. **No migration**: `film_images.role` is `TEXT NOT NULL` with a descriptive comment, not a `CHECK`, so the test asserts a `banner` row inserts and round-trips against the *unchanged* 0043 schema — if someone later adds a `CHECK`, this test is where it surfaces. `UNIQUE (film_id, role, source)` already lets an uploaded and a provider-sourced banner coexist; asserted explicitly, since that asymmetry with the studio single-slot model (0043 lines 65-67) is deliberate and easy to "correct". Provider side: `buildMovieEnrichResponse` emits `{kind: "banner"}` from `det.BackdropPath` **only** for `entity_type == "film"` — a video enrichment must still emit no banner asset, or ADR-086's fields-vs-assets split for videos is silently reopened. The download passes the ADR-039 perimeter unchanged, asserted by pointing a fake provider's banner at a non-allowlisted host and confirming the enrich still succeeds with the poster and without the banner | ~90% |
| **Film banner landscape guard** (HOLODEX-386, [spec P0-10a](specs/film-provider-enrichment-ux.md), [design handoff](design/film-banner-landscape-guard-handoff.md)) | Unit + Integration | The guard is one predicate on the dimensions `personimage.Normalize` already returns, applied at both ingest doors, so the tests pin *where it sits* and *what it reports* rather than image decoding. `TestCheckRoleAspect` (`internal/filmimage`): portrait **and square** refused for the banner role, a 501×500 accepted (strictly wider than tall), the poster role accepts anything, and the typed error carries the dimensions. `TestSinkRefusesPortraitFilmBanner` (`internal/imagesink`): a portrait JPEG built at run time under `film`/`banner` returns `*filmimage.PortraitBannerError` and reaches **neither the repo nor disk** (asserted by an empty inserts slice and an empty dir — a guard that ran after the row write would pass a store-count assertion alone); a landscape banner and a portrait poster then both store. `TestEnrichRecordsRefusedFilmBanner` (`internal/enrich`): the recording sink refuses the banner role with the typed error; the run stays `success` with `Errors == 0` (a refusal is not a failure), the poster still stores, and the activity row reads `… · banner skipped: 1000×1500 is portrait, banner role requires landscape` with `Skipped == 1`; the same run with a landscape banner records no skip clause — the second half guards against the note leaking onto every run. `TestFilmImage_BannerRequiresLandscape` (`internal/api`): an 8×8 and a 10×15 upload to `banner` are 400 with `banner refused: <w>×<h> is portrait` in the body and no `ImageVersions[banner]`, then a 16×6 lands 201 and the same 8×8 still lands as a poster. The pre-existing happy path (`TestFilmImage_UploadServeDelete`) now uploads a landscape file for the banner — the first thing the guard broke, which is the evidence it is wired. **Not** in the ingest path, so untouched: the stress seeder (`testdata/stressseed`) writes its wrong-ratio film banner through `ReplaceFilmImageFile` directly, so its 2:3 rung still stages the frame-vs-source mismatch the geometry harness looks for | ~95% |
| **Alpha-preserving normalization** (HOLODEX-396, [ADR-097](architecture/archive/ADR-097-alpha-preserving-image-normalization.md)) | Unit + Integration | The change is one encoder decision at the ADR-038 gate plus an extension that is *derived* rather than stored, so the tests pin the decision and the derivation, not image codecs. `TestNormalizeKeepsTransparencyAsPNG` (`internal/personimage`): a transparent-white PNG with one opaque red pixel comes out as PNG with corner alpha 0 **and** the red pixel intact — the pixel assertion is what proves no background was painted in, the format check alone would not; `TestNormalizeTransparentDownscaleStaysPNG`: the same source through the downscale branch (which rebuilds pixels into a fresh RGBA) still lands as PNG, guarding the case where the alpha decision ran on the wrong image; `TestNormalizeJPEGFlattensTransparency`: the video-poster entry point still emits JPEG from the same transparent source; `TestNormalizeReencodesToJPEG` (pre-existing) now states its input is *opaque*, so an opaque PNG → JPEG is the unchanged baseline. `TestExt_FollowsBytes` + `TestStoreRemove_PNG` (`internal/entityimage`) and `TestStorePNG_ExtensionFollowsBytes` (`internal/providericon`): PNG-signature bytes land at `{id}.png`, `Find` resolves them, no `.jpg` sibling appears, `Remove` clears it and `Find` then reports `os.ErrNotExist` via `errors.Is` (the wrapped error is the contract — `os.IsNotExist` would not unwrap it, which the first draft of the tests found); the opaque round-trip keeps `.jpg` so every pre-ADR-097 file is provably still found. `TestStudioImage_TransparentLogoKeepsAlpha` (`internal/api`): the whole door — a transparent logo upload is 201, `GET` serves `Content-Type: image/png` with corner alpha 0 and the red pixel, delete is 204 and the slot 404s (the `.png` was actually removed). The pre-existing serve tests still assert `image/jpeg` for an opaque upload, so the header is proven to follow the file, not a constant | ~95% |
| **Person image width variants** (HOLODEX-332, [images.md](architecture/images.md) "Person image width variants", [spec](specs/people-images.md) "Image size per surface", planned) | Unit + Integration + Frontend | **Tier snapping** (table-driven, `internal/personimage`): each tier maps to itself; `w=1` → 160 and `w=161` → 320; `w=641`, `0`, negative and non-numeric → the original; no `w` → the original. **Variant generation**: a 1333×2000 opaque source at `w=320` yields a 320×480 JPEG (the tier is the width, so the height follows the ratio); a transparent PNG source yields a PNG with its alpha intact (the pixel assertion, as in the alpha-normalization row); a source already at or below the tier is served as the original and **no `-w` file appears on disk** (the no-upscale rule is asserted by the directory listing, not the response). **Cache**: a second request is served from the stored file — assert its mtime is unchanged, so a regenerate-every-time bug fails; N concurrent first requests leave exactly one whole, decodable file and no `.tmp`. **Lifecycle** (`internal/entityimage`): `Remove` clears every `-w{N}` sibling with the original; `Find` never resolves a `-w` file as the original. **Handler** (`internal/api`): both person routes honour `w` with the immutable headers; a placeholder role ignores `w`; a replaced slot's new `?v=` serves a fresh variant. **Frontend** (Vitest): `personImageURL` / `personGalleryImageURL` append `w` only when asked; `PersonImageFrame` emits a `srcset` over the three tiers plus the original, with the caller's `sizes`; banner, viewer and crop editor emit no `srcset`. **Live** (stress fixture through a `web*` dev server): at the densest People poster grid the network log shows `w=320` per card, and the banner fetches with no `w` | ~95% |
| **Owner year edit vs. provider year fill** (ADR-089 D3, HOLODEX-317, done) | Unit + Integration | `repo.SetFilmYear` and `repo.FillFilmYear` differ on exactly one axis — overwrite — and share the `(name, year)` probe. `TestSetFilmYear_OverwritesWhereFillDoesNot` pins **both halves in one test**, so a later consolidation of the two cannot quietly grant providers overwrite rights over owner-asserted identity. `TestSetFilmYearEndpoint` covers set, overwrite, a non-positive year as a 400 (the owner typed it, so it is a request error rather than the fill's silent no-op), an unchanged column after a rejected input, and 404 for a missing film. `TestSetFilmYearEndpoint_CollisionIsAConflictNotAnError` is the load-bearing one and its **status code is the assertion**: a clash must return `200 {conflict}` and carry no `year` key. `NameEditControl` routes a resolved conflict to its inline verdict card and a rejected promise to a red inline error, so a 409 here would silently restore the red-error presentation HOLODEX-317 exists to delete — a test asserting only "it failed" would have passed against exactly that regression | ~95% |
| **Film billed cast is the union's complement, and creates nobody** (ADR-089 D1/D2, HOLODEX-310, done) | Integration | **Delivered** as `internal/api/film_cast_test.go`. `TestFilmBilledCast_OnlyTheComplement` — a union of 2 against a billed list of 4 yields exactly the 2 absent, never all 4; the arithmetic IS the assertion, because the plausible wrong implementation returns the whole billed list and that bug is invisible until a real film renders. `_MatchesByIdentityNotString` — a case variant and an alias of a union member both count as COVERED, via `repo.LookupEntityIDByName` (canonical nameKey then alias). The false-positive direction is the one that matters: telling an owner their complete rip is incomplete is worse than omitting one genuinely missing name. It also pins that two spellings of one person are **one** billed credit, not two. `_LinksKnownPeopleAndCreatesNone` — a billed name already in the library carries its `person_id` so the chip links, an unknown name stays inert with no id, and **the people count is identical before and after the render**: the invariant D1 was amended for, since writing `film_people_roles` would have manufactured a Person per billed performer. `_DegenerateShapes` — no provider cast at all yields no group and a zero total (an unenriched film's Cast section is untouched); full coverage yields an empty difference with a non-zero total so the page can say "all N". **Non-vacuity verified** by disabling the coverage check: three of the four fail, each with its intended diagnostic | ~95% |

### Critical invariants (adversarial tests — break these and the app lies)
- **Precedence**: a track-level (30) `TITLE="Commentary"` must NEVER become the video title.
- **No stale cache**: after re-indexing a changed file, the next list/detail/facet read reflects new data.
- **Scan idempotency**: scanning the same tree twice yields identical records and zero duplicate cards.
- **Resolution tolerance**: 3456→4K+, 3455→FHD; exact boundary behavior is pinned.
- **Mapping precedence**: file with both `Publisher` and `Studio` resolves per `sources` list order.
- **Migration safety**: user-authored Phase 3 data (aliases, enrichment) survives an up-migration.
- **A merge survives re-scan**: the scanner *reads* `person_aliases` to route an extracted name to its canonical person but never *writes* the table; a full re-scan (rebuilding `people`/`video_people`) leaves aliases intact and re-links alias-named files to the canonical person — it must never re-create a merged-away duplicate. (Ties to migration safety; the scanner-writes-nothing half mirrors the enrichment shadow layer.)
- **Never auto-merge same-named people**: adding an alias that already names a *different* person returns a 409 for owner confirmation; no code path silently collapses two distinct person rows or silently routes a homonym's files.
- **Case/whitespace never forks identity** (F43/ADR-061): a per-entity `nameKey` is unique across canonical names **∪** aliases; `"fox"`/`"Fox"`, an edge-whitespace variant, and (tags only) an internal-whitespace variant all resolve to the **one** entity — a second can never be created at scan or in the editor. Per-entity scope is load-bearing: `"sci fi"`≡`"scifi"` for a **tag**, but `"Mary Jane"`≢`"MaryJane"` for a **person**.
- **A merge survives re-derivation** (F43/ADR-061 RD6 — the derived-link analogue of "merge survives re-scan"): merging B→A registers B's name as an alias, so the derivation reconcile re-routes B's resolved name to A on the next pass; a rescan / re-enrich / decision change **never resurrects** the merged-away entity. **Studio** proves it via `RelinkVideoStudios`; **person** joins it under ADR-072 (F40), which makes `video_people` derived via the generic `RelinkVideoEntity` and routes person names through the alias table at derivation time — so a person merge without the registered alias is undone exactly as a studio one would be. Break this and the derivation silently undoes every merge on a derived-link entity.
- **The identity backfill auto-folds only the provably-safe** (F43/RD10): the one-time pass merges the **pure-case hard pairs** (survivor = lower `id`, decisions/curation/enrichment **moved not dropped** where non-conflicting) and **never** auto-merges a fuzzy near-miss — near-misses only ever seed the review queue. Idempotent (second run = no-op); the unique-index build cannot fail on residual dupes because the fold precedes it.
- **A same-title film pair is surfaced, never folded** (F60/ADR-096 D3): the film key is composite, so "Superman II" 1980 and 2006 coexist; the only automatic routing of a title to an existing film is an exact year match or a year-less title that exactly one film answers to — every other same-title case creates and queues a `same-title` pair for the owner. The homonym rule for people, applied to a kind where homonyms are the normal case.
- **A multi-word tag carries its dashed spelling, never at the cost of a merge** (F43 RD13/P0-12, `tag_dashed_alias_test.go`): create (scan, owner, materialization — the one choke point) and rename add `science fiction` → `science-fiction` (whitespace runs → one dash; single-word and already-dashed names get none), and a later dashed file spelling routes to the same tag. A dashed spelling another tag holds is **skipped** and the pair queued, never merged; a blocked (deny-listed) spelling is skipped on create, rename and backfill, and blocking later leaves an existing alias (forward-only, HOLODEX-558). The one-time backfill is idempotent and honors a removal (suppression), and the automatic alias does not shield an orphan from the sweep. Tag names and aliases are stored with each whitespace run collapsed to one space (RD12) on create, rename and alias add, and migration 0061 collapses existing ones without touching any key (`collapse_tag_whitespace_test.go`).
- **A kept-separate pair never nags** (F43/RD5): once the owner dismisses a near-miss (or picks "keep separate"/"create anyway"), no scan-time flagging or detector pass re-proposes that pair — the negative decision is as durable as an alias.
- **Name-identity and provider-identity never cross** (F43/ADR-061 D5 × ADR-055): resolve is **id → name → create** — a provider-supplied record keys by `<namespace>:<id>` (name display-only), a file/owner-authored record keys by `nameKey`; neither path silently adopts the other's key.
- **A provider alias is a routing rule, not a label** (ADR-088 D3, HOLODEX-306): after enriching a person from a provider, that provider-supplied name must **both** find them in search **and** route a file tagged with it to them on the next scan. Either half passing alone is the pre-collapse bug wearing a new table — the entire point of the collapse is that an alias has one meaning regardless of who authored it, so the assertion is always the pair, never one side.
- **A deleted alias stays deleted** (ADR-088 D4): re-enrichment never resurrects a name the owner removed. The suppression is scoped per-entity precisely so it can do that without holding the globally-unique `alias_key` hostage — another entity must remain free to claim the same name.
- **Enrichment never fails, and never merges, on a name conflict** (ADR-088 D5): a provider name already held by another entity degrades to a skip plus an `identity_review_queue` row. *Enrich completing* is as load-bearing as the skip and must be asserted with it — one awkward AKA must never cost an entity its bio, birthdate, and photo.
- **Activity leaks no secrets**: `/admin/activity` and `/admin/activity/history` never serialize a filesystem path, env value, or token (incl. `job_runs.error_message`).
- **Gate is real and loud**: an owner-only route is unreachable without the token when `ADMIN_TOKEN` is set; when unset on a non-loopback bind, the server warns and flags it (never a silent open control surface).
- **Related never includes self**: `GET /media/{id}/related` must never return the current item in `person.items` or `tag.items` — the exclusion holds even when the item is the *only* sibling (→ empty `items:[]`, not itself). Selection (which person/tag is keyed) is fully deterministic; only the item *draw* is random, so tests pin the chosen key + membership and tolerate any order.
- **Enrichment never overwrites the file**: file-extracted first-class fields (title/people/tags/date) survive a re-scan even after a provider enriched the same canonical field, unless the owner explicitly ordered the provider ahead of `file:` (ADR-033 F22.3c). Shadow data is additive.
- **No outbound call without intent**: no provider HTTP request is issued except as a direct result of an owner-initiated enrich/resolve (no scheduler, no enrich-on-scan). Asserted by a fake provider whose call-count stays zero across a scan pass.
- **Soft-delete is orthogonal to disk presence** (F24/ADR-037): a soft-deleted item stays hidden across a re-scan of its still-present file — `deleted_at` is never cleared by the scanner, and the #26 reactivation fast-path can never resurrect it. The delete is undone only by an explicit `Restore`.
- **Disk and DB never desync on purge** (F24.8): a failed file unlink must leave the row soft-deleted (retried next sweep) — never a deleted row with a surviving file, nor a removed file with a live row. A *missing* file is the desired end state and finishes the row delete.
- **Enrichment can't be an SSRF vector**: core only ever connects to an allowlisted provider `base_url`; a `/resolve`/`/enrich` response cannot redirect it to another host, and no upstream API key is ever serialized into config dumps, logs, or the read-model.
- **A promoted key renders exactly once** (F44/ADR-062 FR3): promoting an auto-registered field materializes it as a `mapping.Field`, so `AutoRegisterFields` excludes it automatically — the field is either a display-only auto row **or** a curatable mapped row, never both. Break this and every promoted field doubles.
- **Promotion presentation is global; value curation is per-entity** (F44/ADR-062 D1): one `field_promotions` row shapes label/render/group/order for *every* entity of the type, while `field_source_decisions`/`metadata_curation` stay keyed by `(entity_id, field_key)` — a value pinned/added/suppressed on person A must never leak to person B, and a relabel on the shared row must apply to both.
- **De-/re-promote never loses curation** (F44/ADR-062 D-reversible): decisions/curation rows are keyed by `field_key`, independent of the promotion row, so `ClearPromotion` reverts the field to a display-only auto row **without touching** the shadow value or any prior decision/curation — which then re-apply verbatim on re-promotion. The delete is presentation-only.
- **Promotion outranks operator YAML but never the schema contract** (F44/ADR-062 D3): the in-app promotion is tier-0 (above `metadata-mappings.yaml`) **only** for a non-canonical key; a promotion can never target a canonical (`registry.IsKnown`) or `_`-prefixed key (⇒ 422), so tier-2 registry keys keep their contract and a promotion can't shadow `bio` or reach a reserved sidecar key.
- **Promotion is zero-impact when unused** (F44/ADR-062): with no `field_promotions` rows, resolved output and rendering are byte-identical to pre-F44 (the F39 baseline) — the golden no-op, on all three entities.
- **The resolver stays clock-free** (F45/ADR-063 AC-8): `internal/resolver/` reads **no** wall clock — `Derive` takes `now` as a parameter, injected at the `Handlers.now` edge. A grep guard fails the build on any `time.Now` in the package. Break this and ADR-051's determinism (and its test suite) silently rots; time-varying Age becomes wall-clock-flaky instead of a controllable test input.
- **A computed field is never adoptable** (F45/ADR-063 D3): a `computed:` row carries **nil** `Decision`/`Candidates` (so no SPA affordance, nothing to write) **and** the decision endpoint rejects a `Computed` canonical / `computed:` source with 400 — `computed` is deliberately absent from `Valid()`/`ForNamespace()`. Non-adoptability is structural *and* enforced at the API, never by convention alone.
- **Age and age-at-death are mutually exclusive** (F45/ADR-063 D4): the two formulas are one function branching on `deathdate` — a living person shows exactly `age`, a deceased person exactly `age_at_death`, **never both**. A change to either formula must preserve the "exactly one row" property.
- **Missing/unparseable input → no row, for everyone** (F45/spec D3): when a required input (`birthdate`, or `deathdate` for age-at-death) is absent or non-ISO, `computable=false` yields **no row** — no placeholder, no "—", no nudge — and owner and visitor payloads are **identical** (there is no owner-only branch on a computed row).
- **Compute-on-read, never stored** (F45/ADR-063): derived values touch **no** migration, column, or shadow row; Age is time-varying and must be recomputed live (a stored value would be stale the instant after it is written). Asserted by AC-2 — advancing the injected `now` increments Age with zero DB writes.
- **A dismissal is as durable as an acceptance** (F47/ADR-066 D2): once the owner records "None of these match" for `(entity, provider)`, that pair is excluded from queue/needs-review state and blocks `/resolve` from firing again until an explicit "Try again" clears it — no TTL, no background re-check, no code path silently re-prompts the same rejected candidates.
- **Auto-apply never invents a new confidence model** (F47/ADR-066 D1): the auto-apply trigger is the *existing* `>=0.85` "Strong match" cutoff (`EnrichPicker.matchLabel`, unchanged) applied only when **exactly one** candidate clears it — any ambiguity (2+ strong, or only possible/weak) still stops at the owner. `confidence` stays provider-native and non-normalized; no per-field weighting is introduced.
- **Refresh never re-searches** (F47/ADR-066 RD7/RD8): once a provider is linked (a stored `external_id` exists), Refresh/Refresh-all call `apply()` directly — asserted by a fake provider's `/resolve` call-count staying zero across a refresh of an already-linked entity.
- **Extraction auto-apply never bypasses the exact-match gate** (F48/ADR-067 D1): for People/Studio/Movie, a candidate's aggregate score crossing its tier's threshold is necessary but not sufficient — the entity-resolution component must have come from an exact loose-key match (F43), never the Jaro-Winkler advisory tier. A fuzzy match that would otherwise clear the aggregate threshold still routes to review; the suggested candidate it produces is display-only until the owner clicks. Break this and a filename typo ("Al Smith") can silently merge onto an unrelated existing person ("Alice Smith").
- **A manual edit is a one-time-import boundary for extraction** (F48/ADR-067, spec "Manual-edit precedence"): once a field carries a `manual:` source (F30), a later extraction that disagrees always queues for review, never auto-applies over it — extraction treats a prior manual edit as the owner having already made the call, the same precedence F36's decision short-circuit already gives a `manual` decision elsewhere.
- **A revert is byte-for-byte, and revertible itself** (F48.9/ADR-067 §2): reverting a completed batch restores every snapshotted field to its exact pre-write value (asserted against `file_writeback_snapshots.prior_value`, not a re-derived guess) — and the revert is itself a normal, re-snapshotted writeback job, so a bad revert can be undone the same way a bad extraction batch can.
- **Merge propagation never touches the filename** (F48.8e, spec Non-Goals): a Person/Studio merge rewrites only the embedded tag on affected files; the on-disk filename is untouched until the separate, not-yet-built rename-schema feature ([HOLODEX-192](https://whoiskevinrich.atlassian.net/browse/HOLODEX-192)) ships — a merge test asserting a changed *path* would be testing the wrong feature.
- **A person rename reaches the file, role by role** (F48.8f, HOLODEX-551): renaming a person enqueues one batch rewriting each linked video's person-typed field with the new canonical name, co-credits kept, and a field carries only its own role (a co-credited director never lands in the cast tag). `TestRenameEndpoint_PropagatesWritebackToLinkedVideos` asserts it through the HTTP handler and a real queue, and `TestStudioRenameEndpoint_PropagatesWritebackToLinkedVideos` covers the Studio tag the same way (F48.8g, HOLODEX-553). Person merge rides the same role-aware builder (F48.8a, HOLODEX-552): `TestMergeEndpoint_PropagatesWritebackToAffectedVideos` asserts that a co-credited director stays out of the survivor's cast tag. The Writeback dialog never writes multi-valued fields, so a test that drives the rename through the dialog is testing a path that doesn't exist.
- **Rescan never destroys a non-file tag association** (F50/ADR-075 D3): `replaceAssociations()` deletes and reinserts only `video_tags` rows with `source='file'` — a manually-added or provider-materialized tag survives any number of rescans untouched. This is the one bug this whole spec exists to fix; a test asserting the old unconditional-delete behavior is asserting the bug.
- **The tag deny-list is exact-string, case-insensitive, never substring, and unbypassable** (F50/ADR-075 D2): the guard lives inside `resolveOrCreateByName` itself, not at each caller — so no future call site can create a denied tag by forgetting to check. `"Gnome"` blocks `"gnome"`/`"GNOME "` (nameKey fold) but never `"Garden Gnome"`.
- **A hierarchy edit can never create a cycle** (F50/ADR-075 D1): the reparent guard walks the *full* ancestor chain of the proposed parent before committing — a tag can never become its own ancestor, directly or transitively, and the rejection names the offending tag rather than failing silently.
- **Tag materialization is idempotent and alias-canonicalizing** (F50/ADR-075 D4): re-enriching a video any number of times produces the same `video_tags` rows as enriching it once, and a materialized alias term always attaches and writes back under its *canonical* name — an aliased provider value (`"azure"`) must never appear as a second, spelling-variant tag (`"azure"` alongside `"blue"`).
- **Genre writeback's TMDB-raw union side is deny-list-filtered too** (F50 RD9 follow-up): a denied term reaching the file via the *raw* TMDB `genres` union — never materialized as a `tags` row, so invisible to a curated-tags-only filter — is the specific gap the owner caught during spec review; both sides of the union pass through the same deny-list check before assembly.
- **Writeback exclusion never affects search or browse** (ADR-077 D1): `writeback_enabled=false` is a single flat `WHERE` clause scoped to `TagNamesForVideo`'s Genre-field projection — the tag itself, its `video_tags` rows, and every list/detail/search/facet read are completely unaffected; a disabled tag is indistinguishable from an enabled one anywhere except the written file's Genre field. A test asserting a disabled tag disappears from `/tags`, search, or a video's tag chips is testing the wrong feature.
- **A sync is a full recompute, never an append** (ADR-077 D2): `syncTagWriteback` recomputes each affected video's **entire** current `genres` writeback value from its live, currently-enabled tag set — it is not "add this one tag's name to whatever the file already has." A tag disabled *after* a file was last written and then synced must see its name **removed** from the file, not merely fail to have it re-added.
- **A tag and a category can never share a name** (HOLODEX-240/ADR-078 D3): enforced at **two independent layers** — an app-layer pre-flight check (the friendly `409`/error-copy path) *and* four DB triggers on `tags`/`categories` insert and rename (the correctness backstop, catching any insert path — a bulk-import script, a fixed-up test helper — that bypasses the pre-flight check). A test asserting only the pre-flight check, never the trigger, would miss a regression in any future insert path that forgets to call it.
- **Deleting a category never touches its member tags** (HOLODEX-240/ADR-078 D2): `DeleteCategory`'s cascade to `category_tags` is a DB-layer `ON DELETE CASCADE`, not application code — a test that only checks the category is gone, without also asserting every one of its former member tags still resolves by id/name, would miss a future regression that accidentally deletes the tags themselves alongside the junction rows.
- **Tag and category creation are not symmetric, and a test must not assume they are** (HOLODEX-243): tag creation via `POST /tags` resolves-or-creates silently on an exact-name match (no conflict, no error) and is followed by a non-blocking near-miss check; category creation via `POST /categories` hard-409s on an exact-name collision (against either an existing category or an existing tag, ADR-078 D3) and has no near-miss step at all. A single shared "create" handler that funnels both types through identical success/error branching is testing — and would ship — the wrong behavior for one of the two types.
- **A tag created with zero videos must still be listed** (HOLODEX-243): `namedCountQuery`'s `includeZero` left join is what makes `/tags`' "+ New" pill work at all — a regression back to an unconditional inner join (e.g. "simplifying" the shared helper, or a future caller passing the wrong flag) would silently resurrect the HOLODEX-240 bug where a bare-created tag vanishes from `GET /tags`/the merge picker/search until some video happens to be tagged with it. `ListStudios` deliberately keeps the inner join (`includeZero=false`) — a test must not assume the two entity lists behave identically here.
- **The search box is never seeded blank** (F54/ADR-080 D4, spec AC-8a): `sanitizeTitle` returns its **input unchanged** when stripping brackets/commas/resolution tokens would leave an empty or whitespace-only string — a degenerate filename like `[720p]` alone renders the raw, unsanitized title, never `""`. A test asserting an empty seed for any input is testing the wrong behavior; the owner staring at a blank box with no explanation is the exact failure mode this rule exists to prevent.
- **Operator override always wins, and a provider can never force its own query** (F54/ADR-080 D2): a `search_pattern` set in `metadata-sources.yaml` for a provider always outranks that same provider's `/describe`-advertised `preferred_search_pattern` — untrusted provider input can shape the *default* an operator hasn't configured, never override an operator's explicit choice. Precedence is asserted with both set simultaneously, not just tested independently.
- **The sanitizer has no config gate** (F54/ADR-080 D4): unlike the D2 pattern tiers (all operator-configurable), bracket/comma/resolution stripping on the raw-title floor and the `{title}` token applies unconditionally — there is no YAML flag to disable it, and a test must not add one. This is the one behavior change in F54 that ships with no opt-out.
- **A provider that did not opt in gets a byte-identical request** (ADR-095 D1): `hint.fields`, `hint.filename` and `hint.query_source` exist on the wire **only** for a provider whose `/describe.resolve_hints` lists them. The contract makes no unknown-key promise for the `/resolve` request body, so this is a wire-compat invariant, not a preference — the golden test is against the ADR-080 request body, and a test that "helpfully" sends the keys to every provider is asserting a contract break.
- **The residue rule is lossless, and rendered-empty is not missing** (ADR-095 D5): `{title}` renders empty **only** when stripping the resolved studio, every performer and any date token leaves no Unicode alphanumeric residue — every dropped word is present from another token by construction. A title with residue is kept **whole**; the rule never rewrites a title down to its residue (that is a lossy guess — decomposition is `hint.fields`' job). And an empty-by-residue `{title}` must **not** trip the required-token fallthrough: if it did, the tier would collapse to the title-only floor and resend exactly the duplication the rule removes. Assert the rendered string, not "the floor was used".
- **`query_source` is derived, never trusted** (ADR-095 D4): the handler re-renders `BuildQuery` and compares; a `query_source` in the client's request body is ignored. A test that sets it on the request and asserts it arrives at the provider is testing a spoofing hole.
- **`hint.fields` is the five search fields and nothing else** (ADR-095 D2, security review 2026-09-11): `title`, `studio`, `actors`, `director`, `release_date` ∩ advertised — never `overview`/`tagline` (owner free text: a file's `Comment` tag, a curated synopsis) and never `homepage`/`external_provider_id`/`poster_url` (which would tell provider A which other providers the owner uses). "∩ advertised" alone is **not** the bound — a provider advertises whatever it likes. The test fixture must advertise every §4.2a key and assert only the five can appear.
- **`hint.filename` is the basename and nothing else** (ADR-095 D3): `filepath.Base`, verbatim — no sanitizer (the stripped grammar is what a filename matcher consumes) and **never** a directory component. A basename is the one input a written-back wrong match cannot poison because Holodex never renames media; a test that "cleans" it up is asserting the ADR-080 D4 behavior on the wrong field.
- **`filename` default is allow** (ADR-095 D1): the operator deny is per-source and opt-out. A fleet default of off would silently cut recall for every provider with a filename matcher, so the "present when the flag is unset" case is asserted explicitly — an inverted default passes every "present when set" test.
- **`applied:` in the activity log means the apply succeeded** (F61 FR5): the unattended resolve entry gains the auto-applied candidate's `detail` lines so a refresh-all that bound the wrong duplicate can be audited — which is worthless if the segment can appear when the apply failed. `RecordSearched` is called **after** `Enrich` with `applied` only on success; the failure path passes nil and the enrich job's own `(failed)` entry carries the failure. The first cut logged before the apply and the review caught it; the failing-apply test is the guard against putting it back.
- **`detail` is presentation, verbatim, and never `[]`** (F61): it is not a field — it never enters `entity_enrichment`, `/enrich` results or writeback (a test that finds `detail` text in the shadow store is a bug, not coverage); the client renders each entry as one line with no `Key:` parsing (P2-a is deliberately unbuilt); and after `sanitizeDetail` a missing key and `[]` are the same nil, so the picker never has to reason about an empty toggle.
- **A collapsed `detail` row costs exactly one actions line** (F61, design handoff): 20 + 16 + 24 + 16 = 76px is the ceiling and the §12 bound. The 24 is the toggle's `py-1` — the owner's call on QA §4.6 (2026-09-13), a real touch target — so the bound's **floor** (70) is as load-bearing as its ceiling: the padding disappearing lands at 68 and fails, the first cut's inline-block-on-the-baseline defect lands at 77 and fails. Both mutations were run. **Re-based 2026-09-17 (F64)**: the 60px thumbnail slot beside the text block makes 76 a floor as well as a ceiling, so the bound is now the equality `[76, 76]` — and the slot swallows the `py-1` mutation (a 52px text stack still sits beside a 60px slot), which is why the text block's own height (60, exact) became a second assertion. Both mutations were re-run: `py-1` dropped ⇒ the text-block assertion fails and the row one passes, as predicted; the bare-`<div>` actions line ⇒ the row lands at 77 and fails.
- **`image_url` is rendered, never fetched, never stored** (F64, spec G2/AC2/AC10): the thumbnail reaches the browser only if its host passes `assetHostAllowed` — the *same* function ADR-056's `render: image_url` field gate calls — and Holodex never dials it (no asset download, no normalize, no `entity_enrichment` row, no `/enrich` echo, no writeback, no activity-log line). A second allowlist, or a server-side fetch "to cache the thumb", is a perimeter change that needs its own review; a test that finds `image_url` in the shadow store is a bug, not coverage. The wire never carries `"image_url": ""` — cleared is absent.
- **The candidate slot is always there, always 60 tall, and one width per picker** (F64, design handoff "Placement"; **HOLODEX-414**: the width follows the entity kind — `w-10` person/film, `w-27` video, `w-30` studio — from `SLOT_CLASS[slotShape(entityType)]`, never an `aspect-*` class): image or monogram, pictured row or not, every `<li>` in one picker starts with the same `aria-hidden` box, so every label shares one x and a collapsed row is never shorter than 76. A slot that grows with its image, collapses on a monogram row, or disappears on a pre-F64 provider shifts that row's text off the column. `object-contain`, not `cover` — a candidate image's aspect is not gated at ingest (`enrichment/CLAUDE.md`), so a wide logo letterboxes rather than crops. The harness asserts the width on every `flood` row; the monogram rows live on `twins` and were measured live (§5).
- **A broken image falls back to the monogram, never to the browser's broken-image glyph** (F64 FR3/AC5): the per-row `failed` map flips the slot on `<img>` `error`, and — like F61's `open` map — it describes the *last response*, so it is reseeded on every response and dropped when the box is edited; a stale flag from a previous response must not hide a good image on the next.
- **`poster_version` and `headshot_version` are independent, never conflated** (F93/HOLODEX-255 RD3/P0-6): the two roles are separately, independently fillable — a person can have one without the other. `PersonPosterCard`'s conditional-border logic must read `poster_version`, and a test asserting the border disappears because a person has *any* image (using `headshot_version` as a stand-in) is asserting the exact bug P0-6 exists to prevent.
- **Not-applicable removes a facet from the pool entirely, in both directions** (F55/HOLODEX-260, ADR-081 D3): marking a facet not-applicable excludes it from **both** the score's weighted denominator and actionability's missing count — it is neither "resolved" (which would inflate the score) nor "missing" (which would depress actionability or count toward a remediation-queue row). A test asserting the score is unchanged after marking a *missing* facet not-applicable is asserting the wrong thing — the score legitimately moves, because the facet leaves the pool rather than converting to a hit.
- **A field with no criticality tag is invisible to completeness, not a zero** (F55/HOLODEX-260 D1 boundary): any field excluded from `registry.FieldDef.Criticality` (e.g. `deathdate`) and every `Computed:true` field (F45/ADR-063 D1) are skipped by `Complete` entirely — absent from `Facets`, never contributing 0 to the weighted sum. A test that adds such a field to a fixture and expects the score to *drop* is asserting a field that structurally cannot be scored.
- **Asset facets are synthesized, never resolved-and-forgotten** (F55/HOLODEX-260): `photo` (person) and `branding_image` (studio) never appear in `ResolveFields`' output — they're delivered as uploaded assets, not mapped fields — so `injectAssetFacet` is the *only* code path that puts them in the completeness breakdown at all. A future change to the asset-upload path that forgets to keep this synthesis in sync would silently drop these facets from the panel and the remediation queue with no test failure elsewhere to catch it.
- **The `completeness` field is owner-only, and cheaply so** (F55/HOLODEX-260): all three detail handlers gate `completeness` on the same owner check `resolved[]` already uses, and compute it from the *same* resolve pass rather than a second DB round-trip — a test asserting presence for an owner must also assert **absence** (not a null/zero-value stand-in) for a visitor, and a regression that reintroduces a duplicate resolve call is a performance bug this row exists to catch structurally (e.g. via a query-count assertion), not just a shape check.
- **`required` and `extras` are never combined** (F65/HOLODEX-412, ADR-099 D1): no field anywhere in the payload — detail `score`/`extras`, list `completeness`, the SQL sort — sums, averages or weights the two bands. A test that computes a blended number and asserts it against either key is asserting v1. The ring, the panel headline and the primary sort key are `required`; `extras` is the tiebreaker and the overfill, and the only case in which it stands in for `required` is when `required` is `null`.
- **A band with no applicable facet is `null`, never 100** (F65 § Edge rules): a studio has no critical facet, and a video can have every critical facet marked not-applicable — both must report `required: null`, so the ring draws from `extras` and an empty studio never draws a full ring. A test expecting `100` for "nothing to score" is asserting the lie D1 exists to stop; `TestComplete_WorkedExamples`'s studio and all-not-applicable rows pin this.
- **The migration is the input-table list, and the test is its mirror** (ADR-099 D4): `resolver.Complete`'s inputs are read from twenty-one tables (0049 plus `films` from 0058), and a Go reader of `Complete` cannot see which. `completeness_triggers_test.go` is the only place the two are reconciled — a new input table without a trigger, or a trigger without a test row, fails `TestMigration0049_TriggerSetMatchesEnumeratedInputs`. Do not "fix" that failure by editing the test list alone.
- **The drain runs under `writeMu`; the self-heal never clears the flag** (ADR-099 D4): a write that lands between reading the dirty set and clearing it would be lost if the drain ran outside the lock, so `repo.DrainCompleteness` owns each chunk's read → compute → write under one `writeMu` hold, and the API only supplies the compute callback. It releases the lock between chunks (HOLODEX-658), never inside one. The detail page's `StoreCompleteness` computes outside the lock, so it may only rewrite the row — a pending recompute is always correct to keep. A refactor that moves the drain back into the API layer, or makes the self-heal delete dirty rows, reintroduces the race `code-review` caught on 2026-09-18.
- **Trigger bodies use `INSERT … SELECT … WHERE NOT EXISTS`, not `INSERT OR IGNORE`**: SQLite lets the *firing* statement's conflict clause override the one written inside a trigger, so an `OR IGNORE` body fired by an `INSERT OR REPLACE` or an upsert aborts the outer write with a UNIQUE failure — the whole repo suite went red on it. `TestMigration0049_TriggersSurviveUpsertConflictPolicy` pins the shape.
- **The drain is best-effort on the list pages; the list is never the casualty** (ADR-099 D4 as implemented): `drainCompleteness` logs and returns on failure, and listMedia / listPeople / listStudios / completenessFacets serve whatever the store holds — a stale ring, or none — rather than a 500 over one entity whose resolve blew up. The ids stay dirty, so the next owner read retries. A test that makes the drain fail must assert the list still returns 200 with the pre-failure rows; asserting a 500 is asserting the bug.
- **A visitor's list item has no `completeness` key** (F65.5): the redaction is by omission (`omitempty` on a nil pointer), never a `null` or a zero-value object, so the card's "render iff the field exists" rule holds without an `isOwner` check anywhere in the frontend. Assert `'completeness' in item` is false, not that the value is falsy.
- **A template mismatch degrades the badge, never breaks it** (HOLODEX-266/ADR-083 D2): a stored external id whose namespace/entity-kind has no matching `link_templates` entry — or enrichment disabled entirely — still renders as a label-only identity signal (`url` omitted), never an error response and never a badge with an empty/broken `href`. A malformed stored id (not `namespace:id`) is dropped from the list entirely, not surfaced as a partial entry. `externalLinksForEntity`'s best-effort lookup failure (best-effort by design, mirroring the completeness/resolved fields on the same handlers) logs and serves the rest of the detail page rather than 500ing it.
- **A stored provider page backs only its own provider's pill** (HOLODEX-392/ADR-098 D3, F63 RD3): `ProviderLink` looks the `_source_url` row up by `provider = namespace`, so a page TMDB stored can never sit behind the `imdb` pill on the same entity — a foreign namespace is template-or-degraded by construction, with no "which provider enriched this" bookkeeping. The template always wins when declared (policy over data). `_source_url` is validated by the same `validHTTPURL` predicate as `profile_url` and link templates: a hostile scheme is dropped at ingest (and, sent alone, clears the stale row) without failing the enrich; the value is never dialed server-side and never reaches the resolver, field list, claims, promotions, or writeback (`InternalFieldPrefix`).
- **A film's video links are asserted, never derived** (F56/HOLODEX-279 spec P0-2, the epic's flagged single highest-risk gap): `film_videos` is written **only** by the explicit attach/detach endpoints — `RelinkVideoEntity`, the scanner, enrichment, and every decision/curation write path must never touch it, in either `films_enabled` state. Unlike `video_studios`/`video_people`, which `RelinkVideoEntity` derives from resolved field values and prunes on empty, no resolver output can ever reproduce "scene 6 of film Y" — a code path that ever calls `RelinkVideoEntity`-style pruning against `film_videos` would silently detach real user assertions. `TestFilmVideosSurviveFullRelinkCycle` is the regression guard.
- **A suspended film source is dropped, never left dangling** (F56 RD7/ADR-085 §5): when `films_enabled=false`, the film candidate is simply never injected into the resolve pass — a standing decision pointing at it hits the resolver's pre-existing "decided source currently unmatched → fall back to file chip" path, and the `field_source_decisions` row is left untouched. Re-enabling the flag restores the prior resolution automatically, with no re-derivation and no data loss. The alternative bug this guards against: dropping (rather than suspending) the decision on flag-off would re-resolve `album`/`title` to some other source while the file on disk still holds the film-written value, orphaning the write with no explanation on the next scan.
- **`films_enabled=false` is read-suppressing only, never write-destructive** (F56 spec, films_enabled semantics): turning the flag off never reverts Album/Title values already written to files, never prunes a `film_videos` link, and migrations run regardless of flag state — the flag gates read/route/resolver-injection behavior only. `TestFilmsDisabled_RoutesUnregistered` proves the routes vanish entirely (404) rather than merely gating access (403) — a stricter guarantee than most owner-only surfaces in this app, called out because a future refactor toward the standard `requireOwner` pattern would silently weaken it.
- **Film enrichment never touches a video (F59/ADR-089 D1)**: applying provider cast, year, description or images to a film leaves every attached video's `video_people`, `field_source_decisions` and `file_writebacks` unchanged. Films assert membership; they do not rewrite their members.
- **Absence means “nothing to report”, and that depends on delete-on-success** (ADR-091 D3, HOLODEX-323): the page renders no writeback badge when no `writeback_queue` row exists for the video — which conflates succeeded, swept and never-existed *on purpose*, because all three correctly mean nothing. This is the mitigation for the second-consumer hazard ADR-073 D3 flagged in its own consequences. It holds **only while `FinishWriteback` deletes on success**. A future change that retains completed rows would silently turn every finished write into a rendered badge, so the invariant test asserts the deletion directly, not just the empty render.
- **A failure never clears itself** (ADR-091 D4): a failed row persists across reloads, sessions and restarts until the owner retries, dismisses, or writes again (RD5). Anything that expires or auto-sweeps a failure breaks the invariant above — once silence can mean “we gave up quietly”, silence stops meaning success everywhere.
- **A pending write never suppresses `out of sync`** (ADR-091 RD6): until the job lands the file genuinely still differs, and a queued write can sit behind a large `EnqueueMany` batch (merge propagation, tag sync). An intermediate design hid the badge during pending; that was a workaround for two badges that looked identical, fixed in the design by weight rather than by suppression. A test asserting out-of-sync *disappears* while pending is pinning the bug, not the behaviour.
- **A writeback failure message never reaches a non-owner** (ADR-091 / spec R2.1a, security review 2026-09-06): the persisted error is `err.Error()` straight off `writeback.WriteBatch`, and **every** failure path there embeds absolute filesystem paths — `writeback copy: %w` / `writeback rename: %w` wrap `os` errors carrying both paths, and the exiftool/mkvpropedit/ffmpeg branches append raw tool stderr containing the `.holodex-tmp` path. `GET /media/{id}` is **not** owner-gated, and `redactFileMetadataForVisitor` already strips `FilePath`/codecs/container from that payload *precisely because* client-side gating is insufficient (its own doc comment says so). Attaching the raw error to the media payload would reintroduce path disclosure through a new field and defeat that control — the same shape as the `get_video` MCP leak. **The assertion must be made at the API, on a video whose write genuinely failed with a path-bearing error**: a test that only checks the badge does not render passes against a payload that still carries the path.
- **A film cast name renders exactly once (F59/ADR-089 D2)**: the billed-but-absent group is the scene union's *complement*, computed by resolved person identity. A name in both sources appears only in Cast, and an alias never manufactures a phantom absence.
- **A film identity collision changes no identity (F59/ADR-089 D3)**: a provider apply whose year would violate `UNIQUE(name, year)` leaves *both* films' `name`/`year` byte-identical and names the occupant, while the enrichment itself still lands (ADR-033's shadow store is additive and ungated). The year moves completely or not at all — never half-written. The fill is also fill-only: it never rewrites a year the owner asserted.
- **A film's billed cast writes nothing (F59/ADR-089 D1)**: rendering the billed-but-absent group creates no Person row, no `film_people_roles` row, and touches no attached video. It is a read-time complement over the enrichment shadow, so clearing the provider empties it by construction.
- **A visitor sees a film's Details whenever it has a value (F59 P0-13, HOLODEX-95)**: visitor/owner is a control gate, not a content gate. With one provider behind every row, the visitor's section carries exactly one section-level `Enriched from {provider}` note and no per-row badge; with mixed sources each row carries its badge; with no value the section is absent. No owner control (source picker, enrich chips, pencils) renders for a visitor. A test that renders only the owner branch would pass while visitors still see nothing, which is the defect this fixes. Layer: Vitest component test (browser mode, HOLODEX-223) on the film page's Details, owner and visitor.

---

## 5. Frontend Strategy (SvelteKit, ADR-002)

| Area | Type | Tooling | Cover |
|------|------|---------|-------|
| Components (VideoCard, FilterBar, ResolutionBadge, RawTagPanel) | Component | Vitest browser mode (`*.svelte.test.ts`) | Props/state, empty/loading/error states |
| **Component-test harness** (HOLODEX-223, [stack.md](architecture/stack.md#frontend-component-tests-in-vitest-browser-mode)) | Component | Vitest browser mode | **Where a test goes:** a test that needs the component alive (mount effects, awaited fetches, clicks, focus) is a `*.svelte.test.ts` and runs in the `client` project (headless Chromium, `vitest-browser-svelte`). Everything else, including SSR `render()` markup checks like `coreImageEditButton.test.ts`, stays a `*.test.ts` in the Node `server` project. Out-of-component modules (`#lib/api.ts`, the `activity` store, `$app/*`) are replaced with `vi.mock`, so there's no backend in the loop. **First users** (`web/src/routes/owner/status/page.svelte.test.ts`) are HOLODEX-203's two invariants. (1) **The digest paints while activity is pending** (HOLODEX-205): with `activity.loading` held true and `data` null, "No jobs recorded yet." renders next to "Loading activity…". (2) **The digest is the default view** (HOLODEX-210): Summary is `aria-selected`, the digest is fetched once and the history not at all, and clicking Log fetches it once. Both were mutation-tested on the way in: gating the job section on `a` fails both tests, and defaulting `jobMode` to `'log'` fails (2). | Both HOLODEX-203 invariants |
| Media page sync verb and source data (HOLODEX-220, HOLODEX-97, [handoff](design/media-page-restructure-handoff.md)) | Component + unit | Vitest browser mode; Vitest | `EnrichSourcesSummary.svelte.test.ts`: the trigger counts linked and unmatched providers; Match… and the ⋯ menu's Refresh call back with the right provider; row actions disable while Sync runs; Escape closes and returns focus; no provider reads "More". `SourceDataDisclosure.svelte.test.ts`: closed at rest with the source and key counts; opens on File; arrow keys move the radio and its table; an image field shows its URL and never an `<img>`; one source drops the switcher; no source renders nothing. `f36.test.ts` `matchesFile`: only an undecided, file-won, non-empty replace field whose providers all agree (or offer nothing) folds into the summary line. The page wiring (Sync's hotkey, the deep link that opens the folded group) was QA'd on the stress fixture, not unit-tested. | Popover actions; raw data never re-renders the poster; a row with a live choice never folds |
| Chip-row provenance (HOLODEX-144, [handoff](design/chip-row-provenance-handoff.md)) | Unit + component | Vitest; Vitest browser mode | `chipProvenance.test.ts`: a value is keyed by its first provider, else as custom, else as the baseline (`file`, `record`, `computed`, `tag`), else unknown when it has no sources. A single-source row gets one badge and no chip marks. A mixed row (including two different providers) marks only its provider values. Unknown and empty rows show nothing. `CurationFieldRow.svelte.test.ts`: renders those rows and checks that no `·` text is left, the mixed-row icon's title names every source, the chip's `aria-label` still names the source, and the owner's `+ Add` comes after the badge. Live QA on the stress fixture covered the visitor's replace-field rows (one badge each). The fixture has no mixed-source merge row, so the mixed case is covered by the component test only. |
| Filter→URL sync (F4.7) | Interaction | Vitest | Applying filters updates URL; loading URL restores state |
| Global search palette (F4.10) | Interaction | Vitest | Debounce; grouped results; keyboard select |
| Virtual scroll grid (F3.1) | Interaction/perf | Vitest + Playwright | 1k items no thrash; 60fps scroll (manual/trace) |
| Dark mode (F8) | Component + visual | Vitest + Playwright | Default dark, no white flash, persist toggle |
| Keyboard nav (F12.5) | Interaction | Playwright | `/` focus, arrows, Enter, Esc — no mouse |
| Accessibility (F8.3) | Automated | Playwright + axe-core | WCAG AA contrast; roles/labels |
| Responsive (F12.6) | Visual | Playwright | 375px/768px reflow |
| **Date added vs Updated** (F12.1, F12.7, HOLODEX-567) | Unit (Go) + Vitest | `internal/repo/added_updated_sort_test.go`; `listState.test.ts` S4 | **Date added is arrival order:** a re-upserted file with a changed size keeps its `added_desc` / `added_asc` place and the default sort follows it; it tops `updated_desc`. **A re-upsert of an unchanged file (same size and mtime) keeps `indexed_at`.** That covers a manual refresh, the `file_tags` backfill and a re-extract. An mtime-only change and a size-only change each move it. **Updated ties break on `id`** in both directions. S4 pins the public Updated pair right after the Date added pair. Mutation-checked: restoring the unconditional `indexed_at` bump or the `indexed_at` Date-added order fails both Go tests. |
| **Search-history store** (`searchHistory.ts`, QW1) | Unit | Vitest | Record-on-submit; **case-insensitive dedupe → move-to-top**; **cap 10** eviction; clear / single-remove; **malformed-JSON → reads empty** (defensive, never throws); whitespace-only not recorded |
| **Search-history dropdown** (QW1) | Component/Interaction | Vitest | Opens on focus of an **empty** box when history non-empty; **hides the instant the user types** (`!searchTerm.trim()` gate — no filter-as-you-type); reopens after clearing + re-focus; ↓/↑ highlight, Enter runs, Esc closes; **click runs query before blur closes** (`onmousedown`); **no network call**; 3-skin: square corners (Broadcast/Brutalist), **no `▮` caret on rows** |
| **Atmosphere overlay on playback** (overlay bugfix) | Component/Interaction | Vitest + Playwright | `onplay` toggles `body.is-playing` → `.app-atmosphere::after` hidden; `onpause`/`onended`/unmount restore it; **all 3 skins** (Broadcast scanlines+vignette fully cleared during play) |
| **RelatedShelf** (QW3) | Component | Vitest | Shelf **omitted** when block null or `items` empty; renders heading link (`/people|tags/{id}`) + **≤5 VideoCards**; cards wrapped in `.video-grid` so **Brutalist counter restarts per shelf**; loading/error never blocks primary detail content |
| **Related shelves — stable per view** (QW2/QW3) | Interaction | Vitest | The media page's `$effect` tracks **only `id`** — an incidental re-render (skin switch, thumbnail regenerate) **does not refetch** `/related` (shelves don't reshuffle); changing `id` triggers exactly one fresh fetch |
| **Hotkey registry + guard** (`lib/actions/hotkey.svelte.ts`, F62) | Unit | Vitest (`hotkey.test.ts`, node — the guard reads a `KeyLike` shape, not a DOM event) | register/unregister by node; **duplicate key → first wins, one sheet row, one dev `console.warn`, unmounting the first promotes the second**; `rows` sorted by key; RD6 order: `defaultPrevented` → Ctrl/Alt/Meta (Shift allowed) → `INPUT`/`TEXTAREA`/`SELECT`/**`VIDEO`**/`contenteditable` → `?` only when no *other* dialog is open → any dialog (incl. the sheet) silences page keys; `fire` = `focus()` **then** `click()` |
| **`?` sheet + bound buttons** (`HotkeySheet.svelte`, F62) | Interaction (browser) | Manual per `docs/design/hotkeys-handoff.md` §QA | `e`/`f` carry `aria-keyshortcuts` and the ` (f)` title suffix; `f` opens `WritebackFormDialog` from body, **not** with the `<video>` focused; `?` opens the sheet (empty group on browse, two rows on media detail), `?`/Esc/backdrop close it, focus returns to the opener; `?` while another dialog is open does nothing; **9 keys → two columns, no scroll, long label ellipsized**; clicking a Page row closes the sheet and fires the button; **all 3 skins**: `<kbd>` on `--surface-2`/`--rule`/`--ink`, panel on `--surface`, radius follows the skin, no accent |
| **Browse-state preservation** (`browse.svelte.ts`, QW4) | Unit | Vitest | **Signature match → reuse** cached set (no refetch); **mismatch → fetch page 0**; **invalidate** on filter/sort change; scroll capture/restore round-trip; single-entry replace (no accumulation) |
| Enrich picker (F22.5b) | Interaction + a11y | Vitest + Playwright | Owner-only render; debounced search → candidates; **combobox/listbox keyboard nav** (↑/↓/Enter/Esc, `aria-activedescendant`); dialog focus-trap + focus-return; confirm → fields populate; empty/error states |
| Provenance badges (F22.7) | Component + visual | Vitest + Playwright | file=muted pill vs provider=outlined-accent pill; `aria-label` long-form; **legible in all 3 skins**, never uses `--warn`; confidence label is text not color-only |
| Person aliases panel (F23.6) | Component/Interaction + visual | Vitest + Playwright | Chips render from `person.aliases`; **owner-only** add field + per-chip ✕ (absent from DOM for non-owner); add clears input + keeps focus (multi-add); **optimistic delete** restores chip on failure; inline `text-warn` for invalid/over-long (words, not color-only); panel hidden when no aliases & not owner; **all 3 skins** (muted pill, `rounded-full`, ✕ accent-on-hover never `--warn`); CJK alias no tofu |
| Delete / Trash (F24) | Component/Interaction + visual | Vitest + Playwright | **owner-only** Manage block + header Trash link (absent from DOM for non-owner); `ConfirmDialog` a11y — `role=dialog`/`aria-modal`, **focus starts on Cancel**, trap, Esc/backdrop cancel, focus-return; soft-confirm copy reflects the grace days; **purge confirm names the file path**; Trash rows show "deleted X ago · purges in Y", Restore=accent (no confirm) vs Delete-permanently=warn (confirmed); empty/loading/error states themed; **all 3 skins** — `--warn` destructive vs `--accent` restore stays distinct (load-bearing on Brutalist), solid-warn CTA uses readable `--warn-ink`. **Manage split button** (HOLODEX-362, [design handoff](design/manage-split-button-handoff.md)): at rest the block renders exactly one control and `Delete permanently` is **absent from the DOM** — the assertion that the purge is no longer one overshoot from the soft-delete; the chevron carries `aria-haspopup=menu`/`aria-expanded` and opening it moves focus to the first `role=menuitem`; Escape closes **and returns focus to the chevron**, an outside click closes and **leaves focus alone** (`use:dismissable`); choosing the menu item closes the menu and opens the **unchanged** purge `ConfirmDialog`, the default segment the soft one. Per §12.2 this is deliberately **not** a geometry assertion — the change is colour weight, focus and DOM presence, all three of which that harness explicitly excludes — so it is verified by the §5 computed-token method: outline segment resolves to `--warn` and the menu item to `bg-warn`/`text-warn-ink` in all three skins (cinematheque `#e2603f`/`#170e08`, broadcast `#ff6f61`/`#0a0610`, brutalist `#ff5e3a`/`#0a0a0a`; AA 5.42–7.36:1), with `--radius` following the skin (2px / 0 / 0) |
| **Media detail stage layout** (HOLODEX-363, [design handoff](design/media-detail-stage-layout-handoff.md)) | Component/Interaction + geometry | Vitest + geometry harness (§12) + live measurement | **Block order** — `#field-overview` is the rail's first child, above Tags, both roles, every width; File renders once, inside `max-w-stage`, as the first block of the owner-only audit wrapper and directly above the first `Enrichment data:` disclosure; the two `RelatedShelf` bands are siblings of the capped wrappers (never descendants of `max-w-stage`), so below `lg` the one-column stack reads `… studio → overview → tags → films/people → metadata → shelves → file+enrichment` and Tags reach focus before the shelves (tab index measured 12 vs 17 at 412px). **Visitor gate** — the Metadata section renders when `metadataFieldCount > 0`; `visibleResolved` drops valueless fields for a visitor only (the owner keeps them so pins stay changeable); the fold is owner-only (`metadataListOpen = isOwner ? metadataExpanded : true`, chevron absent for visitors); zero `button`/`input`/`select` inside `#metadata-fields` as visitor; rows carry `ProvenanceBadge`. **The file-only `fields` fallback fires only when `resolved` is empty** — the first visitor render dropped into it because every resolved field was either elsewhere or valueless, and re-rendered Overview/Actors/Studio from raw file tags as a second copy; guarded on `!resolved.length`. **Overview gate is exhaustive with its branches** (`(isReplaceField && isOwner) || value`) and `hasPageAnchor('overview')` mirrors it exactly, so an owner whose `overview` is mapped `multi` and empty never sees an orphan heading and never loses the deep-link anchor. **Shelf rule** (`.stage-band`, same declaration as `.video-grid.stage-aligned`) measured live at 5120: 5 cards → box 2600 = stage, first card at the stage's left edge, overhang 0/0; 16 cards (cloned in-page) → box 3824, overhang **612/612**, no scroll; 30 cards → box 5057 (window − padding − scrollbar), scroller scrolls, `document.scrollWidth === clientWidth`. At 1920 and 412 the box equals the stage and cards sit flush left. **`width: fit-content` against `overflow-x: auto` behaves identically to the grid case** — the handoff's trap 1, closed. **Tracks** measured: 5120 → 1503/1073, 1920 → 1069/764 (15px scrollbar), 1024 → 547/390, 412 → 364 one column; `field-grid` resolves Metadata 3/2/1-across and File **7**-across at 2600 (not 8 — `gap-2` costs a column: 8×320 + 7×8 = 2616 > 2568). **Three skins** — the new `Overview` label carries the identical class string to every sibling label and measures identical computed colour/size/tracking to `Tags` in cinematheque `#9b9082`, broadcast `#6f7da6`, brutalist `#8a8a8a`; `.stage-band` paints no background or border in any skin. **One real defect found and fixed by the move**: `ExpandableText`'s `<p>` had no `wrap-anywhere`, so the `unbroken` rung's 62-character synopsis overflowed the 390px rail by **34px** at 1024 and `line-clamp`'s `overflow:hidden` cut it off silently — no scroll, nothing poking out. Now `overview-fits-the-rail` in §12, which needed both the `lg` cell and the `visitor-view` preparation to be able to fail at all, and was mutation-tested: fix removed → fails on exactly `text/unbroken` at `lg` in all three skins; fix restored → 72/72 |
| **`ConfirmDialog` bounded + `SourceEditModal` clamped rows** (HOLODEX-417, [design handoff](design/source-edit-modal-overflow-handoff.md)) | Component/Interaction + geometry | Live measurement (§5 computed-token method) | **The bug was a shell defect, not a content one**: `ConfirmDialog`'s overlay is `fixed inset-0` and its panel had no `max-h`/`overflow`, so a paragraph-length body put Save/Cancel below the viewport with nothing to scroll (Tab still reached them — the only reason the modal worked). Now the panel is `flex max-h-[80vh] flex-col`, `#confirm-body` is `min-h-0 flex-1 overflow-y-auto`, footer/error `shrink-0` — the `EnrichPicker` shell, applied to all eleven `ConfirmDialog` callers. **Measured live** on the AMV testbed (`/media/5`, Notes = 473-char file value + a 2000-char Custom decision saved and then reverted) at **520px** viewport height: panel `h` 408 (= 80vh − chrome) with `top` 67 / `bottom` 474, Save `bottom` 457 < 520 in every state — collapsed (`bodyScroll` 305 / `bodyClient` 297), after **Show more** (`bodyScroll` 418, File row 146 → 258px), and scrolled to the end (textarea `bottom` 400 ≤ body `bottom` 409). **Clamp**: `SourceValueClamp` value span measures `-webkit-line-clamp: 4`, height 91px = 4 × 22.75 `leading-relaxed`; the first cut had `block` in the class list alongside `line-clamp-4`, whose `display:-webkit-box` it overrode — toggle showed, nothing clamped (row 258px) — so the class is now `expanded ? 'block' : 'line-clamp-4'`. Toggle absent when the text fits (HOLODEX-361), `aria-expanded` flips `false`→`true`, label `Show more`→`Show less`; a `<button>` inside the row `<label>` does not activate the radio. Textarea `rows` 5 (was 3), 107px, scrolls internally at 2000 chars. **Three skins** (`data-theme` swap, computed): `max-height` 608px (= 0.8 × 760) and `overflow-y: auto` in all three; toggle colour resolves to the skin's `--muted` and matches `ExpandableText`'s chevron exactly (cinematheque `#9b9082`, broadcast `#6f7da6`, brutalist `#8a8a8a`); value span is the row's `--ink`; Save keeps `bg-accent`/`text-accent-ink` (`#e8a33d`/`#1a1206`, `#36e0d0`/`#04121a`, `#d6ff3f`/`#0a0a0a`); `--radius` follows the skin (2px / 0 / 0). **No automated coverage** — consistent with §0's standing frontend-automation gap; a Playwright assertion that `Save.getBoundingClientRect().bottom <= innerHeight` for a 2000-char body is the natural first test when that harness lands |
| **Owner hub + nav split** (F35) | Component/Interaction + visual | Vitest + Playwright | Content nav = **Media/People/Tags only** (Keys/Status/Trash links gone); **owner gear** absent from DOM for non-owner / Preview-OFF; gear active on `/owner` via `text-accent` + `aria-current` (never `bg-accent`); `/owner` shell renders `skin-title` "Owner" + tab row; **active tab `bg-surface-2 text-ink` + `aria-current`** (skin-picker idiom, NOT accent — that stays the single primary action); tab switch is in-group nav (no full reload); F29 toggle **relabeled "Owner view"** — no "Admin" string in `+layout.svelte`; gear label hides `<sm` (icon kept, `aria-label`); focus order `Activity → Owner-view → gear → skins`; **all 3 skins** (tokens-only, `rg` guard empty) |
| **Nationality flag** (HOLODEX-139) | Unit + Component + visual | Vitest + Playwright | `nationality.ts` value→country: **last comma segment** is the country (`"…, United Kingdom"` → gb), single-token **country name or demonym** (`"British"` → gb), synonym/diacritic folding (`USA`→us, `Türkiye`→tr), **dedupe by code**, empty/unknown → **null**; `NationalityFlags.svelte` renders primary flag + muted **`+N`** (aria-hidden; `alt`/`title` list all), **nothing when none resolve** (no flag, no gap); flag chrome is tokens-only (`rounded-theme`/`border-rule`); flags **self-hosted** (flag-icons, offline, not inlined into the page chunk); **all 3 skins** (square Broadcast/Brutalist, hairline reads on surface); **not owner-gated** (visitors see it) |
| **Computed field row + provenance** (F45, ADR-063) | Unit + Component + visual | Vitest + Playwright | `providerFromWinningSource("computed:age") === ""` (the handoff §3 gotcha — **no phantom "C" provider bubble**); `calculatedFrom(["Born"]) === "calculated from Born"` (serial-comma join); the person page compact loop renders a computed row **read-only** with the "calculated from Born" phrase as the value's `title` + `aria-label` and **no** icon/badge — **no** `SourceSelect`, **no** promote pill, **no** Custom entry — **identically for owner and visitor**; bare-integer value under **Born** in the primary `<dl>` (not the Additional-details block); tab **skips** the row (nothing focusable) while a screen reader reads the "calculated from Born" note; tokens-only (`rg` guard empty) — no skin-dependent styling (plain `text-ink` value) |
| **Enrichment queue tab** (F47, ADR-066) | Component/Interaction + visual | Vitest + Playwright | `owner/enrichment/+page.svelte` grouped People → Studios → Media, actionable rows (`needs_review`/`unreviewed`) sort above `auto_applied`/`not_matched`; `EnrichQueueRow` mirrors `DuplicatePairRow`'s rhythm; `ProviderStatusChip` is a non-interactive, labelled status (state readable as text, never color-only); **zero** `/resolve` network calls on tab load; owner-only (absent from DOM for non-owner); **all 3 skins** (token-guard clean) |
| **`EnrichPicker` — dismissal + view-source** (F47, ADR-066) | Component/Interaction + a11y | Vitest + Playwright | "None of these match" fires `dismiss`, closes the picker, emits `ondismissed` (caller flips to `not_matched` without a refetch); hidden once `candidates.length === 0`; a candidate's `profile_url` (scheme-valid) renders "view source ↗" with `stopPropagation` (opens new tab, **never** triggers apply/closes the picker); an accessible name beyond the "↗" glyph |
| **`EnrichProviderChips` — Refresh/Re-match/Clear** (F47, ADR-066) | Component/Interaction + visual | Vitest + Playwright | Unlinked provider: primary stays "Enrich" (opens picker), no overflow menu; linked provider: primary flips to **"Refresh"** (direct `apply()`, no `/resolve` network call, no picker), ⋯ overflow gains "Re-match…" (opens picker) + existing "Clear"; "Refresh all" fans out per configured provider, shows busy label while in flight, and an ambiguous partial result surfaces inline on that provider's own chip — **never** silently dropped; **needs-review/not-matched states read `text-ink`/`text-muted`, never `text-warn`** (only an actual request failure does) — re-verified on **Brutalist** per the F43 regression risk |
| **Extraction tab + `ExtractionQueueRow`** (F48.6, ADR-067) | Component/Interaction + visual | Vitest + Playwright | `owner/extraction/+page.svelte` groups pending rows **by video** (not by entity type, a deliberate divergence from Enrichment), sorted most-fields-pending-first (ties by filename); within a group, fields render People→Studio→Title→Release Date→other; **zero** network calls beyond the list fetch on load (mirrors Duplicates/Enrichment's zero-cost pattern); non-entity row actions (Accept filename/Edit…/Accept tag/Dismiss) render only when their underlying data exists; an empty-side value renders `— (empty)` in `text-muted italic`, never blank space; **entity fields render one chip per parsed name** (HOLODEX-196 #1/#5, ADR-068 D2) marked *exists*/*new* — clicking a chip opens `EntityPickerDialog` seeded on that name and swaps it (existing or new) without disturbing the others, `×` removes one, and **"Accept cast"** stages the whole edited list (verified: editing one of three chips still writes all three; a single studio chip is the mistyped-studio fix); **"Extract all"** shows a running notice + bounded auto-refresh and a manual **Refresh** reloads in place without the full-screen loading state (HOLODEX-196 #2); confidence shown as a tier label (Strong/Weak/Conflict), never a raw percentage; owner-only (absent from DOM for non-owner); **all 3 skins** (`rg` token guard clean, chip *exists*/*new* colors resolve in Cinémathèque/Broadcast/Brutalist) |
| **Preview-before-write dialog** (F48.7, `WritebackFormDialog` diff mode) | Component/Interaction + visual | Vitest + Playwright | Row body renders the old value struck through (`decoration-warn` on the strike, **not** `text-warn` on the text itself) → arrow → new value `text-accent font-medium`; the existing per-row checkbox is retained, an unchecked row is skipped at write time and the submit button stays disabled at `checkedCount===0` (existing `WritebackFormDialog` guard, unchanged); a contextual "skip preview next time" checkbox surfaces only for auto-applied batches (F48.7b), unchecked by default, and never appears for a manually-resolved batch (F48.7a) since the owner explicitly asked to review those |
| **Revert control (System Activity)** (F48.9d) | Component/Interaction + visual | Vitest + Playwright | Button renders only on an activity row carrying a `batch_id`; click → busy "Reverting…" (`aria-live="polite"`) → success shows an inline "Reverted" status line under the original entry (not a new row) → failure surfaces `text-warn` inline, same convention as every other activity-row failure state; a reverted batch's own Revert control disappears, but the new revert job's own activity row gets its own Revert button (F48.9c — no special-cased UI, it's just another `batch_id`-bearing row) |
| **Media-page tag chips** (F50 P0-8, [design handoff](design/tag-governance-and-video-enrichment-handoff.md) §1) | Component/Interaction + visual | Vitest + Playwright | Owner-only remove `×` revealed via the existing `.curation-actions` hover/focus-within class (absent from DOM entirely for a visitor — same chips as today); `·provenance` suffix renders for `file`/`provider:<name>` sources and is **suppressed** for `manual`; add-input reuses `/tags`' own inline-editor classes; a denied-term submission shows an inline `text-warn` rejection (not a silent no-op); a near-miss submission renders the **same** near-miss card `/tags` already has (component reuse, not a second implementation) |
| **Deny-list tab** (F50 P1-1, handoff §2) | Component/Interaction + visual | Vitest + Playwright | New `/owner/tags` ("Deny-list") tab appears in the Owner tab row only for an owner; add/remove rows round-trip against the list; empty-state copy matches `/tags`'/Duplicates' existing empty-state pattern; a non-owner hitting the route directly redirects home (same gate every other `/owner/*` page has) |
| **Hierarchy pill-menu action** (F50 P1-2/P1-3, handoff §3) | Component/Interaction + visual | Vitest + Playwright | `/tags`' existing pill ⋯ menu gains **Set parent…** (relabels to **Change parent…** + shows **Parent: {name}** + **Clear** once one is set); a cycle-rejecting server response surfaces through the menu's existing `actionError` slot (no new error UI); `/tags/{id}`'s optional ancestor breadcrumb (via `EntityVideos`' `hero` snippet) renders only when ancestors exist, absent for a root tag |
| **Writeback exclusion — Details card + bulk bar** (ADR-077, [handoff](design/tag-writeback-exclusion-handoff.md)) | Unit (shipped) + Component/Interaction + visual (target) | Vitest + Playwright | `writebackJob.ts`'s shared `pollUntilSettled` loop and `waitForWritebackBatch` are unit-tested today (`writebackJob.test.ts`, 6 cases: settles, resolves without throwing on `failed>0`, survives a transient fetch failure, rethrows a real `ApiError` status, gives up to last-known counts on timeout, stops on cancellation) — this is real, already-green automated coverage, not a target row. The component layer (`tags/{id}` Details card toggle + sync trigger, `/tags` Manage-mode bulk bar's 3 actions, `WritebackBatchDialog`'s phase transitions) has **no** Vitest/Playwright coverage yet, consistent with §0's standing frontend-automation gap — verified instead via [`tag-writeback-exclusion-qa-checklist.md`](design/tag-writeback-exclusion-qa-checklist.md) and a live end-to-end pass against `backend-amv` (toggle, single-tag sync incl. zero-value skip, bulk toggle on mixed prior state, bulk sync incl. zero-enqueued), all 3 skins |
| **`PickerShell`** (HOLODEX-240 follow-up) | Component + a11y | Vitest + Playwright | Shared dialog chrome extracted out of `EntityPicker`/`CategoryPicker`'s 100%-duplicated modal (§ split below) — `trapTab` wraps Tab/Shift+Tab at both DOM boundaries; trigger focus is captured on mount and restored on unmount (**known pre-existing gap, not a regression**: driven-browser QA this session found focus lands on `<body>` rather than the trigger on both the pre- and post-extraction code — the trigger element is already gone from the DOM by the time `onMount`'s cleanup reads `document.activeElement`, byte-identical before/after; tracked in §11, not silently fixed as a drive-by); Escape and backdrop-click both call `onclose`; the `merge-rise` animation scopes correctly (`getComputedStyle(dialog).animationName` resolves) in **all 3 skins** with 15–18:1 heading contrast measured this session |
| **`EntityPicker` / `CategoryPicker`** (F43 + HOLODEX-240, sharing `PickerShell`) | Component/Interaction + a11y | Vitest + Playwright | Manually driven-browser QA'd this session post-extraction (Cinémathèque/Broadcast/Brutalist): `EntityPicker`'s merge flow (step 1 search → step 2 informed confirm → Back returns to step 1, title unchanged across steps) and `CategoryPicker`'s `mode="add"` (roving-tabindex reaches the trailing `+ Create "{query}"` row, `optionCount` spans results-plus-create) render and function correctly through the shared shell; **not yet QA'd this session**: `CategoryPicker`'s `mode="remove"` (no create row, the Manage-bar's "None of the selected tags belong to a category yet." zero-state hint), and the tag pill ⋯ menu's single-tag "Add to category…" entry point |
| **`/tags` unified type filter + search** (HOLODEX-240 §1) | Component/Interaction | Vitest + Playwright | All/Tags/Categories segmented control (`SortToggle`'s shell reused, plain buttons no `radiogroup`) narrows the grid; the new search input (`aria-label="Search tags and categories"`) filters both types client-side over the unpaged lists, `aria-live="polite"` results-count line matches `EntityPicker`'s status-line copy pattern; **not yet driven-browser QA'd** (HOLODEX-240.md "Up next" #1) |
| **Category pill — plain + Manage-mode asymmetry** (HOLODEX-240 §2) | Component/Interaction + visual | Vitest + Playwright | Plain pill: accent border + `aria-hidden` tag-glyph icon + `tagCount()` badge (never a video count), visually distinguishable from a tag pill without relying on filter state; **Manage-mode asymmetry is the one place a reader could mistake it for a bug** — a category pill's body still **navigates** to `/categories/{id}` while `manage` is on (unlike a tag pill, which toggles selection), it is **never selectable**, and its ⋯ menu carries only **Rename**/**Delete** (no Merge/alias/parent); Delete opens `ConfirmDialog` naming the affected tag count, consistent with the trash "Delete permanently?" copy shape; **not yet driven-browser QA'd** |
| **`/categories/{id}` detail page** (HOLODEX-240 §3, new route) | Component/Interaction + visual | Vitest + Playwright | Deliberately sparse — no `EntityVideos`, no ancestor breadcrumb, no video-count hero line (all confirmed non-goals); member-tag chips mirror the media page's Tags-section idiom (owner-only add/remove, same near-miss nudge card); non-owner sees read-only chips, no rename button; rename reuses the tag ⋯-menu's exact inline `<form>`; **not yet driven-browser QA'd**, and the shared `TagChipList` extraction the handoff flagged (§3, "worthwhile... not a blocking requirement") is still open — today it's bespoke copy on both pages |
| **Browse-page "Categories" facet** (HOLODEX-240 §5) | Interaction | Vitest + Playwright | A fourth `FacetFilter`, zero component changes — `Option.video_count` is optional and already suppressed when falsy, so `categoryOptions` simply omits the field (categories have no aggregate count); selecting a category ORs in its member tag ids server-side, combining with other facets (Tags, Studios) the same way two Tags selections already do; **not yet driven-browser QA'd** |
| **Detail-page poster binding swap** (F53, HOLODEX-253, planned) | Component/Interaction | Vitest + Playwright | `media/[id]/+page.svelte`'s `<video poster>` binds to `video.poster_url` instead of `video.thumbnail_url` (single-line change, no new component/state); mtime-based `?v=` cache-busting inherited from the existing thumbnail-reload mechanism with no new plumbing; `VideoCard.svelte`'s list binding is asserted unchanged (regression guard for this feature's own Goal #2) |
| **Enrich-picker seed value swap** (F54, ADR-080, HOLODEX-254, [design handoff](design/configurable-provider-search-patterns-handoff.md), planned) | Component/Interaction | Vitest + Playwright | **Zero `EnrichPicker.svelte` diff** — confirmed at the file level in the design handoff, not just behaviorally; the only change is `media/[id]/+page.svelte`'s `entityName` prop *value* (`enrich_queries?.[provider.name] ?? sanitizedFallback` instead of the raw `video.title`), a data change with no new markup/token/CSS. `person/[id]` and `studios/[id]` keep `entityName={person.name}`/`entityName={studio?.name}` **unchanged** (F54 is video-only, spec Non-Goals) — asserted as an explicit regression guard, not left implicit. The picker's existing auto-search-on-open and single-strong-match auto-apply (F22.5b/RD1) fire against the new seeded value unchanged; a pattern- or sanitizer-seeded query is *more* likely to land the auto-apply path, the intended effect rather than a new code path. Optional P1 transparency caption (if built): renders only when the seed differs from the raw resolved title, copy `"Pre-filled from {search pattern\|filename cleanup}."`, hides on first `oninput` |
| **Enrich-picker "Searched" caption** from `/resolve` `searched[]` (ADR-095 D6, F54 FR9, HOLODEX-369, [design handoff](design/structured-resolve-hints-searched-caption-handoff.md), [QA checklist](design/structured-resolve-hints-searched-caption-qa-checklist.md) — **supersedes the "optional P1 caption" clause of the row above**. Shipped 2026-09-11: the state table is the pure `searchedCaption.ts` helper under Vitest (13 cases, §2 of the checklist); the DOM/a11y/three-skin/stressed items were measured live via `javascript_tool` against the enrich stub's `stress` cascade; the §12 assertion is HOLODEX-372) | Component/Interaction | Vitest (+ §12 harness for the stressed state, HOLODEX-372) | `EnrichPicker.svelte` gains one block between the `aria-live` status `<p>` and the listbox: no `searched` key or empty array ⇒ **no element** (not an empty `<p>`); one entry ⇒ `Searched` + the entry, **no** toggle; ≥ 2 ⇒ first entry + a `+{n} more` `<button>` with `aria-expanded="false"` and `aria-controls` → an `<ol>`; activating ⇒ `aria-expanded="true"`, label `show less`, `<ol>` lists **every** entry in issue order (first entry repeats — the list is the record, the line is the summary); collapses again on the next response. Hidden while `loading`, on `error`, under 2 chars, and **at once on `oninput`** (before the debounce) — the caption describes the last response, not the current text; the stale-response guard that protects `candidates` also protects `searched`. The status `<p>` must **not** contain the caption text (nothing live-announced). Tab order: search box → `+N more` (only when present — asserted absent from the order with one entry) → active result row → None of these match → ✕, with `trapTab` **unchanged**. Tokens: label/toggle `text-muted`, entry `text-ink` (the query is content; muted at 12 px is the picker's contrast floor), `.btn-quiet` on the toggle, `truncate` + `title={entry}` on every rendered entry — a 600-char entry renders one line high. Stressed: ten entries expanded ⇒ the `<ol>` scrolls within `max-h-24` and the dialog stays ≤ 80 vh with the candidates `<ul>` still laid out (§12 geometry assertion, not a screenshot); no horizontal overflow in all three skins. `api.ts`: `enrichVideoResolve` returns `searched?: string[]`; the person/studio/film callers compile unchanged. Batch path: **no** `JobHistory.svelte` change — the existing detail `<p>` shows `searched: a · b`; assert the rendered text contains no path separator |
| **Enrich-picker `details` reveal** from `candidates[].detail` (F61, HOLODEX-380, [design handoff](design/candidates-detail-handoff.md), [QA checklist](design/candidates-detail-qa-checklist.md) — **shipped 2026-09-13**) | Component/Interaction | Vitest (pure helper) + live `javascript_tool` measurement + §12 harness (one assertion) | **The rule is a pure module** (`web/src/lib/candidateDetail.ts`, 9 cases): `collisionOpen` opens every candidate that carries `detail` **and** shares a normalized label (`trim` + collapse internal whitespace + case-fold — `harbor  lights` collides with `Harbor Lights`) with ≥ 1 other; a distinct label stays closed however much `detail` it carries; a same-label member **without** `detail` is absent from the map (no toggle to be open); a pre-F61 response opens nothing; `hasDetail` treats `[]` and a missing key alike. **The component has no test harness** (the caption row above set the precedent), so the checklist's §2.4–2.7 / 2.9–2.10 items were **measured live** against the enrich stub's `twins` (collision) and `flood` (distinct) personas in all three skins via computed style and `getBoundingClientRect`: 7 of 8 `twins` rows open on first render and the no-`detail` eighth has no toggle; a real click on `hide details` collapses the row and the dialog **stays open** (toggle never confirms); `aria-expanded` flips and the `<ul>` leaves the DOM; ↓ from row 1 moves the roving focus to row 2 with row 1's collapsed state and row 0's open state both preserved; the toggle is collected by `trapTab`'s existing `button` selector (asserted in the stop list, no selector change); `flood`'s 25 rows all start collapsed, its 8-line row and its 256-char row (truncated, `title` = full text) sit inside the listbox's scroll box after scrolling to the last row, dialog overflow 0; line contrast against the **active** row's `bg-surface-2` 4.71 / 5.47 / 5.88 (Broadcast / Brutalist / Cinémathèque), the toggle's `text-decoration-style` is `dotted` and both inherit the skin's `font-ui` (monospace in two skins). **What the live run found**: an inline-block `<button>` placed directly in the `<li>` sat on the baseline with its own descent gap — a collapsed row measured 74.5px where one 16px text line should have made it 66.6px; the actions line became a `flex items-baseline` row (the caption's own idiom) and parity held exactly. That number is now `collapsed-detail-row-costs-one-line` in §12.4 (re-based to 76 once §4.6 added `py-1`). A row without `detail` keeps its **exact** DOM (the `view source ↗` link renders through a snippet in both branches) |
| **Enrich-picker candidate thumbnail** from `candidates[].image_url` (F64, HOLODEX-406, [design handoff](design/candidates-image-handoff.md), [QA checklist](design/candidates-image-qa-checklist.md) — **shipped 2026-09-17**) | Component/Interaction | Vitest (pure helper) + live `javascript_tool` measurement + §12 harness (three assertions) | **The rule is a pure module** (`web/src/lib/candidateImage.ts`, 4 cases): `showThumb` is true only for an http(s) `image_url` whose row has not failed — `isHttpUrl` belt-and-suspenders like `profile_url`, so `javascript:`/`data:`/`""` never reach an `<img src>` even if one slipped the server. **The component has no test harness** (F61 precedent), so the checklist's §3 ran **live against the enrich stub** on the studio page (the AMV testbed lifts no people; the picker is one shared component, so the surface is the same) in all three skins: `twins` walks every slot state — rows 0–3 `<img>` 40 × 60 with `alt=""`, `loading="lazy"`, `referrerpolicy="no-referrer"`, computed `object-fit: contain`; row 4 the 64 × 16 logo in the same 40 × 60 box (letterboxed, plate visible); rows 5 (404 → `onerror`), 6 (foreign host, **absent from the wire**, verified on the fetched JSON) and 7 (no key) on the monogram `H`; the label's `x` is 98.4 on all eight rows; the slot is `aria-hidden`, has no `tabindex`/`role`/handler and adds no stop to `trapTab`'s list; clicking the image applied the candidate and neither `/thumb/` nor `image_url` appears in the entity page afterwards. **F61 interplay**: with a row's `detail` expanded the slot's `top` equals the label's before and after, and the `<ul>` left edge equals the label's (it lives inside the text block). **`flood`**: 25 rows all exactly **76.0** (the slot floor equals the F61 text stack, so pictured and no-detail rows match), last row inside the listbox scroll box, dialog overflow 0; all 25 thumbs requested at render — Chrome's lazy margin covers the list, recorded not asserted. **Three skins** — monogram `text-logo-plate-ink` on `bg-logo-plate` contrast **12.17 / 13.02 / 15.27** (Cinémathèque / Broadcast / Brutalist), plate radius 2 / 0 / 0, `font-display` per skin, and the plate reads the same over the active row's `bg-surface-2`. **375 px**: dialog 343, text block 232, label truncates, match text visible, horizontal overflow 0. **What the live run found**: nothing in the component — but the *harness* run did: the stub's portraits were the slot's own 40 × 60 and masked the `w-10` mutation (§10, §12.4); they are 80 × 120 now |
| **`/tags` create pill + inline form** (HOLODEX-243, [design handoff](design/tag-category-create-affordance-handoff.md)) | Component/Interaction + visual | Vitest + Playwright | Dashed `+ New` pill renders **first** in the grid, owner-only, survives the type filter and an active search query (it's a control, never a filtered result) and — the regression the handoff calls out by name — stays visible on the **zero-tags-zero-categories empty state**, which requires hoisting it above the existing `{#if loading}…{:else if empty}…{:else}` branch (today's empty branch skips the whole grid `<div>`); expanding renders the Tag/Category toggle (**always resets to Tag**, never sticky) + name input + accent submit + ghost cancel + `text-warn` error slot, reusing the exact rename/alias form shape; submit **branches by type** — tag creation calls `resolveOrCreateTag` (silent resolve-or-create; an exact-name match is a no-op success, not a conflict) then runs the existing post-success near-miss check (`api.nearMiss('tag', …)`, same card as the media page's `+ Add tag` flow), while category creation calls `createCategory` and surfaces `submitCatRename`'s verbatim 409 collision copy with **no** near-miss step; `createBusy` guards a rapid double-submit; cancel collapses to the dashed resting state without a request; **implemented and manually driven-browser QA'd this session** across all 3 skins (dashed-pill contrast, popover positioning, collision error, near-miss "Merge them in"/"Keep both", empty-search survival, owner-gating, Escape-closes-and-restores-focus) — **no automated Vitest/Playwright coverage yet**, tracked in §11 |
| **Tag detail hierarchy & categories card** (HOLODEX-259, [spec](specs/tag-detail-hierarchy-and-categories.md), [design handoff](design/tag-detail-hierarchy-reparent-confirm-handoff.md)) | Component/Interaction + visual | Vitest + Playwright | New "Hierarchy & categories" section on `tags/[id]/+page.svelte`: **Parent** (chip + existing-tags-only typeahead, `× Clear`, cycle-guard copy shared verbatim with `/tags`' Manage-mode control via the new `web/src/lib/tagHierarchy.ts` `findTagByName`/`cycleMessage`, extracted out of and now reused by both surfaces); **Children** (chip list + resolve-or-create "+ Add child" that **attaches immediately** for a brand-new name or a childless root, but interrupts with the design handoff's `ConfirmDialog` (`variant="destructive"`) when the resolved name already has a parent and/or children of its own — decision tree asserted: new/childless-root → no dialog; has-parent-only / has-children-only / has-both → each renders its own copy variant; Cancel **preserves the typed input** and returns focus to the add-child input, never clears it); **Categories** (chip list + `CategoryPicker` `mode="add"` single-tag). Read states (shared `entityChip`/`plainLink` snippets) render for every visitor; only the `+ Add`/`×` affordances are owner-gated — absent from the DOM, not merely disabled. **Manually driven-browser QA'd this session** across all 3 skins (Cinémathèque/Broadcast/Brutalist; via `javascript_tool` DOM manipulation, since `computer`'s click-by-coordinate and `screenshot`/`zoom` were unreliable in this environment): set/clear parent, immediate-attach child, all three reparent-confirm copy variants incl. cancel-preserves-input-text and refocus-to-input, remove child, add/remove category, and owner-view toggle hiding every mutation affordance while read states stay visible. **No automated Vitest/Playwright coverage yet**, consistent with §0's standing frontend-automation gap — tracked in §11 |
| **Unified nav search — `SearchResultsPanel` + `navSearch.svelte.ts`** (HOLODEX-249, [spec](specs/nav-search-live-filter.md), [handoff](design/nav-search-live-filter-handoff.md)) — **pre-implementation, target coverage** | Unit + Component/Interaction + a11y | Vitest + Playwright | `navSearch.svelte.ts`: NS2's scope-matching function is **pure and table-driven** — every (current-page-scope, selected-tab) pair maps to `in-place` or `overlay` with no DOM, so it gets a plain Vitest table test independent of any component; default-tab-on-load matches the page's declared scope. `SearchResultsPanel.svelte`: debounced query (fake timers, assert exactly one fetch per settled keystroke burst); **3-rows-then-"View all N"** grouping on the All tab vs. the flat 8-row cap on a single-scope tab (handoff Part B); empty-groups omitted, zero-match state, skeleton-then-real-rows with no layout shift; roving-tabindex over result rows mirrors `EnrichPicker.svelte`'s existing pattern (Arrow Up/Down, Enter activates, Escape closes **without** touching `searchTerm` or in-place filter state — NS5's explicit non-goal); tablist uses real `role="tablist"`/`role="tab"`/`aria-selected` (not the header's `role="group"` toggle-button idiom) with its own roving tabindex, Arrow-Left/Right cycling, automatic activation. **Regression guard (NS4)**: the Media (`/`) and Tags (`/tags`) pages each render **exactly one** text-search affordance in the DOM post-change — assert the old inline `#q` / `query` inputs are gone, not just that the nav box still works. **Per-page mechanics (NS3)**: Media's filter stays URL-synced server-side (`filtersToParams`/`paramsToFilters` round-trip unchanged); People/Studios/Tags filter client-side via the shared `filterByName` utility. **Detail-page video lists (NS6, promoted P1→P0 per the handoff) — implemented**: `pageScopeFor` maps `people/[id]`/`studios/[id]`/`tags/[id]` to the Videos scope (table-tested in `navSearch.test.ts`, incl. the negative case — `categories/[id]` has no video list and stays scopeless). The filtering itself lives once in the shared `EntityVideos.svelte` (not copy-pasted into the three `+page.svelte` callers, which keep passing their raw `videos`/`empty` unchanged) — it filters via `filterByTitle` (`format.ts`'s title-keyed twin of `filterByName`, unit-tested in `format.test.ts`) with **zero** network calls beyond the page's original fetch, and swaps the empty state to a query-aware `No videos match "…".` message. Verified live against `backend-amv` (person + tag detail pages, incl. tab-mismatch revert and clear-to-restore); no live studio fixture in that dataset, so the studio page is covered by the same `pageScopeFor` table test plus type-check, not a live click-through. **`/search` page reuse (handoff Part E)**: same `SearchResultsPanel` renders as the page body, unwrapped from `absolute`/`fixed` positioning, no "View all" cap, no dismiss-on-outside-click. **All 3 skins**: group-header `text-muted uppercase` treatment and skeleton bars verified against Broadcast's blue surface and Brutalist's near-black/lime combination; mobile `<640px` fixed full-sheet layout (no horizontal scroll, 5 tabs fit 375px) is the primary regression target per the spec's stated mobile pain point. **Status**: spec + design-handoff done (this row records target coverage before code exists — see §11 if implementation stalls) |
| **Poster View for People** — `PersonViewToggle`/`viewPreference.svelte.ts`, `PersonPosterCard`, `PersonPosterGrid` (F55, HOLODEX-255, [spec](specs/people-poster-view.md), [design handoff](design/people-poster-view-handoff.md)) — **pre-implementation, target coverage** | Unit + Component/Interaction + a11y | Vitest + Playwright | `viewPreference.svelte.ts`'s `readView`/`writeView` are **pure and table-driven**, mirroring the shape `sortPreference.svelte.ts`'s `readSort`/`writeSort` would need if it had its own test today (it doesn't — no `sortPreference.test.ts` exists yet, per §0's standing frontend-automation gap, so this is new coverage, not a mirrored regression guard): missing/unset key → `'list'`; a malformed/unknown stored value (`"grid"`, `""`, corrupted JSON) → `'list'`, never throws; a valid `'poster'` round-trips through write→read. `PersonPosterCard`: conditional border is driven by `person.poster_version`, **never** `person.headshot_version` (the P0-6 regression — assert with a fixture person carrying a headshot but no poster: card must still render **with** the placeholder border); `:focus-visible` ring renders on Tab focus but **not** on a mouse click (regular `:focus`) — the two must be visibly distinguished in the DOM/computed-style assertion, not just "some ring appears." `PersonPosterGrid`'s density formula (`min(mediaDensity.value * 2, viewportTierCap.value * 2)`) asserted **in lockstep** with `density.svelte.ts`'s real `TIERS` table at every breakpoint (1536/1280/1024/480px), not a hand-copied literal table that could silently drift from RD8's stated 2:1 ratio if `TIERS` changes. **Keyboard-focus adversarial check (RD4) — genuinely new coverage, no prior portrait-frame consumer has this affordance to mirror**: a full Tab pass through a populated grid reaches **every** `PersonPosterCard` (assert `document.activeElement` visits each card's `<a>` in DOM order, none skipped) and each shows a computed `outline` matching `--accent` — run in **all three skins** (Cinémathèque/Broadcast/Brutalist), since this is exactly the kind of regression that "looks right in the default skin" masks. Merge-button auto-switch-to-List-and-select-mode (handoff's Q1 resolution) is a one-line `onclick` — covered by a single interaction test, not a flow. List-view RD7 padding fix: a computed-style regression guard (`padding-top`/`padding-left`/`padding-bottom` all resolve to `0`) rather than a visual diff |
| **Completeness browse controls, remediation queue, breakdown panel** (F55/HOLODEX-260, [spec](specs/entity-completeness-score.md), [design handoff](design/entity-completeness-handoff.md)) | Component/Interaction + visual | Vitest + Playwright | Browse: the Completeness sort is retired (F90 P0-6; Most/Least enriched replace it, §44). `owner/completeness/+page.svelte` remediation queue: `CompletenessQueueRow` renders a candidate-ready row with a `ProvenanceBadge` + Apply button vs. a needs-research row with Search (and, for image facets, Upload) links — **individual apply/search/upload only, no bulk-apply** (HOLODEX-199 precedent, a deliberate v1 boundary a test must not assume away). `CompletenessPanel.svelte` per-entity breakdown card (video/person/studio detail pages, placed immediately after the page's Metadata/Details card per DD4): no score, bar or actionability line since F90 P0-6 — a Show fields / Hide fields toggle over the facets, grouped Critical/Nice-to-have; a four-state status pill — Curated (accent-outline pill), Provider (`ProvenanceBadge`, reused not reimplemented), Missing (dashed-muted pill), Not applicable (plain muted text) — **never `text-warn`** for any of the four, since none represents an error state; the DD8 not-applicable toggle renders only for `videoId && canonical === 'external_provider_id'` (video-only, single-facet v1 scope per the handoff, not a general per-facet affordance) and reuses the shared `.btn-accent`/`.btn-ghost` button treatments rather than a hand-forked variant. Manually driven-browser QA'd across all 3 skins this epic on every surface, including the not-applicable toggle end to end (pill flips to "Not applicable", `aria-pressed` tracks state, parent refetches via `onchanged`). **No automated Vitest/Playwright coverage yet**, consistent with §0/§11's standing frontend-automation gap for this project's velocity of shipped features |
| **Provider-link badge** — `ProviderLinkBadge.svelte`, `EntityVideoMeta.svelte`, person page hero (HOLODEX-266, ADR-083) | Unit (shipped) + Component/Interaction + visual (target) | Vitest + Playwright | `sortExternalLinks`/`isHttpUrl` (`format.ts`) are unit-tested today (`format.test.ts`): alphabetical-by-label ordering independent of input/backend row order, non-mutating, a degraded (no-`url`) badge sorts the same as a resolved one; `isHttpUrl` accepts `http(s)://` case-insensitively and rejects `javascript:`/`data:`/`mailto:`/non-URL strings — the same scheme gate `ProviderLinkBadge.svelte` applies before ever setting `href` (defense in depth: the backend only ever emits a validated http(s) template, but Svelte doesn't sanitize `href`). The component layer itself — `ProviderLinkBadge`'s linked-`<a>` vs. non-interactive-`<span>` branch, its brand-icon/monogram fallback, and `EntityVideoMeta`'s `·`-separated badge row on the person/studio detail pages, plus the film page's year-line mount through `NameEditControl`'s `trailing` slot (HOLODEX-393, handoff DD4) — has **no** Vitest/Playwright coverage yet, consistent with §0/§11's standing frontend-automation gap; manually driven-browser QA target: multi-badge row renders one pill per external id in label-sorted order, a degraded badge is non-interactive (no `href`, `aria-label` reads "Known to {label}" not "View … on"), all 3 skins (`rounded-full` pill legible against `--surface`/`--accent` hover); on film, the `·` and pills are absent with no ids, the owner pencil follows the pills and keeps its "Change the year" name, and the pills vanish while the year is in edit mode; on media (HOLODEX-394, handoff DD5), the single pill follows the year on the header meta row (`FHD 1920×1040 · 1:30:40 · 2016 · [IMDb]`), the row is unchanged when `external_links` is null, and a 375px viewport wraps per segment with no horizontal overflow |
| **Provider-link badge `_source_url` fallback** (HOLODEX-392, ADR-098, F63 P0-4, `internal/enrich/source_url_test.go`, `internal/api/external_links_test.go`) | Unit + Integration | Ingest (D2) is pinned over a real SQLite repo with the in-process `Fake` registered under the source name `tmdb` — provider name = namespace, the very equality D3 keys on. `TestEnrichSourceURL_StoresFirstValidValue`: a `javascript:` value is skipped, the first http(s) value is kept, extras dropped — the row is single-valued and `Service.SourceURLs` reads it back keyed by provider. `TestEnrichSourceURL_OmittedKeepsMalformedClears`: the HOLODEX-258 raw/ok rule — an enrich that omits the key leaves the prior URL (additive store), one that sends only garbage overwrites the row to empty (so `UpsertEnrichment`'s per-key upsert actually clears it), neither fails the enrich, and `Clear` removes the row with the provider's others. `TestProviderLink_Precedence` table-drives D3 on `Service.ProviderLink`: a namespace with both a template (advertised through `Fake.LinkTemplates`, persisted by `verifiedClient` on the warming `Enrich`) and a stored page takes the **template**; one with only a stored page links to it; a foreign namespace with neither is degraded even though the enriching provider stored a page (RD3); no id / nil map → degraded. The HTTP projection is covered end to end in `external_links_test.go`'s fake-provider env (now with an `/enrich` route that returns `_source_url`): `TestExternalLinks_SourceURLFallback` — a person carrying a foreign `other:1` id and a `fake:1` id attached by the real `Enrich` renders the `fake` pill with the stored URL and the `other` pill degraded; `TestExternalLinks_TemplateBeatsSourceURL` — with a `fake` template declared, the template URL renders and the stored page is inert. The enrich stub's persona table (`alpha` templates, `bravo` `_source_url`, never both — asserted by `stub.test.mjs`) makes both branches reachable in a local QA run | ~90% |
| **TMDB sidecar `link_templates` + `homepage` unwind** (HOLODEX-391, F63 P0-2/P0-3, `providers/tmdb/tmdb_test.go`) | Unit | `TestDescribeLinkTemplates` pins the `/describe` manifest shape as a **map equality**, not a presence check: exactly the `tmdb` (person/studio/film/video) and `imdb` (person/film/video) namespaces, each kind's template string verbatim — so a template drifting to a non-`{id}` shape, a kind going missing, or a namespace appearing that core has no label for fails here before `enrich.ValidateLinkTemplate` ever sees it. The `homepage` unwind (P0-3, behaviour change) is asserted in both directions on every entity kind that had the override: `TestTMDBEnrichMovie` / `TestTMDBEnrichStudio` / `TestTMDBEnrich` (person) want the entity's **own** site when TMDB has one, and `TestTMDBEnrichMovieNoPoster` / `TestTMDBEnrichStudioNoWebsite` / `TestBuildEnrichResponseFallsBackToProfilePath` (person) want the key **omitted** — not the TMDB page — when it does not, which is the double-link the epic exists to remove (core's `ProviderLink` now owns that page). Not tested here, by design: what core does with the manifest — that is `external_links_test.go`'s fake-provider env (row above), which persists templates through the real `verifiedClient` side effect | ~95% |
| **Two-tier field editing — `SourceBadge.svelte`** (F56, HOLODEX-268, epic HOLODEX-267, [spec](specs/two-tier-field-editing.md), [design handoff](design/two-tier-field-editing-handoff.md)) | Unit + Component/Interaction + a11y | Vitest + Playwright | New sibling to `SourceSelect` (not an extension of it — the design handoff's explicit rationale is that `SourceSelect`'s select-commits-immediately model is structurally what the RD6 bug below exploits), built directly on `CurationChip`'s existing `radio` mode + `ProvenanceBadge` + `f36.ts`'s `sourceChips`/`resolveSelection`. Single-expansion (F56.9) coordinated by a new module-level singleton, `expandedField.svelte.ts`, mirroring `ownerView.svelte.ts`. Rolled out to every Tier-2 replace field across all three entity pages: Person's compact and long-text fields (`people/[id]/+page.svelte`), Studio's compact and long-text fields (`studios/[id]/+page.svelte`), and Video's generic Metadata `dl` replace-field rows (`media/[id]/+page.svelte`) — including its `long_text` branch (HOLODEX-115), which renders `SourceBadge` the same way the row's other display branches already did, rather than a bespoke per-field section. Per-page Tier-1 exclusions kept on `SourceSelect` per the design handoff's Overview line ("excluding Title/People/Studio on Video and name on Person/Studio"): Video's Studio field (own header-adjacent `SourceSelect`, unconverted pending HOLODEX-271's relationship popover) and Person's `onadopt`-intercepted name field; Studio's name has no chip control at all (`AliasPanel`'s `allowRename` owns it). **At-rest parity (F56.1/F56.5/F56.6)**: a Tier-2 field with one candidate source renders the bare value with no badge/click-target, identical DOM for owner and visitor; a field with 2+ candidates renders `ProvenanceBadge` for both, badge is a `<button aria-expanded>` for owner vs. a read-only `<span>` for visitor — byte-identical at rest until hover/click (the discoverability decision resolved to **hover-only reveal**, not persistent, per the design handoff). **Stage-then-confirm (F56.2/F56.3 — the core mechanism)**: clicking the badge expands a `role="radiogroup"` chip row + Confirm/Cancel with **zero** network calls; clicking a chip, or typing+committing the inline Custom draft, changes only local staged state (assert zero `PUT`/`DELETE` decision calls); Cancel/Escape/outside-click collapses with zero calls and the field unchanged; only Confirm calls `decide()`, exactly once. **F56.4 — the RD6 bug fix, the clearest acceptance criterion — verified live**: on `backend-films` (TMDB-enriched `Oscar Isaac`, `nationality`/`birthdate`/`website` fields all RD6-pending — empty record baseline, provider chip winning with `decision.standing: false`), expanding the badge rendered the pending chip already staged; clicking **Confirm alone**, no further chip click, issued exactly one `PUT /api/v1/people/{id}/fields/nationality/decision` (verified via `read_network_requests`) and the field's `decision` flipped to `{"source":"provider:tmdb","standing":true}` on refetch (verified via `curl`). This is the direct regression test for the bug this story exists to fix, confirmed end-to-end, not just at the code level. **Tier-1 unaffected (F56.6/F56.7)**: the Name field keeps its `SourceSelect` radiogroup (`onadopt`-intercepted, scoped down per `curation/CLAUDE.md`) — verified still present and untouched. **Single-expansion (F56.9) — verified live**: expanding Website while Born was expanded-but-unconfirmed collapsed Born and discarded its stage; clicking a theme-switcher button (any click outside the expanded region) also collapses via the shared `dismissable` action. **Escape — verified live**: closes the expanded row and returns focus to the badge button. **All 3 skins — verified live** via `javascript_tool` computed-style contrast checks (screenshots time out in this environment, per §11): Confirm/Cancel text-vs-background contrast ratios were Cinémathèque 9.2:1/6.3:1, Broadcast 12.1:1/4.9:1, Brutalist 17.2:1/5.7:1 — all comfortably above WCAG AA's 4.5:1. **No automated Vitest/Playwright coverage yet**, consistent with §0/§11's standing frontend-automation gap (this codebase has no `@testing-library/svelte`/`jsdom` in its toolchain — manual driven-browser QA is the established substitute for component-level features, see the HOLODEX-259/F55/HOLODEX-266 rows above). Full QA target: [two-tier-field-editing-qa-checklist.md](design/two-tier-field-editing-qa-checklist.md). |
| **Writeback dialog as cockpit — `WritebackFormDialog.svelte`** (HOLODEX-400, epic HOLODEX-167, [design handoff](design/writeback-cockpit-handoff.md)) | Unit + live `[agent]` measurement | Vitest + driven browser | The row-class / staged-value / decide-or-not logic is pure in `web/src/lib/writebackCockpit.ts` and pinned by `writebackCockpit.test.ts` (14 cases): `isCockpitRow` (replace ∧ not `image_url`), `stagedValue` (chip value / trimmed Custom literal / nothing for an unknown key), `rowClass` (unwritable ⇒ `⊖` regardless of value; `matches` is whitespace-insensitive against the `·file` candidate; an empty file value matches only an empty staged value; no candidates ⇒ never matches), `isUnverifiable` (writable cockpit row with `in_sync` absent, ADR-093), and `needsDecision` — true for an undecided row whatever is staged, true for an RD6 pending winner, **false for a decided row whose staged pick equals the committed selection**, true when re-pointed at another chip or when a manual literal changes (whitespace-insensitive). The chooser components (`curation/SourceChipRow`, `curation/SourceRadioList`) and the dialog's focus/promotion behaviour have no component-test harness (§0/§11 standing gap) and were verified live on `backend-films` with a TMDB-enriched Dune, owner session, via `read_page` + `javascript_tool` (handoff §9): (9.1) decided manual Title pre-checked with a chip row; undecided Overview unchecked, in the disclosure, **stacked** rows; Tagline decided but `in_sync` absent → checkbox, unchecked, `Can't verify — Subtitle isn't read back from this file.`; Released RD6 → dashed `pending` chip. (9.2) ArrowLeft onto the `·file` chip demoted Title to `=` (footer `Write 0 fields`), ArrowRight back promoted it (checkbox re-rendered checked) — **focus stayed on the chip through both transitions** after two fixes found by this very check: the chooser must stay open once interacted with, and it must have a single mount point across the `=`/will-write branches, otherwise Svelte unmounts the radiogroup and focus lands on `<body>`. (9.3) `change` on the `=` Studio row opened its chooser; Custom + Enter promoted it (checkbox checked, count +1) and focus returned to the manual chip. (9.4–9.6) Write with Title (decided, untouched), Studio (Custom) and Released (pending, checked) issued **exactly two** `PUT …/fields/{studio,release_date}/decision` → 204 — none for Title — then one `POST …/writeback` → 202; the API then reported `studio` = `manual:'Legendary'` standing and `release_date` = `provider:tmdb` standing. (9.8) Tab from the Title checkbox landed on the **checked** chip, not an unchecked one — `focusables()` now excludes `tabIndex === -1` (the trap previously selected every `<button>`). Escape inside the Custom input closed only the input (dialog stayed open, focus back on the chip). (9.10) Computed-style contrast on all three skins, dialog `bg-surface` as the backdrop: checked chip border 8.7 / 11.5 / 16.8:1, checked chip text ≥ 15.7:1, unchecked chip text 5.9 / 4.7 / 5.5:1 (existing `CurationChip` styling), `text-warn` note 5.4 / 7.0 / 6.4:1, stacked checked label 8.8 / 11.6 / 16.9:1 (Cinémathèque / Broadcast / Brutalist) — all ≥ 4.5:1. `/code-review high` then found two holes, both fixed and re-verified live: a blank Custom literal (the stacked textarea stages `custom` on focus) counted as a write and would have sent `manual:''` — now excluded from count/write/decision; and re-pointing a decided row at the `·file` chip dropped the pick entirely (row became `=`, left the submit set, button disabled) — now a decision-only row: with Title decided `manual` and already in sync, `change` → `·file` chip read `Save 1 decision`, submit issued exactly one `PUT …/title/decision` → 204 and **no** writeback POST, and the API reported `title` = `file` standing. Owner feedback the same day — "the writeback should be atomic for all values … deciding should be the check action" — removed the per-row checkbox and Select all from cockpit rows: `willWrite` (6 more Vitest cases) pins that a standing decision that lags the file always writes, an undecided row writes only once touched (the RD6 pending winner untouched → never), a blank Custom is nothing, and a non-cockpit row (`image_url`, merge) is never written — the owner then asked for the last checkboxes to go too ("you only eliminated some of the checkboxes"), so those rows are read-only with a `⊖` glyph and the poster is unwritable from the dialog until HOLODEX-403; the lead group became `leadRow` (standing ∧ lags, by open-time value) so a decided-but-unverifiable row leads rather than writing from inside the collapsed disclosure. Live (Dune again): no Select all, zero `<input type=checkbox>` and zero text inputs in the dialog, Genres/Actors/Poster read "Nothing to decide here yet — not written from this dialog"; Tagline + Released (decided, `in_sync` absent) led with the `↧` glyph, Overview/Language showed `○`; clicking Language's already-highlighted pending chip and re-clicking Overview's already-checked radio flipped both to `↧` (`Write 4 fields`); submit issued exactly two `PUT …/{overview,original_language}/decision` — none for the two already-decided lead rows — then one writeback with 4 fields. Then the **golden-record** reframe (owner, 2026-09-19 — "make it clear which data is available, which can and cannot be written to a file, and what the current decision is"): `savesDecisionOnly` (5 more cases) pins the second destination — an unmapped field decided here saves to Holodex only, a re-point at the file value likewise, an untouched row never, a writing row rides its decision with the write — and `willWrite` now defers to `isBlankCustom`. Live: zero `text-warn` lines; the four ADR-093 rows read `not read back` on the file chip (stacked: `Not read back from this file`) with `↧`; the four unmapped rows (Runtime/Status/Website/External ID) gained a chooser and `no file tag for this container` on the header; picking Runtime's tmdb chip flipped `○` → cylinder and the footer to `Write 4 fields, save 1 decision`; Write issued one `PUT …/runtime/decision` and a writeback carrying only the four mapped fields. Screenshots time out in this environment (§11); §9.11–9.12 `[human]` remain for the owner. | Pure helpers ~100%; dialog/chooser live-verified, no automated component coverage |
| **Poster row as an image-tile chooser + ledger-witnessed image sync** (HOLODEX-403, [ADR-101](architecture/archive/ADR-101-ledger-witnessed-image-sync.md), [design handoff](design/writeback-poster-chooser-handoff.md)) | Unit + Integration (repo) + live `[agent]` | Go test + Vitest + driven browser | **Backend.** `TestResolveFields_ImageSyncFromLedger` pins ADR-101 D1 on a decided `image_url` field: no ledger loaded → `in_sync` nil; a ledger with no row for the field → nil; newest write equals the decided URL → true; another URL → false; an undecided image field stays in sync by construction and never consults the ledger; a *text* field with a ledger entry keeps the file read-back (decided `TMDB Title` vs file `filename_title` → false, ledger ignored). `TestLastWrittenValues` (repo, real SQLite) returns the newest row per `field_key` for one video only, and an empty map — not an error — for a video with no writes. The witness is loaded on the media detail only (`getMedia`), a failed load logs and degrades to unknown. **Frontend.** `writebackCockpit.test.ts` gains: `isCockpitRow` admits `image_url` (`isImageRow` distinguishes it); `needsDecision` treats an image row like any other; `willWrite` writes a picked provider tile, never an untouched one, never the `·file` pick (which `savesDecisionOnly`); and `rowClass` lets the backend's `in_sync: true` stand in for the file value when the staged pick is still the resolved winner — keyed on `in_sync`, not display, so a poster the allowlist degraded to text is still witnessed (a `/code-review` finding) — **and only for a standing decision** (HOLODEX-433): the resolver reports `in_sync: true` for every *undecided* field by construction, and the ungated clause read an undecided provider poster as `matches`, so picking its tile saved a decision and never wrote (same for every undecided provider-winning text row). One more `rowClass` case pins undecided + `in_sync: true` ⇒ `write` for an image row (`standing: false` and no `decision`) and a text row; live on Black Dynamite (MP4, TMDB, undecided): footer `Write 1 field to file`, one decision PUT + writeback 202, job landed in ~40 s with the file's `CoverArt` at the TMDB original's byte size and `in_sync: true` on the now-standing decision. The tiles also stopped cropping (`h-20 w-auto min-w-14 object-contain`, no `object-cover`): live geometry 56×80 for a 2:3 poster (ratio preserved to the border), 280×80 for a 320×90 probe, a 1:4 probe letterboxed inside the 56 px floor, a 404 probe kept a 56×80 box — identical on all three skins; the collapsed `=` row's thumbnail got the same treatment (`h-8 w-auto min-w-6 object-contain`: 24×32 for the 2:3 poster, 110×32 for the 320×90 probe, 24 px floor for the tall and 404 probes, three skins). **Live on `backend-films` (Dune, TMDB, owner session, this worktree's own servers):** the Poster row renders tiles — `·file` showing the served poster, `·tmdb, pending` dashed, no Custom, no checkbox, `→ cover.jpg` on the header, `○` gutter; clicking the tmdb tile → `↧`, `Write 1 field to file`; Write → `PUT …/fields/poster_url/decision` + writeback 202; the job took ~3 min (download + 21 GB attachment replace), after which `file_writebacks` holds the URL and the API reports `in_sync: true`; re-open → `=` (`tmdb poster — matches the file`, thumbnail, tiles behind `change`); `change` → `·file` tile → cylinder + `Save 1 decision`; back to `·tmdb` → `=`. Upload case: `POST …/poster` then re-open → `·file` tile is the `cover art / in file` placeholder and the ADR-049 note is present (upload deleted afterwards). Keyboard: focus on the checked tile, ArrowLeft staged `·file` and moved focus, Escape closed the dialog. Three skins: checked tile border 8.7 / 11.5 / 16.8:1, captions ≥ 4.67:1, placeholder and note ≥ 4.67:1. `/code-review high --fix` found the degraded-display witness gap and a standing manual literal with no tile (group unreachable by Tab) — both fixed. Screenshots time out (§11); §8.9 `[human]` remains. | Resolver/repo paths ~100%; chooser live-verified, no automated component coverage |
| **MKV cover writeback replaces a cover of another format** (HOLODEX-484) | Unit + Integration | Go test (`-tags integration` for ffmpeg) | `buildFFmpegArgs` takes the input's streams (`probeStreams`, ffprobe). `TestBuildFFmpegArgs_ReplacesCoverOfOtherFormat` pins that writing `cover.jpg` excludes an existing `cover.webp` / `cover.png` / `COVER.PNG` / `cover.jpg` by its exact probed name and labels the new attachment `t:0`. `TestBuildFFmpegArgs_KeepsNonCoverAttachments` pins that fonts, `small_cover.*` and a filename unsafe for ffmpeg's `m:` specifier survive, are never relabelled, and push the new cover's `-metadata:s:t:N` past them. `TestWriteMKVWithFFmpeg_ReplacesOtherFormatCoverKeepsFont` (integration, real ffmpeg) writes over a file carrying `cover.webp` and a font, and asserts exactly `cover.jpg` (image/jpeg) and the font remain. Without the fix it reproduces the field error "Attachment stream N has no mimetype tag". |
| **mkvpropedit cover writeback replaces a cover of another format** (HOLODEX-485) | Unit + Integration | Go test (`-tags integration` needs MKVToolNix) | `TestCoverDeleteArgs` pins that writing `cover.jpg` deletes every same-role cover (`cover.webp`, `COVER.PNG`, `cover.jpg`, even a name ffmpeg couldn't select) by `--delete-attachment =UID`, falling back to `name:` when mkvmerge reports no UID, and never touches fonts or `small_cover.*`. The HOLODEX-484 integration fixture (`cover.webp` + font) is shared: `TestWriteMKVWithMkvpropedit_ReplacesOtherFormatCoverKeepsFont` asserts the same one-cover, font-kept result on this path. CI does not run integration tests; verify in a Debian container with `ffmpeg mkvtoolnix` installed. |
| **Media-tool suites run inside the built runtime image** (ADR-117, HOLODEX-486) | Integration (in-image) | `make test-image` (Docker only) | The runtime image (trixie, ffmpeg 7.1, exiftool 13.25, MKVToolNix 92) now sends production MKV writes down the mkvpropedit path. `make test-image` builds the image, compiles the `writeback`, `thumbnail` and `metadata` tests (with `-tags integration`) into static linux test binaries, and runs each inside the image, so every tool is the image's own version. The genre/edition/part round trips therefore exercise the **mkvpropedit** backend for MKV and the **image's exiftool** for readback. That is how D1b was caught: on bookworm, exiftool 12.57 couldn't read Tags that mkvpropedit had moved past the clusters, and four MKV round trips failed that had passed against host tools. `TestWriteMKVWithMkvpropedit_DeletesTitle` pins ADR-117 D5 (a Title delete removes the Segment Info title, no panic). CI doesn't run it yet (HOLODEX-487), so run it before any release that changes the `Dockerfile` or those packages. |
| **mkvpropedit tag writes land beside per-track tags** (HOLODEX-488) | Integration (in-image) | `make test-image` | `TestWriteMKVWithMkvpropedit_WritesTagsBesidePerTrackTags` muxes a clip with `-fflags +bitexact`, so it has TrackUID-targeted Tags and **no** untargeted Tag. That is the shape where `--tags global:` refused the merged document (`No changes were made.`, exit 0) and every non-Title field was silently dropped. The test writes PUBLISHER and GENRE, then reads the file back with `mkvextract tags`: both values are present and the track Tags survive the `all:` replace. It fixes one fixture precondition, which makes it fail loudly rather than pass vacuously. It was confirmed red against `global:`, where the new no-op check turns the refusal into an error. |
| **A cover mkvpropedit moved past the Clusters is read back** (HOLODEX-506) | Unit + Integration (in-image) | Go test · `make test-image` | A larger replacement cover can't fit the old Attachments slot, so mkvpropedit appends it after the Clusters, where exiftool's default Matroska read (it stops at the first Cluster) can't see it. `TestExtractCoverArt_ReadsCoverRelocatedByMkvpropedit` (thumbnail, with metadata) builds that file with a noise JPEG that can't fit and swaps it in by UID. It asserts that `metadata.Extract` reports `HasCoverArt` and that `extractCoverArt` returns the new cover's exact bytes. It was confirmed red on both assertions without `-ee` in trixie (exiftool 13.25, mkvpropedit v92). `TestMatroskaSeekArgs` pins the gate on the host: `-ee` for Matroska extensions in any case, never for MP4, where it would walk every timed-metadata sample. |
| **Tags written to an MKV are seen by every exiftool reader** (HOLODEX-505) | Integration (in-image) | Go test · `make test-image` | On an ffmpeg-muxed MKV with no title, a write of Title plus a larger tag set leaves the Tags element where exiftool's default Matroska read can't find it. Title still reads, so nothing looks wrong. The post-write re-read then saw no Genre and unlinked every file-sourced tag from the video. `TestWriteMKV_TitleAndTagsReadBackEverywhere` (writeback, with metadata) replays that write and asserts three readers see the written tags: the scanner's `Extract`, `ReadCurrentValues` (pre-write snapshot and Genre-delete check) and `ReadTagKeys` (Keywords/Category filter). Without `-ee` it was red on the two writeback readers in trixie (exiftool 13.25, mkvpropedit v92); the scanner half was already fixed by HOLODEX-506. |
| **A long media title is edited in place, unclipped** (HOLODEX-512, [handoff](design/title-edit-in-place-handoff.md)) | Live `[agent]` | `svelte-check` · browser (stress fixture, `backend-stress` + `web`) | The title's rename field is a `NameEditControl` `multiline` textarea in the heading's type, and the page wrapper takes `has-[form]:basis-full` while editing. Checked live: at 1280px a 71-char title opens at the full 696px row in Fraunces 24px, select-all on open; at 375px the 1,575-char stress title fills the 327px column with no page overflow and no inner scroll (height includes the border); Enter submits and a pasted `\n  pasted line` is PUT as one space; Esc cancels and focuses the pencil; at rest the `+ Set edition`/`Part` pills sit beside the title, wrap beneath while editing, and come back on cancel; the Person heading still opens the single-line input. No component-test harness exists for Svelte components here, so this is a QA row, not a regression test. |
| **The media delete confirm never outlives its video** (HOLODEX-529) | Unit (source shape) + live `[agent]` | Vitest · browser (stress fixture, `backend-stress-9300` + `web-9300`) | The media route component is reused across `/media/A → /media/B`, and in a run playback continues behind the modal, so `ended` advanced to the next item and the still-open dialog named it (Confirm would have trashed it). `deleteConfirmReset.test.ts` pins that the per-id load effect resets `confirmMode`, `deleteMenuOpen` and `deleteBusy` — the last because a successful delete never clears it and, in a run, its `history.back()` lands on another `/media` item. `confirmDelete` also drops an in-flight result once `pageGeneration` has moved on. Live: a Play all run, Move to Trash open on item A, a dispatched `ended` advanced to B; with the reset commented out the dialog re-titled itself to B's name, with it the dialog closed. No component-test harness exists for Svelte components here, so the structural test guards the reset and the run case is a QA check. |
| **Person Details fold** (HOLODEX-539, [design handoff](design/person-details-fold-handoff.md)) | Unit (source shape) + live `[agent]` | Vitest · browser (`backend-films` + `web`) | The Person page Details field list starts closed for owner **and** visitor (unlike the media Metadata fold). `people/[id]/detailsFold.test.ts` pins five things: closed at rest with no owner gate, clipped and `inert` rather than unmounted (so `#field-*` ids exist), a disclosure button with `aria-expanded`/`aria-controls`, a reset in the per-id load effect, and a `#field-*` landing that opens the fold only for a row inside it, keyed on `$page.url.hash`. Live: the landing is asserted the HOLODEX-398 way, with `elementFromPoint` hitting the row (not that the row exists), for a same-page hash change and a fresh load, as owner and visitor. A hidden agent pane runs no animation frames, so the `max-height` transition stalls at 0 there. Watching the animation is a `[human]` item. |
| **A writeback job never reuses a finished job's id** (HOLODEX-510) | Unit (migration + repo) | Go test | A job with no caller batch id snapshots under its own id. The queue deletes a job's row on success, and a plain `INTEGER PRIMARY KEY` then gave the next job that same id. That job found the earlier snapshot and skipped its own. `TestMigration0057WritebackQueueAutoincrement` runs 55 → 57 → 55 → 57 and asserts four things: a live row survives each rebuild, the first new id is above every all-digit batch id in `file_writeback_snapshots` and `job_runs` (caller ids like `merge-…` are ignored), and a deleted job's id is never given out again. `TestEnqueueWritebackNeverReusesAFinishedJobsID` drives enqueue, finish and enqueue through the repo; it was red without 0057. |
| **Tag-sync progress counts every job, live** (HOLODEX-595) | Unit + live `[agent]` | Go test · Vitest · driven browser | **Worker:** `TestQueue_SnapshotReadFailureKeepsBatchID` runs a two-video batch whose pre-write snapshot read fails, with one write succeeding and one failing. `GetWritebackBatchStatus` must read done 1, failed 1. Before the fix the worker cleared the run's `batch_id` when the snapshot failed, so the batch read 0/0 forever. **Poller:** `waitForWritebackBatch` in `writebackJob.test.ts` passes every fetched count, settled or not, to `onProgress`, which feeds the dialog's bar. Both tests were red before the fix. **Live** (`backend-stress-open-9700` + `web-9700`): syncing a 46-video stress tag moved the dialog through `0, 1, 2, 4, 7, 11, 16, 25, 35 of 46` and ended at `0 updated, 46 failed` with Close. Every write fails there because the fixture has no media files. |
| **Read-back-gap fields are ledger-witnessed and visible to the owner** ([ADR-119](architecture/archive/ADR-119-ledger-witness-for-readback-gaps.md), HOLODEX-489, [handoff](design/readback-gap-handoff.md)) | Unit + Integration + live `[agent]` | Go test · Vitest · driven browser | **Resolver:** `TestResolveFields_ReadbackGapSyncFromLedger` is a table over a decided gap field. With no ledger row it is unknown, with the decided value it is in sync, and with another value it is out of sync. The ledger also decides when a `file:` source reads a *different* tag. A field outside `Options.ReadbackGaps` keeps the file read-back, and an undecided field stays in sync by construction. **Writeback:** `TestReadbackGaps_HintSpellings` pins the owner-facing spellings: `Year`, not `year`, and `DiskNumber,partnumber` for `part`, deduped across containers. **API:** `TestReadbackGaps_OwnerEndpointAndReloadCount` covers `GET /owner/readback-gaps` returning 401 without the token and 200 with the gap, plus the reload-config `readback_gaps` count. `TestReadbackGaps_DetailLedgerWitnessAndHint` covers a decided gap that is unknown before a write, carries `readback_gap` for the owner only, and reads `in_sync: true` once a ledger row lands. It was mutation-checked: unwiring `opts.ReadbackGaps` in the detail handler turns it red. **Frontend:** `readbackHint` in `writebackCockpit.test.ts` shows the hint only on a decided, unknown, writable gap row. **Live** (worktree backend on :9310 with a scratch MKV and a gap mapping): the dialog hint renders in `--muted` (`rgb(155,144,130)`, not `--warn`). One Write brings the reopened dialog to "No decisions to write" with Overview "matches the file" and no hint. `/owner/status` lists both gaps. Adding `Year` and pressing Reload config shows the toast `3 fields · 1 field can't be read back`, and the block drops `release_date` without a page reload. At 375 px `scrollWidth == innerWidth`. Visitor view of `/owner/status` couldn't be driven, because owner routes re-enable Admin mode on load. The block shares the Actions' `isOwner` gate, and the server gate is covered by the 401 test | ~90% |
| **Entity refresh sweep UI — `SweepStatusLine.svelte`, status-page trigger, `JobHistory` batch chip** (F66, [design handoff](design/entity-refresh-sweep-handoff.md) Option D, [ADR-103](architecture/archive/ADR-103-provider-traffic-contract-and-enrich-sweep.md), HOLODEX-421) | Unit + live `[agent]` | Vitest + driven browser | The line's logic is pure in `web/src/lib/components/activity/sweepLine.ts` and pinned by `sweepLine.test.ts`: `doneLineFor` shows this kind's `last_run` and nothing for the other kind, idle-with-no-run, running, or the dismissed batch (a *different* batch id shows again); `sweepFinished` fires **exactly once** on this kind's running→idle edge and never for the other kind or for a page mounted after the sweep finished (its initial load was already fresh — the P0-6 `reload()`-once rule); `skippedText` groups by reason and truncates to three names + `and N more`. `api.test.ts`: a `rate_limited` refresh-all row lands on the inline error slot as `tmdb is rate-limiting — try again in 42 s` while the other provider's reload still runs, and `runEnrichRefresh` surfaces the `503` body line (which is why `sendAuthed` now passes the body `error` into `ApiError`). The components have no rendering harness (§0/§11 standing gap) and were verified live on the worktree backend (`:7810`, a real TMDB sweep of 21 people in 42.8 s) via `read_page` + `javascript_tool` on all three skins: the two buttons render after Sign out and hide at count 0; the confirm replaces the row with the count, the checkbox rewrites the question and sends `force`, Cancel restores; `Yes, refresh` toasts `Refresh started.` and within one poll the running button reads `Refreshing people 0 / 21…` with the studios button disabled and its `aria-describedby` text in the DOM; the People page shows the running line counting (`3 of 21 · linked 2 · 1 need review`), the Studios page nothing; on the edge the page reloaded (portraits appeared) and the done line read `Refreshed 21 people in 42.8s — Linked 16 · 5 need review · View in System Activity · Dismiss`; a second non-forced sweep read `Linked 0 · 5 need review · 16 recently refreshed`; Dismiss stayed dismissed across polls; `Linked N` opened `/owner/status?batch=…` on the Log with the chip and only that batch's rows, `×` cleared it and reloaded the full log; 375 px: the confirm wraps above its buttons and `scrollWidth == innerWidth` on both list pages. One whitespace defect was caught only live (Svelte trimmed the text after `{#if}` → `linked 2· 1 need review`; separators are now explicit `{' · '}` expressions). Handoff items 8 (`429` fixture) and 11 (human, sidecar stopped mid-sweep) remain open | ~85% |
| **Video composite-key collision check** — `NameEditControl` conflict generalization, `CollisionOfferCard.svelte` (F56.3, HOLODEX-270, [spec](specs/video-composite-key-collision.md), [design handoff](design/video-collision-verdict-handoff.md)) | Unit (shipped) + Component/Interaction + visual | Vitest + Playwright | Backend: `internal/repo/video_collision_test.go`'s `TestFindTitleCollision` covers the composite-key match itself (same normalized title/date/people-set/studio-set → collision; a distinct title, a different people set, or a soft-deleted candidate → no collision) and `TestFindTitleCollision_NoPeople` regression-guards a colliding video with zero linked people — `VideoCollision.People` must marshal as JSON `[]`, never `null` (a Go nil-slice default the frontend's unconditional `video.people.length` read cannot survive); `internal/api`'s decision-endpoint test covers the Title path's 409+`override` gate (no-override proposal that collides → 409 with the `VideoCollision` payload; the same proposal resubmitted with `override:true` → commits normally). Frontend: `NameEditControl` was generalized to be generic over the conflict-payload type (shared with HOLODEX-269's `MergeOfferCard` slot) so `CollisionOfferCard` — the video-flavored sibling, "View existing video" `.btn-accent` / "Save anyway, keep both" `.btn-ghost`, no merge verb, no third option per the spec — plugs into the same `verdict` snippet on the Video Title mount; no dedicated Vitest coverage yet for `CollisionOfferCard` itself, consistent with §0/§11's standing frontend-automation gap, but **fully driven-browser QA'd this session** in an isolated backend+frontend instance seeded with two fixture videos sharing a composite key: collision-card render (this pass is what caught the nil-people bug live, before the backend fix), "Save anyway" commits with override and updates the displayed title, "View existing video" navigates away and leaves the baseline `title` column + resolved decision untouched (confirmed via direct API inspection, not just UI appearance); all 3 skins pass WCAG AA (closest margin 4.71:1, Broadcast muted meta-text/ghost-button). Studio (HOLODEX-271) and People (HOLODEX-272) trigger points are explicitly out of scope for this story and untested here — they reuse `FindTitleCollision`'s sibling once those stories wire their own trigger points |
| **Studio relationship-edit popover** — `StudioPicker.svelte`, replacing `SourceSelect`'s Studio radiogroup (F56.4, HOLODEX-271, [spec](specs/studio-relationship-popover.md), [design handoff](design/studio-picker-handoff.md)) | Unit (shipped) + Component/Interaction + visual | Vitest + Playwright | Backend: `internal/repo/video_collision.go`'s `FindStudioCollision` is `FindTitleCollision`'s sibling (same composite-key match, proposed studio name substituted for title), covered by `TestFindStudioCollision`; `internal/api/decisions_collision_test.go`'s `TestDecisionAPI_StudioCollision` exercises the same 409+`override` gate as the Title path on `PUT /media/{id}/fields/studio/decision`, but fires on **any** manual studio assignment (chip pick, search-select, or create), not just a free-text edit — a picker selection changes the composite key exactly the same way a typed rename does; also asserts `resolveOrCreateByName` matches the existing "Acme" studio case-insensitively on override rather than creating a duplicate "ACME" row. Frontend: `StudioPicker` composes `NameEditControl`'s docked-pencil/busy/error/conflict state machine (verdict slot reused, `CollisionOfferCard` renders unmodified — no video-specific fork needed) with `EntityPickerDialog`'s debounced-search-plus-create-fallback body (inlined into `PickerShell`'s frame rather than nested); known-candidate chips (`sourceChips`, today's `SourceSelect` set minus the trailing Custom chip) are suppressed when there's only one candidate, per the spec's "don't show a one-item chip row" rule. `npm run check`: 0 errors. No dedicated Vitest coverage yet, consistent with §0/§11's standing frontend-automation gap; **manually driven-browser QA'd this session** in an isolated backend+frontend instance: pencil renders beside `NameEditControl`'s Title pencil for an owner; single-candidate chip-row suppression confirmed against a real fixture video; debounced search-select commits and closes the popover; create-fallback ("Use "…" as a new studio") commits and closes; all 3 skins pass WCAG AA (Broadcast/Brutalist dialog body 15.6–18.5:1, shared `text-muted` helper line 4.67–5.59:1, same token as every other component using it — not a regression). The 409/`CollisionOfferCard` path itself was **not** re-driven through the browser for Studio specifically — reproducing a live composite-key collision would require a second People-editing surface that doesn't exist yet (HOLODEX-272) — and is instead covered by `TestDecisionAPI_StudioCollision` above plus `CollisionOfferCard` being the exact same, already browser-QA'd component from the HOLODEX-270 row; flagged here rather than silently assumed |
| **People attach/detach + relationship picker** — `PersonPicker.svelte` (F56.5, HOLODEX-272, epic HOLODEX-267, [spec](specs/people-relationship-picker.md), [design handoff](design/people-relationship-picker-handoff.md)) | Unit (shipped) + Component/Interaction + visual | Vitest + Playwright | Backend: attach/detach rides the existing `POST /media/{id}/curation` `action=add`/`suppress` path on `actors`/`director` (no new endpoint), gated by `internal/repo/video_collision.go`'s `FindPeopleCollision` — `TestFindPeopleCollision` (`internal/repo/video_collision_test.go`) covers the composite-key match on a proposed person-name set (normalized/trimmed names, an unrelated video, and a candidate with a divergent people set all correctly report no collision); `internal/api/curation_collision_test.go`'s `TestCurationAPI_PeopleCollision`/`TestCurationAPI_PeopleCollision_Suppress` exercise the same 409+`override` gate for both add and suppress, and `TestCurationAPI_NonPersonFieldSkipsCollisionGate` regression-guards that the gate only fires for `actors`/`director`, not unrelated curation fields. `Person.Role` (`internal/model/model.go`) and the repo query resolving it (`internal/repo/repo.go`) are new plumbing the multi-role picker depends on. Frontend: `PersonPicker` is `StudioPicker`'s multi-select sibling — unlike Studio it has no `verdict` prop of its own (a conflict closes the popover; the page renders the shared `CollisionOfferCard` in the grid's place instead, since the grid's own remove control shares the same attach/detach calls with no picker instance to render into). **Fully driven-browser QA'd this session** against a fresh, unenriched `E:\TestCopy-Film` database (zero pre-existing people, so every case below exercises the create-fallback path, not a pre-seeded match): typing <2 chars shows the "type at least two characters" hint; a genuine no-match renders "No matches for "…"" plus the create-fallback row with an Actor/Director role toggle (Actor default); clicking it attaches immediately (no separate confirm step) and the popover **stays open** (multi-select, matching the design's explicit non-goal of closing on first commit) while the newly-attached chip appears in the picker's own attached-list with its own `×`, and the underlying grid gains a live `PersonPoster` card with its own remove control — confirmed synced without a page reload; re-searching the same name now finds the real person and the role toggle correctly **excludes the already-held role** (only "Director" offered after "Actor" was attached); attaching the second role renders the disabled "Already attached as Actor, Director" no-op row exactly per the design's states table; detaching from the picker's own chip `×` removes just that role and leaves the other/the grid entry intact; detaching from the grid's own remove control (with the picker dialog closed) empties the section back to the bare "Add person" tile with no error. Zero console errors across the full sequence. **All 3 skins** verified via `javascript_tool` computed-style reads (screenshots time out in this environment, per §11): dialog background/border/text and the role-pill pressed/unpressed treatment all resolved to distinct, theme-appropriate token values in Cinémathèque, Broadcast, and Brutalist — no hardcoded colors. **The 409/`CollisionOfferCard` path itself was not re-driven through the browser** — forcing an exact `{Title, Date, Studio}` match in this fresh dataset would need non-trivial fixture seeding — and is instead covered by `TestCurationAPI_PeopleCollision`/`_Suppress` above plus `CollisionOfferCard` being the same already-QA'd component from the HOLODEX-270/HOLODEX-271 rows; flagged here rather than silently assumed, same posture as the Studio row above. **Incidental fix, out of this story's scope**: live QA was initially blocked app-wide by an unrelated pre-existing bug — `MappedFacets.svelte`'s unconditional `facet.values.length` read crashed on the backend's nil-slice-to-`null` marshaling for a zero-value facet (`/api/v1/facets`, same bug class as the HOLODEX-270 `VideoCollision.People` nil-slice fix), breaking SvelteKit hydration on every route; patched with a minimal `facet.values?.length` guard (one-line, frontend-only) to unblock this session's QA — the backend-side root cause (nil slices marshaling as `null` instead of `[]`) is filed as a separate follow-up, not fixed here. No dedicated Vitest coverage yet for `PersonPicker.svelte`, consistent with §0/§11's standing frontend-automation gap. |
| **Parts are not composite-key duplicates** — the shared collision scan skips a candidate whose resolved `part` differs ([spec](specs/video-composite-key-collision.md), "Different parts are never duplicates") | Integration + Unit | Go test + Vitest | `internal/api/parts_test.go`'s `TestCollision_PartsAreNotDuplicates` runs a Title decision on each of three parts whose part comes from a container tag, a filename candidate and a decision (all 204), then on a part-less video with a part-less twin (409). `TestFindStudioCollision` (repo) checks the skip on the Studio gate, the production path, with a stub lookup: different parts pass, the same part collides. People shares the same scan and lookup but has no part-specific test; other repo-level `Find*Collision` calls pass `nil` (no part comparison). `api.test.ts`'s `collisionMessage` names the field when a source pick (no Custom text) collides, the production "undefined" report. |
| **Films entity frontend** — `/films` list, `/films/{id}` detail, `FilmAttachDialog.svelte`, film-side bulk picker, films rows on person/studio/tag pages (F56, HOLODEX-279, [spec](specs/films-entity.md), [ADR-085](architecture/archive/ADR-085-films-entity.md), [design handoff](design/films-entity-handoff.md)) — **pre-implementation, target coverage; backend already built and Go-test-covered (§4 rows above)** | Unit + Component/Interaction + a11y | Vitest + Playwright | `/films`: poster-forward grid renders a monogram fallback (reusing Studio's `logo-plate-ink` token, no new token) for a film with no poster. `/films/{id}`: full-film file **list** (RD4, not a single slot — asserted with 2+ full-film rows) is a visually and structurally separate region from the scenes list, ordered by scene number then unnumbered-last (muted `—` badge); the per-file writeback control is present **only** on rows in the full-film region, never on a scene row — the direct regression guard for the spec's "writeback iff represents the entire film" rule. **`FilmAttachDialog` (video→film, RD9's small-scale side)**: single-select, poster/name/year result rows over `EntityPickerDialog`'s roving-tabindex chrome (not `aria-activedescendant`, per this project's standing keyboard-list convention); the in-dialog second step (scene-number entry vs. full-film toggle) surfaces the RD6 subtractive-hide consequence inline before commit, never silently; a 409 scene-collision response is handled in place, naming the occupant, no dialog-closing error toast. **Film-side bulk picker (RD9's library-scale side, new component)**: defaults to unattached-videos-only scope; studio/people filter chips pre-populate from the film's own resolved cast/studio; multi-select + "Select all visible"; an already-attached-elsewhere badge renders per candidate (0..N is legal from this direction but worth flagging); the sticky commit footer's starting-scene-number input drives sequential auto-numbering server-side (mirrors `TestBulkAttachFilmVideos`); a mid-batch collision is all-or-nothing (no partial commit), per the handoff. **Films row on person/studio/tag pages (RD6's compensating surface)**: renders only when `films_enabled` is true **and** at least one film matches — never an empty "Films" heading (this project's standing no-dead-end convention, [[feedback-mockups-need-mechanisms]] precedent). **RD7/ADR-085 §5 — no new UI to test**: a video whose film-sourced Album/Title candidate is suspended (flag off) renders through the *existing*, already-covered "decided source unmatched → file chip" `SourceSelect`/`SourceBadge` fallback — this row explicitly does **not** need a bespoke "source unavailable" component test, since none was built (see the design handoff §6b resolution). **All 3 skins**, per the theming rule — poster aspect-ratio (`aspect-[2/3]`) and monogram-fallback contrast are the two genuinely new visual surfaces with no prior portrait-frame consumer to inherit a regression guard from, the same posture F55/RD4's poster-grid keyboard-focus check called out. **Status**: spec + ADR-085 + design handoff done; this row records target coverage ahead of implementation — see §11 if it stalls |
| **`FilmStudioCascadeDialog` + `WritebackBatchDialog` `autostart`** (F57, HOLODEX-285, [spec](specs/film-studio-cascade-writeback.md), [ADR-087](architecture/archive/ADR-087-film-studio-cascade-decide-and-writeback.md), [design handoff](design/film-studio-cascade-writeback-handoff.md)) — **pre-implementation, target coverage** | Component/Interaction + a11y | Vitest + Playwright | Film page Studios row: pencil renders only when `isOwner`, unconditioned on `studios.length` (an owner with zero attached studios still gets the pencil — the regression a naive `{#if studios.length}`-nested gate would introduce); non-owner rendering is byte-identical to today's plain-links markup, asserted as a DOM diff, not just "no pencil visible." `FilmStudioCascadeDialog` step 1 (picker): subhead states the exact attached-video count and the unconditional-overwrite sentence (RD4 — the one place this behavior is disclosed, no confirm step later); candidate chips source from `FilmStudios(filmID)` **not** `sourceChips(field,'file')` (Media's source) — assert the two picker instances genuinely read different data, not just different copy; the zero-attached-videos edge case shows the "no attached videos yet" note and disables commit **client-side** with **zero** network calls (avoids round-tripping to an endpoint that would return an empty no-op). Step 2 (results, same dialog, in place — no second modal mount): status line fires once (`aria-live="polite"`) with the omit-zero-clause summary sentence; Collision/Error `<details>` groups **expanded** by default when non-empty, Enqueued **collapsed**; footer's "View writeback progress →" is **absent from the DOM** (not disabled) when `enqueued===0` — this project's standing no-dead-affordance convention (same posture as the Films entity row's RD6 films-row above). `WritebackBatchDialog`'s new `autostart` prop: with `autostart` the dialog skips `'confirm'`/`'starting'` and calls `trigger()` immediately on mount, landing straight in `'progress'` — asserted by mounting with `autostart` and confirming no `'confirm'`-phase markup ever renders; **every existing caller** (Tag sync, the already-shipped call sites) is asserted **unaffected** by omitting the prop (default `false`), a direct regression guard since this is an additive change to a shared component. Focus moves to the Results step's status line on mount (mirrors `NameEditControl`'s focus-into-verdict pattern). **All 3 skins**: the token guard (`rg 'zinc-|sky-|emerald-|amber-|rounded-(lg|md|sm|xl)'`) and the muted-disabled guard (`rg 'text-muted[^"]*disabled:opacity'`, since the zero-enqueued state must withdraw the button, never disable it) both stay empty, per the design handoff's own stated guards. **Status**: spec + ADR-087 + design handoff done; this row records target coverage ahead of implementation — see §11 if it stalls |
| **Fire-and-forget writeback — dialog close-on-ack + Metadata badges** (ADR-091, HOLODEX-323, [spec](specs/fire-and-forget-writeback.md), [design handoff](design/fire-and-forget-writeback-handoff.md)) — **pre-implementation, target coverage** | Unit + Component/Interaction + a11y | Vitest + Playwright | **`pollUntilSettled` already has real green coverage** (`writebackJob.test.ts`, 6 cases — line 331) and is **reused unchanged** by the new page-level poll; what changes is the *consumer*, so the existing module tests stay valid and the new work is asserting that `WritebackFormDialog` no longer calls `waitForWritebackJob` at all — a call-count-zero guard, since the plausible wrong implementation leaves the poll in place and merely unlocks the close button. Dialog: closes on the `202` (asserted by resolving the POST and confirming unmount **without** a job-status fetch ever firing); a **failed enqueue keeps it open** with the error inline and close affordances unlocked — the one path where fire-and-forget must not apply; no success toast renders. Focus returns to the trigger on the new close path (the existing `onMount` cleanup does this today and must not regress — note the **known pre-existing** focus-restore gap in `EntityPicker`/`CategoryPicker` recorded in §11, which this must not replicate). Gutter: the `isWriting`/`isError` icons are gone, and **no two remaining glyphs share a meaning** — the no-op row renders an equals glyph, not a second check, asserted explicitly because the prior draft used a muted check for “won’t write” and inverted the glyph’s conventional sense. Row order: writable → no-ops → unwritable. Metadata header: the four badge states, with **out-of-sync co-rendering alongside pending and failed** (the RD6 regression guard — assert presence, since the tempting wrong test asserts absence); badges sit beside the write action, not the section label; **zero badges** when clean. Disclosures: overview and poster open on **hover, keyboard focus, and tap**, and dismiss on `Escape` **without** closing the dialog — the keyboard and touch paths are the ones a hover-only implementation silently drops, so they are the assertions that matter, not the hover one. Visitor renders no badges and no Retry/Dismiss, gated on `canWriteback` rather than a blanket owner check ([[feedback-holodex-visitor-owner-field-gating]]). **All 3 skins**: the two filled badge variants and the outline variant are new surfaces; in skin 1 `warn` and `accent` are both warm oranges, so the glyph and copy — not hue — carry the pending/failed distinction, and a contrast pass alone will not catch a regression that drops the glyph. **Status**: spec + ADR-091 + design handoff done; this row records target coverage ahead of implementation — see §11 if it stalls |
| **`StudioLinkCard.svelte`** — icon + linked name + video count, replacing the ad hoc Studio links on Media and Film detail pages (HOLODEX-290, [design handoff](design/studio-link-card-handoff.md)) — **done** | Component/Interaction + visual | Vitest + Playwright | Icon-set path renders `icon_url` via `object-contain` inside a solid `border-rule` frame; no-icon path falls back to `monogram(studio.name)` inside a **dashed** frame, mirroring `EntityImageSlot`'s existing empty-state convention — assert the dashed/solid split is driven purely by `icon_url` presence, not `logo_url`/`poster_url`. Video-count line renders via the shared `videoCount()` helper (not a literal `Videos: {n}`), including the `0`/singular/plural boundaries `videoCount()` already covers elsewhere. Whole-card link: one `<a href="/studios/{id}">` wraps icon+text (assert a single tab stop per card, not two), icon `img` carries `alt=""` (redundant with the adjacent visible name) rather than a repeated `alt={studio.name}`. Multi-studio: N studios render as N cards in a `flex flex-wrap` row with no "+N more" cap (F38 precedent). **Call-site regression guard**: Media's visitor-only resolved-but-unlinked-studio text fallback and Film's "No studio set" empty state are both unchanged by this swap — assert byte-identical DOM for those two branches, since neither has a `Studio` object to hand the new component. **All 3 skins**: `rg 'zinc-|sky-|rounded-(lg|md|sm|xl)'` over the new file stays empty (token-only, per this section's standing theming rule); focus ring uses the browser's default link treatment, no custom `:focus-visible`, consistent with the plain links it replaces. **Status**: implemented and manually driven-browser QA'd across all 3 skins (icon-set and monogram-fallback states, both call sites) this session; no dedicated Vitest/Playwright coverage yet, consistent with §0/§11's standing frontend-automation gap |
| **`StudioLinkCard.svelte` draws the studio logo** — `logo_url` → `icon_url` → monogram in a fixed-height, aspect-following plate (HOLODEX-397, [design handoff](design/studio-logo-link-card-handoff.md)) — **done** | Component + visual | Vitest + driven browser | Supersedes the row above's "driven purely by `icon_url` presence, not `logo_url`" assertion: the `<img src>` is `logo_url` when set, else `icon_url`, and the **dashed** frame now keys on *neither* being set (an icon-only studio keeps its solid frame). Plate is `h-12 min-w-12 max-w-48` with the image `h-full w-auto max-w-full object-contain`: assert a 5:1 logo yields a plate width in `(48, 192]`, a 12:1 logo clamps to exactly 192, and a portrait logo pads to 48×48 — never a cover-crop (entity `CLAUDE.md` aspect rule). Monogram branch keeps `w-12`. **Call-site regression guard**: both pages' rows are already `flex-wrap`; at 375px two wordmark studios wrap with `scrollWidth === clientWidth` (HOLODEX-356 overflow guard stays green). Accessibility unchanged (one `<a>`, `alt=""`, `aria-hidden` monogram). **All 3 skins**: plate `background-color` equals each skin's `--logo-plate`; token grep stays empty. Full numbered checklist in handoff §11. **HOLODEX-411 revision (2026-09-18)**: the **logo** state draws **no plate** — assert the box's `background-color` is transparent and `border-width` is `0px` in every skin (preflight leaves `border-style: solid`, so assert the width) while the icon and monogram states keep `--logo-plate` + `border-rule`; the 48px box, `[48, 192]` clamp and `p-1` inset are unchanged. **Aspect rule** (same revision): a logo with natural `w ≥ 2h` renders with **no caption** — assert the `<a>` has one child, `img[alt]` is the studio name and `a[title]` is `"{name} · {n} video(s)"`, and that the caption never appears when sampled from navigation (cached image included); a 300×300 logo, the icon state and the monogram keep the caption with `alt=""` and no `title`; `onerror` restores the caption. **Status**: implemented; §11 agent items 11.1–11.10 driven-browser verified 2026-09-17 against synthetic 5:1 / 12:1 / portrait / square / both / icon-only / none studios across all 3 skins; the 411 revision re-verified 2026-09-18 on `/media/{id}` (light 900×220 logo transparent + 0px border in all 3 skins, monogram plate `#e9e0d0` dashed 0.8px, dark-on-transparent logo confirmed faint — the accepted cost; 900×220 wordmark → one child, `alt`/`title` carry the name, 8 × 150ms samples never show a caption; 300×300 symbol → caption present, `alt=""`, no `title`; monogram unchanged); no dedicated Vitest/Playwright coverage, consistent with the standing frontend-automation gap | ~90% |
| **`/studios` list rows draw the studio logo** — the `StudioLinkCard` image box extracted into a shared `StudioLogoBox` + pure `studioLogo.ts` rule, mounted by a new `StudioListRow` (HOLODEX-432, [design handoff](design/studio-list-logo-handoff.md)) — **done** | Unit + component + visual + a11y | Vitest + driven browser | **Unit (new, `studioLogo.test.ts`)**: `isWordmark` is true at exactly 2:1 and wider, false below, for portrait and for 0×0; `showName` is always true when not bare, false for a bare logo while `wordmark` is `null` (loading) or `true`, true when `false` (symbol mark / failed load); `imageAlt` is `''` exactly when `showName` is true and the name otherwise — the "announced once, never twice" invariant is a pure function now, so it cannot drift between the card and the row. **Component**: the row's `<a>` keeps the pre-432 classes; box geometry per the row above (48px tall, `[48, 192]` width, 192 for a 12:1 logo, transparent + `0px` border for a logo, `--logo-plate` + `border-rule` for icon/monogram, dashed only when no image); the name `<span>` is **present but empty** on a wordmark row (it is the `flex-1` spacer — assert the ring and count stay right-aligned); `a[title]` = name only when the name is hidden; `img[loading]` is `eager` for `i < 6` and `lazy` after. **A11y tree**: each row link exposes the studio name exactly once — from `alt` on wordmark rows, from the text node on captioned rows — and the old `alt="{name} icon"` double announcement is gone. **Card regression guard**: `StudioLinkCard` on `/media/{id}` and `/films/{id}` renders identically to before the extraction (same box width, caption rule, alt/title). **Responsive**: at 375px every row is narrower than the viewport (the owner toolbar's pre-existing overflow is a separate bug). **All 3 skins**: logo box transparent everywhere; plate `#e9e0d0` / `#e4ebf8` / `#f0f0f0`, radius 2/0/0. **Halo (same-day owner revision)**: the `<img>` carries `.logo-halo` in both roles and its computed `filter` is the three-layer (1/3/6px) `drop-shadow` in that skin's `--logo-plate` — assert per skin, and that the monogram `<span>` has none (handoff 11.11b). **No plate under an image (HOLODEX-437, same PR, [handoff](design/image-plate-handoff.md))**: in `StudioLogoBox`, `EntityImageSlot` (both variants, `contain`) and `CompletenessQueueRow`, the wrapper's `background-color` is transparent and `border-width` `0px` whenever an `<img>` is present, the contained `<img>` has the halo and a transparent inset (`padding: 4px`; the queue row 2px), a `cover` image has neither, and the monogram / empty wrapper keeps `--logo-plate` (+ dashed rule where it had one) — handoff §7.3–7.8; 7.3, 7.4 and 7.6 driven-browser verified 2026-09-20 on the testbed (7.5 film hero and 7.7 link card share the same class expressions; no film on the worktree DB). **Status**: implemented 2026-09-20; unit test green (6 cases, suite 385/385); handoff §11 agent items 11.3–11.11 driven-browser verified the same day against a 1000×83 (12:1), 1000×378 (2.65:1) and 1000×974 (symbol) logo, an icon-only and two logo-less studios, in all 3 skins, including the accessibility-tree check; 11.12–11.13 and the human items open | ~90% |
| **Studio image halo toggle** — per-studio, per-role, per-palette owner choice, off by default (HOLODEX-463, [ADR-109](architecture/archive/ADR-109-per-studio-image-halo.md), [design handoff](design/studio-image-halo-handoff.md)) — **done** | Unit + integration + driven browser | Go `httptest` + Vitest + driven browser | **Go (`internal/api/studio_image_halo_test.go`)**: `image_halo` absent by default; dark/light toggle independently per role; `on` twice is idempotent; turning dark off leaves light on; a logo **replace** keeps the choice (it is keyed on studio + role, not the `studio_images` row); the list read carries it; 401 without a token, 400 on a bad role / bad or missing mode, 404 on an unknown studio. **Unit (`halo.test.ts`)**: `paletteMode` puts all three shipped `--bg`s in dark, `#ffffff`/`#f3ece1` in light, splits either side of luminance 0.179 (`#737373` dark, `#777777` light), and falls back to dark on missing/short/named values; `haloClass` is empty by default and emits one `halo-<mode>` per mode. **Unit (`theme.test.ts`)**: `<html data-mode>` is `dark` for a shipped skin, `light` for a custom palette with a bright `--bg`, and back to `dark` when the custom palette is configured but not active. **Driven browser**: handoff §4 items 1–6: default filter `none` everywhere; the switch toggles `aria-checked` and the class and persists; per-skin plate colour; the /studios row follows the logo's choice; a `data-mode="light"` flip shows `halo-dark`-only as `none` and `halo-light` as black; the visitor view has no switch but keeps the halo. **Status**: implemented 2026-09-26; Go + Vitest green; §4 items 1–7 verified; 8–9 (human, live library / light custom palette) open | ~90% |
| **`PeopleGrid.svelte`** — reusable People/Cast poster-tile grid, extracted from the Media detail page's People section and reused for the Film detail page's Cast section (HOLODEX-294, [design handoff](design/people-grid-handoff.md)) — **done** | Component/Interaction + visual | Vitest + Playwright | `editable` derives from `isOwner && !!attach && !!detach` — assert Media (owner) renders the hover-reveal × badge per tile plus the docked `PersonPicker` add-tile, while Film's Cast (no `attach`/`detach` passed) renders neither, even though both share the exact same tile markup. Tile size: `grid-cols-3 sm:grid-cols-4 md:grid-cols-6`, matching Films' own grid exactly (a visual-regression assert against the Films section's classes, not just a snapshot). Empty-state split: `editable && !people.length` renders the bare `+ Add person` text CTA (`PersonPicker`'s `hasPeople={false}` branch) with **no** grid and **no** dashed box; `!editable && !people.length` renders nothing at all (`{#if editable || people.length}` gate) — assert both, not just the populated case. Each-key uses `personKey()` (`id:role`) — assert a dual-role person (actor **and** director on the same video) renders as two independent tiles, each with its own working remove badge (ADR-072 composite-key regression guard, same shape as the pre-extraction markup it replaced). **Call-site regression guard**: `removeGridPerson`'s parameter widened `ResolvedPerson`→`Person` to satisfy the component's `onRemove?: (p: Person) => void` — assert its runtime role-validation guard still fires correctly given the looser static type. **All 3 skins**: `rg 'zinc-|sky-|rounded-(lg|md|sm|xl)'` over the new file stays empty; computed-style contrast on the section heading/tile name vs. body background checked at 5.7–6.3:1 across Cinémathèque/Broadcast/Brutalist (all above 4.5:1 AA), tile aspect ratio (`0.619`) consistent across all three. **Status**: implemented and manually driven-browser QA'd this session (Media owner populated+empty states, Film Cast read-only with real attached-film data, all 3 skins via `javascript_tool` computed-style reads per §11's screenshot-timeout note); no dedicated Vitest/Playwright coverage yet, consistent with §0/§11's standing frontend-automation gap |
| **`AliasPanel` provider badge + collision review line** (ADR-088, HOLODEX-306, [design handoff](design/alias-collapse-handoff.md), planned) | Component/Interaction + visual | Vitest + Playwright (aspirational — see the tooling note) + manual 3-skin pass | Extends the F23.6 row above rather than replacing it; everything that row covers still holds, since the panel's merge button, add form, `MergeOfferCard`, and near-miss nudge are untouched. New: a chip with `source: 'tmdb'` renders the provider's **display name** from the registry (`TMDB`, never the raw namespace) and a chip with `source: ''` renders **no badge and no placeholder gap**; ordering stays one case-insensitive list with provider and owner chips **mixed** — grouping them would re-introduce the two-tier reading the collapse removes, so assert the interleave explicitly, not merely that both render. The badge is a plain span and **not** `ProvenanceBadge` (which expands to a source breakdown that is meaningless for a single-origin alias) — assert the breakdown affordance is *absent*, since the wrong component would otherwise look right. `aria-label={`Remove alias ${a.alias}`}` must **not** absorb the provider name. The review line renders only when `skipped_aliases` is non-empty, inside the panel's existing `aria-live="polite"` region, singular-vs-plural copy table-driven, and stays hidden for a visitor along with the rest of the owner controls. **3-skin QA by computed contrast, not eyeballing** — `text-muted` on `bg-surface-2` is the exact pairing this codebase has shipped unreadable before, and the badge is the smallest text on the panel. **Tooling reality check**: `web/package.json` has no `@testing-library/svelte`, `jsdom`, or `happy-dom`, so no Svelte component can be mounted today (all 12 existing frontend tests are plain-TS modules under `web/src/lib/`). What is genuinely automatable this epic is `addPersonAlias`/`deletePersonAlias` in `web/src/lib/api.test.ts` — currently untested, unlike their `curatePerson`/`renameEntity` neighbours at `:77`/`:97` — plus the Go API tests covering `source` and `skipped_aliases` on the detail payload. Everything else above is a manual QA checklist until that dependency gap closes. **Delivered**: six `api.test.ts` cases (`addEntityAlias` path/verb, `source` round-trip, 409→conflict, non-409 throws, `deleteEntityAlias`, studio base mapping) plus a live three-skin pass on a seeded studio page — badge text on the chip measures **5.88 / 4.71 / 5.47** (Cinémathèque / Broadcast / Brutalist), all above AA 4.5:1 for its 10px size, with Broadcast the tightest and worth re-measuring if that token moves. The badge's `border-rule` sits at 1.23–1.49:1 against the chip, i.e. barely visible — deliberate, not a defect: `bg-surface` on `bg-surface-2` measures **1.01:1**, so no fill would read either, and the badge is distinguished by size, casing, and muted color rather than by its edge |
| **"Also known as" row removed from the person page** (ADR-088 D1, HOLODEX-306, planned) | Component | Vitest (via the resolved-payload fixture) + manual | The person page's `mergeFields` loop must render **nothing** for `aliases` — two lists of alternate names reappearing is the precise regression this epic exists to prevent, so the assertion is scoped to "no `aliases` row", **not** "no `mergeFields` block". The loop deliberately stays (an operator can map another merge field), so a test asserting the block is gone would pass today and wrongly fail the moment someone maps one. Cheapest durable form given the tooling gap: assert server-side that a person's `resolved[]` carries no `aliases` entry (the §4 D1 regression guard), since the loop is data-driven and renders nothing without one |
| **Film detail header poster; Images section removed** (HOLODEX-307, mechanical reuse — no dedicated design handoff, same posture HOLODEX-280 itself took) — **done** | Component/Interaction + visual | Vitest (type-check + `EntityImageSlot`'s existing row-variant callers) + manual 3-skin pass | `EntityImageSlot.svelte` gained `variant="frame"` alongside the existing `variant="row"` (still exercised unchanged by Studio's Images section, HOLODEX-286) — assert the row variant's DOM is byte-identical pre/post this change, since frame mode is additive, not a rewrite of the shared component's default path. Frame mode: empty+visitor → monogram fallback (not a blank dashed box — the poster role's old row-variant empty state, which reads as broken in a hero); empty+owner → the same "+" click-to-upload affordance poster already had; filled → the image plus two owner-only corner-overlay buttons (pencil = replace, × = remove, the latter two-step confirm/cancel, mirroring the row variant's own confirm state machine). Film detail page: the header's poster box (left of title/studio/tags) is now this frame-variant slot bound to `film.poster_url` in place of the old static monogram-only placeholder `<div>`; the dedicated "Images" section (which held poster **and** thumb) is removed entirely. `thumb` is dropped from the frontend only (`Film.thumb_url`, `FilmImageRole`'s `"thumb"` member) — it had no UI consumer per HOLODEX-280's own worklog; the backend `film_images` schema/API (§4's "Film poster/thumb self-hosted images" row above) is untouched and still generically role-keyed. `npm run check` (0 errors) and `npm run test` (152 tests) both clean. **Manually driven-browser QA'd** on `backend-films` (seeded `Dune` film): owner view shows the "+" upload affordance in the header (no Images section below); toggling Owner view off shows the monogram fallback correctly; verified across Cinémathèque, Broadcast, and Brutalist skins via screenshot. Upload/replace/remove's network round-trip itself was **not** re-driven live in this session (no local file-picker automation in this environment) — `EntityImageSlot`'s `upload`/`remove` props are unchanged in shape from the row variant's already-shipped, already-tested call (`api.uploadFilmImage`/`api.deleteFilmImage`), so this is a display/wiring change riding an existing, working mutation path, not new mutation logic; flagged here rather than silently assumed, same posture as the collision-path notes on the Studio/People picker rows above. **Follow-up noted, not fixed here**: a `/simplify` altitude pass flagged that the new frame-variant overlay buttons duplicate the Person hero's `editBtn` pattern (`people/[id]/+page.svelte`) rather than converging on one shared component — three near-identical pencil-overlay implementations now exist across `NameEditControl.svelte`, the Person hero, and `EntityImageSlot.svelte`; consolidating them would touch the currently-working Person hero, out of scope for this change |
| **Film enrichment wiring** (ADR-089 D5, HOLODEX-309) | Unit + Interaction | Vitest | `EnrichEntityKind` includes `'film'` and `ENRICH_ENTITY_BASE.film` resolves to `/films`; `runEnrichRefresh`/`runEnrichRefreshAll` hit `/films/{id}/enrich/refresh*` **with no film-specific branch in `enrichRefresh.ts`** — the widening is the whole change, and a branch there means the generic path was bypassed. Chips and picker render on the film Details section for an owner and **not at all** when `films_enabled` is off (a rendered chip would 404 against unregistered routes). Visitor sees the section-level "Enriched from X" note and no controls, matching studio. **Guard**: the epic's diff leaves `web/src/lib/components/enrichment/**` unchanged — those components take no entity id and no entity kind, so a modification means the reuse was misunderstood |
| **Film year edit client** (ADR-089 D3, HOLODEX-317) | Unit | Vitest | `setFilmYear` PUTs `/films/{id}/year`; a collision resolves as `{conflict}` and **must not throw** — a throw renders red inline-error text where the verdict card belongs; a genuine 400 still rejects with `ApiError`, which is what the control's error slot is for |
| **Film cast difference rendering** (ADR-089 D2, HOLODEX-310, planned) | Component | Vitest + @testing-library/svelte | The union renders in the primary `PeopleGrid`; the difference renders in a second, separately-headed instance — a real heading, not a styled `div`, since colour and dashed borders alone do not carry "billed but absent" to a screen reader. No name appears in both grids. Empty difference → the second group is absent from the DOM, not present-and-empty. No provider credits → the Cast section matches its pre-F59 render exactly, including the absence of the coverage counts line |

---

## 6. E2E Flows (Playwright against `docker compose up`)

A seeded fixture library mounted as `MEDIA_PATH`; assert end-to-end:
1. Cold start → `/readyz` green → browse grid populated.
2. Title search returns expected video; URL reflects query.
3. Combine filters (4K + tag + date) → correct subset.
4. Navigate People → person page → only their videos.
5. Open detail → raw-tag panel shows captured tags (F7.4).
6. Player loads; **seek** issues a Range request (verify 206 in network log).
7. Dark-mode default; toggle persists across reload.
8. (Phase 2) MCP `search_videos` over HTTP returns same ids as the UI filter.
9. (Phase 2) Add a `studio` mapping → reload-config → Studio facet appears & filters.
10. Add a file to the watched dir → appears within scan interval (F1.2).
11. **(Quick Wins · QW1)** Run a search → open another → focus the search box → the prior query appears in history → click it re-runs the search (URL `/search?q=…`); remove + clear empty the list.
12. **(Quick Wins · QW3)** Open a detail page with shared people/tags → a "More with `<person>`" and/or "More with `<tag>`" shelf renders ≤5 cards → click a card navigates onward; an item with no siblings shows no empty rail.
13. **(Quick Wins · QW4)** Scroll the grid, "Load more" ×2 (150 items), open an item, press **Back** → **same scroll position** (±a few px) **and** all 150 items still present **and** the opened item on screen **and** **zero** `GET /api/v1/media` fired **and** no `Loading…` flash. Then change a filter → resets to top + refetches; hard-reload → rebuilds page 0 at top.
14. (Phase 3, F22) With the **fake provider** wired in compose and `ADMIN_TOKEN` set: open a person → Enrich → name-search → pick a candidate → fields populate with "from <provider>" provenance; re-enrich skips the picker; clearing the provider falls the field back. Assert no provider call fires without the click, and a token-less client sees no Enrich control.
15. **(Phase 3, F23)** With `ADMIN_TOKEN` set: open a person → add alias "Ziggy" (chip appears) → type "zig" in the global search box → the person appears → click → lands on the same person; delete the alias → "zig" no longer surfaces them. A token-less client sees the chips read-only (no add field, no ✕).
16. **(Phase 3, F23 — merge)** Library has duplicate people "Jennifer Lawrence" and "J Law". As owner, on Jennifer's page click **Merge a person in…** → pick "J Law" → confirm (both video counts shown) → Jennifer's video list grows to the union, "J Law" appears as an alias, the standalone "J Law" page is gone (404). Searching either name lands on Jennifer. **Trigger a re-scan** → still merged (no "J Law" person reappears). Also: typing "J Law" into the add-alias field of a *different* person surfaces the collision prompt (never a silent merge); and the `/people` list **Merge people…** multi-select → "Keep which name?" achieves the same merge.
17. **(F24 — delete/restore)** With `ADMIN_TOKEN` set, as owner: open a detail page → **Move to Trash** → confirm → land back on the grid with the item **gone**; it is also absent from search and its people/tag pages, and `/media/{id}` 404s. Open **/trash** → the item shows "deleted … · purges …" → **Restore** → it returns to the library and Trash empties. A token-less client sees **no** Manage block, **no** Trash link, and `/trash` shows "Owner only." (Purge-now is exercised only against a throwaway fixture file — never the seed corpus — asserting the file is gone and the row hard-deleted; a read-only-mount variant asserts the item stays in Trash on a failed unlink.)
18. **(F35 — owner hub + nav split)** As owner with **Owner view on**: the top nav shows only **Media · People · Tags**; click the **Owner** gear (near the skin picker) → land on `/owner` with tabs **Status · Metadata keys · Trash** → switch tabs (content swaps with **no** full-app reload / no jump to top). Paste the old `/status`, `/keys`, `/trash` URLs → each **redirects** to its `/owner/*` tab. Toggle **Owner view off** → the gear **disappears** and the bar is the clean visitor surface (no Keys/Status link leak); with it off, paste `/owner/trash` → it **auto-reveals** owner view and renders the page fully (announces "Owner view on."). A **token-less** client sees no gear and any `/owner*` URL redirects home with no owner data. Run the gear, tabs, and active-tab read in **all three skins**.
19. **(F44 — promote / override)** With the fake/TMDB provider wired and `ADMIN_TOKEN` set, enrich a person so a non-canonical field (e.g. `measurements`) shows under **Additional details**. As owner: the row shows a **Promote** pill → open the inline editor → set a label + `render:text` + group + order → Save → the field **leaves** Additional details and appears above as a curatable **`SourceSelect`** row (baseline `·record` chip + `provider` chip), rendered **once** (no doubled row). Pin a source, then open **Edit** (same editor, pre-filled) → **Remove promotion** → the field returns to a display-only auto row; **re-promote** → the prior source pin re-applies. Promote a `chips` field → it becomes a **`CurationFieldRow`** merge row (per-value ✕ / ＋ Add) instead. Confirm the label change shows on **another** person with the same key while a value suppressed on the first does **not**. A **token-less** client sees **no** Promote/Edit controls — just the curated label/value. Repeat the promote/edit/de-promote round-trip on `/studios/{id}` and `/media/{id}`. Run the affordance, the inline editor, and the post-promotion curatable row in **all three skins**.
20. **(F45 — derived person fields)** On the `backend-films` testbed (enriched people carry a clean ISO `birthdate`): open a **living** enriched person → an **Age** line shows a bare integer directly under **Born**, with **no** icon/badge; hovering the number shows the tooltip **"calculated from Born"** — and **no** source-select / promote / Custom controls even as owner (identical to the visitor view). Open a **deceased** person (birth + death date) → an **Age at death** line with a number and **no** running Age line. Open a person with **no birthdate** → **no** Age line at all (no dash, no gap), as owner **and** visitor. Inspect the person detail response → the computed row carries `computed:true`, `winning_source:"computed:age"`, `derived_from:["Born"]`, and no `decision`/`candidates`/`in_sync`; a decision `POST` naming `age`/`computed:age` returns **400**. The row has no skin-dependent styling (plain `text-ink` value), so the three-skin check is trivial.
21. **(ADR-077 — tag writeback exclusion)** As owner, on a tag's page with already-written files: toggle **File writeback** off (button flips, no confirm, no network beyond the `PATCH`) → click **Sync writeback now** → the batch dialog progresses confirm → progress → done, and the file's Genre field no longer contains that tag's name while the tag itself still shows on the video in Holodex. Toggle it back on and sync again → the name reappears in Genre. On `/tags` in Manage mode, select 2+ tags spanning mixed writeback states → **Turn off writeback for selected** flips all of them (no confirm) → **Sync writeback now for selected** opens the same batch dialog scoped to the deduplicated video union across the selection, and a video carrying two of the selected tags is written exactly once. A token-less client sees none of these controls.
22. **(HOLODEX-240 — tag categories)** With `ADMIN_TOKEN` set, as owner on `/tags`: switch the type filter to **Categories** (empty grid, P1 empty-state copy) → use the search box, still empty → select 2+ tag pills in Manage mode → click **"Add to category…"** → in the picker, type a brand-new name and pick **"+ Create"** (no second confirm — assign is additive, unlike Merge) → the tags now carry the new category; switch the type filter to **All** → the new category pill appears (accent border + tag-glyph icon, count badge = 2), its body **navigates** to `/categories/{id}` even in Manage mode. On `/categories/{id}`: rename via the pencil button's inline form → both member-tag chips (linking back to `/tags/{id}`) → **+ Add tag** a third, existing tag by name → remove one via its chip's ✕. Back on `/tags`, select the same 2 tags again → **"Remove from category…"** → the picker lists only categories they're actually in (skips opening entirely with an inline hint if none) → remove → re-select and confirm the Manage-bar bulk actions are gone (< 2 selected). On the main library page, the new **Categories** facet lists the category → selecting it returns exactly the videos tagged with either member tag, combining correctly with an additional Tags-facet selection. A **token-less** client sees no category ⋯ menu (Rename/Delete absent), no `/categories/{id}` add/remove controls (read-only chips), and no Manage-bar bulk category actions. Attempt creating a category or tag whose name collides with the other type (fold-equivalent, e.g. an existing tag "Sci Fi" vs. a new category "SciFi") → a clear inline error, not a silent merge. Run the picker, the pill Manage-mode asymmetry, and the detail page in **all three skins**.
23. **(HOLODEX-249 — unified nav search, target)** On `/people` (no filter today): the "People" tab is pre-selected on load; type a name → the People grid filters **in place**, no dropdown card, **zero** network calls beyond the page's original list fetch. Tap the **Videos** tab without navigating away → the People grid freezes and a grouped panel opens showing Videos matches with a "View all N in Videos" row; click it → lands on `/search?q=…&type=videos` with the query pre-filled. Tap back to **People** → in-place filtering resumes on `/people` itself. Clear the box → the panel/tab state closes and (if history exists) the recent-history dropdown reappears exactly as before this feature. On `/` (Media): confirm the URL still reflects the query (`filtersToParams` round-trip unchanged) and the page's own inline search input is **gone** — same for `/tags`. On a person/studio/tag detail page, confirm the "Videos" tab is pre-selected on load and the embedded video list filters in place (NS6) — **verified live** for person and tag (no studio fixture in the `backend-amv` testbed). Resize to a 375px viewport → the panel becomes a full-width fixed sheet with no horizontal scroll and all 5 tabs visible unwrapped. Run the tab row, the panel, and the mobile sheet in **all three skins**. *(Marked target — spec + design-handoff exist; NS1–NS6 implemented and manually driven-browser verified, no automated Playwright E2E coverage yet.)*

---

## 7. Non-Functional Testing

### Performance (the "snappy" goals)
- **Seeded 50k-record dataset** generator (DB rows + minimal fixtures) for realistic load.
- **Search API p95 ≤ 300ms** (F4.9): k6 or Go benchmark hitting `/api/v1/media` with varied filter combos against 50k rows on a 4-core/8GB runner. Fail CI if regressed > threshold.
- **Route transitions ≤ 150ms** (NFR): Playwright + Performance API / Lighthouse CI budget.
- **Scan throughput**: benchmark full extraction (N files, M workers) and steady-state incremental (stat-only) — assert incremental is dominated by stat, not extraction (ADR-018).
- **Cache effect**: measure hit-rate and latency delta with cache on/off.

### Resilience / failure injection
- Corrupt file mid-library → scan completes, file skipped + logged.
- DB locked / busy under concurrent write+read → no errors (WAL, ADR-003).
- ffmpeg/exiftool missing → clear startup behavior; `THUMBNAIL_ENABLED=false` path works.
- SIGTERM mid-scan → graceful shutdown, clean WAL, fast restart (ADR-019).
- Network-share latency simulation for mid-copy quiet-period (ADR-018).

---

## 8. Tooling & CI Pipeline

| Stage | Runs | Gate |
|-------|------|------|
| **lint** | `golangci-lint`, `svelte-check`, `eslint`, `prettier` | every push |
| **unit** | `go test -short ./...`, `vitest run` (no binaries/docker) | every push, < 60s |
| **scripts** | `make test-scripts` (`node --test "scripts/**/*.test.mjs"`, zero deps) | every push, < 5s |
| **integration** | `go test ./...` in the Debian image (exiftool+ffprobe+sqlite present); generates fixtures first | every PR |
| **e2e** | `docker compose up` + Playwright | every PR |
| **a11y + visual** | Playwright + axe + screenshot diff | every PR |
| **perf** | k6/bench against seeded 50k; Lighthouse budget | nightly + label `perf` |

Conventions:
- Go: standard `testing`, table-driven, `testify/require` for assertions, golden files with `-update`.
- Integration tests gated by build tag `//go:build integration` (or `-short` skip) so the inner loop stays binary-free.
- Frontend: Vitest in two projects — `server` (Node) for unit tests and SSR markup checks, `client` (Vitest browser mode, headless Chromium) for `*.svelte.test.ts` component tests; CI runs `npx playwright install --with-deps chromium` first. Playwright directly for the geometry harness (§12) and E2E.
- **Automation scripts** (`scripts/**`): `node:test` + `node:assert/strict`, no dependencies. I/O is
  injected (`exec`) so the logic is testable without a registry or a Jira. `scripts/resolve-release-digest.mjs`
  decides which image digest gets published as a release (ADR-070), so its **negative** cases are the
  point — a mismatched revision label, a non-ancestor commit, and a registry error that must abort rather
  than be mistaken for "no image here" each have a test. Treat that file as critical-invariant.
  `scripts/lib/jira-sync.test.mjs` is the same kind of file for the CI Jira guards: an Epic is never
  moved (HOLODEX-185), a docs-only merge never fires Done (HOLODEX-173/220) unless the key's worklog
  posture has no design-phase gate (HOLODEX-550: `docsOnlyExempt` keeps the guard for anything it
  can't read — no worklog, an unset or unknown profile, no `phases.design`), and nothing moves an
  issue to an earlier status category (HOLODEX-462), with `Done` → `In Review` tested both with and
  without `docsOnly`. Each guard has a refusal test that a mutation removing the guard fails.
  `scripts/release-tags.test.mjs` guards which moving tags a promotion writes (HOLODEX-545): its
  refusal cases are the point. A hotfix after a newer major must not take `latest`, an older-minor
  hotfix must not take the major, and a prerelease takes no moving tag.
- Fixtures generated deterministically in CI; goldens committed.
- Coverage reported per-package; PRs surface deltas (informational, not a hard gate except on the critical-invariant packages).

---

## 9. Phasing — what lands when

### Phase 1 (MVP) — foundation tests
- Fixture corpus + generator + goldens (the long-pole; build first).
- Extraction + merge + MKV precedence (ADR-004/010).
- Resolution classifier boundaries (ADR-012).
- Scanner: incremental, symlinks, mid-copy, soft-delete (ADR-011/018).
- Repository + migrations + WAL concurrency (ADR-003/016).
- Title FTS + diacritics + filter builder (ADR-017).
- Range serving (ADR-015); core REST endpoints (ADR-006).
- `video_metadata` capture (F2.9); raw-tag panel (F7.4).
- Health/readiness/shutdown smoke (ADR-019).
- Component tests for VideoCard/FilterBar; dark-mode default; a11y AA.
- E2E flows 1–7; perf baseline for search.

### Phase 2 — MCP, thumbnails, mapping
- MCP tool tests + **REST/MCP parity** (ADR-005).
- Thumbnail pipeline (ADR-009): Tier-1 embedded-art extraction vs Tier-2 generated frame; bounded worker pool + high-priority bump; single-column state machine with sweep-retried `failed`; serve 404-while-pending → 200; `POST .../thumbnail` regenerate, owner-gated (visitor 401 with no state reset or enqueue, owner 202 — `TestRegenerateThumbnailOwnerGated`, HOLODEX-596); `thumbnail_queue_depth` on `/admin/status` (full Prometheus deferred); a `-tags integration` test runs real ffmpeg so the argv/muxer is exercised.
- Mapping: normalization, precedence, `multi`, facets, reload endpoint, key-discovery view (ADR-013, F20).
- Sort, keyboard nav, responsive, Prometheus `/metrics` shape.
- E2E flows 8–10.

### System Activity "Under the Hood" (F21) — post–Phase 2
- **Activity read-model** (ADR-028): scanner `Status()` states/triggers + last-run counts; `job_runs` insert + 30-day prune + restart survival; library-count caching; no-secrets invariant (incl. history `error_message`).
- **Owner gating seam** (ADR-030): open-vs-gated across all owner routes; constant-time compare; fail-loud on non-loopback + no token; CSRF rejection of cross-site admin POST; frontend capability-flag toggle.
- **Owner session cookie** (ADR-046): token-exchange sets a signed `HttpOnly`/`SameSite=Strict` cookie (never the raw token); reload-persistence — cookie alone authorizes gated routes and flips `capabilities.owner`; header path unchanged; tampered/expired cookie rejected + cleared; sign-out idempotent; "trust this device" longer (server-set) lifetime; sliding renewal bounded by an absolute cap; `Secure` except plain-HTTP loopback. Frontend: stays signed in across reload, "Trust this device" + "Sign out" controls, graceful drop to prompt on 401 — token never in web storage; **all 3 skins**.
- **Activity page + header indicator**: polled refresh reflects state within one interval; loading/empty/error states; **all 3 skins** (tokens-only, per CLAUDE.md). SSE (F21.8) tests land with ADR-029.
- **Poll resilience + ForwardAuth re-auth** (HOLODEX-127): an upstream Authentik ForwardAuth expiry 302-redirects an authed `fetch` cross-origin; `redirect: 'manual'` turns that into an opaque redirect the client detects (`ReauthError`) instead of a CORS-blocked `TypeError`, then recovers via a single top-level reload (`window.location.assign`) that follows the 302 through the still-valid SSO cookie. Unit (`api.test.ts`): authed reads/writes carry `redirect: 'manual'`; an opaque redirect raises `ReauthError`; concurrent authed failures reload exactly once; a 200 is unaffected. Unit (`activity.test.ts`): a single blip keeps last-good `data` and shows no error (surfaced only after `FAIL_GRACE` consecutive failures), the poll backs off to `MAX_POLL_MS` and resets on success, a `ReauthError` never flashes an error, and the ADR-046 **401 owner-expiry** drop-to-read-only path is unchanged (the two expiries are deliberately distinct).
- **Held re-auth** (HOLODEX-502, owner-session spec OS8): a reload that would lose something is held instead. Unit (`api.test.ts`, "held re-auth"): a redirected **write** never reloads and sets `reauth.hold = 'write'`; a redirected **read** holds (`'edit'`) only while `editing()` (input since the last save, or an open `[role="dialog"]`), and otherwise still reloads exactly once (the HOLODEX-127 cases above); an owed `'write'` is never reloaded away by a later read even with no input event, and a second lapse during `'resubmit'` owes it again (`'write'`); `regenerateThumbnail` carries `redirect: 'manual'` + `credentials` and is held like any write; a pass-through response clears `'edit'` and turns `'write'` into `'resubmit'`, which a successful write clears along with `dirty`; a rejected (4xx) write leaves `dirty` set. **Browser QA (agent, stress testbed):** with `fetch` patched to return an opaque redirect for `redirect: 'manual'` requests: an idle media page reloads; typed Overview text survives with the edit banner; Save while lapsed shows the write alert *above* the open dialog (sticky `z-[70]`), its inline error reads as owner copy, and Sign in again opens a new tab without closing the dialog; un-patching turns the banner into resubmit, and a second Save clears it; an open Edit Overview dialog with nothing typed holds the reload, and after Cancel the next poll reloads silently. The document-level input tracker (`trackEdits`) and the `afterNavigate` pathname reset live in the layout and are covered by this browser pass, not unit tests.

### Quick Wins batch — post–Phase 2
- **Overlay bugfix**: `.app-atmosphere.is-playing::after` suppression toggled by the media-page `<video>` (`onplay`/`onpause`/`onended`), restored on unmount; verified in **all 3 skins** (Broadcast is the load-bearing case).
- **Search history** (QW1): `searchHistory.ts` store unit tests (dedupe/cap/defensive-parse/clear) + dropdown interaction (keyboard, click-before-blur, no network); 3-skin dropdown render.
- **Related-media** (ADR-031, QW2/QW3): repo random-select methods + `GET /media/{id}/related` handler — selection determinism, self-exclusion, active-only, ≤5, null/empty blocks, 404, no-N+1; **assert membership/count not order** (RANDOM()). `RelatedShelf` component tests incl. per-shelf Brutalist counter reset.
- **Fluid Back** (ADR-032, QW4): `browse.svelte.ts` store unit tests (signature reuse/invalidate, scroll round-trip) + the **E2E scroll+pages restoration** flow (no refetch, no flash). This is the first Playwright assertion on scroll restoration — establishes the pattern for future paginated views.

### Admin Mode toggle (F29) — post–Phase 2

Frontend-only, presentation layer over the owner gate (no backend, no migration). Spec
[`admin-mode.md`](specs/admin-mode.md), handoff + QA checklist under `docs/design/`.
- **Store** (`ownerView.svelte.ts`, **done** — `ownerView.test.ts`): defaults **ON**; `set`/`toggle`
  persist the boolean to `localStorage['holodex-owner-view']`; `init` restores an explicit stored `"false"`
  and keeps the default ON for an absent/garbage value; no-throw without `localStorage`; `reveal()` forces
  ON + announces (auto-reveal), no-op when already on. Key migration (F35 P2-2): `init` carries a
  legacy `holodex-admin-mode` value over to the new key and deletes the legacy key, but an existing
  new-key value wins.
- **Effective gate**: every owner-gated surface reads `activity.isOwner && ownerView.enabled` (the per-page
  `isOwner` derived now folds in `ownerView`). With Admin mode **OFF**, the full hide-set (header Trash link,
  home "Recently Added", media enrich/writeback/delete/regenerate + provenance + the raw "Enrichment data:
  File Extraction"/"…: {provider}" disclosures (relocated under Manage, now owner-gated), person aliases/
  merge/images/enrich, people-list merge, status rescan/reload) is **absent from the DOM** — agent-asserted,
  not just
  visually hidden. The `/status` token-unlock UI stays `needToken`-gated so visitor view never locks the
  owner out.
- **Auto-reveal (P0-6)**: landing on an owner-only route (`/trash`) while OFF flips Admin mode ON, renders
  the page, and announces via the layout `aria-live` region; a public route does **not** flip it.
- **Security invariant** (ties to ADR-030): the toggle is **presentation only** — it changes no token,
  capability, or server authorization. An owner-only API still authorizes with Admin mode OFF; a true
  non-owner is still rejected. (`/security-review` before merge.)
- **3 skins / a11y**: `role="switch"` + `aria-checked`, accent-fill ON vs muted-outline OFF, open-eye/
  eye-slash icon (meaning not color-only), label hides `<sm`; tokens-only (`rg` guard empty). Vitest/
  Playwright UI coverage tracked with the broader frontend-suite debt (§9 Quick Wins / F21).

### Owner tooling hub + nav split (F35) — post–Phase 2

Information-architecture + visibility change over the owner gate — the consolidated owner area F29 parked.
Spec [`owner-tooling-hub.md`](specs/owner-tooling-hub.md), handoff + QA checklist under `docs/design/`.
Frontend-routing-led; **no new backend** beyond closing any ungated `/keys`/`/status` API exposure (verify
in `/security-review`); the internal store/key were **unchanged** by F35 (renamed later — P2-2, HOLODEX-59).
- **Routes & redirects**: the three pages move under `/owner/*` behind a shared `owner/+layout` shell;
  `/status`, `/keys`, `/trash` **permanently redirect** to their `/owner/*` equivalents (old bookmarks and
  F29's `/trash` references still resolve). `svelte-check` + a redirect loader test.
- **Group gate + single auto-reveal (P0-6)**: `owner/+layout` enforces `effectiveOwner` (non-owner →
  redirect home, **no owner data rendered**) and fires auto-reveal **once at the group level** (a Preview-ON
  owner landing on any `/owner` route flips to owner view and announces "Owner view on."); nested children no
  longer each re-implement it — consolidating F29's per-route behavior.
- **Header rework**: content nav reduced to Media/People/Tags; an **Owner gear** in the owner-chrome cluster
  (gated on `effectiveOwner`; active state `text-accent` + `aria-current`, **not** a fill; label hides
  `<sm`); the F29 toggle **relabeled "Owner view"** — **string-only** (the word "Admin" leaves the header
  UI — asserted by an `rg` over `+layout.svelte`), no behavior change.
- **Hub shell + tabs**: `skin-title` "Owner" heading + tab row (Status/Metadata keys/Trash); **active tab
  `bg-surface-2 text-ink` + `aria-current`** (the skin-picker idiom — never `bg-accent`, which stays
  reserved for a page's single primary action like Status's Rescan); tab switch is in-group client nav (no
  full reload); inner page content relocated **unchanged**.
- **Visitor-leak invariant** (the bug this closes): with Preview OFF / as a non-owner, the gear and all
  `/owner` content are **absent from the DOM** and the bar is exactly Media/People/Tags + search + skins —
  closing the pre-F35 exposure of the `/keys` and `/status` nav links. Agent-asserted.
- **Security** (ties to ADR-030): the relocation/relabel changes **no** client authorization. The one
  server change is gating **`GET /metadata-keys`** behind `requireOwner` — it backs the now-owner-only Keys
  tab, closing an F20-era public exposure the nav split surfaced (spec P0-4). Asserted in `auth_test.go`
  (`TestGateRequiresTokenWhenSet`: 401 without token / 200 with, when a token is set); activity + trash were
  already gated.
- **3 skins / a11y**: gear + tabs tokens-only (`rg` guard empty); `aria-current`/`aria-label`; focus order
  `ActivityIndicator → Owner-view toggle → Owner gear → skin picker`. Vitest/Playwright UI coverage tracked
  with the broader frontend-suite debt.

### Phase 3 — enrichment

**Metadata source plugins — People (F22, ADR-033)** — the first slice, fully CI-testable with **no network or API keys**:
- **Provider contract** conformance via an **in-process fake** implementing `/describe` `/resolve` `/enrich` `/healthz`; `protocol_version` mismatch rejected; timeout/5xx/garbage tolerated (fetch fails, server lives). Real TMDB/IMDB containers are exercised only by manual/staging checks, **never live in CI**.
- **Unified resolution**: `sources` interleaving `file:` keys + providers, first-present-wins, file-first-class fields preserved on re-scan (the cardinal enrichment invariant).
- **Shadow store** `entity_enrichment`: upsert, persisted `external_id` (re-enrich skips identity), re-scan non-destructiveness, clear-provider isolation, **migration preserves user enrichment** (ties to the migration-safety invariant).
- **Matching**: embedded-ID auto vs name-search-confirm paths.
- **Security**: `requireOwner` 401s, SSRF allowlist + no-redirect, untrusted-response sanitization/size limits, no-keys-in-core.
- **Frontend**: enrich picker (combobox/listbox a11y, focus trap), provenance badges in **all 3 skins** (tokens-only). MCP enriched-field parity.

**Person aliases & merge (F23, ADR-036)** — the first People slice, fully CI-testable, no network:
- **Store**: `person_aliases` CRUD; per-person case-insensitive uniqueness (idempotent add); same alias on two people allowed; delete scoped to person; `ON DELETE CASCADE`.
- **Search**: `person_aliases_fts` MATCH surfaces the person by any alias (diacritic-folded), deduped with name matches (person appears once), per-group limit respected.
- **Scan-time resolution**: extracted name routes name → alias → create; alias-tagged file links to the canonical person; **merge survives re-scan** (cardinal invariant).
- **Merge**: de-duped video union; merged name → alias; prior aliases re-pointed; enrichment dropped; duplicate deleted; self-merge/unknown-id guarded.
- **Collision**: same-name belonging to a different person → 409 for confirmation, never auto-merge (homonyms).
- **Endpoints**: alias add/delete + merge owner-gated (401), 400 invalid/self-merge, 404 unknown, 409 collision; `GET /people/{id}` carries `aliases`.
- **Frontend**: aliases panel + `PersonPicker` merge + collision prompt + `/people` multi-select merge — owner-only controls, optimistic delete, inline validation, **all 3 skins** (tokens-only, `accent-accent` checkboxes).

**People images (F25, ADR-038)** — faces across the app; fully CI-testable, **no network** (the one external fetch is exercised against the in-process provider fake / a local test server, never a real host):
- **Ingest normalization** (the security spine — `internal/personimage`): a valid JPEG/PNG/GIF/WebP decodes → re-encodes to a safe stdlib format (JPEG, or PNG when the image carries alpha — ADR-097); **all metadata stripped** (round-trip an image with planted EXIF/GPS → output has none); a renamed-non-image / truncated / polyglot byte stream is **rejected, nothing written**; an oversized-dimension (decompression-bomb) input is rejected **before** full decode; output bytes/dimensions are bounded. Identical pipeline for upload, enrichment-download, and promote-crop inputs.
- **Placeholder resolution** (pure function): `(skin × role × gender) → asset` is deterministic; `male/female` map to their bucket, **`nonbinary` + unknown + absent → `neutral`**; unknown skin/role guarded; a placeholder is never persisted nor counted against the cap. Snapshot/golden the generated SVG per cell (27 cells) so skin/token drift is caught.
- **Repo `person_images`**: insert/get/list/delete CRUD; **core-slot uniqueness** (second `headshot` upsert *replaces*, never two); **gallery cap** enforced transactionally (over-cap `extra` rejected; **core slots never blocked by the cap**); `sort_order` reorder; **`ON DELETE CASCADE`** with the person; the row-`id`-as-version invariant (replace ⇒ new id).
- **Gallery cap, override & suppression (F25.23–25, ADR-043)**: `SetGalleryCap` changes the effective bound (`PERSON_GALLERY_MAX`) and an `OverCap` insert bypasses it; **delete-suppression** records an enrichment `extra`'s `source_url` (and *not* an upload's empty URL, nor a core role's) so a re-enrich **skips the suppressed asset URL** (enrich orchestration test, fail-open on lookup error). API: a **core-role upload at a full gallery → 201** (the F25.8 bug-fix regression guard), an over-cap `extra` → 409, and `allow_over_cap=true` → 201; `/capabilities` advertises `person_gallery_max`.
- **Content-hash dedup (F34, ADR-050)**: every ingest threads `content_hash = sha256(normalized bytes)` (the sink hashes the *normalized* output, not the raw download — proven by a `Hash(Normalize(raw))` equality test). **Repo**: an **enrichment** `extra` whose hash already exists for the person — under **any** role (cross-role: matching the headshot) — is rejected with **`ErrDuplicateImage`**; a re-enrich offering the same hash is rejected; an **owner upload** duplicating a hash is **allowed** (deliberate, never deduped); a **core** insert duplicating a hash is **allowed** (single-slot replace + the F25.29 poster seed legitimately repeat a hash). `ExistingPersonImageURLs` returns every stored non-empty `source_url` (any role). **Backfill collapse** (`CollapseDuplicateGalleryExtras`): keeps the earliest `extra` of a hash, drops an `extra` matching a **core** image (core wins), **never deletes a core image**, and is **idempotent** (second pass removes 0); `PersonImagesMissingHash`/`SetPersonImageHash` round-trip. **Sink**: an `ErrDuplicateImage` from the repo is a **silent skip** — `StoreAsset` returns nil and **nothing is written to disk**. **Enrich orchestration**: a gallery asset whose URL is in `ExistingAssetURLs` is **skipped before fetch** (URL fast-path, gallery-scoped, fail-open) while a fresh gallery URL still flows. **Backfill pass** (`personimage.Backfill`): hashes rows from on-disk bytes, **skips a missing file** (not fatal, retried next boot), removes collapse victims' files; idempotent.
- **Owner/admin cap bypass + gallery/viewer modals (F25.32–34, HOLODEX-174)**: `Sink.StoreAsset`'s `overCap` param threads to `PersonImageInsert.OverCap` (repo test: `overCap=true` on an insert asserts `OverCap` reaches the repo call — `TestSinkThreadsOverCap`); the three `enrich`-apply HTTP handlers and `ReEnrich` pass `h.auth.authorized(r)` rather than an asserted literal, so the bypass can't diverge from the actual owner check even though every call site is already behind `requireOwner`. **Frontend** (Vitest + a11y): `PersonGalleryModal` opens on the "Gallery (N)" trigger with the first grid item focused (not the header's own Close button — a real regression caught during manual QA), traps Tab, and returns focus to the trigger on close; `PersonImageViewer` opens from either the row or the grid, fits an image without upscaling past native resolution, and its prev/next `aria-disabled` at the ends match the row's existing move-left/right convention; stacked-modal Escape closes only the topmost layer (verified: first Escape from the viewer-over-grid state leaves the grid open with focus back on the originating grid item, second Escape closes the grid) rather than both at once; the owner overlay's `pointer-events-none`/`-auto` layering means a background click opens the viewer while a button click (promote/move/delete) does not.
- **API**: serving route returns the **real image when present, else the resolved placeholder**, never 404 for a valid `(person, role)` (unknown role → 400, unknown person → 404); real images carry `?v=` + `immutable` cache headers and a replace emits a **new `?v=`**; **multipart upload** validation (missing field, wrong role, bad/oversized file → 400; `MaxBytesReader` enforced); **owner-gating** — upload/delete/reorder/promote/override → 401 without token when gated, 200/201/204 with it; viewing is public. No client-supplied path reaches the filesystem (traversal attempt → still server-assigned path).
- **Enrichment asset download** (extends F22): a provider-returned asset URL is fetched **through the existing SSRF guards** (allowlist, cross-host-redirect refusal, response-size cap, timeout — reuse/extend the F22 tests), then run through the **same normalization** and stored with provenance (`source=enrichment`, provider/external_id); a hostile asset URL (internal address, redirect-to-internal, oversized body, non-image) is refused with nothing written.
- **Frontend** (Vitest + a11y): `personImageURL` builds the `?v=` cache-bust correctly (and omits it when absent); `PersonAvatar`/`PersonBanner`/`PersonPoster`/`PersonGallery` render real-or-placeholder, fall back to the placeholder on `img` error (**never a broken-image box**), reserve the box (no layout shift); owner-only upload/delete/promote controls **absent from the DOM** for non-owners; the promote crop editor traps+returns focus; **all 3 skins** (tokens-only — the `rg 'zinc-|sky-|…'` guard stays empty); placeholder glyph contrast ≥3:1.

**Later Phase-3 slices (future specs/ADRs):**
- Tag aliases / tag-graph DAG traversal (incl. cycle handling); person-merge (folding distinct extracted people); promoting provider-sourced aliases into searchable `person_aliases`.
- **Writeback** (consumes the F22 shadow layer): round-trip (write → re-scan → read-back equal); **backup created before write**; atomic-failure leaves original intact; `WRITEBACK_ENABLED` gating.
- Preview-trailer generation gating + storage budget.

**Refresh Metadata (F31, ADR-047)** — per-item forced re-extract + re-enrich; fully CI-testable, **no network** (the provider half runs against fakes / the in-process provider fake):
- **Refresh service** (`internal/refresh`): the forced re-extract **persists unconditionally** — no `(size, mtime)` change-detection on this path (the property that catches an external edit which preserved the file's mtime); a missing/soft-deleted target (`repo.ErrNotFound`/`ErrDeleted`) **short-circuits before any extract or write** and propagates unwrapped for the 404-vs-409 split; a file-read failure aborts **before** persistence (**no row mutation** on a bad/unmounted file); **per-source isolation** — a provider failure becomes that source's `ok:false`+error and never undoes the file commit or fails the refresh; no-match / nil-enricher is a clean file-only refresh; the file-layer diff drives the `changed` signal (unchanged file ⇒ no change).
- **Activity recording** (F31.6): **exactly one** `job_runs` row per refresh (`kind=refresh`, `trigger=manual`); a partial/failed run marks the row errored; `detail` references the item as `#id` and carries **no path** (the ADR-028 no-secrets invariant); a rejected request (404/409) records **nothing**.
- **Scanner seam** (`BuildVideoFromFile`): re-extracts and builds the `Video` **without touching the DB** (read-only — persistence is the caller's apply phase) and without change-detection.
- **Repo** (`RefreshTarget`): resolves a live id → path and distinguishes **missing (`ErrNotFound`) vs soft-deleted (`ErrDeleted`)**, so a refresh never re-reads or reactivates a trashed item (ADR-037 #26 guard).
- **Enrich additions**: `ProviderMatches` enumerates an entity's linked providers from the shadow store (dedup to one match per provider, persisted `external_id`, entity-scoped — a different entity's rows don't leak in); `ReEnrich` re-fetches **without** recording its own job row (so the refresh owns the single combined row) and writes **only** the provider's shadow layer.
- **API** (`POST /media/{id}/refresh`): owner-gated (**401** without owner auth, **202** with it), **404** unknown, **409** soft-deleted, **400** bad id, **503** when the service is unwired; per-item path mirrors `/media/{id}/enrich` + `/writeback`. Covered by an `httptest` handler test over a real repo + stub extractor (`internal/api/refresh_test.go`).
- **Frontend** (Vitest + a11y): `summarizeRefresh` maps a report → the inline status line (synced / already-in-sync / partial-warn); the ghost **Refresh** control + `aria-live` status are owner-only (**absent from the DOM** for non-owners), the spinner honors reduced-motion, and the always-available header renders for owners even with no resolved/file metadata; refetch-after-mutate updates `resolved[]` and busts the cover; **all 3 skins** (tokens-only — the `rg 'zinc-|sky-|…'` guard stays empty). **Live 3-skin visual QA** (Cinémathèque/Broadcast/Brutalist) per the design handoff's `[human]` checklist remains the manual gate (needs a running backend + media + owner session + a matched provider).
- **Non-destructive layering invariant** (cardinal): a re-extract never drops enrichment data and a re-enrich never drops file fields — the two layers are written independently and merged only by the resolver.

**Per-field source-of-truth (F36, ADR-051)** — standing per-item, per-field source decision over precedence; fully CI-testable, **no network** (provider half against the in-process fake). Maps to the QA checklist §2 smoke items; the cardinal invariants are file-first default, source-pin-not-value, and atomic-batched writes.
- **Resolver — decision short-circuit (replace)** (`internal/resolver`, pure, no I/O): a decision pins display to the decided source (`file` / `provider:<name>` / `manual`) **over** mapping order; with **no** decision the field resolves **file-first** under `default_source: file` (the bug fix — a provider no longer masks the file), and `default_source: mapping` restores today's first-non-empty. The decision map is pre-loaded alongside enrichment/curation (the ADR-013 purity invariant — a decision change re-renders with no re-fetch/re-scan). *(QA 2.3)*
- **Resolver — merge untouched (RD1 regression guard)**: merge-field resolution (union + per-value F30 curation, combined provenance) is **byte-identical** with and without F36 — the source decision is **replace-only** and must not perturb set fields. *(QA 2.4)*
- **Source-pin, not value-pin** (cardinal): a `file` decision reflects a later re-extracted file value (drive via the forced re-extract seam); an `adopt provider` decision reflects a re-enriched value; only a `manual` decision is a frozen literal. This is the property that makes "I edited the file and it now shows" true for a decided field. *(QA 2.5)*
- **Writeback uses the decided value, ONE atomic batch per file (RD5/P0-4 — NON-NEGOTIABLE)**: with N decided replace fields (+ merge fields' curated sets), a write produces **exactly one** `WriteBatch` invocation for the file (assert call-count = 1 — the per-field-regression guard) carrying the decided values, through the existing F30 durable queue (one `kind=writeback` job per file); the copy→write→rename atomicity (ADR-041) and crash-replay (ADR-048) are unchanged. *(QA 2.6)*
- **Decision mutations are DB-only (RD5)**: `PUT`/`DELETE …/decision` performs **no** file write — no `WriteBatch` call, no `.holodex-tmp`/`.holodex-new`. The file is touched solely by the explicit write action. *(QA 2.7)*
- **Sync recompute**: a field is *out of sync* iff the decided value ≠ the value embedded in the file; after a successful write it reads in-sync **without** mutating the decision (the convergence rule — no silent flip from `provider` to `file`). *(QA 2.9)*
- **Multi-provider (§8)**: the control offers one `Adopt` per **matched** provider (a provider with no value for the field is omitted); two providers disagreeing on a replace field is **self-evident** from the two distinct value chips — the old informational "providers differ" hint was removed in the chip redesign (HOLODEX-112), so only the out-of-sync pill is ever `text-warn`. The `provider_trust_order` config (HOLODEX-118) decides the *undecided* winner **among providers** (first-listed wins; unlisted keep mapping order behind them), with the file layer still ahead of all providers under `default_source: file` and any per-field decision overriding it. Covered by two in-process providers disagreeing on a replace field: (1) first-listed wins when the file is empty; (2) file still wins when present; (3) an unlisted provider ranks behind a listed one; (4) a per-field decision short-circuits the order; (5) absent config keeps mapping order (`internal/resolver` `TestResolve_ProviderTrustOrder_*`). The **per-provider match/enrich/clear UI** (HOLODEX-119) widens the SPA's single-provider assumption (`provider = sources.find(…)`) to a per-provider list on both detail pages — a **frontend-only** change over the already-per-provider backend, so it carries no new Go test; it is verified end-to-end via QA §3.9a–d against two enabled providers (a second `providers/tmdb` sidecar), across all 3 skins. Note the two-tier rule: the Enrich/Clear **buttons** come from the provider **registry** (`/enrich/sources`), while a provider's **chip** additionally requires it to be a configured `source:` for that field in `metadata-mappings.yaml`.
- **API** (`PUT`/`DELETE /media/{id}/fields/{canonical}/decision`): owner-gated (**401/403** without owner), **400** bad source/canonical, **404** unknown id/field, **409** soft-deleted, **200/204** happy path; untrusted `manual_value` sanitized on the same path as F30 manual add. `httptest` over a real repo. *(QA 2.8)*
- **Frontend** (Vitest + a11y): the new `SourceSelect` is a `role="radiogroup"` with `aria-checked` segments and **roving tabindex** (one Tab stop, arrow-key select — cf. F22 `EnrichPicker`); per-segment `aria-label` names the value; the control + candidates + out-of-sync pill are **owner-only** (absent from the DOM for non-owners — the field renders read-only as today); selecting a source shows **no** file-write spinner (DB-only); **all 3 skins** (tokens-only — the `rg 'zinc-|sky-|…'` guard stays empty; the selected-segment treatment and the warn-vs-muted signal separation eyeballed per skin via the `[human]` checklist).
- **RD6 implicit-winner legibility (HOLODEX-245)**: `resolveSelection()` (`web/src/lib/f36.ts`) is the shared core `selectedChipKey`/`isPendingSelection` project from — one walk of the branch, so the two can't independently drift on when an implicit (non-`standing`) winner fires. `f36.test.ts` pins it against **both** payload shapes: the simplified test-fixture convention (`decision` omitted) and the **real API shape** (`decision` always populated, `standing:false` for an implicit winner — the resolver's `replaceMarkers()` never returns a nil marker) after a first pass keyed off `!field.decision` compiled, passed the fixture-shaped tests, and was a no-op against live data, caught only by fetching a real enriched video. `SourceSelect`/`CurationChip`'s `pending` chip variant (dashed ring, hollow dot, `·{provider}, pending`) is presentational only — no change to `needsWriteback`/`in_sync`/the resolver's precedence order; the writeback dialog's decided/undecided split (HOLODEX-213) is unaffected. The writeback dialog's `image_url` row now also renders a read-only file-vs-enriched thumbnail comparison (mirrors the existing `was:` idiom); `matchesFile` was reordered to gate before the `image_url` branch so the "already in file, nothing to write" case applies uniformly across display types. **Live 3-skin QA** confirmed AA+ contrast (text 15.7–18.1:1, dashed border 8.5–16.4:1) against a real TMDB-enriched video.
- **Writeback dialog commits a decision (HOLODEX-273)**: checking a box in `WritebackFormDialog` — individually or via **Select all** on the undecided group — is itself the commit action (the dialog's equivalent of `SourceSelect`'s explicit Confirm), so `submit()` creates a standing `field_source_decisions` row for every newly-checked **replace** field before the file write, closing the gap where a bulk write left the DB reporting the field undecided/RD6-pending even after the value landed in the file. `ensureDecision` is a no-op for a row already `decision.standing` (no redundant `PUT`), for `image_url` display fields (RD5 — a candidate pick there stays `SourceSelect`-only), and for merge/multi fields (RD1 — `Genres`/`Actors`/`Director` keep F30 per-value curation and never carry a source decision, even though the dialog's `fields` prop is the full unfiltered `resolved[]` array and lists them as rows too). An edited row (live value ≠ its pre-edit seed) commits `manual` with the edited value rather than pinning the original winning provider, so the new decision never disagrees with what was actually written. **Live-verified** end to end against a real TMDB-enriched video (`backend-films`, video id 8): select-all over 13 undecided fields → submit → independently `curl`'d `GET /api/v1/media/8` confirmed `overview`/`release_date`/`runtime`/`status`/`original_language`/`homepage` flipped to `{source: "provider:tmdb", standing: true}`, an edited `external_provider_id` landed as `{source: "manual", manual_value: "…", standing: true}`, `genres`/`actors`/`director` stayed `decision: null`, `poster_url` stayed `standing: false`, and an already-decided `tagline` row fired no extra `PUT`. Frontend-only change over the existing owner-gated `PUT .../fields/{canonical}/decision` endpoint (F36) — `decide` in `+page.svelte` calls the same `api.setFieldDecision` `SourceSelect` already uses, with `canonical` sourced from the resolved field (not user-typed) and `manual_value` on the same accepted path as F30 manual add; `/security-review` confirmed no new mutation surface and no findings.
- **Film bulk-attach dialog: default search term + optional starting scene number (HOLODEX-300)**: `FilmBulkAttachDialog.svelte`'s search input now seeds from the film's title (`filmName` prop) instead of starting empty — a one-time seed, not a live prop sync (mirrors `WritebackBatchDialog`'s `initialBatch` pattern; the film name can't change while this dialog is open). The starting-scene-number field is now optional per design handoff §4c ("omitted means every selected video attaches unnumbered"): a nullable `*int64`/`number | null` threads end to end (Svelte state -> `api.ts` -> JSON body -> `bulkAttachFilmVideos` handler -> `BulkAttachFilmVideos`), reusing `insertFilmVideo`'s pre-existing nil-safe "unnumbered, never collides" handling rather than adding new logic -- the nil path also skips the per-video collision query entirely. `TestBulkAttachFilmVideosUnnumbered` (`internal/repo/films_test.go` and `internal/api/films_test.go`) covers the omitted-field path at both layers, alongside the pre-existing `TestBulkAttachFilmVideos` (sequential numbering, mid-batch collision rollback) and `TestFilmVideoSceneCollision`. **Live-verified** against `backend-films`/a real film ("Dune"): default search populates the film title, a blank starting-scene-number attach produces unnumbered (`—`) scene cards, all 3 skins render the changed elements with correct token contrast. Caught by this review pass: `commit()`'s blank-check originally called `.trim()` on `startingSceneNumber`, but `bind:value` on the `type="number"` input coerces it to a `Number` once any digit is typed (documented precedent: `FilmAttachDialog.svelte`'s `confirm()`), so `.trim()` threw and broke the numbered-attach path entirely -- fixed to check `startingSceneNumber !== ''` directly, matching the sibling component.
- **Scene number edit in place (HOLODEX-326)**: closes the gap left by F56's attach/detach-only model — an already-attached video's scene number can now be corrected without a detach+reattach round trip. `PATCH /films/{filmId}/videos/{videoId}` (`internal/api/film_videos.go`'s `updateFilmVideoScene`) + `internal/repo/films.go`'s `UpdateFilmVideoScene` reuse `filmSceneOccupant` (the same collision lookup `insertFilmVideo` already shares between attach and bulk-attach), so the 409-naming-the-occupant / no-auto-bump invariant holds identically for edit — except re-setting a video's own current number is explicitly a no-op success, not a collision (the occupant-is-self case). Mounted in the same `requireOwner` group as the existing attach/detach/bulk-attach routes — no new gate to test. `TestUpdateFilmVideoScene` (`internal/api/films_test.go`) covers the happy-path renumber, the self-number no-op, the 409-with-occupant collision, clearing to unnumbered, 404 on an unattached pair, and 401/403 unauthenticated. Frontend: a shared `EditSceneNumberDialog` (`web/src/lib/components/film/`) mounted from both the film detail page's scenes grid and the media detail page's Films chip row, opened by turning the existing read-only scene-number badge into a real `<button>` (a sibling of the video card's `<a>`, never nested inside it, avoiding a nested-interactive-element violation) via `web/src/lib/components/video/VideoCard.svelte`'s new optional `onEditScene` prop. Scene-number parsing/validation is shared with `FilmAttachDialog`'s identical rule via the new `web/src/lib/components/film/sceneNumber.ts` (`/simplify` caught the two dialogs re-implementing the same positive-whole-number-or-blank check independently and had this extracted). `/simplify` also caught and fixed: films/[id]'s save handler doing a full `reloadDetail()` refetch where a local array patch (already used by the media page's equivalent handler) is both cheaper and sufficient, since the scenes list's sort order is itself `$derived` from the patched array. `/security-review` found no new vulnerabilities — `film_id`/`video_id` are bound exclusively from validated URL params (never the request body), all queries parameterized, and the 409 payload shape is identical to the pre-existing attach conflict response. **Live-verified** against `backend-films` (a real film with two attached "Dune" scenes): renumbering via both dialogs, the self-number no-op, the 409 collision naming the correct occupant, and the badge/button rendering correctly across all 3 skins (Cinémathèque, Broadcast, Brutalist).
- **Clearing a scene number (HOLODEX-576)**: Svelte 5's `bind:value` on `<input type="number">` binds `null` once the field is cleared (`to_number`: `'' → null`), not `''` — a `$state('')` default stays `''` only until the field is first edited. `parseSceneNumberInput` checked `''` alone, so `Number(null)` (0) failed the positive-integer rule and the edit dialog couldn't clear a number; the bulk dialog's inline copy had the same hole. `sceneNumber.ts` now treats `''`, `null` and `undefined` as blank, and `FilmBulkAttachDialog` routes through it instead of its own check (`/code-review` caught the duplicate). `sceneNumber.test.ts` pins the `null`/`undefined` case, which fails with the old check. **Live-verified** on the stress fixture (`/films/9000`): clearing `#1` and saving PATCHes `scene_number: null` (204) and the badge reads `—` after reload; typing `1` restores `#1`; a cleared starting number in the bulk picker attaches unnumbered (204).
- **Crop frame holds its ratio in a short modal (HOLODEX-583)**: `CropEditor`'s `.crop-frame` has `overflow:hidden`, so its automatic minimum height is 0 and, as an item in the `Modal` body's flex column, it shrank below its `aspect-ratio` height once the dialog hit `max-h-[80vh]`. `cropAffine` maps the frame onto a fixed-ratio canvas (`cropTargetSize`), so a non-target-ratio frame stretched the saved crop vertically and squashed it horizontally. The frame is now `shrink-0`. **It also fits the viewport (HOLODEX-676)**: the title and button rows are pinned, and `.crop-frame--fit` takes the frame's height from what the 80vh panel has left (`80dvh − 13rem`, floored at 8rem) with its width following the role's ratio, so the body no longer scrolls at ordinary heights. Banner uses the `lg` panel. Live-measured with a driven browser on the stress fixture: Save and the whole frame are on screen with no body scroll for all three roles at 1366×650 (headshot 306², poster 204×306, banner 720×270), 1280×720, 375×812 and 1024×420 (where the 8rem floor binds); a save at 1366×650 produced a 600×900 poster with no guard warning; a four-line save error keeps both buttons on one line and Save visible, with the middle region scrolling while it shows. There is no unit test: the fault is flex layout, which jsdom does not compute. `cropGeometry.test.ts` still pins the math, and the existing dev guard in `CropEditor` (`console.warn` when the live frame ratio drifts more than 2% from `CORE_ROLE_ASPECT`) is the runtime tripwire. It warned `1.078 ≠ 1.000` before the fix. **Live-verified** on the stress fixture (`/people/20301`): at 1280×720 the headshot frame measured 413×383 before the fix and 398×398 after it, and at 1280×600 the poster frame holds 2:3 (398×597). No guard warning followed the fix.
- **Sort on entity video grids (HOLODEX-38, spec SP6)**: the person, tag and studio grids share one list schema, `entityVideosSchema` (`listState.ts`). `listState.test.ts` "Entity video grids" pins four things. The schema offers exactly `MEDIA_SORTS` and defaults to `added_desc`. Its preference key, `holodex:sort:entity-videos`, is shared by the three grids and is separate from Videos' `media` key. It serializes only `sort`: the facet comes from the route, and the seed never enters the URL. A visitor loses a Completeness sort, and the owner keeps it. The backend needs no new test, because `/media` already orders entity facets through one `orderBy()`. `TestListVideosRandomSeeded` covers the seeded paging, and `media_ids_test.go` covers the run's seed echo. **Live-verified** on the stress fixture (`backend-stress` + `web`):
  - `/people/9000`: picking Title A→Z writes `?sort=title_asc` and the preference, and leaves Videos' key unset.
  - Random requests `sort=random&seed=N` with one fetch per change, keeps the seed out of the URL, and shows ↻. ↻ refetches under a new seed and returns to the top.
  - Three 20-row pages of `tag=9000` under one seed tile 47/47 with none repeated.
  - `/tags/9000` opens in the saved Random. Back from a video reopens the same order at `scrollY` 900, because the snapshot is keyed by the sort.
  - A client-side hop from `/people/9000` to `/people/9001` remounts the grid, so its URL sync writes the new path.
  - Play all under `duration_desc` starts on that sort's first video.
  - At 375px on `/studios/9000` there's no horizontal overflow. The select is 200×32 in `surface`/`rule`/`ink` with a 2px radius.

  **Standing gaps:** no component test for `EntityVideos`, the same as the other detail-page wiring. Load more under Random wasn't exercised live, because no fixture entity has more than 50 videos; the API tiling check above stands in for it.
- **Enrich success line (HOLODEX-86)**: the line's wording is pure and lives in `enrichRefresh.ts`. `enrichedLine` names the provider and the field count, and an empty response reads "No values came back" rather than claiming success. `refreshAllLine` collapses a Refresh-all fan-out into one clause. The timing is in `StatusLine` (`statusLine.svelte.ts`). `statusLine.test.ts` pins the 4 s clear, a newer line restarting the clock so the old timer can't cut it short, and `show('')` clearing at once. `api.test.ts` pins that `runEnrichRefresh` sets the line only **after** the reload, and that a 503 leaves it cleared. It also pins that Refresh all lists only the providers that ran: not `rate_limited`, `needs_review` or `no_candidates`. **Live-verified** on the stress fixture (`backend-stress` + `enrich-stub`, `/people/9050`) with a MutationObserver on `p[aria-live]`. The picker's automatic apply showed `Enriched from alpha · 6 fields` and cleared by 4 s. A manual confirm in the 25-match `flood` picker showed `Enriched from flood · 32 fields`, and per-provider Refresh showed its line too. On `/people/9051`, Refresh all read `Enriched from alpha, bravo, charlie, delta, stress-provider-with-a-very-long-name-40, slow · 121 fields` and then opened the `flood` picker for its `needs_review` row. The line sits outside the closed Details fold (`elementFromPoint` hits it, muted `rgb(155,144,130)`, 14 px). A screenshot of the hidden pane lands after the 4 s clear, so the build-vs-mockup check used these measurements. The pages themselves have no component test, the same standing gap as the other detail-page wiring.
- **Owner-view lock on core images (HOLODEX-43, F25.35)**: `PersonImageSet` (`internal/repo/person_images.go`) now emits `locked` per core role, by the same `upload`/`promoted` rule as `LockedCoreRoles`, so the server stays the one judge of "locked". `TestPersonImageSetLocked` (`internal/repo/person_images_test.go`) pins upload → locked, promoted → locked, enrichment → not locked, empty slot → absent; flipping the rule to "always locked" fails it on the banner. `TestPersonDetailImageSet` (`internal/api`) checks `locked: true` on the wire after an owner upload. Frontend: the page's `editBtn` snippet moved into `person/CoreImageEditButton.svelte` so it can be rendered under test; `coreImageEditButton.test.ts` is the repo's first `svelte/server` `render()` test (no DOM environment needed) and pins the lock + "(yours — kept on re-enrich)" `aria-label`/`title` for an owner's locked slot, the plain "Replace poster" label for an enrichment slot, the compact headshot staying `h-6`, and no button at all for a visitor. **Live-verified** on the stress fixture (`backend-stress-open-9600` + `web-9600`): an owner upload to an image-less person (`/people/20004`) shows the lock on the headshot only (muted `rgb(155,144,130)`, "Add banner" unchanged); a seeded poster-led person shows it on banner, poster and the 24×34px compact headshot; with Owner view off, no Edit control or lock renders. Not live-verified: an enrichment-sourced slot, since the fixture's providers return no image assets. The SSR test covers it.
- **Entity-generic seam (`BaselineSource`, ADR-052 — built)**: the resolver merge core (`ResolveFields`) is parameterized by a `BaselineSource`; `Resolve` is the video wrapper (`NewVideoBaseline` = file layer). A unit drives `ResolveFields` with a **non-video** `BaselineSource` to prove entity-agnosticism, and a guard asserts `Resolve == ResolveFields(NewVideoBaseline(…))` — so the deferred People/Studio fast-follows ride the same tests with a different `BaselineSource`. The decision store + primitive still key by `(entity_type, entity_id, canonical_field)`; video-only is exercised now.

**People on the unified model (F37, fast-follow ② / HOLODEX-10)** — persons through `ResolveFields` + decisions + curation; fully CI-testable, no network (fake provider). Maps to the [F37 QA checklist](design/people-source-of-truth-qa-checklist.md) §2 smoke items; the cardinal invariants are **RD6 additivity**, **name-materializes-not-pins (RD1)**, and **merge cleanup (RD5)**.
- **`personBaseline`** (`internal/resolver`, pure): `name` resolves from the record; every other canonical person field resolves an empty baseline; person fields flow through `ResolveFields` with **zero resolver-core changes** (the ADR-052 seam pays off — reuse the existing non-video-baseline unit shape). *(QA 2.1)*
- **RD6 additivity (cardinal)**: an enriched person with **no** decisions resolves every field to exactly what the raw-enrichment view showed — the refactor changes nothing until the owner decides. Snapshot-style equality test. *(QA 2.2)*
- **Decision short-circuit for persons**: `record` (blank-pin), `provider:<name>` (source-pinned — a re-enrich flows through), and `manual` (frozen literal) each override the default; the person payload vocabulary is `record` (mapped or stored per spec Open Q1 — pin whichever with tests). **No `in_sync`** on person resolved fields; `enriched[]` retired from `GET /people/{id}`. *(QA 2.3, 2.7)*
- **Name is not a decision (RD1)**: `PUT /people/{id}/fields/name/decision` → **400**; the rename path is `POST /people/{id}/rename` — one transaction: `people.name` updated, old name inserted as an F23 alias, FTS matches the old name afterwards; rename onto another person's name → **409** (with id/name/video count) and **no mutation** — never an auto-merge (the F23 homonym rule). *(QA 2.4, 2.5)*
- **Merge cleanup (RD5)**: `mergePersons` drops the duplicate's `field_source_decisions` + `metadata_curation` rows in the merge transaction; the canonical person's rows are untouched (extend the existing F23 merge tests). *(QA 2.6)*
- **API parity**: person decision/curation endpoints mirror the media ones — owner-gated (401/403), 400 bad source/canonical/unmatched-provider, 404 unknown person/field; `manual_value` sanitized on the F30 path. `httptest` over a real repo. *(QA 2.4)*
- **Frontend** (Vitest + a11y): `f36.ts` helpers gain a `baselineKey` param — `record` chips anchor/fold/select exactly as `file` chips do, and the **default keeps the media page byte-identical** (existing tests untouched); `CurationChip` treats `record` as muted baseline provenance; the rename confirm dialog is focus-trapped, Escape returns focus to the opening chip, and activating a non-record name chip fires **no** decision call; no Write button / out-of-sync pill in the person DOM; 3-skin `[human]` eyeball per QA §4. *(QA 2.8, §3–§4)*

**Studio as an entity (F38, fast-follow ③ / HOLODEX-11, ADR-053)** — the third entity on the decision model; the new axis vs. person is **derived links**: `video_studios` follows the *resolved* `studio` field, not raw extraction. Fully CI-testable, no network. Cardinal invariants: **link-follows-resolved-value (RD1)**, **orphan-on-empty** (HOLODEX-535; was prune-on-empty), **RD6 additivity**, and **zero resolver-core diffs**. Maps to the [F38 QA checklist](design/studio-entity-handoff.md#qa-checklist-3-skin).
- **`studioBaseline`** (`internal/resolver`, pure): `name` from the record, every other field an empty baseline; RD6 additivity (undecided enrichment resolves to the provider value) and the record blank-pin both hold; asserted with **zero resolver-core changes** (`internal/resolver/studio_baseline_test.go`). *(§2.2)*
- **Derivation matrix — `ReconcileVideoStudios` (repo, sole writer)**: create / idempotent-repeat / replace / empty(blank-pin/soft-delete) each reconcile `video_studios` to exactly the resolved names; a studio shared by two videos is **not** orphaned when only one is fixed; a multi-mapped field yields one link per value; empty names dropped; an id-deduped studio cleared from every video is kept and re-linked by the same id (`internal/repo/studios_test.go`). *(derivation matrix + orphan-on-empty)*
- **Derivation via real endpoints (RD1)**: `PUT /media/{id}/fields/studio/decision` adopting a provider **moves** the derived link with no rescan (`GET /studios` reflects it); clearing reverts to the file-first value and drops the adopted studio from `GET /studios` (orphaned, not deleted); `?studio_id=` filters media by the link (`internal/api/studios_test.go`). The relink also fires on video enrich apply/clear, refresh, and scan upsert (best-effort; startup backfill is the one-time catch-up, gated on an empty `video_studios`).
- **Studio entity endpoints (RD5)**: `/studios/{id}/fields/{canonical}/decision` + `/curation` mirror the person shapes — `name` → **400** (read-only identity), unknown field → 404, unknown studio → 404, visitor → 401/403; resolved payload carries **no `in_sync`** (studios have no file). Reuse the shared `record` vocabulary (extracted to `record_vocab.go`, exercised by the existing F37 person tests).
- **Frontend** (verified live, 3 skins): `/studios` list + `/studios/{id}` detail (Details hidden until a field beyond `name` resolves), media-detail studio→entity link (target from `video_studios`, always matches the displayed value), search Studios group, nav link; tokens-only (token-guard clean, tokens react across Cinémathèque/Broadcast/Brutalist). *(§3–§4)*

**TMDB company enrichment (HOLODEX-121, F38 S3)** — the studio page's curatable fields; provider-side + registry + endpoint work over the *already entity-generic* enrich service, resolver, and chips (zero core diffs, the F37/RD5 property proven a third time). Untrusted provider company data flows through the **existing** sanitize + host perimeter; **no file writes, no new SSRF/asset surface** (the logo is a plain `image_url` field on the same `image.tmdb.org` host as posters, never downloaded — the F25 image store is not generalized, spec Non-Goal / P2-3). Fully CI-testable, no network (in-process `Fake` studio).
- **Provider (`providers/tmdb/tmdb_test.go`)**: `/describe` advertises `studio` + `description`/`country`/`logo` (and `logo` is **not** an asset kind); `/search/company` resolve maps name + `origin_country` disambiguation (id-path returns confidence 1.0); `/company/{id}` enrich maps `description`/`country`/`website`/`logo`, with `website` falling back to the durable TMDB company page when `homepage` is absent and `logo` omitted when `logo_path` is null; **no `assets[]`**.
- **Service (`internal/enrich`)**: the entity-generic `Enrich` runs studio resolve→enrich→provenance→clear against the `Fake` studio; the `logo` field resolves as `image_url` and never touches the person-image asset-download path (which stays gated to `person`).
- **Endpoints (`internal/api/enrich_test.go`)**: owner-gated `/studios/{id}/enrich/{resolve,,clear}` mirror the person trio — full apply flow surfaces `fake:description` provenance on the studio detail `resolved[]`; a token gate returns 401 without the header, 200 with. No relink on studio-entity enrich (it changes the studio's own fields, not the video→studio links).
- **Registry**: `description` (long_text), `country`, and `logo` (image_url) added; `studioScalarFields` gains `logo`. Operators enable it by adding `studio` to the provider's `entity_types` (the `Supports` gate).

**Self-hosted studio logo (HOLODEX-130, ADR-057)** — **supersedes** the S3 "logo is never downloaded / F25-store-not-generalized" note above (§F38 S3): the studio logo is now a downloaded, normalized, self-hosted **derived cache of the resolved `logo` field**, served from our own origin instead of the hotlinked provider CDN. The scope stays *minimal* (one logo per studio; no upload/gallery/suppression), so it reuses the person normalize spine and the ADR-039 asset perimeter rather than cloning the person-image subsystem. Fully CI-testable, no network (a live `httptest` "CDN" on the provider's base host serves a real JPEG).
- **Disk layout (`internal/studioimage/studioimage_test.go`)**: `ImagePath` builds `{dir}/{studioID}/{id}.jpg` from server-assigned integer ids only (no request-value path component, the ADR-038 traversal invariant); `Store`/`Remove` round-trip atomically (temp+rename, no leftover `.tmp`), and removing an absent file is not an error.
- **Cache index (`internal/repo/studio_logos_test.go`)**: `ReplaceStudioLogo` is single-slot (`UNIQUE(studio_id)` — count stays 1 across replaces) and **advances the id** on each replace (the `?v=` cache-buster); `GetStudioLogo` round-trips the row and 404s when absent; `GetStudio`/`ListStudios` attach `LogoVersion` (the API turns it into the served URL). The prior HOLODEX-126 "lowest-provider-wins over the enrichment field" test is retired — the cache is a single row keyed by studio, tracking the *resolved* logo.
- **Relink + serve + SSRF (`internal/api/studio_logo_test.go`)**: end-to-end `RelinkStudioLogo` fetches through the winning provider's SSRF-guarded client, normalizes, stores, and serves `GET /studios/{id}/logo` as **200 `image/jpeg` + `immutable`** (a decodable image); the `/studios` list carries the **self-hosted served URL**, not the CDN; the relink is **idempotent** (unchanged resolved URL → no re-download, stable id); a **blank-pin** decision (via the owner endpoint, exercising the trigger) clears the cache → 404; a resolved logo URL on an **off-allowlist host is refused** by `FetchAsset` and nothing is cached (the ADR-039 perimeter holds for studios, not just person portraits); a studio with no cached logo serves **404** (the SPA renders the monogram, no placeholder route).
- **Provider unchanged**: TMDB still emits `logo` as an `image_url` **field** (`providers/tmdb/tmdb_test.go` unchanged) — the download is entirely core-side, so there is **no provider/contract change** and no new outbound host beyond the already-allowlisted `image.tmdb.org`.
- **Frontend** (verified live, 3 skins + visitor): `/studios/{id}` Details gains per-provider Enrich/Clear (owner) reusing `EnrichPicker`, and an `image_url` logo branch (img preview + source chip for owner, img + provenance badge for visitor); tokens-only, QA'd across Cinémathèque/Broadcast/Brutalist. *(§3–§4)*

**Provider brand icon (HOLODEX-134, ADR-059)** — the **per-provider** analogue of the self-hosted studio logo: a provider advertises an optional `brand_icon` in its `/describe`, and Holodex downloads, normalizes, and self-hosts it so the SPA can render a provider glyph in place of the repeated "from `<provider>`" provenance text. Unlike the studio logo (a per-entity *field*), the icon is a property of the provider, so it is the first **additive `/describe` change** (a top-level `brand_icon`, no protocol bump) — but the download/normalize/serve/monogram spine is ADR-057 reused verbatim. Triggered at **boot + config-reload only** (a brand mark is static), not per enrich. Fully CI-testable, no network (a live `httptest` provider serves both `/describe` and the icon JPEG on its base host).
- **Disk layout (`internal/providericon/providericon_test.go`)**: `ImagePath` builds `{dir}/{id}.jpg` from the server-assigned row id only — the provider **name never touches the path** (ADR-038 traversal invariant); `Store`/`Remove` round-trip atomically (temp+rename, no leftover `.tmp`); removing an absent file is not an error.
- **Cache index (`internal/repo/provider_icons_test.go`)**: `ReplaceProviderIcon` is single-slot per provider (`UNIQUE(provider)`) and **advances the id** on replace (the `?v=` cache-buster); two providers are independent; `GetProviderIcon` round-trips and 404s (`ErrNotFound`) when absent; `ListProviderIcons` reflects the set; delete is idempotent.
- **Relink + serve + directory + SSRF + reconcile (`internal/api/provider_icon_test.go`)**: end-to-end `RelinkProviderIcon` reads `/describe` via `DescribeProvider`, fetches the `brand_icon` through the SSRF-guarded client, normalizes, stores, and serves `GET /providers/{name}/icon` as **200 `image/jpeg` + `immutable`** (a decodable image); the public `GET /providers` directory carries the **self-hosted served URL** cache-busted by row id; the relink is **idempotent** (unchanged advertised URL → no re-download, stable id); a provider advertising **no `brand_icon`** caches nothing and 404s (directory omits `icon_url` → SPA monogram); a `brand_icon` on an **off-allowlist host is refused** by `FetchAsset`, nothing cached; `RefreshProviderIcons` **prunes the orphan** icon of a provider removed from the registry (no FK cascade).
- **Provider (`providers/tmdb`)**: the TMDB sidecar advertises `brand_icon` only when `TMDB_BRAND_ICON_URL` is set (its own logo is SVG, which the raster ingest rejects) — env-gated so no brittle default ships; the `/describe` struct gains the field (existing `providers/tmdb/tmdb_test.go` still green).
- **Frontend scaffolding** (type-checks clean; live QA lands with the consumers HOLODEX-135/136/137): `EnrichSource` gains `icon_url`; a `providers` store lazily loads the public directory; `ProviderIcon.svelte` renders icon-or-monogram on the shared `bg-logo-plate` (tokens-only, token-guard clean). Not yet mounted on a route — the provenance badge / enrich chip / website label wire it in.

**Studio logos in the list (HOLODEX-126, F38 follow-up)** — surfaces the S3 `logo` in the `/studios` list as a leading well. The list payload gains `logo_url` via **one extra batch query**, leaving the shared `namedCountQuery` untouched and avoiding an N-way per-studio resolve. Fully CI-testable, no network.
- **List payload attach (`ListStudios` / `attachStudioLogos`, repo)**: after the shared list query, a single `SELECT entity_id, value FROM entity_enrichment WHERE entity_type='studio' AND field_key='logo' AND entity_id IN (…)` fills `Studio.LogoURL`; a studio with a `logo` row carries it, a studio with **none** carries empty (not another studio's logo), and when two providers store a logo the **lowest provider name wins** deterministically (`internal/repo/studios_test.go`). Explicitly the **stored** provider logo, not the resolved one (a blank-pinned logo still shows in the list; the detail page stays authoritative) — an accepted, documented list-only edge.
- **Fallback render (frontend, verified live, 3 skins)**: each row opens with a fixed ~40×26 `bg-logo-plate` well — `logo_url` present → real logo (`object-contain`, `alt="{name} logo"`); absent → a monogram (name's first glyph, upper-cased, `text-logo-plate-ink`, `aria-hidden`). Logo rows and monogram rows are the **same height** (the alignment constraint). New `--logo-plate-ink` token; tokens-only (token-guard clean; reacts across Cinémathèque/Broadcast/Brutalist). *(§3.1b)*

**Studio external-id de-dup (HOLODEX-122, ADR-054)** — the deterministic counterpart to name-based aliases; converges same-company spellings by the TMDB company id, fully CI-testable, no network. Cardinal invariants: **external-id-first resolve precedence**, **dedup-by-id across two spellings**, **name fallback when the id is absent**, and **the sidecar never displays/resolves**.
- **Resolve precedence + dedup + back-fill (`resolveOrCreateStudio` / `ReconcileVideoStudios`, repo)**: two videos whose resolved studio names are *different* spellings sharing `tmdb:174` converge to **one** studio (count 2, first-seen name wins, RD6); a name with no id resolves by name only; an id supplied later back-fills onto a name-created studio and a third spelling then converges; **prune-on-empty cascades the `studio_external_ids` row** (proven by re-creating after clearing all links) (`internal/repo/studios_test.go`). *(external-id resolve precedence + dedup + name fallback)*
- **Capture (TMDB provider)**: the movie mapping emits `_studio_external_ids` = `"tmdb:<id> <name>"` per named, positive-id company, aligned with `studio` (`providers/tmdb/tmdb_test.go`).
- **Side-map parse (`studioExternalIDsFromRows`, api, white-box)**: only `_studio_external_ids` rows contribute; `"<id> <name>"` splits on the first space (names keep internal spaces); malformed entries skipped; no rows → nil (name-only) (`internal/api/studios_internal_test.go`).
- **Sidecar is inert to display/resolve**: `FieldsFromRows` skips `InternalFieldPrefix` (`_`) keys so `_studio_external_ids` never reaches the media-detail `enriched[]` list (`internal/enrich/enrich_test.go`); it is not a mapped canonical field, so the resolver ignores it (unchanged `ResolveFields`). **No new provider host/asset/SSRF surface; no media-file write.**
- **Ingest-time shape guard (HOLODEX-258, `sanitizeStudioExternalIDs`, enrich)**: unlike `_person_external_ids` (core-synthesized, F32), `_studio_external_ids` is provider-authored end-to-end as one self-describing `"<id> <name>"` string, so `sanitizeFields`'s generic `SanitizeValue` pass alone never validated that the id token is a well-formed `namespace:id` pair. `sanitizeStudioExternalIDs` runs right after `sanitizeFields` and drops any value whose id token isn't `ns:id` with both halves non-empty — mirrors `sanitizePeople`'s ADR-055 guard for the person channel. Pure-function table test plus an end-to-end fake-provider test proving the call-site wiring drops a malformed value while a well-formed one survives (`internal/enrich/enrich_test.go`).
- **Deferred (tracked)**: the browse **facet** entity-switch (HOLODEX-120: `?studio_id` + a Studios dropzone replacing the legacy `?studio=` string facet) — the legacy `?studio=` string filter stays working meanwhile. *(The TMDB company enrichment slice, HOLODEX-121/S3, has landed — see above.)*

**Universal enrichment unique-key invariant (HOLODEX-123, ADR-055)** — generalizes the studio dedup above
into a cross-entity rule: **every provider record carries a namespaced id `<namespace>:<id>` and it is the
sole identity/de-dup key; no name fallback for provider-supplied identity**, and a namespace is a **shared
identity space** (two providers emitting the same id converge). This ADR is docs-only; the concrete tests
land with the implementation issues and are enumerated there:
- **Perimeter enforcement (HOLODEX-124)** — a `/resolve` candidate, `/enrich`, or `people[]` credit with an
  empty or non-`<namespace>:<id>` id is **refused**; a namespace not advertised in `/describe.id_namespaces`
  is rejected; a single `ParseExternalID` helper is the one place the grammar is enforced (adversarial:
  bare id, empty namespace, embedded space, spoofed namespace).
- **Person id-first identity (HOLODEX-125)** — `person_external_ids(external_id PK)` + external-id-first
  resolve mirrors the studio precedence tests (dedup two spellings by shared id; cross-provider convergence;
  a homonym with a *different* id stays a **separate** person — the collision the name path caused). The
  **owner-curated** name-alias/merge path (F23) stays name-based and is unaffected — its tests are unchanged.
- Note the studio "**name fallback when the id is absent**" (above) is the **owner-decided/custom** studio
  value path (human intent), not a provider-supplied identity — the invariant leaves it intact.

**Owner person & studio media linking + writeback (F40 / HOLODEX-114, ADR-072)** — the fourth entity slice:
the owner *authors* a person/studio link and *persists it to the file*, and `video_people` migrates from
scan-time raw-extraction to **resolved-value derivation** (the studio pattern, generalized). Fully
CI-testable, no network (provider half against the in-process fake). Cardinal invariants: **one writer of
`video_people`**, **lossless cutover** (derivation sources ⊇ extraction sources), **canonical-name
round-trip closes**, **role is derived-from-field, never authored**, and the **person orphan-grace +
authored-identity guard**. Maps to the [F40 design handoff](design/person-media-linking-handoff.md) 3-skin QA.
- **Migration (P0-1)**: `video_people.role TEXT NOT NULL DEFAULT ''`, PK → `(video_id, person_id, role)`,
  `people.orphaned_at TIMESTAMP NULL`; the **down** migration collapses duplicate-role rows to
  `(video_id, person_id)` and drops the columns; **existing user links survive** the up→down→up cycle
  (ties the migration-safety invariant). A person in two roles on one video is **two rows, distinct by
  role**; a role-less link stores `''` and **re-derives stable** (no spurious second row — the
  `NULL`-in-composite-PK hazard the sentinel avoids).
- **Generalized reconcile — `RelinkVideoEntity` (repo, sole writer of `video_people` *and* `video_studios`)**:
  the derivation matrix from F38 is re-run per person-typed field **and** studio — create / idempotent-repeat
  / replace / empty each reconcile links to exactly the resolved names; a person/studio shared by two videos
  is **not** pruned when only one is fixed; a multi-valued field yields one link per value; empty names
  dropped. **Role assignment**: a name resolved from `actors` links `role='actor'`, from `director`
  `role='director'`, from a role-less person-typed field `role=''` (`internal/repo`). *(derivation matrix
  incl. unset role)*
- **Studio regression under the generalization (P0-8, cardinal)**: the **entire existing
  `internal/repo/studios_test.go` derivation + dedup suite passes byte-for-byte** against `RelinkVideoEntity`
  — F38 behavior (link-follows-resolved-value, prune-on-empty, external-id precedence) is unchanged. This is
  the regression guard that lets one function replace two.
- **Single-writer guard (P0-3, cardinal)**: the raw-extraction people branch is **removed** from
  `replaceAssociations` — a repo-level test asserts a scan upsert leaves `video_people` untouched **until**
  the post-commit reconcile runs, and a **CI grep guard** (sibling of the token guard) asserts exactly one
  `INSERT … INTO video_people` site in `internal/repo` (the reconcile). A curated actor not in the file
  **appears** after the curation reconcile with no rescan (the display-vs-truth split is dead for people).
- **Lossless cutover loss-guard (P0-4/RD9, cardinal)**: a fixture library whose people come from `Artist`,
  `Cast`, `Performer`, **and** `Director` tags is migrated + backfilled; **post-backfill active link count
  ≥ pre-migration** (the job records both and **fails loudly** on unexplained shrinkage). Adversarial:
  removing `director` from the marked set (or a `peopleKeys` tag with no mapped field) trips the guard —
  proving it catches a dropped source. Backfill is **idempotent** (second pass = 0 changes) and ordered
  migrate → backfill → serve (the `''` default never surfaces a wrong role).
- **First-import link from embedded tags (RD9 (d)/(e), HOLODEX-408/409, cardinal)**:
  `TestFirstImportLinksPeopleFromEmbeddedTags` (`internal/metadata/people_link_e2e_test.go`) drives
  the **real** scanner → `UpsertVideo` → `RelinkVideoEntity` with an `Extractor` fake whose output is
  exiftool-shaped JSON parsed by the real `mapExiftool` (exposed via `export_test.go`) — the seam every
  earlier relink test skipped by seeding the `Artist` row into `extra` by hand, which real extraction
  never produced. Asserts `Artist: "A, B"` + `Cast: "C,D"` + `Director` on a fresh scan yield five
  distinct `video_people` rows under a mapping that **omits** `multi: true`. Mutation-tested both ways:
  dropping the `Extra` append → `[]` linked; dropping the forced-`multi` → `["A, B"]` as one person.
- **Canonical-name round-trip (P0-7/P0-11, cardinal)**: writeback flattens resolved `actors` → `Artist`
  (comma-delimited) and `studio` → `Publisher` using each entity's **canonical** name; a re-scan
  `splitMulti`-splits `Artist` back and the reconcile re-links **exactly the same** person set — **no
  duplicate person, no "Alice, Bob" single person**, studio re-links to the same entity. Adversarial: a
  linked person whose file spelling was an **alias** is written as the **canonical** name, and the re-scan
  still resolves to the same entity via `resolveOrCreatePerson` (the property that keeps the round-trip
  stable). Reuses the F28 extractor round-trip fixture (`Artist="Audrey Tautou, Mathieu Kassovitz"` → 2).
- **Orphan grace + sweep + authored-data guard (P0-2/P0-9/RD8; people, studios and tags since
  HOLODEX-535)**: losing an entity's last link **stamps `orphaned_at`** (does **not** delete); a link
  returning **before** the sweep clears the stamp. The sweep deletes `orphaned_at < now()−30d` **only**
  for entities with no link and **no authored data**; an authored orphan is **kept and counted as
  skipped**. The predicate is enumerated once (`orphanAuthoredSQL`, `internal/repo/orphans.go`), and
  `internal/repo/orphans_test.go` covers it. Cases: studio stamp / fresh-orphan kept / relink clears /
  aged unauthored deleted with its `entity_enrichment`; aliased studio survives (the HOLODEX-535 repro);
  a shared studio is never stamped; a stale stamp on a linked entity is never swept; tag detach stamps
  and sweeps; a bare tag is stamped at creation and stays searchable (FTS untouched by the stamp); a tag
  with an alias / category / parent / child / writeback exclusion survives; a purge cascade stamps
  people, studios and tags; an aliased person survives while a plain one is swept; a film-credited person
  survives (the credit would cascade away); an uploaded or promoted headshot, a rejected
  headshot, an uploaded logo and a logo halo protect, a provider-downloaded image alone does not
  (HOLODEX-548); a keep-separate tag survives while a review-queued one is
  swept with its queue pair; a tag's stamp dirties no other video's completeness. The job wrapper
  (`internal/orphansweep/sweep_test.go`) records `orphan-sweep` runs with counts, stays quiet when
  nothing was due, and records errors.
- **Homonym safety (F23, cardinal)**: linking/deriving a person by a name that collides with a *different*
  real person **never auto-merges** — `resolveOrCreatePerson` name routing is reused, so two same-name people
  stay distinct (the existing F23 collision tests cover the seam; the picker surfaces disambiguation, it does
  not merge).
- **API / owner-gating (P0-6/P0-7/P0-10/P0-11)**: the link picker writes through the **existing** curation
  `add` endpoint (no new route) and writeback through the existing `POST /media/{id}/writeback` — both
  `requireOwner` (**401/403** without owner; **200/202** with). The reconcile fires post-commit on curation
  add/suppress/clear and decision set/clear for a person-typed **or** studio field. Untrusted picker/curation
  values sanitized on the F30 `manual` path; no name injection into the exiftool/mkv write (the
  `/security-review` seam).
- **Frontend** (Vitest + a11y): the new `LinkPicker` is a `role="combobox"` + `role="listbox"` popover with
  **roving tabindex** (cf. `EnrichPicker`), Esc/click-outside close + **focus-return** to "+ Add", a
  persistent **Create "<query>"** row (inline bare-create, RD10), and loading/empty/error `aria-live` status;
  a name matching no entity creates name-only and links in one step; owner-only (**absent from the DOM** for
  non-owners). The **role badge** on the person page tags videos by derived role (set = `text-accent`, unset
  = "Appears in"), two tags when one person holds two roles on one video. **All 3 skins** (tokens-only — the
  `rg 'zinc-|sky-|…'` guard stays empty; the accent left-border active-row and the role tags vs. the
  active-state accent eyeballed per skin via the handoff `[human]` checklist across Cinémathèque / Broadcast
  / Brutalist).

**Owner-mode video editing — poster upload, studio placement, file-metadata gating (F52, HOLODEX-251/HOLODEX-252)** —
rounds out owner-mode video editing alongside F40 in the same branch. Fully CI-testable, no network.
Cardinal invariants: **an uploaded poster is immune to automatic replacement**, and **file metadata
never reaches a non-owner response**.
> **Retired 2026-08-16 (HOLODEX-115)**: F52 originally shipped a bespoke, zero-source `commentary`
> field (an owner note with no mapped sources) alongside this row's other cardinal invariants below.
> The owner determined the file's `Comment` tag should be whatever the *system owner* maps it to via
> `metadata-mappings.yaml` (ADR-013), not a hardcoded application facet — `overview` (TMDB plot
> synopsis) already had exactly that mapping in `internal/writeback/tags.go`'s `formatMap`, and was
> simply stuck read-only in the UI. `commentary` was removed entirely (`internal/registry/registry.go`,
> the local mapping YAMLs, and `+page.svelte`'s dedicated section/derived/filter clause), and the
> generic Metadata `dl`'s `long_text` branch was extended to render `SourceBadge` for any long_text
> replace field an operator maps — `overview` picks this up automatically, same as any other replace
> field. The **mechanism** the two bullets below originally described (a zero-source mapping field
> loads and decisions round-trip generically) is still real and still covered — see
> `TestDecisionAPI_OverviewReplaceField` (`internal/api/decisions_test.go`) for the current exemplar
> (manual override + adopt-provider + clear, on `overview`) — only the concrete `commentary` field
> itself is gone. `registry_test.go`'s `TestCriticality` and `resolver/complete_test.go`'s
> `TestComplete_AllExcludedYieldsZeroScore` swapped their zero-criticality exemplar to `deathdate`.
- **Zero-source mapping field (P0-2)**: `mapping.parse` no longer skips a YAML field entry whose
  `sources` list is empty — only a blank `canonical` is dropped. A field entry with no `sources:`
  loads; `GET /media/{id}` omits that field's row until a manual decision exists, then includes it
  with `candidates: []` (no file/provider candidates ever compete) — `internal/mapping`,
  `internal/resolver`. Regression: every existing multi-source field's precedence is unchanged
  (existing mapping tests re-run clean).
- **Replace-field decision round-trip generalizes to long_text (HOLODEX-115)**:
  `PUT/DELETE /media/{id}/fields/{canonical}/decision` behaves identically for a `long_text`
  replace field (`overview`) as for a plain-text one (`title`/`studio`) — owner-gated, sanitized
  manual value, no file write at decision time — via `TestDecisionAPI_OverviewReplaceField`, which
  reuses the same `setFieldDecision`/`clearFieldDecision`-shaped harness `title`/`studio` already use.
- **Poster upload tier (P0-5/P0-6, cardinal)**: `model.ThumbnailUploaded` is a new terminal state;
  `POST /media/{id}/poster` (multipart, size-capped, decode+normalize, mirrors the
  `person_images.go` upload test shape) writes to the existing `thumbnail.ThumbPath` and sets state
  `uploaded`; an oversized/undecodable image → 400, no partial write; storage unconfigured → 503.
- **Uploaded posters are sweep-immune (P0-8, cardinal, adversarial)**: the startup-sweep query
  (`thumbnail_state IS NULL OR = 'failed'`, `internal/repo/repo.go`) is asserted **not** to match
  `'uploaded'` — a fixture library with an uploaded poster, after a full sweep + rescan cycle, has an
  **unchanged** thumbnail file (byte-identical). Adversarial: a test asserting the sweep query's `IN`/`OR`
  clause explicitly excludes `uploaded` fails loudly if a future edit widens the clause.
- **Revert (P0-7)**: `DELETE /media/{id}/poster` removes the uploaded file, resets state, and
  triggers the same extract/enqueue path `regenerateThumbnail` already uses — a subsequent
  `GET` serves the file-derived poster again, not a 404.
- **File-metadata gating (P0-11, cardinal, data-exposure)**: not just a frontend toggle — verified at
  the point a visitor (no session / non-owner) actually can't observe codec/container/bitrate/path
  data through any response path the page uses. If that data already ships in the `GET /media/{id}`
  JSON payload regardless of caller (gated only by frontend render), this is a **security-review
  finding**, not a passing test — flag explicitly rather than assume the UI gate is sufficient.
- **Studio-near-title relocation (P0-10)**: pure template/layout change — the resolved `studio`
  field's value, decision control, and entity link are unchanged in substance; a Vitest render check
  confirms the studio row is a sibling of `<h1>`, not a descendant of the metadata `dl`, and that it
  is excluded from the generic canonical-field loop (no duplicate render).
- **Frontend** (manual driven-browser QA, no automated harness — §0/§11's standing gap): the generic
  Metadata `dl`'s `long_text` branch renders `SourceBadge` (not a read-only paragraph) for a `long_text`
  replace field when `isOwner`, matching the pattern the row's other display branches already used
  (HOLODEX-115) — verified end-to-end on `overview` against `backend-films`: expand/stage/confirm via
  `SourceBadge`, `PUT /media/{id}/fields/overview/decision`, "Write decisions to file" →
  `mkvpropedit`-written `Comment` tag confirmed via `exiftool -Comment`; the poster upload trigger is a
  labeled button with a visually-hidden file input (never `display:none`), disabled + spinning while in
  flight; the Remove control appears only when `thumbnail_state === 'uploaded'`. Tokens-only (`rg
  'zinc-|sky-|#'` clean);
  **all 3 skins**.

**Provider render hints + non-canonical field auto-registration (F39, HOLODEX-128, ADR-056)** — a provider
advertises per-field render hints in `/describe.field_hints`; Holodex persists them and **auto-registers**
any stored **non-canonical** shadow field as a **display-only** row on video/person/studio, with zero
per-operator mapping config. Fully CI-testable, **no network** (in-process fake advertising hints). Cardinal
invariants: **the four-tier ladder** (operator mapping > code registry > provider hint > title-case; a hint
never shadows a canonical or `_`-key), **presence-driven** (no value → no row), **display-only** (no
decision/curation coupling), **`image_url` allowlist-gated**, and **backward-compat** (no hints/values →
byte-identical to pre-F39). Maps to the [F39 QA checklist](design/provider-render-hints-qa-checklist.md).
- **Contract decode (`internal/enrich`)**: `Manifest.FieldHints` parses a `field_hints` map; a manifest with
  **no** `field_hints` decodes unchanged; hints are sanitized/validated on ingest — over-long `label` capped
  and control-chars stripped, unknown `render`→`text`, unknown `group`→`extended`; a hint on a canonical key
  or a `_`-prefixed key is dropped. *(QA 2.1)*
- **Ladder precedence (pure)**: a small overlay resolves `(label,render,order)` for a key top-down (mapping ▸
  registry ▸ persisted hint ▸ title-case); a provider hint governs **only** a key the code registry does not
  define; canonical keys ignore hints. *(QA 2.2)*
- **Persistence (`provider_field_hints`, repo)**: reading `/describe` in an owner action replaces that
  provider's rows in one write txn (delete-where-provider + insert) under `writeMu`; the read path resolves
  hints from the table with **no** provider call (migration `00NN` up/down applies cleanly). *(QA 2.3)*
- **Auto-registration predicate + ordering (rides `ResolveFields`, all 3 entities)**: a shadow key is
  surfaced iff present **and** non-`_` **and** non-canonical **and** not already mapped/synthesized; an
  unmapped canonical key and a `_studio_external_ids` row are **not** surfaced; the presence gate drops
  valueless keys; auto-registered fields sort after canonical ones by (group, order, key). Extends the
  ADR-052 non-video-baseline unit to prove the append works for video, person, and studio with the resolver
  core unchanged. *(QA 2.4, 2.5, 2.6, 2.7)*
- **`mapping.Field.Display` propagation**: `ResolveFields` sets `Display = f.Display` if non-empty else
  `registry.Lookup(...).Display`; empty `Display` reproduces today's output (regression guard). *(QA 2.9)*
- **Security — `image_url` gate + display-only**: a hinted `image_url` value on an allowlisted host
  (ADR-039 `asset_hosts` / `base_url`) resolves as an image; a non-allowlisted host resolves as `text` (the
  field is marked non-image), so a provider cannot make the browser beacon an arbitrary host; `url` non-http
  → text; an auto-registered field carries **no** `Decision`/`Candidates`/curation `Items`, and the
  decision/curation endpoints reject its (unmapped) canonical key. *(QA 2.8, 2.10)*
- **Backward-compat golden (cardinal)**: a provider with no `field_hints` and an entity with no non-canonical
  values → resolved output **byte-identical** to pre-F39 (snapshot equality). *(QA 2.11)*
- **Frontend** (Vitest + a11y): a read-only `ChipValueList` renders one `border-rule` pill per value (no
  ✕/＋); the auto-registered read-only branch switches on `display` (text/long_text/chips/url/image_url) and
  shows a single `ProvenanceBadge`, **no** owner controls for owner or visitor; the "Additional details"
  group + divider render only when ≥1 field is present; tokens-only, QA'd across **all 3 skins** (token-guard
  clean; badge-vs-chip collision eyeballed per skin). *(QA 2.12, §3–§4)*
- **Promotion path (live QA)**: adding a `metadata-mappings.yaml` entry for an auto-registered key +
  reload-config moves it into the curatable set with source chips — the provider hint no longer governs it
  (frontend-observable; no new Go test beyond the ladder unit). *(QA 3.6)*

**Unified entity name-identity (F43, ADR-061)** — the **name** companion to ADR-055's provider-id invariant:
one per-entity normalized `nameKey` (unique across canonical ∪ aliases) + a shared alias/merge/rename/
keep-separate spine across **person / studio / tag**. Fixes the `"fox"`/`"Fox"` split and gives studios/tags
the merge+alias people already have. Generalizes F23's tests to three entities; fully CI-testable, no network.
Maps to the [F43 QA checklist](design/entity-identity-qa-checklist.md). Cardinal invariants (§4): **case/whitespace
never forks identity**, **studio merge survives re-derivation**, **backfill auto-folds only the provably-safe**,
**kept-separate never nags**, **id→name never cross**. Production probe: **14 hard pure-case pairs, 56 near-misses (41 tags)**.
- **Name-identity core (`resolveOrCreateByName` + a per-entity `normalize` registry, repo)**: resolve order
  **id→name→create** (external-id first per ADR-054/055, then `nameKey` over canonical ∪ aliases, then create);
  a `nameKey` owned by a **canonical name or an alias** routes to the same entity. **Per-entity normalize**:
  person/studio fold **case + edge whitespace** only, tag folds **case + all whitespace** — table-driven cases
  assert `"fox"≡"Fox"≡" fox "` for all three, `"sci fi"≡"scifi"` for tag, and `"Mary Jane"≢"MaryJane"` for
  person/studio. A change to a `normalize` fn is treated as a migration (index rebuild).
- **Collision matrix — all three modes × scan/editor × entity** (`internal/repo` + `internal/api`): (1)
  **canonical↔canonical case** — scan routes silently to the existing row (no second entity); an editor rename
  onto another entity's `nameKey` → **409**, no mutation. (2) **canonical↔alias** — adding an alias equal to
  another entity's canonical name → **409**; scanning that string routes to the alias's canonical. (3)
  **alias↔alias** — two entities cannot both own the same alias `nameKey` (unique per type). No path auto-merges
  (the homonym rule). Parameterized across person/studio/tag off a shared table.
- **Merge (per entity, shared helper)**: de-duped association union; decisions/curation/enrichment **moved not
  dropped** where non-conflicting (survivor's win on conflict); loser's name → alias; loser deleted;
  self-merge/unknown-id → 400/404. **Derived-link entities (studio, and person under ADR-072)**: after the
  merge, a derivation pass (`RelinkVideoStudios`, or the generic `RelinkVideoEntity` for person — scan/enrich/
  decision) does **not** recreate the loser — the registered alias re-routes it (the cardinal re-derivation
  invariant). When F43 and ADR-072/F40 both land, the person case runs against `RelinkVideoEntity`; until then it
  is the re-scan case (F23 raw-extraction).
- **One-time backfill (`internal/repo` + a `cmd/holodex` job, ADR-028)**: over the current library it auto-folds
  the pure-case hard pairs (survivor = lower id, move-not-drop) and inserts `identity_review_queue` rows for the
  near-misses — **never** merging a near-miss; recorded as one observable job run (no path/secret in `detail`);
  **idempotent** (second pass folds/queues nothing); the fold ordering lets the unique `nameKey` index build clean.
- **Review queue + keep-separate (`internal/repo` + `internal/api`)**: the loose-key detector flags a pair only
  when it is a fuzzy near-miss (different `nameKey`), excluding exact matches (already collapsed) **and**
  `entity_keep_separate` pairs; scan-time flagging is idempotent and inside the scan transaction (no prompt, no
  merge). `GET /owner/duplicates` returns pairs grouped by type with counts; `dismiss` writes keep-separate and
  the pair **never re-surfaces** on a subsequent scan/detector pass.
- **Search / FTS parity (RD11)**: `person_aliases` migrates into the shared `entity_aliases` + `entity_aliases_fts`
  (entity_type-filtered); the **F23 search-by-alias behavior is byte-identical** pre/post (existing F23 search
  tests pass unmodified) before the old table is dropped; **studio + tag** aliases now surface their entity in
  global search (diacritic-folded, deduped with name matches, per-group limit) — the F23.5 guarantee, three entities.
- **Person conformance (RD11)**: the person `nameKey` becomes case-insensitive; all F23 endpoints/scan-routing/
  search behavior are preserved (the F23 suite is the regression guard); the 6 person hard pairs fold in the backfill.
- **Endpoints**: `alias add/delete`, `merge`, `rename` for **studio + tag** mirror the person shapes — owner-gated
  (**401**), **400** invalid/self-merge/empty, **404** unknown, **409** cross-entity name collision; `GET
  /owner/duplicates` + `POST …/dismiss` owner-gated. `httptest` over a real repo, parameterized by entity.
- **Identity is DB-only (no media-file writes)**: no alias/merge/rename/dismiss path issues a `WriteBatch` or
  touches `.holodex-tmp`/`.holodex-new`; zero `/writeback` calls on any identity surface (the F37/ADR-053 precedent,
  asserted).
- **Frontend** (Vitest + a11y, then live 3-skin): `AliasPanel` on person + studio (not tag); `EntityPicker`
  (generalized `PersonPicker`, roving-tabindex/focus-trap/Esc/focus-return); `/tags` **manage mode** (selectable
  pills + per-pill rename/alias/merge menu); the **exact-collision card** (bordered, blocking) vs the **near-miss
  soft-warning** (muted, non-blocking, "create anyway"→keep-separate) render distinctly; the "N possible duplicates"
  **banner** (`--warn`, owner-only) deep-links the tab; the `/owner/duplicates` tab (Option-A dense rows, tags
  first, Merge/Keep-separate). Owner controls **absent from the DOM** for non-owners; tokens-only (`rg` guard empty);
  the `--warn`/`--accent` separation holds on **Brutalist**; **all 3 skins**.
- **Tag aliases completed (HOLODEX-507, revised RD7 + RD12 + P0-10)** — the tag half the bullets above promised
  but never delivered:
  - *Search (P0-9 for tags)*: `TestSearchMatchesTagAlias` — a tag is found by an alias prefix and listed
    **once, by its canonical name**, including when its name matches too (the dedup half).
  - *Lowercase alias text (RD12)*: `TestTagAliasCRUD` — `"  SF "` stores as `sf`, a whitespace-only tag alias is
    refused; `TestMigration0056LowercaseTagAliases` — existing tag aliases are lowercased, a studio alias keeps
    its casing, and `entity_aliases_fts` still finds the rewritten row.
  - *Genre writeback (P0-10)*: `TestGenreWritebackValues_AliasCollapsesIntoCanonicalTag` — a raw genre that is an
    alias of an attached tag is **not** written beside it (`[sci-fi Drama]`, never `[sci-fi Science Fiction
    Drama]`). Mutation-checked: reverting the identity dedup fails it with exactly that triple.
    `TestGenreWritebackValues_AliasOfUnattachedTagWrittenCanonically` (HOLODEX-509) — the same alias of a tag
    only another video carries is still written as `sci-fi`; it failed with `[Science Fiction Drama]` before the
    fix. (It used to detach the tag from this video, which HOLODEX-614 made a removal; see below.)
  - *Removing a tag sticks (P0-8b, HOLODEX-614)*: `TestGenreWritebackValues_DetachedTagNotWritten` — a removed
    tag stays out of the write set while the provider supplies it by name or alias, a re-enrich does not attach it
    again, and adding it back by an alias returns it. It failed with `[sci-fi action Drama]` and both tags
    re-attached before the fix. `TestDetachTagFromVideo_StaysOffOnRescan` — detach records one genres suppress, a
    rescan of a file still carrying the tag leaves it off, and re-attaching clears the suppress.
  - *Frontend*: `AliasPanel` on `/tags/{id}` — live-QA'd on Cinémathèque against `backend-amv-9300`: add (stored
    lowercase), remove, visitor read-only chips with no controls, 375px with no horizontal overflow. No component
    harness exists for `web/` routes, so this is browser-driven only.
- **Studio alias search (HOLODEX-508, P0-9 for studios)**: `TestSearchMatchesStudioAlias` — a studio is found by
  an alias alone (`WB`) and listed **once, by its canonical name** when name and alias both match (`warner`).
  Before the fix the `WB` case returned no studios.
- **Adding a removed person back (P0-11, HOLODEX-661)**: `TestCuration_ReaddPersonReachesWriteback` — after a
  cast removal, adding the same person (in any case) or an unrelated one puts them in the server-computed
  writeback cast; `TestCuration_ReaddPersonByAliasLiftsEverySpelling` — adding them back by an alias lifts the
  removal from every spelling; `TestRenamePeopleIncludeReaddedPerson` — the rename plan's `{people}` names them.
  Mutation-checked: with the suppress clear disabled, the re-add cases fail (`[Person One]`, `Gala - Jane Doe.mkv`).
- **A claimed key's person or studio is linked (F49 FR3, HOLODEX-662)**: `TestRelinkVideoEntity_HonorsFieldClaims` —
  with provider-1's `credited` key attached to Actors and `label` attached to Studio, a relink links the person
  and the studio those keys carry, alongside the file's; picking the claimed provider as the studio source keeps
  the studio linked. Mutation-checked: relinking against the bare mapping fails with `[Person One]` and `[]`,
  and so does the studio decision's resolve.
- **A filename's person or studio is linked when extraction runs (F48.5e, HOLODEX-663)**:
  `TestExtractMedia_RelinksPeopleAndStudios` — with Actors and Studio reading `filename:people` and
  `filename:studio`, the on-demand Extract links the filename's person and studio alongside the file's;
  `TestBatchRunner_TriggerAll_ProcessesEveryVideoAndRecords` — Extract all relinks the matched video only;
  `TestExtractionHook_RelinksAfterExtraction` — a scan relinks once, after import-time extraction.
  Mutation-checked: without the relink each fails (`[Person One]`/`[]`, `relinked = []`, `[relink extract]`).
- **A provider credit names the person holding its id (P0-11, HOLODEX-664)**:
  `TestGetMedia_ProviderPersonIDBeatsAnotherPersonsAlias` — a credit spelled as another person's alias, whose
  provider person id the linked person holds, shows in the detail's actors row (the writeback cast) as the
  linked person; `TestCanonicalPeople_ProviderPersonIDFirst` — the rename's `{people}` does the same.
  Mutation-checked: without the id step they fail (`[P. One Jane Roe John Doe]`, `[Person One p. one Person Three]`).
- **Removing a person covers their provider-id credits (P0-11, HOLODEX-665)**:
  `TestCuration_SuppressPersonCoversProviderIDSpellings` — removing a person whose provider id a credit carries
  under another spelling keeps them off the cast and unlinked through a full relink; undoing it restores them.
  Mutation-checked: without the id spellings the relink brings them back (`[Jane Roe John Doe]`).

**In-app promote / override affordance (F44, HOLODEX-171, ADR-062)** — an owner-gated, DB-backed **tier-0**
override (`field_promotions`) that materializes an auto-registered (F39) non-canonical field into a synthetic
`mapping.Field`, making it a first-class **curatable** field via the *existing* F36 decision + F30 curation code
paths, on all three entities — with **zero** `metadata-mappings.yaml` editing. Rides F39's auto-registration and
F36/F30's resolver seams, so the diff is a synthetic field + a tier-0 fold, not a new editing model. Fully
CI-testable, **no network** (in-process fake advertising the non-canonical values). Cardinal invariants (§4):
**renders exactly once**, **presentation-global / curation-per-entity**, **de-/re-promote never loses curation**,
**tier-0 outranks YAML but never a canonical key**, and **zero-impact when unused**. Maps to the
[F44 QA checklist](design/promote-override-fields-qa-checklist.md) §2 smoke items.
- **Store (`field_promotions`, `internal/repo/promotions.go`)**: `SetPromotion` upserts a
  `(entity_type, field_key)` row under `writeMu` (stamping `created_at`/`updated_at` in `timeLayout`); a second
  `SetPromotion` on the same key updates in place (no duplicate row); `ClearPromotion` deletes and is a **no-op on
  a missing row**; `PromotionsForEntityType` returns only that type's rows. Mirrors `decisions.go`. Migration
  `0023_field_promotions` up/down applies cleanly and **preserves user promotions** across the round-trip (ties
  the migration-safety invariant). *(QA 2.1)*
- **Ladder tier-0 (pure)**: for a promoted key `(label,render,group,order)` resolves **promotion ▸ operator YAML ▸
  registry ▸ provider hint ▸ title-case** — first tier with an answer wins; a promotion's **empty** presentation
  column falls through to the lower tiers **for that column only** (empty `label` inherits the hint/title-case
  label while a non-empty `render` still wins). Extends the F39 four-tier overlay with tier-0. *(QA 2.2)*
- **Tier-0 outranks YAML (D3, cardinal)**: a **video** key that has **both** a `metadata-mappings.yaml` mapping
  **and** a promotion resolves the promotion's label/render/order **and** curatable status; the promotion
  `mapping.Field` **replaces** the YAML one on the `canonical` collision, so the field renders **once**. Every
  un-promoted key resolves exactly as ADR-056 defines (regression guard). *(QA 2.3)*
- **Non-canonical guard (cardinal)**: `SetPromotion` and the `PUT` handler **reject** a canonical key
  (`registry.IsKnown ⇒ 422`) and a `_`-prefixed key (`⇒ 422`); no row is created. The registry/schema contract
  and reserved sidecar keys stay inviolate — you cannot promote `bio` or `_studio_external_ids`. *(QA 2.4)*
- **Materialization + candidate derivation (D-candidate)**: a promoted key produces a synthetic
  `mapping.Field{Canonical: key, Filterable: false, Multi: render=="chips"}` whose **`ParsedSources` = one
  `provider:<ns>` per namespace present** for `(entity_type, entity_id, field_key)` in that entity's shadow rows
  (union across providers); the **baseline** (`file`/intrinsic) is always a candidate (empty for a provider-only
  person/studio key is fine); **`manual` is always available**. Candidates are entity-specific even though the
  promotion row is global — computed at resolve assembly from the already-loaded `Enrichment` map, so purity
  holds (no new per-field query). *(QA 2.5)*
- **Decision/curation attach + auto-registration yields (F36/F30/FR3)**: after materialization, `ResolveFields`
  attaches `Decision`/`Candidates`/`InSync` to a **scalar** promoted field and per-value union + F30 curation
  items to a **`chips`** promoted field — via the existing code paths, with **no merge-core change**;
  `ResolvedField.AutoRegistered == false`; and `AutoRegisterFields` **excludes** the now-mapped key with no new
  predicate, so it renders once, not doubled. Extend the ADR-052 non-video-baseline unit to prove it for video,
  person, and studio. *(QA 2.6, 2.7)*
- **Presentation-global / curation-per-entity (cardinal)**: a `field_source_decisions` / `metadata_curation` row
  on a promoted key for entity **A** does **not** affect entity **B**, while the label/render/order from the
  global promotion is shared. *(QA 2.8)*
- **De-/re-promote survives curation (cardinal)**: `ClearPromotion` reverts the key to an auto-registered row
  (`AutoRegistered == true`, no `Decision`); prior decision/curation rows persist (keyed by `field_key`,
  independent of the promotion row) and **re-apply** on a subsequent `SetPromotion`; the shadow value is never
  touched. *(QA 2.9)*
- **API (`PUT`/`DELETE`/`GET /admin/field-promotions/{entity_type}[/{field_key}]`)**: owner-gated (**401** unauth,
  before the handler); `PUT` → 204 upsert (body `label?/render?/group?/order?`), `DELETE` → 204 **idempotent**,
  `GET` lists a type's rows; `entity_type ∉ {video,person,studio}` → 4xx; canonical/`_` key → 422;
  `render`/`group` coerced to the F39 vocabulary; `label` control-char-stripped + capped 64 (reuse the F39 ingest
  sanitizer). A **type-global** route (not `/{entity}/{id}/fields/...`) — the URL must not imply per-entity scope.
  `httptest` over a real repo, mirroring `person_decisions.go`. *(QA 2.10, 2.12)*
- **Security (owner-authored config the resolver trusts)**: owner-supplied `label`/`render`/`group` are still
  **sanitized/coerced on ingest** (defense in depth — over-long label capped, control-chars stripped, unknown
  `render`→`text`), labels render as **escaped text** (Svelte, never HTML); a promoted **`image_url`** value on a
  **non-allowlisted** host resolves as `text` not `<img>` (the ADR-039 asset perimeter is **not** widened by
  promotion); `Filterable` is unconditionally **false**, so a promoted, provider-valued field never enters the
  browse facet / query-param path (no unvalidated-value-into-browse surface). `/security-review` before merge.
  *(QA 2.10, 2.11)*
- **Backward-compat golden (cardinal)**: with **no** promotions, resolved output + rendering is **byte-identical**
  to pre-F44 (the F39 baseline snapshot), on all three entities. *(QA 2.13)*
- **Frontend** (Vitest + a11y): `AutoFieldRows.svelte` gains `isOwner` — the **Promote** control renders only for
  the owner (**absent from the DOM** for a visitor); the inline editor emits the correct `PUT` body
  (`label?/render?/group?/order?`) and `DELETE` on **Remove promotion**; the render `<select>` offers exactly
  `text|long_text|chips|url|image_url`; after promotion the field leaves `extraFields` and renders through
  `SourceSelect`/`CurationFieldRow` **for free** via the existing `!f.auto_registered` partition; the editor is an
  **inline expander** (no popover/focus-trap machinery — DD1) that traps nothing but returns focus to the opening
  button on Esc/close; tokens-only (the `rg 'zinc-|sky-|…'` guard stays empty). **Live 3-skin visual QA**
  (Cinémathèque/Broadcast/Brutalist) per the QA checklist §4 `[human]` items — the Promote pill vs. the provider
  badge, the accent-outlined editor box, the `--warn` Remove vs. accent Save separation, and the auto→mapped
  partition move — remains the manual gate (needs a running backend + provider + owner session). *(QA 2.14, §3–§4)*

**Derived / computed person fields (F45, HOLODEX-73, ADR-063)** — a new **field-genre** (computed, source-less,
read-only) appended by a **pure `Derive(resolved, now)` post-pass** over `[]ResolvedField`, driven by a **closed Go
formula registry**, stamped with a **non-adoptable `computed:` provenance token**, with the **clock injected at the API
handler boundary** so the resolver stays pure. Seeded with `age` (`now − birthdate`) and `age_at_death`
(`deathdate − birthdate`) on Person. Rides F39's auto-registration append shape (ADR-056) and the ADR-052 entity-generic
core, so the diff is *a pass + two registry fields + a provenance token*, not a new editing model. **No migration, no
stored column, no auth/access/infra change** (`/security-review` N/A — recorded on the gate). Fully CI-testable, **no
network** (fixed `now` injected; birthdate/deathdate come from the enrichment shadow store or an in-memory
`[]ResolvedField`). Cardinal invariants (§4): **resolver stays clock-free**, **computed is never adoptable**,
**age / age-at-death are mutually exclusive**, **missing/unparseable input → no row for everyone**, and
**compute-on-read, never stored**. Maps to the [F45 QA checklist](design/derived-person-fields-qa-checklist.md) §2 smoke
items; the tests land with the implementation.
- **Registry genre marker (`registry.FieldDef.Computed`/`DependsOn`, `internal/registry`)**: `age`
  (`DependsOn:["birthdate"]`) and `age_at_death` (`DependsOn:["birthdate","deathdate"]`) join `KnownFields`, both
  `Computed:true` with labels "Age" / "Age at death"; `Lookup` returns them so label/display resolution and the SPA
  field switch already know the canonicals; a `Computed` predicate is available without a second registry. Every existing
  non-computed field keeps `Computed:false` (regression). *(QA 2.5)*
- **Formula registry — `deriveAge` / `deriveAgeAtDeath` (`internal/resolver`, pure, table-driven)**: `deriveAge` =
  `floor(now − birthdate)` whole years for a present, parseable ISO `birthdate`; `computable=false` (⇒ no row) when
  `birthdate` is **absent or unparseable**; **`deathdate` present ⇒ `deriveAge` yields no row** (age-at-death takes over).
  `deriveAgeAtDeath` = `floor(deathdate − birthdate)` requiring **both** inputs, `computable=false` if either is
  missing/unparseable, with `floor` correctness pinned at exact-anniversary boundaries. A **fixed `now`** makes both
  deterministic (no wall-clock flake). *(QA 2.1, 2.2)*
- **Leap-day convention (AC-9)**: `birthdate = 2000-02-29`, computed on `2026-02-28` vs `2026-03-01`, crosses the
  birthday **exactly once** — the documented convention asserted with a fixed `now`, so a future formula tweak that
  regresses the boundary is caught. *(QA 2.3)*
- **`Derive(resolved, now)` pure pass**: fixed `now` in ⇒ deterministic rows out, **no I/O, no package-level clock**;
  each emitted row is stamped `Computed:true`, `WinningSource == fieldsource.ForComputed(canonical)`
  (`"computed:<canonical>"`), registry `Label`/`Display`, and **nil** `Decision`/`Candidates`/`InSync` (structurally
  non-adoptable, like an auto-registered row); **mutual exclusion** — a person with both inputs yields **exactly one**
  row (`age_at_death`, never both), a living person exactly `age`; **ordering** — the computed row is positioned
  **immediately after `birthdate`** in `resolved[]` (adjacency is a payload guarantee, FR5). Extends the ADR-052
  non-video-baseline unit so the pass is proven entity-generic even though only Person seeds a formula today.
  *(QA 2.4, 2.5, 2.6, 2.7)*
- **Resolver purity guard (AC-8, cardinal)**: a **CI grep guard** (sibling of the token / single-writer guards) asserts
  `internal/resolver/` contains **no** `time.Now` and no package-level clock — `Derive` takes `now` only as a parameter.
  Break this and the resolver's determinism (load-bearing for ADR-051) silently rots. *(QA 2.4)*
- **`computed:` provenance token (`internal/fieldsource`, ADR-063 §D3)**: `Computed` const + `ForComputed(canonical)`
  formatter + `IsComputed` recognizer; the token is **deliberately kept out of `Valid()`/`ForNamespace()`** —
  `Valid("computed:age") == false` and `computed` is **absent** from `ForNamespace` — because it is not an adoptable
  decision source. A single definition backs both the SPA badge detection and the API guard (no drifting string
  literals). *(QA 2.8)*
- **Non-adoptable API guard (cardinal)**: a decision `PUT`/`POST` naming a `Computed` canonical (`age`/`age_at_death`)
  **or** any `computed:` source is **rejected 400** and **never** written to `field_source_decisions` — non-adoptability
  is enforced structurally (nil `Decision`) **and** at the endpoint, on person (and any future entity that seeds a
  computed field). *(QA 2.8, §3.8)*
- **API integration (`personResolved`, `internal/api`)**: with the `Handlers.now` seam set to a fixed clock,
  `personResolved` chains `Derive(resolved, h.now())` after `appendAutoRegistered` and emits the derived row(s) in
  `resolved[]` for a **birthdate-bearing** person, **omits** them otherwise; **owner and visitor payloads are identical**
  (D3 — no owner-only branch); the row carries `computed: true`, `winning_source: "computed:age"`,
  `derived_from` = dependency **labels** (e.g. `["Birthdate"]`), and **no** `decision`/`candidates`/`in_sync`.
  **Time-varying, never stored (AC-2)**: advancing the injected `now` past the next birthday **increments** the rendered
  Age with **no** DB write and **no** migration/column touched. *(QA 2.9, 2.10)*
- **Backward-compat golden (cardinal)**: a person with **no** birthdate (or with the computed fields un-registered)
  resolves + renders **byte-identical** to pre-F45 — the engine is zero-impact until an input is present. *(QA 2.12)*
- **Frontend** (Vitest + a11y): `providerFromWinningSource("computed:age") === ""` (the handoff §3 gotcha guard — no
  phantom "C" provider bubble); `calculatedFrom(["Born"]) === "calculated from Born"` / `calculatedFrom(["Born","Died"])
  === "calculated from Born and Died"`; the person page's compact field loop renders a computed row **read-only** with
  the phrase on the value's `title` + `aria-label` and **no** icon/badge — **no** `SourceSelect`, **no** promote pill,
  **no** Custom entry — identically for owner and visitor; the row sits directly under **Born** in the primary `<dl>`.
  **Live visual QA** (Cinémathèque/Broadcast/Brutalist) per the QA checklist §4 `[human]` items — the bare-number Age
  line under Born, the value hover-tooltip, and the tab-skip / screen-reader behavior — remains the manual gate
  (tokens-only; the `rg 'zinc-|sky-|…'` guard stays empty; the row adds no skin-dependent styling). *(QA 2.11, §3–§4)*

**Enrichment review workflow (F47, ADR-066, HOLODEX-186)** — a review queue + confidence-routed
auto-apply + durable "not matched" verdict + refresh bypass over the **already-shipped** F22/F36/F37/F38
enrichment machinery. **This PR (spec + ADR-066 + design handoff) is docs-only — S1–S4 are unbuilt**, so
the rows above (§4 backend, §5 frontend) and the invariants above are the *target*, not yet exercised.
Fully CI-testable, no network (fake provider, per the F22 precedent). Cardinal invariants: **a dismissal
is as durable as an acceptance**, **auto-apply never invents a new confidence model**, **Refresh never
re-searches** (all three above, §"Critical invariants"). Maps to the [design handoff's QA
checklist](design/enrichment-review-workflow-handoff.md#qa-checklist-3-skin) §2 smoke items; the F43
Duplicates-tab suite (`internal/api/duplicates_test.go`, `owner/duplicates/+page.svelte` tests) is the
direct structural precedent for both the queue endpoint and the tab's Vitest/Playwright coverage.
- **S1 — data model + endpoints** (`enrichment_dismissals` migration, dismiss/undismiss/refresh/
  refresh-all routes per entity type): migration up/down round-trip + cascade-on-entity-delete; the four
  new mutations mirror the existing `enrich/resolve`·`enrich`·`enrich/{provider}` route shape
  (`/people|studios|media/{id}/enrich/{provider}/dismiss` etc., `internal/api/enrich.go`'s `mountEnrich`
  pattern) and are `requireOwner`-gated identically (401 without token) — parameterized across all three
  entity types off one shared table, the same pattern F43's endpoints used for person/studio/tag.
- **S2 — `GET /owner/enrich-queue` + Enrichment tab**: the zero-cost membership query (excludes dismissed
  pairs, no `/resolve` calls); grouping/ordering per the design handoff's resolved Q3 (People → Studios →
  Media, actionable-first within a group); resolve-in-place on row click (no full refetch), matching
  `owner/duplicates/+page.svelte`'s `$state`/`$derived`/`$effect` shape.
- **S3 — `EnrichPicker` additions**: auto-apply threshold boundary (exactly one `>=0.85` vs. two-or-more —
  table-driven, pin the `0/1/2` candidate-count cases); dismissal write-then-close-then-`ondismissed`;
  `profile_url` scheme validation (server-side allowlist of `http`/`https`, adversarial `javascript:`/
  `data:`/malformed inputs — same posture as the rest of the provider contract, ADR-033 §6).
- **S4 — `EnrichProviderChips`**: linked-vs-unlinked primary-action branch (needs the `external_id` on
  hand — via whichever prop shape the implementer picks, per the handoff's open question 1); Refresh-all's
  partial-failure fan-out (one provider erroring/ambiguous must not abort or hide the others' results).
- **Security** (`/security-review`, spec Timeline step 4): the new dismiss/undismiss/refresh/refresh-all
  endpoints get the same `requireOwner` check as every existing enrich mutation — no new ungated surface;
  `profile_url` is the one new externally-influenced input (provider-supplied), covered by the
  scheme-validation test above — it is a plain link, never fetched server-side, so it is not a new
  asset-download/SSRF surface.
- **Known test-scope gap (spec Open Question Q1)**: Person's `external_id` isn't yet load-bearing for
  identity (ADR-055 gap, HOLODEX-125) — Refresh/Refresh-all tests for **Person** should either be scoped
  out until HOLODEX-125 lands, or explicitly assert the graceful-failure path if shipped ahead of it.
  Confirm scope before writing the S4 Person test cases (mirrors the design handoff's own open question 3).

**On-demand metadata extraction (F48, ADR-067, HOLODEX-191/192)** — filename parsing as a new
resolver source, extraction confidence-gated auto-apply/review-queue routing, merge→writeback
propagation, and snapshot-based rollback — generalizing F47/ADR-066's auto-apply pattern to a
**second, local-only** candidate source with a different (weighted, multi-component) scoring model
and a hard exact-match gate provider matching never needed. **This PR (spec + ADR-067 + design
handoff + this testing-strategy update) is docs-only — F48.1–F48.11 are unbuilt**, so the rows
above (§4/§5) and the Critical invariants above are the *target*, not yet exercised. Fully
CI-testable, no network — extraction is pure local parsing, and the F30 write queue / F43 loose-key
detector are already-shipped dependencies this spec reuses rather than reimplements. Cardinal
invariants: **the exact-match gate is never bypassed**, **a manual edit is a one-time-import
boundary**, **a revert is byte-for-byte and revertible itself**, **merge propagation never touches
the filename** (all four above, §"Critical invariants"). Maps to the [design handoff's QA
checklist](design/metadata-extraction-qa-checklist.md) §2 smoke items; F47's enrich-queue endpoint
+ `owner/enrichment/+page.svelte` suite is the direct structural precedent for both the queue
endpoint and this tab's Vitest/Playwright coverage.
- **Phase 1 — filename parsing + `filename:` shadow source** (F48.1/F48.2): pure token-grammar
  compilation and matching, no I/O, no auto-apply yet — table-driven over the fixture filenames ×
  patterns matrix in the spec's [Concepts & Model](specs/metadata-extraction.md#concepts--model).
- **Phase 2 — confidence scoring + routing** (F48.3/F48.4): the architectural risk lives here per
  the spec's own phasing note — ships behind a flag with auto-apply disabled (log-only) until
  ADR-067 lands (Action Item 2); tests should cover both the flag-off (log-only, zero writes) and
  flag-on paths, not just the scoring math in isolation.
- **Phase 3 — rollback foundation** (F48.9): snapshot-on-write lands *before* auto-apply is
  enabled (ADR-067 Action Item 3) — migrations 0025 (`metadata_extraction_review`)/0026
  (`file_writeback_snapshots`) up/down round-trip, `batch_id` grouping, and the byte-for-byte
  revert invariant above.
- **Phase 4 — triggers** (F48.5): on-demand first, then batch, then import-time, in the spec's own
  increasing-blast-radius order. The one-code-path regression guard (F48.5d) is the highest-value
  test in this phase — assert the shared extraction function's behavior once, then assert each of
  the three entry points calls it, rather than triplicating the routing assertions per trigger.
- **Phase 5 — Extraction review queue UI + preview** (F48.6/F48.7): the `ExtractionQueueRow` +
  preview-dialog rows in §5 above. Grouping **by video** rather than by entity type (a deliberate
  divergence from Enrichment — see the design handoff's "Resolved: grouping" section) is the one
  layout choice worth a dedicated component test: assert group membership/ordering (most-fields-
  pending-first), not just per-row rendering.
- **Phase 6 — merge → writeback propagation** (F48.8): depends on Phase 3 (snapshotting) being
  live, per the spec's own dependency note. **N** affected videos → **N** writeback jobs is the
  core assertion — extend the existing F23.9 person-merge test suite (and the future studio-merge
  one) rather than introduce a parallel merge test path.
- **Security** (`/security-review`, spec Routing): `requireOwner` gating on every new endpoint
  (extraction trigger/resolve/dismiss/revert — merge-triggered writeback is internal-only, so it
  adds no new endpoint), untrusted filename-token sanitization (F48.10b, same posture as F30.6b's
  manual-value handling), and the "no new outbound network surface" invariant (F48.10c) — extraction
  is local parsing, so a provider-SSRF-style test doesn't apply here, but a **zero-HTTP-calls**
  assertion over the extraction path takes its place.
- **Known test-scope gap (spec Non-Goals)**: filename *rewriting* (the deferred rename-schema
  follow-up, [HOLODEX-192](https://whoiskevinrich.atlassian.net/browse/HOLODEX-192)) is explicitly
  out of scope for this spec — no revert or merge test should assert a changed on-disk *filename*;
  flag it in review if a future PR conflates the two features.

**Claimed provider keys (F49, ADR-074, HOLODEX-218)** — a canonical field may **claim** a
differently-named provider key, so the key contributes its value as a candidate of that field and stops
auto-registering as a separate display-only row (the GH #178 fix: one paragraph rendering as *Overview*,
*Synopsis* **and** *Comments*). The root cause is a namespace mismatch — `appendAutoRegistered` built its
suppression set from **canonical names** while `AutoRegisterFields` tested it against the **raw provider
key**, so a key was suppressed only on spelling coincidence. Pure resolver change plus (slice B) a
`field_claims` store; **no network**, fully CI-testable. The cardinal invariants are **claims are
provider-scoped**, **suppression is unconditional**, **a claim can never suppress into a black hole**, and
**zero-impact when unused**.

- **Derivation (`resolver.ClaimedKeys`, pure)**: over the **effective** `[]mapping.Field` (post-
  `mergePromotions`), not the claims store — ADR-074 §D2. `sources: [tmdb:overview, provA:synopsis]` claims
  both; a **bare** source (`Comment`) and the **`file:`** namespace claim **nothing** (else one mapping's
  `Comment` would swallow every provider's `comment` key); an empty key claims nothing; providers and keys
  compare lowercased + trimmed, because synthesized person/studio fields and F44 promotions are built in
  code and never pass through the YAML parser.
- **Suppression (`AutoRegisterFields`, cardinal)**: a field whose `provider:key` is claimed does not
  auto-register. The pre-existing `rendered` canonical check is **retained** — the two catch different
  cases (`rendered` catches `tmdb:overview` when `overview` renders from the `file:` baseline alone with no
  provider source at all; `claimed` catches `provA:synopsis` feeding `overview`). A test must fail if
  either check is deleted.
- **Provider-scoped (cardinal)**: with `provA:rating` claimed and `provB:rating` not, the `rating` row
  **still auto-registers**, carrying provB's value, provB's provenance, and `WinningSource == provB:rating`
  only. Falls out of the existing per-`(provider, key)` accumulator with no special case — pin it so a
  future refactor to per-key suppression is caught.
- **Unconditional (cardinal)**: suppression does not depend on whether the claimed source **won** resolution
  for the entity being viewed — a claim states identity, not a per-entity outcome. Structurally guaranteed
  (`AutoRegisterFields` receives no resolution outcome); the observable half is pinned by asserting identical
  suppression with the claimed source listed **first** (wins) and **last** (loses) in the claiming field.
- **No black hole (cardinal, slice B)**: a claim whose target canonical is absent from the effective field
  set is **inert** — it neither suppresses nor appends, and the key auto-registers again exactly as pre-F49
  (ADR-074 §D4). This is a property of §D2, not a guard: suppression reads the *materialized* field set, so
  a claim that fails to materialize has nothing to suppress from. Assert the dangling case end-to-end
  rather than asserting a log line.
- **Store + API (slice B)**: migration `0029_field_claims` up/down applies cleanly and **preserves claims**
  across the round-trip; the PK is `(entity_type, provider, field_key)` — **wider than `field_promotions`
  on purpose**, so `provA:synopsis` claimed while `provB:synopsis` is not is representable. `PUT`/`DELETE`/
  `GET /admin/field-claims/{entity_type}[/{provider}/{field_key}]` owner-gated (**401** unauth before the
  handler), `DELETE` **idempotent**, unknown `entity_type` → 400, reserved (`_`) or canonical `field_key`
  → 422, target canonical not a field of that entity type → 422. A claim materializes as an **appended**
  `mapping.Source` (lowest precedence — adding a claim must never move the current winner) and merges
  **after** promotions. `PUT` on a promoted key clears the promotion **in the same transaction** (RD3).
- **Attached keys list (slice B, FR8)**: the owner-hub list is the only durable surface a claim has, so test it
  as data-integrity, not decoration. It renders every DB claim across all three entity types (a claim missing
  from the list is a claim the owner cannot remove); a **dangling** claim — target absent from
  `GET /admin/field-targets/{entity_type}` — renders as **Inactive** rather than being hidden or pruned
  (ADR-074 §D4, handoff DD9); Remove issues the idempotent `DELETE` and the key auto-registers again on the
  next resolve; Remove does **not** resurrect a promotion that claiming cleared. Partial load failure fails the
  page rather than rendering a list that silently omits an entity type. YAML `sources:` claims are **not**
  listed — assert that too, so the omission stays deliberate rather than becoming a bug report.
- **Frontend surfaces (slice B)**: no automated coverage — the Attach affordance, the DD5 confirmation strip
  and the FR8 list are verified live against the checklist,
  [claimed-provider-keys-qa-checklist.md](design/claimed-provider-keys-qa-checklist.md). Two items there earn
  their place: the fixture needs a **two-provider** auto-registered row (the DD3 checklist and the
  partial-attach outcome are both unreachable with one provider), and DD7 moved a **shipped** F44 control, so
  the promote pill is re-verified on `long_text` rows rather than only the new Attach pill.
- **Backward-compat golden (cardinal)**: with no claims and no provider source listed in any mapping,
  resolved output is **byte-identical** to pre-F49, on all three entities. Note this is *not* the same as
  "purely additive" — see below.
- **Known behaviour change (spec §8)**: a key an operator **already** lists under `sources:` stops
  auto-registering the day slice A ships. It was rendering twice, so a duplicate goes away rather than data
   — but a *losing* claimed source moves from the page to one click behind the F36 source chip. A test
  asserting the old doubled rendering is asserting the bug; update it rather than preserving it. Release
  note required.

**Tag governance & video enrichment (F50, ADR-075, HOLODEX-224)** — extends F43's tag identity spine
with a global deny-list, a strict one-parent hierarchy, automatic materialization of video-enrichment
`genres` into real Tag rows, owner-editable tag chips on the media page, and full-ancestor-chain genre
writeback. Also fixes a latent correctness gap found while spec'ing this feature: `video_tags` carries no
provenance today, so `replaceAssociations()`'s unconditional delete-and-reinsert on every rescan would
silently wipe any manually-added or enrichment-derived tag the moment either of those write paths
existed. **This PR (spec + ADR-075 + design handoff + this testing-strategy update) is docs-only — none
of S1–S9 is built yet**, so the §4/§5 rows and Critical invariants above are the *target*. Fully
CI-testable, no new network surface — deny-list/hierarchy/materialization are pure DB + resolver-layer
changes reusing F43's already-shipped `resolveOrCreateByName`/`entity_aliases`/near-miss machinery rather
than reimplementing it. Cardinal invariants: **rescan never destroys a non-file tag association**, **the
deny-list is unbypassable because it lives inside the resolver, not at each caller**, **a hierarchy edit
can never create a cycle**, **materialization is idempotent and alias-canonicalizing** (all four above,
§"Critical invariants"). Maps to the [design handoff's QA
checklist](design/tag-governance-and-video-enrichment-qa-checklist.md); `/tags`' existing pill ⋯ menu
(rename/alias/merge) and its near-miss card are the direct structural precedent for both the hierarchy
menu action and the media-page add-tag flow's collision handling.
- **S1 — `video_tags` provenance + `replaceAssociations` fix** (P0-1, ADR-075 D3): ships first,
  independently of any new feature — it is a latent bug fix, not new surface area. The single
  highest-value test in this spec (§4 row above); every later slice's tests depend on this one being
  correct, since S4/S5 are the write paths whose data S1 stops the scanner from silently destroying.
- **S2 — deny-list** (P0-2/P0-3, ADR-075 D2): table-driven across all three enforcement call sites
  (scanner/manual-attach/materialization) sharing one assertion helper, since they route through the same
  `resolveOrCreateByName` guard — a passing S2 suite that only exercises one call site would miss a
  regression at the other two.
- **S3 — hierarchy** (P0-4/P0-5, ADR-075 D1): cycle-guard boundary cases (self, direct parent, deep
  ancestor, unrelated sibling) plus the recursive descendant-expansion query, which is the one piece of
  this slice with no F43 precedent to reuse — write it as its own fixture (a 4-level tag tree) rather than
  bolting it onto an existing one.
- **S4 — video tag attach/detach + media-page UI** (P0-7/P0-8, handoff §1): backend endpoint tests plus
  the Vitest/Playwright rows in §5 above; the near-miss/collision-handling assertions can be lifted nearly
  verbatim from `/tags`' existing `actionNearMiss` test fixture rather than re-authored.
- **S5 — enrichment materialization** (P0-6, ADR-075 D4): idempotency (re-enrich N times, assert row
  count) and alias-canonicalization are the two assertions that matter; the deny-list-skip case is a
  regression guard proving S5 didn't grow a fourth, un-tested enforcement path outside S2's table.
- **S6 — genre writeback** (P0-9/P0-10): ancestor-chain flattening plus the dual-filter regression case
  (§4 row above) — write the "denied only in TMDB-raw" case explicitly, since it's the exact gap the owner
  caught during spec review and the easiest one for an implementer to reintroduce.
- **S7 — merge reparenting** (P1, ADR-075 D1 merge extension): extends F43/ADR-061's existing person/
  studio/tag merge test suite with the children-reparent-onto-survivor assertion, rather than a parallel
  merge test path — mirrors how F48.8 (merge→writeback) extended F23.9's person-merge suite instead of
  duplicating it.
- **S8 — P1 management UI** (deny-list tab, hierarchy pill-menu action, handoff §2-3): the §5 rows above;
  cross-reference rather than duplicate the [QA
  checklist](design/tag-governance-and-video-enrichment-qa-checklist.md)'s manual/agent layer — that
  checklist owns 3-skin visual verification, this suite owns interaction/state-transition correctness.
- **Security** (`/security-review`, spec Timeline step 4): the new mutations (`videos/{id}/tags`,
  `tags/{id}/parent`, `owner/tags/denylist`) are all `requireOwner`-gated — no new ungated surface; no new
  externally-influenced input beyond what F43 already validates (tag names go through the same sanitize
  perimeter materialization and manual-attach both already share).

**Tag writeback exclusion (ADR-077, HOLODEX-239)** — lets an owner exclude a tag's name from a video
file's Genre writeback while it stays fully searchable/browsable in Holodex, plus a manual sync to push
the current decision out to already-written files. Unlike the F50 entry above, **this feature is already
fully built and tested** (backend: commit `cb88390`; `ListTags` writeback_enabled gap fix: commit
`3465782`; frontend: commit `ef435fd`) — this pass documents/cross-references the coverage that shipped
alongside the code rather than writing new tests ahead of implementation. §4/§9 rows above and the E2E
flow in §6 describe real, currently-passing suites.
- **D1 — flat filter** (migration 0033, `TagNamesForVideo`): `TestTagNamesForVideo_WritebackFlagFlat`
  (`internal/repo/tag_hierarchy_test.go`) is the ADR's own action-item-7 scenario verbatim — a disabled
  mid-chain tag drops only itself from the Genre-bound name set, never a further ancestor or a descendant
  reached through it.
- **D2 — manual sync** (`VideoIDsForTag(s)`, `syncTagWriteback`): `TestSyncTagWriteback_RecomputesFullUnion`
  and `TestSyncTagWritebackBulk_DedupsSharedVideo` (`internal/api/tag_writeback_sync_test.go`) cover the
  per-video full-union recompute and the bulk video-dedup; `TestSetTagWriteback` /
  `TestSetTagsWritebackBulk_AppliesRegardlessOfPriorState` prove the flag-flip endpoints never enqueue
  (nil write-queue would panic on any accidental `Enqueue`), keeping "toggle" and "sync" as two genuinely
  independent actions per the spec.
- **D3 — batch status** (`GetWritebackBatchStatus`): `TestWritebackBatchStatusEndpoint`
  (`internal/api/tag_writeback_sync_test.go`) plus `internal/repo/writequeue_test.go`'s aggregation test
  cover the `pending`/`running`/`done`/`failed` rollup end to end, including the unknown-batch-id →
  200-zero-counts case (a batch is a derived aggregate over `writequeue`/`job_runs`, not a stored row, so
  "not found" isn't a meaningful response here).
- **`ListTags` regression** (commit `3465782`, found during S4 frontend work): `Repo.ListTags` didn't
  select `writeback_enabled` (it isn't part of `namedCountQuery`, shared with `ListStudios`), so the Go
  zero-value serialized `false` on every `/tags` list row regardless of true state. Fixed with the same
  batch-attach pattern `tagParents` already uses; `TestListTagsWritebackEnabled` guards the regression by
  asserting the list and detail reads agree on a disabled tag's flag.
- **Frontend** (S4, commit `ef435fd`): `writebackJob.test.ts`'s `waitForWritebackBatch` suite (6 cases) is
  real automated coverage of the shared polling logic; the component layer (Details card,
  `WritebackBatchDialog`, bulk bar) is manual-QA-verified only (§5 row above), matching the standing §0
  gap rather than a feature-specific shortfall.
- **Security** (`/security-review`, pending): the write-back path reuses the existing `writequeue`/
  `writeback` file-I/O machinery (F30/ADR-048) unchanged in shape — the new surface is 4 owner-gated
  mutation endpoints plus one owner-gated read (`GET /writeback/batches/{batchID}/status`); review still
  needs to confirm the batch-status read leaks nothing across batches (a guessed/enumerated `batchID`
  should reveal only aggregate counts, never per-video paths or filenames) before this gate closes.

**Tag categories (HOLODEX-240, ADR-078)** — a deliberately reduced entity for hand-curated tag grouping
(create/rename/delete only, no provenance, no alias/merge machinery — Category never joins the F43/ADR-061
identity spine, ADR-078 D1/D4) plus a many-to-many `category_tags` junction mirroring `video_tags`. The one
genuinely new pattern is cross-table name uniqueness (a category can't share a name with a tag or vice
versa) — enforced at two layers (app pre-check + DB triggers, ADR-078 D3), the first cross-table uniqueness
requirement this codebase has needed. **Unlike F50 above, this entry documents work already built**: spec
(S1) → ADR-078 (S3) → backend (S4) → frontend (S5) all shipped per `docs/plans/HOLODEX-240.md` before this
testing-strategy update landed — S4's implementation already carried its own backend test suite
(`internal/repo/categories_test.go`, `internal/api/categories_test.go`), covering CRUD, both collision
directions, cascade-delete, and the facet query. This update's own contribution: two S5 gaps the plan
explicitly flagged as untested (`ListCategories`' `tag_count`/`tag_ids` fields, `ResolveOrCreateTag`/`POST
/tags`) now have dedicated repo + API test coverage (§4 rows above), and in the process surfaced a real,
previously-undiscovered edge case — a zero-video tag created via `POST /tags` is invisible to
`ListTags`/`GET /tags` (§4 row, §11) — plus a pre-existing (not newly-introduced) focus-restore gap in the
`EntityPicker`/`CategoryPicker` dialog shell, found while manually QA'ing this session's `PickerShell`
extraction (§5 row, §11).
- **S1–S3 — spec/ADR/backend-adjacent decisions**: no test surface of their own; validated via S4's tests.
- **S4 — backend** (`internal/repo/categories.go`, `internal/api/categories.go`, migration `0035`): CRUD +
  cross-table collision + cascade-delete + facet query, all covered at S4-build-time (§4 rows above);
  `resolveOrCreateByName`'s tag path gaining the symmetric category-collision pre-flight check is covered
  via `TestCategoryCrossTableCollision`'s `AttachTagToVideo` case, including the scanner's silent-skip path.
- **S5 — frontend** (`tags/+page.svelte` unified filter + category pills, `entity/CategoryPicker.svelte`,
  `routes/categories/[id]/+page.svelte`, browse Categories facet): zero Vitest component-test coverage,
  consistent with **every** other Svelte component in this codebase (§0's own standing gap, not new to this
  feature) — verification is driven-browser QA. This session's QA covered `PickerShell`/`EntityPicker`/
  `CategoryPicker` `mode="add"` across all 3 skins (§5 rows above); the type filter, category pill
  Manage-mode asymmetry, `/categories/{id}`, the browse facet, and `mode="remove"` are **not yet QA'd** —
  `docs/plans/HOLODEX-240.md`'s own "Up next" #1, tracked in §11, not silently skipped.
- **Security** (`/security-review`, HOLODEX-240.md gate checklist): **not started** — the new owner-gated
  mutations (`POST/DELETE /categories*`, `POST /tags`) need the same scrutiny as F50's tag mutation surface;
  ADR-078 Action Item 8 names the specific check (category names inherit the existing `model.MaxNameLen`
  cap the tag path already enforces — confirmed by this session's `ResolveOrCreateTag` tests).

**Tag & category create affordance (HOLODEX-243, epic HOLODEX-240)** — closes the gap the Tag Categories
epic left open: nothing on `/tags` starts a *brand-new* tag or category (both were previously creatable
only as a side effect — tagging a video, or `CategoryPicker`'s inline "+ Create" fallback during
category-assign). Spec (`docs/specs/tag-category-create-affordance.md`) and design handoff
(`docs/design/tag-category-create-affordance-handoff.md`) landed 2026-07-31; implementation landed
2026-08-01. **Not UI-only after all** — the spec's own Non-Goal assumed both backend endpoints needed no
change, but implementation surfaced a real bug the design work didn't anticipate: `ListTags` inner-joined
`video_tags`, so a bare-created tag (zero videos, by construction — this is the *first* caller that ever
creates one) never appeared in `GET /tags`, silently breaking the feature's own P0 goal #1. Fixed with a
narrowly-scoped change (`namedCountQuery`'s new `includeZero` param, §4 row above, and the matching
Critical invariant above) rather than expanding the spec — see the spec's own "Implementation note"
addendum. The frontend layer (§5 row above) is now built and manually driven-browser QA'd across all 3
skins this session (create/collision/near-miss/empty-state/owner-gating/focus-restore all verified live);
**no automated Vitest/Playwright coverage exists yet** for it, tracked in §11 alongside the equivalent gap
every other recent frontend feature in this file carries at this stage.

**Video credits → People (F32, HOLODEX-102/HOLODEX-22)** — a video's TMDB enrich response carries structured
`people[]` cast/crew credits (name, role, external_id, order, headshot) instead of flat `actors`/`director`
text; core enrich resolve-or-creates each Person by namespaced external_id (ADR-055's identity spine,
mirroring F38's studio dedup) and downloads a real headshot through the existing SSRF-guarded asset pipeline
**before** `RelinkVideoPeople` (F40/ADR-072, sole writer of `video_people`) derives links from the
already-resolved `actors`/`director` text. F32 itself never writes `video_people` — its job is Person
population plus a `_person_external_ids` sidecar (mirrors `_studio_external_ids`), consumed via an
`extIDByName` map. Fully CI-testable, no network (in-process `Fake` TMDB).
- **Resolve-or-create + dedup + merge-repoint (`internal/repo/aliases_test.go`)**: `TestReconcileVideoPeople_ExternalIDDedup`
  — two credits sharing an external id converge to one Person; `TestReconcileVideoPeople_ExternalIDCascade`
  — a name-only Person later gains an id and back-fills, converging a further spelling (the studio
  back-fill pattern, §F38 above); `TestMergePersons_RepointsExternalID` — `person_external_ids` survives
  `MergePersons` (F23).
- **Provider (`providers/tmdb/tmdb_test.go`)**: `TestBuildPeopleCreditsCapsAt20` / `TestBuildPeopleCreditsCapsCrew`
  — `people[]` caps at the top 20 billed cast plus up to 10 director/crew, each requiring a positive
  provider id (`id`≤0 dropped); `TestDescribe` — `/describe` advertises `credits: true`.
- **Core enrich consumption (`internal/enrich/enrich_test.go`)**: `TestEnrichVideoConsumesPeopleCredits` —
  `resolvePeopleCredits` runs resolve-or-create + headshot download per credit; `TestEnrichVideoCreditHeadshotIgnoresProviderKind`
  — the headshot download **forces `Kind: "photo"`** regardless of what the provider sends (closes a
  role-diversion bug); `TestSanitizePeopleRejectsWhitespaceInExternalID` — provider `name`/`role`/`external_id`
  are treated as **untrusted** input; whitespace inside `external_id` is rejected because the sidecar's
  `"<external_id> <name>"` format is parsed by splitting on the first space, so an unsanitized value could
  let a malicious provider hijack a video credit onto an unrelated existing Person — found and fixed
  (`SanitizeValue` + `strings.Cut` + explicit space-rejection) during this feature's own `/security-review`.
- **Side-map parse (`internal/api/person_links_internal_test.go`)**: `TestPersonExternalIDsFromRows` —
  white-box parse of `_person_external_ids` rows into `extIDByName`, mirroring `studioExternalIDsFromRows`
  (§Studio external-id de-dup above).
- **Frontend**: no code changes — F30's actor/director chips (`CurationFieldRow.svelte`/`CurationChip.svelte`)
  and the People poster grid (`media/[id]/+page.svelte`, `PersonImageFrame`/`PersonPoster`/`PersonAvatar`)
  already name-match against `video.people` and render headshots with a themed placeholder fallback when
  absent. **Verified live** (real TMDB "Dune (2021)" enrich, not a fixture): all 10 actors plus a
  brand-new director Person linked in `video.people`; all 11 People got a real downloaded JPEG (headshot
  and poster, confirmed via direct HTTP content-type checks, not just the UI); both the People-grid poster
  links and the Actors/Director text chips resolve to `/people/{id}` with distinct, readable link-vs-label
  contrast across Cinémathèque/Broadcast/Brutalist (computed-style verification, per this repo's
  screenshot-times-out convention).

---

## 10. Example Test Cases (concrete)

**MKV precedence (ADR-010) — adversarial**
```
Given multilevel.mkv with TITLE="Episode 1" at level 50,
      TITLE="The Collection" at level 70,
      and TITLE="Director Commentary" on an audio track (level 30)
When the file is indexed
Then video.title == "Episode 1"
 And "The Collection" and "Director Commentary" are NOT the title
 And "Director Commentary" does not appear in people or tags
```

**Resolution tolerance boundary (ADR-012)**
```
Given files of width 3455 and 3456
When classified
Then 3455 → "FHD" and 3456 → "4K+"
```

**Cache invalidation (ADR-008) — the cardinal sin**
```
Given a media list query result is cached
When a file in that result is re-indexed with a new title
Then the next identical query returns the new title (not the cached one)
```

**Incremental scan idempotency (ADR-018)**
```
Given a library scanned once
When scanned again with no filesystem changes
Then zero extraction subprocess calls occur
 And record count and ids are identical (no duplicates)
```

**Range request (ADR-015)**
```
Given an indexed video
When GET /api/v1/media/:id/stream with header "Range: bytes=100-199"
Then status 206, Content-Range "bytes 100-199/<size>", body length 100
```

**REST/MCP parity (ADR-005)**
```
Given the same filter (tags=[X], resolution=4K)
When applied via GET /api/v1/media and via MCP search_videos
Then both return the same set of video ids
```

**Mapping precedence (ADR-013)**
```
Given mapping studio.sources = [Publisher, Studio]
  And a file with Publisher="A" and Studio="B"
When the Studio field resolves
Then value == "A" (first source in precedence order)
```

**Unified resolution — provider/file interleave (ADR-033, F22.3)**
```
Given field birthdate.sources = [tmdb, file:Birthdate]
  And a person with a file-sourced Birthdate="1970-01-01"
  And a TMDB-enriched birthdate="1941-01-05" in the shadow store
When the birthdate field resolves
Then value == "1941-01-05" (provider first in precedence)
  And with sources = [file:Birthdate, tmdb] it resolves "1970-01-01"
```

**Enrichment is non-destructive on re-scan (ADR-033, F22.3c) — cardinal invariant**
```
Given a video whose file title is "AMV Original"
  And a provider enriched the canonical title to "Official Title" (file-first config)
When the file is re-scanned
Then video.title remains "AMV Original"
  And the shadow enrichment row is untouched
```

**Matching — ID-first, search fallback (ADR-033, F22.5b)**
```
Given a person with no embedded external id
When the owner searches "Miyazaki" via the picker
Then /resolve returns ranked candidates and NO field is applied yet
  And only after the owner confirms a candidate does /enrich run
When instead an embedded tmdb id is present
Then resolve auto-selects it without showing the picker
```

**Enrichment SSRF allowlist + no leaked keys (ADR-033, F22.9)**
```
Given a provider configured with base_url http://holodex-fake:9100
When /resolve returns a candidate whose asset url points to http://169.254.169.254/
Then core does NOT fetch that host (only allowlisted base_url + same-origin assets)
  And no response, log line, or /admin/activity field contains the provider's API key
```

**Untrusted provider response (ADR-033, F22.9b)**
```
Given the fake provider returns a 100 KB "bio" and a non-image "photo" asset
When the person is enriched
Then the stored/displayed bio is length-capped
  And the photo asset is rejected on content-type, field display still succeeds
  And a malformed JSON response fails just that fetch (server stays up)
```

**Promotion tier-0 outranks YAML + renders once (F44/ADR-062, D3/FR3) — cardinal**
```
Given a video key "director_notes" with BOTH a metadata-mappings.yaml mapping
      (label "Notes", render text) AND a field_promotions row
      (label "Director's Notes", render long_text)
When the media detail resolves
Then the field's label == "Director's Notes" and render == "long_text" (promotion wins)
  And the field is curatable (carries Decision/Candidates), AutoRegistered == false
  And it appears exactly once (the promotion mapping.Field replaced the YAML one;
      AutoRegisterFields excluded the now-mapped key)
```

**Promotion is presentation-global, curation is per-entity (F44/ADR-062, D1) — cardinal**
```
Given a person field_promotions row for "measurements" (label "Measurements")
  And person A with a metadata_curation suppress on "measurements"
When persons A and B (both carry the shadow key) resolve
Then both show label "Measurements" (shared, from the global promotion row)
  And A's value is suppressed while B's value is intact (per-entity curation)
When the promotion row is cleared then re-created
Then both revert to the auto-registered title-cased label, then relabel again
  And A's suppress row (keyed by field_key) re-applies on re-promotion — never lost
```

**Promotion cannot shadow the schema contract (F44/ADR-062) — guard**
```
Given the code registry knows canonical key "bio"
When PUT /admin/field-promotions/person/bio is called by the owner
Then status 422 and no field_promotions row is created
  And the same for a "_"-prefixed key (e.g. _studio_external_ids) → 422
```

**Derived Age — compute-on-read + mutual exclusion (F45/ADR-063, D1/D4) — cardinal**
```
Given a person with birthdate=1990-03-14 and no deathdate
When personResolved runs with a fixed now=2026-07-08
Then an "age" ResolvedField follows birthdate in resolved[] with value "36"
  And it carries computed:true, winning_source "computed:age", derived_from ["Birthdate"],
      and nil decision/candidates/in_sync
When now is advanced to 2027-03-15 (past the next birthday) — no DB write, no migration
Then the same read yields value "37"        (time-varying, never stored)
Given instead the person also has deathdate=2020-01-01
Then resolved[] contains exactly ONE computed row — "age_at_death", value "29" —
     and NO running "age" row
```

**Derived field — missing/unparseable input is absent for everyone (F45/spec D3)**
```
Given a person with NO birthdate
When personResolved runs (as owner AND as visitor)
Then neither an "age" nor an "age_at_death" row appears — no placeholder, no "—", no nudge
  And the two payloads are byte-identical (no owner-only branch)
Given instead birthdate="unknown" (non-ISO)
Then deriveAge returns computable=false and no "age" row renders (no error, no partial value)
```

**Computed source is non-adoptable + resolver stays pure (F45/ADR-063, D3/AC-8) — guard**
```
Given a rendered "age" row with winning_source "computed:age"
When PUT /media|people/{id}/fields/age/decision names "age" or source "computed:age"
Then status 400 and nothing is written to field_source_decisions
  And fieldsource.Valid("computed:age") == false; "computed" is absent from ForNamespace
When grep scans internal/resolver/ for time.Now
Then there are zero matches (Derive takes `now` as a parameter, injected at Handlers.now)
```

**Enrich endpoint owner-gated (ADR-033, F22.9a)**
```
Given ADMIN_TOKEN is set
When POST /api/v1/people/:id/enrich is requested WITHOUT the token
Then status 401 and no provider call is made
  And the SPA renders no Enrich control for that (non-owner) client
```

**Person alias — search match + dedup (ADR-036, F23.5)**
```
Given a person "David Bowie" with aliases "Ziggy" and "Bowie"
When GET /api/v1/search?q=zig is requested
Then "David Bowie" appears in the people results exactly once
When GET /api/v1/search?q=bowie is requested (matches both name and an alias)
Then "David Bowie" still appears exactly once (id-deduped)
And the diacritic-folded alias "Beyoncé" is matched by q=beyonce
```

**Person alias — owner-gated CRUD (ADR-036, F23.2/F23.3)**
```
Given ADMIN_TOKEN is set
When POST /api/v1/people/:id/aliases is requested WITHOUT the token
Then status 401 and no alias is created
When POST … WITH the token and body {"alias":"  Rob  "}
Then status 200, the alias stored trimmed as "Rob", returned in the list
And re-POSTing "rob" is idempotent (list unchanged, no error)
And POST with an empty/200+char alias → 400
And DELETE …/aliases/:unknownId → 404; DELETE of another person's alias id → 404
```

**Aliases survive a re-scan (ADR-036)**
```
Given a person with alias "Ziggy"
When a full re-scan runs (rebuilding people/video_people)
Then the alias "Ziggy" is still present and still search-matchable
```

**Search returns a matched person's media (ADR-036, F23.5)**
```
Given a person "Zeta Person" with a video titled "Untitled Clip" (title shares no terms with the name)
When GET /api/v1/search?q=zeta is requested
Then "Untitled Clip" is in the video results (matched via person, not title)
When the alias "Zed" is added and GET /api/v1/search?q=zed is requested
Then "Untitled Clip" is still in the video results
And a title-only query (q=untitled) still returns it, with no person attached, video ids de-duped
```

**Person merge + scan-time routing (ADR-036, F23.8/F23.9) — cardinal invariant**
```
Given separate people "Jennifer Lawrence" and "J Law", and a film credited under both
When the owner merges "J Law" into "Jennifer Lawrence"
Then "Jennifer Lawrence" owns the de-duped union of their videos (the dual-credited film counts once)
  And "J Law" is one of her aliases and is search-matchable
  And the "J Law" person no longer exists
When a file tagged "J Law" is (re-)scanned
Then it links to "Jennifer Lawrence" — no "J Law" person is recreated (the merge holds)
```

**Same-name collision is surfaced, not auto-merged (ADR-036, F23.10)**
```
Given a person "Chris Evans" (actor) and another person being edited
When the owner adds the alias "Chris Evans" to the other person
Then the API responds 409 with the actor as `conflict` (id, name, video_count)
  And no merge happens and no alias is created until the owner confirms
```

**Owner gate — open vs. gated (ADR-030, F21.7)**
```
Given ADMIN_TOKEN is set
When GET /api/v1/admin/activity is requested WITHOUT the token
Then status 401
 And the same request WITH the correct token → 200
When ADMIN_TOKEN is unset (single-user pass-through)
Then the request → 200
```

**Fail-loud default-open (F21.7 condition 1)**
```
Given ADMIN_TOKEN is empty
When the server binds a non-loopback HOST
Then a warn/error is logged at startup
 And GET /admin/activity → system.controls_unauthenticated == true
When instead bound to loopback, or ADMIN_TOKEN is set
Then no such warning is logged
 And system.controls_unauthenticated == false
```

**Constant-time token comparison + cookie attributes (F21.7 condition 2)**
```
Given the gate compares a presented token to ADMIN_TOKEN
When the comparison runs
Then it uses crypto/subtle.ConstantTimeCompare (never ==)
 And IF owner identity is carried by a cookie
Then that cookie is HttpOnly + Secure + SameSite=Lax|Strict
 And the raw token is never written to localStorage
```

**CSRF on state-changing controls (F21.7 condition 3)**
```
Given the owner is authenticated
When a cross-site form issues POST /api/v1/admin/rescan
     without the required request header / CSRF token
Then the request is rejected (no scan is triggered)
 And the same applies to POST /admin/reload-config and the regenerate-thumbnail route
```

**Activity read-model — no secrets (ADR-028, F21.1/F21.3)**
```
Given a library with an extraction failure whose error text contains an absolute path
When GET /api/v1/admin/activity, GET /api/v1/admin/activity/history, and GET /api/v1/admin/activity/digest are read
Then no response field contains a filesystem path, env value, or token
     (including job_runs.error_message, in both the history rows and the digest's failures list)
 And system.media_path_present is a boolean, not the path
```

**Related-media selection + self-exclusion (ADR-031, QW2)**
```
Given a library of N=10 active videos
  And item V with people [A (global count 5), B (global count 2)]
  And tags [T_universal (global count 9), T_theme (global count 4)]
  And other active items share A, B, and both tags in various combinations
When GET /api/v1/media/{V}/related
Then person.id == A   (highest global count; tie-break lowest id)
 And tag.id == T_theme — the DISTINCTIVE tag wins over the near-universal one:
     score(T_universal) = 9·(1−9/10) = 0.9  <  score(T_theme) = 4·(1−4/10) = 2.4
 And every id in person.items shares A and != V
 And every id in tag.items shares T_theme and != V
 And len(person.items) <= 5 and len(tag.items) <= 5
 And all returned items are active, each with its people/tags attached
   (selection is deterministic; item order is not — assert the set, never the sequence)
```

**Related-media empty + null blocks (ADR-031, QW2)**
```
Given item V whose only person A appears on no other active item
  And V has no tags
When GET /api/v1/media/{V}/related
Then person.id == A and person.items == []   (block present, no siblings)
 And tag == null                              (item has no tags)
When the same is requested for a non-existent or inactive id
Then status 404
```

**Fluid Back — scroll + loaded pages restored (ADR-032, QW4)**
```
Given the browse grid scrolled down past "Load more" ×2 (150 items loaded)
  And the window scrolled to Y
When an item is opened and the browser Back button is pressed
Then the grid renders all 150 items from cache (no GET /api/v1/media fires)
 And window.scrollY == Y (within a few px), with no jump-to-top or Loading… flash
When instead a filter is changed (signature differs)
Then the cache is discarded, the grid refetches from offset 0, scroll resets to top
When instead the page is hard-reloaded
Then the grid rebuilds from the URL filters at page 0 (no stale restore)
```

**Search history — dedupe, cap, defensive parse (QW1)**
```
Given an empty search history
When queries are submitted: "amv", "AMV editor:foo", "amv"
Then history == ["amv", "AMV editor:foo"]   (case-insensitive dedupe; "amv" moved to top)
When 10 further distinct queries are submitted
Then len(history) == 10 and the oldest entry was evicted
Given localStorage holds malformed JSON under the history key
When the store reads history
Then it returns [] and search still works (never throws into the UI)
```

**Person link resolved-derivation — cutover + round-trip (F39/ADR-056) — adversarial**
```
Given a scanned library where person "Denis Villeneuve" exists ONLY via the file Director tag
      and person "Roger Deakins" exists ONLY via the file Cast tag
When migration 00NN runs and the one-time backfill re-derives video_people via RelinkVideoEntity
Then both people still have their links (active link count >= pre-migration)
 And their roles are director / actor respectively (derived from the source field)
 And the backfill job row records pre and post counts and did NOT fail
When instead `director` is (mistakenly) unmarked from the person-typed set
Then the loss-guard trips (post < pre) and the backfill fails loudly — the dropped source is caught

Given video V whose resolved actors = [canonical "Chloé Zhao", "Frances McDormand"]
When the owner writes back actors -> Artist
Then Artist == "Chloé Zhao, Frances McDormand" (canonical names, comma-delimited)
When the file is re-scanned
Then splitMulti yields exactly 2 people and RelinkVideoEntity re-links the SAME two entities
 And there is no "Chloé Zhao, Frances McDormand" single person, no duplicate Chloé
When instead the file had originally spelled her as an alias "Chloe Zhao"
Then writeback still emits the canonical "Chloé Zhao" and the re-scan resolves to the same entity

Given a curated actor "Carol Kane" added to V's actors field (NOT in the file)
When the curation add commits
Then Carol appears in video_people (role=actor) with NO rescan, and on her person page
When the owner clears that curation and Carol has no other links
Then Carol is stamped orphaned_at (NOT deleted); a re-add before the sweep clears the stamp
When the 30-day sweep runs and Carol has a curated headshot
Then Carol is KEPT (authored-identity guard); a plain orphan past 30 days is deleted
```

**Tag writeback exclusion — flat filter + recompute + aggregation (ADR-077) — adversarial**
```
Given tag tree Animal > Mammal > Dog > GermanShepherd, video V tagged only GermanShepherd
When Dog's writeback_enabled is set to false
Then TagNamesForVideo(V) == [Animal, Mammal, GermanShepherd]  (Dog excluded; neither further
     ancestor nor the descendant leaf is suppressed)
 And V still shows the "Dog" tag/chip and V is still findable by searching/filtering on "Dog"
     (writeback_enabled only ever affects the Genre field, nothing else)

Given video V's file was last written with Genre="Animal; Mammal; Dog; GermanShepherd"
When Dog's writeback_enabled is set to false and the owner clicks "Sync writeback now" on Dog
Then the enqueued write's target Genre value is "Animal; Mammal; GermanShepherd" — the CURRENT
     full union of V's still-enabled tags, not the old value with "Dog" merely omitted from an append

Given tags Comedy and Action, video "Shared" carrying both, videos "ComedyOnly"/"ActionOnly" each
      carrying one
When the owner bulk-syncs {Comedy, Action}
Then exactly 3 jobs are enqueued sharing one batch_id (Shared counted once, not twice)
 And GET /writeback/batches/{batchID}/status initially reports pending=3
When all 3 jobs settle (2 done, 1 failed)
Then the status reports pending=0 running=0 done=2 failed=1
 And GET .../status for a batch_id that was never issued returns 200 {0,0,0,0}, not 404
```

**Studio image roles — migration carry-forward, entity-generic assets, provenance lock (F51/ADR-079) — adversarial**
```
Given a studio with an existing studio_logos row (provider TMDB, width/height/byte_size set)
When migration 0036 runs
Then studio_images has exactly one row for that studio: role='logo', source='enrichment',
     same provider/width/height/byte_size, and studio_logos no longer exists
 And any field_source_decisions row for (entity_type='studio', field_key='logo') is gone
 And GET /api/v1/studios/{id}/images/logo serves the same bytes GET /studios/{id}/logo used to
     (post-migration file move landed, or the slot re-fetches on next enrich if it didn't)

Given a studio with no prior logo
When a TMDB enrich apply runs
Then the company response's logo arrives as an Asset (kind="logo"), not a Fields["logo"] entry
 And GET /studios/{id}/fields no longer lists "logo" among resolved fields (field retired)
 And studio_images gains one role='logo' row, source='enrichment'

Given the owner uploads a custom logo for a studio (POST .../images/logo)
Then studio_images(role='logo') becomes source='upload', and GET .../images/logo serves it
When the same studio is re-enriched (or a scheduled TMDB apply runs again)
Then the logo slot is UNCHANGED (LockedCoreRoles reports 'logo' for this studio; downloadAssets
     skips it before any fetch — no network call, not just a discarded result)
When the owner then DELETEs .../images/logo
Then the slot is empty (404 on GET) and the NEXT enrich fills it from the provider again

Given a person enrich run with headshot+banner+poster assets (the existing F25 flow)
When downloadAssets(ctx, "person", personID, ...) runs after the entityType widening
Then behavior is byte-for-byte identical to pre-F51: same roles fill, same lock/suppress/dedup/
     poster-seed-from-headshot semantics — the full existing Person image test suite passes
     unchanged (the acceptance bar for the ImageSink generalization)

Given a studio enrich run supplies an asset kind "icon" or "poster" (no real provider does yet)
When downloadAssets(ctx, "studio", studioID, ...) processes it
Then assetRoleFor("studio", kind) maps it to the correct role and it stores like logo does
 (SuppressedAssetURLs/ExistingAssetURLs return empty for studio — nothing is ever skipped as
 already-suppressed/already-held, since studio has no gallery to suppress from or dedup against)

Given an unauthenticated request
When POST or DELETE .../studios/{id}/images/{role} is attempted
Then 401/403 (requireOwner), matching every other studio mutation endpoint
Given role="banner" (not one of icon|logo|poster)
When POST .../images/banner is attempted
Then 400, and nothing is written to studio_images or disk

Given an uploaded file that is actually an SVG/polyglot/decompression bomb
When POST .../images/{role} processes it
Then personimage.Normalize rejects it (same guard every other image upload passes) and the
     request fails without writing to disk — no new decode path was introduced by this feature
```

**Two-tier video poster resolution — dual-derivative extraction, fallback serving (F53, HOLODEX-253) — adversarial**
```
Given a video whose embedded cover art decodes to width w
When Tier 1 extraction (extractCoverArt) runs
Then for w <= min(ThumbnailWidth, PosterWidth): {id}.jpg and {id}-poster.jpg are byte-identical
 And for ThumbnailWidth < w <= PosterWidth: {id}-poster.jpg is the untouched source bytes,
     {id}.jpg is scaled down to ThumbnailWidth
 And for w > PosterWidth: both files are independently scaled from the same in-memory buffer
 And exactly ONE exiftool -b invocation occurs regardless of which band w falls in (no second
     extraction read to produce the second file)

Given a video with no embedded cover art (Tier 2 / generateFrame path)
When background frame-grab generation runs
Then the video is seeked and decoded exactly ONCE (assert via a call-count/spy on the
     seek/decode seam, not just that both files exist) — {id}-poster.jpg is written from that
     single captured frame at PosterWidth, and {id}.jpg is derived from the SAME decoded frame
     at ThumbnailWidth, never a second ffmpeg seek against the source video

Given a video that has never been extracted since this feature shipped (pre-existing library
     item, RD6 lazy backfill)
When GET /api/v1/media/{id}/poster is requested
Then it serves the existing {id}.jpg thumbnail bytes (200, not 404) — Video.PosterURL always
     resolves to a valid image from the moment this ships, even before that video's next
     natural extraction trigger fires
When the video is later re-scanned, re-enriched, has its poster re-uploaded, or the owner
     clicks Regenerate
Then {id}-poster.jpg now exists and GET .../poster switches to serving it — no explicit
     migration or bulk backfill job runs at any point

Given the list view (VideoCard / GET /media list payload)
When this feature ships
Then VideoCard.svelte still binds to thumbnail_url unchanged, the list JSON payload gains no
     new required field per item beyond poster_url appearing (additive, non-breaking), and list
     page load time/bandwidth is unchanged from pre-F53 (the negative test this feature's Goal
     #2 depends on)

Given the media/{id} detail page
When a video's PosterURL points to a poster-tier file wider than its old thumbnail-tier file
Then the rendered <video poster> element visibly reads as sharp rather than upscaled-blurry —
     manual QA, not automatable, but the underlying byte-size/dimension difference between
     .../thumbnail and .../poster for the same id IS automatable and should be asserted
```

**Configurable provider search patterns — precedence, token grammar, unconditional sanitizer (F54, ADR-080, HOLODEX-254) — adversarial**
```
Given a provider with an operator `search_pattern` set AND a `/describe`-advertised
     `preferred_search_pattern` set AND a global `default_search_pattern` set, all three different
When BuildQuery renders the query for a video with every field resolved
Then the OPERATOR pattern wins — the provider's advertised pattern and the global default are
     never consulted (D2's precedence order asserted with all three present simultaneously, not
     each tested in isolation, which would miss an inversion bug)

Given a pattern `{studio} {title?} {performers?} {year?}` (studio REQUIRED, no `?`) on a video
     with no resolved studio
When BuildQuery renders this tier
Then the ENTIRE tier falls through to the next-lower precedence tier — it does NOT render with a
     gap where {studio} would have been (e.g. never " My Title Some Actor 2023" with a leading
     space standing in for the missing required field)

Given a pattern `{studio?} {title?} {performers?} {year?}` (all optional) on the same video
When BuildQuery renders this tier
Then {studio} is silently omitted and the remaining tokens render normally — proving optional-
     token omission and required-token fallthrough are genuinely different code paths, not the
     same behavior described two ways

Given a raw title "Agent 007" and a raw title "Suite 1080p Deluxe"
When sanitizeTitle runs (unconditional, no config gate)
Then "Agent 007" is returned UNCHANGED (007 is not word-bounded to a resolution token) and
     "Suite 1080p Deluxe" has ONLY "1080p" stripped ("Suite  Deluxe" collapsed to "Suite Deluxe")
     — the resolution regex must be word-bounded, or every three-digit number in a real title
     becomes a false-positive strip

Given a raw title "[720p]" (bracket + resolution noise only, nothing else)
When sanitizeTitle strips brackets and the resolution token
Then the intermediate result is empty/whitespace-only, so the function returns the ORIGINAL
     unsanitized "[720p]" — never an empty string. A test asserting blank output here is
     asserting the exact bug this rule exists to prevent (spec AC-8a)

Given an operator-configured search_pattern containing an unknown token name, e.g.
     "{studio?} {director?}" where {director} is not a recognized token
When the config is loaded (config-load time, not render time)
Then a warning is logged AND the provider is NOT disabled — Enrich still works for it, and at
     render time the malformed tier is skipped (falls to the next-lower tier), same as any other
     required-token-missing fallthrough

Given a video with zero resolved studio/performers/year and no search_pattern configured
     anywhere for its provider (the universal floor case — most newly scanned, un-enriched files)
When BuildQuery renders
Then the result is the SANITIZED raw title, not the literal raw title — this is the one
     unconditional behavior change (D4) that fires even when an operator has configured nothing

Given the wire request to a provider's POST /resolve endpoint
When a pattern renders a query (or the sanitizer changes the floor-tier value) vs. pre-F54
     behavior (raw title, unsanitized)
Then the REQUEST BODY SHAPE is byte-identical to pre-F54 — only hint.query's string CONTENT
     differs, never a new field, a renamed field, or a structural change (D1's "wire contract
     unchanged" claim, verified as a golden test, not asserted by reading the ADR)
```

**Structured resolve hints — manifest gate, residue rule, derived query_source, searched[] (ADR-095, HOLODEX-367) — adversarial**
```
Given a provider whose /describe manifest has NO resolve_hints key (every provider shipped before
     ADR-095, including providers/tmdb/ today)
When Holodex builds the POST /resolve request for a video with every field resolved
Then the request body is BYTE-IDENTICAL to the ADR-080 golden — no fields, no filename, no
     query_source. §2.3 promises nothing about unknown request keys; sending them to a provider
     that didn't ask is the wire-contract break the opt-in exists to prevent

Given a provider advertising resolve_hints ["filename"] and fields ["title","studio"], and a video
     whose resolved actors are non-empty
When the request is built
Then hint.filename is present, hint.fields is ABSENT (not asked for), and if the provider had
     instead listed ["fields"], hint.fields carries title and studio only — actors was never
     advertised, so it is never sent. The intersection is asserted with a field the video HAS and
     the provider LACKS, which is the only case that distinguishes "∩ advertised" from "all resolved"

Given a provider advertising resolve_hints ["fields"] and EVERY §4.2a key in fields (title,
     overview, tagline, homepage, external_provider_id, poster_url, actors, …), and a video with
     a resolved overview (the file's Comment tag) and a poster_url from another provider
When the request is built
Then hint.fields carries title/studio/actors/director/release_date at most — overview, homepage,
     external_provider_id and poster_url are NEVER present. "∩ advertised" is not the bound; the
     five-field search vocabulary is. A test that sees overview here has found the owner's own
     free text leaving the box (security review, 2026-09-11)

Given the same provider and the operator's per-source deny for filename set in
     metadata-sources.yaml
When the request is built
Then hint.filename is ABSENT — not "", not null — and hint.fields is unaffected. And with the deny
     UNSET the key is PRESENT: the default-allow case is its own assertion, because an inverted
     default passes every "present when set" test

Given a video at /media/a/b/[Acme Pictures] Ada Lovelace (2023-08-01) 1080p.mp4
When hint.filename is built
Then it is exactly "[Acme Pictures] Ada Lovelace (2023-08-01) 1080p.mp4" — brackets, parens,
     extension intact, no directory component, and NOT the sanitized "Acme Pictures Ada Lovelace
     2023-08-01" the ADR-080 D4 sanitizer would produce. The stripped grammar is what a filename
     matcher consumes; a "cleaned" value here fails the probe that motivated the ADR (3/3 → 0/3)

Given the owner's picker submits a query equal to the server's own BuildQuery render
When enrichVideoResolve derives query_source
Then it is "pattern"; and the same query with ONE character changed is "user"; and the
     sanitized-title floor (no pattern configured) is "pattern"; and a query_source the client
     puts in the request body is IGNORED — a test that sets it client-side and sees it reach the
     provider has found a spoofing hole, not a feature

Given a resolved studio "Acme Pictures", actors ["Ada Lovelace"], release_date "2023-08-01", and
     pattern "{studio} {title} {performers} {year}" (title REQUIRED)
When the sanitized title is "Acme Pictures Ada Lovelace 2023-08-01" (a stem-derived title)
Then {title} renders EMPTY by the residue rule and the pattern STILL renders
     "Acme Pictures Ada Lovelace 2023" — the tier does NOT fall through to the floor. A test that
     sees the floor's "Acme Pictures Ada Lovelace 2023-08-01" here has found the duplication the
     rule exists to remove

Given the same fields and the title "Acme Pictures Ada Lovelace The Engine"
When the pattern renders
Then the render is "Acme Pictures Acme Pictures Ada Lovelace The Engine Ada Lovelace 2023" —
     residue exists ("The Engine"), so the WHOLE title is kept, duplication included. A test
     expecting "Acme Pictures The Engine Ada Lovelace 2023" is asserting a lossy rewrite the ADR
     rejected; decomposition is hint.fields' job

Given the title "acme pictures ada lovelace" (lowercase) and the title "Acme Pictures Ada
     Lovelace Émilie" (a non-ASCII residue word)
When the residue rule runs
Then the first renders empty (case-insensitive tokenization — the probe showed the upstream folds
     case) and the second is kept whole (Unicode alphanumeric residue counts)

Given refresh-all fanned out across two enabled video providers with different search patterns
When enrichQueryHint / refreshOneProvider build the hints
Then each provider receives ITS OWN hint.query render and its own opted-in keys — asserted inside
     the fan-out, per provider. One shared hint across the fan-out is the ADR-080 AI5 scope trim
     this ADR closes; a test that inspects only the first provider's request cannot see the
     regression

Given a /resolve response with 12 searched entries, one of them 5000 chars, one containing "\n"
When Holodex decodes it
Then 10 entries survive, the long one is truncated at 4096, the newline entry is stripped of the
     control character (the candidates[].label treatment) — and a response with no searched key
     decodes to nil, not an empty slice, so the picker renders NOTHING rather than an empty slot

Given the batch path records searched[] into job_runs.detail for a video whose basename a
     provider echoed back in its first entry
When the detail string is written
Then it reads "... · searched: [Acme Pictures] Ada Lovelace (2023-08-01) 1080p.mp4 · ..." and
     contains NO "/" or "\" — a basename is not a path, and the F22.6b no-path invariant on
     detail holds. A directory component anywhere in that string is a failing test
```

**candidates[].detail — caps, audit segment, label collision (F61, HOLODEX-380) — adversarial**
```
Given a /resolve candidate whose detail has 12 entries, one 400 bytes long with a 2-byte rune
     straddling byte 256, one containing "\n" and "\x1b[31m", and a blank one
When Holodex decodes it
Then 8 entries survive, the long one is ≤ 256 bytes AND valid UTF-8 (the straddling rune is
     dropped whole), the escape sequence is stripped to "[31mred[0m", the blank is gone —
     and a sibling candidate with "detail": [] marshals to the client with NO detail key

Given refresh-all resolves a lone 0.91 candidate carrying detail, and the provider's /enrich
     then returns 503
When the activity entries are read back
Then the resolve entry reads "… (1 candidates) · searched: …" with NO "applied:" segment and
     the enrich job's own entry reads "(failed)" — an "applied:" segment here is the audit
     line lying about a binding that never happened

Given four candidates labelled "Harbor Lights", one "harbor  lights", one "Harbor Lights II",
     and one same-label candidate with no detail at all
When the picker seeds its open map
Then the four and the doubled-space one start open, "Harbor Lights II" starts closed, and the
     no-detail member is absent from the map — it has no toggle, so nothing about it is "open"

Given a collapsed candidate row that carries detail, in every skin at every width
When its height is measured
Then it is exactly 76px: label + disambiguation + one 24px actions line + py-2 (and, since F64,
     the 60px thumbnail slot beside them — both stacks land on 60). An inline-block button dropped
     straight into the <li> measures 77 — that regression is the reason the bound exists; the
     toggle losing its py-1 is now the text block's own 60px assertion, not this row's; the slot
     losing its `h-15` (HOLODEX-414) balloons the row and fails here
```

**Candidate slot shape follows the entity kind (HOLODEX-414) — unit + geometry**
```
Given the picker is opened for a person, film, video, or studio
When slotShape(entityType) is asked which box to draw
Then person and film → portrait (w-10 h-15), video → landscape (w-20 h-11.25 sm:w-27 sm:h-15),
     studio → logo (w-20 h-10 sm:w-30 sm:h-15); every class carries an (sm:)h-15, none carries
     aspect-*, and only the two wide shapes carry a below-sm step (vitest, candidateImage.test.ts)

Given a viewport below sm (363 px) and the studio picker open
When the slot and the label line are measured
Then the slot is 80 × 40, the match-strength span sits below the label, and a 17-character
     name is not clipped; at 1280 the slot is 120 × 60 and the label line is a row — live only,
     the harness's narrowest cell (768) is above sm (QA §3.10)

Given a mount of EnrichPicker that omits entityType
When `npm run check` runs
Then it is a type error — the prop is required, there is no silently-portrait default

Given the stressed picker on a video page (enrich-picker-open:flood)
When every row's slot width is measured
Then it is exactly 108 on all 25 rows (candidate-slot-is-108-wide-on-every-row); dropping w-27
     fails it, dropping h-15 fails collapsed-detail-row-costs-one-line instead

Given a TMDB movie hit resolved for a video vs. for a film
When the sidecar builds the candidate
Then video → backdrop_path @ w300 (poster @ w185 when there is no backdrop; key absent when
     neither), film → poster @ w185 — search, by-tmdb-id and by-imdb-id alike; dropping the
     entity guard in movieThumbURL fails all three film paths (TestTMDBResolveImageURL)
```

**candidates[].image_url — host gate, slot geometry, fallback (F64, HOLODEX-406) — adversarial**
```
Given a provider whose base_url is http://acme.example:9100 with asset_hosts [cdn.acme.example],
     and candidates carrying image_url on: the base host over http; cdn.acme.example over https;
     cdn.acme.example over http; img.other.example; acme.example.evil.example; ftp://…;
     javascript:alert(1); ""; a 4200-char https URL on the CDN host
When Holodex decodes the /resolve response
Then only the first two survive; every other candidate reaches the client WITHOUT an image_url
     key (not with ""), with its label, profile_url and detail untouched — and the 4200-char
     one is cleared outright, not cut at 4096 into a URL that 404s

Given the same response, with the sanitizeImageURL step deleted from sanitizeCandidates
When the service round-trip test runs
Then the foreign-host row fails — the gate is load-bearing, not decorative (mutation run 2026-09-17)

Given a pictured candidate whose image_url returns 404, beside one with no image_url at all
When the picker renders and the 404 fires
Then both rows show the label's monogram on the plate in a 40 × 60 slot, no broken-image glyph,
     and their labels start at the same x as every pictured row's

Given the picker's slot loses its `w-10`, against a stub whose portraits are 80 × 120
When the geometry harness measures the slot on every flood row
Then every row fails (the box takes the image's intrinsic width). Against a stub whose portraits
     were exactly 40 × 60 the same mutation PASSED — the fixture was the slot's size and hid
     the regression; that is why the stub's portraits are deliberately not the box's own size
```

**Poster View for the People list page — conditional border, density lockstep, keyboard-focus (F55, HOLODEX-255) — adversarial**
```
Given a person who has an existing headshot (`headshot_version > 0`) but has never had a
     poster image uploaded (`poster_version` absent/0)
When PersonPosterCard renders that person
Then the card SHOWS the placeholder border (`border-color: var(--rule)`) — reading
     headshot_version instead of poster_version here is the exact bug P0-6 exists to prevent;
     a test asserting borderless in this fixture is asserting the bug, not the feature

Given the inverse fixture: a poster uploaded, no headshot
When the same card renders
Then the card is BORDERLESS (poster_version > 0), independent of headshot_version — proving the
     two fields are read independently, not that one happens to work by coincidence of a shared
     test fixture that always sets both together

Given density.svelte.ts's real TIERS table changes in some future, unrelated change (e.g. a
     fifth breakpoint is added, or an existing cap is retuned)
When PersonPosterGrid computes its own column cap
Then the poster grid's cap changes in lockstep (derived as `viewportTierCap.value * 2`, per the
     handoff's Q2 resolution) — a hand-maintained second table that a developer forgot to update
     alongside TIERS would pass every test written against today's breakpoints and still be
     wrong; the test must assert the DERIVATION, not just today's four numeric outputs

Given a populated PersonPosterGrid (12+ people, so at least one full row at the widest tier)
When a keyboard user presses Tab repeatedly from before the grid
Then focus visits every PersonPosterCard's `<a>` in DOM order — none skipped, none duplicated —
     and each shows a computed `outline-color` resolving to that skin's `--accent` value; run
     this same pass in Cinémathèque, Broadcast, AND Brutalist, since RD4 is a brand-new
     affordance with zero prior portrait-frame coverage to inherit a regression guard from —
     a pass in only the default skin would not catch a per-skin outline-color token typo

Given the same Tab pass, but triggered by a mouse CLICK on a card instead of keyboard Tab
When the card receives regular `:focus` (not `:focus-visible`)
Then NO outline renders — the two focus states must be visibly distinguished; a test asserting
     "a ring appears on focus" without distinguishing click-focus from keyboard-focus would pass
     even if `:focus-visible` were mistakenly written as `:focus` everywhere

Given the People list page's density slider (rendered only in Poster view) and the Videos grid's
     own density slider (rendered on `/`)
When the owner drags either slider
Then BOTH grids' effective column counts change on next render — they read the same
     `mediaDensity.value`, per RD8. A test that seeds only `/people`'s slider and asserts only
     `/people`'s grid reacts would miss a regression where a future change accidentally forks
     People onto its own persisted value instead of sharing Videos'
```

**Films entity — asserted links, subtractive flag, suspended resolver source (F56, HOLODEX-279, ADR-085) — adversarial**
```
Given a film with three attached scenes and a full-film file, each carrying its own
     resolved cast/tags from file+provider+curation
When the film's baseline is computed and a full library rescan (RelinkVideoEntity's normal
     derived-link prune-on-empty cycle) subsequently runs
Then the film's cast/tags are the SET UNION of its scenes' resolved values (no double-count
     for a person credited on two scenes) — and every film_videos row for this film is BYTE-
     IDENTICAL before and after the rescan. A test that only checks the baseline union without
     also re-running a relink cycle across it would miss the actual P0-2 regression: a resolver
     change that starts treating film_videos as derivable and silently detaches real assertions

Given a video attached to a film with films_enabled=true, and that video's Album/Title fields
     have a standing decision pointing at the film's provider:film:<id> source
When the operator flips films_enabled to false and the video's fields are next resolved
Then the resolved Album/Title FALL BACK to the file chip via the resolver's pre-existing
     "decided source currently unmatched" path — NOT a new "source unavailable" badge, NOT an
     error, and the field_source_decisions row itself is left completely untouched (assert the
     row's contents are unchanged, not just that the UI recovered)
When the operator flips films_enabled back to true, with no further owner action
Then the film source resolves again and Album/Title return to the film-written values
     AUTOMATICALLY — a test asserting the owner must re-pick the source after re-enabling is
     asserting the wrong (data-loss) behavior; RD7's whole point is that suspension is lossless

Given films_enabled=true and a video flagged as representing an entire film (RD6)
When that video is fetched via browse, RelatedShelf, the landing page's recently-added rail,
     global search, AND EntityVideos.svelte (the shared component person/studio/tag pages use)
Then it is ABSENT from all five surfaces — but its own /media/{id} detail page remains reachable
     by direct URL, and the film's own page still shows it in the full-film region. A test that
     only checks ONE of the five hidden surfaces would miss a regression where a new video-list
     call site (e.g. a future "similar videos" widget) forgets to apply the same films-hide filter

Given the same full-film-flagged video, and a person credited only on that video (no other
     scene, no other file)
When that person's detail page renders
Then the person's Films row shows the film (RD6's compensating surface) — the person is NOT
     left with an empty cast/tag section and no explanation for why their only credit vanished
     from browse. Asserting only "the video is hidden" without also asserting "the films row
     appeared" tests the hiding half of RD6 while missing the half that keeps it from being a
     dead end (this project's standing no-empty-heading convention)

Given a film that already has a scene at scene_number=6
When a second video is attached to the same film also requesting scene_number=6
Then the attach is REJECTED with an error naming the CURRENT occupant by name/id — never a
     silent overwrite, never an auto-bump to 6b/7. This must hold identically through both
     attach entry points: the video→film single-select dialog AND the film→video bulk picker's
     sequential-numbering commit (a batch collision there is all-or-nothing, not partial)

Given a scene already numbered 6, and the owner opens its edit dialog and re-submits 6
     unchanged (HOLODEX-326)
When PATCH /films/{id}/videos/{videoId} is called with scene_number=6
Then the update SUCCEEDS (204) — a test that only checks "editing to a taken number is
     rejected" without also checking "editing to YOUR OWN number is not taken" would miss a
     regression that makes re-saving an unedited scene number spuriously 409 against itself.
     Editing scene 6 to the OTHER occupant's number (i.e. an actual different, already-held
     number) still 409s naming that occupant, identically to attach
```

**Film-studio cascade — best-effort failure boundary, autostart hand-off, owner gating (F57, HOLODEX-285, ADR-087) — adversarial**
```
Given a film with three attached videos, and a manual studio pick that would set video 2 into
     a composite-key collision with an unrelated existing video
When the owner commits the cascade (POST /films/{id}/studio/cascade)
Then videos 1 and 3 both land in "enqueued" and their writeback jobs are enqueued in the shared
     batch, while video 2 alone reports "collision" and contributes NO job — the cascade does
     NOT abort videos 1/3 because video 2 failed. A test written by analogy to ADR-077's
     syncTagWriteback (which DOES abort the whole batch on a read failure) would assert the
     wrong thing here: syncTagWriteback aborts because nothing is committed yet at read time;
     this cascade's per-video decision-set IS the commit, so by the time video 2 fails, video 1
     already durably changed — aborting 3 afterward would only leave MORE videos out of sync

Given a film where every attached video already has this exact studio manually decided
When the owner runs the cascade again with the same studio value
Then every video lands in "enqueued" with no error and no collision — re-deciding an
     already-decided value to the SAME value is not a collision (the HOLODEX-270 composite-key
     gate compares {title, people, date, studio} against OTHER videos, not against the video's
     own prior decision). A test that only exercises a changing value would miss a regression
     where a same-value re-cascade spuriously reports every video as colliding with itself

Given a film where the chosen studio causes every attached video to collide or error
When the cascade completes
Then the response's batch_id is the empty string and results contains zero "enqueued" entries
     — the frontend's Results step renders NO "View writeback progress →" button at all (absent
     from the DOM, not disabled) since there is nothing to poll. A test asserting only "the
     button is disabled" would pass a regression that leaves a dead, permanently-disabled
     control in the DOM instead of omitting it, violating this project's standing no-dead-
     affordance convention

Given the cascade's POST response already carries a non-empty batch_id (jobs were enqueued
     synchronously as part of that same request, per ADR-087 D2)
When the owner clicks "View writeback progress →" and WritebackBatchDialog mounts with
     autostart
Then it renders straight into the 'progress' phase on mount — NO 'confirm' step, NO 'starting'
     step ever appear, and trigger() fires exactly once without a click. A test that asserts
     only "the progress bar eventually shows" without asserting the confirm/starting phases were
     SKIPPED (not just fast) would miss a regression that re-introduces a confirm click the
     owner would read as "start this batch," misrepresenting a batch that already started
When the same component mounts WITHOUT autostart (every existing Tag-sync caller)
Then the existing 'confirm' → click → 'starting' → 'progress' sequence is byte-identical to
     today — autostart is additive, not a replacement, and every current caller must be proven
     unaffected by its addition, not just "not broken in manual testing"

Given a film's Studios row rendered for a non-owner, and the same row rendered for an owner
     outside owner-view mode
When the DOM is inspected
Then the edit pencil is ABSENT (no element, not a hidden/disabled one) in both cases, and the
     POST /films/{id}/studio/cascade endpoint itself returns 401 for a request carrying no
     owner token — matching RD1's "gated purely on owner-view state" and this table's existing
     owner-gating convention for every other mutation (line 191/206 above). A test that only
     checks the frontend pencil's visibility without also hitting the endpoint directly would
     miss a backend-only regression where the route is mounted outside requireOwner
```

**Film poster/thumb self-hosted images — source-scoped image roles (F56, HOLODEX-280, ADR-085/ADR-079) — adversarial**
```
Given a film with no images
When the owner POSTs a valid JPEG to /films/{id}/images/poster
Then film_images gains exactly one row: role='poster', source='upload', and GET
     /films/{id}/images/poster serves it as 200 image/jpeg + immutable cache; the film's
     /api/v1/films and /api/v1/films/{id} payloads both carry the versioned poster_url

Given a film with an existing uploaded poster (version N)
When the owner POSTs a replacement image to the same role
Then film_images still has exactly one role='poster'/source='upload' row (delete+insert scoped
     by film_id+role+source, not an accumulating gallery), the served URL's ?v= advances past N,
     and the prior on-disk file is removed — never left orphaned

Given a film's poster and thumb roles are independent
When the owner uploads only a poster
Then GET /films/{id}/images/thumb still 404s (no cross-role fallback, no placeholder route) and
     the film list/detail payload's thumb_url is omitted, not pointing at the poster

Given the schema's UNIQUE(film_id, role, source) (the one genuine divergence from Studio's
     UNIQUE(studio_id, role))
When an owner-uploaded poster exists for a film
Then every film-image function (GetFilmImage/ReplaceFilmImage/DeleteFilmImage/
     filmImageVersions) is scoped by source, not just role — proven by filmImageVersions
     filtering to source='upload' only, so a future provider-sourced row (HOLODEX-284, not yet
     built) cannot silently collide with or shadow the uploaded one once that writer exists

Given an unauthenticated request
When POST or DELETE /films/{id}/images/{role} is attempted
Then 401/403 (requireOwner), matching every other film mutation endpoint
Given role="banner" (not one of poster|thumb)
When POST /films/{id}/images/banner is attempted
Then 400, and nothing is written to film_images or disk

Given an uploaded file that is actually an SVG/polyglot/decompression bomb
When POST /films/{id}/images/{role} processes it
Then personimage.Normalize rejects it (the same guard every other image upload in the codebase
     passes through) and the request fails without writing to disk — no new decode path

Given a film whose banner (or poster) slot holds ONLY a provider-sourced row (source
     "provider:tmdb", written by enrichment — no upload row) and its file on disk
When the owner's DELETE /films/{id}/images/{role} runs (HOLODEX-388)
Then the provider row AND its file are gone, GET .../images/{role} is 404, and Film.ImageVersions
     no longer carries the role — before the fix the handler deleted only source='upload', so the
     DELETE returned an idempotent 204 while filmImageVersions kept serving the provider banner

Given a film whose slot holds BOTH an upload row and a provider row for one role
When the owner's DELETE /films/{id}/images/{role} runs once
Then the role is empty (404) — one Remove clears the whole slot rather than peeling the upload
     back to reveal the provider image, which would make the × need two clicks to empty a role

Given no imagesink.Sink dispatch entry exists yet for entityType "film" (deliberately deferred
     to HOLODEX-284, the future enrichment ticket — no provider writer exists in this ticket)
When a film is enriched via any existing provider flow
Then nothing writes to film_images — ReplaceFilmImageFile is reachable only from the owner
     upload handler in this ticket, never from an enrichment code path
```

**StudioLinkCard — shared-query extension and icon/count fallback (HOLODEX-290) — adversarial**
```
Given a studio with no icon_url set (NULL column)
When StudiosForVideos/FilmStudios scan the widened row into model.Studio
Then IconURL scans to the Go zero value "" without error — a naive Scan straight into a
     non-pointer string on a NULL column panics/errors; the fix must coerce NULL to "" (e.g.
     sql.NullString), not merely happen to work against today's seeded, icon-less test data

Given mergeEntity's writeback propagation (internal/api/entity_identity.go:185), which calls
     StudiosForVideos and reads ONLY .Name off each result
When StudiosForVideos' SELECT is widened to also fetch icon_url + a video-count aggregate
Then the existing merge-writeback test suite passes UNMODIFIED — the widened query is additive
     to the result's fields, not a change to which rows come back or in what order, so a test
     that only added new icon/count assertions and skipped re-running that suite could miss a
     regression where the added join/subquery silently changes row cardinality (e.g. a naive
     join against video_studios for the count duplicates a studio row per video it appears in)

Given a video/film linked to two studios, one with icon_url set and one without
When StudioLinkCard renders both in the same row
Then each renders its OWN correct frame — solid border + image for the first, dashed border +
     monogram for the second — proving the icon/no-icon branch is per-card state, not a
     page-level flag that could leak one studio's icon presence into its sibling's fallback
```

---

**Fire-and-forget writeback — absence-means-silence, supersede rule, no auto-retry (ADR-091, HOLODEX-323) — adversarial**
```
Given a video whose writeback job has just completed successfully
 And FinishWriteback has deleted its writeback_queue row
When GET /media/{id} is read
Then the payload reports no pending and no failed writeback
 And the Metadata header renders zero writeback badges
 And the job_runs row for that write still exists (the audit trail is elsewhere)

Given a video with a failed writeback row that the owner has not dismissed
When the owner submits a NEW writeback for that same video
Then the failed row is cleared on enqueue (RD5)
 And a second video's failed row is untouched
 And the header shows pending + out of sync, never failed + pending together

Given a writeback job that has been marked failed
When the queue worker polls for work
Then it never picks the failed row up (ClaimNextWriteback selects only 'pending')
 And attempts stays at 1 — there is no auto-retry to assert
When the owner clicks Retry
Then the row returns to 'pending', the queue is kicked, and the worker claims it

Given a queued writeback sitting behind a large EnqueueMany batch
When the media page renders while that job is still pending
Then BOTH 'writing to file' and 'out of sync' are present (RD6)
 And a test asserting out-of-sync is hidden would be pinning the bug
```

## 11. Known Gaps & Open Questions

- **HOLODEX-384 entity Films row height match**: the invariant is "film poster height == `.video-frame` height" — a comparison between two elements, which the geometry harness (`web/geometry/assertions.mjs`, fixed `{min,max}` bounds only) cannot express. Verified live 2026-09-16 (densities 2/4/8, wide + poster layout, three skins, 375px; numbers in `docs/plans/HOLODEX-384.md`) but has no rung. Not a silent gap: HOLODEX-395 adds a relative measure and the rung.
- **Browser codec coverage**: real playback depends on browser/codec; E2E asserts the *delivery* (206/range), not decode of every codec — codec matrix is manual/non-goal (transcoding out of scope).
- **Filesystem watcher** (inotify/FSEvents/Windows) is OS-specific; CI validates the Linux container path only — note this explicitly (no silent gap).
- **50k perf dataset**: confirm target hardware profile for the CI perf runner so thresholds are meaningful.
- **Visual regression baseline churn**: decide tolerance/diff threshold to avoid flaky screenshot tests.
- **mkvpropedit/mkv tag XML** authoring in fixtures needs mkvtoolnix in the CI image (in addition to ffmpeg/exiftool) — add to the test image.
- **`ORDER BY RANDOM()` non-determinism** (ADR-031): related-media tests must assert set membership / exclusion / count, never a fixed order or a seeded sequence — over-specifying order would make them flaky. If a future change needs reproducible draws, that's a seed decision to revisit in ADR-031, not a test workaround.
- **F47 enrichment review workflow (ADR-066, HOLODEX-186)**: spec + ADR + design handoff landed 2026-07-12; the test plan above (§4/§5/Phase 3/Critical invariants) is written ahead of S1–S4 implementation — none of it is automated yet. Not a silent gap: tracked against the spec's Timeline step 3.
- **F48 on-demand metadata extraction (ADR-067, HOLODEX-191/192)**: spec + ADR-067 + design handoff + QA checklist landed 2026-07-14; the test plan above (§4/§5/Phase 3/Critical invariants) is written ahead of F48.1–F48.11 implementation — none of it is automated yet. Not a silent gap: tracked against the spec's own Phasing (§Phasing) and ADR-067's Action Items 2–3 (auto-apply stays flagged log-only, and rollback must land, before any write goes live).
- **Scroll-restoration E2E reliability** (ADR-032): the QW4 Back-restoration assertion depends on layout settling before the scroll check; allow a small Y tolerance and wait for the cached grid to paint, or it will flake. First scroll-restoration test in the suite — treat as the reference pattern.
- **F50 tag governance & video enrichment (ADR-075, HOLODEX-224)**: spec + ADR-075 + design handoff + QA checklist landed 2026-07-29; the test plan above (§4/§5/§9/Critical invariants) is written ahead of S1–S9 implementation — none of it is automated yet. Not a silent gap: tracked against the epic's own gate checklist and the spec's suggested slice order (S1 first, as the standalone correctness fix).
- **Tag categories (HOLODEX-240, ADR-078)**: unlike F50 above, backend + frontend are already built (S1–S5, `docs/plans/HOLODEX-240.md`); this update closed the two backend test gaps the plan flagged (`ListCategories` `tag_count`/`tag_ids`, `ResolveOrCreateTag`/`POST /tags`) and extracted+manually-QA'd a shared `PickerShell` out of `EntityPicker`/`CategoryPicker`'s duplicated dialog chrome. Two things remain open, tracked here rather than silently closed: (1) **live 3-skin driven-browser QA of the newer S5 surfaces** — the unified type filter/search, category-pill Manage-mode asymmetry, `/categories/{id}`, the browse Categories facet, and `CategoryPicker`'s `mode="remove"` — blocked last session by a sandboxed dev-server restart denial, `docs/plans/HOLODEX-240.md`'s own "Up next" #1; (2) **`/security-review`** — not started, the new owner-gated mutation surface (`POST/DELETE /categories*`, `POST /tags`) needs the same scrutiny F50's tag mutations got.
- **Alias collapse (ADR-088, HOLODEX-306)**: ADR + design handoff landed 2026-09-02; the test plan above (§4/§5/Critical invariants) is written ahead of the migration, the enrich write path, and the frontend — none of it is automated yet. Not a silent gap: tracked against `docs/plans/HOLODEX-306.md`'s own gate checklist, which per ADR-069 holds the PR in Draft until the spec gate joins this one. Four specifics worth naming rather than discovering later: (1) **nothing today constrains the behaviour being added** — `TestEnrichmentShadowStore` already stores provider `aliases` values in `entity_enrichment` and asserts the multi-value split, so the collapse has no existing test pulling against it and needs its new tests written as the *specification*, not as regression cover; (2) `internal/extract/*_test.go` contains **zero** occurrences of "alias" — the extraction→materialization path stubs its resolver, so alias-driven scan routing is proven at the repo seam (`TestAliasRoutesOnScan`, `TestScanResolvesAliasToCanonical`) but never end-to-end through extract, which is a pre-existing gap this change *widens the blast radius of* without causing; (3) `SetCuration`/`ClearCuration` have no repo-level test for the `aliases` field specifically (only the API-level collision gate), so the D6 migration's source data is itself uncovered — the migration test has to seed those rows by raw SQL rather than leaning on a tested writer; (4) the D3 risk that a junk provider AKA claims files **cannot be closed by any test** — no fixture proves a real library's provider AKAs are sane. That one is a post-deploy observation item on the first enrichment sweep, and ADR-088 records it as an accepted risk bounded by D4/D5, not as something the suite will catch.
- ~~**`ResolveOrCreateTag`'s zero-video-tag visibility gap**~~ — **Resolved (HOLODEX-243, 2026-08-01)**: the product decision this bullet asked for landed as part of implementing the `/tags` "+ New" pill, which needed exactly this fix to satisfy its own P0 goal. `namedCountQuery` gained an `includeZero` param; `ListTags` now left-joins (`ListStudios` still inner-joins — no such gap exists there). See §4/§9/Critical invariants above. Original gap text, for history: a tag created via `/categories/{id}`'s "+ Add tag" control with a brand-new name got zero video associations, and `ListTags`' inner join with `video_tags` made it invisible on `/tags`, in the merge picker, and in search until some video was later tagged with it.
- **`EntityPicker`/`CategoryPicker` focus-restore-to-trigger gap** (found while manually QA'ing this session's `PickerShell` extraction): on Escape/close, focus lands on `<body>` rather than back on the button that opened the dialog. Confirmed **pre-existing** — byte-identical behavior on the code as it stood before the `PickerShell` extraction, not a regression it introduced. Root cause not yet diagnosed (likely the trigger element already being removed from the DOM — e.g. a closed ⋯-menu button — by the time `onMount`'s cleanup reads `document.activeElement`). A real, if minor, a11y regression worth its own fix, separate from this testing-strategy pass.
- **Tag & category create affordance (HOLODEX-243)**: spec + design handoff + implementation landed 2026-07-31/2026-08-01, including the `ListTags` left-join backend fix (§4/§9 above, Go-test-covered). What's left: **no automated Vitest/Playwright coverage** for the new `/tags` create pill/form/near-miss/collision flow — only manual driven-browser QA across all 3 skins this session. Not a silent gap: tracked against the ticket's own gate checklist (spec/design/testing/implementation all done; automated frontend tests are the one open item).
- **F54 configurable provider search patterns (ADR-080, HOLODEX-254)**: spec + ADR-080 + design handoff + QA checklist landed 2026-08-05; the test plan above (§4 backend row, §5 frontend row, §9 adversarial block, Critical invariants) is written ahead of implementation — none of it is automated yet. Not a silent gap: tracked against ADR-080's own Action Items (5 = implementation, 6 = provider-contract doc update, 7 = security-review, the last gated on an actual diff existing). **Numbering note**: this feature was originally mislabeled F53 in its first drafting pass, colliding with the already-shipped Two-tier video poster resolution feature (also F53, HOLODEX-253); corrected to **F54** across ADR-080, the spec, the design docs, and the Jira issue on 2026-08-05 — if an older cached copy of any of those artifacts still says F53, it predates the correction.
- **Fire-and-forget writeback (ADR-091, HOLODEX-323)**: spec + ADR-091 + design handoff landed 2026-09-06; the plan above (§4 row, §5 row, §10 adversarial block, Critical invariants) is written ahead of implementation — none of it is automated yet. Not a silent gap: tracked against `docs/plans/HOLODEX-323.md`'s gate checklist, which per ADR-069 holds PR #303 in Draft. Four specifics worth naming now rather than discovering later: (1) **the `pollUntilSettled` tests are already green and stay green**, which is exactly why they prove nothing about this change — the new assertion is that the *dialog* stopped calling `waitForWritebackJob`, and a suite that only re-runs the module tests will pass against an implementation that never removed the poll; (2) **nothing today constrains the delete-on-success behaviour the whole “silence means success” model rests on** — the existing ADR-073 row asserts `done` for an *absent row* from the job-status endpoint's side, but no test asserts `FinishWriteback` deletes, so the invariant is currently held up by an implementation detail no test pins; (3) **the frontend half inherits §0's standing automation gap** — like every recent UI feature, the badges and disclosures will likely be verified by manual 3-skin QA first, and the hover/focus/tap disclosure requirement is precisely the kind of thing manual QA on a mouse-driven browser passes while the keyboard and touch paths are broken; (4) **security review is not a formality here** — Retry and Dismiss are two genuinely new owner-gated mutation routes, and Dismiss deletes a row, so it deserves the same scrutiny the tag mutations got rather than inheriting “the writeback route was already gated.”
- **F32 video credits → People (HOLODEX-102/HOLODEX-22)**: automated coverage (§9 above) plus live TMDB
  end-to-end QA closed this feature's gate. One item deliberately left out of scope: **HOLODEX-258** tracked
  a sibling pre-existing vulnerability in the analogous `_studio_external_ids` mechanism (F38) — the same
  split-on-first-space parsing existed there and was not hardened as part of this pass, since F32's
  `/security-review` scope was the newly-written person path, not a retrofit of the already-shipped studio
  one. **Fixed** by `sanitizeStudioExternalIDs` — see the Studio external-id de-dup section above
  (HOLODEX-122, ADR-054) and HOLODEX-258.
- **F55 Poster View for the People list page (HOLODEX-255)**: spec + design handoff landed 2026-08-05; the test plan above (§4 backend row, §5 frontend row, §10 adversarial block, Critical invariants) is written ahead of implementation — none of it is automated yet. Not a silent gap: tracked against the PR #215 gate checklist (`/design-handoff` done, `/testing-strategy` closed by this update, `/security-review`/`/architecture` explicitly not required). **Corrections found during design-handoff, folded into this update**: the spec's RD5 (Cinémathèque top bar) and RD6 (Brutalist counter) both assumed `.portrait-frame` had per-skin flourishes mirroring `.video-frame`'s — grounding against the real `app.css` found neither exists on `.portrait-frame` today, so `PersonPosterCard` needs zero new Cinémathèque/Brutalist CSS (Broadcast's real `.portrait-frame::after` scanline applies for free). The spec's two non-blocking open questions (Q1: Merge-button behavior in Poster view; Q2: tier-cap derivation) were locked in by the handoff for buildability — the auto-apply/lockstep test cases above assert those chosen resolutions, not the alternatives.
- **Tag detail hierarchy & categories (HOLODEX-259, epic HOLODEX-240)**: spec + design handoff + backend + frontend all landed 2026-08-07 (`docs/plans/HOLODEX-259.md`). The two new backend queries (`ChildrenForTag`/`CategoriesForTag`) are Go-test-covered (§4 row above); the new `tags/[id]` Hierarchy & categories card is manually driven-browser QA'd across all 3 skins (§5 row above) but has **no automated Vitest/Playwright coverage** — the same standing gap every other recent frontend feature in this file carries at this stage. What remains open on the epic's own gate checklist: `/security-review` of the two new mutation-adjacent read paths — both ride the existing `requireOwner`-gated `SetTagParent`/`ResolveOrCreateTag`/`AssignTagsToCategory`/`UnassignTagsFromCategory` endpoints, no new mutation surface, so the review is expected to be light.
- **Entity Completeness Score (F55/HOLODEX-260, ADR-081/082)**: spec + ADR-081 + ADR-082 (D5 supersession) + design handoff landed across this epic; backend (score computation, browse sort/filter, remediation queue, detail-page field, not-applicable mutation) is Go-test-covered end to end (§4 rows above, Critical invariants above) and the frontend (browse controls, remediation queue page, per-entity breakdown panel) is manually driven-browser QA'd across all 3 skins (§5 row above) but has **no automated Vitest/Playwright coverage** — the same standing frontend-automation gap as every other recent feature in this file. What remains open on the epic's own gate checklist (`docs/plans/HOLODEX-260.md`): `/security-review` of the not-applicable mutation (the one new owner-gated write surface this epic adds). **Numbering collision, found while writing this update, not fixed by it**: this epic's spec/ADR-081/ADR-082/design-handoff/Jira epic all self-label as **F55**, but that number was already claimed by the already-shipped Poster View for the People list page (HOLODEX-255, §4/§5 rows above and the adversarial block above it) as of 2026-08-05 — five days before this epic's spec was written. Unlike the F54 collision (line above, caught and renumbered before any code shipped), this one is not corrected here: HOLODEX-260's ADRs are immutable once accepted (supersede-only, per `docs/architecture/README.md`) and its spec/design-handoff/Jira epic description all cross-reference "F55" by now, so a rename would touch more surface than this testing-strategy pass owns. Every new row/bullet added for this epic in this update disambiguates by Jira key (`F55/HOLODEX-260` vs. bare `F55, HOLODEX-255`) to keep the two apart in this file; a future pass with bandwidth to touch the ADRs/spec should consider a formal supersession to assign HOLODEX-260 its own number.
- **Provider link badge — person/studio (HOLODEX-266, ADR-083)**: architecture + design handoff + backend + frontend landed on branch `HOLODEX-266-provider-link-badge-person-studio` (draft [PR #226](https://github.com/whoiskevinrich/holodex/pull/226)), extending the F55/ADR-082 video badge concept to person/studio detail pages. This update closes the testing gate: `externalLinksForEntity`'s HTTP-layer projection and `Service.BuildProviderLink`'s template resolution — previously untested at both layers, only their lower-level building blocks (`ExternalIDsForEntity`, `ValidateLinkTemplate`, `SanitizeLinkTemplates`) had coverage — are now Go-test-covered end to end against a fake HTTP provider (§4 row above, Critical invariants above), and the frontend's pure helpers (`sortExternalLinks`, `isHttpUrl`) gained unit coverage (§5 row above); the component layer (`ProviderLinkBadge`, `EntityVideoMeta`) stays manual-QA-only, the same standing frontend-automation gap every other recent feature in this file carries. What remains open on the epic's own gate checklist (`docs/plans/HOLODEX-266.md`): `/security-review` of `LinkTemplates` — a malicious provider's `/describe` response must not be able to inject via the URL it constructs — the one gate left before the draft PR can leave draft.
- **Two-tier field editing model (F56/HOLODEX-268, epic HOLODEX-267)**: spec + design handoff + QA checklist landed 2026-08-09/2026-08-10 (`docs/plans/HOLODEX-268.md`); the test plan above (§5 row) is written ahead of implementation — none of it is automated yet, and there is no manual driven-browser QA either, since `SourceBadge.svelte` doesn't exist. Not a silent gap: tracked against the epic's own gate checklist, which now closes this update's gate (`/testing-strategy`). Architecture and security-review are explicitly marked not-applicable in the spec — this is a presentation-layer restructuring of the already-shipped F36/ADR-051 decision model (same API, same RD1–RD5 rules), introducing no new mutation surface. The one open question carried into implementation (from both the spec and the design handoff): whether `SourceSelect.svelte` is deleted now or kept alive for Person's `onadopt`-intercepted name field (F37 RD1) until HOLODEX-269 lands.
- **Unified name-edit mechanism (HOLODEX-269, epic HOLODEX-267)**: spec + design handoff + frontend landed on branch `HOLODEX-269-name-edit-mechanism` (draft [PR #229](https://github.com/whoiskevinrich/holodex/pull/229)). One shared `NameEditControl` (docked-pencil, at-rest visitor-identical, inline edit, async `onCommit`) + `MergeOfferCard` (extracted verbatim from `AliasPanel.svelte`'s existing collision-card markup, contract unchanged — `conflict`/`onmerge`/`onkeepseparate`) replace the three previously-divergent rename UIs (Person's `SourceSelect`/`onadopt` intercept, Studio's `AliasPanel` Rename trigger, Tag's none-existed-before) and add a rename affordance where none existed (Video Title). No backend changes — the audit (`docs/plans/HOLODEX-269.md` session log, 2026-08-10) confirmed `POST /{people|studios|tags}/{id}/rename` already returned parity 204/409 shapes; the one bug found was frontend-only: `renamePerson` (`web/src/lib/api.ts`) didn't unwrap `body.conflict` on 409, masked by a unit test mocking the wrong response shape. Retiring it in favor of the shared `renameEntity('person', ...)` fixes the bug as a parity side effect and is now unit-tested (`api.test.ts`: 204 resolves empty, 409 surfaces `conflict` instead of throwing, other failures still throw `ApiError`) — the prior `renamePerson`-specific tests are gone with the function. `NameEditControl`/`MergeOfferCard` themselves have **no automated Vitest/Playwright coverage** — the same standing frontend-automation gap every other recent feature in this file carries — but got thorough manual driven-browser QA across all 4 entity pages: rename-success on Person/Studio/Tag/Video Title; 409 conflict → `MergeOfferCard` renders as a full-width sibling block (not squeezed into the name row) for Person/Studio/Tag; "keep separate" dismisses cleanly with no state corruption; a full Person merge-into-alias round-trip confirmed ADR-061 D6 (loser's name becomes an alias of the survivor); Video Title confirmed it never shows conflict UI (Video isn't on the identity spine — collision seam stays a no-op checker per the spec, HOLODEX-270 fills it in later) and that the old Title/Name row correctly disappeared from the generic Metadata `dl` (`canonical !== 'title'` filter). **3-skin token check** (Cinémathèque/Broadcast/Brutalist, computed-style reads rather than screenshots per this environment's known screenshot-timeout gap): pencil border/text, edit-form input, and `MergeOfferCard`'s primary/neutral buttons all resolved to distinct per-skin token values (no hardcoded colors bleeding across skins) in all three. `/security-review` closed the epic's last gate: one identification pass over the full diff found zero findings (frontend-only diff, no new backend mutation surface — it consumes the pre-existing owner-gated rename/merge endpoints audited above). All gates on `docs/plans/HOLODEX-269.md` are now green.
- **People attach/detach + relationship picker (F56.5/HOLODEX-272, epic HOLODEX-267)**: spec + design handoff + backend (`FindPeopleCollision`, `Person.Role`, the `TestCurationAPI_PeopleCollision`/`_Suppress`/`TestFindPeopleCollision` coverage) + frontend (`PersonPicker.svelte`) all landed this update; see the §5 row above for the full manual driven-browser QA account (multi-role attach/detach, already-attached-role exclusion, create-fallback, 3-skin token check) — **no automated Vitest/Playwright coverage yet**, the same standing gap every other recent feature in this file carries. **Found and fixed incidentally, out of this story's scope**: `MappedFacets.svelte` crashed app-wide (breaking SvelteKit hydration on every route, not just the video page) on a nil-slice-to-`null` marshaling bug in `/api/v1/facets` — same bug class as the HOLODEX-270 `VideoCollision.People` fix — patched with a minimal `facet.values?.length` frontend guard to unblock this session's QA; the backend-side root cause is a separate, still-open follow-up. `/security-review` of the attach/detach curation-collision gate closed clean — zero findings: the mutation stays inside the existing owner-gated route group, the new collision query and repo changes are fully parameterized, and `PersonPicker.svelte` introduces no unsafe Svelte sink. All gates on `docs/plans/HOLODEX-272.md` are now green.
- **Nil-slice-to-`null` JSON marshaling audit (HOLODEX-275)**: `GET /api/v1/facets` returned `"values": null` for any zero-value facet (Go nil-slice marshaling), crashing `MappedFacets.svelte`'s unguarded `facet.values.length` read and tearing down SvelteKit hydration app-wide — found live while browser-QA'ing HOLODEX-272 (a one-line frontend guard shipped there as an incidental unblock). This update is the backend root-cause fix, following the HOLODEX-270 precedent (commit 90a691f, explicit `[]T{}` init instead of a bare `var`): `Repo.FacetValues`, `Repo.ListVideos`, `Repo.ListPeople`, and `Repo.Search` (all four `SearchResult` fields, including the empty-query early return) now always return a non-nil slice. Fixed at the shared repo layer rather than per-handler, so `GET /api/v1/media`, `/api/v1/people`, `/api/v1/search`, and the person/tag detail video lists — every caller of the four functions — are covered by the one change. New `TestNilSliceRegressions` (`internal/repo/repo_test.go`) asserts all four zero-result paths marshal as `[]`, not `null`. Audited the rest of `internal/api`/`internal/repo` for the same pattern (per HOLODEX-275's own ask) and confirmed the remaining JSON-response slice fields are already guarded (`enrichQueue`/`extractionQueue`/`adminActivityHistory`'s explicit `if rows == nil` checks, `RelatedShelf.Items`'s `make([]T, 0, limit)`, `VideoCollision.People`/`.Studios`'s HOLODEX-270/271 precedent) or not reachable with an empty result (config-sourced fields, request-decode targets, an internal-only helper never serialized directly) — no further instances found. `/security-review` not required: no auth/access/mutation surface touched, read-only query-shape fix only. **Correction (code-review re-pass, same day):** that audit was incomplete — `Repo.ListTags`, `Repo.ListStudios`, `Repo.videoMetadata` (backing `GET /media/{id}`'s `metadata` field), and `GET /media/{id}`'s `studios` field (a `StudiosForVideos` map-lookup miss, nil for any video with no studio link) all had the same bare-`var out []T`/nil-map-lookup pattern, unfixed and unguarded. All four are now fixed the same way as the original four (non-nil init at declaration, or a nil-check guard on the map lookup). `Repo.ListAllVideos` has the same pattern too but is latent, not live — every current caller re-wraps its result before any response — fixed anyway for consistency. `TestNilSliceRegressions` extended to cover all of these at the Go-value level; still does not assert at the JSON-wire level (`json.Marshal` output), which is a standing gap the in-memory-only assertion style can't close — a future regression that reintroduces literal `null` specifically at encoding time (e.g. a stale cache entry, see below) would still pass this test.
- **Writeback hides the target file tag and reports success for fields it silently skipped (HOLODEX-216, parent epic HOLODEX-167)**: the sync writeback path (`POST /media/{id}/writeback` with no durable-queue job, `internal/api/writeback.go`) returned a bare `204 No Content` for a batch mixing mapped and unmapped fields — a field with no `writeback.TagForField`/`ImageTagForField` mapping for the video's actual container was silently dropped from the exiftool/mkvpropedit call, but the dialog still marked its row `done`. Fixed at two layers, matching the design handoff's "show it, never offer it, never lie about it" framing: (1) **backend** — the sync response now carries `{written: string[], skipped: string[]}` instead of 204 (`markWriteTargets` stamps a new `resolver.ResolvedField.WriteTarget` onto each field at the API layer post-resolve, the same "markPromoted" pattern `field_promotions.go` already established for API-layer-only data the entity-generic resolver can't itself know); `TestWritebackEndpoint_MixedBatchReportsWrittenAndSkipped` (`internal/api/writeback_test.go`) posts `title`+`director` together against an MP4 fixture with only `title` mapped and asserts `written=["title"], skipped=["director"]` plus that exactly one exiftool call landed; `TestGetMedia_WriteTarget` asserts `GET /media/{id}` surfaces `write_target="QuickTime:Title"` for the mapped field and `""` for the unmapped one; `TestGenreWritebackEndpoint` (`internal/api/genre_writeback_test.go`) updated for the 204→200 response-shape change. The nil-`unmapped`-slice-to-`[]` fix follows the HOLODEX-275 precedent directly above. (2) **frontend** — `write_target` flows through `ResolvedField` (`types.ts`) into a new pure predicate `isWritable` (`f36.ts`, unit-tested in `f36.test.ts`) that `needsWriteback` now also requires, so an unwritable field can never auto-check into a write that would only silently drop it; `WritebackFormDialog.svelte`'s row rendering shows the destination tag (`→ QuickTime:Title`) next to the provenance tag for a writable row and swaps the checkbox for a muted non-interactive icon + "No file tag for this container — can't be written to file" copy for an unwritable one (no `disabled:opacity-*` on `text-muted`, per the standing theming rule); `submit()`'s success handling now branches on the sync response's actual `written` set rather than assuming every checked row succeeded, and `onclose()` only auto-fires once every submitted row reached `done`. All 143 Vitest tests and the full `go test ./...` suite pass; `npm run check` is clean (0 errors). **Scoped down from the ticket's full ask**: the durable-queue (async, 202) path still reports only `job_id`/`queued` — no per-field written/skipped outcome after the job completes — since production always wires the queue (`cmd/holodex/main.go`), making the sync path's fix the one that closes the "reports success for fields it silently skipped" defect for the UI (which now never offers an unwritable field regardless of which path executes). Exposing structured per-field outcomes on the async job-status endpoint would need new `job_runs` columns and is deliberately deferred to a follow-up issue rather than expanding this fix's blast radius. `/security-review` not applicable (no auth/access/infrastructure touched). Design handoff: [writeback-target-visibility-handoff.md](design/writeback-target-visibility-handoff.md).
- **Films entity (F56, HOLODEX-279, epic)**: spec + ADR-085 + design handoff landed 2026-08-09/2026-08-23 (`docs/plans/HOLODEX-279.md`); this update closes the epic's testing-strategy gate. Unlike a from-scratch "planned" feature, the **backend is already built and Go-test-covered** — film CRUD/attach/detach/scene-numbering (`internal/repo/films_test.go`, `internal/api/films_test.go`), the union-of-scenes baseline (`internal/resolver/film_baseline_test.go`), and the RD7 resolver-source injection/suspend/disambiguation plus the P0-2 zero-relink-participation guard (`internal/resolver/film_source_test.go`, `internal/api/film_injection_test.go`, `internal/api/film_links_test.go`) — see the three new §4 rows and the new Critical-invariants bullets above. **What's not yet built, tracked here rather than silently assumed done**: (1) the entire frontend (`/films` list + detail, `FilmAttachDialog`, the film-side bulk picker, films rows on person/studio/tag pages) — §5's new row records target coverage against the design handoff, no code exists yet; (2) ~~RD6's subtractive video-list hiding across browse/RelatedShelf/landing/search/`EntityVideos.svelte` and its films-row compensating surface — no test file for this half of RD6 was found during this update, so it is either not yet implemented or implemented without coverage~~ — **Resolved (HOLODEX-282, 2026-08-25)**, see the dedicated bullet below; (3) `/security-review` of the new owner-gated `POST/DELETE /films*` attach/detach mutation surface — not started, `needs-security-review` label still on the Jira epic; (4) ~~the two filed backend follow-ups, HOLODEX-280 (poster/thumbnail asset pipeline) and HOLODEX-281 (`film_people_roles` film-level cast/role CRUD), deliberately deferred out of this vertical slice per the epic's own worklog~~ — HOLODEX-281 **resolved (2026-08-27)**, see the dedicated bullet below; HOLODEX-280 remains open.
- **RD6 subtractive video-hiding for full-film files (HOLODEX-282, epic HOLODEX-279)**: closes item (2) of the epic bullet above — the "Known Gap" flagged during the HOLODEX-279 testing-strategy pass (no `VideoFilter`/repo code implementing the hide existed anywhere). Implemented as a single `VideoFilter.HideFullFilmVideos` flag consumed by `internal/repo/repo.go`'s `build()` (the same `NOT EXISTS (SELECT 1 FROM film_videos ...)` exclusion-join pattern already used for `ExcludeAttachedToFilmID`), plus threaded through `Search`, `Related`/`relatedShelf`/`randomSiblings`. Every list-surface caller sets it from `h.filmsEnabled`: `listMedia` (browse), `search`, `getRelated` (RelatedShelf), `getPerson`/`getTag`/`getStudio` (the reads backing `EntityVideos.svelte` on person/studio/tag pages), and `completenessFacets`. The landing page's recently-added rail and `EntityVideos.svelte` ride these same endpoints, so no separate surface-specific code was needed for either. New `TestHideFullFilmVideos` (`internal/repo/films_test.go`) covers `ListVideos`/`GetVideo`/`Search`/`Related` with the flag on and off; new HTTP-level `TestFullFilmVideoHiddenFromListSurfaces` (`internal/api/film_candidates_test.go`) asserts all six surfaces (`/media`, `/search`, `/media/{id}/related`, `/people/{id}`, `/tags/{id}`, `/studios/{id}`) exclude a full-film video while its own `/media/{id}` detail page still returns 200 — directly exercising the adversarial scenario written ahead of implementation earlier in this doc (§9/§10, "Films entity — asserted links, subtractive flag..."). **Deliberately scoped out, and regression-tested against**: the owner-only film→video attach picker (`filmVideoCandidates`, `internal/api/film_videos.go`) reuses the same shared `videoFilterFromQuery` builder as `listMedia`, but must keep surfacing full-film videos (to reveal "already attached to another film" conflicts) — the flag is therefore set per-caller rather than inside the shared builder, and `TestFilmVideoCandidates` was strengthened (its `elsewhere` fixture now attaches with `isFullFilm=true` instead of `false`) to prove the hide doesn't leak into the picker. Frontend: `FilmAttachDialog.svelte`'s "entire film" checkbox helper copy — written in future tense pending this feature during the HOLODEX-279 pass — updated to present tense now that the behavior is live. `/security-review` not applicable: a read-path visibility filter, no new mutation surface.
- **Film-studio cascade edit affordance (F57, HOLODEX-285, ADR-087)**: spec + ADR-087 + design handoff landed 2026-08-25 (`docs/plans/HOLODEX-285.md`); this update closes the epic's `/testing-strategy` gate (3/7 → 4/7 on the worklog's own checklist). The test plan above (§4's two new rows, §5's new row, §10's adversarial block) is written entirely ahead of implementation — no backend or frontend code exists yet, so none of it is automated. Not a silent gap: tracked against the worklog's own "Up next" queue, which explicitly orders `/security-review` next, then the four backend/frontend implementation steps, in that sequence — per ADR-069, no implementation code is written until both remaining gates (testing, closed by this update, and security) are green. ADR-087 itself stays **Proposed** (not Accepted) until `/security-review` closes its Action Item 7 (new owner-gated bulk-mutation endpoint touching N videos' decisions and file writes in one action).
- **film_people_roles CRUD (HOLODEX-281, epic HOLODEX-279)**: resolves the HOLODEX-281 half of the epic bullet's deferred item (4) above. Owner-gated `POST/PUT/DELETE /films/{filmId}/roles...` (`internal/api/film_people_roles.go`, mirroring `film_videos.go`'s attach/detach shape) over the already-migrated `film_people_roles` table (migration 0043, ADR-085) — a person's film-level role/billing_order, additive and separate from the per-video `video_people` link (migration 0037), constrained at the app layer to one credited row per person per film (`repo.ErrFilmPersonAlreadyCredited`) so the role text stays addressable by `(filmId, personId)` rather than needing a role-string-in-URL scheme. Go-test-covered end to end: `internal/repo/film_people_roles_test.go` (add/edit/remove, re-add conflict, edit/remove-uncredited `ErrNotFound`, and that `FilmCast`'s inherited union stays unaffected by crediting) and `internal/api/film_people_roles_test.go` (the same at the HTTP layer, plus unauthenticated-401/403 and unknown-person-404, and confirming `getFilm`'s new `credited_roles` field is independent of the pre-existing read-only `cast` field). No new migration — API-surface-only over ADR-085's existing schema, no ADR/spec/design update needed. `/security-review` closed clean (owner-gated via the existing `requireOwner` group, parameterized SQL, film/person existence checked before mutation, no new data exposure). **Deferred, tracked rather than silently assumed done**: the frontend surface (film detail page add/edit/remove UI for credited roles) — `docs/plans/HOLODEX-281.md`'s "Up next" queue.
- **TagLinkChip — shared tag display (HOLODEX-292)**: design handoff landed 2026-08-29 (`docs/design/tag-link-chip-handoff.md`); this update closes the story's `/testing-strategy` gate. Pure frontend markup consolidation — no backend/API/schema change, so no new Go test coverage is needed (mirrors `StudioLinkCard`'s HOLODEX-290 precedent directly above in scope, not just in shape). No new automated Vitest/Playwright coverage either — the same standing frontend-automation gap every other recent presentational component in this file carries — but this one got thorough manual driven-browser QA: owner view (`/media/{id}` as owner) confirmed the `·file`/`·provider` suffix and hover-reveal remove button render identically to the pre-extraction markup; visitor view (`/media/{id}` unauthenticated) confirmed **no** provenance suffix leaks through (see next sentence); Film detail (`/films/{id}`) confirmed the always-read-only variant with no eyebrow label. **Regression caught by this QA pass, not by review**: the first draft of `TagLinkChip` showed the provenance suffix unconditionally, which would have been a new capability exposed to non-owner visitors that neither Media's prior visitor branch nor Film's prior markup ever had — fixed by gating the suffix on `onremove` (owner-only) before this gate closed, and confirmed fixed by re-running the visitor-view check. 3-skin token check (Cinémathèque/Broadcast/Brutalist) passed — no hardcoded colors/radii in the new component. `/security-review` and `/architecture` not applicable per the handoff's own "why no spec/ADR" section (no new capability, no schema/cross-cutting decision). People details is explicitly out of scope for this story (tracked separately, HOLODEX-39) — see the handoff's callout.
- **`categories/[id]` migrated to shared TagLinkChip (HOLODEX-293, follow-up to HOLODEX-292)**: the category detail page was the one caller HOLODEX-292 left unmigrated (out of that story's Media/Film-only scope) — still had a byte-near-identical pre-extraction inline owner/visitor chip pair. Swapped to `<TagLinkChip tag={t} busy={tagBusy} onremove={isOwner ? removeTag : undefined} />`, deleting the duplicated markup and a stale comment pointing at code no longer present on the Media page. Pure like-for-like markup swap onto an already-designed, already-reviewed component — no spec/ADR/design-handoff gate, same precedent as HOLODEX-292 itself. `npm run check`: 0 errors. Manual driven-browser QA: owner view (add/remove a tag, confirm the remove button + full padded hit-target render); visitor view (confirm the read-only pill is the full 72×29.6px `<a>`, not just the text); both checked across Cinémathèque, Broadcast, and Brutalist. Category tags carry no `source` field, so the provenance suffix simply never renders here — matches Film's existing behavior, not a new code path. `/security-review` not applicable (no auth/access/infrastructure touched).
- **Structured resolve hints (ADR-095, HOLODEX-367 — stories 368 request side / 369 caption)**: ADR + contract §2.2/§2.3/§4.9/§4.10/§5 + F54 FR6–FR9 + the caption's design handoff/SVG/QA checklist landed 2026-09-11 in PR #327 (Draft, ADR-069); the plan above (§4 row, §5 row, §9 adversarial block, Critical invariants) is written ahead of implementation — none of it is automated yet. Tracked against `docs/plans/HOLODEX-367.md`'s gate checklist. Three things worth naming now: (1) the **ADR-080 request-body golden is the load-bearing test** for D1 — it must keep passing unchanged for a provider without `resolve_hints`, and a second golden covers the opted-in shape; if the first one is edited to make the second pass, the wire contract broke; (2) the **residue rule's two rejected variants both have plausible-looking tests** — "contains ⇒ drop" (lossy) and "rewrite to residue" (lossy) — so the table must include the residue-present case asserting the *duplicated* render, or a later "cleanup" will quietly reintroduce one of them; (3) the **caption's stressed state is a §12 geometry assertion**, not a screenshot: ten entries expanded, `<ol>` scrolls, dialog ≤ 80 vh, candidates `<ul>` still laid out, no horizontal overflow — **landed** as five assertions under the `enrich-picker-open` preparation ([HOLODEX-372](https://whoiskevinrich.atlassian.net/browse/HOLODEX-372), see §12.4); the trap it found on the way in: a ceiling-only bound on the `<ol>` passes the exact squeeze HOLODEX-369 fixed, so the cap is asserted as an equality. The `providers/tmdb/` sidecar needs **no** change and must be asserted as such (it never lists `resolve_hints`; the golden covers it).
- **`candidates[].detail` (F61, HOLODEX-380)**: all four gates landed 2026-09-13 in PR #333 and the §4/§5 rows above describe **shipped** tests. Two honest gaps: (1) the QA checklist's §2.4–2.7 / 2.9–2.10 were written as `[smoke]` component items before this session confirmed the repo has no component-test harness — they ran as live `[agent]` measurements (recorded in the §5 row) and the pure rule is unit-tested; a future harness would take the checklist's wording verbatim. (2) The **full** `npm run geometry` matrix crashed the Vite dev server twice on 2026-09-13 (native exit `0xC0000409`, no output; 745 `ERR_CONNECTION_REFUSED` loads after the crash) — each assertion passes when run with `--only`, including all six picker assertions, so this is an environment defect in the run, not a layout one; filed as its own ticket rather than absorbed here. The provider sidecar (`providers/tmdb/`) emits no `detail` and needs no change.
- **Provider link badge coverage (F63, HOLODEX-390 — stories 391 sidecar / 392 `_source_url` / 393 film / 394 media)**: testing gate closed 2026-09-17 on PR #344; every row above describes **shipped** tests. Spec P0 → coverage map: P0-1 (contract docs) has no test by nature; P0-2/P0-3 → the sidecar row (`TestDescribeLinkTemplates`, the six `homepage`/`website` assertions — own-site and omitted, for film, studio and person); P0-4/P0-5 → the `_source_url` fallback row (`source_url_test.go` ingest ×2 + `TestProviderLink_Precedence`, `TestExternalLinks_SourceURLFallback` / `_TemplateBeatsSourceURL` end to end); P0-6 → `TestExternalLinks_Film`; P0-7 → `TestExternalLinks_Video` (all four ADR-098 D4 branches + no value); P0-7b (HOLODEX-424) → the same test's six match-input cases incl. the re-match/newest-row rule; P0-8 (three-skin QA) is manual, recorded in the §5 badge row with the measured contrast per skin. ADR-098 invariants: D1/D2 ingest rule (first valid value, garbage clears, absence leaves alone) and D3 precedence + RD3 confinement are Critical invariants above; D4 is proven off the resolver, not `entity_external_ids`, by wiring a mapping store into the external-links env — the first test in the file that makes `getMedia` resolve a field. Honest gaps, unchanged in kind from HOLODEX-266: the component layer (`ProviderLinkBadge`, the film `trailing` mount, the media meta-row mount) has no Vitest/Playwright coverage (standing §0/§11 frontend-automation gap), and the enrich stub's persona split (`alpha` templates / `bravo` `_source_url`) is asserted by `stub.test.mjs` but only *exercised* by a human running the stub. Nothing here blocks the security gate, which is the last one open on the epic.
- **`candidates[].image_url` (F64, HOLODEX-406)**: five gates landed 2026-09-17 on Draft PR #346; the §4/§5 rows above describe **shipped** tests. Honest gaps: (1) the **monogram-row slot is not in the harness** — `flood` pictures every row, and the empty / 404 / foreign-host slots live on `twins`, which the picker preparation could open but whose eight open-by-default `detail` rows would need their own assertion set; the twins rows were measured live (all 40 × 60, label x 98.4 on every row) and that measurement is the record. (2) The harness has **no cross-element metric**, so "every label at the same x" is asserted by construction (every slot 40 wide) rather than directly; a `left` metric plus a two-selector comparison would make it literal. (3) Lazy loading is an attribute, not a behaviour we can assert: Chrome requested all 25 `flood` thumbs at render because its lazy margin covers the whole 1900px list on a tall viewport — recorded, not bounded. (4) The stub's first portraits were exactly the slot's 40 × 60 and **masked the `w-10` mutation**; they are 80 × 120 now, and the fixture's `README` says why — a fixture the size of the thing it tests is a fixture that cannot see it shrink.

---

## 12. Layout invariants — the geometry assertion harness (HOLODEX-349)

`web/geometry/` measures the running [stress fixture](../testdata/stressseed/README.md)
in a real browser and asserts layout invariants against it. It is the regression
mechanism for the HOLODEX-342 epic (spec [D6](specs/stress-fixture.md)) and the first
automated frontend coverage in this repo that exercises rendered geometry rather than
pure logic.

```bash
npm --prefix web exec -- playwright install chromium   # once per machine; `npm ci` does not
go run ./testdata/stressseed        # seed; writes data/stress/manifest.json
# start the `backend-stress`, `enrich-stub` and `web` launch profiles
npm --prefix web run geometry       # from the root; a failed preflight leaves you here
```

Four viewport widths (1440, 1024, 768 and a 375px `phone`), one cell each. There is no skin
axis: Cinémathèque is the only look (ADR-115, HOLODEX-476). (Before ADR-115 the matrix was
three skins × three widths: 765 checks over ~640 page loads in ~2½ min.) Exit 0 means every invariant holds; 2 means it could not run
(a prerequisite, including the server dying mid-run — §12.5). Full reference:
`web/geometry/README.md`.

### 12.1 What it asserts, and why not screenshots

Not screenshot diffing. **Measurable invariants at stable addresses**: `getBoundingClientRect`
plus computed style, at pages the seed manifest addresses by *coordinate* rather than by id.

The loop it exists to serve:

1. The owner looks at the fixture and describes a problem in plain language — *"media 902
   has twelve people and the headshots are unusably small."*
2. The agent resolves `902` through `data/stress/manifest.json`, measures the actual
   geometry at every width, and confirms the complaint.
3. The finding is written back as an assertion about **the property, not the page** — *any
   page where `people >= 10`* — which fails until fixed and keeps failing if it regresses.

Step 3 is the whole value. One entry in `web/geometry/assertions.mjs` covers the `people`
rungs at 10/25/50 *and* the `filmcast` rungs at 10/25/50 in every width cell, and picks up an 80-person rung the day one is added, unedited. A screenshot diff
would pin one page, need byte-stable images, and go red on every restyle. It is also the
only technique available: browser screenshots time out on Holodex (see §5), which is why
computed-style verification was already this repo's QA method.

### 12.2 When to add an assertion

**Add one when** a layout problem has been *observed* on the fixture and is *measurable* as
a number — a box too small, text overflowing its container, a page scrolling sideways, a
list rendering more rows than it should. Write the predicate against the axis that causes
it (`axes.video.people`, `axes.video.namespaces`, `dimension === 'text'`), never against an
id, and give it a `finds` sentence saying what breaking it looks like to a human.

**Do not add one when:**

- **A unit test is cheaper.** Pure logic — `density.svelte.ts`'s tier ladder,
  `cropGeometry.ts`, `filmsPeopleLayout.ts` — belongs in Vitest, where it runs in
  milliseconds with no server. Only assert in the browser what only a browser can answer.
- **Geometry cannot see it.** The `ratio`, `bright`, `black` and `alpha` image rungs
  produce frames that are aspect-locked by CSS, so the *box* measures correct however wrong
  the pixels are. Those rungs are for the owner's eye, and for the computed-style contrast
  method in §5 — not for this harness. Likewise colour, contrast and focus rings.
- **It needs a fixture shape the default run does not have.** An assertion that can only
  distinguish right from wrong at `-big` must carry a `requires` gate, or it will pass
  vacuously on a small fixture and report the bug as fixed.
- **The bound is a standard the project has not adopted.** State the intent, mark it
  `blockedBy` a ticket that puts the decision to the owner, and let the ruling settle it
  (HOLODEX-357 is the worked example).

### 12.3 Four failure modes it refuses to hide

Each of these is a way a green run can be a lie, and each is reported with its own status
rather than folded into "passed":

| status | meaning |
|---|---|
| `VOID` | The selector matched fewer elements than `atLeast` (default 1). "Every match is ≥40px" is trivially true of zero matches, so a renamed class would otherwise turn a real assertion green. **This fired on the harness's own first live run and was a genuine defect in it.** |
| `VOID` (at plan time) | The assertion's `when` selects no page in the fixture — the coordinate it asks for is gone, so its coverage evaporated silently. |
| `ERR` | Preflight or page preparation could not reach a measurable state. |
| `NEWS` | Every check under a `blockedBy` marker now passes: the bug is fixed and the marker is now the thing hiding the next regression. Decided over the whole assertion, never per page — while a bug is open most pages still pass — and only on a full-matrix run, since a `--skin`/`--width` slice can miss the cell the bug lives in. |

A `blockedBy` marker mutes a **failure** and nothing else. `VOID` is never muted: the
selector matching nothing is a statement about the harness, not about the filed bug, so an
open ticket is no reason to believe the assertion should have measured zero elements.

Preflight additionally refuses to measure the wrong server: it checks `/capabilities` for
`owner` and `films_enabled`, then fetches one seeded entity and compares its title to the
manifest. Every backend profile binds `:7800`, and a dev server started from a worktree
without its own `.claude/launch.json` will serve a *different* checkout without erroring.

### 12.4 Coverage and current state

The pure halves — manifest selection, verdict scoring, the vacuity guard, the `blockedBy`
reconciliation, report formatting and the assertion-table validator — are unit-tested under
`cd web && npm run test` (vitest, no browser, no server). The browser driver itself is
exercised only by running the harness.

**Assertions shipped** (`web/geometry/assertions.mjs`), and what the first full run found:

| assertion | state |
|---|---|
| `person-tiles-stay-legible` | **passes** — 36 checks. The ticket's own example; tiles are a fixed 80px. |
| `no-horizontal-page-overflow` | **passes** — 270 checks. HOLODEX-355 and HOLODEX-356 were the two halves; both fixed and the `blockedBy` marker retired. **Since HOLODEX-359** it also covers the `filmtext` and `categorytext` rungs, so the film and category fixes from PRs #314–#316 finally have a fixture that can reproduce them. That made 188 checks across the four width cells, all passing, `phone` included. |
| `overview-fits-the-rail` | **passes** — 72 checks (HOLODEX-363). Runs under the `visitor-view` preparation on the `text` rungs minus `empty`. Mutation-tested: without `wrap-anywhere` on `ExpandableText` it fails on `text/unbroken` at `lg` in every skin and nowhere else. |
| `field-overview-renders-once` | **passes** — 288 checks (HOLODEX-363). `count <= 1` on every video page; zero is a valid state. |
| `prose-chevron-only-when-clamped` · `prose-chevron-when-clamped` | **pass** — 60 and 8 checks (HOLODEX-359, guarding HOLODEX-361). The first counts ExpandableText chevrons under `#field-overview` / `#field-description` on every prose rung that fits five lines (video `text` and film `filmtext`, minus `empty` and `lorem`) and wants zero. A zero match is therefore its passing state, so it sets `atLeast: 0`, and the second assertion (`lorem`, `count >= 1`) is what proves the selector still matches. **Mutation-tested**: with `clamps` forced true in `ExpandableText`, all 15 phone checks fail. It costs ~3s a page, because `probe()` waits out its 3s selector timeout on a zero match. That wait is deliberate: it catches a chevron that only appears after `document.fonts.ready`. |
| `searched-list-scrolls-inside-its-cap` · `searched-list-holds-its-cap` · `enrich-dialog-content-fits-its-cap` · `candidates-list-survives-the-caption` · `enrich-picker-does-not-widen-the-page` | **pass** — 9 checks each (HOLODEX-372, closing the HOLODEX-369 gap). All five run under the `enrich-picker-open:flood` preparation on the one `enrich` rung with `namespaces === 0` (an un-enriched video is the property that keeps the provider's chip a picker rather than a Refresh). `holds-its-cap` is `height >= 96 and <= 96`, not a ceiling: **mutation-tested** — dropping `shrink-0` from the `<ol>` (the HOLODEX-369 fix) lands it at 46–68px on every cell, which a `<= 96` bound waves through; dropping `max-h-24` as well does the same. The other four are the handoff's stressed-state row verbatim. |
| `collapsed-detail-row-costs-one-line` | **pass** — 9 checks (F61, HOLODEX-380). Rides `enrich-picker-open:flood` unchanged: `flood`'s labels are distinct, so every row carries a `details` toggle and starts collapsed. `height >= 76 and <= 76` on `#enrich-opt-2` (**re-based 2026-09-17, F64**: the 60px thumbnail slot makes 76 a floor too, so the bound is an equality; **since HOLODEX-414** the slot is an explicit `h-15`, so this row also catches the slot losing its height — mutation-tested, see the slot-width row) — the ceiling is label (20) + disambiguation (16) + the toggle's line (16 + `py-1` = 24) + `py-2` (16); the `py-1` regression is no longer visible from the row (a 52px text stack still sits beside a 60px slot) and moved to `collapsed-detail-text-block-costs-one-line`. **Mutation-tested both ways**: dropping `py-1` lands the row at 68 in all nine cells; replacing the `flex items-baseline` actions line with a bare `<div>` (the first cut's inline-block-on-the-baseline defect) lands it at 77. Skin-safe because Tailwind's line-heights and paddings are fixed px and the live run measured 76.0 in all three skins. (First landed as [60, 68] before the §4.6 ruling added `py-1`; the bound moved with it, as the invariant said it would.) The open-row invariants (lines in flow inside the scroller, no clipping at 25 × 8 lines) were measured live and are **not** asserted — they would need a preparation that opens toggles, and the in-flow `<ul>` inside the `<li>` has nothing to float (§12.2: not worth a harness change). |
| `collapsed-detail-text-block-costs-one-line` | **pass** — 9 checks (F64, HOLODEX-406, guarding F61's rule). Same prepared state; `height >= 60 and <= 60` on `#enrich-opt-2 > div.min-w-0`, the text block the slot sits beside: label (20) + disambiguation (16) + the toggle's line (24). **Mutation-tested**: dropping the toggle's `py-1` lands it at 52 and this fails while the row assertion (76) passes — exactly the blind spot the split exists for; the bare-`<div>` actions line lands it at 61. |
| `candidate-slot-is-108-wide-on-every-row` | **pass** — 9 checks (F64, HOLODEX-406; **re-keyed 2026-09-18, HOLODEX-414**: the stressed picker opens on a video page, whose slot is the `landscape` kind, `w-27` = 108). Same prepared state; `applies: each`, `atLeast: 25`; `width >= 108 and <= 108` on `[role="listbox"] > li > div[aria-hidden="true"]` — every candidate row's thumbnail slot. This is the handoff's x-offset parity asserted by construction: the `<li>` is `flex items-start gap-3`, so text x = slot width + 12 on every row. **Mutation-tested 2026-09-18**: dropping `w-27` from `SLOT_CLASS.landscape` fails all 9 (the box takes the stub's 80-wide portrait); dropping `h-15` instead passes here but fails `collapsed-detail-row-costs-one-line` on all 9 (the `h-full` image takes its intrinsic height at 108 wide and the row balloons) — the pair covers both axes, which is why the slot is an explicit width/height pair and not an aspect class. The person/film (40) and studio (120) widths are outside the matrix (no stressed picker on those pages); verified live against the stub per the HOLODEX-414 QA checklist §3. |
| `person-card-no-page-overflow` · `person-card-inside-gutter` | **pass** — 6 checks each in the `cinematheque` cells (HOLODEX-439, F68 R3/RD10; the other two skins error on the HOLODEX-460 skin-pin break, like every rung). Both run under `person-card-open` on the `people >= 25` media pages: the right-most tile's 288px card needs a clamp at every width (`translateX` −170 / −159.3 / −112 at wide / lg / narrow) and lands at exactly 16px. **Film pages were rejected as hosts** — a film's Cast grid ends 40px+ short of the clamp zone at every cell, so the rungs would have passed with the clamp deleted. **Mutation-tested**: `placeCard` returning `shiftX: 0` fails all 12 (page overflow 96px at `wide`; gutter −154 / −143.3 / −96). `gutterRight` (viewport right edge minus the element's right edge) is a new probe metric for this. |
| `tag-chips-stay-tappable` | **passes** — 8 checks (HOLODEX-357 adopted the 24px target, `docs/design/theming.md` "Target size"). The owner tag link now carries the chip's padding and measures 28px; the marker is retired. Still measures the inner `<a>`, so padding drifting back onto the wrapper fails it. |
| `source-chips-stay-tappable` | **passes** — 4 checks (HOLODEX-357). The `text-xs` source chips take `min-h-6` and measure 24px; the marker is retired. |
| `people-list-does-not-render-everything` | **passes** — 4 checks on a `-big` seed (HOLODEX-354, fixed by F80 paging, §32); skipped otherwise. The selector became `main ul > li` with `min: 1`, because the old `li.scroll-mt-16` matched nothing once rows lost that class, and an empty match passed a bare `max`. |

**The matrix is now three widths** — `wide` 1440, `lg` 1024, `narrow` 768 — and the
`PREPARATIONS` registry has a third kind of step: `visitor-view` flips the header switch
off for one load, because the context pins owner view and anything that renders *only*
for a visitor was invisible to every assertion. Both were forced by HOLODEX-363: the
overview moved into the rail, its visitor render clipped a 62-character token by 34px,
and the clip existed only between 1024 and ~1090 — `wide` has a 570px rail and `narrow`
is one column, so an assertion written against the old matrix passed with the fix
removed. The cell is the `lg` breakpoint edge (the narrowest two-column layout), not an
arbitrary number, and HOLODEX-359's phone-width cell goes on top of it. Full run is now
630 page loads across 9 cells, ~2½–3 minutes (729 checks, 27 known-open, 1 skipped as of
HOLODEX-372).

**The `PREPARATIONS` registry has a fourth kind of step** (HOLODEX-372): `enrich-picker-open:<provider>`
opens a dialog rather than a fold — clicks the provider's Enrich chip, types `stress` (the word the
enrich stub's `searchedFor` keys its ten-entry `searched[]` cascade on), and expands `+9 more`.
It is what made the caption's stressed state measurable at all; the stub is the fixture's
provider registry, so the cascade is the same on every machine.

**A fifth kind is a hover** (HOLODEX-439): `person-card-open` dispatches `pointerenter` on the
right-most `li.curation-chip [data-hover-chip]` and waits for the *loaded* card (its Videos
link), past the 250 ms hover-intent delay and the `/card` round trip. It dispatches the event
rather than moving the mouse, because a real hover also lifts the tile, and it does not focus
the link, because keyboard focus opening needs `document.hasFocus()`.

Three bugs were found on the first full run, none previously known — which is the outcome
the epic asked for (*"if it finds zero unknown bugs, the fixture is not adversarial
enough"*). The largest, HOLODEX-355, was structural rather than text-driven: `@utility
stage-grid` applied its `minmax(0, …)` guard only inside `@media (width >= lg)`, so below
`lg` the implicit `auto` column took the item's min-content — 1184px inside a 720px
container — and every media and film detail page scrolled sideways by 440px at 768px. The
utility's own comment already documented that exact failure mode for the two-column case.
**Fixed** by declaring the guard on the base track as well; `blockedBy` narrowed to
HOLODEX-356 accordingly. Keep this section in step with `assertions.mjs` — a marker that
outlives its bug is the one thing §12.3's `NEWS` status exists to catch, and a table that
outlives its marker is the same failure one level up.

### 12.5 Standing gaps

- **Not in CI.** The harness needs a seeded fixture and two running servers, so it is a
  local, deliberate run. Wiring it into CI would need the seed and both profiles
  orchestrated in the workflow; not attempted.
- **The monogram slot and any cross-row parity are outside the matrix** (F64, HOLODEX-406). `enrich-picker-open:flood` pictures every row, so the slot assertions see only the `<img>` branch; the monogram branch (absent key, 404, stripped foreign host) lives on the `twins` persona and was measured live in three skins (40 × 60 on all eight rows, label x identical). Opening `twins` in the harness is one preparation argument away, but its eight auto-expanded rows would need their own bounds. Separately, the harness bounds one metric on one selector — "row A's label x equals row B's" is asserted by construction (every slot 40 wide), not measured; a `left` metric and a two-selector comparison would close that.
- **One assertion is unexercised at default fixture size.**
  `people-list-does-not-render-everything` is `requires`-gated to a `-big` seed and skips
  otherwise, so a routine run does not guard F80's paging. The runner reads the default
  `data/stress` manifest; a separately seeded dir needs `--manifest <dir>/manifest.json`.
- **Playwright is now a `web/` devDependency**, which partially closes the standing "the
  Playwright E2E suite — covered manually for Phase 1; to be automated" gap in §0: the
  browser tooling now exists, but the ~10 E2E *flows* in §6 remain unautomated. This
  harness measures layout on pages; it does not drive user journeys.
- **The image dimensions have no assertion at all**, deliberately — see §12.2.
- **The `web` dev server needs Node ≥ 24.16.0 on Windows** (HOLODEX-381). The "full matrix
  crashes Vite" gap recorded on 2026-09-13 was not the harness and not Vite: Node 24.0–24.15
  bundle libuv 1.51.0, whose Windows TCP-connect path calls `RtlGetVersion()` on an
  uninitialised `OSVERSIONINFOW` and overruns the `/GS` stack cookie at random
  ([libuv#5106](https://github.com/libuv/libuv/issues/5106), fixed in Node 24.16.0 via
  [nodejs/node#62561](https://github.com/nodejs/node/pull/62561)) — a silent `0xC0000409`
  fastfail. The dev proxy opens one outbound connection per `/api` request, so ~640 page loads
  hit it reliably (reproduced 4/4, after 150, 150, 208 and 487 loads — anywhere in the run;
  ran clean under a debugger, whose slowdown changes the timing) while `--only` runs do not.
  The runner now stops at the first refused connection and exits 2 naming this, instead of
  reporting the remaining matrix as ~600 `error` rows. Confirmed 2026-09-14 on Node 24.19.0
  (libuv 1.52.1): the full matrix completed, 738 passed / 0 errored, exit 0 — the harness's
  first green full run.

## 13. Instance skin and custom palette (F67, ADR-102) — retired by ADR-115

**Retired 2026-09-28 (HOLODEX-476, [ADR-115](architecture/archive/ADR-115-cinematheque-only-skin.md),
[spec F67 R17–R23](specs/instance-skin.md)).** Cinémathèque is the only look, and nothing chooses
it. The code these tests covered is deleted, and the tests went with it:
- `internal/theme` and its R11 gate `TestDeriveMatchesCinematheque` (ΔE\*ab ≤ 2) plus the R12
  contrast and `Parse` tests
- `internal/api/theme_test.go` (`PUT /admin/theme` and `/capabilities.theme`)
- the SPA's `theme.test.ts` (paint cache, `select()`, inline primaries)
- the Appearance-card agent checks and the manual CSS ↔ Go cross-check

The §13 standing gaps (the unautomated cross-check, and no derivation test for other bases) are
closed by deletion. What is asserted now is that nothing depends on the retired machinery, and
that leftover state from before ADR-115 is harmless:

**Unit — Go**
- `internal/api` `TestThemeRetired` (R17): `/capabilities` carries no `theme`, and
  `PUT /admin/theme` returns 404/405 and writes no `theme.active` row.
- `internal/api` `TestServePersonImage` (R21): a stale `?skin=broadcast` placeholder URL returns
  200 with the same bytes as the bare URL.
- `internal/personimage` `TestPlaceholderResolution` (R21): the placeholder carries the four
  Cinémathèque tokens it mirrors from `app.css` and never a `var(--…)`.
- `internal/config` `TestLoadIgnoresRetiredThemeBlock` (R18): a `holodex.yaml` that still has a
  `theme.custom` block loads, and the keys around it still apply. This guards against strict
  decoding being turned on later.
- `internal/repo` `TestSettingsRoundTrip`: the `settings` store survives for ADR-112, with
  neutral fixture keys.

**Unit — SPA**
- `api.test.ts`: person-image URLs carry only `?v=`, never `?skin=` (R21).
- `halo.test.ts`: `PALETTE_MODE` is `dark` — the studio halo's mode is fixed, since only a custom
  palette could ever be light (HOLODEX-482 tracks collapsing the per-mode storage).

**Agent (live, HOLODEX-476)** — R19's "renders unchanged" is a computed-style baseline diff. Before
the CSS change, snapshot the browse grid's tokens, `.app-atmosphere::after` (grain + vignette),
the first `.video-frame::before/::after` (9px letterbox bars), `.skin-title` typography and body
font. Repeat after, and require zero differences. Also check: `<html>` has no `data-theme`,
`data-mode` or inline style; only Fraunces and Archivo load; `/owner/appearance` is a 404; the
owner tab bar wraps with no horizontal scroll at 375px.

**Standing gap**
- The person-image `?skin=` removal was not exercised on a live person page (the AMV testbed has
  no people). It is covered by the unit tests above.

## 14. Video playlists (F69, ADR-104)

A playlist is a **container, not an entity** — no baseline, no enrichment, no decisions — with
membership + a sort, two producers (*Add to playlist* and *Save as playlist* = a server-side
snapshot of the browse filter), and a next-up strip riding a `<video>` that outlives the item
([spec](specs/video-playlists.md), [handoff](design/video-playlists-handoff.md)). The two
invariants the tests exist to hold: **a private playlist is indistinguishable from a missing
one to a visitor**, and **a snapshot equals the browse list it was taken from**. What is
asserted where:

**Unit — Go**
- `internal/repo`: `TestValidSortMatchesOrderBy` — every `sort` value the API accepts has an
  `ORDER BY` clause, and vice-versa, so a new browse sort cannot silently fall through to the
  default on a playlist read. Ordering itself is proved through the handlers (below) rather than
  a second repo fixture.
- `internal/api` (`TestPlaylistEndpoints`, one server, one walk): no token → create 401 while a
  visitor's empty list is 200 `[]`; a blank name and an unknown `sort` / `visibility` → 400; create defaults to `added_desc` + `private` and carries a `playlist:…` ref; the ref
  handle is accepted where an id is and a wrong-kind ref is 400; **visitor + private → 404,
  byte-for-byte the unknown-id 404**, owner → 200; add is idempotent (`item_count` stays 1),
  unknown video 404, remove of a non-member 404, visitor add/PATCH/DELETE 401; `added_desc`
  is newest-first and `manual` is insertion order; items carry the browse tile shape (ref +
  title); the media detail's `playlists` is visibility-filtered (owner sees 1, visitor 0 for a
  private list, P0-7); **trash seam** — a trashed member vanishes from `items` and
  `item_count` and returns on restore, without touching membership; flipping to public makes
  it appear in the visitor list, open for a visitor, and count in `capabilities.public_playlists`
  (0 → 1); delete → 204, subsequent GET 404, membership cascades, **the videos are untouched**.
- `internal/api` (`TestPlaylistSnapshot`, ADR-104 D3): for each browse sort, a `from_query`
  create has the browse `total` as `item_count` and the browse order as `items`; the client's
  paging is ignored (whole result, not one page); no filter = the whole browse-visible library;
  an explicit body `sort` wins over the filter's; `random` snapshots as `manual` in the order the
  seed produced on screen; a `random` playlist read without a seed gets one minted and echoed,
  and the echoed seed — which the SPA carries back as a JSON number — is ≤ 2^53 and reproduces
  the same order when sent back.

**Unit — SPA**
- `playlistContext.test.ts` (pure, the `?playlist=` contract): `parsePlaylistParam` reads the
  id and an optional seed and is `null` outside a context or on a malformed id/seed;
  `playlistHref` keeps the context and includes the seed only when present; `neighbours` walks
  both directions, has no previous on the first item and no next on the last, and reports a
  non-member (stale link, removed item) as index −1 with no neighbours; the **play intent** is
  consumed once and only by the video it names, is cleared by any other outcome so a stale
  intent never fires later, and is empty on a fresh load — **a reload or shared link never
  autoplays**.
- `routes/media/[id]/playerElement.test.ts` (source-shape assertion, ADR-104 D4): the page
  renders exactly one `<video>`, and it sits outside every `{#if}` / `{#each}` / `{#key}` block.
  This is the static half of the element-identity guarantee — cheap, runs in `npm run test`,
  and fails the moment someone wraps the player in a loading gate again (the f1491ae refactor
  is what it protects).

**Agent (live, handoff QA 1–8)** — `[smoke]` 1–4: `/playlists` rows + chips for owner, rows
only for a visitor with ≥ 1 public playlist (and the nav item hidden at 0 — `capabilities`
drives it); `/playlists/[id]` visitor + private → the standard not-found page; *Play all* lands
on `/media/{first}?playlist=…` with the strip at `1 of N`; reload that URL → strip present,
**no autoplay**. `[agent]` 5–8: three skins × panels 1, 2, 3, 5 (chip / segment / strip
contrast, the hover `×`, the solid current tile); the picker with 40 playlists scrolls with
*New playlist* pinned; a long name truncates in the row card, picker row and strip; and the
dynamic half of element identity — `document.querySelector('video')` is the same object
before and after `Next ›` (mute it first, per the browser-test rule).

**Human (handoff QA 9–11)** — PiP opened on item *n* still open and showing *n+1* after
`ended` (Chrome); ⏮ ⏭ in the PiP window and OS media keys driving them (Media Session
handlers); Safari's unmuted `play()` after the hand-off (spec OQ2 — the one browser policy
a test cannot settle).

**Standing gaps**
- The Svelte surfaces (`PlaylistPicker`, `NextUpStrip`, `/playlists`, `/playlists/[id]`,
  *Save as playlist*) have no component tests — the same posture as the rest of §5. The
  `?playlist=` contract and the snapshot/order logic they render are what carry the
  assertions; the pages are covered by the live checklist.
- `api.ts`'s playlist calls are not in `api.test.ts`'s `redirect:'manual'` case; they use the
  shared authed helper, so the existing test is the guard, but a per-call assertion would catch
  a future bespoke `fetch`.
- Element identity across `Next ›` is asserted statically (source shape) and live (agent probe)
  but not in CI — the §12 harness has no route-transition step. Same standing gap as §12.5.
- `PlaylistsForVideo` and `CountPublicPlaylists` are proved only through the handler walk; a
  direct repo test would isolate a visibility-filter regression from a handler one.


## 15. Provider sidecar container (HOLODEX-448, ADR-105)

The TMDB sidecar ships on `gcr.io/distroless/static-debian12:debug-nonroot` and its Docker
HEALTHCHECK is the binary's own `-healthcheck` flag rather than `wget`. Two things can now
silently break that nothing else would catch: **a probe that disagrees with the server about the
port** (the container reports unhealthy while serving correctly, and an operator's
`depends_on: service_healthy` blocks Holodex from starting), and **a runtime base with no usable
CA bundle** (every TMDB call fails `x509` at runtime, not at build). What is asserted where:

**Unit — Go (`providers/tmdb/main_test.go`)**
- `TestResolvePort` — the flag → `PORT` → `9100` precedence, all four combinations. This is the
  one place the server bind and the probe agree (ADR-105 D1); re-deriving it at either call site
  is what the test exists to prevent.
- `TestRunHealthcheck` — both directions, because both are failures: a 200 exits 0, a 503 exits 1
  (a sidecar that boots but cannot serve must not stay in rotation), and no listener exits 1
  rather than hanging. It also asserts the probe requests **`/healthz` specifically** — any
  200-returning path would otherwise pass. Mutation-checked: forcing `runHealthcheck` to always
  return 0 fails the 503 case.

**Container — manual, per base-image change (`docs/specs/qa-tmdb-provider.md` §4)**
These cannot run in unit tests; they are the reason §4 exists and must be re-run whenever the
runtime base moves:
- uid is `65532(nonroot)`, not root.
- `docker inspect … .State.Health.Status` reaches `healthy` on its own — the end-to-end proof
  that the image's HEALTHCHECK invocation, not just the flag, works.
- **A live outbound TLS call to TMDB succeeds.** The bar is an *application-layer* rejection:
  with a deliberately invalid token the log must read `TMDB /3/search/movie returned 401`. An
  `x509` error in that slot means the CA bundle is missing or stale — ADR-105's stated risk, and
  the one failure a `/healthz` 200 would happily hide.

### 15.1 Standing gaps

- **No CI test covers the container at all.** Everything in the §4 list is manual. Trivy runs in
  `provider-tmdb.yml`, but nothing asserts nonroot, health transition, or outbound TLS — a base
  swap that broke any of them would reach `edge` and be caught only by a human running §4.
- **The CA bundle is proved by one call to one host.** A bundle missing an intermediate that only
  some TMDB image CDN presents would pass the `/resolve` check and fail on asset download.
- **The probe's port precedence is unit-tested, but the HEALTHCHECK cannot see a `-port` passed
  as a container argument** — it falls back to `PORT`, then 9100. Reviewed and accepted (not
  fixable from a build-time `CMD`); there is no test because there is no behaviour to pin.
- **Multi-arch is asserted by inspection, not execution.** The base publishes amd64 + arm64 and
  CI builds both, but the arm64 image is never run — the nonroot uid and CA bundle are verified
  on amd64 only.


## 16. Duplicates pair evidence — the compare panel (F70, HOLODEX-451)

A flagged **person** pair in `/owner/duplicates` expands in place into a two-column evidence
panel ([spec](specs/duplicates-pair-evidence.md),
[handoff](design/duplicates-pair-evidence-handoff.md)). No new endpoint, no migration, no Go
code: the panel composes `GET /people/{id}/card` (F68) and `GET /people/{id}/images` (F26). So
everything worth asserting is in the SPA, and **the two invariants the tests exist to hold are
both about what the panel is forbidden to do**: it never adjudicates (RD3/RD4 — it reports who
said what and stops), and it never owns a verdict (P0-4/P0-5 — the footer repeats the *row's*
snippet, so a failure inside the panel cannot disable the action the owner came for).

The build session's hand QA found three defects the design could not have — two of them only at
a specific viewport, one only in the network log. Those three are the reason this section exists,
and each is now pinned somewhere that runs without a browser. What is asserted where:

**Unit — SPA (pure, `npm run test`)**

- `components/duplicates/queue.test.ts` — the queue's own rules, extracted from the page and the
  row so they are testable at all:
  - **id agreement.** The `{#each}` key, `aria-controls`, the disclosure's `id` and all three
    focus landing spots derive from one `pairKey`. Three files needed the same string and each
    spelled it itself; a fourth spelling points `aria-controls` at a panel that never renders and
    makes every rung of the focus ladder miss.
  - **`showsComparePanel` is person-only** (RD10), and `labelPlacement` is gated on *that*, not
    on "a panel happens to exist". This is the OQ3 trap written down: moving the match-kind label
    into the panel without the type gate silently deletes it from studio/tag/film rows, which
    have no panel to move it to — and a studio pair then shows two unalike names with nothing
    explaining why the detector fired. Asserted in both directions, for every kind.
  - **`focusLandingIds` — the three-rung ladder** (P0-6). The row is removed by an unanimated
    `pairs.filter()`, so focus lands on `<body>` unless it is moved. The third rung is the one
    hand QA found: **a group heading dies with its own group**, so the last pair in a group has
    no heading to land on and needs the queue container, which always survives and is what holds
    "No possible duplicates." A non-person group is never offered a disclosure, because those
    rows have none.
- `components/person/personImages.test.ts` — **P0-5, asserted against requests rather than
  against the client.** `fetch` is stubbed, not `api`, because the criterion is *"reopening
  issues no second request"*: mocking `api.getPersonImages` would pin a call count and miss a
  bespoke `fetch` added later. One request per person per session, one shared flight when both
  panels ask at once, separate entries for the two sides of a pair, and **a failure is not
  cached** so a failed side's Retry re-requests. The module exists because the hand QA's network
  log showed `/images` re-fetched on every reopen while `/card` was fetched once — F68's cache
  covered only half the payload, and the design's build checklist could not have caught it.
  `stripGallery` covers P0-3: the headshot excluded (slot 1 already serves it), capped at four,
  in the order the API returned, and **empty for a person with one image or none** — the strip
  reserves nothing, because five empty wells claim five images the person may not have.
- `components/duplicates/verdictOwnership.test.ts` — a **source-shape** assertion, the same
  vehicle `routes/media/[id]/playerElement.test.ts` uses for element identity and for the same
  reason: the guarantee is structural and this repo has no component-test harness (§5). The
  panel renders `{@render verdicts()}` and carries no `Keep separate` / `Merge` control and no
  `mergeEntities` / `dismissDuplicate` call of its own; the row defines the snippet exactly once
  and hands that same one to the panel, inside the `{#if open}` gate. That single fact is what
  makes three criteria true and *unbreakable* rather than merely currently-true — the collapsed
  row and the open panel cannot disagree about `busy` or about which verdict carries the accent;
  a per-side fetch failure cannot disable a verdict, because the verdicts are not the panel's to
  disable; and Merge stays two-step, since `choosing` is the row's state. The same file pins the
  **emphasis swap** (RD7): Keep separate takes `btn-row btn-pill btn-accent`, Merge takes
  `btn-row btn-ghost px-2`, and Merge is never `.btn-quiet` — `app.css` documents that class as
  "a UI-only toggle with no side effect", and Merge is the least reversible action on the page.

Every rule above was **mutation-checked** (2026-09-23) — a rule that cannot fail is not pinned.
Each of these breaks the suite: `labelPlacement` ignoring entity type; `focusLandingIds` dropping
the queue rung; `stripGallery` keeping the headshot; `loadPersonImages` dropping its cache; the
panel inlining its own Keep-separate button; the emphasis swap reverted so Merge takes the accent
back; and Merge demoted to `.btn-quiet`.

A note on the source-shape file, because that style of test earns its keep only if it stays
narrow: it asserts **structure**, never markup. The verdict-class assertions match whole
`<button>…</button>` elements rather than scanning a tag's attributes, both because an inline
arrow handler contains `=>` (a `[^>]*` attribute scan stops inside the attribute) and because a
formatter reordering `class` and `onclick` changes nothing the owner can see. A test that goes
red on a non-regression gets weakened rather than fixed, and then the real assertion is gone.

**Agent / human (live, three skins)** — the browser-only half, re-run against a seeded two-pair
fixture (one `alias` pair, one `mixed`; six images on one side to prove the cap, a bare side for
the placeholder path):

1. `[agent]` **The `sm:flex-nowrap` boundary.** At ≥ 640 px a person row is a single ~40 px line
   with both verdicts on it and long names truncating; below 640 px the block wraps to a taller,
   readable row instead of crushing both names to ellipses. Measured at 375 / 660 / 866 px. This
   is the defect the mockup laundered past sign-off, and the one **no unit test can see** — see
   the gap below.
2. `[agent]` Two columns of equal width, stacked at 375 px with each border intact and no
   horizontal page scroll; frames exactly 44 × 44.
3. `[agent]` A forced per-side failure shows one broken column with its own Retry while **all six
   verdict buttons stay enabled**, and Retry recovers. (The static assertion above proves the
   panel *cannot* disable them; this proves the failure path renders.)
4. `[agent]` Escape collapses the open panel and returns focus to its own disclosure; opening a
   second disclosure collapses the first (RD12).
5. `[agent]` Resolving a row lands focus on the next row's disclosure, then the group heading,
   then `#dup-queue` — the third case reachable only by resolving the last pair in a group.
6. `[human]` Three skins: radius 0 in Broadcast/Brutalist, the scanline landing on ten 44 px
   frames in Broadcast only, `--surface-2` reading as a recess in each.

### 16.1 Standing gaps

- **The row-height invariant has no CI home, and it is the one the epic was re-designed around.**
  It is exactly §12.2's "observed on the fixture and measurable as a number", and the geometry
  harness already runs as owner (ADR-030), so `/owner/duplicates?type=person` is reachable. What
  blocks it is the **fixture**: `stressseed` seeds no deliberate near-miss person pair, and the
  pairs `FlagNearMiss` happens to file from the name palette are incidental and unaddressed by
  the manifest — an assertion written against them would pass vacuously on a reseed that stopped
  producing one. Filed as
  **[HOLODEX-456](https://whoiskevinrich.atlassian.net/browse/HOLODEX-456)**: seed a
  deterministic pair (a long-name rung, since the
  invariant is about truncation), then add a `urls:`-addressed assertion bounding the row's height
  at the two wider viewports. Until it lands, checklist item 1 above is the only guard, and it is
  manual.
- **The panel's own components have no component tests** — `DuplicateComparePanel` and
  `DuplicatePairRow` are covered by extracted logic, a source-shape assertion and the live
  checklist, never by rendering. Same posture as the rest of §5; the source-shape file is the
  compensating control and is deliberately narrow, because that style of test goes brittle the
  moment it starts asserting markup rather than structure.
- **"Each column is the F68 hover card laid flat" is a claim no test holds.** The panel
  re-implements `PersonHoverCard`'s meta rule (age XOR `†age_at_death`, the count always, films
  only when > 0) rather than importing it, so the two can drift — a fix to the card's
  absent-is-absent handling would not reach the panel. The honest fix is to extract that rule the
  way `personImages.ts` was extracted; it was left alone here because the epic's scope is the
  panel, not a refactor of F68.
- **P1-0 co-appearance, P1-1 attributed provider facts and P1-2 nationality normalization are
  unbuilt**, so RD4's "never adjudicate" is currently held by there being nothing to adjudicate
  *with*. When P1-1 lands it needs its own assertion that a cross-provider disagreement renders
  as two attributed rows and never as a conflict chip — the probe's `Nepal` /
  `Federal Democratic Republic of Nepal` case is the fixture for it.
- **The image cache has no invalidation hook.** `personImages.ts` mirrors `loadPersonCard`'s
  contract but without an `invalidate*` counterpart, because this page never mutates images. A
  surface that *does* — the gallery editor — would show a stale set if it adopted the module.
  Logged and accepted during `/code-review high` rather than solved speculatively.

### 16.2 Lanes, the studio panel and Show as — backend (HOLODEX-598)

The 598 revision of the [spec](specs/duplicates-pair-evidence.md) (P0-8, P0-10, P0-11, OQ5–OQ7)
needs Go code, unlike the person panel above. Four pieces, each pinned by a Go test. The SPA half
is §16.3.

| Piece | Test | What it holds |
|---|---|---|
| **Planner statistics at boot** (OQ5) | `internal/db/optimize_test.go` `TestOpenAnalyzesTables` | `db.Open` leaves `sqlite_stat1` rows for a table that has rows but was never analyzed. The fixture deletes the statistics the first `Open` wrote, then adds 500 videos, which is how every pre-598 library looks. Without statistics the review queue's per-side video count is driven from the near-total `videos.active` index. On a synthetic 20k-video, 1.8k-pair copy the whole-page read took 23–43 s without statistics and 0.11–0.18 s with them. |
| **One lane, paged in SQL** (P0-8) | `internal/repo/review_lanes_test.go` `TestReviewPairsLane` | Two pages of one type, read in SQL, concatenate to exactly that type's slice of the whole list, in the same order. Video counts are taken for the page alone. Ties sort by id, so pages never overlap. The lane count agrees with the list once a pair goes stale (rename, then delete the old spelling), because the count and the page share one `FROM … WHERE`. Every named type has a count, including 0. |
| **Lane counts on both lists** (P0-8) | `internal/api/owner_queue_paging_test.go` `TestDuplicatesPagingByType` | `counts` carries all five lanes (`person`, `studio`, `tag`, `film`, `video`) with 0s, on `?type=` reads and on `/owner/duplicates/videos`. A verdict in any lane therefore refreshes every tab from that lane's own re-read. |
| **Studio name sources** (P0-10, OQ6, OQ7) | `internal/api/duplicates_studio_test.go` `TestStudioEvidence` | Five videos split across the file tags and `provider-1`, with one video where the file tags win against the provider's other spelling. A source counts only when its own value names *this* studio. One video counts toward both sources. Sources sort by most videos first. The posters are one per source, then the newest, each captioned by the source that **won** that video. Owner aliases carry no `source`. `external_links` is `[]`, not null. The read is owner-gated (401) and a missing studio gets 404. |
| **Show as** (P0-11, RD14) | `internal/api/studio_show_as_test.go` `TestStudioMergeShowAs` | `show_as: "merged"` keeps the survivor's id, gives it the merged spelling, keeps its former name and the merged studio's alias as aliases, and moves every video. It rewrites the Studio tag on all linked videos, the moved ones included, as a rename does. A bad `show_as`, and `show_as` on a tag, are 400 and merge nothing. The fixture's videos are Matroska, because writeback skips a container it cannot write. Without that, the writeback assertions pass on zero jobs. |

**Measured, not asserted.** The scaled copy is synthetic (generated names only). It also put a
5,000-video studio's evidence at about 0.18 s and a lane read over HTTP at 0.11–0.15 s. The live
library's baseline is the owner's to take (spec OQ5) with the anonymized script in the epic's
notes. No CI test bounds a timing, because a timing test on a shared runner only measures the
runner.

**Mutation checks** (2026-10-27): each broke its test.
- `Open` without the `optimize` call broke `TestOpenAnalyzesTables`.
- `ReviewPairCounts` counting the raw queue instead of `reviewPairsFrom` broke `TestReviewPairsLane`, at the stale-pair count.
- `studioPosterPicks` skipping its one-per-source pass broke `TestStudioEvidence`.

#### 16.2.1 Standing gaps

- **No test proves that a failed Show-as rename rolls the merge back.** For a studio the rename
  cannot fail once the merge has run, because the merged name's only holder is gone. Injecting a
  failure would need a test-only hook. The guarantee rests on the single transaction in
  `mergeEntities`, and the API refuses `show_as` for films, whose composite key could collide.
- **A studio inherited from a film is not seen by the evidence read.** The read loads only the
  studio field's own file keys and provider keys. A scene whose studio comes from its film shows
  another winner, or none, on its poster caption. This is rare enough to leave until the panel
  shows it.
- **Statistics refresh only at boot.** A fresh install whose first scan adds thousands of videos
  runs without statistics until its next restart. An established library is analyzed at every
  boot.

### 16.3 Lanes, the studio panel and Show as — frontend (HOLODEX-598)

There is still no component harness (§5), so the rules the page, row and panels share live in
`queue.ts` and are unit-tested there, and the structural guarantees are pinned statically in
`verdictOwnership.test.ts`, as for the person panel.

| Piece | Test | What it holds |
|---|---|---|
| **Lanes** (P0-8) | `duplicates/queue.test.ts` `lanes` | The tab order is fixed (Videos, People, Studios, Tags, Films). With no `?type=` the page opens on the first lane with pairs, and on Videos when all are 0. `?type=` accepts exactly the five lanes. Tab and tabpanel ids derive from the lane. |
| **Comparable kinds** (RD10, P0-9) | `queue.test.ts` `showsComparePanel`, `labelPlacement`, `focusLandingIds` | Person **and** studio pairs get the panel, the label in the panel, a profile link and a next-row disclosure rung. Tag and film rows keep the label in the row and land focus on the lane's tabpanel, which replaced the group heading. |
| **Studio sources in words** (P0-10) | `queue.test.ts` `sourceLabel` | `file` reads "File tags", `manual` reads "you", and a provider uses its own link label, else its namespace. |
| **Verdict ownership, both panels** (P0-4, P0-5) | `verdictOwnership.test.ts`, `describe.each` over `DuplicateComparePanel` and `DuplicateStudioPanel` | Each renders the row's `verdicts` in the footer and the row's `mergeInto(ref, other)` once per column, and has no verdict or resolving call of its own. |
| **Verdict grammar** (C2, C5, RD7) | `verdictOwnership.test.ts` `DuplicatePairRow` | Tag and film rows keep the accent Keep separate and the ghost two-step Merge. A comparable row offers only the ghost Keep separate. Merge into this one is the accent pill, named "Merge {other} into {keep}", and only opens the confirm. |
| **Show as** (P0-11) | `verdictOwnership.test.ts` `sends the Show as pick on a studio merge only` | The confirm's radio group is a native `fieldset`, and its pick reaches the merge call for a studio only. |

**Mutation checks** (2026-10-27): each broke its test.
- `showsComparePanel` back to person-only.
- `defaultLane` falling back to People instead of Videos.
- The studio merge dropping the Show as pick.
- `DuplicateStudioPanel` swapping `mergeInto`'s arguments, which would merge the wrong way.

**QA, not asserted** (stress fixture plus seeded pairs, 2026-10-27). One request makes the first
lane usable (the Videos read, which carries every count). A collapsed lane issues no card, image
or evidence request. Expanding issues the side reads, and strip images load lazily. A person merge
and a studio Merge and rename both resolved, dropped the tab count, and moved focus to the next
disclosure. The survivor took the other spelling and kept its own as an alias. At 375 px nothing
scrolls the page sideways.

#### 16.3.1 Standing gaps

- **No test drives the page's lane switching, `replaceState` or the re-read after a verdict.**
  Those need a component harness. They are covered by the QA pass above only.
- **The person confirm's "films" clause reads the cached card.** If the card is not cached it
  arrives a moment after the dialog opens, and until then the clause is absent.

## 17. Duplicates by shared provider external id (F71, HOLODEX-452, ADR-107)

Two entities of one kind carrying the same provider external id is the strongest positive
merge evidence the system has, and until F71 nothing could see it
([spec](specs/duplicates-shared-external-id.md),
[ADR-107](architecture/archive/ADR-107-shared-external-id-duplicate-detection.md)). Unlike §16 this is
almost entirely **backend**: a data-only migration, a write-time guard, an every-boot sweep,
one sort branch, and a chip whose logic is four lines.

What the tests exist to hold is one rule, stated three ways:

> **It queues; it never adjudicates.** A contested id is left **unowned** in the spine, the
> pair is recorded instead, and the owner assigns the id by merging (ADR-107 D3). The colliding
> data was produced by an owner picking the wrong entity in the enrich UI, so the provider's
> assertion is evidence of a *conflict*, never of which side is right.

Everything below is either that rule or a way of not losing a finding on the way to it. The
detection SQL exists **twice** — as migration 0052 and as `sharedExternalIDPairsSQL` in
`internal/repo/shared_external_id.go` — because a migration runs before any Go service exists
and the sweep runs on every boot afterwards. Two copies means two test files asserting the same
seven reading rules against near-identical fixtures, deliberately: a rule fixed in one copy and
not the other is exactly the drift this pair of tests is here to catch.

**Integration — the backfill migration (`internal/db/external_ids_backfill_test.go`)**

`TestMigration0052BackfillsSpineFromMemo`, one test over a **16-case** fixture, built on
`openAt`'s migrate-to-N-1 / seed / migrate-up pattern (§4's `TestMigration0022FoldsCaseDuplicates`
lineage — assert on transformed **data**, not schema shape). The cases are the probe's seven
(`scripts/detect_shared_external_id.sql`) plus the nine a backfill adds on top of a detector.
The load-bearing assertions, in the order they matter:

- **A contested id gets no spine row.** Not "the loser is dropped" and not "the newest memo
  wins" — *nobody* owns it. The spine PK gives an id exactly one owner per kind, so writing a
  row for one of two claimants decides which entity the provider record names, and id-first
  resolve (`resolveOrCreateByName` step 1) then routes every future credit carrying that id to
  whichever side a migration picked. Asserted for a memo-vs-spine contest, a memo-to-memo one
  with no spine owner at all, and a kept-separate pair.
- **The claimant set is the spine's owner ∪ every memo holder**, and pairs are taken across the
  whole set. The fixture's three-claimant studio id is the host run's real case: a join anchored
  on the spine owner emits the two pairs touching it and **silently drops the third**, a
  duplicate the owner could never reach. The test names all three pairs, so the missing one fails.
- **Nothing the rules exclude becomes a spine row**, as ten named negative cases rather than as
  a count: three unshaped ids, the empty filename memo, an orphan memo whose entity is gone
  (`entity_external_ids` is polymorphic and carries no FK, so only the migration's own
  exists-guard prevents that row), video, tag, and the stale memo that must not be folded onto
  the wrong person.
- **`detail` names the asserting provider**, including for a pair colliding on **two** providers,
  where `min()` picks one deterministically rather than letting row order decide who gets cited.
- **RD8's upgrade**, on a pair the name detector had already queued as `punctuation` — 1 of the
  15 host findings was exactly that.
- **`down` leaves the fold and removes the review rows**, which is asymmetric on 0044's
  precedent and documented in the migration rather than silently lossy: a folded spine row is
  indistinguishable from one `attachExternalID` wrote. An upgraded pair loses its row rather
  than being restored to a variation nothing recorded — `SeedIdentityReviewQueue` re-derives it
  from the names on the next boot. Re-applying is then a no-op on the spine and re-queues the
  same pairs.

**Integration — the guard, the sweep and the rank (`internal/repo/shared_external_id_test.go`)**

Seven tests over the same fixture shape, which is what makes them comparable to the migration's:

- `TestAttachExternalIDQueuesContestedID` — the headline path. The owner picks the wrong person
  in the enrich UI; the pair reaches the queue, the spine **keeps its existing owner**, and the
  call does not fail. It also covers the anti-flood case ADR-107 names as the one an obvious
  implementation gets wrong: **re-attaching an id this entity already owns queues nothing.**
  `INSERT OR IGNORE` returns nil for inserted, already-mine and owned-by-another alike, so a
  guard keyed on `RowsAffected() == 0` would queue on every re-enrich and every refresh sweep.
  The guard re-reads the owner instead, and that is the assertion.
- `TestAttachExternalIDGuardHonorsKeepSeparateAndUpgrades` — the two ways an existing row changes
  the outcome: ADR-061's durable no, and RD8's upgrade.
- `TestAttachExternalIDGuardKindScope` — ADR-107 D5 as a test rather than a comment: studio and
  film run the identical path and are in scope, **tag is not** (not enrichable), and video never
  reaches the method at all.
- `TestScanPathAttachStillSilent` — the relink path is unchanged: a credit carrying an id another
  person owns resolves to *that* person and writes no review row. Its doc comment is careful
  about what it does **not** prove, which matters more than what it does — see the gaps below.
- `TestSweepSharedExternalIDs` — the every-boot reconciliation, over a **20-row** memo fixture:
  the six pairs it must find (including the three-claimant clique and one upgrade), the four it
  must not (two files of one movie, two tags, the stale narrow re-enrich, a kept-separate pair),
  `detail` on every row, **the spine untouched** (the sweep queues, it never folds — repairing
  identity was 0052's job), and a second pass writing **0**. That last number is the whole
  reason `queueSharedExternalIDPair`'s `DO UPDATE` carries its own `WHERE`: an upsert counts an
  UPDATE as affected, so without it every boot re-reports every pair forever and the activity
  row never reads 0. The fixture seeds `entity_enrichment` with raw SQL rather than through
  `UpsertEnrichment` because the stale-re-enrich case needs two **different** `fetched_at`
  values for one (entity, provider), and two `UpsertEnrichment` calls in one test are free to
  land on the same timestamp — which would turn an asserted rule into a coin flip.
- `TestSharedExternalIDSortsAboveEveryOtherVariation` — P0-8. The pair carrying the shared id is
  given the names that sort alphabetically **last**, so the assertion cannot pass by accident of
  `ListReviewPairs`' name tiebreak. *(Since §18 the person half's `provider-alias` row is no
  longer listed, so the −2-versus-−1 slot is pinned on **film**, against `same-title`.)*
- `TestListReviewPairsDetailScopedToSharedID` — added at the security gate. `detail` is one column
  shared by variations that mean different things: a provider namespace here, a **skipped person
  name** on a `provider-alias` row. The payload projects it for this variation and `''` for the
  rest, so the new field cannot quietly widen what the queue response carries; see §17.3.
  *(Since §18 that row is not listed at all; the projection is kept and still pinned, so
  removing the ADR-108 filter cannot start leaking the name.)*

**Unit — SPA (`web/src/lib/components/duplicates/queue.test.ts`)**

The chip is four lines of logic and it lives in `queue.ts` as a pure function for the reason §5
gives: this repo has **no component-test harness** (`@testing-library/svelte` is not installed),
so a rule written inside a `.svelte` file is a rule no test can reach. Four cases: it cites the
provider and the entity noun for all three in-scope kinds; it stays generic rather than inventing
a name when `detail` is empty, whitespace, or **absent from the payload entirely** — the field is
new to this response, and `pair.detail.trim()` on an older payload would throw inside the
`{#each}` and take the whole queue render down with it; it is `null` for every other variation,
so no existing row changes; and it does **not** read `match_kind`, which for a non-fuzzy variation
is `''` — which is precisely why the chip cannot be an entry in `MATCH_KIND_LABEL` and has to be
a sibling of it.

### 17.1 The mutation pass — 2026-09-24

Every rule above was mutation-checked; a rule that cannot fail is not pinned. Each of these
breaks the suite:

| Broken rule | Test that goes red |
|---|---|
| The `fetched_at` tie no longer breaks toward the spine | migration |
| The per-kind entity-exists guard removed | migration |
| `entity_keep_separate` ignored at the queue write | migration |
| The fold no longer skips contested ids | migration |
| The claimant set reduced to the spine's owners | migration |
| RD8's upgrade downgraded to `DO NOTHING` | migration |
| The non-empty test removed from **inside** the winner subquery | migration + sweep |
| The guard's owner re-read removed (`RowsAffected()` semantics) | guard |
| `tag` added to `sharedExternalIDKind` | kind scope |
| The shared writer's keep-separate gate defeated | sweep |
| The `DO UPDATE`'s own `WHERE` removed | sweep |
| `min(substr(…))` no longer carries the provider into `detail` | sweep |
| The `-2` sort branch keyed on a variation nothing writes | sort |
| `detail` projected raw instead of scoped to its variation | payload scoping |
| The chip's variation gate, its `?? ''`, or its asserter wording | chip |

**Two clauses survive every mutation, and both are worth understanding before anyone deletes
them as redundant.**

- **Rule 1's outer clause** (`e.external_id <> ''` on the memo scan) fails nothing, because the
  shape test already rejects an empty id — `instr('', ':')` is 0. What *is* load-bearing is the
  same test **inside** the winner subquery, and it guards a **false negative** rather than a
  false positive: a group whose newest memo carries no id but whose older one names a real one
  must resolve to the real id, or the group is discarded by the shape test and a genuine
  contested pair goes missing. No fixture covered that until this pass; case 16 of the migration
  test and the person-11/12 pair in the sweep test were added for it, and both copies of the SQL
  now fail when the clause goes. The outer clause stays as a performance filter — it keeps the
  correlated subquery off the video and filename memos, which are the bulk of
  `entity_enrichment` — and as the statement of the rule.
- **Rule 3's `IN ('person','studio','film')` list** likewise fails nothing on its own, because
  the per-kind exists-guard enumerates the same three kinds and so drops a video or tag row for
  having no branch to match. Removing **both** leaks exactly the video pair and the tag pair the
  tests name. Keep both: the `IN` list is where the rule is written down, the exists-guard is
  what makes the exclusion structural.

`SELECT DISTINCT` in the claimant CTE is a third of these — it survives, and the comment on it
says so rather than claiming SQLite would refuse the upsert without it, which was the plausible
and wrong rationale written first.

### 17.2 Standing gaps

- **No test can distinguish where the guard is placed.** ADR-107 D4 puts it on the public
  `Repo.AttachExternalID` and not on the private `attachExternalID` the scan path uses, and the
  ADR's stated reason — a queue write there "would fire on every relink" — **does not hold**:
  `resolveOrCreateByName` returns the id's owner in step 1, so a contested id never reaches that
  writer, making a guard there dead code rather than noisy code. The correction is recorded in
  the code and in spec P0-3. It also means `TestScanPathAttachStillSilent` proves the relink path
  still resolves and still queues nothing, and **not** that the placement is right; no assertion
  on queue output can tell the two placements apart.
- **The chip's appearance is held by manual QA alone.** `sharedIdChip` returns a string and the
  outlined-accent treatment lives in `DuplicatePairRow.svelte` — no component harness (§5), and
  the §12 geometry harness has no assertion on this row. That the chip is *outlined* rather than
  solid `bg-accent` is a real rule (`app.css` reserves the solid fill for a page's one primary
  action), and nothing enforces it. The 2026-09-24 pass measured it live instead: a different
  accent resolved per skin at 8.84 / 11.62 / 16.88 contrast, and row height unchanged from a
  slug row at 700 px and 1280 px. **Screenshots time out against this preview**, so that is
  computed-style and geometry evidence, not a visual check.
- **The boot wiring has no test.** `sweepSharedExternalIDs` in `cmd/holodex/main.go` — ungated
  (RD5), best-effort, recording a `shared-id-sweep` job run with a bare count — is exercised by
  nothing but a live boot, same as every other bootstrap step in that file. It was verified once
  by hand: on one boot migration 0052 queued the fixture pair with `detail = 'tmdb'` and the
  sweep then recorded its own run reporting 0, which is the designed handoff between the two
  producers. The `job_runs` row itself is unasserted.
- **The sweep's cost at library scale is unmeasured.** It is ungated on purpose, so it runs on
  every boot over the whole memo layer (1700+ rows on the host, and the video memos are the bulk
  of the table). The fixtures are a couple of dozen rows each. `claimant AS MATERIALIZED` is in the SQL
  because the CTE is self-joined, but no test or benchmark bounds the runtime; if a future
  library makes boot visibly slower, this is the query and RD5 is the decision to revisit.
- **P1-2 has no code and therefore no test.** Four person pairs on the host were dismissed
  against the weakest signal the queue produces, *before* this signal existed; ADR-061 forbids
  re-proposing them, and the agreed tool at N = 4 is the probe's own §2 output worked by hand.
  Nothing automated will ever surface those four.
- **The two copies of the detection SQL are kept in step by review, not by a test.** Their
  fixtures are deliberately parallel and both are in the mutation table above, which is what
  turns a divergence into a red test — but only for the rules already listed. A new reading rule
  added to one copy and not the other passes both suites.

### 17.3 The payload contract, and the one thing the security gate changed

`GET /owner/duplicates` gains exactly one field and no endpoint. Three facts hold it together,
and each has an assertion:

- **The surface is owner-gated, and that was checked rather than assumed.** `mountDuplicates`
  registers inside `handlers.go`'s `requireOwner` group, and `duplicates_test.go` already asserts
  a tokenless list is **401** — the new field rides an existing, pinned gate. (§16's lesson was
  the opposite case: there the gate question was posed wrong because those endpoints are public
  by design. Here it really is a gate.)
- **`detail` carries a provider *namespace*, never the external id.** Both producers derive it by
  cutting at the first colon — `min(substr(external_id, 1, instr(external_id, ':') - 1))` in the
  SQL, `strings.Cut` in `providerOf` — so a provider-internal id string cannot reach the client.
  The migration test asserts the value is the namespace, including for a pair colliding on two
  providers.
- **The field is scoped to the variation that asked for it.** This is the change the security
  pass made: `detail` is one column serving different meanings, and on a `provider-alias` row it
  holds a **skipped person name** whose only correct reader returns it to the *denied* side of
  the pair alone. Selecting the raw column would have shipped that name to a second consumer
  with none of that logic. The `SELECT` now projects it for `shared-external-id` and `''`
  otherwise, pinned by `TestListReviewPairsDetailScopedToSharedID` and mutation-checked.

Nothing else in the change is a new sink: no endpoint, no new parameter, no `{@html}`, no
interpolated `style`, no `href` built from provider data — the chip is escaped text
interpolation. The new SQL is static with bound parameters throughout; the one `fmt.Sprintf` in
`ListReviewPairs` interpolates `fuzzyVariations`, a package-level literal, and never user data.
The boot sweep's `job_runs` row and both log lines carry a **count only** — no names, no provider
ids — and no error string on the new paths includes an external id or an entity name.

## 18. Provider-alias collisions leave the Duplicates queue (HOLODEX-453, ADR-108)

**What changed.** `ListReviewPairs` stops returning `provider-alias` rows. The row is still
written, because it is the skip record behind `skipped_aliases` and the row ADR-107 upgrades in
place. `SkippedAliasesForEntity` now returns `conflict_name`, and the Aliases panel names and links
the holder instead of linking the queue.

**The risk the tests are shaped around.** Only one query changed, but three different things read
the same rows, and each can break in its own way:

1. **The queue must hide the row.** Otherwise nothing changed for the owner.
2. **The skip record must survive.** A fix that stopped *writing* the row (the ticket's option 1
   as filed) would pass the hide test and silently empty the Aliases panel.
3. **The strong evidence must still surface.** A provider-alias pair later upgraded to
   `shared-external-id` must come back into the queue, or ADR-107's best signal is hidden by a
   filter aimed at its weakest.

**Integration — Go (`internal/repo`)**

- `TestReviewQueue_ProviderAliasRowsAreNotListed` (risks 1 and 2). The row is seeded exactly as
  `queueProviderAliasPair` writes it. The listing is empty, **and** the row is still stored.
- `TestProviderAliasRowSurfacesOnceUpgraded` (risk 3). The row starts hidden. Two
  `AttachExternalID` calls on the same provider id upgrade it through the real guard, and the
  pair then lists as `shared-external-id`.
- `TestSkippedAliasesForEntity` now asserts `conflict_name` on **both** holder routes: holder has
  the name as an alias (`Jennifer Lawrence`), and holder's canonical name *is* the name
  (`Katniss`). The rewritten query joins the holder row instead of an `EXISTS`, so the canonical
  route is the one a join mistake would drop.
- `TestSharedExternalIDSortsAboveEveryOtherVariation` gained a film half (see §17): with the person
  `provider-alias` row gone, film `same-title` is the only other non-fuzzy variation left to rank
  against.

**Mutation check, 2026-09-25.** Removing the `q.variation <> 'provider-alias'` clause fails
exactly the three queue tests above (`…AreNotListed`, `…SurfacesOnceUpgraded`, `…SortsAbove…`).
Selecting the skipped name (`p.detail`) in place of the holder's `c.name` fails
`TestSkippedAliasesForEntity` on the alias-route holder. The canonical route cannot catch that
mutant, because there the two values are equal by construction, which is why the alias route
asserts the name too.

**SPA — no unit test, by the harness's limits.** `web/` has no component-test harness (see the
HOLODEX-451 note in §16). The panel's new logic is markup only: one href helper, the list, and its
separator. It was verified live instead, on `testdata/aliasseed` plus a three-collision fixture
person:

- API: the queue lists none of the 4 provider-alias rows, and each `skipped_aliases` entry carries
  the holder's current name.
- Layout, by element geometry at 375 px and 1280 px: no horizontal overflow, a long holder name
  wraps inside its own item, and the holder's own page renders no line.
- Skins, by computed style in Cinémathèque, Broadcast and Brutalist: the link and the left border
  take `--accent`, and the text takes `--ink` on `--surface-2`.

Live QA caught two defects no mockup showed. A wrapped list could start a line with the `·`
separator, and on wide screens items ran together because Svelte's `{#each}` trims whitespace.
Both were fixed. **Standing gap:** nothing automated pins the separator and spacing. It is three
characters of markup, and extracting it only to test it was judged not worth a module.

**Security surface — see the gate's sign-off in the HOLODEX-453 worklog.** No new endpoint or
parameter. The only new href is built from an integer entity id, and the holder's name is escaped
text interpolation. The `skipped_aliases` owner gate is unchanged, and
`TestPersonDetail_AliasSourceAndSkipped` still asserts the key is absent for a visitor.

## 19. Owner-offered empty fields — adding an Overview (HOLODEX-471, ADR-113)

The resolver drops a replace field with no value, no decision and no film candidate. ADR-113 keeps
it for the owner when the field adopts `OfferWhenEmpty`; `overview` is the first. Three risks:

1. **A visitor receives an offered row.** That leaks an owner-only affordance, and every visitor
   surface would then have to filter it out (D3).
2. **The offered row is not writable.** `writeback.ResolveForContainer` skips valueless fields, so
   without the `markWriteTargets` special case the dialog disables the row, and a typed Custom
   value is saved but never written.
3. **The special case over-reaches.** A blank pin (a standing decision that resolves empty) is not
   an offer. Stamping it writable lets the dialog submit an empty write for it.

**Backend — `internal/resolver/offer_test.go`:** an offered empty field is kept in the undecided
shape (no values, file candidate `""`, non-standing `file` decision, `long_text` display). It still
drops with a nil `Offer` (the visitor path), for an unflagged field (`tagline`), and for a merge
field even when `Offer` says yes (ADR-051 RD1). A field that has a value resolves identically with
and without `Offer`.

**API — `internal/api/offer_empty_test.go`, `TestGetMedia_OffersEmptyOverviewToOwnerOnly`:** one
video with no overview, walked through four states:

- **Owner:** the overview row is present with no values, a `write_target` and a non-standing
  decision, and the completeness facet is still `missing`.
- **Unflagged field:** `tagline` is absent.
- **Blank pin:** with a standing decision whose value is empty, the row stays but has **no**
  `write_target` (risk 3).
- **Visitor:** with the auth gate closed, the row is absent (risk 1).

**Mutation check, 2026-09-27.** Removing the standing-decision guard in `markWriteTargets` fails the
blank-pin assertion (`write_target "Comment"`). Removing `Offer` from `getMedia` fails the owner
assertions, and setting it unconditionally fails the visitor assertion.

**SPA — `web/src/lib/f36.test.ts`, `startsOnCustom`:** the dialog opens on Custom for an undecided
field that no source supplies. It does not when the file has a value, when only a provider has
one, or for a standing blank pin.

The pill, the dialog's focus and the writeback row are markup. `web/` has no component-test harness
(§16), so they were verified live on `backend-amv`:

- **Pill and dialog:** the pill renders for the owner. Clicking it opens the dialog with Custom
  checked and the textarea focused, which means `SourceEditModal`'s `onMount` wins over
  ConfirmDialog's initial focus. Saving empty shows the validation line; saving text replaces the
  pill with the overview.
- **Writeback dialog:** the offered row lists under "Not yet decided" in the `=` tier. Picking Custom
  and typing gives "Will be written to the file → QuickTime:Comment" and "Write 1 field to file".
- **Skins:** in all three, the pill takes that skin's `--accent` text and `--muted` dashed border,
  at 12 px text and a 22 px pill height.

**Standing gaps.** Nothing automated pins the pill's markup or the dialog's focus order: both are
live-QA only, for the harness reason above. A QA pitfall: a programmatic `.focus()` on the Custom
textarea in a background tab doesn't fire its focus handler, so it never stages Custom and typing
reads as "Save 1 decision". Click the Custom radio instead.

## 20. One list toolbar and the list-state model (F73, HOLODEX-472, ADR-114)

Five list pages (Media, People, Studios, Films, Tags) move onto one `ListToolbar` and one state
contract, `web/src/lib/listState.ts`. Spec [F73](specs/list-toolbar.md) ·
[ADR-114](architecture/archive/ADR-114-list-state-model.md) ·
[handoff](design/list-toolbar-handoff.md). What would go wrong silently:

1. **Arriving by URL writes storage** (ADR-114 D3). A shared link overwrites the recipient's saved
   sort. Nothing on screen shows it until their next visit.
2. **A same-route navigation keeps stale filters** (D2). Clicking **People** while on
   `/people?…` leaves the page filtered, because the state was read once in `onMount`.
3. **Two active sorts again** (HOLODEX-473). Any second piece of sort state brings the bug back.
4. **An owner-only sort reaches a visitor** from a saved value or a link. The server returns 401
   for a non-owner completeness sort, so the list errors.
5. **The toolbar outgrows a phone.** A native `<select>` is as wide as its widest option, and the
   375px budget has 7px spare on People (handoff, Responsive). One longer label wraps the row or
   scrolls the page sideways.
6. **Back loses the list** (R7/R8). Filters, sort or scroll don't come back after a detail page or
   a removal exit.
7. **Legacy SP5 filters resurface.** Anything that still reads `holodex:filters:*` restores filters
   nobody chose this visit.

### 20.1 Unit (Vitest): the contract, where it's cheap

**`web/src/lib/listState.test.ts`, new.** It covers everything in ADR-114 that is a pure function of
(URL, storage, owner), with `$app/navigation` and `localStorage` mocked:

| # | Case | Guards risk |
|---|---|---|
| U1 | A valid URL `sort` beats a valid saved one. A saved one fills an absent URL `sort`. An invalid value at either level falls through to the default without throwing. | SP1 precedence |
| U2 | An owner-only sort (`completeness_*`) from the URL **or** from storage resolves to the default when `owner` is false, and is kept when true. | 4 |
| U3 | Query keys come only from the URL. With `holodex:filters:media`/`:people` seeded in storage and a bare URL, the parsed state has **no** filters. `purgeLegacyFilters` removes all four `holodex:filters:*` keys and leaves every other key alone. | 7 |
| U4 | **Parsing (arrival) makes zero `localStorage.setItem` calls** (spy). The sort change handler writes exactly `holodex:sort:<page>` and nothing else. | 1 |
| U5 | `serialize` is canonical: defaults omitted, keys sorted, unknown params dropped, and `parse(serialize(s))` round-trips for every page schema. The seed never appears. | ADR-114 D5/D6 |
| U6 | A restored non-default sort is `replaceState`d into a URL that lacked it. A default sort isn't. | 2 (address bar honest) |
| U7 | `commit` calls SvelteKit `replaceState` exactly once with the canonical URL, and never `pushState` or raw `history.replaceState`. | ADR-114 D3 |
| U8 | `exitAfterRemoval`: an in-app arrival calls `history.back()` and not `goto`; an `enter` arrival calls `goto(listHref)`. | 6 |
| U9 | Two filter sets entered in different orders give the same snapshot key, so `listScroll` and `browseCache` restore. | 6 |

**Sort lists (`web/src/lib/filters.test.ts` and the new People/Studios/Films/Tags lists):**

| # | Case | Guards risk |
|---|---|---|
| S1 | **Every sort label on every page is ≤ 20 characters.** This is the handoff's measured width rule, enforced in milliseconds instead of by a browser. | 5 |
| S2 | Completeness entries carry `ownerOnly` on Media, People and Studios, and Tags' list has none. | 4 |
| S3 | Each page's sort is **one** value typed from one list. There's no second sort-direction or completeness state in any page schema (a type-level `expectTypeOf` check on the schema). | 3 |

**Existing tests.** `filters.test.ts` (Media's `filtersToParams`/`paramsToFilters`) keeps passing
unchanged, because it becomes Media's schema (ADR-114 D6). `filterPreference.test.ts` went with its
module (HOLODEX-474); U3 covers the purge that replaced it.

### 20.2 Browser: the geometry harness (§12), extended to phones and list pages

Risk 5 is a rendered-width question, which only a browser can answer. The harness can't answer it
today, for two reasons:

- **No phone width.** `WIDTHS` is 1440/1024/768 (`web/geometry/browser.mjs`). Add
  `{ key: 'phone', width: 375, height: 812 }`.
  - That's about +33% page loads.
  - It will probably surface existing phone failures on detail pages. Report those as known gaps
    with a ticket each (§12.3's no-hiding rule), and don't let them block F73.
- **No list pages.** The manifest addresses entity detail pages by coordinate. List pages need a
  small set of URL-addressed entries. ADR-114 makes every toolbar state reachable by URL, which
  makes them cheap:
  - `/?sort=resolution_desc&resolution=4k&year_min=2015&studio_id=<any>`, the worst case for
    Media's width
  - `/people?sort=completeness_asc` as owner, the 7px-spare row
  - `/people?sort=random`, which moves the reroll into `⋯` on a phone
  - `/studios`, `/films`
  - `/tags?type=categories`

New assertions, all skins × all widths:

| Key | Selector / measure | Expect | Finds |
|---|---|---|---|
| `list-toolbar-single-row` | toolbar `height` | ≤ 40 | The toolbar wrapped to a second row: a label over 20 characters, or a slot that grew. |
| `list-page-no-horizontal-overflow` | `:document` `overflowX` | 0 | The row, chips or rail pushed the page sideways (HOLODEX-436 again). **HOLODEX-359:** once the `categorytext` rungs put an unbroken category name on `/tags?type=categories`, this failed at `phone` by 155px, because the category pill did not wrap. Fixed with `max-w-full wrap-anywhere` on both category pills, and it now passes 32/32. |
| `list-chips-one-line-phone` | chips row `height` at `phone` | ≤ 28 | Chips wrapped on a phone instead of scrolling sideways. |
| `list-first-row-near-top-phone` | first data row `top − main.top` at `phone` | ≤ 200 | The wall of toggles is back: something new above the data. |
| `az-rail-clear-of-rows` | the rail's rect ∩ a row's tappable rect at `phone` | empty | The rail covers row content you can tap (missing `pr-5`). |

The last three are gated to `phone`. Per §12.2 a gate that can't fail at a width must not run
there, or it passes vacuously.

**As built and run (2026-09-27).** The phone width and the list-page `urls` landed as planned, with
six assertions: the five above plus `az-rail-on-phone` (exactly one rail below `sm`). The rail check
is a `gutterRight ≥ 26` bound on the rows rather than a rect intersection, and "first row near top"
is the new `mainTop` measure, so the site header's wrap can't move it. The matrix is now
**Cinémathèque × four widths**. Since F67 (ADR-102) the skin comes from `/capabilities`, so the
harness's localStorage init can't select another skin, and ADR-115 retires them anyway. The first
full run spent 8 of its 12 cells timing out on `data-theme`.

In the four Cinémathèque cells:

- **All six F73 assertions pass.**
- The phone width surfaced **no new detail-page failures**, so no tickets were needed.
- Only two kinds of check did not pass:
  - HOLODEX-357's chip heights, already filed and reported as known-open;
  - the nine Enrich-picker checks, which could not run because `enrich-stub` couldn't bind `:9100`
    (another repo's process held it). That is a setup gap, not a finding.

### 20.3 Live QA: behaviour no harness here can drive

`web/` has no component-test harness (§16), and the geometry harness measures a page but doesn't
navigate between pages. So risks 2 and 6, plus the sheet's focus behaviour, are live checks on a
dev instance. They're numbered for the PR's QA list:

> **Items 1–5 are now automated (HOLODEX-475).** `npm --prefix web run nav` drives them in
> Playwright against the stress fixture. See §20.6. They stay listed here because the live pass
> below is their original record. Items 6–9 are still live checks.

1. `[agent]` **Same-route nav clears filters (risk 2).** On `/people?sort=count&…` with a filter,
   click **People** in the nav. The URL becomes `?sort=count` and no filter is applied.
2. `[agent]` **Back restores (risk 6).** Filter Media to 4K, scroll, open a video, press Back. The
   filter, sort and scroll are all restored.
3. `[agent]` **Removal exit (risk 6).** Delete a video reached from a filtered Media list and you
   land on that list. Delete one opened in a new tab and you land on bare `/`.
4. `[agent]` **Shared link doesn't write (risk 1).** Save People as A–Z, then open
   `/people?sort=count`. `localStorage['holodex:sort:people']` is still `name`, and a nav click
   gives A–Z.
5. `[agent]` **Two tabs** on different People views each return to their own view after Back.
6. `[agent]` **Sheet** (below `sm`): focus is trapped; Escape, Done and a backdrop tap each close
   it and return focus to Filters; the count line announces through `aria-live`.
7. `[agent]` **Popover** (`sm` and up): an outside click and Escape close it; tabbing past its
   last field closes it.
8. `[smoke]` **HOLODEX-473:** pick Completeness on People, then Name. Only one sort is ever
   selected, and the A–Z index appears.
9. `[human]` **Three skins:** the handoff's QA checklist, items 1–6.

**Live QA pass, 2026-09-27 (`backend-amv`, 201 videos, Cinémathèque):**
- **Item 1: pass.** A nav click on **Media** from `/?resolution=4K` gives a bare `/` with no chips.
- **Item 2: pass, after a fix.** Filter to SD, scroll to 600px, open a video, press Back: the chip,
  the filter and `scrollY` 600 are all restored.
  - Back to an entry on the *same* page first failed. SvelteKit's `replaceState` is shallow, so
    the history entry records the page URL the list was originally loaded at, and a pop to it
    fires no navigation and no `afterNavigate`.
  - `ListController.listen()` now re-reads the address bar on `popstate`. That case is
    unit-tested in `listController.test.ts`.
- **Item 4: pass.** `/people?sort=count` with A–Z saved shows "Videos — most", leaves
  `holodex:sort:people` as `name`, and a nav click returns A–Z.
- **Items 6–7: pass.**
  - Popover (1280px): non-modal, focus lands on the first field, Escape closes it and keeps the
    filter.
  - Sheet (375px): `aria-modal`, Tab wraps, Done returns focus.
  - In the harness tab the sheet's 150ms slide-out never finished, because the pane's document
    is `hidden` and every animation freezes at `currentTime` 0. That's a harness artifact, not a
    defect.
- **Phone budget measured at 375px:**
  - Media owner worst case: select 200px, then Filters·2 54px, then `⋯` 32px ending at 351px.
  - Chips row 20px; first card 140px below `main`.
  - People toolbar 34px tall: the view toggle's 1px border wraps its 32px cells.
  - A–Z rail: fixed, 432px tall, 21px clear of the rows.
  - No horizontal overflow on any page.
- **A regression found in the migration, and fixed.** The Media grid never loaded on some
  arrivals.
  - The controller replaces its state object when owner capabilities resolve. That re-ran the load
    effect, whose cleanup cancelled the pending load, and the "same signature" guard then skipped
    rescheduling it.
  - The effect now tracks the signature as a primitive `$derived` (`activeQs`), so an equal
    string never re-runs it.
- **Not covered:**
  - Films (films are disabled on `backend-amv`; use `backend-films`).
  - Studios and People with real rows (the AMV testbed has 0 people and 1 studio).
  - Item 3, the removal exit.
  - Item 5, two tabs.

**Live QA pass, 2026-09-28 (`backend-stress`, films enabled, Cinémathèque).** This covers the
four gaps above.
- **Item 3: pass.** Starting from `/?sort=title_asc&resolution=FHD` scrolled to 500, open
  `/media/9008` and Move to Trash. The exit lands on the same URL, still at y 500.
  - The pass found that the D4 helper `exitAfterRemoval` had no caller: Media still hand-rolled
    the branch, which ADR-114 D4 forbids. It now calls the helper, and Media delete is the only
    exit that leaves a page.
  - One defect, which predates F73: the restored `browseCache` snapshot still shows the trashed
    card → HOLODEX-478.
- **Item 5: pass.** Tab 1 on `/people?sort=count` at y 400 and tab 2 on `/people?sort=name` at
  y 800 each open a person, then press Back. Each returns to its own sort and scroll, and
  `holodex:sort:people` stays `name`.
- **Films: pass.** 117 rows; sorts are Name and Random. A nav click restores the saved Random,
  the reroll reshuffles, and choosing Name leaves a bare `/films`.
- **Studios: pass.** 119 rows. Choosing "Videos — most" writes `?sort=count` and the saved sort;
  there is no Filters button, because the Missing filter was dropped.
- **People with rows: pass**, covered by item 5; the A–Z index renders under Name.

### 20.4 Mutation checks to run once the code exists

Each should turn a named test red. Record the results here, as §19 does.

- Move the storage write from the change handler into an `$effect`: U4 fails.
- Drop the `owner` check in `parse`: U2 fails.
- Restore "Completeness — least complete": S1 fails, and `list-toolbar-single-row` fails in
  Brutalist at `phone`.
- Replace `commit`'s `replaceState` with `pushState`: U7 fails.
- Replace the `ml-auto` with a spacer element: `list-toolbar-single-row` fails at `phone`.

**Mutation pass on `listState.ts`, 2026-09-27.** Seven mutants, all caught by
`web/src/lib/listState.test.ts`. The last two guard fixes from the pre-commit review: Media's
mapped-facet params now pass through a round trip, and a garbage URL sort is always rewritten.

| Mutant | Caught by |
|---|---|
| The owner filter in `sortValues` removed | U2 (three cases) |
| `commit` switched to `history.pushState` | U7 |
| "Completeness — least complete" restored | S1 |
| `writeSort` called inside `parseList` (arrival writes storage) | U4, U2 |
| `syncUrl` rewrites an owner-only URL sort seen before capabilities load | U2 ("leaves an owner-only URL sort in place"), U6 |
| Media's mapped-facet passthrough removed | "passes mapped-facet params through a round trip" |
| A garbage URL sort that resolves to the default is left in the URL | U6 ("the junk leaves the URL") |

The last mutant guards a race the plan didn't originally list. Owner capabilities load
asynchronously, so for a moment an owner parses as a visitor. Rewriting the URL then would strip
`sort=completeness_*` before the owner's capabilities arrive. `parseList` therefore reports
`syncUrl` only when the URL carries no sort the page recognises at all.

The page-level mutants (the `$effect` storage write, the `ml-auto` spacer) wait for the toolbar
components and the page migration.

**Page-level mutation pass, 2026-09-28.** Both of these mutants survive the automated suites,
and the plan above predicted otherwise for each.

| Mutant | Result |
|---|---|
| `$effect(() => chooseSort(…))` added to the `listController` factory, so arriving writes storage | **Survives all 41 unit tests.** `$effect` is a no-op under this repo's Vitest, so the factory is out of reach. Caught only by live item 4: arriving at `/people?sort=count` flipped `holodex:sort:people` to `count`. The gap belongs with HOLODEX-475, the browser harness for navigation behaviour. **Now caught** by `shared-link-writes-nothing` (§20.6). |
| `ml-auto` replaced with a 40px spacer | **Survives** `list-toolbar-single-row` and `list-page-no-horizontal-overflow` at `phone`. |

Why the spacer survives: the row can't wrap by construction. The sort wrapper is `min-w-0`, so any
pressure shrinks the select instead of wrapping the row. In the Media worst case the select went
from 200px to 177px, and the `⋯` still ends at 351px. The label wasn't clipped yet, so at this
width the mutant is close to harmless.

The real risk is a squeezed, truncated sort label. A row-height bound can't see that, and a
label-clip bound would need a per-page width floor. That's not worth adding while no page is
within 20px of clipping.

### 20.5 Standing gaps

- ~~**Risk 2 is live-QA only.**~~ Closed by HOLODEX-475 (§20.6). SvelteKit reusing the
  component on a same-route navigation is exactly what a pure unit test can't reproduce, so a
  Playwright harness now drives it.
- **Focus order and the sheet's focus trap** are live-QA only, for the §16 harness reason.
- **Colour and contrast** of chips on Brutalist's `#d6ff3f` accent use the §5 computed-style
  method, not the geometry harness (§12.2).

### 20.6 Browser: the navigation harness (HOLODEX-475)

`web/geometry/nav.mjs` (`npm --prefix web run nav`) automates §20.3 items 1–5, the part of
ADR-114 that only exists across a navigation. It sits beside the geometry harness and reuses its
`open`/`goto`/`settle`. Each scenario runs in a fresh browser context at 1440px. It drives the real
nav links, cards, sort select and Trash dialog, and asserts on the URL,
`localStorage['holodex:sort:*']` and `scrollY`. The Trash `DELETE` is answered `204` inside the
browser (`page.route`), so the removal exits run end to end and the fixture never changes. The
scenario table is in `web/geometry/README.md`.

**It isn't in CI**, like the geometry run: it needs a seeded fixture and two dev servers. Run it
when you touch `listState.ts`, `listController.svelte.ts`, a list page's scroll/snapshot code, or
a detail page's removal exit.

**Mutation pass, 2026-09-28 (stress fixture, 183 videos, 164 people).** First, the clean tree
passed 6/6 on two consecutive runs. Then each mutant was applied alone:

| Mutant | Caught by |
|---|---|
| `$effect(() => chooseSort(…))` in the `listController` factory (the §20.4 survivor) | `shared-link-writes-nothing`: storage went `name` → `count` on arrival. Also `two-tabs-independent` |
| `afterNavigate` no longer re-parses (read the URL once) | `same-route-nav-clears-filters` (chip survived), `shared-link-writes-nothing` (nav click didn't restore A–Z) |
| `exitAfterRemoval` always `goto(listHref)` | `removal-exit-in-app`: landed on `/`, not `/?resolution=FHD` |
| `exitAfterRemoval` always `history.back()` | `removal-exit-direct`: landed on the list, not a bare `/` |
| People's `listScroll` restore scrolls to 0 | `two-tabs-independent`: `scrollY` 0, expected 400 |
| Media's `browseCache` restore disabled | `back-restores-filter-sort-scroll`: `scrollY` 0, expected 600 |

One result that isn't a gap: pointing only Media's cached `scrollTo(cached.scrollY)` at 0
**survives**. SvelteKit's own scroll restoration puts the page back, because the cache has
already seeded the grid to full height. The outcome the owner sees is still right, so the
scenario asserts that outcome, not the line.

## 21. List scroll survives a full reload (HOLODEX-477, ADR-118)

**Unit (`web/src/lib/navSnapshot.test.ts`).** A reload is simulated as a fresh
`createNavSnapshotRegistry` over the same `sessionStorage` stub. Cases: restore after reload;
one-shot across a reload (the stored slot is removed on `take`); stale-on-mismatch still clears;
ids stay isolated; `clear` removes the stored slot; a corrupt stored value restores nothing; a
throwing or missing `sessionStorage` falls back to the memory slot.

**Browser (`back-after-reload-restores-scroll` in the §20.6 nav harness).** People → scroll 600
→ open a person → `page.reload()` → Back, and assert `scrollY` 600. The reload waits for
`networkidle`: pressing Back before the reloaded page hydrates is not a thing a user can do, and
without the wait the check races hydration.

**Mutation pass, 2026-09-28.** Dropping the storage read in `take`
(`slots.get(id) ?? readStored(id)` → `slots.get(id)`) fails the harness scenario (`scrollY` 0,
expected 600) and three unit cases. The clean tree passed the full harness 7/7 on two runs.

**Accepted gap.** The Media grid (`browseCache`) still starts at the top after a reload; it
carries the loaded page set and stays in memory (ADR-118 Consequences).

## 22. Clearing a studio from a video or a film (F74, HOLODEX-493, ADR-120)

[Spec](specs/studio-clear.md) · [ADR-120](architecture/archive/ADR-120-owner-cleared-field-decision.md) ·
[handoff](design/studio-detach-handoff.md). A cleared field is a `manual` decision with an empty
value, written only by an explicit `clear`, and writeback deletes the tag. This is the first feature
that **deletes a replace field's tag from a file**, so most of the weight sits at the write end.

### 22.1 Risks, ranked

1. **An accidental clear.** An empty Custom submit, an empty writeback entry, or a `clear` on a field
   off the allowlist wipes a value the owner didn't mean to lose. The guards are the existing
   empty-manual 400, the `clear` flag, the `{studio}` allowlist, and HTTP `clear` accepted only
   against a standing cleared decision.
2. **A false success.** Something reports `enqueued`/written but deletes nothing. There are three
   known routes:
   - the film cascade building `Values: []`, which `buildBatch` silently skips;
   - `markWriteTargets` giving the cleared row no `write_target` (ADR-113's blank-pin rule), so the
     cockpit disables it;
   - the clear deleting only `Publisher` while `Label`/`Studio`/`ProductionCompany` still carries the
     mis-parse (ADR-120 D4).
3. **Over-reach.** The film clear touches a video carrying a *different* studio (spec R5), or the
   tag expansion deletes a tag outside the field's mapping.
4. **Grammar confusion.** A cleared row is mistaken for a blank pin (a `file`/`provider:` pin to an
   empty layer) or for `isBlankCustom`, and one of those starts getting the other's treatment.

### 22.2 Go unit

- **`internal/api/decisions_test.go`, `decodeDecisionBody` table (R1).**
  - Accepted: `{manual, clear}`.
  - 400: `{manual, clear, manual_value:"x"}`, `{file, clear}`, `{provider:tmdb, clear}`, `clear` on
    `title` and on `overview` (not allowlisted), and `{manual, manual_value:""}` with no `clear`
    (the existing guard must survive).
- **`internal/resolver/decisions_test.go` (marker).** A standing `manual` + `''` decision over a file
  value of `Acme`:
  - the field is kept in `resolved[]` with `standing: true` and empty `values`;
  - `manual_value` is omitted;
  - `in_sync` is `false`, and `true` when the file has no studio.
  - Contrast case: a `file` pin to an empty baseline produces the same values, but is *not*
    reported as cleared by the Go-side helper (risk 4).
- **`internal/writequeue/writequeue_test.go`, `buildBatch` (risks 2, 3).**
  - `JobField{Field: studio, Clear: true}` on `Matroska` yields `Delete` for `Publisher` plus the
    mapping's `Label`, `Studio`, `ProductionCompany`.
  - On MP4 the same job yields the same **bare** names (ADR-120 D4 as amended). A bare delete
    removes the tag from every group, and §22.4's `XMP:Label` fixture is why.
  - A namespaced source (`filename:studio`, `tmdb:studio`) never appears.
  - A source name `ValidClearTagName` rejects is dropped, not written, and is named in the job
    detail.
- **`internal/writeback/tagkeys_test.go`, `ValidClearTagName` table (security review 2026-09-29).**
  - Accepts: `QuickTime:Publisher` and `QuickTime:Label` on MP4; bare `Label` on Matroska.
  - Rejects every one of:
    - `all`, `ALL`, `QuickTime:all`, `*`, `QuickTime:*`;
    - `-Label`, `Label=`, `Label<x`, `La bel`;
    - `Keys:Label:x`;
    - a grouped name on Matroska, a bare name on MP4;
    - `Genres` for `studio` (valid shape, but not the field's own tag);
    - `Title` for `studio`.
  - Mutation: widening the name regex to allow `-`, or dropping the `all` check, turns a named row
    red.
  - `Clear` with values present is an error.
  - An empty-values `studio` job **without** `Clear` still produces nothing (today's skip is kept).
- **`internal/api/writeback.go`, `markWriteTargets` (risk 2).**
  - A cleared `studio` row gets `write_target` `Publisher` (`QuickTime:Publisher` on MP4).
  - A blank pin still gets `""`.
  - An ADR-113 offered row keeps its target (regression).

### 22.3 API integration (real repo, `httptest`)

- **`decisions_collision_test.go`, media clear (R1–R3).**
  - Two videos share title/people/date; A has no studio and B's file says `Acme`. Clearing B returns
    `{conflict}` and stores nothing; with `override` it stores.
  - A non-colliding clear gives `studios: []` in the detail and drops the studio page's video list
    and count by one.
  - A re-scan of the same file leaves it cleared.
  - `DELETE` restores `Acme` and the link.
  - Orphan-on-empty: a studio whose only video is cleared is gone from `/studios`, but kept and
    orphan-stamped for the sweep (HOLODEX-535, which resolved HOLODEX-494).
- **`film_studio_cascade_test.go`, scoped cascade clear (R5).**
  - Film with parts 1–2 on `Acme` and part 3 on `Beta`. Clearing with `studio_id=Acme`:
    - clears parts 1–2 and leaves part 3's decision and link untouched;
    - the enqueued jobs carry `Clear: true` for parts 1–2 only, and nothing for part 3;
    - results list exactly parts 1–2, and no result says `enqueued` without a `Clear` job behind it.
  - A collider on part 2 lands under `collision` and is not enqueued.
  - 400 cases: `studio_id` without `clear`, and `clear` without `studio_id`.
  - A `studio_id` the film doesn't carry is a clean no-op (`batch_id: ""`).
- **`writeback_test.go`, HTTP `clear` (R7).**
  - `{field: studio, clear: true}` is accepted when the studio decision is cleared.
  - 400 when it's a `manual:"Acme"` decision, when undecided, or when the field is `title`.
  - Any other empty entry still 400s.
  - Owner gate: a visitor POST is refused, as for every writeback route.

### 22.4 Per-container file proof (`-tags integration`, run by `make test-image`)

`internal/writeback/studio_clear_integration_test.go`, `TestStudioClear_RealFiles`. It runs inside
the built image (trixie, real exiftool / mkvpropedit / ffmpeg; see ADR-117). It's an in-package
test, so it calls `writeMKVWithMkvpropedit` and `writeMKVWithFFmpeg` directly, the way
`mkvpropedit_integration_test.go` does, and proves both MKV paths. Each case:

1. Plants studio `Acme` where the scanner would read it, plus Title `Keep Me`.
2. Runs `ClearTagNames` + the backend's write.
3. Asserts that exiftool reads no `Publisher`/`Label`/`Studio`/`ProductionCompany`, that Title is
   untouched, and that no `none`/`—`/`""` placeholder reached the file.

The planted locations:
- **MKV:** `PUBLISHER`, `LABEL`, `STUDIO`, and `LABEL`+`PRODUCTIONCOMPANY` together.
- **MP4:** `QuickTime:Publisher`, `XMP:Publisher`, `XMP:Label`, and `QuickTime:Publisher`+`XMP:Label`.
  `QuickTime:Label` and `QuickTime:Studio` aren't writable, so an MP4 can't carry those.

**The XMP cases are the regression for ADR-120 D4's amendment.** A `QuickTime:`-qualified delete
leaves `XMP:Label`, which the scanner still reads as the studio.

**Gaps:**
- mp3 and flac map `studio` too, but aren't synthesized here: they need an audio encoder in the
  fixture.
- The revert path (the snapshot's first-non-empty rule) isn't driven end to end.

### 22.5 SPA unit (Vitest)

All in **`web/src/lib/studioClear.test.ts`** (as built):
- **`isCleared`:** true for `{manual, standing, manual_value absent}` and for a blank value; false
  for `manual:"Acme"`, a `file` blank pin, a non-standing manual, and no decision.
- **Chip model:** a cleared row keeps the `·file` chip (the undo path, R6). The only blank chip is
  the standard Custom *entry* chip every field has, never a "None" or extra empty chip. The row
  seeds onto that blank Custom, the value it was decided as.
- **Cockpit (`writesClear`):**
  - A cleared row writes while the file still has a value, untouched, and needs no new decision.
  - It reads `=` once the file is empty.
  - The payload switch (`{field, clear: true}` rather than `values: []`) is `writesClear` in
    `WritebackFormDialog.submit()`.
  - The HOLODEX-400 blank-Custom guard is unchanged for every other row: `isBlankCustom` is still
    true for the seed, and only a cleared decision turns it into a write.

### 22.6 Live QA (Cinémathèque; `web/` has no component-test harness, §16)

Numbered, and tagged per the QA checklist convention:

1. `[agent]` **Media Linked now chip.** The chip's computed classes equal a `PersonPicker` attached
   chip's (R8). `×` has `aria-label` "Remove {name} from this video" and is reachable with
   Shift+Tab from the search. After the clear, `document.activeElement` is `+ Add studio`. No
   "None", "No studio" or empty chip exists in any state.
2. `[agent]` **Busy and error.** Throttle the PUT: the `×` shows `…`, and chips and options are
   inert. Force a 500: the modal stays open with `text-warn` and the chip keeps its `×`.
3. `[agent]` **Collision.** The verdict card renders, and "Save anyway" stores the clear.
4. `[agent]` **Cockpit.** The cleared row shows applied `—` against the file value with
   `write_target` `Publisher`. Write it, then re-extract: the row reads `=`.
5. `[agent]` **Film, mixed studios.** Clear one chip. The results step lists only its parts, hands
   off to `WritebackBatchDialog`, and afterwards the film shows the other studio alone.
6. `[human]` **Undo feel.** Clear, then pick `·file`, on the Media page. The card returns with no
   flash of `+ Add studio` beyond one frame.

**Live run, 2026-09-29** (`backend-493-9300`: a scratch copy of the stress fixture with `studio` as
a replace field over `Publisher`, `Label`):
- **Item 1 passed.** The chip's class string is identical to `PersonPicker`'s, ink on `surface-2`
  with a muted `×`. The `aria-label` is as specified. After the clear the modal closed, the studio
  card was gone, and focus sat on `+ Add studio`.
- **Undo.** Reopening gave "Add studio" with no Linked now section. That run found the lone
  `·file` chip hidden (`StudioPicker` showed chips only when there were more than one); it now
  shows after a clear. Clicking it restored the studio (`file` standing, `in_sync: true`).
- **Item 5 passed.** On a film with scenes on `stress studio 001` ×2 and `QA Beta Studio` ×1,
  clearing `stress studio 001` cleared exactly those two, focus went to "2 queued for
  writeback", and the third kept its studio.
- **Items 2–4 not run live.**
  - Item 4 (cockpit) can't run on this fixture: its containers are lowercase `mp4`, so no field has
    a write target. The API test pins the cleared row's `write_target`.
  - Items 2 and 3 are covered by `run()`'s shared busy, error and conflict path and the API
    collision test.

### 22.7 Mutation checks

**Run 2026-09-29: all six turned their named test red** (the five below plus "validator admits
`all`" → `TestValidClearTagName`). Each should turn a named test red:

- Drop the `clear` requirement (accept an empty manual value) → the §22.2 decode table fails.
- Build the cascade job as `Values: names` → the §22.3 cascade "no `enqueued` without `Clear`"
  assertion fails.
- Remove the `markWriteTargets` exception → the §22.2 write-target case fails.
- Delete only the write target in `buildBatch` → the §22.4 `Label`-only fixture fails.
- Drop the `studio_id` filter → the §22.3 part-3-untouched assertion fails.

### 22.8 Standing gaps

- The chip, focus order and busy state are live-QA only (no component harness, HOLODEX-395).
- A cleared studio leaves `/studios` but is not deleted; the sweep, not the clear, decides deletion
  (HOLODEX-535, `internal/repo/orphans_test.go`).
- A revert of a clear rewrites the old value (works today). A revert of an *added* tag is still
  skipped (HOLODEX-495).

## 23. Smart playlists, Play all and Shuffle (F75, HOLODEX-58 / 500 / 501, ADR-121)

[Spec](specs/smart-playlists.md) · [ADR-121](architecture/archive/ADR-121-smart-playlists-stored-query-and-runs.md) ·
[handoff](design/smart-playlists-handoff.md). This extends §14 (F69). A smart playlist is an F69 row
with a stored canonical `/media` query that re-runs on every read. A run (Play all / Shuffle) is
client-held state over an id list fetched once. Two things are new here. The filter grammar is
**persisted** for the first time. And a **public** playlist now evaluates a query for a visitor. Most
of the weight sits on those two.

The invariant behind every test below: **what the grid shows, what a run plays and what a smart
playlist holds are one set in one order, and no reader sees more through a playlist than through
`/media`.**

### 23.1 Risks, ranked

1. **A leak through a public playlist.** A visitor gets something from `GET /playlists/{id}` (or
   `/media/ids`) that the same visitor couldn't get from `/media`. There are three routes:
   - an owner-only input (`missing_facet`, a completeness sort) evaluated for a visitor (ADR-121 D4);
   - the smart read hydrating tiles without `redactFileMetadataForVisitors` (D3's shared helper
     exists to stop that drift);
   - a private smart playlist answering a visitor with anything other than the unknown-id 404.
2. **Silent broadening.** A stored query comes to mean *more* than it did, with nothing on screen to
   say so. The routes:
   - `videoFilterFromQuery` ignoring an unknown key, whether a typo at save or a mapped key that has
     since left `metadata-mappings.yaml`;
   - a deleted entity's clause being dropped;
   - a merge path that forgets `rewriteSmartPlaylistRefs`.
3. **Set disagreement.** What plays or saves isn't what's shown. The routes: the 500 cap surviving
   on an entity grid, the title box filtering client-side instead of folding into `q` (RD7), sort
   drifting between grid and playlist, and `HideFullFilmVideos` applied on one path only.
4. **A broken run.** Shuffle drops or repeats an item within a pass, a toggle moves the current
   item, repeat plays the same item back-to-back, or a reload autoplays (F69 RD6).
5. **Grammar drift.** A later change to an *existing* filter key's meaning reinterprets every stored
   query, because nobody bumped `query_version` (ADR-121 Consequences).

### 23.2 Go unit

- **`internal/api`, `canonicalPlaylistQuery` table (D2; risks 2, 5).**
  - Strips `limit`, `offset`, `seed` and `sort`. Each one alone gives `""`, and mixed in with a
    filter it leaves only the filter.
  - Normalises:
    - keys come out sorted;
    - `person=40&person=12&person=40` → `person=12&person=40` (numeric, not lexical: `person=9&person=10`
      keeps 9 first);
    - empty values are dropped;
    - the output is `url.Values.Encode`d.
  - Idempotent: `canon(canon(x)) == canon(x)` for every row of the table.
  - Order-insensitive: every permutation of a row's key/value pairs canonicalises to one string.
  - Accepts `missing_facet` and every *currently* filterable mapped key.
  - 400 on each of: an unknown key (`tagg=3`), a mapped key that isn't filterable, a mapped key
    removed by a mappings reload in the same test, and a non-numeric id facet (`person=abc`).
  - A bare query (no clauses) is accepted and stores `""`. That's "everything", spec Behavior detail.
- **`internal/api`, `TestCanonicalKeysMatchFilterParser` (risk 2).** The allowlist and the parser
  can't diverge, in the same spirit as §14's `TestValidSortMatchesOrderBy`. Both directions:
  - every allowlisted fixed key, given a sample value, makes `videoFilterFromQuery` return a filter
    that differs from the zero filter;
  - a reflection walk over the filter struct finds no settable field that no allowlisted key reaches.
  A new filter key added to the parser but not to the allowlist fails here, not in production.
- **`internal/api`, stored-query golden (risk 5).** `testdata/smart_playlist_queries_v1.golden`
  holds a fixed corpus of v1 query strings, each with the parsed filter serialised as JSON.
  - A change to how any existing key parses breaks the golden.
  - The failure message says to bump `query_version` and ship a stored-query migration, or else to
    regenerate the golden *only* if the change is additive.
  - This is the one test that makes ADR-121's "the grammar is persisted" consequence a guard rather
    than a reviewer's memory.
- **`internal/repo`, `rewriteSmartPlaylistRefs` table (D5; risk 2).** Seed four playlists: two smart,
  one snapshot (`query NULL`), one smart that doesn't reference the merged id.
  - Merging person 12 → 40 rewrites `person=12` to `person=40`.
  - `person=12&person=40` collapses to `person=40` (de-dup after rewrite).
  - **Substring safety:** merging person 1 → 40 leaves `person=12` alone. This proves the rewrite
    parses the query rather than string-replacing it.
  - `tag=12` is untouched by a *person* merge (key-scoped).
  - `studio=Acme` (mapped value) is untouched by a studio-id merge.
  - The snapshot playlist and the unrelated smart playlist keep their `updated_at` (only changed rows
    are written).
  - The rewritten string equals `canonicalPlaylistQuery` of itself (still canonical).
- **`internal/repo`, merge transactions (D5).** One test per path:
  - `MergePersonsWithAffectedVideos` in `aliases_test.go`;
  - `MergeEntitiesWithAffectedVideos` for studios in `identity_ops_test.go`.
  Each asserts the stored query names the survivor after commit. A forced failure later in the same
  transaction leaves the query unchanged (rolled back with the merge, not committed ahead of it).
- **`internal/repo`, stale check (D5).** Each of the following returns that `{key, value}` in
  `stale_refs` and **does not call the evaluator**:
  - a deleted tag;
  - a deleted person;
  - a deleted studio;
  - a deleted category;
  - a mapped key absent from the current filterable set.
  The evaluator is a counted fake, so "not evaluated" is asserted directly, not inferred from an
  empty list. The stored query string stays byte-identical.
- **`internal/repo`, Freeze (D1).** In one transaction under `writeMu`:
  - writes `playlist_videos` with `position` = the query's rank order;
  - nulls `query` and `query_version` together;
  - leaves `play_shuffled` as it was.
  A playlist where `query` and `query_version` disagree on NULL is never written by any repo method.
  Assert this after create, update, freeze and merge.
- **Migration.** Up then down then up on a DB holding F69 playlists:
  - existing rows read `query NULL`, `query_version NULL`, `play_shuffled 0`;
  - `TestPlaylistEndpoints` passes unchanged against the migrated schema.

### 23.3 API integration (real repo, `httptest`)

**`internal/api/smart_playlists_test.go`, `TestSmartPlaylistEndpoints` (one server, one walk, like
§14):**
- **Create.**
  - `POST {name, query}` returns 201 with `visibility: private` and the canonical `query` echoed.
  - `sort` is taken from the body.
  - `from_query` still produces an F69 snapshot with no `query`, so F69's `TestPlaylistSnapshot`
    passes untouched.
  - Visitor create → 401.
- **Refusals (all 400):**
  - an unknown key in `query`;
  - `sort: manual` on create;
  - `PATCH {sort: manual}` on a smart playlist;
  - add or remove membership on a smart playlist id;
  - `POST /freeze` on a snapshot playlist;
  - a body carrying both `query` and `from_query` (§23.8 Q2).
- **Live reads (P0-5).**
  - After save, tag a fixture video with the query's tag: the next `GET` lists it and `item_count`
    grows. No refresh call is made in between.
  - Trash it: it's gone. Restore: it's back.
  - A full-film video is hidden exactly as `/media` hides it.
- **Parity (risk 3).** This is the core assertion. For a small fixed corpus of queries (one per
  facet, one combined, one with `q`, the bare query) crossed with every non-`random` `MEDIA_SORTS`
  value:
  - the smart playlist's items across all pages equal `/media`'s items across all pages, in order;
  - `item_count` equals `/media`'s `total`;
  - the ordered ids equal `GET /media/ids` and equal the concatenated `/media` page ids.
  For `random`, the same seed gives the same order on all three paths, and the echoed seed is
  ≤ 2^53 (F69's JSON-number rule).
- **Edit filter (P0-8).** `PATCH {query}` re-canonicalises: a non-canonical body is stored canonical.
  Membership changes on the next read. A refused PATCH (unknown key) leaves the stored query
  byte-identical.
- **Freeze (P0-7).**
  - `POST /freeze` gives `query: null` and the same ids in the same order as the read just before it.
  - A newly matching video tagged after that does **not** appear.
  - `PATCH {sort: manual}` is now accepted.
  - Visitor → 401.
- **Always shuffle (P0-12).**
  - `PATCH {play_shuffled: true}` is owner-only (visitor 401).
  - A visitor `GET` on a public playlist carries `play_shuffled: true`.
  - Display `items` order is unchanged by the flag.
  - Works on an F69 snapshot playlist too.
- **Lists and pickers (P0-2, P0-6).**
  - `GET /playlists` marks smart rows.
  - The *Add to playlist* target list (whatever `PlaylistPicker` reads) excludes smart playlists.
- **Merge and delete (P0-9), end to end through the merge endpoints.**
  - Person merge 12 → 40: the stored query names 40, and membership equals `/media?person=40`.
  - Same for a studio merge.
  - Delete a referenced tag: the response is `stale_refs: [{key: "tag", value: "<id>"}]`, `items: []`,
    and an unchanged `query`.

**`TestSmartPlaylistVisibility` (P0-10, D4; risk 1). Every case runs as a visitor (no token) unless
noted:**
- **Private:** a private smart playlist gives a 404 **byte-for-byte equal** to the unknown-id 404
  (§14's rule, re-proved on the smart path). That includes a private playlist whose query has stale
  refs or owner-only inputs. Visibility is checked before both, so neither `stale_refs` nor
  `owner_only` can confirm the playlist exists (ADR-121 D3, security review 2026-09-30).
- **Public parity:** a public smart playlist's visitor response items equal a visitor `/media` call
  with the same query, **tile JSON byte-for-byte**. That is what proves the shared redaction helper,
  not just the id set. Run it on a fixture video that carries owner-only file metadata, so a
  missing redaction shows up as a diff.
- **D4 refusals, at each entry point (all 400):**
  - create public + `missing_facet`;
  - `PATCH {visibility: public}` on a `missing_facet` query;
  - `PATCH {query: …missing_facet…}` on a public playlist;
  - `PATCH {sort: <completeness sort>}` on a public playlist.
  The same four as owner on a *private* playlist are accepted.
- **D4 read-time re-check:** a row written straight through the repo as public + `missing_facet`
  (bypassing the API guard) gives a visitor `stale_refs: [{kind: "owner_only"}]` and **zero items**.
  It never returns items.

**`GET /media/ids` (D7), in `completeness_browse_test.go` beside the existing `listMedia` gate:**
- `missing_facet` and a completeness sort without a token give **401**, matching
  `completeness_browse_test.go:123`'s `listMedia` behaviour.
- Owner: the ids equal `/media`'s order for every sort.
- Drains first under `missing_facet` (HOLODEX-649, `TestMissingFacetReadsDrainFirst` in
  `media_ids_test.go`). Fill a poster gap, then read with no other read in between. The video has
  left `/media/ids?missing_facet=poster_url` and the smart playlist's `item_count` on `/playlists`.
  Mutation-checked: drop the facets from either `drainForFilter` call and the test fails.
- A full-film video `/media` hides is absent from `/media/ids` too. This proves the shared
  `mediaFilterFor` builder (ADR-121 D3) rather than a bare `videoFilterFromQuery` call.
- Uncapped: on the 600-video tag fixture below it returns 600 ids.

**HOLODEX-501, entity grids through `/media` (P0-1, D6). Lands and is tested before 500/58:**
- **Characterisation first, then removal.** While the bespoke path still exists, assert that for
  every fixture person, tag and studio with ≤ 500 videos, the embedded list equals `/media?<facet>`
  across pages in the same order. That makes the owner's 2026-09-30 parity check a test. It's then
  deleted *with* the bespoke path.
- A fixture tag with 600 videos: `/media?tag=` `total` = 600 across pages.
- `q` on a facet: `/media?tag=X&q=foo` is the subset of `tag=X` whose titles match.
- The MCP tools, and any other readers of the embedded entity video lists (ADR-121 action item 6),
  keep a passing test. If none reads the lists, removing the embed is a pure deletion and the API
  test asserts the field is gone.

### 23.4 SPA unit (Vitest)

- **`web/src/lib/run.test.ts`, the run module (D7; risk 4). Every function is pure, with storage
  and fetch injected.**
  - **`shuffle(ids, seed)`:**
    - output is a permutation (same multiset, same length) and the input isn't mutated;
    - same seed gives the same order;
    - two fixed seeds give different orders on 20 ids;
    - `[]` and `[x]` pass through unchanged.
    - **Unbiased:** over 20 000 seeds of `[0..4]`, each value lands in each position within ±5 % of
      uniform. This is the test that catches the classic off-by-one, `j = rand·i` instead of
      `rand·(i+1)`.
  - **Toggle (RD11):**
    - on: `history` and the current item are identical before and after, and the remaining items
      are a permutation of the remaining items before;
    - off: the remaining items are in `ids` index order;
    - off then on: a different order (new seed);
    - no item in `history` reappears before the pass ends;
    - *Previous* walks `history` in the order played, across two toggles.
  - **Repeat (RD12):**
    - repeat off: `ended` on the last item does nothing (F69);
    - repeat on: the injected fetch is called again at the pass end;
    - an id added to the source mid-pass is in the next pass;
    - a shuffled pass gets a new seed;
    - the new pass's first item ≠ the item that just ended, checked over many seeds;
    - with `n = 2` that forces the swap every time;
    - `n = 1` is §23.8 Q4;
    - the success metric: a 3-item shuffled run walks 7 items with no back-to-back repeat.
  - **Mode entry:**
    - `play_shuffled` starts runs from a playlist's tiles in shuffle mode (RD13);
    - a `random`-sorted source gives the same order for Play all and Shuffle (RD10: the server order
      is used, no second permutation).
  - **Persistence:**
    - round-trip through a fake `sessionStorage`;
    - if storage throws or is empty, the run rebuilds from the URL source (`from=` / `playlist=`)
      **with no autoplay intent**;
    - the seed never appears in a grid URL.
- **`playlistContext.test.ts` → run-source tests.** F69's `?playlist=&seed=` becomes a
  playlist-source run (D7). **Every existing assertion is ported case for case**, the
  play-intent-consumed-once and reload-never-autoplays cases above all. Old `?playlist=` links still
  parse. Deleting a case to make the port fit counts as a regression.
- **`filters.test.ts`, the grid's query (RD1, RD7).** The query the grid-header actions read is
  built by the same serialiser as the URL the grid fetched; assert equality over the existing
  filter fixtures. On an entity page the title-box value appears as `q`. The run's `from=` equals
  the server's canonical form for the same filters, so a reload doesn't fork the source.
- **`api.test.ts`.** `createSmartPlaylist`, `updatePlaylist({query | play_shuffled})`,
  `freezePlaylist` and `mediaIds` each use `redirect:'manual'`. This also closes §14's standing gap
  for the F69 calls.

### 23.5 Browser harnesses

- **Geometry (§12), extended to the new surfaces.**
  - The count line with the split button on browse, person, tag, studio and film, and the run strip
    with its shuffle and repeat toggles.
  - Phone width (375) and desktop.
  - Asserted: no horizontal overflow; the split button's two halves share one row and one border
    box; the run label truncates rather than wrapping the strip.
- **Navigation (§20.6).**
  - *Play all* lands on `/media/{first}?run=…`. A reload keeps the strip at the same position with
    **no autoplay**.
  - Back returns to the grid at its scroll position (ADR-118 interplay).
  - The `<video>` element is the same object before and after *Next* (the dynamic half of §14's
    element identity, muted per the dev-silence rule).
- **`playerElement.test.ts` keeps passing.** If the run work restructures `routes/media/[id]`, the
  one-`<video>`-outside-every-block shape still holds.

### 23.6 Live QA (Cinémathèque only; numbered and tagged)

Handoff QA 1–8, plus the spec's leading success metrics:

1. `[smoke]` Count line + *Play all ▾* on browse, person, tag, studio and film. None on search,
   Related or Recently Added. A visitor sees *Play all* and never *Save as playlist…*. (handoff 1, P0-2)
2. `[smoke]` *Play all* from each of the five sources reaches the last item with zero clicks after
   the first, using short fixture clips with the dev tab muted. (P0-3, success metric)
3. `[agent]` Browse ⋯ no longer lists *Save as playlist…*; the count line does. (handoff 2)
4. `[agent]` The save form defaults to Smart, and Snapshot makes an F69 playlist with no chip.
   Smart's toast count equals the grid's count. (handoff 3, P0-4)
5. `[agent]` Run strip toggles: `aria-pressed` flips, the current item stays put, and "· shuffled"
   appears. (handoff 4, P1-4)
6. `[agent]` Smart page: chip, *Edit filter* round-trips to the same grid, no *Manual order*, and
   *Freeze* removes the chip. (handoff 5, P0-7, P0-8)
7. `[agent]` *Always shuffle* on: the main half reads *Shuffle* and the menu offers *Play in order*.
   A visitor on a public copy gets a shuffled run. (handoff 6, P0-12)
8. `[agent]` Stale notice for a deleted tag; the visitor variant has no actions. (handoff 7, P0-9)
9. `[agent]` The 600-video tag shows the same count on its page, in its Play all run (`n of 600`),
   and in a smart playlist saved from it. (success metric)
10. `[agent]` Shuffle on a 20-item grid, twice: two different orders, each with all 20 once. The
    grid stays date-sorted. (P0-11)
11. `[human]` The split button reads as one control on both variants, and the caret divider is
    visible on the solid variant. (handoff 8)
12. `[human]` PiP opened on item 1 is still open on item 2 of a *grid* run, not only a playlist run.
    (P0-3, F69 P0-9)

### 23.7 Mutation checks (run once the code exists)

Each should turn the named test red:

- Let `canonicalPlaylistQuery` pass unknown keys through → the §23.2 400 table.
- Stop stripping `sort` → the §23.2 strip rows, and §23.3 parity (sort would live in two homes).
- Rewrite refs by string replace → the §23.2 substring-safety row.
- Drop the rewrite call from `MergeEntitiesWithAffectedVideos` → the §23.2 studio merge-path test.
- Evaluate a stale query with the dead clause dropped → the §23.2 stale "not evaluated" assertion.
- Hydrate smart tiles without the shared redaction helper → the §23.3 visitor tile byte-equality.
- Serve `/media/ids` without `listMedia`'s owner gate → the §23.3 401 rows.
- Build `/media/ids`' filter with a bare `videoFilterFromQuery` → the §23.3 full-film row.
- Run the stale check before visibility → the §23.3 private-with-stale-refs 404 row.
- Remove the D4 read-time re-check → the §23.3 repo-bypass row.
- Off-by-one in Fisher–Yates → the §23.4 bias test.
- Reshuffle `history` on toggle → the §23.4 toggle-on row.
- Skip the first-item swap on repeat → the §23.4 `n = 2` row.

### 23.8 Decisions the tests pin (owner-confirmed 2026-10-01)

The spec and ADR were silent on these. The owner confirmed every default below on 2026-10-01, and the
tests pin them.

1. **A video's detail `playlists` list.** F69 lists the playlists a video belongs to. Does a video
   that *matches* a smart playlist list it? Default: **no**. Membership is computed, and evaluating
   every smart query per detail view is the cost D3 declined. The tests assert smart playlists are
   absent from it.
2. **`{query, from_query}` together** → 400. They mean opposite things.
3. **`POST /freeze` on a snapshot playlist** → 400, not a no-op 200.
4. **Repeat with one item.** RD12's "never starts with the item that just ended" can't hold. Default:
   repeat replays it (a one-item loop). The alternative is to disable repeat at `n = 1`.
5. **The owner reading a public playlist whose query is owner-only** (only reachable through a
   repo-level write). D4 says the playlist reports `owner_only` "instead of returning anything".
   The tests apply that to **every** reader, owner included, so the notice shows and the owner fixes
   the playlist.

### 23.9 Coverage targets and standing gaps

**Target:** every P0 acceptance checkbox and both P1 run rows (P1-4, P1-5) trace to a named Go or
Vitest test, or to a §23.6 item. The merge, stale and visibility rows are Go-tested, never QA-only
(spec success metric). The run module stays pure and is fully covered under Vitest, as the
component harness doesn't exist (HOLODEX-395).

**Story split:** §23.3's HOLODEX-501 block ships with 501. §23.4's run module, `/media/ids` and
§23.5 ship with 500. The rest ship with 58.

**Gaps:**
- `PlaySplitButton`, the save form, the run strip toggles and the smart page are live-QA only (no
  component harness, HOLODEX-395, as in §14 and §22).
- A run is per-tab. Two tabs running the same source aren't tested, and none is planned (D7: the run
  is disposable view state).
- Live-evaluation cost is unmeasured. D3 defers a cache "until a measured slow read", so add a
  non-gating `BenchmarkSmartPlaylistRead` over the stress fixture's largest facet. That makes the
  measurement exist before anyone argues for the cache.
- Safari's autoplay after a run hand-off is a §14 human item, unchanged.

### 23.10 Jump to a position (RD14 / P0-13, HOLODEX-564)

[Handoff](design/run-position-jump-handoff.md). The run strip's `n of N` opens a list of the whole
run, fed by `POST /media/brief`, a read by arbitrary id. **Risks, ranked:**

1. **A leak through the brief.** It returns a title for a video `GET /media/{id}` would 404, or
   carries a field a visitor can't otherwise see. The id list comes from the caller, so the gate has
   to be per item.
2. **Wrong item.** The list's position *n* isn't the run's *n*th item, in a shuffled run in
   particular, or a title match loses its run position.
3. **A list that can't reach the end of a long run.** Virtualisation draws the wrong slice, or the
   wheel scrolls the page instead.

| Layer | Test | Pins |
|---|---|---|
| API | `TestMediaBrief_RequestOrderAndGating` | request order (not a sort); soft-deleted and unknown ids left out; a repeated id once; asked as a visitor |
| API | `TestMediaBrief_Bounds` | an empty list is 200 and empty; 1001 ids is a 400 |
| Vitest | `runJump.test.ts` | digits are a 1-based position, out of range is refused, anything else is title words; matches keep run order and positions in a shuffled order; the virtual window and centring clamp at both ends |
| Live QA | below | everything the component wires together |

The response struct has no file-metadata fields, so there's nothing to redact and no redaction call
to forget. That is why risk 1 has no redaction test.

**Live QA** (Cinémathèque, `backend-stress` 183-item browse run; verified 2026-10-11):

1. `[agent]` `n of N` has a dashed underline and opens the list centred on the playing item, marked
   with the gold bar and `▶ now`.
2. `[agent]` Wheel over the rows: the list scrolls and the page doesn't. The drawn rows follow
   (16–37 after five notches).
3. `[agent]` Type `142`: the list centres and highlights #142 without filtering. Enter plays it and
   the strip reads `142 of 183` in the same run. *Previous* then goes to 141 (spec RD14).
4. `[agent]` Type `baseline`: 4 matches at their run positions, match underlined, caption
   "4 matches".
5. `[agent]` ↓ from the box focuses a row with exactly one row at `tabindex=0`, ↑ on the first row
   returns to the box, and Esc closes and focuses the trigger.
6. `[agent]` `500` shows "Pick a number from 1 to 183" in `text-warn`.
7. `[agent]` At 375px the list spans the strip, the length column is hidden, and there's no
   horizontal scroll. At 650px with the trigger pushed right, the panel stops 16px from the edge.
8. `[human]` A screen reader announces the trigger as "Go to a position, n of N", and each row as
   "position, title, length".

**Gaps:** the popover has no component harness (HOLODEX-395, as in §14 and §22), so items 1–7 are
live QA. The wheel's containment at the ends is browser behaviour (`overscroll-behavior: contain`)
and is checked by eye only.

## 24. Duplicate videos (F76, HOLODEX-521)

[Spec](specs/duplicate-videos.md) · [architecture](architecture/entity-identity.md) (computed on
demand, not queued) · [handoff](design/duplicate-videos-handoff.md). Two live files matched to the
same provider item are a pair; the owner keeps one (the other goes to Trash and their work carries
over), keeps both, or labels them as editions or parts. Clearing an emptied edition also made
edition a clearable field everywhere (RD9). Most of the weight sits on the carry-over: it is the one
step that writes to six tables for the owner in one go.

### 24.1 Risks, ranked

1. **Lost or wrong work on keep one.** A playlist place, film link or edit vanishes at purge, or the
   kept copy's own choice is overwritten. Guard: additive-only SQL, part and edition never carry,
   one transaction.
2. **A carried decision that blanks or swaps a field.** A decision pinned to a provider the kept copy
   isn't matched to (or a film it isn't linked to) resolves to nothing; one pinned to a provider
   that matched the kept copy to a different item shows that item's value (HOLODEX-645). Guard:
   `carryDecisionOK`.
3. **The confirm lies.** It lists what would move, then something else moves. Guard: preview and
   apply share `planCarry`.
4. **A stale pair acted on.** A side was trashed, re-matched or kept-both since the panel loaded.
   Guard: liveness re-checked inside the write transaction (409).
5. **A clear that comes back.** An emptied edition reappears from the file tag or filename, or the
   file tag survives writeback. Guard: the cleared decision, and the per-container delete proof.
6. **Two parts treated as copies (HOLODEX-644).** Files already labeled Part 1 and Part 2, or two
   editions, are listed, and Keep this one trashes a real part. Guard: one RD6 filter shared by the
   list, the lane counts, compare and the verbs (409 on a stale page).
7. **A loose file-facts rule floods the queue, or a tight one misses retitled copies
   (HOLODEX-645).** The 0.25% band was set from a hand check of the live library, so its edges are
   pinned exactly: 0.2% and exactly 0.25% pair, 0.3% and a one-second duration difference don't.
   Unread facts (0 or an empty codec) never pair.

### 24.2 Go unit (`internal/repo/video_pairs_test.go`)

- **Detection (P0-1):** a pair lists for one provider's shared id; the same id from another provider
  doesn't pair; trash removes it and restore brings it back; re-match removes it; `active = 0`
  removes it; the newest memo wins over an older row a narrower re-enrich left behind; three files
  give three pairs; the pair carries the provider item's title.
- **Keep both (P0-6):** durable across a re-match; `HardDelete` drops the keep-separate row.
- **Keep one (P0-4/5):** the preview equals what moved; playlist place taken at the trashed copy's
  position, and a playlist holding both is unchanged; the scene link moves with its number while
  the kept copy's own film link stands; the kept copy's title edit wins; collection, curation and
  a not-applicable mark carry; part and edition never carry; a file-sourced tag is upgraded to
  manual; the trashed copy keeps its own decisions (restore is lossless).
- **Unreadable decisions:** a provider decision the kept copy can't read stays behind; a readable
  provider decision and a film decision whose link moves both carry.
- **Atomicity:** a trigger that aborts the trash step leaves the playlist place, the carried
  decision and the trashed copy's liveness all untouched.
- **Not live:** keep one and label both return `ErrVideoPairNotLive` on a non-pair.
- **Labels (P0-7/8):** labeling sets the value, leaves a blank side untouched, and resolves the pair.
- **File facts (RD10/RD11, `video_pairs_facts_test.go`):** the band's edges (0.2% and exactly 0.25%
  pair; 0.3%, a one-second gap, another resolution or codec, and an unread codec don't); unread
  files never pair; a facts pair lists despite different provider matches; a pair found by both
  signals lists once with both flags and the shared title; keep both and keep one work on a
  facts-only pair; a re-encoded side leaves the queue; `VideoMatches` returns each side's current
  match and title; a decision pinned to a provider that matched the two copies to different items
  stays behind on keep one (preview agrees), while one pinned to a provider they share carries.

### 24.3 API integration (`internal/api/duplicates_video_test.go`, real repo, `httptest`)

- Owner gate: all five routes 401 without a token.
- List: the row title is the provider item's title; side facts come from the file.
- Compare: `can_label_*` follow the mapping; `file_name` and `if_kept` present; a non-pair 404s.
- Keep one: same ids 400; success returns `carried`; a second keep on the resolved pair 409s.
- Keep both: 204 and the pair is gone.
- Label validation: unknown field, both editions empty, equal parts, a missing part, a non-number
  and zero all 400; valid parts 204.
- Clear: emptying a side that shows an edition stores it as cleared (RD9); an unmapped edition 409s;
  the media decision API now accepts a clear on edition and still refuses one on title.
- Labeled apart (RD6, HOLODEX-644): different parts or editions, from a file tag or an owner edit,
  leave the list and the Videos count, and compare 404s; the same part ("2" and "02"), the same
  edition (any case) and a label on one side stay listed. Keep one and label 409 on a labeled-apart
  pair, and clearing one part brings the pair back.
- File facts (HOLODEX-645, `duplicates_video_facts_test.go`): each row's `shared_match` /
  `same_facts` follow the signal; a facts-only row falls back to the first file's resolved title;
  the Videos count includes it; compare names each side's match and sets `matches_differ` only when
  one provider matched the two files to different items; keep one works on a facts-only pair.

### 24.4 Per-container file proof (`-tags integration`, `make test-image`)

`internal/writeback/edition_clear_integration_test.go`, `TestEditionClear_RealFiles`: plants an
edition (MP4 `XMP-prism:Edition`, Matroska `EDITION`), clears it through `ClearTagNames` + each
backend's write, and asserts no `Edition` remains, Title is untouched and no placeholder reached the
file. **Run 2026-10-08 locally:** MP4/exiftool and Matroska/ffmpeg passed; Matroska/mkvpropedit
skipped (not installed) and needs `make test-image`.

### 24.5 SPA unit (Vitest)

- `videoPairs.test.ts`: the `4K · 34:14` summary; fact-row presence (a row when either side has a
  value, a blank cell otherwise; Edition and Part only when set); media-page formats; work and
  carry-over lines; the label validation copy; the focus ladder; `pairReason` for each signal;
  `matchSummary`; the Matched to row's presence and place before Your work.
- `verdictOwnership.test.ts`: the video panel renders the row's `verdicts` and `keepThis` snippets,
  carries no resolving call, and the row styles Keep both as the ghost and Keep this one as the pill.

### 24.6 Live QA (Cinémathèque; no component harness, §16)

1. `[agent]` Videos group renders last, `?type=video` filters to it, row title is the provider's.
2. `[agent]` Fact table aligned, posters fall back to the themed empty frame, folder keeps the
   path's own separators.
3. `[agent]` Label as parts: equal numbers show the error; valid numbers save, the pair leaves and
   focus lands on the next disclosure.
4. `[agent]` Keep this one: the confirm names the trashed file and lists only what moves (or says
   nothing does); confirming trashes it and removes the pair.
5. `[agent]` 375 px: both columns side by side, no horizontal scroll, footer actions on one line.
6. `[human]` Compare the built page against the approved mockup (handoff §3d).
7. `[agent]` (HOLODEX-645) Each row's reason reads per its signal, and the Videos intro names both.
8. `[agent]` (HOLODEX-645) A facts pair with disagreeing matches shows the Matched to row and the
   muted "These files are matched to different items." line under the table.

**Live run, 2026-10-08** (`backend-stress-dup`, a copy of the stress fixture with three seeded
pairs): items 1–5 passed; the run found and fixed a broken-image glyph, Windows backslashes in the
folder and a whole-page failure when the video read fails. Item 6 is the owner's.

### 24.7 Mutation checks (run 2026-10-08, each turned its named test red)

- `carryDecisionOK` always true → `TestVideoPairs_KeepOneSkipsUnreadableDecisions`.
- Part/edition exclusion emptied → `TestVideoPairs_KeepOneCarriesWork`.
- `edition` dropped from `clearableFields` → `TestVideoDuplicates_EditionClearableEverywhere`.
- Keep-one liveness check skipped → `TestVideoPairs_KeepOneNotLive`.
- Playlist carry ignoring the kept copy's membership → `TestVideoPairs_KeepOneCarriesWork`.
- `labeledApart` always false (run 2026-12-03) → the four labeled cases of
  `TestVideoDuplicates_LabeledApartNotListed` and `TestVideoDuplicates_LabeledApartGuardsVerbsAndReturns`.
- Size tolerance tightened from ×400 to ×401 (run 2026-12-03) → `TestVideoPairs_SameFactsRule/sizes_exactly_0.25%_apart`.
- A pair found by both signals not flagged `SameFacts` → `TestVideoPairs_SameFactsAcrossSignals`.
- `matchesDiffer` always false → `TestVideoDuplicates_SameFactsReasonAndMatches`.
- Same-item check dropped from `carryDecisionOK` → `TestVideoPairs_KeepOneSkipsDecisionsAcrossDisagreeingMatches`.

### 24.8 Standing gaps

- Unmatched copies are found only when they are the same encode (file facts, RD10). A re-encoded
  copy with no shared match stays invisible until frame signatures exist (spec P2-2, HOLODEX-520).

### 24.9 Closed since merge (2026-10-09)

- The mkvpropedit edition-clear case ran under `make test-image` and passed
  (`TestEditionClear_RealFiles/Matroska/mkvpropedit`).
- Purge no longer orphans a video's per-entity rows (HOLODEX-547): migration 0060's
  `videos_ad_entity_rows` trigger deletes its enrichment, decisions, curation and not-applicable
  rows, and a one-time sweep removed earlier orphans. `TestMigration0060VideoEntityRows` covers
  both; dropping the trigger or the sweep each turns it red.
- Keyboard order inside the panel and the Escape order (editor, then panel) are live-QA only.

## 25. Video file maintenance — flip horizontally (F77, HOLODEX-556)

[Spec](specs/video-file-maintenance.md) · [architecture](architecture/file-maintenance.md) ·
[handoff](design/video-file-maintenance-handoff.md). This is the first feature that **rewrites a
file's picture** and the first that **holds a second copy of a media file**. Every risk is data loss
or a silent change, so most of the weight sits in real-file tests inside the built image, not in
mocks.

### 25.1 Risks, ranked

1. **Silent metadata loss.** The new file replaces the original while missing a tag, a stream, a
   chapter, an attachment or cover art. ffmpeg and mkvmerge both exit 0 when they do this. The
   verification gate is the only guard, so **the gate itself must be tested adversarially**: hand it
   a bad candidate and confirm it refuses.
2. **Losing the original.** A crash between the two renames, a sweep that deletes `.holodex-orig`, an
   expiry that fires early, a restore that crosses volumes, or a purge that leaves the held file
   behind.
3. **A wrong-but-valid output.** The picture isn't actually mirrored, a cover-art stream got
   flipped, the colour or pixel format drifted, the length drifted, or the audio slipped out of sync.
4. **Interleaved writes.** A tag write and a flip run on the same file at once, so one overwrites
   the other's rename.
5. **Lane starvation.** A flip blocks tag writes for other files, or the reverse.
6. **Exposure.** A visitor, or the owner with Admin mode off, sees or triggers maintenance.

### 25.2 Fixtures (synthesized in-test; nothing committed)

Each fixture is built with ffmpeg `lavfi` inside the test's temp dir, in the §3.1 style. The picture
source is **`testsrc2` with a `drawbox` in the top-left quadrant only**, so a flip is detectable from
a single pixel region. The verifier is not the oracle; the box is.

| ID | Container | Video | Also carries | Proves |
|---|---|---|---|---|
| M1 | MP4 | H.264 yuv420p | AAC stereo, `mov_text` subtitle, 3 chapters, cover art (`attached_pic`), XMP `Edition`, iTunes title/genre | MP4 path, cover art not flipped, XMP restored |
| M2 | MP4, **fragmented** (`-movflags frag_keyframe`) | H.264 | AAC, tags | Output comes out progressive with tags intact |
| K1 | MKV | HEVC yuv420p10le, BT.2020/PQ, HDR10 mastering + MaxCLL | 2 audio tracks (eng/jpn), SRT subtitle, a font attachment (any bytes, `application/x-truetype-font`), 3 chapters, global + track tags at levels 50/70/30, a Holodex-written `PUBLISHER` | mkvmerge path, track order and flags, `_STATISTICS` recompute, HDR carry-over |
| K2 | MKV | VP9 | Opus, tags | VP9 row of the encoder table |
| K3 | MKV | AV1 (libsvtav1) | Opus | AV1 row |
| K4 | MKV, video **not** track 0 | H.264 | audio first, then video | `<n>` index selection and `--track-order` |
| R1 | MKV | MPEG-2 | — | Unsupported-codec refusal |
| R2 | MKV | none (audio only) | — | No-video refusal |

Dolby Vision can't be synthesized. Its refusal is a unit test over a captured ffprobe JSON
(`dovi_configuration_record` side data).

### 25.3 Go unit

- **`internal/maintenance/encoders_test.go`.**
  - The table maps every supported codec to exactly one invocation.
  - Each invocation pins `-pix_fmt` and all four colour flags from the probe.
  - HEVC with HDR10 side data yields `-x265-params` carrying `master-display` and `max-cll`.
  - Unknown codec, Dolby Vision, and an encoder missing from a stubbed `ffmpeg -encoders` list each
    give `ErrUnsupported` with the reason the dialog copy needs.
- **`internal/maintenance/args_test.go`.**
  - Golden argv for MP4 and MKV, including `<n>` when cover art or audio precedes the video, so the
    filter never targets `attached_pic`.
  - For MKV: `--no-global-tags --no-track-tags --no-chapters` on the intermediate, `-d !<n>` on the
    original, and `--track-order` restoring position.
  - No shell anywhere; paths only from the row.
- **`internal/maintenance/verify_test.go` (table, probe JSON in, rule out).** One failing case per
  output-contract rule, each asserting the rule it names:
  - a dropped stream;
  - reordered streams;
  - a changed language or default flag;
  - a changed copied-stream packet digest;
  - a missing tag, a changed tag value, and an extra tag (ffmpeg's `encoder`);
  - a missing chapter;
  - changed width, pix_fmt or colour primaries;
  - duration off by two frames.

  It also pins the exceptions (spec rule 4, architecture):
  - `_STATISTICS` tags differing on the re-encoded track **pass**;
  - the same tags differing on a *copied* track **fail**;
  - writing-application differences pass;
  - MP4 `ftyp` brand differences (`major_brand`, `minor_version`, `compatible_brands`) pass, and
    the same keys differing in Matroska fail;
  - in MP4, an `encoder` (CompressorName) that differs or appears on the re-encoded stream passes.
    The same tag on a copied stream fails, and so does the same change in Matroska.

  Duration off by under one frame passes. Flip relaxes no rules; a stub op that relaxes `width`
  passes only a width change.
- **`internal/maintenance/swap_test.go`** (temp dir, fake renamer that can fail at each step).
  - Happy path leaves `path` = new bytes, `.holodex-orig` = original bytes, row `held`.
  - Failure injected after the row insert, after rename 1, and after rename 2; then
    `RecoverSwaps` runs. Each case asserts the file at `path` is one complete version, no bytes are
    lost, and the row's final state matches the §"swap" table.
  - **Second op while held:** `.holodex-orig` keeps the *first* original's bytes and `expires_at` is
    unchanged.
  - Restore and discard each delete the row only after the file operation succeeds.
- **`internal/writequeue` lanes.**
  - `ClaimNextWriteback(kind)` returns only that kind.
  - With a `running` maintenance row for video A, a pending write for A is skipped, a pending write
    for B is claimed, and A's write is claimed once the maintenance row finishes. The reverse holds.
  - Enqueueing a second maintenance row for A while one is pending or running is refused.
  - `RecoverRunningWritebacks` resets both kinds.
- **Boot order:** swap recovery runs before `sweepOrphans` (a `.holodex-new` referenced by a
  `swapping` row survives the boot). The sweep never removes `.holodex-orig`.
- **Expiry pass:**
  - fake clock; a row exactly at `expires_at` is discarded, one second before is not;
  - an undeletable file keeps its row and records a failed `job_runs` entry;
  - `maintenance_hold_days` is read from config with a default of 7.
- **Scanner:** a `.holodex-orig` next to a scanned `.mkv` is never ingested. This test fails if
  anyone adds the suffix to `mediaExts`.
- **Purge:**
  - With `RemoveFiles` on, purging a video with a `held` row unlinks both the current file and
    `.holodex-orig`.
  - With it off, no file is deleted: `.holodex-orig` is renamed back over the current file, so the
    path holds the original bytes.
  - In both cases the `held_originals` row is gone.
- **Redaction:** a visitor's media payload carries no `kind`, no maintenance pending or failed
  state and no held-original block. The owner's carries all three. This sits beside the existing
  `redactWritebackStatusForVisitor` test.
- **Hardening:**
  - a symlinked `.holodex-new` or `.holodex-orig` is refused before any write or rename;
  - the preflight probe uses `O_EXCL`, so a pre-existing `.holodex-probe` is never truncated;
  - golden argv carries `-nostdin -protocol_whitelist file -f <demuxer>`;
  - a `held_path` that disagrees with `file_path + ".holodex-orig"` is refused by restore, discard,
    expiry and purge.

### 25.4 API integration (real repo, `httptest`)

- Every maintenance route returns `401` to a visitor and to an owner session with Admin mode off
  (the `requireOwner` table gains the new routes).
- **Preflight.**
  - Read-only directory (chmod 0555 on Unix; skipped on Windows) → `ok:false` with the read-only
    reason.
  - A stubbed free-space function below `1.5 × size` → `need_bytes` and `free_bytes` populated.
  - Missing file and soft-deleted video → refused.
  - **Enqueue re-runs preflight:** a preflight that passes, then the dir goes read-only, then enqueue
    → refused, and no row is created.
- **Status.** The media payload reports `kind` alongside pending and failed, so the page can tell
  "flipping" from "writing to file".
- **Held status.** The payload exposes `held: {created_at, expires_at}`; it disappears after discard
  or restore.
- **Retry and Dismiss** act on failed maintenance rows exactly as on write rows.

### 25.5 Per-container file proof (`-tags integration`, `make test-image`)

`internal/maintenance/flip_integration_test.go`, `TestFlip_RealFiles`, runs inside the built image
(real ffmpeg, mkvmerge, exiftool). For each of M1, M2, K1–K4:

1. Flip it through the real worker.
2. **Mirror oracle:** decode frame 0 of the original, `hflip` it to PNG, and compare it with frame 0
   of the output; PSNR > 40 dB. Also check that the drawbox region moved to the top-right.
3. **Cover art oracle (M1):** the cover art stream's bytes are unchanged, i.e. it was not flipped.
4. **Metadata oracle, independent of `Verify`.** `exiftool -a -G1 -j` and `ffprobe` dumps of the
   original and the output are diffed by the test's own code, with only the documented exceptions
   allowed.
5. **K1:** the font attachment, both audio tracks, the subtitle and every tag level survive. The
   video track's `_STATISTICS` tags match the new stream's real byte count, not the old one. Mastering
   display and MaxCLL are present on the output.
6. **A/V sync:** the first audio packet's pts offset relative to the first video pts is unchanged.
7. Restore returns the original bytes; discard leaves only the flipped file.

Then **gate adversarial cases on real files**: feed `Verify` a real candidate damaged by
`mkvpropedit --tags global:` (tags dropped) and one remuxed by ffmpeg without `-map_metadata`. Each
is refused, and the original is untouched (hash before and after).

Then **refusals**: R1, R2, and K1 with `mkvmerge` removed from PATH, each refused at preflight
before any temp file appears.

**Runtime budget:** fixtures are 2 s at 320×240, so the matrix stays under about 60 s in the image.

### 25.6 SPA unit (Vitest)

`web/src/lib/maintenance.test.ts` covers the pure helpers the page uses:
- state selection from the payload: rest, queued, running, held, failed, restoring;
- the held-expiry date format ("17 Oct", and the year only when it isn't the current year);
- GB formatting to one decimal place;
- refusal-reason → copy mapping, one case per §3 row of the handoff, with no raw stderr passed
  through.

### 25.7 Live QA (Cinémathèque; numbered and tagged)

Run against the dev server (`web`), never a backend port, because the dev environment must not emit
audio. Use a testbed whose media mount is read-write and holds a disposable copy of M1 and K1.

1. `[agent]` Visitor, and owner with Admin mode off: no Maintenance heading in the rail.
2. `[agent]` Owner with Admin mode on: Maintenance sits between Metadata and Manage, with one
   **Flip horizontally…** ghost button. Geometry harness (§12): no overflow at 375 px.
3. `[agent]` Opening the dialog shows "Checking…" with no confirm button, then the ready state. Size
   and expiry lines are present.
4. `[agent]` With the mount read-only: the refused dialog shows only **Close**.
5. `[agent]` Confirm: the button is replaced by the **flipping** pill at once. Navigating away and
   back keeps the pill (the status belongs to the video).
6. `[agent]` On completion: the held notice appears, the player and the thumbnail show the mirrored
   picture with no hard refresh, and the duration and resolution are unchanged.
7. `[agent]` **Keep change** → warn confirm with focus on Cancel; confirming removes the notice.
   `.holodex-orig` is gone on disk.
8. `[agent]` **Restore original** → accent confirm naming the date; afterwards the picture is
   unmirrored and the notice is gone.
9. `[agent]` A tag write ("Write decisions to file") during a flip shows its pending pill and lands
   after the flip finishes. The final file is mirrored and carries the new tag.
10. `[agent]` Screen reader check: the live region announces flipping, then flipped.
11. `[human]` Compare the built section and dialogs with the approved mockup
    (`docs/design/video-file-maintenance-mockup.svg`).
12. `[human]` Watch a flipped real library file end to end: no visible quality loss, and the audio is
    in sync.

**Live run, 2026-10-11** (`backend-f77` + `web-f77`, a disposable `data/f77/media` holding an MP4
with chapters, XMP edition and iTunes tags, plus an MKV; no local mkvmerge):
- **Passed:** items 2, 3, 5, 6, 7 and 8. Also:
  - item 4's refused dialog (mkvmerge missing: Close only);
  - the failed line, seeded with a path-bearing verifier error, rendered in plain words with no
    path, and Dismiss cleared it;
  - at 375 px there is no overflow;
  - the API reports `running` + `started_at` mid-job.
- **Found and fixed:** a flip dropped the MP4's iTunes `©too` (Encoder) tag. `+bitexact` stops
  ffmpeg writing it, and the verifier exempted container `encoder` for every container, so the gap
  was hidden. The exiftool restore now copies ItemList and UserData, the exemption is Matroska-only,
  and the real-file test gained an independent exiftool tag oracle. Removing the restore turns it
  red.
- **Found and fixed:** the running line lacked "Started 14:02" and the queued pill; the payload now
  carries `running` and `started_at`.
- **Not run:**
  - items 1 and 9–10 are covered by API and unit tests;
  - item 11 is the owner's;
  - item 12 needs a real library file.

  Pre-existing and unrelated: console errors (`pathname` of null in the root `+page`/`+layout`
  navigation hooks on hard `location.href` loads).

**Real-library run, 2026-10-12 (HOLODEX-569).** The disposable fixtures above were made by ffmpeg,
so they already carried what ffmpeg writes. Real files did not, and every flip on the AMV testbed
failed rule 4. A throwaway harness ran Rebuild → Verify on testbed MP4s, writing only to scratch.
- **Found, fix didn't hold:** ffmpeg stamped `encoder=Lavc libx264` on a re-encoded track that
  had no encoder tag. The empty `encoder=` fix was a no-op in ffmpeg 7.1 (see HOLODEX-571 below).
- **Found and fixed:** a HandBrake track's udta `name` was dropped. The mov muxer writes that atom
  only from `title`. `args_test` pins the mapping by output index.
- **Spec change:** ffmpeg's own `ftyp` brands can't match every original, so they are rule 4's
  second exception (owner's call). `verify_test` pins it.
- **Fixed (HOLODEX-570):** a file with duplicate `covr` items lost all but one. ffmpeg carried
  every cover, but the exiftool restore copied only one `CoverArt` over them, so rule 2 refused
  the flip. The restore now leaves `CoverArt` alone. `TestFlip_RealFiles_MP4_DuplicateCovers`
  remuxes the fixture to three covers and failed with the production error (`streams`, 3 → 1)
  before the fix. It passes under the production image's ffmpeg 7.1 and exiftool 13.25. Holodex's
  own poster writeback could not have made the duplicates: `-CoverArt<=file` always leaves one.

**Edge report, 2026-10-12 (HOLODEX-571).** Every flip of an MP4 with an empty CompressorName
still failed with `stream 0 tag "encoder" added`. ffmpeg's CLI treats an empty `-metadata` value
as unset, and the mp4 muxer writes the stamped name into `stsd`. The fixtures never caught it
because ffmpeg had already filled the field. `TestFlip_RealFiles_MP4_NoCompressorName` zeroes it
in the fixture, and it failed with the production error before the fix. The fix is spec rule 4's
third exception, the owner's call. `verify_test` pins its scope. Cover art kept its
`attached_pic` disposition in the same run.

### 25.8 Mutation checks (run once the code exists)

Each change must turn its named test red:
- Remove `-map_metadata`/TagsFromFile restore → `TestFlip_RealFiles/M1` metadata oracle.
- Drop the `_STATISTICS` exception scope (allow on all tracks) → `verify_test` copied-track case.
- Apply `hflip` to every video stream → M1 cover art oracle.
- Swap rename order (new over path first) → `swap_test` crash-after-rename-1 case.
- Run `sweepOrphans` before `RecoverSwaps` → boot-order test.
- Remove the `video_id NOT IN running` clause → the lane test for the same file.
- Claim maintenance rows in the write pool → the lane-starvation test.
- Expiry at `<` instead of `<=` → the expiry boundary test.
- Skip enqueue-time preflight → the API stale-dialog test.

### 25.9 Coverage targets and standing gaps

- **Targets:**
  - `internal/maintenance` ≥ 90% statements, with every output-contract rule owning at least one
    failing case;
  - every crash point in the swap is injected;
  - `maintenance` is added to `IMAGE_TEST_PKGS`, and the real-file matrix passes under
    `make test-image` before the PR is marked ready.
- **Not in CI:** `make test-image` isn't wired into any workflow today. The real-file proof is a
  pre-ready local gate, like the other §22–24 file proofs, and is recorded in the worklog.
- **Image run, 2026-10-11** (`holodex:test-image`: trixie, ffmpeg with libx264/libx265/libvpx-vp9/
  libsvtav1, MKVToolNix, exiftool 13.25):
  - **All pass.** Every `maintenance` test passes, including real-file M1, K1 (HDR10, two
    languages, subtitle, font attachment, chapters, global and video-track tags), VP9, AV1,
    video-not-first, mkvmerge-written (statistics and mux date), the R1/R2 refusals, and a flip
    through the worker for both families.
  - **Statement coverage is 87.3%**, measured in the image, against the 90% target. Every
    output-contract rule and every swap crash point is covered. What's uncovered is tool-failure
    branches deeper than "the tool is missing" (an exiftool restore or mkvpropedit failing
    mid-rebuild, unparseable XMP, a rename failing during recovery).
  - **The run found and fixed three things the unit tests couldn't:**
    1. mkvmerge stamped a new mux date (`creation_time` added). Now `--no-date`, plus a
       `mkvpropedit` restore of the original's date.
    2. mkvmerge added statistics tags to copied tracks of a file it never wrote. Now
       `--disable-track-statistics-tags` in that case.
    3. MKVToolNix errors were invisible because they're printed on stdout.
  - **Unrelated failure:** `metadata`'s `TestExtract_MatroskaTargetLevels` fails under exiftool
    13.25 (its own guard says exiftool now picks the title unaided). This branch doesn't touch
    that package; it's flagged as its own task.
- **Gaps:**
  - Dolby Vision is unit-only (no synthesizable fixture).
  - The read-only preflight is Unix-only in CI. Windows runs only the free-space and tool checks.
  - Visual quality is judged by a human (item 12). PSNR proves the mirror, not imperceptibility.
  - Multi-hour re-encodes (shutdown mid-encode on a large file) are covered by the unit-level
    cancel-and-requeue test, not a real long encode.
  - An MKV where only some tracks carry mkvmerge statistics is refused, not flipped: mkvmerge's
    statistics switch is all-or-nothing, so the copied tracks that lacked them gain them and the
    verifier objects. It fails safe, and nothing is changed.

## 26. Keep a video's identity when its file moves (F79, HOLODEX-568)

[Spec](specs/video-identity-on-move.md) ·
[architecture](architecture/media-ingest.md#moves-recognised-by-a-sampled-content-hash-matched-after-the-walk)
· no design handoff (no UI).

A file moved or renamed on disk keeps its video:
- a move found during a scan **repoints** the existing row;
- a move that already happened is **folded** into the older row;
- anything ambiguous arrives as new.

Most of the weight sits on two places. The fold is the only path that hard-deletes a live row
carrying the owner's work. The matcher is the only thing standing between two different videos and
an irreversible merge.

### 26.1 Risks, ranked

1. **A false match merges two different videos (P0-1).** Nothing can undo it.
   - Guards: the sampled hash covers size plus start, middle and end samples.
   - Size-only and size-plus-duration twins never match a fingerprinted row.
   - The legacy exact-facts rule applies only to rows with a NULL fingerprint.
2. **The fold loses the owner's work (P0-5/6).** Hard-deleting the newer row fires the
   `videos_ad_entity_rows` trigger (migration 0060), which deletes its enrichment, decisions,
   curation and not-applicable rows, and the cascades take its links and playlist places.
   - Guard: every carry re-keys rows **before** the delete, in one transaction.
   - The bare `video_id` tables with no FK (extraction review, writeback snapshots) must be
     re-keyed, not orphaned. `assertNothingReferences` walks the schema, so a new table is
     caught too.
3. **The wrong row survives, or a move counts as an update.** The newer id survives, or
   `indexed_at` moves. Either breaks HOLODEX-567's Date added (`id`) and Updated (`indexed_at`)
   sorts.
   - Guards: the older id always survives.
   - The repoint never writes `indexed_at`.
   - The fold keeps the survivor's own `indexed_at`.
4. **A copy is mistaken for a move (P0-2).** A legitimate duplicate gets merged.
   - Guard: only rows that are unseen this pass, or have `active = 0`, are candidates.
   - Soft-deleted rows never are.
5. **Ambiguity resolved by luck (P0-4).** Worker order decides which of two new paths takes the
   row.
   - Guard: hold, then match after the walk; a pairing must be one-to-one on both sides.
6. **A stale fingerprint misses a move (P0-1).** A writeback or flip changed the bytes, but the
   stored hash didn't follow.
   - Guard: the fingerprint is recomputed on every insert and re-extract.
7. **Holding blocks a first scan or loses a file.** Held results are never inserted, or a fresh
   library waits for the whole walk.
   - Guard: only size twins are held, and every held file ends up repointed or inserted.

### 26.2 Fixtures (synthesized in-test; nothing committed)

Real files in `t.TempDir()`, so the fingerprint reads real bytes, with metadata from the scanner's
existing `stubExtractor`:
- **Content files** are deterministic pseudo-random bytes from a seeded generator. Sizes cover:
  - under 192 KiB (hashed whole);
  - exactly 192 KiB;
  - several MiB.
- **Near twins** are pairs that defeat weaker evidence:
  - same size with different bytes;
  - same size, the same start and end samples, but a different middle;
  - same size, duration and stream facts (the stub returns the same metadata) but different
    bytes.
- **Moves** use `os.Rename` within the temp root. **Copies** use a byte copy that keeps the
  original.

### 26.3 Go unit

**Fingerprint (`internal/scanner`, or wherever the helper lands):**
- It's stable across two reads, and identical for a renamed file.
- It differs for each near twin: size-equal, middle-only difference, and start/end-only
  difference.
- A file under 192 KiB hashes whole, and its hash differs from the sampled hash of a padded file.
- An I/O error is surfaced as a per-file failure (error count, `job_runs` error). It never stores
  an empty fingerprint.

**Scanner, fake repo (`internal/scanner/scanner_test.go`, extended `fakeRepo`):**
- **Move in one pass (P0-3):** rename a.mp4 → b.mp4 and rescan. The id is unchanged and the path
  is b. No insert happens, `indexed_at` is unchanged, and the row stays active. The thumbnailer is
  not re-enqueued for a new id.
- **Rename across folders** behaves the same as a move in one pass.
- **Copy (P0-2):** copy a → b and rescan. b is a new row, and a is untouched.
- **Size twin that is not a move:** a new file with the same size as an existing active file
  that's still present is held, then inserted. The existing row is untouched.
- **Ambiguous, one new file and two missing rows (P0-4):** two identical files are removed, and
  one copy reappears at a new path. It inserts as new, the scan counts one ambiguous file, and both
  old rows end hidden.
- **Ambiguous, two new files and one missing row:** a is moved to b and also copied to c in one
  pass. Neither b nor c takes a's id, both insert, and the scan counts two ambiguous files.
- **Long absence (P0-2):** a row hidden in an earlier scan, with its fingerprint set, reappears at
  a new path. It is repointed and reactivated.
- **Trashed row:** a soft-deleted row whose file reappears elsewhere is never a candidate; the file
  inserts as new.
- **First scan holds nothing:** with an empty repo, every file inserts during the walk, and the
  held set stays empty.
- **Mid-copy guard:** a new file younger than `scan_min_age_seconds` is skipped. The old row is
  hidden this pass, and the next pass repoints it.
- **Lazy backfill:** an unchanged file whose row has no fingerprint gets one, without
  re-extraction. The stub extractor's call count is unchanged.
- **Writeback refresh (P0-1):** change a file's bytes in place (same path, new mtime) and rescan.
  The fingerprint changes. Then move it and rescan: it matches.
- **Counts (P0-7):** the job row carries the repointed, folded and ambiguous counts, and shows none
  when all three are zero.

**Repo, real SQLite (`internal/repo`, new `video_move_test.go`):**
- **Repoint:** `file_path` and the extracted facts are updated, `active = 1`, and `indexed_at` and
  `id` are untouched. It runs before `DeactivateExcept`, so the row is never hidden.
- **Fold carry (P0-6),** with an older hidden row and a newer active row:
  - field decision on both sides → the newer `created_at` wins;
  - field decision on one side → it's kept;
  - curation per field → the newest field's set wins;
  - tags, people and studio edits follow the same rule;
  - not-applicable marks carry;
  - playlist with both → one entry, at the older position;
  - playlist with only the newer → the older id takes its place;
  - film links → the union, with the older link kept on a clash;
  - enrichment from both for the same provider → the side with the newer `fetched_at` wins
    that provider whole;
  - dismissals → the union;
  - a pending writeback queue entry moves to the older id and still runs.
- **Fold survivor:**
  - the older id survives with the newer `file_path`, `active = 1`, and its own `indexed_at`;
  - the newer row is gone;
  - no row in any per-entity, cascade or bare-`video_id` table still references the newer id
    (one query per table, so a new table can't be forgotten silently).
- **Fold atomicity:** a trigger that aborts the delete leaves both rows and every carried row
  exactly as before.
- **Keep-separate:** a pair with an `entity_keep_separate('video', …)` row is never folded.
- **Legacy rule:**
  - a NULL-fingerprint hidden row folds only when size, mtime, duration, every stream fact and the
    file tags all match;
  - changing any single fact blocks it (one subtest per fact);
  - a hidden row that **has** a fingerprint never matches on facts alone.
- **Fold one-to-one:** two hidden rows with the same fingerprint and one newer active row → no
  fold, counted as ambiguous.

### 26.4 Integration (real repo + real scanner, temp media root)

`internal/scanner` against a real SQLite repo (the shape of the existing repo integration tests):
- **End to end:** curate a video: title decision, a tag, a playlist place and a film link. Then move
  its file and rescan. Everything is still on the same id, and Browse by id shows it once.
- **Heal a past move:** seed the pre-feature state directly:
  - an older hidden row with a NULL fingerprint and curation;
  - a newer active row with the same facts and its own later title edit.

  One scan folds them. The newer title edit wins, the older id survives, and the count reads one
  folded.
- **Idempotent:** a second scan after the fold changes nothing and counts zero.

### 26.5 Mutation checks (run once the code exists)

Each of these should turn its named test red:
- Fingerprint built from size only, or from start and end without the middle → the near-twin unit
  tests.
- Candidates including active rows that were seen this pass → **Copy**.
- Candidates including soft-deleted rows → **Trashed row**.
- First claimant wins instead of declining → **Ambiguous, two new files and one missing row**.
- Repoint writes `indexed_at` → **Move in one pass**.
- Fold keeps the newer id → **Fold survivor**.
- Fold deletes before re-keying → **Fold carry** (the trigger wipes the decisions).
- Conflict rule flipped to the older edit wins → **Fold carry**.
- Legacy rule applied to fingerprinted rows → **Legacy rule**.

### 26.6 Live QA (numbered and tagged)

1. `[agent]` On a copy of the stress fixture, rename one file and move a folder of three. Rescan.
   - Date added — newest doesn't show them at the top.
   - Each detail page keeps its edits.
   - System activity shows four recognised moves.
2. `[agent]` Copy a file to a second path and rescan. Both appear, and the count reports no move.
3. `[agent]` Make one file unreadable and move another, then rescan. In the Status tab's Recent
   Failures, the scan row reads "1 moved file recognised — 1 file failed: …", showing the error
   as well as the count. The digest composes detail and error the way the full history does.
4. `[human]` After deploy, the first production scan reports folded and ambiguous counts:
   - the folded count roughly accounts for the ~232 candidate pairs;
   - fewer than 5 are ambiguous (spec success metric);
   - spot-check three healed videos.

**Live run, 2026-10-12.** The testbed was a scratch library of five AMV files, run with the branch
merged with HOLODEX-567. Items 1–3 passed:
- **Item 1:** a rename plus a three-file folder move.
  - The watcher scan logged 4 repointed, 0 added, 0 removed.
  - Date added and Updated kept ids 5→1 and every `indexed_at`.
  - The moved video's manual title survived.
  - The Log row reads "4 moved files recognised".
- **Item 2:** the copy arrived as id 6, and the original was untouched.
- **Item 3:** the digest reads "1 moved file recognised — 1 file failed: loose/broken.mp4: …".

The run found and fixed three display bugs:
- the Scan card said "no changes" after a moves-only scan; the live summary now carries the
  `moved`/`ambiguous` counts as chips;
- the digest's em dash lost its spaces, because Svelte trims at `{#if}` block edges;
- the same pre-existing spacing bug in JobHistory.

Item 4 is the owner's, after deploy.

### 26.7 Standing gaps

- A file moved *and* changed between scans is a new file by design (spec non-goal). No test
  asserts recovery.
- Real-container behaviour (an MP4 whose `moov` atom moves on writeback) is covered indirectly by
  the refresh-on-change rule, not by a per-container fingerprint test.
- A fold leaves the newer id's `<id>.jpg` / `<id>-poster.jpg` on disk, the same as purge does
  today. Cleaning orphaned thumbnails is a library-wide concern, not this feature's.
- HOLODEX-567's conditional `indexed_at` bump lands separately. Once it merges, re-run **Move in
  one pass** and **Fold survivor** against the merged `UpsertVideo`.

## 27. A list restored on Back reflects writes made since it was saved (HOLODEX-190)

[Architecture](architecture/browse-and-list-state.md#a-snapshot-that-holds-list-data-is-checked-against-one-app-wide-write-count).
Only the Media grid restores list *data* from a snapshot. People, Studios, Films, Tags, Search and
the entity video grids re-fetch on mount and restore scroll alone, so a write can't leave them
stale; their existing scroll scenarios cover them. The risk is a write path that never marks
snapshots stale, or a grid that ignores `stale`.

**Unit (`web/src/lib/navSnapshot.test.ts`).** `createNavSnapshot` is fresh with no write since
`save`, stale with one after it, fresh when the write came before `save`, and still `null` and
consumed on a key mismatch.

**Unit (`web/src/lib/api.test.ts`).** A successful write (`deleteMedia`, 204) makes a pending
snapshot stale. A read and a rejected write (400) do not. This pins the one hook in
`checkRedirect(res, true)` that every owner write already passes through.

**Browser (`back-after-write-refreshes-grid` in the §20.6 nav harness).** Media sorted by title,
scroll 600, open a card, Move to Trash. The DELETE and the list answer are both stubbed in the
browser, so the fixture is untouched. The list answer leaves the card out and backfills the page
as the server would. Back must refetch the list, render cards, not show the trashed one, and hold
`scrollY` 600. The harness needs an owner-open backend: the `backend-stress-open-9600` +
`web-9600` launch profiles.

The scenario waits for that refetch response before looking for the card. Waiting only for the
card to be absent passed vacuously in the instant after Back, before the restored grid had
rendered. The scenario then read the card a moment later and failed, depending on render timing
(HOLODEX-574). The stubbed `route.fetch` looked hung only because the context closed under it.

**Mutation pass, 2026-10-13.** Removing `markDataChanged()` from `checkRedirect` fails the
`api.test.ts` write case. Disabling the grid's `if (cached.stale) revalidate(…)` fails the harness
scenario ("Back restored the grid without refetching it after the trash"). The clean tree passes
the harness 10/10.

**Live QA, 2026-10-13 (`backend-stress`, Cinémathèque).**
1. [agent] Media by title, two pages loaded, scrolled to card 71: Move to Trash → Back. The card is
   gone, the next one moved up, the count drops to 180 and the scroll holds. Load more then pages
   to the end in server order: 180 unique, none skipped.
2. [agent] Grid → Trash → Restore → Back. The item is back, the count is 181 and the scroll holds
   (HOLODEX-572's clear went back to the top).
3. [agent] A title edit (a manual `title` decision), with no code at its call site → Back. The card
   shows the new title. Reverted afterwards.
4. [agent] Open a card and Back with no write. No list request fires; the snapshot restores as
   before.

**Accepted gap.** A write made outside this tab (another tab, a background scan or enrichment
job) doesn't mark the snapshot stale. The scan-finished refresh on the grid is unchanged.

## 28. Entity pages land on the hover card's `#videos` / `#films` (HOLODEX-459)

The person hover card links to `/people/{id}#videos` and `#films`. Studio and tag pages share
both anchors through `EntityVideos` and `FilmsRow`. Neither section is reachable until the
grid's first page lands, so `EntityVideos` jumps to the anchor once per mount, after that load.
Back restores the scroll snapshot instead. Any other arrival takes the anchor, even over a
snapshot left by an earlier visit. The navigation type comes from `lastNavigation`, which the
root layout records. `EntityVideos` mounts too late for its own `afterNavigate`.

The risks are the jump never firing, and the wrong one of the two winning: a link to a
revisited entity restoring its stale offset, or Back to a `#videos` entry jumping to the anchor.

**Browser (`hash-anchor-lands` in the §20.6 nav harness).** Cold load of the busiest person's
`#videos` lands it at 64px (`scroll-mt-16`). The scenario then visits the bare page, scrolls,
leaves and follows a `#videos` link back, which must land on the anchor. It scrolls 300px past
the anchor, opens a card and goes Back, which must restore that offset. A `#films` cold load
lands on the heading, or at the max scroll when the shelf is the page's last section.

**Mutation pass, 2026-10-13.** Disabling the jump fails the cold load. Dropping the
`popstate` guard fails the Back step ("Back restored scrollY 985, expected 1285"). The clean tree
passes the harness 9/9.

**Live QA, 2026-10-13 (`backend-stress`, Cinémathèque, 1280×800).**
1. [agent] Client-side links to person, studio and tag `#videos` land at 64px. Their `#films`
   links stop at the max scroll with the Films heading in view.
2. [agent] Studio `#videos` → `#films` on the same page: the browser's own fragment scroll,
   unchanged.
3. [agent] From studio `#films`, scroll to 1500, open a video, Back → 1500.

**`#films` waits on its own fetch.** The shelf may render after the grid, so `EntityVideos`
watches for it with a `MutationObserver`. It stops at the reader's first wheel, touch, key or
pointer input, so a slow films fetch never moves a page the reader has started using.

## 29. A list restores your place only when you return to it (HOLODEX-573)

`browseCache` and every `listScroll` slot restore only on Back/Forward (`popstate`) or a reload
(`enter`). A link or `goto` to a list visited earlier spends the snapshot and starts at the top.
The gate is one check in `navSnapshot`'s two `take`s. The navigation type is recorded in the root
layout's `onNavigate`, before the new page mounts.

The risks are a link restoring a stale place (the bug), or the gate catching a real return. The
second is the worse failure, because it would break every Back. The subtle way in is reading the
type too late: from `afterNavigate`, the Media grid's first `$effect` sees the *previous*
navigation's type.

**Unit (`web/src/lib/navSnapshot.test.ts`).** Both shapes restore on `popstate` and `enter`. On
`link` and `goto` they return null and spend the snapshot, so a later Back can't resurrect it.

**Browser (`link-arrival-starts-fresh` in the §20.6 nav harness).** On People and on Media: scroll
600, open an item, click the header link back to the list. `scrollY` must be 0. The existing Back
scenarios (`back-restores-filter-sort-scroll`, `two-tabs-independent`,
`back-after-reload-restores-scroll`, `hash-anchor-lands`) pin the other side.

**Mutation pass, 2026-10-13.** Removing the gate fails both unit `link`/`goto` cases and
`link-arrival-starts-fresh`. Recording the type in `afterNavigate` instead fails
`back-restores-filter-sort-scroll` ("Back restored scrollY 0, expected 600"). The link scenario
passes that mutant by accident, since the stale type it reads is the previous `link`.

**Accepted gap.** Every `enter` counts as a return, so ADR-118's re-auth redirects and
deploy reloads keep restoring. Chrome copies sessionStorage into a tab opened from a link, so
middle-clicking a list's header link restores that list's scroll slot in the new tab.

## 30. One shared Modal (HOLODEX-215)

Eleven dialogs render on `shared/Modal.svelte` ([handoff](design/shared-modal-handoff.md)).
Modal owns their shell, focus handling, and dismissal. A bug there now reaches every dialog at
once, so the contract is pinned in one place, against a fixture rather than eleven copies.

**Browser (`web/src/lib/components/shared/Modal.svelte.test.ts`, fixture
`__fixtures__/ModalStack.svelte`).**

1. Opening focuses the first focusable control, and closing returns focus to the opener.
2. Tab and Shift+Tab cycle inside the panel and skip disabled and `tabindex="-1"` controls.
3. While `busy`, neither Escape nor a backdrop click closes the modal. An Escape that a control
   has already claimed with `preventDefault` (the HOLODEX-249 rule) doesn't close it either.
4. A click inside the panel never closes it. A click on the backdrop does.
5. With modal B opened from modal A, B sits at `z-[60]` with the `/85` backdrop. One Escape closes
   only B and returns focus to A's opener button. The next Escape closes A. Neither Escape reaches
   a page's window-level listener; only a third Escape, with no modal open, does.

**Per-dialog behaviour stays where it was.** Each dialog's own initial-focus target and busy
source are covered by live QA, not by a test per dialog. Those choices are the one thing a call
site still decides.

## 31. Owner queues load a page at a time (F81, HOLODEX-587)

Every owner queue (Trash, Enrichment, Completeness, Duplicates, Extraction) is bounded per read
and paged by Load more ([spec](specs/owner-queue-paging.md)). The risks are an unbounded read
slipping back in, an echoed limit that isn't the one applied, and a Load more that skips rows after
the owner removes some, which is the one failure the owner wouldn't notice.

**Unit, Go (`internal/api/paging_internal_test.go`).** `pageFromQuery` defaults, clamps to
`repo.MaxListLimit` and refuses a negative offset. `pageOf` returns an empty non-nil page past the
end. `FacetGroup.window` pages a completeness group across its candidate-ready → needs-research
seam and always reports the whole group's `Total`. `extractionGroups` keeps each video's rows
together, most-pending-first, then by title.

**Endpoint, Go (`internal/api/owner_queue_paging_test.go`).** The envelope on Trash: the
`{items, total, limit, offset}` shape, two pages that tile without overlap, a 999999 limit echoed as
1000, and a 401 for a visitor. On Duplicates, `?type=` narrows items and total while `counts` stays
unfiltered, and a bad type is a 400. The pre-existing queue tests (`duplicates*_test.go`,
`enrich_review_test.go`, `extract_review_test.go`, `parts_test.go`, `delete_test.go`) now read
`items`, which pins every queue onto the same envelope.

**Unit, web (`web/src/lib/queuePaging.test.ts`).** `nextPage` steps back after a removal and
reaches back by the moved count, never below 0. `appendUnique` keeps the loaded copy of a repeat.
`windowLimit` re-reads at least a page and at most 1,000.

**Live QA, 2026-10-18, stress fixture (`-big`).** The queue reads came back at 50 items with the
right totals (enrichment 8,183 across four types) and a clamped 1,000 for a 5,000 limit. On Trash,
60 items: two restored from page one, then Load more showed the other 58 once each.
Completeness per-group Load more grew its group by 50 and lowered "left" to match.

**Mutation pass, 2026-10-18.** Dropping the limit clamp fails `TestPageFromQuery` and
`TestOwnerQueuePagingContract`. Dropping `nextPage`'s reach-back fails two `nextPage` cases.

**Standing gaps.** The fixture seeds no name-duplicate pairs and no extraction rows, so those two
Load mores are covered by the unit tests only, not live. Nothing tests the page code that applies
the offset rules (which count each page passes to `nextPage`). That stays live QA until the §20.6
nav harness gains a queue scenario.

## 32. Entity lists load a page at a time (F80, HOLODEX-354)

Tags and Films page through the server with Load more ([spec](specs/entity-list-paging.md),
[handoff](design/entity-list-paging-handoff.md)). People and Studios did too, with an A–Z restart,
until HOLODEX-601 made them one whole-list scroll (§32.1). The record below is HOLODEX-354's, and its
endpoint and repo tests still guard the paging both designs read. Risks, ranked:
1. A page boundary that repeats or drops an entry, under any sort including Random. The owner
   would never notice a missing person.
2. An A–Z offset that lands on the wrong row.
3. Search that misses a person renamed by a Displayed-As decision.
4. Back that restores a shorter run than was loaded, then scrolls into nothing.
5. An unbounded read creeping back in.

**Endpoint, Go (`internal/api/entity_list_paging_test.go`).** `walkPages` reads a list page by
page and fails on a repeated name or a total that changes between pages, so every test using it is
also a reachability check.
- `/people` pages tile in NOCASE name order, `q` searches across every row, and an
  unparameterised read is the 50 default.
- `letters=1` gives name-order offsets whatever the page's sort, and a restart at
  `letters.M` lands on the first M.
- `sort=random&seed=42` covers every person once, in one order at page sizes 4 and 3.
- `/studios` and `/tags` page, and `/tags` reads a completeness sort as name order.
- `/categories` pages only with `?limit=` and keeps HOLODEX-586's bare shape without it.
- `/films` pages, and its random sort covers every film.

**Repo, Go (`internal/repo/display_names_test.go`,
`TestPeopleListSearchAndLettersFollowDisplayName`).** A person decided to display as "zulu" is
found by `ZUL` and by their canonical `alph`. They are filed under Z, and every letter's restart
lands on a row shown under that letter. **Mutation-tested**: dropping the Displayed-As branch of
the search clause returns 0 rows for `ZUL`.

**Unit, web (`web/src/lib/pagedList.test.ts`).** `PagedList`:
- pages through every entry once, announces each page, and asks for letters only on a fresh load;
- `count()` reads `limit=1` and leaves the list empty, a refresh keeps it only counted, and the
  first Load more reads the first page (HOLODEX-589, the /tags All tab's categories);
- restarts at a letter and continues Load more from there, and `jump('')` returns to the top;
- restores a saved run with its letter;
- keeps the loaded entries when a Load more fails;
- drops a slower, older load.

**Harness (§12.4).** `people-list-does-not-render-everything` passes on a `-big` seed: 4 checks,
at most 200 rows per width cell. It was `blockedBy: HOLODEX-354` until this change.

**Live QA, 2026-10-19, `-big` fixture** (`backend-stress-open-9800` + `web-9800`, Cinémathèque).
Each endpoint answered in 3–15ms. First-load results against the HOLODEX-354 baseline:

| Page | Before | After |
|---|---|---|
| `/people` | 2,064 rows · 12,477 elements · 112,285px | 50 rows · 728 elements · 4,261px · 6KB page |
| `/studios` | the whole table | 50 rows · 715 elements · 4,260px · 6KB |
| `/tags` | 4,037 pills · 14,136 elements · 452,541px | 200 pills · 465 elements · 4,608px · 31KB (tags + aliases) |
| `/films` | 2,017 posters · 14,171 elements | 50 posters · 408 elements · 4KB |

What was exercised:
- The S and Z restarts, with the gold active letter, "from S · Back to start" and focus on the
  first row. Back to start worked.
- Load more: "Loaded 50 more. 1,963 left." in the live region.
- Back from the 81st row of a 100-row S run restored 100 rows, the S letter and scroll 6,145
  exactly.
- A search for "person 019" returned 11 matches from the whole library, with the index hidden.
- Tags' 10th Load more crossed from the last tag into the first 200 categories, with 1,800 left.
- Random films tiled 100 unique cards over two pages.

**Follow-ups, HOLODEX-589, live QA 2026-10-20 on the same fixture.**
- The tag list read no longer carries aliases (the tag detail page has them). A 200-pill page
  went from 31KB to 19.6KB. The rest is about 100 bytes of id, name, count and `ref` per pill,
  so it stays over 15KB, a target set for 50-row pages. `TestEntityAliases` now asserts that
  `ListTags` leaves aliases out and `GetTag` keeps them.
- The All tab reads `categories?limit=1` up front. The click that shows the last tags also reads
  the first 200 categories: the 9th Load more showed all 2,037 tags and 200 categories. The Tags
  tab reads no categories.
- In Manage mode, the last Load more focuses the first new pill: a tag's select button on the
  Tags tab (index 2,000), a category link on the All tab (index 3,837). Every pill's focus
  target carries `data-pill`.
- Browse, `EntityVideos`, playlists and the five owner queues render `LoadMoreButton`.
  Completeness says "Loading…" only on the clicked group and holds its siblings disabled.
- `attachPersonDisplayNames` was measured and left alone. `DisplayNames` reads only entities
  with a name decision, through the decisions table's covering index. The `-big` fixture has 0
  of them against 2,064 people, and `/people` answered in 3–15ms.

**Standing gaps.**
- Nothing automated drives Back restore or the A–Z restart in a browser. The §20.6 nav harness
  would need a paged-list scenario. For People and Studios, §32.1 adds one.

### 32.1 Whole-list scroll on People and Studios (HOLODEX-601)

People (List, Table and Poster) and Studios are one list as tall as the whole library. Only the
pages in view are fetched, under every sort and search ([spec](specs/entity-list-paging.md) EL6,
EL7, EL9, EL11–EL13; [handoff](design/entity-list-virtual-scroll-handoff.md);
[architecture](architecture/stack.md#long-lists-tanstack-virtuals-core-over-a-sparse-page-cache)).
The server is unchanged, so §32's endpoint and repo tests still prove the offsets tile. New risk lives
in the client. Risks, ranked:
1. A page painted into the wrong slots, or a stale page from an older sort, search or seed painted
   into the new list. Pages now arrive out of order, after jumps, not one after another.
2. A row taller than its view's fixed height. Every row below it shifts, so the scrollbar, the
   position chip and A–Z land on the wrong entry.
3. Focus lost when a placeholder turns into its entry, or when the focused row scrolls out of
   range.
4. A fetch storm on a fast drag, or no fetch at all during a slow continuous scroll.
5. Back landing on a different entry, especially after the width changed.
6. A retry row covering a neighbouring page's loaded entries.

**Unit, web (`web/src/lib/sparseList.test.ts`, mocked fetcher, fake timers).** The sparse page
cache:
- requests only the missing pages of the visible range plus one page of overscan each way, at
  offsets aligned to 50;
- slots out-of-order replies into the right indexes: with a fake fetcher serving a fixed order,
  reading every page in shuffled order equals reading them in sequence. The server's own tiling
  per sort stays §32's endpoint tests;
- drops a reply from an older generation (a sort, search or reshuffle in between);
- fetches only the landing range after 100 scroll events across 1,500 entries, and does fetch at
  the 300ms ceiling during a continuous slow scroll;
- evicts the page farthest from view past 20 pages, and re-fetches it on return;
- marks a failed page, re-fetches only that page on retry, and leaves its neighbours alone;
- on a refresh, keeps the anchor, re-reads the visible pages, drops the rest, and adopts a changed
  total;
- on restore, fetches the anchor's page first, then sizes the list.

Pure helpers, table-driven: the retry row is the first whole grid row inside a failed page (1, 2, 3
and 12 lanes; the page starting at lane 0 and mid-row), and the active letter for an index is the
largest letter offset at or before it, with `#` first (`sparseList.test.ts`). The key map moves ↑/↓
a row of lanes, ←/→ an entry (not in a one-lane list), PageUp/PageDown a screen and Home/End the
ends, never past them (`windowVirtualizer.test.ts`).

**Component, browser mode (`web/src/lib/components/shared/VirtualRows.svelte.test.ts`).** A
People-List-shaped fixture (`__fixtures__/VirtualPeople.svelte`: the page's row and placeholder
markup with `app.css` loaded, every 7th name long enough to wrap) over 1,512 entries from a fetcher
the test holds, releases or fails page by page:
- the drawn entries stay within three screens at the top, the middle and the end, each with
  `aria-setsize`/`aria-posinset`;
- **row-height contract:** placeholder rows and loaded rows (long names included) measure one
  height. **Mutation-tested**: a placeholder avatar box of `h-8` fails it. This is the regression
  net for risk 2;
- the list is one Tab stop (the entry and its ring, no links); ↓, → and End move past what's drawn
  to entry 1,512, and Home comes back;
- focus a placeholder, release its page, and `document.activeElement` is the same element, now
  showing the entry;
- a failed page gets one retry row on its first whole row at three lanes, page 0's entries in the
  shared row stay, the failed entries are dimmed and not `aria-busy`, and Retry fills them.

A row that breaks the contract degrades to misplaced rows, never a frozen page: the pitch is read
once per layout (lanes × width). The first version re-read it every render, and in the test
environment (no `app.css` yet) a placeholder shorter than its entry flipped the pitch and the
keep-in-view scroll back and forth until the browser hung.

**Not yet automated (gaps).** The contract is checked on the List row only, not at 375/768/1440px or
at each poster density. Table view's `aria-rowcount`/`aria-rowindex`, the A–Z scroll, view switches
and merge selection across a far scroll were checked live, not in a test.

**Nav harness (§20.6), 2026-10-28, `-big`.** `whole-list-back-lands-on-same-entry` opens People in
the videos sort, scrolls to the middle of 2,064 entries, waits for real entries, opens a person in
view and goes Back. It checks the same `scrollY` and the same first entry in view, now real again,
and refuses to run on a list under 500. **Mutation-tested**: with the restore's landing scroll
removed it fails ("Back restored scrollY 0, expected 26499"). This closes §32's standing Back gap for
People. All 13 nav scenarios pass against the new list, including the older People ones.

**Harness (§12.4), 2026-10-28, `-big`.** `people-list-does-not-render-everything` now counts the
list's `[data-index]` entries (the old `main ul > li` selector matched nothing once the list
stopped being a `<ul>`), and `studios-list-does-not-render-everything` is its twin. Both pass at the
four widths: 8 checks, 1–200 entries drawn of 2,000.

**Live QA, 2026-10-28, small fixture** (`backend-stress-open-9700` + `web-9700`: 164 people, 119
studios, Cinémathèque). The browser pane has to be in front: a hidden pane runs no rendering
steps, so it fires no scroll events, and the list never moves.
- First load draws 10 rows (30 entries) of 55, at 78px pitch (70px row + 8px gap). The count line
  reads "164 people" and there's no Load more.
- End jumps to the bottom, and the only new fetch is the landing page (`offset=150`).
- The chip reads "31 of 164", the same as the first readable entry under the sticky bar, and the
  active letter tracks the scroll.
- A–Z S focuses the first S name with its row just under the sticky bar.
- Keys: PageDown 0 → 18 (scrolls it wholly into view), → 19, ↓ 22, End 163 ("164 of 164"),
  and Enter opens the person. Back restores the exact `scrollY` (223.2).
- Poster: 6 lanes, a 264px card at 280px pitch, the A–Z index showing, and placeholders at 264px.
  A failed `offset=100` page gives its retry row on row 17 (102–107), 100–101 dimmed in row 16, and
  Retry fills it.
- Table: `aria-rowcount` 165, the first row `aria-rowindex` 2, 44px rows, column widths kept.
- Studios: 78px rows, the chip, the A–Z and no Load more.

**Live QA, 2026-10-28, `-big` fixture** (`./data/stress` reseeded with `-big`: 2,064 people, 2,019
studios; `backend-stress-open-9600` + `web-9600`, Cinémathèque, the pane in front). Timing numbers
only count with the pane displayed: hidden, it throttles timers, which read as 0.5–1.3s settles and
fetches in the middle of a drag.
1. First load: "2,064 people", 30 entries drawn, 501 elements on the page, no Load more. Two reads,
   about 6KB each, served in 9–14ms.
2. A 60-frame drag to 10%, 50% and 90%, under each of name, videos, Random and completeness: real
   entries 170–335ms after the drag stops, 35–37 entries drawn at any depth, 3–4 page reads, all at
   the landing. A search for "person 1" (1,000 matches) scrolls the same way, 321–323ms.
3. No read fires during a drag; the core's scrolling flag flips once, about 170–185ms after it stops.
4. The chip reads the first readable entry ("1,021 of 2,064" at 50%) in every sort.
5. A–Z in List, Table and Poster: each click focuses the letter's first name just under the bar, and
   that letter lights. X and Z are the last two names, so they land as low as the list allows.
6. A failed page's retry row was checked on the small fixture (above); its placement is tested.
7. Back from entry 1,286 (videos sort) restores entry 1,286 at the same `scrollY` (50,327), reading
   the anchor's page first (`offset=1250`), then its neighbours, and nothing at the top. Back after
   narrowing the window from 3 lanes to 2 still lands on entry 1,286. View switches at 55% and 95%
   depth (List ↔ Poster ↔ Table, six each) land on the first entry's row every time. The density
   slider hides at the pane's width, so a density step went unchecked.
8. Two people picked 1,800 entries apart stay selected across the scroll ("2 selected"). Merging them
   from entry 1,838 keeps the list there, re-reads only the 4 pages in view, and the count drops to
   2,063.
9. [human] Screen-reader pass: owner-accepted 2026-10-28 ("it's good enough"). Positions announced, one Tab stop and arrow keys were not separately recorded.

Found and fixed during this run:
- A sort or search change from deep in the list read 3–4 pages at the old depth under the new sort
  (the cache was cleared before the jump to the top landed). The view's range is now read from the
  window when asking, and a sort change reads only pages 0 and 50.
- Back read the top two pages before landing. A restore now holds the view's asks until it lands.
- A–Z to a far letter lost focus: a smooth glide across ~80,000px took 1.25s, and focus landed on the
  entry's hidden pinned copy. A far jump is now instant, and focus waits for the drawn row.
- A–Z lit the letter before the clicked one when the letter's first name sat mid-row. The active
  letter is now the focused entry's, while it's in the first row in view.
- A view switch drifted 3–6 rows, or jumped ~800 entries: the new view measured an empty row past
  the list's end (16px), and the jump ran before the spacers grew. It now measures a row that holds
  an entry, and lands after the layout updates.

### 32.2 Whole-list scroll on the other library lists (HOLODEX-604)

The Media grid, Films, playlists, the Tags Posters and Table views, and the videos on person, studio
and tag pages take §32.1's list ([spec](specs/entity-list-paging.md) EL11, EL14, EL15;
[handoff](design/entity-list-virtual-scroll-handoff.md#the-other-library-lists-holodex-604)). §32.1's
cache, key-map and component tests cover the shared machinery, so this section tests what each list
adds. Risks, ranked:
1. A video card taller than its pitch. One long title shifts every row below it, and the Media grid
   is the longest list, so the drift is largest there.
2. A snapshot playlist page that repeats or drops a video, or a total that disagrees with the old
   whole-playlist read. Snapshot paging is the one server change.
3. The Tags All tab painting a category into a tag's slot, or the reverse, at the boundary page that
   holds both.
4. A list that doesn't start at the top of the page (entity videos) fetching or landing at the wrong
   depth, and the Films row or `#films` landing in the wrong place.
5. Media Back regressing QW5: a flash of the top, or the wrong video in view.
6. A refresh after a scan, a playlist removal or a Freeze jumping the scroll.

**Endpoint, Go (`internal/api/playlists_test.go`).** A snapshot playlist read with `limit`/`offset`
tiles every member once under each sort (manual, title, random with a seed) with `walkPages`, and
its `total` equals the member count. A read with no `limit` still returns every member, so existing
callers keep working. A smart playlist's paging is unchanged.

**Unit, web.** The Tags All-tab fetcher, table-driven over tag totals 0, 49, 50 and 237 with 1 and 60
categories: every offset maps to the right kind, the boundary page joins the last tags to the first
categories, and reading every page in shuffled order equals reading them in sequence. A failed
category read fails only its page.

**Component, browser mode.** The row-height contract on the video card: a `VideoCard` fixture with
titles of 1, 40 and 1,500 characters measures one height, loaded and placeholder, at 1, 5 and 12
columns and in both card layouts. **Mutation-test** it by removing the title's two-line height. The
same check for the Films and Tags poster cards and placeholders.

**Harness (§12.4).** `*-does-not-render-everything` twins for `/` (Grid and Table), `/films`, a
playlist and a person's page on `-big`, at the four widths.

**Nav harness (§20.6).** `whole-list-back-lands-on-same-entry` extended to the Media grid (the same
video in view, no read at the top) and a person's videos (the list starts below the details).

**Live QA on `-big`, the pane in front.** Per list: first load bounded, a drag to 50% under two
sorts shows real entries within 0.5s and draws about three screens, End lands on the last entry, the
chip reads the first entry in view. Then: Media Back after a width change; a scan finishing deep in
the grid; Tags All across the tag-to-category boundary in Posters and Table, and a Manage ⋯ menu
deep in the list; a snapshot removal deep in a 500-video playlist, a Freeze, a sort change; a
person's `#films` jump and Back; a card-layout switch keeping the first entry in view.

**[human].** A screen-reader pass on the Media grid (positions, one Tab stop). Owner: pass,
2026-10-29, along with the build-vs-mockup check (handoff §3d).

**Automated so far (2026-10-29).** `TestSnapshotPlaylistPages` tiles a 7-video snapshot under
manual, added, title and random sorts at page size 3. `tagStream.test.ts` covers tag totals 0, 49,
50 and 237 against 1 and 60 categories, in order and in reverse. A failed category read fails the
page that holds categories. On the All tab that includes page 0, which needs the categories' count,
so the list shows its error. `sparseList.test.ts` covers a restore from held pages: they show
before any read, and their neighbours aren't read again. `VirtualVideoGrid.svelte.test.ts` checks
the card contract with 1-, 40- and 1,500-character titles and the placeholders, at the default
density. **Mutation-tested**: without the title's `h-10`, the loaded cards measure 277 and 297px.
The harness gained `media-grid-` and `films-list-does-not-render-everything` (§12.4). Not yet
automated: the contract at other densities and in the poster card layout, the Films and Tags
poster placeholders, and the nav-harness Back scenario for the Media grid and a person's videos.

**Back under an owner-only sort (HOLODEX-608).** Back from a video on `/?sort=completeness_asc`
landed at the top. The list controller learned the owner in an `$effect`, after the first render,
so the list key flipped from the default sort to completeness after Back's one-shot snapshot was
already spent. `listController(schema, path, owner)` now reads the owner before its first parse.
The nav harness's `back-restores-owner-only-sort-scroll` scrolls to 3000, opens a video and goes
Back. **Mutation-tested**: without the owner seed it reports "Back restored scrollY 0, expected
3000". A reload under an owner-only sort still loses the position (HOLODEX-609).

**Live QA, 2026-10-29, `-big`** (`backend-stress-open-9700` + `web-9700`: 2,083 videos, 2,026
films, 4,045 tag rows; Cinémathèque). The session window was off screen, so the pane ran as a
background page. Programmatic scrolls fired no scroll events until one was dispatched, and
animation frames never ran. A Back restore waits on frames, so restores were checked only while
frames still ran. No timing number from this run counts.
1. Media first load: "2083 videos", 15 cards drawn, 740 elements, every card 238px, no Load more.
2. A 60-step drag to 50%: real cards 239ms after it stopped, 31 drawn, the chip at "1,042 of
   2,083". The only reads were the landing pages (950, 1000, 1050).
3. Media Back from video 1,038 lands on 1,038. The cards show at once, the only read is the
   anchor's page (1000) and nothing at the top is read. The landing scroll is 8px lower than
   before: same entry, not the exact pixel.
4. Grid → Table → Grid from 1,041: Table lands on 1,042 at 44px rows, Grid back on 1,041.
5. Films: "2,026 films", 30 drawn at the top and 60 at 70% depth, every card 276px, the chip at
   "1,417 of 2,026".
6. Tags Posters, All tab: 4,045 rows (2,037 tags then 2,008 categories), every card 224px. At the
   boundary, 2034–2036 are tags and 2037–2040 categories. Posters → Table from 1,935 lands on
   1,936, `aria-rowcount` 4,046, 44px rows.
7. Person 9000 (47 videos, the fixture's largest entity): "47 videos", 12 drawn, the list starts
   below the details (1,142px), Films follows the last video, and `#films` lands as far down as the
   page allows. The fixture has no entity with hundreds of videos, so deep scroll on an entity
   page went unchecked.
8. A 2,083-video snapshot playlist: 18 drawn, `aria-setsize` 2,083. Removing the first card in
   view at 60% depth keeps `scrollY` (105,930), the next card moves up, and the count reads 2,082
   then 2,081.

Found and fixed during this run:
- Removing a playlist card jumped the list to the top. The page replaces its playlist object, and
  the list's restart read the props through it. The restart now keys on a derived string, which is
  also how the entity videos guard against a reloaded facet.
- From code review: a stale cached Back never ended the restore's fetch hold (a refresh now ends
  it). Grid ↔ Table and Posters ↔ Table didn't hold the first entry. The Recently added shelf could
  take a filtered first page. An arrow key no longer entered the Media grid from outside. The Chips
  view read the Posters stream it never showed.

Known gaps, not fixed: keyboard focus no longer starts a card's hover montage (F83), because the
roving stop is the cell, not the link. On an entity page the chip also shows while the details
above the list scroll. They are HOLODEX-605 and HOLODEX-606.

## 33. List views — the shared Table view and Tags Posters (F82, HOLODEX-32 / 42 / 46)

Media, People and Tags gain a Table view drawn by one shared table, and Tags gains a Posters view
backed by an owner-uploaded tag image ([spec](specs/list-views.md),
[handoff](design/list-views-handoff.md)). Risks, ranked by how quietly they would fail:

1. **Two sorts again (HOLODEX-473).** A header click that keeps its own sort state, or that maps to
   a value Sort doesn't offer, splits the header's arrow from the Sort select and the URL.
2. **A tag image upload that skips the image gate.** This is a new upload surface: a visitor upload,
   an oversized or hostile file, or bytes stored without the clean-and-re-encode step that person
   and studio images pass through.
3. **Owner-only columns reach a visitor.** Size and Done would show as blank columns, or as values
   if the redaction ever regressed.
4. **The table scrolls sideways on a phone**, because a column didn't drop or a long title widened
   a non-fixed table.
5. **A view choice that is lost or forced.** People's existing List/Poster choice is dropped when
   its storage moves to the generic key, or arrival writes storage (F73 R7).
6. **A tag poster that leaks or vanishes across a merge or delete.** The surviving tag loses the
   image, or a deleted tag leaves its file on disk.
7. **Load more or Back breaks in Table view.** Rows repeat, focus is lost, or Back restores Grid.

### 33.1 Unit (Vitest)

| # | Case | Guards risk |
|---|---|---|
| V1 | The view preference reads `holodex:view:<page>` per page. An absent or unknown value gives the page's default. People's stored `list` and `poster` still resolve, so no one's choice changes. | 5 |
| V2 | **Reading the preference makes zero `localStorage.setItem` calls** (spy). The toggle handler writes exactly that page's key. | 5 |
| V3 | **Every column with a sort key names an entry in that page's sort list**, for Media, People and Tags. A column whose key is missing fails here, not in the browser. | 1 |
| V4 | Header click: another column's key returns that sort value. The active column returns its opposite direction when the list has one, and the same value when it doesn't. A column with no key returns nothing. | 1 |
| V5 | `aria-sort`: `ascending` or `descending` on the active column, `none` on the other sortable columns, and absent on plain headers. | 1, a11y |
| V6 | Column visibility for (columns, width, owner): owner-only columns never appear for a visitor at any width. The name column always appears. Each page's keep-below breakpoints match the handoff's column tables. | 3, 4 |
| V7 | Each page's column list is the handoff's, in its order. This is a snapshot of labels and alignment, so a reorder is a deliberate diff. | spec P0-4 |

### 33.2 Go: the tag image (`internal/api/tag_images_test.go`, new)

The tests mirror the studio image tests, and `/security-review` reads them. Seven `TestTagImage_*`
cases, plus an `image` case in the repo's `TestOrphanTag_AuthoredSurvives`.
- **Owner gate.** A visitor's or a wrong token's upload, and a visitor's delete, are refused 401/403,
  and nothing is stored or removed.
- **The bytes gate.** Uploads use the studio image bounds (10 MiB, 1000px) through the shared
  `parseImageUpload` → `personimage.Normalize`.
  - An upload over the cap is refused 400, and so is a non-image.
  - A transparent PNG is served as PNG (alpha kept).
  - The decompression-bomb guard and the metadata strip are the normaliser's own, tested once in
    `internal/personimage`; they are not re-tested per store.
- **Serve.** With no image the route returns 404. After an upload it returns decodable bytes with
  `nosniff` and the immutable cache header. A replace advances the version and leaves only the new
  file on disk. A replace whose file can't be written answers 500 and leaves the previous image
  serving at its old version (`TestTagImage_FailedReplaceKeepsThePreviousImage`).
- **List and detail.** Both carry `image_url` stamped `?v={id}` for a tag with an image and nothing
  for a tag without one: a URL, never a blob.
- **Lifecycle.**
  - Renaming a tag keeps its image.
  - A merge into a survivor with no image carries the loser's image (same version) and removes the
    loser's directory. A merge into a survivor with its own keeps the survivor's and removes the
    loser's file.
  - A tag with an image is never orphan-swept. Merge is the only way a tag with an image goes, so no
    file is ever stranded.
  - **Mutation-tested (2026-10-24):** dropping the `tag_images` id move fails
    `TestTagImage_MergeCarriesImageToASurvivorWithout`, and mounting the mutations outside
    `requireOwner` fails `TestTagImage_MutationsRequireOwner` ("visitor upload = 201").

### 33.3 Geometry harness (§12)

The view is a remembered choice, not a URL state, and the harness addresses pages by URL, so a
new **`view:<view>` preparation** (`browser.mjs`) reaches it: it writes `holodex:view:<page>` for
the URL's page, reloads, waits for that view's toggle cell to be pressed, then removes the key so
the rest of the width cell's shared context keeps its default. A new **`aspect`** metric (width ÷
height) measures the poster frame's shape. The pages are `TABLE_PAGES`: `/`, `/people`, `/tags`
and `/tags?type=categories`.

| Key | Pages · widths | Measure | Expect | Finds |
|---|---|---|---|---|
| `list-table-no-horizontal-overflow` | `TABLE_PAGES` · all | `:document` `overflowX` | 0 | A column that didn't drop, or a table that isn't fixed-layout (risk 4). |
| `list-table-row-height` | `TABLE_PAGES` · all | each `tbody tr` height | 43–45 | A wrapping cell or a stray padding. |
| `list-table-drops-columns-at-phone` | `/`, `/tags` · phone | each `th.hidden` width | 0 | A low-priority column still taking width (the priority rule regressed). |
| `list-table-keeps-columns-at-phone` | `TABLE_PAGES` · phone | count of `th:not(.hidden)` | ≥ 2 | A row down to its name alone. |
| `list-table-visitor-no-owner-columns` | `/` · wide, `visitor-view` | count of `thead th` | exactly 4 | Size or Done reaching a visitor (risk 3). |
| `az-rail-clear-of-table` | `/people` · phone | each last `td` `gutterRight` | ≥ 26 | The A–Z rail over the Done ring. |
| `tag-poster-aspect` | `/tags`, `?type=categories` · all | each `.poster-card-frame` `aspect` | 1.76–1.79 | A poster frame that drifted off 16:9. |

**As built and run (2026-10-24, `backend-stress-open-9600` + `web-9600`, the stress fixture).**
All seven pass: 48 checks over 4 width cells, with F73's `list-page-no-horizontal-overflow`
still passing 32/32 beside them. The same run reported `az-rail-clear-of-rows` (§20.2) **VOID** on
`/people` and `/studios`: its `li.scroll-mt-16` selector matches nothing since F80 moved
`scroll-mt-16` onto the list wrapper. That is stale on `main` too and is not this epic's; it needs
its selector updated.

### 33.4 Navigation harness (§20.6)

Two scenarios:
- **`table-back-restores-view-rows-scroll`.** Media in Table view: Load more, scroll to the 60th
  row, open a row in view, go Back. Expect the Table view, every loaded row, and the same `scrollY`.
- **`table-header-sets-the-one-sort`.** People in Table view: click the Videos header. Expect
  `?sort=count`, `holodex:sort:people` = `count`, the Sort select on `count`, and
  `aria-sort="descending"` on the header.

**Run 2026-10-24 (same pair):** both new scenarios pass, and so do 9 of the 10 existing ones.
`two-tabs-independent` fails with "could not scroll to 800 (stuck at 737)": its random-sort People
tab has only the 50-row first page since F80, too short for its 800px target at 1440px. This
branch doesn't touch the People List view, so the failure is very likely on `main` as well (not
confirmed there); the scenario needs a target the first page can reach.

### 33.5 Live QA (`backend-stress` + `web`, Cinémathèque)

1. `[smoke]` Media: switch to Table, reload, still Table. People and Tags keep their own views.
2. `[agent]` Click each header on each page. The Sort select, the URL and the header arrow agree
   after every click. Click it again to flip the direction where both directions exist.
3. `[agent]` As a visitor, Media's Table has no Size or Done column, and nothing shows where they
   were.
4. `[agent]` At 375px, each page's Table has its kept columns, and the page has no sideways
   scroll. In People with name sort, the A–Z rail doesn't cover the rings.
5. `[agent]` Load more in Table view on all three pages: no duplicate rows, and focus lands on the
   first new row.
6. `[human]` Keyboard: Tab goes toolbar → headers → rows. Enter on a row opens the item. A screen
   reader announces "Added, sorted newest first".
7. `[agent]` Upload, replace and remove a poster on a tag's page. Check the list card each time,
   then the placeholder.
8. `[agent]` Merge a tag that has a poster into one that doesn't: the image carries over. Merge two
   tags that both have posters: the survivor keeps its own.
9. `[human]` Tags Posters with no images at all reads as a deliberate, even grid of placeholders.
   Categories are distinguishable by the accent glyph.
10. `[smoke]` An owner who had People set to Poster before the upgrade still lands in Poster.

**Run 2026-10-24** (`backend-stress` and the open pair, Cinémathèque):
- **1, 10:** pass. A seeded `poster` choice opened People in Poster. Table survived a reload on
  Media, and each page kept its own view.
- **2:** pass. Tags' Videos header moved the Sort select, `?sort=`, `holodex:sort:tags` and
  `aria-sort` together. The nav scenario repeats it on People.
- **3, 4:** pass, by the §33.3 geometry run.
- **5:** pass with one note. People loaded 164 rows and Media 183, with no duplicates.
  - On People's last Load more, focus landed on the first new row's link (row 151).
  - Media's Load more has never moved focus, in the grid either, so it doesn't here. That is
    existing behaviour, not this epic's.
  - Tags fits in one page on this fixture (137 tags + 100 categories), so its Load more wasn't
    exercised.
- **7:** pass. Upload (through the route) showed on the list card and the tag page, Remove went
  through its "Remove?" confirm to the empty slot, and the empty slot shows Upload beside its "+".
  Replace is covered by the Go tests, not live.
- **8:** covered by the Go merge tests (§33.2), not live: a merge can't be undone on the shared
  fixture.
- **6, 9:** `[human]`, run by the owner on 2026-10-24 on the open pair: pass ("looks fine").

### 33.6 Standing gaps

- Nothing automated checks the placeholder's look. Item 9 is a human judgement.
- Nothing automated checks the keyboard order or the screen-reader announcement (item 6).
- The upload's busy and error states are QA'd by hand. They are the existing slot's states, which
  the studio image QA already covered.

## 34. Source choices — Removed (N) and the folded chip (F30.3g, F36 P1-6, HOLODEX-69 / 138)

There are two changes ([F30.3g](specs/metadata-curation.md), [F36 P1-6](specs/field-source-of-truth.md),
[handoff](design/source-choices-restore-handoff.md)). The owner's detail read now lists each multi-value
field's removed values. And source candidates that differ only in case, spacing or punctuation fold
into one choice.

The risks, ranked:

1. **A visitor read leaks removed values.** This is the one security-relevant failure: curation is
   owner data.
2. **The fold swallows a real difference.** Two bios that differ in a word become one choice, and
   the owner can't pick the other.
3. **Restore doesn't bring the value back,** or brings it back without its provenance.
4. **A field whose every value was removed drops out of the owner's read,** so its removals become
   unreachable.

### 34.1 Unit, Go: the resolver option (`internal/resolver/resolver_test.go`)

Table-driven and pure, in-memory curation and enrichment maps as the existing F30 cases use.

1. With the owner option on, a merge field with one `suppress` row lists that value under its
   removals, spelled as stored (the display value, not the norm key).
2. A removal whose norm key no layer supplies now carries `not sent now`. One a provider still
   sends doesn't.
3. Every value suppressed: with the option on, the field stays in `resolved[]`, with no values and
   N removals. With the option off, it's dropped exactly as today.
4. **With the option off, `Resolve` returns exactly what it returns today** for the same inputs. A
   deep-equal against the option-less call is the guard for risk 1 at the unit level.
5. `nowrite` and `add` rows never appear as removals. A suppressed value that's also manually added
   stays hidden (suppress beats a manual add) and lists as a removal without `not sent now`,
   because lifting the removal would bring it back.
6. Replace (single-value) fields never carry removals.
7. The same cases hold over a person baseline (`record`), so the option is entity-generic.

### 34.2 Endpoint, Go: owner and visitor reads

`internal/api` tests for the media, person and studio detail reads, against the test DB:

1. Owner, gated backend: the field carries its removals. Visitor (no token) on the same entity: no
   removals key anywhere in the payload, and a fully removed field is absent. These are risk 1's
   tests, one per entity type.
2. Restore round trip: suppress, read (one removal), clear the suppress row, read (the value is back
   in `values`, with its sources, and there are zero removals). F30.2e is already tested at
   `person_decisions_test.go`; these extend it to read the removal list on both sides.
3. An open backend (no `ADMIN_TOKEN`) treats every client as the owner and gets removals. That's the
   documented posture, not a leak.

### 34.3 Unit, web: the fold (`web/src/lib/f36.test.ts`)

`sourceChips` cases, each asserting the chip count, every chip's `labels`, and the shown `value`:

1. Case only (`The Long Night` / `the long night`): one baseline chip naming both.
2. Whitespace only: a doubled space and leading or trailing space fold.
3. Punctuation and symbols: a trailing full stop, curly versus straight apostrophes, an en dash
   versus a hyphen, and `&` versus nothing all fold. These are the owner's 2026-10-25 calls.
4. Provider-only fold: two providers that match each other but not the baseline share one chip.
   It shows the first provider in trust order, and its `decisionSource` is that provider's.
5. **A one-word difference does not fold.** These are risk 2's tests: two bios differing in one
   word, and two titles differing in one digit.
6. An empty baseline doesn't absorb a provider. That's today's guard, kept.
7. Custom stays last, and selection resolution (`resolveSelection`) still finds the decided chip
   when its source folded into the baseline.

### 34.4 Browser, web: the disclosure

These run in `CurationFieldRow.svelte.test.ts` and a `CurationChip` removed-mode case.

1. No removals: no toggle in the DOM.
2. N removals: the toggle reads `Removed (N)` with `aria-expanded="false"`. Clicking it opens the
   line (`aria-expanded="true"`, the `aria-controls` target present), and nothing is sent.
3. Removed chip: dashed, no edit or don't-write control, and its `Restore {value}` button is
   present without hover. A not-sent-now chip carries the suffix and the longer `aria-label`.
4. Restore calls the clear transport with `{action:'suppress', value}`, then `onchanged`. Focus
   moves to the next Restore, or to + Add when the line empties.
5. The `aria-live` region announces the three messages from the handoff.
6. A field with no values and N removals renders + Add and the toggle.
7. `isOwner={false}`: no toggle and no removed chips, even when the field carries removals.
8. Typing a removed value (any casing) into + Add calls the clear transport for its removal. For a
   not-sent-now value, it then adds the value too. It never sends only an add, which would stay
   hidden behind the removal.

**Built (backend), 2026-10-25.** `internal/resolver/removed_test.go` covers 34.1.1–34.1.7, with
`Options.ListRemoved` and `ResolvedField.Removed`. `internal/api/removed_values_test.go` covers
34.2.1 for person and 34.2.2. It also adds a media actor case: a removed person folds into one
entry under their canonical name, and a removal still held by a manual add isn't `not sent now`.
`TestRemovedValues_MediaGenresAllRemovedKept` pins that the genre writeback pass keeps a genres row
whose every genre was removed. Mutation-checked: it fails without that fix, and the person visitor
test fails when the read ignores the owner flag. Media and studio set the option in the same
one-line way as person. **Gap:** the 34.2.1 visitor test covers person only, because the media and
studio test servers have no token-gated variant yet.

**Built (frontend), 2026-10-25.**
- `f36.test.ts` "sourceChips folding (P1-6)" covers 34.3.1–34.3.7. One case is new: an
  all-punctuation value still folds with its exact twin.
- `CurationFieldRow.svelte.test.ts` "Removed (N)" covers 34.4.1–34.4.8. Its focus case checks the
  move to + Add once the last removal is restored.
- Mutation-checked: matching providers on the trimmed value fails 11 fold cases, and keeping
  symbols in `foldKey` fails the `+` case.

### 34.5 Live QA

Run the handoff's QA list (1–10) against the stress fixture's owner backend, with a media merge
field, a studio field and a person bio:

- The `[agent]` items go through the browser pane.
- Items 9 and 10 (keyboard, screen reader, the Cinémathèque read of the dashed chip) are the
  owner's.

**Run 2026-10-25** (`backend-stress-open-9600` + `web-9600`, media 9146's Director row, since the
fixture has no other curated merge row on the media page):

- Items 1–4 pass. Removed (1) appeared closed and muted. It opened in ink, with a dashed 24px chip
  and a visible Restore. Restore returned the value, removed the toggle, moved focus to + Add and
  announced "Restored …".
- Item 4: with both values removed, the row kept + Add and Removed (2).
- Removing through ✕ announced "Removed … 1 removed."
- Re-adding a removed director through the person picker lifted the removal.
- Item 8: at 375px there was no horizontal scroll, and the Restore hit area measured 24×24.
- Not run live:
  - Item 5 (not sent now) and item 7 (the fold) are unit- and browser-tested only. The fixture
    has neither case.
  - Item 6 (visitor): the open backend treats everyone as the owner. It's covered by 34.2.1.

The QA data was cleared afterwards. The two director names stay as person rows in the fixture,
created by the add's relink.

### 34.6 Mutation checks

- Force the owner option on for every read in one detail handler: 34.2.1's visitor test must fail.
- Revert the fold to `trim()` equality: 34.3.1–34.3.3 must fail.
- Drop punctuation stripping alone: only 34.3.3 fails.

### 34.7 Standing gaps

- How the dashed chip reads (not in effect, not an add affordance) is a human judgement (handoff
  QA 10).
- Folding over a person's bio in the writeback dialog is covered by the shared `sourceChips` unit
  tests, not by a dialog test.

## 35. Moving thumbnails — the hover montage (F83, HOLODEX-578)

A grid card plays a short silent montage on hover or focus. Montages are made by their own
background pipeline, beside the stills, and ship in manual mode
([spec](specs/moving-thumbnails.md),
[architecture](architecture/media-ingest.md#hover-montages-a-silent-mp4-tier-beside-the-still-pipeline-owner-gated-by-mode),
[handoff](design/moving-thumbnails-handoff.md)). Risks, ranked by how quietly they would fail:

1. **Manual mode leaks into automatic.** A startup sweep, a scan or a browse page queues montages
   when the owner hasn't asked. That's unattended ffmpeg work on the production library, which is
   exactly what RD6 exists to prevent.
2. **Montages starve stills.** A montage worker takes a job while stills are waiting, so new
   videos sit without a still (P0-10).
3. **The still pipeline grows a montage dependency (RD5).** A still regenerate, a poster upload or
   a still failure reaches, resets or records against the montage.
4. **A visitor can start ffmpeg work.** The request route is reachable without the owner check,
   the same class of bug as HOLODEX-596.
5. **A broken montage file plays as a blank or frozen card.** Audio slips in, the moov atom sits at
   the end, or the clip count or span is wrong. Only real ffmpeg shows this.
6. **The card flashes, sticks or plays when it shouldn't.** Motion shows before its first frame, two
   cards play at once, reduced motion or touch still plays, or a missing montage is requested on
   every hover.
7. **Disk or CPU blow-up on a large library.** Workers ignore the count, or a failed video is
   retried on every browse.

### 35.1 Go unit: `internal/montage`

| # | Case | Guards risk |
|---|---|---|
| G1 | `ParseMode`: `off`, `manual` and `automatic` parse. Empty gives **manual**, and an unknown value is a startup error, never a silent default. Workers default to **1**, and 0 or less becomes 1. | 1, 7 |
| G2 | **Manual:** `Run` performs no startup sweep, `EnqueueVisible` (the list-response hook) is a no-op, and only `Request(id)` enqueues. | 1 |
| G3 | **Automatic:** the startup sweep queues exactly the videos with no `video_montages` row and a duration of at least 6 s. `EnqueueVisible` queues only never-attempted ids. | 1, 7 |
| G4 | **Off:** no worker goroutine starts, and `Request` returns `ErrDisabled`. | 1 |
| G5 | **Behind stills:** with the still-queue stats fake reporting `depth > 0`, a worker takes nothing. When it drops to 0, the worker takes the job. Owner requests jump the montage queue but still wait on stills. | 2 |
| G6 | Sampling: for durations of 600 s, 60 s, 20 s, 6 s and 5 s, the clip start times match the spec (6 clips over 10%–90%; fewer under 30 s, at least 2; none under 6 s, which gives `ErrTooShort`). The function is table-driven and pure. | 5 |
| G7 | `buildArgs` pins the argv: one `-ss t -t 1 -i` per clip **before** each input, a `concat=n=N:v=1:a=0` filter, `-an`, `-movflags +faststart`, `-pix_fmt yuv420p`, and a scale no wider than `thumbnail_width`. It writes a `.tmp` that is renamed into place. | 5 |
| G8 | State: success upserts `generated`, and an ffmpeg error upserts `failed` with the error text. Neither touches `videos.thumbnail_state` (asserted by reading the column). | 3 |
| G9 | File change: `Invalidate(id)` re-enqueues only when a row exists, and does nothing in off mode. It is wired to the maintenance worker's post-write hook only, never the writeback queue's (QA 8). | 3 |
| G10 | Dedup: requesting the same id twice while it is queued leaves one job. | 7 |

### 35.2 Go: the boundary (RD5)

- **Import guard:** `go list -deps ./internal/thumbnail/...` must not contain `internal/montage`.
  This runs as a test in `internal/thumbnail`, so a future import fails CI.
- `TestThumbnailRegenerate_LeavesMontage`: a still regenerate, a poster upload and a still failure
  each leave the `video_montages` row and the `.mp4` byte-identical.

### 35.3 Go API (`internal/api/montage_test.go`, new)

| # | Case | Guards risk |
|---|---|---|
| A1 | `POST /api/v1/media/{id}/montage`: a visitor and a wrong token get 401/403 and nothing is queued. The owner gets 202 in manual and automatic mode, and 409 (`ErrDisabled`) in off mode. | 4, 1 |
| A2 | `GET /api/v1/media/{id}/montage`: 404 while missing, then 200 `video/mp4`. `Range: bytes=0-99` gives 206, an unchanged `If-Modified-Since` gives 304, and a soft-deleted video gives 404. | 5 |
| A3 | `montage_url` appears in the list and detail payloads only when the file exists, and carries `?v=<mtime>`. | 6 |
| A4 | The montage status read gives none, waiting, making, ready (with size) or failed (with reason) for the owner. A visitor gets no status field. | 4 |
| A5 | A list response in manual mode calls nothing on the montage manager (spy), and in automatic mode passes only visible never-attempted ids. | 1 |

### 35.4 Integration (`-tags integration`, and `make test-image`)

`TestMontage_RealFFmpeg` cuts a montage from a generated 40 s test clip and probes the result:
- the container is MP4 with exactly one H.264 video stream and **no audio stream**;
- the duration is 6 s ± 0.2;
- the moov atom comes before mdat (faststart);
- the width is at most `thumbnail_width`.

Add the `montage` package to `make test-image`, so ffmpeg 7.1 in the image is the one tested.

### 35.5 Frontend (Vitest)

| # | Case | Guards risk |
|---|---|---|
| F1 | The playback controller holds one active card. Starting B releases A. | 6 |
| F2 | Arm timing (fake timers): `src` is set on pointer enter. Visibility flips only after **both** 400 ms **and** a `playing` event. Leaving before 400 ms clears `src` and calls `load()`. | 6 |
| F3 | Focus plays at once, and Escape and blur release. | 6, a11y |
| F4 | Reduced motion, a coarse pointer, no `montage_url`, or a prior `error` event: no `<video>` is mounted, so no request is possible. | 6 |
| F5 | (`montageStatus.test.ts`, `MontageStatus.svelte.test.ts`) The Maintenance section's Hover montage row maps each status to its value text and actions per the handoff table. Waiting and making show no button. Polling stops on ready or failed and on unmount. The row is absent for a visitor and in off mode. | 4, 6 |

### 35.6 QA checklist (`[smoke]` / `[agent]` / `[human]`)

1. `[smoke]` Start a backend with no montage setting: the activity view shows `Montages · manual ·
   0 waiting · 1 worker`, and nothing is queued after a full scan.
2. `[agent]` On a video page, press Make montage: Waiting, then Making, then Ready with a size.
   Preview plays it. Hovering its card in the grid plays it after about 400 ms.
3. `[agent]` Hover a card with no montage: no request for a montage appears in the network panel.
4. `[agent]` Turn on reduced motion (emulated): hovering a ready card never plays it.
5. `[agent]` Tab across ready cards: each plays on focus, Escape stops it, and only one plays at a
   time.
6. `[agent]` Poster layout: the montage fills the 2:3 frame, cropped, with no letterbox.
7. `[agent]` As a visitor (gated backend), there's no Maintenance section (so no Hover montage or Thumbnail row), and `POST …/montage` is refused.
8. `[agent]` Regenerate the still of a video with a montage, then write back a tag change to it:
   in both cases the montage file, its status and the montage queue stay unchanged.
9. `[human]` Production test in manual mode: request montages for hand-picked videos, then judge
   generation time, size and quality. This gates switching to automatic (spec Success Metrics).
10. `[human]` Does motion over the still feel right, or is 400 ms too eager or too slow? This feeds
    spec Q2.

### 35.7 Mutation checks

- Make `EnqueueVisible` ignore the mode: G2 and A5 must fail.
- Drop the stills-waiting check: G5 must fail.
- Remove `-an`: 35.4 must fail on the audio-stream assertion.
- Move the request route out of the owner group: A1 must fail.
- Flip visibility on `src` assignment instead of `playing`: F2 must fail.

### 35.8 Standing gaps

- Disk use across a full library is measured once on the stress fixture (spec Q3), not asserted.
- Real decoder behaviour (Safari Range handling, iOS) is checked by hand, not in CI.

## 36. Thumbnail frame picker (F84, HOLODEX-35)

Regenerate thumbnail opens a picker where the owner scrubs a muted video and keeps the frame on
screen. The frame is captured in the browser and saved through the existing poster upload
([spec](specs/thumbnail-frame-picker.md),
[handoff](design/thumbnail-frame-picker-handoff.md)). No backend code changes, so the upload's Go
tests (F52) still cover storage. Risks, ranked by how quietly they would fail:

1. **The saved image is not the frame on screen.** A capture taken mid-seek, or a step that
   skips or repeats a frame, saves a neighbour. That is the bug this feature exists to remove.
2. **Sound plays.** A `play()`, native controls or an unmuted element makes noise from the
   owner's speakers (P0-7).
3. **Steps are the wrong size.** A trackpad flings dozens of frames, or one notch moves two.
4. **The modal closes on failure** and the owner loses the selected frame.

### 36.1 Frontend unit (`video/framePicker.test.ts`)

| # | Case | Guards risk |
|---|---|---|
| F1 | `stepTarget`: from a frame at `t` with interval `d`, forward seeks to `t + 1.5d` and back to `t − 0.5d`, which is the middle of the neighbouring frame, so float error can't land on the wrong one. The result is clamped to `[0, duration]`. | 1 |
| F2 | `frameInterval`: two presented media times give their difference. Zero, negative or implausible values (over 0.5 s) fall back to 1/30. | 1, 3 |
| F3 | `WheelStepper`: a 100px pixel notch gives one step, 3 × 20px trackpad deltas give one step after the third, a line-mode delta of 3 counts as one notch, and a direction change resets the remainder. | 3 |
| F4 | `timecode`: 784.4 s at 1/25 gives `13:04 · frame 10`, an hour-long time gains an hour field, and the frame number never reaches the frame rate. | — |

### 36.2 Frontend component (`ThumbnailFramePicker.svelte.test.ts`)

| # | Case | Guards risk |
|---|---|---|
| C1 | The `<video>` is `muted`, has no `controls` and no `autoplay`, and `play` is never called across a drag, keys, the wheel and a save (spy on `HTMLMediaElement.prototype.play`). | 2 |
| C2 | ArrowRight and ArrowLeft each set `currentTime` once, to the middle of the neighbouring frame. | 1 |
| C3 | Use this frame waits for a pending seek, then calls `onuse` with a JPEG `File`. A rejected `onuse` keeps the dialog open and shows the message. | 1, 4 |
| C4 | Cancel calls `onclose`, and Reset to automatic calls `onreset`. Neither calls `onuse`. | — |

### 36.3 QA checklist (`[smoke]` / `[agent]` / `[human]`)

1. `[agent]` Owner on a video page: Regenerate thumbnail opens the picker at the player's position,
   and the page player is paused.
2. `[agent]` Drag along the bar, including past its ends: the frame follows, and the time and frame
   readout update.
3. `[agent]` ← and → step exactly one frame (the frame number changes by one), and wheel notches
   step one each without scrolling the page.
4. `[agent]` Use this frame: the dialog closes, and the page poster and the grid card show the
   chosen frame. The thumbnail state is `uploaded`.
5. `[agent]` Cancel, Escape and the backdrop change nothing. Reset to automatic regenerates as the
   old button did.
6. `[agent]` Nothing in the picker raises the element's volume or starts playback (checked by
   reading `paused`, `muted` and `volume` after each step above).
7. `[human]` Compare the saved image with the frame shown, on a file with a non-zero start time
   (MPEG-TS) and on a variable-frame-rate file: they must be identical frames.

### 36.4 Standing gaps

- Real decoding and seeking can't run in jsdom. Frame accuracy across containers is checked by hand
  (QA 7), not in CI.

## 37. Choose the video poster in the writeback dialog (F85, HOLODEX-599)

The writeback dialog's Poster row becomes the one poster chooser. A picked frame and an upload each
get their own source slot and become a `local:<kind>` poster decision, the served poster is
presented from the decision, and Write embeds a held image without a download
([spec](specs/writeback-poster-sources.md),
[handoff](design/writeback-poster-chooser-handoff.md); slots and the presenter in
[media-ingest.md](architecture/media-ingest.md), the decision in
[field-resolution.md](architecture/field-resolution.md), the embed in
[writeback.md](architecture/writeback.md), the perimeter in
[security-perimeter.md](architecture/security-perimeter.md)). Risks, ranked by how quietly they
would fail:

1. **A writeback swaps the owner's poster for the file's cover art.** This happens today: the
   post-write re-extract (`ExtractEmbedded`, from `internal/api/writeback.go` and the queued
   `postWrite` in `cmd/holodex/main.go`) overwrites the served pair, upload included. Nothing
   errors; the page just shows the wrong image (P0-6).
2. **The wrong image reaches the file.** The automatic frame is embedded without being chosen, an
   older frame is written after a newer one replaced its slot, or a path from the payload is
   trusted (P0-5, P0-7, P0-8).
3. **Write reports in sync when it isn't.** The ledger records the token from enqueue time, not
   the bytes copied, so a slot replaced in between reads `=` (P0-5).
4. **A held image is fetched over the network,** which would put Holodex's own host on the asset
   allowlist (P0-5).
5. **Removing the upload leaves a dangling choice,** or touches the file (P0-9).
6. **The chooser's keyboard order breaks across groups,** or a no-poster provider takes focus
   (P0-1, P0-2).

### 37.1 Regression first (Go, write before the fix)

| # | Case | Proves |
|---|---|---|
| R1 | `internal/thumbnail/manager_test.go`: a video with embedded cover art has an uploaded poster as its served pair. Run `ExtractEmbedded` on the file, as the post-write hook does. The served pair's bytes are still the upload and its `?v=` token is unchanged. **This fails on `main`**: commit it red, then make it pass. | P0-6 |
| R2 | `internal/api/writeback_test.go`, the synchronous branch: with `local:upload` decided, a writeback of an unrelated field (title) completes and `GET` of the video's poster still returns the upload. Same case through the queued `postWrite` path. | P0-6 |

### 37.2 Go unit (`make test`)

| # | Case | Proves |
|---|---|---|
| G1 | `internal/fieldsource`: `local:frame`, `local:upload` and `local:automatic` parse for `poster_url` only. Any other kind, a `local:` source on another field, and a path-shaped kind (`local:../x`) are refused. | P0-5 (risk 2) |
| G2 | `internal/resolver`: a `local:<kind>` decision resolves to `local:<kind>#<sha256>` from the pre-loaded hashes. A new hash moves the token with no decision change. | P0-8 |
| G3 | `internal/resolver`: undecided, a held slot is listed in the `poster_url` candidates but never wins, so the value is the file's art or the provider default as today. A decision whose slot is empty resolves through the undecided default. | P0-1, P0-7 |
| G4 | `internal/resolver`: `LastWritten` holding the same token gives `in_sync`; a different hash for the same kind gives will-write. | P0-2, P0-5 |
| G5 | `internal/thumbnail`, `Present`: with no decision it serves `file`, else `auto`. A `local:<kind>` decision serves that slot. A `file` or `provider:<name>` decision serves `file`. A chosen slot that is missing falls through the same order. Present on unchanged winning bytes doesn't rewrite the pair. | P0-6, P0-7 |
| G6 | `internal/thumbnail`: a second picked frame replaces `{id}-frame.jpg` and leaves `{id}-upload.jpg` untouched, and the reverse. Each keeps one `video_poster_sources` row whose hash and frame time are the newest. | P0-8 |
| G7 | `internal/thumbnail`: an `automatic` source row exists only after the generation queue produces a frame. A file whose cover art was extracted has no `automatic` row, so no Automatic candidate. | P0-1 |
| G8 | `internal/api/video_poster_test.go`: the frame route and the upload route each store the slot and upsert `local:frame` / `local:upload` in one request, then present it, so the next poster `GET` returns it. Both refuse a visitor. | P0-3, P0-4 |
| G9 | `internal/api/video_poster_test.go`: removing the upload while `local:upload` is decided deletes the decision and presents the fallback. Removing it while another source is decided leaves that decision. Neither enqueues a writeback. | P0-9 |
| G10 | `internal/writeback`: a `local:<kind>#<hash>` image write copies the slot to a temp file and takes the existing cover path; the image fetcher is a stub that fails the test if called. A token with an unknown kind is refused. A missing slot fails the job and substitutes nothing. | P0-5 (risks 2, 4) |
| G11 | `internal/writeback`: the slot is replaced between enqueue and write. The ledger row carries the hash of the bytes copied, not the enqueued token, so the next resolve reads will-write rather than `in_sync`. | P0-5 (risk 3) |
| G12 | Boot backfill: an `embedded` row seeds the `file` slot, `generated` the `auto` slot, and `uploaded` the `upload` slot plus a `local:upload` decision, with its state reset to empty. Running it twice changes nothing. | P0-6 |
| G13 | The `poster_url` candidates for the frame slot carry its frame time, for the tile's title. | P1-1 |

### 37.3 Go integration (`make test-integration`)

Real `mkvpropedit`, `ffmpeg` and `exiftool`, as in `internal/writeback/cover_integration_test.go`.

| # | Case | Proves |
|---|---|---|
| I1 | MKV: `local:frame` decided over a fixture whose file already has cover art. Write. The file's cover attachment is byte-for-byte the frame slot's JPEG. The image fetcher is never called. | P0-5 |
| I2 | MP4: the same with `local:upload`, read back through `QuickTime:CoverArt`. | P0-5 |
| I3 | After each of I1's and I2's writes, the read-back re-extracts the new cover into the `file` slot, the served pair still shows the chosen image, and the next resolve reads the row `in_sync` from the `file_writebacks` ledger. | P0-5, P0-6 |
| I4 | A file with no cover art and no decision: run a writeback of another field. The file still has no cover art, though the `auto` slot is served. Then decide `local:automatic` and write: the file's cover is the automatic frame. | P0-7 |

### 37.4 Frontend (`cd web && npm run test`)

| # | File | Case | Proves |
|---|---|---|---|
| W1 | group builder (`curation/*.test.ts`, next to `SourceImageTiles.svelte`) | Groups come out file → Holodex → Automatic → providers. Holodex is omitted with neither image, and Automatic with no generated frame. A provider with no candidate gives a group with an empty list. Every group's tiles are a list. This is design QA 10.1. | P0-1 |
| W2 | `SourceImageTiles.svelte.test.ts` | A provider group with an empty list renders its caption and `no poster`, and no `[role=radio]`. `·file` with no cover art renders the `no cover` / `art` placeholder. | P0-1 |
| W3 | `SourceImageTiles.svelte.test.ts` | One `radiogroup`; only the staged tile has `tabindex="0"`. ArrowRight from the last Holodex tile stages the first tile of the next group, ArrowRight from the last tile wraps to `·file`, ArrowLeft reverses, and a no-poster provider is never focused. | P0-1, P0-2 |
| W4 | `SourceImageTiles.svelte.test.ts` | Each tile has `aria-checked` and the dot, so selection isn't colour alone. The `·frame` tile's `title` is `frame at {time}`. | P0-2, P1-1 |
| W5 | `WritebackFormDialog` test | The Poster row is a cockpit row: a staged `·upload` shows `↧` and counts in the footer. The text "Your uploaded poster stays on the page" and the `cover art` / `in file` placeholder appear nowhere. | P0-2, P0-11 |
| W6 | media page test | Maintenance → Thumbnail reads `Pick a frame`, and `Saving frame…` while the frame posts. `Regenerate thumbnail` is gone. | P0-10 |

### 37.5 QA checklist

Run the design handoff's checklist,
[§10 Verification checklist](design/writeback-poster-chooser-handoff.md#10-verification-checklist)
(10.0 to 10.12). It isn't restated here. Its P0 coverage: 10.2 is P0-3, 10.3 is P0-5 and P0-6,
10.4 is P0-4, P0-8 and P0-11, 10.5 is P0-1 and P0-7, 10.6 and 10.7 are P0-1 and P0-2, and 10.10 is
P0-10. Add one step it lacks: with `·upload` chosen, remove the upload on the page. The page falls
back, the row next opens undecided, and the file's cover art is unchanged (P0-9).

### 37.6 Standing gaps

- **A chosen image missing from storage** (spec open question) is covered only as far as G5's
  fall-through and G10's failed job. Whether the tile disappears is settled in the build; add a case
  then.
- **Several posters per provider** (HOLODEX-600) adds tiles to a provider group. W1's
  list-per-group shape and W3's flattened order are what keep that change keyboard-safe.
- §36's QA 4 expects the `uploaded` thumbnail state after Use this frame. F85 retires that state
  (G12), so the check becomes "`·frame` is the decided poster" (design QA 10.2).

## 38. Query language — AND, OR and NOT over browse (F87, HOLODEX-611)

One `expr` filter key holds the F87 text grammar. It is parsed and compiled only in Go
(`internal/query`) through the clause builder's fragments, typed in nav search query mode, and drawn
as chips on browse from a parse endpoint ([spec](specs/query-language.md),
[handoff](design/query-language-handoff.md); mechanism in
[browse-and-list-state.md](architecture/browse-and-list-state.md#boolean-queries-an-expr-key-parsed-once-in-go-compiled-through-the-builders-fragments),
perimeter in [security-perimeter.md](architecture/security-perimeter.md#query-expressions-are-untrusted-input-bounded-before-any-lookup)).
Risks, ranked by how quietly they would fail:

1. **A query returns the wrong set with no error.** Precedence or NOT scope is off by one level,
   so motivating query 1 applies `-tag:comedy` to one side of the OR only (P0-2).
2. **An owner-only condition answers a visitor** through an entry point that skips the shared check.
   The MCP tool already builds its filter without `mediaFilterFor` (P0-3, P0-8).
3. **Existing smart playlists change membership,** or a merge leaves a dead id inside `expr` that
   evaluates as a broader set (P0-10).
4. **`tag:12` and `?tag=12` drift apart,** for example one includes descendant Tags and the other
   doesn't (P0-1).
5. **An unknown name runs and shows an empty grid** instead of an error (P0-7).
6. **The chips draw a different query from the one that runs** (P0-6).
7. **User text reaches SQL or FTS5 as syntax** (P0-9, perimeter).

### 38.1 Go unit, `internal/query` (`make test`)

| # | Case | Proves |
|---|---|---|
| Q1 | Precedence table, parse → tree: `a b OR c` is `Or(And(a,b), c)`; `-a b` is `And(Not a, b)`; `-(a OR b)` is `Not(Or(a,b))`; motivating query 1, with and without its outer parentheses, gives the two different trees the spec describes. | P0-2 (risk 1) |
| Q2 | Round trip: for a corpus including the three motivating queries, parse → canonical print → parse gives an equal tree, and printing twice gives the same bytes. | P0-6, P0-10 |
| Q3 | `FuzzParse` (Go native fuzzing, seeded with Q1's corpus): never panics; any input that parses round-trips as Q2. Runs for a fixed short time in CI. | P0-2, P0-9 |
| Q4 | Caps: 1,001 bytes, depth 9 and 65 conditions are each refused with an error naming that cap; 1,000 / 8 / 64 parse. The name resolver passed in is a stub that fails the test if called on a refused input. | P0-9 |
| Q5 | Errors carry offsets: unknown field, unbalanced parenthesis, bad range (`duration:5m..`), each with the offset of the bad token. Offsets are counted in the same unit the client slices by (W3). | P0-7 |
| Q6 | Canonicalisation with a stub resolver: a Tag alias resolves to the Tag's id; casing and runs of whitespace don't matter; an unknown name is an error with suggestions; two people with one name is an ambiguous error listing both; durations print in seconds; bare words print as text, never as ids. | P0-1, P0-7, RD1 |
| Q7 | The owner-only check: `matched:any`, `matched:<provider>` and either one under `NOT` or inside an OR group are refused for a non-owner and allowed for the owner. A tree without them passes for both. | P0-3, P0-8 (risk 2) |
| Q8 | The compiler with a recording builder: every value is a bound argument (the SQL text has no input substring); `And` / `Or` / `Not` are fully parenthesised; a bare word emits the title MATCH through `ftsPrefixQuery` OR an exact-Tag subtree. | P0-2, risk 7 |

### 38.2 Go repo and API (`make test`, seeded SQLite)

| # | Case | Proves |
|---|---|---|
| A1 | Equivalence: for each flat key (`tag`, `person`, `studio_id`, `category_id`, `duration_*`, `year_*`, `resolution`), `ListVideoIDs` with `expr` holding the same condition returns exactly the flat filter's ids. The fixture has a Tag with a descendant and a video with two studios. | P0-1 (risk 4) |
| A2 | The three motivating queries on a fixture built so every wrong reading returns a different set (a comedy that's also action, a sci-fi film without fantasy, a Ford film in neither): each returns its expected ids exactly. | P0-2, P0-3 (risk 1) |
| A3 | `-tag:comedy` alone returns every active video except the tagged ones; `-matched:any` returns exactly the videos with no enrichment row; an expr matching nothing returns zero rows, not an error. | P0-2, P0-3 |
| A4 | Bare word `comedy` returns title matches plus *comedy*-tagged videos; `science` doesn't match *science-fiction* by Tag; creating a *drama* Tag later widens a stored bare `drama` with no rewrite. | RD1 |
| A5 | FTS and SQL syntax as data: bare words `"`, `*`, `NEAR`, `OR(`, `'; DROP` and a Tag value containing a quote are searched literally and return normally. | risk 7 |
| A6 | `GET /media?expr=` as a visitor: `matched:` → `401`, the same body shape as `missing_facet`; as the owner → results. A query over the caps → `400` naming the cap. | P0-8, P0-9 (risk 2) |
| A7 | `GET /api/v1/query/parse`: returns the canonical string, a display tree with current names and errors with offsets; as a visitor, `matched:` is refused. Renaming a Tag changes the display tree's name, not the canonical id. | P0-6, P0-7, P0-10 |
| A8 | Smart playlists: `canonicalPlaylistQuery` accepts `expr` and stores its canonical form; saving a **public** playlist whose `expr` holds `matched:` is refused; a private one saves. | P0-8, P0-10 (risk 2) |
| A9 | Existing playlists unchanged: golden test over stored `query` strings without `expr` (one per key family): the stored string and the evaluated id list are identical before and after this change, and `query_version` is unchanged. | P0-10 (risk 3) |
| A10 | Merge: merging a person referenced inside a stored `expr` rewrites the id in place (parse → rewrite → canonical print); a deleted Tag inside `expr` yields `stale_refs` and no evaluation. | P0-10 (risk 3) |
| A11 | `internal/mcp`: `search_videos` with `expr` as a non-owner and `matched:` is refused; as the owner it runs; a name argument resolves through aliases and the response carries the canonical string; the caps apply. | P0-8, P2-1 (risk 2) |

### 38.3 Frontend (`cd web && npm run test`)

| # | File | Case | Proves |
|---|---|---|---|
| W1 | chip model (`web/src/lib/query.test.ts`, the pure tree → chips function; markup in `sort/queryChips.test.ts`) | A plain AND → plain chips; query 1 → one group of `[AND(science-fiction, fantasy), action]` + NOT `comedy` + `Harrison Ford`; a tree with a second OR level → the Advanced row only, never a partial chip set. | P0-6 (risk 6) |
| W2 | chip model | Removing `fantasy` leaves `science-fiction` with no parentheses; removing a second member turns the group into a plain chip; the group `×` removes the whole group; each removal yields the expected `expr`. | P0-6 |
| W3 | error echo (`query.test.ts` slicing; `entity/QuerySuggestPanel.svelte.test.ts` DOM) | Slices before / bad / after at the response's offsets into three text nodes, including a query with `é` and a quoted name before the bad part; the DOM has no HTML from the query (no `{@html}`). | P0-7, perimeter |
| W4 | query-mode lexer (`query.test.ts`) | `harrison` stays plain search; `tag:`, `-x`, `OR`, `(` switch to query mode; the field under the caret is reported for `tag:sci`, `person:"Harrison F` and after a closing quote. | P0-4, P0-5 |
| W5 | nav search query mode | `QuerySuggestPanel.svelte.test.ts`: options are unfocusable with the highlight `aria-selected` (the combobox keeps focus); the owner-only example is the owner's only. `query.test.ts`: `fieldsFor(false)` never offers `matched`; a suggestion inserts with a trailing space. The live box (`role="combobox"`, ↑/↓, Tab, Enter with an error does nothing) is checked in QA items 1 to 3; the root layout has no component harness. | P0-4, P0-5, P0-7 |
| W6 | browse page | Empty result under an `expr` shows `No videos match this query.` and `Edit query`; a refused shared link shows the warn notice and no grid; `Edit as text` fills the nav box in query mode. Live QA plus the `query-back` harness scenario; the browse route has no component harness (§16). | P0-6, P0-7, P0-8 |

### 38.4 Nav harness and QA

- **Nav harness**: add one scenario, `--only query-back`: open browse from a typed query, scroll,
  open a video, press Back. The chips, the `expr` URL and the scroll position come back (F73
  list-state). Run under the `backend-stress-open-9600` profile.
- **QA checklist**: run the handoff's
  [Cinémathèque QA checklist](design/query-language-handoff.md#cinémathèque-qa-checklist)
  (items 1 to 8). It isn't restated here. Add one owner step: with `-matched:any` saved as a
  **private** smart playlist, sign out; opening it is a `404`, and pasting its browse URL shows
  the owner-only notice.

### 38.5 Standing gaps

- **Query performance at library scale** isn't tested: the caps bound the SQL, but no case times
  a 64-condition query on the `-big` stress fixture. Add one if a query is ever reported slow.
- **The natural-language tool** (P2-1) is out of scope; A11 covers the MCP `expr` contract it will
  use.

## 39. Rename media files from a template (F86, HOLODEX-602)

[Spec](specs/file-rename.md) · [architecture](architecture/file-rename.md) · the name bound in
[security-perimeter.md](architecture/security-perimeter.md#rename-names-metadata-becomes-a-path-component-only-through-one-builder)
· [handoff](design/file-rename-handoff.md).

Holodex renames a file in its own folder from the first template that fits. It is the first
feature that turns metadata into a path component, and a rename touches the one thing every other
feature keys on: `videos.file_path`. So the weight is on the filesystem and on identity, and the UI
is thin over a computed plan. Risks, ranked by how quietly and how permanently they would fail:

1. **A file is overwritten or lost** (P0-6, P0-14). Nothing undoes it. Guards: the no-overwrite
   primitive (`RENAME_NOREPLACE`, its case-folded fallback, `MoveFileEx` without replace); every
   collision check in NFC, case-folded; an untracked holder refuses; undo never disambiguates.
2. **A name escapes its folder or the library** (P0-5). Guards: one name builder, run again by the
   worker; `filepath.IsLocal` plus `Base(name) == name`; the folder `EvalSymlinks`-bounded inside
   `MEDIA_PATH`; every path `Lstat`ed and a symlink refused; `requireOwner` on every route.
3. **A video loses its identity** (P0-9). A stop between rename and record, or a scan mid-rename,
   inserts the new name as a new video, hides the old one, or locks the name as a hand edit.
   Guards: journal → rename → one transaction; boot recovery; the scanner reads pending rows; F79
   as the last net.
4. **A name reads back as different values** (P0-3, P0-11). The next parse puts a wrong title
   into review or auto-applies it. Guards: render and verify through the same compiled F48
   pattern; refuse, never fall through; echoes compared against the recorded value.
5. **A name is invalid on the other OS** (P0-4). It works in Docker on Linux and breaks on the
   owner's Windows share. Guard: one strictest builder on every platform.
6. **A name churns against the owner** (P0-7, P0-12, P0-13). Drift renames before metadata
   settles, or fights a hand edit. Guards: the settle window, the automatic lock, the mode order.
7. **A rename counts as an update** (P0-9). It jumps the video to the top of Updated.

### 39.1 Fixtures (synthesized in-test; nothing committed)

- **Media.** Small files written into `t.TempDir()` as the library root, with metadata from the
  scanner's `stubExtractor`. Rename never reads streams, so byte content only matters for the F79
  cases (reuse §26.2's seeded generator).
- **Templates.** `[{studio}] {title}`, `{title} - {studio}`, `{title} {provider-1-id}` and
  `{title}`, in that order unless a case says otherwise.
- **Values.** Titles and studio names that each break one rule: `Ada - Redux`, `Acme]`, `../etc`,
  `CON`, `con.txt`, `Ada.`, `Ada `, `a{b}c`, `a:b*c?`, a tab and newline run, an NFD `é`, and a
  254-byte title. Every hostile value appears as a title, a studio and a cast name.
- **Mounts.** The no-overwrite primitive takes its `renameat2` call as an injected function, so a
  test can return `EINVAL` or `ENOSYS` and drive the fallback on any host. A real case-insensitive
  mount is exercised only by the Windows run and by live QA.

### 39.2 Go unit: the name builder and the grammar (`internal/rename`, new; compiler in `internal/extract`)

| # | Case | Proves |
|---|---|---|
| N1 | First fitting template: with the four templates, a video with a studio takes template 1, one without takes template 4, one with a confirmed `provider-1` id and no studio takes template 3. A video with no title and no id fits none and says so. | P0-2 |
| N2 | Saving refuses a template with no `{title}` and no identity token, a repeated token, and an unknown token, each with its own message. `{provider-9-id}` for an unconfigured provider is unknown. Template text outside its tokens holding `:`, `/`, `\` or a control character is refused; `[{studio}] {title}` is accepted. The builder checks the whole name again, so a template that bypassed saving still can't produce such a name. | P0-1, P0-4, P0-5 |
| N3 | An identity token renders only from a **confirmed** match. An unconfirmed candidate id makes the template not fit. | P0-1 |
| N4 | Read-back refusal, each template listed alone so it is the first that fits: `{title} - {studio}` with title `Ada - Redux` is refused, with the parsed title and studio in the reason. `[{studio}] {title}` with studio `Acme]` is refused. The video keeps its name and does **not** fall through to a later template. | P0-3 |
| N5 | A name that an **earlier** template would read differently is refused, though its own template reads it back exactly. | P0-3 |
| N6 | Round trip: for every fixture value that survives sanitising, render → parse with the same compiled pattern gives exactly the sanitised values written. Run as a table plus a `testing/quick` property over random strings drawn from the hostile alphabet. | P0-3, P0-4 |
| N7 | Markers never refuse: a value with `{edition-x}` or `{part-2}` text loses its braces, so the identity, edition and part markers render and read back. | P0-3, P0-4 |
| N8 | Sanitising: `: \| *` become `-`, `"` becomes `'`, `/ \` become `+`, `;` becomes `,` (HOLODEX-632, `TestSanitizeValueSubstitutes`). `? < > !`, control characters (C0, DEL, C1), zero-width and text-direction marks (U+200B, U+200E, U+202E, U+2066) and braces are removed (`TestSanitizeValueRemoves`). A substituted `-` joins the word before it (`Ada : Love` → `Ada- Love`), while a `-` the value already had keeps its spaces. The whitespace run left behind is one space, and the result is NFC. A value with invalid UTF-8 is refused. One subtest per character. | P0-4 |
| N8b | The owner's character table (HOLODEX-633). `TestSanitizeValueOwnerTable`: a stand-in's own spaces collapse with the value's (`&` → ` and `), substitution is one pass (`!` → `;` and `;` → `!` don't chain), and a forbidden character missing from the table is still removed. `TestParseCharacters`: each refusal names one row. A refused row is a letter, digit, space, two characters, a brace or an invisible key, or a stand-in that holds `/`, a brace or a tab, runs past 8 characters, or keeps a forbidden character; a forbidden row that's missing is refused too. Added rows and deleted `!`/`;` rows pass. `TestRenameCharacterTable` (API): a preview renders with an unsaved table and saves nothing, a refused table returns 422 with a `characters` map on both preview and `PUT /admin/settings`, and a saved table reaches the plan. Frontend: `CharacterTable.svelte.test.ts`, the `RenamingCard` save-label and preview cases, and the browser example helper's unit tests mirror the Go cases. | P0-4 |
| N9 | A whole file name ending in a dot or a space is refused, never trimmed silently into a different read-back. The extension normally prevents it, so the case is a file with no extension. A stem ending in a dot before the extension (`Ada..mkv`) is valid on both OSes; the test pins whichever reading the builder takes (see 39.10). | P0-4 |
| N10 | Reserved names refused with and without an extension and in any case: `CON`, `con`, `Con.mkv`, `NUL`, `COM1`–`COM9`, `LPT1`–`LPT9`, `CONIN$`, `CONOUT$`, `COM¹`–`COM³`, `LPT¹`–`LPT³`. The part before the first dot decides: `NUL.tar.mkv` and `CON .mkv` are refused. `CONSOLE` and `COM10` are allowed. | P0-4 |
| N11 | Length counts **bytes**, extension and disambiguator included: 230 bytes passes, 231 is refused, a multibyte title that is under 231 characters but over 230 bytes is refused, and a name that fits plain but not with ` {hx-12345}` is refused when it needs the disambiguator, never falling through (HOLODEX-655). Never cut short. | P0-4, P0-6 |
| N12 | Folder bound: `../etc`, `.`, `..`, a value of only removed characters (empty name) and a value with a separator never produce a name; every produced name passes `filepath.IsLocal`, `Base(name) == name` and `Dir(Join(dir, name)) == dir`. A property test asserts the last three over N6's random inputs. | P0-5 |
| N13 | Collisions are planned case-folded in NFC: `ada lovelace.mkv` on disk collides with `Ada Lovelace.mkv`, and an NFD spelling collides with its NFC twin. | P0-4, P0-6 |
| N14 | Collision plan: an untracked holder refuses. A tracked holder keeps its name and the newcomer gets ` {hx-<id>}`. Several newcomers for a free name: the lowest id takes it plain. A name another video gives up in the same run counts as free, and a two-video swap needs no disambiguator. Planning the same inputs twice gives the same plan. | P0-6 |
| N15 | Case-only change (`ada.mkv` → `Ada.mkv`) is planned as a rename, not "already named", and not as a self-collision. | P0-4 |
| N16 | The extension never changes, including `.MKV` kept upper-case. | Concepts |
| N17 | Parse-back order: with a rename record, the template that **wrote** the name parses first, ahead of the owner's patterns and the current list. With none, the owner's patterns parse exactly as today; a name none of them fits is tried against the templates. The ` {hx-<id>}` disambiguator is stripped first and never becomes a value. | P0-11 |
| N18 | Echo suppression: a parsed value equal to the recorded `token_values` entry is not a filename value. A value that differs from the record is routed as F48 routes it, though it equals the **current** resolved value. A drifted name (resolved value changed, file not renamed) produces no filename value. | P0-11 |
| N19 | Identity tokens are always read, echo or not, and each reaches its own provider as a hint. A hand-made name carrying `{provider-1-../../x}` or an over-long id yields no hint. | P0-11 |
| N20 | Optional tokens (HOLODEX-621): the spec's `[{studio?}] {title} ({people?}) {year?} {part?} {edition?}` example gives every value, then `My Title 2026`, then `My Title`. A dropped token takes its touching brackets and literal text up to a space or a neighbouring token (`{title}-{part?}` → `{title}`), and leaves no double or edge space. Every built name reads back to the values written. | P0-1 |
| N21 | Optional-token refusals: `{title?} {studio}` (no required title or identity), more than six optional tokens, and `{part} {part?}` (repeated) are refused when saved. `{title?} {provider-1-id}` is accepted. | P0-1 |
| N22 | The film token: `{title} {film?} {part?}` renders `{film-<name>}` from a sanitised film name (`Ada: Lovelace - Redux` becomes `{film-Ada- Lovelace - Redux}`) and reads it back as written; with no film it drops; `{film}` alone is refused, since it isn't an identity token (`TestBuildFilmMarker`). End to end, a video linked to two films takes the first by name, and a video with none drops `{film?}` (`TestRenameFilmMarker`). | P0-1 |
| N23 | The length budget is derived, not typed (HOLODEX-655). `internal/workname`'s test asserts the resting-file limit is 255 minus the longest working-name chain a file at rest goes through (writeback's `.holodex-tmp` + exiftool's `_exiftool_tmp`, mkvpropedit's `.holodex-tmp.tags.xml`, maintenance's `.holodex-new`, `.holodex-orig`, `.holodex-cut.holodex-tmp`), and that a name at the limit plus every chain is at most 255 bytes. Rename's limit and writeback's up-front check both read that one number. Mutation: drop a chain from the list → a 230-byte-plus-chain name over 255 fails the test. | P0-4 |
| N24 | Too-long falls through (HOLODEX-655): templates `[{studio}] {title} ({people}) {year} {film?}`, `[{studio}] {title} ({people}) {year}`, `[{studio}] {title} {year}`, with a cast long enough that the first name is over 230 bytes, take template 2; with a longer cast, template 3. With only template 1, the video is refused `too-long`. A read-back refusal (N4) still does not fall through. Every built name reads back with the whole list. | P0-2, P0-3 |
| N25 | Writeback refuses a too-long name up front (fire-and-forget-writeback R2.1b): `WriteBatch` on a 231-byte `.mp4` and `.mkv` name returns the stable "too long to write to (over 230 bytes)" error and leaves no `.holodex-tmp` or `.holodex-new` beside the file; a 230-byte name still writes (integration, needs exiftool/ffmpeg). | R2.1b |
| N26 | Trim edition names fit the build chain (HOLODEX-655): `EditionTarget` keeps the new name within the limit for a file being built at `.holodex-new` and then written by `WriteMatroska` (`.holodex-new.holodex-tmp.tags.xml`); a long edition name is shortened at a rune boundary, and a stem with no room left for any edition marker is refused, not left over the limit. | video-trimming R9 |

### 39.3 Go unit: the no-overwrite primitive (`internal/rename`)

| # | Case | Proves |
|---|---|---|
| F1 | Linux: a target that exists returns the existing-target error and both files are byte-identical afterwards. Skipped off Linux. | P0-6 |
| F2 | Fallback: with the injected `renameat2` returning `EINVAL`, then `ENOSYS`, the listing check refuses an existing target compared case-folded and in NFC, and a free target is renamed. | P0-6 |
| F3 | Windows (runs on the dev box): `MoveFileEx` refuses an existing target, and a case-only rename lands with the new case. | P0-4, P0-6 |
| F4 | Case-only renames always take two steps through `hx-<video id>.holodex-rename`, on every primitive; the via name is journalled before the second step. A 250-byte old name still gets a via name under 255 bytes. An NFD name whose desired name is its NFC twin also takes two steps. | P0-4 |
| F5 | `Lstat`: a symlinked current file, a symlinked target and a symlinked via name are each refused, and nothing moves. | P0-5 |
| F6 | Root bound: a video whose folder is a symlink resolving outside `MEDIA_PATH` is refused; one resolving inside is allowed. | P0-5 |
| F7 | Fallback defers to the filesystem: with the injected `renameat2` returning `EINVAL` and a stubbed listing that misses the holder (a fold Go doesn't make, such as `ß`/`SS` on NTFS), a target that `Lstat` finds and that isn't the source is refused, and the holder is byte-identical. | P0-6 |
| F8 | Folder swap (Linux): between the root check and the rename, a test hook replaces the folder with a symlink to a directory outside `MEDIA_PATH`. The rename lands in the original folder or fails, and nothing appears outside the library. Skipped off Linux. | P0-5 |

### 39.4 Repo and integration (real SQLite, real temp library; `make test` unless marked)

| # | Case | Proves |
|---|---|---|
| R1 | Journal: a rename writes a `pending` row before the filesystem call (assert with a primitive stub that reads the table), and step 3 flips it to `done`, sets `file_path` and updates `video_file_names` in one transaction. | P0-10 |
| R2 | Step 3 writes only `file_path`: `id`, `indexed_at`, `content_fp`, `file_mtime` and every file-layer column are unchanged, so Updated doesn't move. | P0-9 |
| R3 | Step 3's `file_path IN (old, new)` accepts a row a scan has already repointed. | P0-9 |
| R4 | Crash after step 1 (file at `old_name`): boot recovery deletes the row, the requeued job runs again, and one `done` row results. | P0-9 |
| R5 | Crash after step 2 (file at `new_name`, row `pending`): recovery finishes step 3; the video is not locked. | P0-9, P0-13 |
| R6 | Crash between the two steps of a case-only rename (file at `via_name`): with the job requeued, it resumes to `new_name`; with no job, recovery moves the file back to `old_name`. | P0-9 |
| R7 | The file at none of the names, or at both `old_name` and `new_name`: recovery deletes the row and fails the job, and touches neither file. | P0-6, P0-9 |
| R8 | Recovery runs before the queue starts, beside `RecoverSwaps`. | P0-9 |
| R9 | F79 net: delete the journal row after step 2 and rescan. The fingerprint repoints the same `videos.id`, and nothing is locked when a pending row names the new or via name. | P0-9, P0-13 |
| R10 | Scan during a rename: with a `pending` row and the file at `via_name` or `new_name`, a full pass inserts nothing, holds nothing and hides nothing (`DeactivateExcept` counts it seen). | P0-9 |
| R11 | The walk never ingests `*.holodex-rename`, and the orphan sweep never removes it, beside the existing `.holodex-orig` pin. | P0-9 |
| R12 | Identity survives: curate a video (a title decision, a tag, a playlist place, a film link, provider enrichment), make its thumbnail and motion preview (montage), then rename and rescan. Same `id`; every row present; the thumbnail and montage files, keyed by id, still serve; Date added and Updated order unchanged. | P0-9, Goal 2 |
| R13 | Hand edit: rename the file outside Holodex away from the latest `done` `new_name`, rescan. `locked = 1`, `lock_source = 'auto'`. Moving it to another folder with the same name doesn't lock. A file renamed by hand to exactly its desired name, never Holodex-written, isn't locked. | P0-13 |
| R14 | Settle window: the sweep stores `desired_name`/`desired_since`, resets `desired_since` when the desired name changes, and renames only once it is older than the window. A template-list edit makes every affected name drift and none rename before the window. | P0-7, P0-12 |
| R15 | Undo: undoes the latest rename only, while the file still has that name. It writes an `undo` row with `undo_of`, restores the old name and locks with `lock_source = 'undo'`. Undo with the old name taken by a tracked or untracked file is refused with no disambiguator. Undo after a hand edit is refused. Undoing the undo restores the plan's name with a second `undo` row (39.10). | P0-14 |
| R16 | Fold: `FoldMovedVideo` re-keys `file_renames` to the older id, and the newer side's `video_file_names` replaces the older one's. `assertNothingReferences` covers both tables. | P0-9 |
| R17 | Purge cascades both tables. | P0-10 |
| R18 | Queue: a rename row never runs while the same video has a running write or re-encode; it is claimed by the tag-write lane, not the maintenance lane; it survives a restart as `pending`; Retry and Dismiss work; `job_runs` records `kind=rename`. | P0-9 |
| R19 | The worker re-runs the builder and collisions, and fails with the "name changed" reason when the desired name moved since the plan. | P0-5, P0-9 |
| R20 | Batches: a target held by a tracked video with a pending rename in the batch goes back to `pending` behind it; a two-video swap completes through a via name with no disambiguator and no overwrite. | P0-6 |
| R21 | Held original: refused at enqueue, again at the job step, and inside a write job's on-writeback step; eligible once the hold ends. | P0-8 |
| R22 | Trashed and locked videos are never renamed by any trigger. | P0-7, P0-13 |
| R23 | On writeback: a drifted, unlocked file takes its desired name inside the write job, after `WriteBatch` and before `PostWriteFunc`; the read-back re-extracts at the new path. A never-renamed file keeps its name. A refused rename leaves the write successful. (`make test-integration` for a real MKV.) | P0-7 |
| R24 | Run report: an apply and a sweep each write a System activity row with renamed, refused-by-reason and skipped-locked/held counts. An apply writes its one batch summary at once (queued; refused by reason, locked and held among them), and the batch's last job fills in renamed and failed, counting each video's latest run so a retried failure counts once. | P0-15 |
| R25 | A name already equal to the desired name records nothing. | Edge Cases |

### 39.5 API (`internal/api/rename_test.go`, new, `httptest` over the real repo)

| # | Case | Proves |
|---|---|---|
| A1 | Every rename, plan, drift, lock, undo, template and settings route refuses a visitor; a table walks the route list so a new route can't skip `requireOwner`. | P0-5, Users |
| A2 | The apply request carries only video ids; a request carrying a path, folder or name is refused or ignored, and the folder always comes from `videos.file_path`. | P0-5 |
| A3 | Templates: an invalid list is refused per row and nothing is written; a valid list is stored as one `settings` row. Mode and settle window are on the allowlist. Every route that can write the template key, including the generic settings write, refuses an invalid list. A settle window of 0 or 366 is refused by the server. | P0-1, P0-7 |
| A4 | Mode gating: Off and Plan enqueue nothing and touch no file (assert the library tree unchanged byte for byte); Manual enqueues; On writeback and Job add their triggers and keep Manual. | P0-7 |
| A5 | The plan's reasons, counts and `?reason=` filter (all, will rename, out of date, already named, no template, won't read back, clash, bad name, locked, held) are server totals over the whole library; paging doesn't change them. The out-of-date row carries each changed field's recorded and current value. | P0-12, P1-1 |
| A6 | Preview with an unsaved template list computes the plan without saving it and enqueues nothing. | P0-7 |
| A7 | Lock and unlock change only `video_file_names`; history lists names oldest to newest with their trigger. | P0-13, P1-2 |
| A8 | Nothing leaks to a visitor: on a video whose rename failed with a path-bearing error, a visitor's `GET /media/{id}`, the `/media` list and the MCP `get_video` result carry no name state, history, old or new name, or job error. The System activity row holds counts only. Assert on the payload, not on a hidden badge. | P0-5, Users |
| A9 | The apply body is bounded: an oversized body is refused before any row is enqueued. | P0-5 |

### 39.6 Frontend (`cd web && npm run test`)

| # | File | Case | Proves |
|---|---|---|---|
| W1 | `rename/TemplateList.svelte.test.ts` | ↑/↓ move a row and keep focus on the same button; withdrawn at the ends with `aria-disabled`; Alt+↑/↓ inside an input move the row; × is withdrawn on the last template while the mode isn't Off; a token chip inserts at the last-focused cursor, else into the last row. | handoff calls 10, 12, 15 |
| W2 | `rename/RenamingCard.svelte.test.ts` | Folded when saved and valid; open with a draft or an error; Save withdrawn on error; a server refusal marks each row and keeps the draft; Preview switches the plan to unsaved templates and hides Rename. Settle window refuses 0 and 366. | handoff |
| W3 | `rename/RenamePlanRow.svelte.test.ts` | A row that can't rename has no checkbox and keeps its slot; refusals have the warn border, fine states the muted one; the old name is struck; names are never truncated; `→` carries `aria-label="becomes"`; an id-settled clash is selectable and names the holder. | handoff calls 1–5 |
| W4 | `rename/RenamePlan.svelte.test.ts` | Select all counts the server total for the filter, not the page; selection survives a filter change; Rename N turns into the inline confirm with focus on Yes, Escape cancels and focus returns; job states (renaming, renamed, failed with Retry/Dismiss, stale with Refresh plan). Defaults to Out of date when its count is above 0. | handoff |
| W5 | `rename/NameLockButton.svelte.test.ts` | Labelled button glyph shows the action; icon-only toggle shows the state with `aria-pressed`; each of the three lock-reason phrasings. | handoff calls 6, 7 |
| W6 | `rename/FileNameRow.svelte.test.ts` | Every state in the handoff's table, including undo refused and History; hidden when the mode is Off; Rename absent in Plan mode. | handoff |
| W7 | Nav harness (`npm --prefix web run nav`, `backend-stress-open-9600` + `web-9600`), new scenario `file-names-filter-survives-back` | Its setup sets the mode to Plan (the fixture starts at Off, which shows no plan). Choose the Clash filter, open a video, go Back: the filter and scroll position are restored. Run with `--only`. | handoff (filter in the URL) |

### 39.7 QA checklist (`[smoke]` / `[agent]` / `[human]`)

On a **copy** of the stress fixture (`backend-stress-9300` + `web-9300`, Cinémathèque), templates
`[{studio}] {title}` then `{title} {provider-1-id}` then `{title}` unless an item says otherwise.

1. `[smoke]` With no rename settings, the File names tab shows mode Off, no plan, and the video
   page has no File name row.
2. `[agent]` **Plan.** Switch to Plan. The plan lists every video with its reason and per-template
   counts. Hash the library tree before and after: identical. No checkboxes, no Rename.
3. `[agent]` A title edited to `Ada - Redux` with template `{title} - {studio}` first shows
   **Won't read back** with both parsed values, and the video's name is unchanged after a later
   apply.
4. `[agent]` Studio set to `CON`, a title ending in a dot, and a 300-byte title each show under
   **Bad name** with their specific chip.
5. `[agent]` **Manual.** Switch to Manual, select three videos, Rename 3, confirm. Each row goes
   renaming → renamed; the files on disk carry the new names; Date added and Updated order is
   unchanged; each video page keeps its title decision, tags, playlist place, thumbnail and
   montage.
6. `[agent]` Create an untracked file holding one video's desired name. That row is **Clash**, has
   no checkbox, and the untracked file is byte-identical after an apply of all.
7. `[agent]` Two videos with the same title and studio: one is plain, the other carries
   ` {hx-<id>}` and its row names the holder. Applying the plan a second time changes nothing.
8. `[agent]` Swap two videos' titles and apply both: both are renamed plainly in one run.
9. `[agent]` Case only: change a title's case and apply. The file takes the new case.
10. `[agent]` **Crash.** Stop the backend while a batch of 50 is renaming, restart, rescan. No new
    video in Date added, none hidden, no video locked, one recorded rename per file.
11. `[agent]` **Echo.** Rescan after a rename: no filename value enters review. Edit the title
    after the rename (drift): still no filename value in review, and the row shows under **Out
    of date** naming the title change.
12. `[agent]` **Hand edit.** Rename a Holodex-named file in Explorer and rescan: the video is
    locked with "Locked when you renamed it outside Holodex on …", and no trigger renames it.
13. `[agent]` **Undo** a rename from the video page: the old name is back, the row reads "Locked
    when you undid a rename on …". Rename again, then put a file at the old name: Undo is refused
    with "Can't undo: … is taken."
14. `[agent]` Start a re-encode so a held original exists: the video shows **Held** and can't be
    renamed until Keep or Restore.
15. `[agent]` **On writeback** (after the owner's open question): write back a tag to an
    out-of-date video. The file takes its new name in the same job; a never-renamed video written
    back keeps its name.
16. `[agent]` **Job** with a 1-day window (clock moved in the test DB): a drifted name renames only
    after the window; a locked video never does. System activity shows the sweep's counts.
17. `[agent]` As a visitor on a gated backend: no File names tab, no File name row, and every
    rename route returns 401.
18. `[agent]` 375 px: filters scroll in one row, names stack old over `→ new`, the bar keeps
    Rename N without Clear. Keyboard: mode radiogroup with arrows, confirm focus and Escape.
19. `[human]` On the Windows share, rename ten videos with a cast name containing `:` and one
    with an accented title, then open the folder in Explorer and from the Linux host: every name
    opens on both.
20. `[human]` Run Plan over the production library with the chosen templates: **Won't read back**
    is under 2% (spec success metric). Over 2% means the grammar needs a quoted token.
21. `[human]` Rename one file and rescan it in the other media server (spec open question). This
    gates On writeback and Job.

### 39.8 Shipping order

Tests land with the mode they guard, so each slice is green on its own:
1. **Plan:** N1–N16, A1, A3, A5–A7, W1–W3, W5, W7; QA 1–4, 17, 20.
2. **Manual:** N17–N19, F1–F8, R1–R13, R15–R22, R24–R25, A2, A4, A8, A9, W4, W6; QA 5–14, 18, 19.
3. **On writeback:** R23 (`TestOnWriteback*` in `internal/rename`,
   `TestQueue_WritebackRenameBeforeReadBack` in `internal/writequeue`); QA 15. Built ahead of the
   owner's open question at the owner's request; QA 21 still gates Job.
4. **Job:** R14 and the sweep half of R24; QA 16.

### 39.9 Mutation checks (run once the code exists)

- Fall through to the next template on a read-back refusal → N4.
- Compare echoes with the current resolved value instead of the record → N18.
- Trim a trailing dot instead of refusing → N9.
- Count characters instead of bytes → N11.
- Compare collisions case-sensitively → N13, F2.
- Use `os.Rename` without the listing check in the fallback → F2.
- Drop the fallback's `Lstat` of the target → F7.
- Judge a reserved name on the whole stem instead of the part before the first dot → N10.
- Sanitise only the values and skip the whole-name check → N2.
- Attach the rename job's error to the visitor media payload → A8.
- Write the `done` row before the filesystem rename → R4.
- Use `RepointVideo` in step 3 (it writes `indexed_at`) → R2.
- Drop the pending-row check from `DeactivateExcept` → R10.
- Set the auto-lock without checking for a pending row → R5, R9.
- Move a rename route out of the owner group → A1.
- Disambiguate on undo → R15.

### 39.10 Standing gaps

- A real case-insensitive Linux mount (drvfs, CIFS) is exercised only by QA 9 and 19; CI runs the
  fallback through the injected `renameat2`.
- The fallback's gap, an outside process creating the exact name between the `Lstat` and the
  rename, is accepted by the architecture and not tested.
- How another media server treats a renamed file is the owner's check (QA 21), not a test.
- Spec P0-4's "never ends in a dot or a space" doesn't say whether it means the whole name or
  the stem. N9 pins the builder's reading; if the stem is meant, that is a spec edit first.
- The spec (P0-14) doesn't say whether an undo can itself be undone. The build allows it, because
  an undo is the video's latest rename, and R15 pins that. If it should be refused, that is a spec
  edit first.

### 39.11 Security review

**Design review (2026-10-31), before any code.** It added F7, F8, A8 and A9 and widened N2, N8,
N10, N19 and A3. The mechanisms are in
[security-perimeter.md](architecture/security-perimeter.md#rename-names-metadata-becomes-a-path-component-only-through-one-builder)
and [file-rename.md](architecture/file-rename.md). The rules the owner sees are in spec P0-1 and
P0-4. Accepted: the fallback's outside-process gap (39.10); the path-based Windows development
primitive; and the plan computed over the whole library on each request, which only the owner can
trigger.

**Implementation review (2026-11-01, Plan and Manual).** It found one gap, now fixed: a provider
lookup carried every provider's identity id read from the file name. Each id now goes only to its
own provider (`TestVideoHintMarkerOnlyToItsProvider`, beside N19). The On-writeback and Job slices
get their own review when they land.

## 40. Smart playlist rules — dates, a cap, playlist references, resolved fields and watch history (F89, HOLODEX-619)

[Spec](specs/smart-playlist-rules.md) · [handoff](design/smart-playlist-rules-handoff.md) ·
[resolved-value index](architecture/field-resolution.md#winning-values-are-indexed-in-resolved_values-for-queries-on-the-completeness-dirty-set) ·
[watch history](architecture/watch-history.md) ·
[perimeter, SEC-1 to SEC-11](architecture/security-perimeter.md#smart-playlist-rules-references-watch-history-and-resolved-fields-stay-inside-the-query-perimeter).
This extends §23 (F75) and §38 (F87). Five new things reach the stored query: relative dates, a
cap stored beside it, `playlist:` references that expand into other definitions, conditions over
the resolver's winning values, and the owner's plays. Two of them add a cache that can go stale
(`resolved_values`, the `video_watch` summary), and one adds a graph that can loop or fan out.

The invariant behind every test below, carried from §23: **what a smart playlist holds is one set,
the same through the grid, a run, a reference and a count, and no reader sees more through it than
through `/media`.**

### 40.1 Risks, ranked by how quietly they would fail

1. **A stale resolved value answers a query.** A write path changes a resolver input, no trigger
   marks the video dirty, and `director:` keeps matching the old winner. Nothing errors (P0-6).
2. **A public playlist launders owner-only data** through a reference: a public playlist reaches a
   private one or an owner-only condition at depth 2 or more, or a visibility flip skips the
   transitive check (SEC-2, SEC-3, SEC-11).
3. **A visitor learns that a private playlist exists** because its reference answers differently
   from an unknown id: a different code, message, offset or status (SEC-1).
4. **Existing smart playlists change membership** after the upgrade: a cap column defaulting to
   something other than none, or a field name now parsed as a resolved field when it used to be a
   built-in (RD7).
5. **The watch summary drifts from the play rows**, so `watched:` and `plays:` disagree with the
   history (watch-history.md).
6. **Reference expansion runs unbounded**: a loop closed by two separate edits, or a fan-out past
   16 playlists or 256 conditions that reaches SQL (SEC-5, SEC-6).
7. **A relative date is frozen at save**, so "last 30 days" stops rolling (P0-1).
8. **A play counts that shouldn't**, or a visitor's playback writes one (P0-7, SEC-9).

### 40.2 Fixtures

Synthesized in each test over the existing seeded-SQLite helpers. Nothing is committed beyond
Go test data.

- **Clock.** The query compiler takes `now` from an injected clock, never `time.Now()` inside the
  compiler. Every relative-date case sets it.
- **Resolver fixture.** Four videos with a `director` and `actors` field in the test mapping:
  V1's director only from file tags; V2's only from `provider-1`; V3 with both, and the owner's
  decision choosing the file's value; V4 with neither. `title`, `studio` and Tags round it out.
  The test mapping marks one field hidden from visitors.
- **Playlist graph.** Helpers build a chain of *n* smart playlists (`A → B → … `), a star of *n*
  references, and a two-edit loop (A saved referencing B, then B edited to reference A).
- **Watch history.** A helper records plays at given times and sets or clears the manual mark,
  through the same repo calls the handlers use.

### 40.3 Go unit, `internal/query` (`make test`)

`internal/query/query_test.go` for the grammar. Expansion lives in the api layer, so Q6 to Q9 run
through its routes over real SQLite, in `internal/api/smart_playlist_refs_test.go` and
`smart_playlist_rules_test.go`.

| # | Case | Proves |
|---|---|---|
| Q1 | Date grammar: `added:<30d`, `<2w`, `<6mo`, `<1y`, `>30d`, `>2026-01-01`, `<=2025-12-31`, `2026-01..2026-06`, `released:2026` each parse and print canonically; the relative form prints as written, never as a resolved date. | P0-1, RD1 (risk 7) |
| Q2 | `added:<30m` is an error at the `m` offset whose suggestions are `30mo` and `30d`; `duration:<30m` still means minutes. | P0-1 |
| Q3 | Date compile with the fake clock: `added:<30d` at now *T* and at *T*+31d produce different bounds; a year-month range covers 1 January to 30 June inclusive; `<1mo` on 31 March lands on the last day of February (pinned, see 40.10). | P0-1 (risk 7) |
| Q4 | Field names: a name in the test mapping parses as a resolved field (`director:`); every built-in in spec *Concepts* (`tag`, `person`, `studio`, …, `played`) keeps its built-in meaning even when the mapping also has a field of that name; an unmapped name is F87's unknown-field error. `_`-prefixed keys and a name not on the registry's queryable allowlist are unknown fields, and the compiler takes the field key only from the allowlist lookup (recording builder: no request text in SQL). | P0-6, RD7, SEC-8 (risk 4) |
| Q5 | `OwnerOnly` gains `watched`, `plays`, `played`, a sort over plays, and a field hidden from visitors, each alone, under `NOT` and inside an OR group. `released:` is owner-only exactly when the release-date field is hidden. | P0-6, P0-8, SEC-4, SEC-8 |
| Q6 | Expansion with a stub playlist store: a chain 4 deep expands; 5 deep is refused naming the depth cap; a star of 16 distinct playlists expands, 17 is refused; 256 expanded conditions pass and 257 are refused. Each refusal names its limit, and a read past one returns no videos. The F87 per-string caps still apply to each stored string. | P0-3, SEC-5 (risk 6) |
| Q7 | Loops: A → A, A → B → A and A → B → C → A are each refused with the cycle named in order; the visited set catches a cycle the stub store returns only on the second read (the two-edit case) as stale `loop`, with no recursion past depth 4. | P0-3, SEC-6 (risk 6) |
| Q8 | `OwnerOnly` is transitive: a query referencing a private playlist, or a public playlist whose own expansion holds `matched:` or `watched:` at depth 1, 2, 3 and 4, is owner-only; the same tree with every reference public and clean is not. | SEC-2 (risk 2) |
| Q9 | A reference to a smart playlist that has the Random sort and a cap is refused with that reason; Random without a cap, or a cap without Random, expands. | P0-3 |

### 40.4 Repo and integration (`make test`, real SQLite)

| # | File | Case | Proves |
|---|---|---|---|
| R1 | `internal/api/resolver_inputs_internal_test.go` | **Every resolver input has a trigger, with no list to remember.** Each table is renamed in turn, and a drain that then fails, in its error or its log, shows it reads that table. Any such table must carry a `cd_*` trigger, or be one of the drain's outputs or a named non-input. For `videos`, each field of a video is varied in turn through the resolver: only `Title` may change the result, and `cd_videos_au` must watch it. A new input without a trigger fails here, not in production. | P0-6 (risk 1) |
| R2 | `resolved_values_test.go` | **Stale read after each write path.** Table-driven, one row per write path: add or remove a Tag, set curation, set or clear a source decision, upsert and delete an enrichment row, add an alias, a rescan that changes file metadata, link a person, link a studio, link a film. Each row writes, then immediately runs `ListVideoIDs` with a `director:` / `title:` / `actors:` condition and expects the new result with no explicit drain call. | P0-6 (risk 1) |
| R3 | `resolved_values_test.go` | **Mark-all events.** Mapping reload, promotion, claim, hint, trust-order change and a moved boot fingerprint each leave every video dirty, and the next resolved query reflects the change (for the mapping: a field whose source changed in the YAML). | P0-6 (risk 1) |
| R4 | `resolved_values_test.go` | **The index equals the resolver.** After a drain, for every fixture video and queryable field, the `resolved_values` rows equal the live resolver's winning values (multi-value fields one row each); V3 has no row for `provider-1`'s losing director; no row has a `_`-prefixed key. | P0-6, SEC-8 |
| R5 | `resolved_values_test.go` | **The visitor-drain exception.** A visitor query holding a resolved condition drains the dirty set first; a visitor query without one leaves the dirty set exactly as it was (row count compared). While the boot background drain flag is up, a resolved query returns at once and reads the index as is. | field-resolution.md "Drain" |
| R6 | `resolved_values_test.go` | Resolved conditions compose: `director:X -tag:noir`, `(director:X OR studio:Y)`, `-director:X` return the expected ids; count, sort and offset paging over a resolved condition agree with the id list. | P0-6 |
| R7 | `internal/repo/watch_test.go` (new) | **The summary rebuilds from the rows.** A seeded random sequence of plays and manual marks over several videos; after each step, the `video_watch` summary recomputed from `video_plays` (`play_count`, `last_played_at`) equals the recorded summary. A mark never changes the row count. | watch-history.md (risk 5) |
| R8 | `watch_test.go` | Recording a play inserts the row and upserts the summary in one transaction: a forced error after the insert leaves neither. | watch-history.md (risk 5) |
| R9 | `watch_test.go` | Mark precedence: no plays + no mark → unwatched; a mark of watched → watched with `plays:0`; a mark of unwatched over 2 plays → unwatched; a counted play after either mark clears it. `watched:no` follows P0-9's rule, not the play count alone. | P0-8, P0-9 |
| R10 | `watch_test.go` | Purging a video removes its plays and summary (cascade), and nothing else does: no repo function deletes from `video_plays` except through the purge. `PRAGMA table_info` on `video_plays` has exactly `id, video_id, played_at, progress`. | P0-7, SEC-10 |
| R11 | `internal/repo/smart_playlists_test.go` | Cap: 31 matches with cap 25 return 25 and a match count of 31; Freeze stores exactly those 25 in order; with the Random sort, two run seeds draw different 25s from all 31; a reference to a capped playlist sees 25. | P0-2 |
| R12 | `smart_playlists_test.go` | References: `tag:noir -playlist:B` returns noir minus B's current results; deleting B makes A read stale `missing`; renaming B changes nothing A returns; a loop closed by a second edit reads stale `loop`. | P0-3 (risk 6) |
| R13 | `smart_playlists_test.go` | **Existing playlists unchanged.** Extends §38's A9 golden test: every stored `query` form from F75 and F87 fixtures (one per key family, plus `expr` with OR and NOT) evaluates to the identical id list, in the identical order, before and after the migration; the new cap column is none for every existing row; `query_version` is unchanged. Includes a stored `expr` whose bare word or condition name matches a newly mapped field name. | spec Success Metrics (risk 4) |

### 40.5 API (`internal/api`, `httptest` over the real repo)

`internal/api/smart_playlists_test.go` and `playlists_test.go` for playlists,
`internal/api/query_test.go` for parse and `/media`, `internal/api/watch_test.go` (new) for plays
and the mark, `internal/mcp/mcp_test.go` for `search_videos`.

| # | Case | Proves |
|---|---|---|
| A1 | **SEC-1, byte for byte.** As a visitor, `playlist:<private id>` and `playlist:<id that never existed>` give identical status, error code, message and offset at all four entry points: `GET /media?expr=`, `GET /query/parse`, a public smart playlist read, and MCP `search_videos`. Neither is ever a `401` or `403`. The same reference as the owner resolves. | P0-5, SEC-1 (risk 3) |
| A2 | **Visibility flips.** `PATCH` visibility to public is refused when the playlist reaches a private playlist or an owner-only condition at depth 1 to 4, with the direct reference named (handoff "Visibility refusal"); refused with the same copy when the cause is its own condition. Making a referenced playlist private always returns 2xx, after which its public referrer reads stale `owner_only` and returns no results to a visitor, and the visitor's notice body names no private playlist. | P0-5, SEC-2, SEC-3, SEC-11 (risk 2) |
| A3 | **Every write re-checks the whole definition.** Create, `PATCH` of query, `PATCH` of sort, `PATCH` of cap, visibility to public and Freeze each run canonicalisation, `CheckOwner`, the transitive public test, the caps and the cycle walk: one case per write × one failing rule. A `PATCH` that sends only `cap` on a public playlist whose reference went private since is refused. | SEC-11 (risk 2) |
| A4 | **Cap bounds.** `cap` of `0`, `-1`, `10001`, `1.5`, `"25"` and a 20-digit number are `400`; `null`, `1` and `10000` save. A cap on a snapshot playlist is `400`. A visitor's `PATCH` with a cap is the owner gate's `401`. | P0-2, SEC-7 |
| A5 | Cap after visibility: a public capped playlist read by a visitor counts and returns only videos the visitor could browse, then caps; its count equals the same query's `/media` total for that visitor. | P0-2, SEC-7 |
| A6 | Visitor queries with `watched:`, `plays:`, `played:`, a play-count sort or a hidden field are refused as owner-only before any SQL, at all four entry points; suggestions after `di` never offer a hidden field to a visitor. | P0-6, P0-8, SEC-4, SEC-8 |
| A7 | Plays and the mark: the play route and the mark route are in the `requireOwner` group (route-table assertion, like §39's A1), and a visitor `POST` to either is `401` with no row written. A visitor's media and playlist responses, and MCP results, carry no watched fact, count or date; the owner's do. | P0-7, P0-9, SEC-9, SEC-10 |
| A8 | Refusal bodies carry the limit the server applied (4, 16, 256), the loop path and the offending condition, so the handoff copy never hard-codes them. | P0-3, P0-4 |
| A9 | Deleting a referenced playlist: the delete-confirmation read lists its referrers; after the delete each referrer is stale `missing`. | P0-3 |
| A10 | A field removed from the mapping (reload with the test YAML edited) makes a playlist using it stale, naming the field. | P0-6 |
| A11 | A visitor reading a public smart playlist gets no `query`, chips or condition names in the response; the owner gets the definition. | P0-5, RD10 |

### 40.6 Frontend (`cd web && npm run test`)

| # | File | Case | Proves |
|---|---|---|---|
| W1 | `web/src/lib/components/sort/queryChips.test.ts` | Chip labels from the handoff table: `added: last 30 days`, `not in: ‹name›`, `released: 2026`, `plays: 3 or more`, pluralisation (`last 1 day`, `last 2 weeks`), a deleted reference as `in: #{id}` marked `problem`. | P0-1, P0-3 |
| W2 | `queryChips.test.ts` | The key glyph comes from the field's visibility in the response: a hidden field gets it, the same field made visible loses it, with no hard-coded list. Read-only mode renders no × and no tab stop. | P0-5, P0-6 |
| W3 | `web/src/lib/playCount.test.ts` (new, pure module) | **What counts as a play** (owner's choice, 2026-11-02: watched time, not position). Watching the first minutes: no post. Seeking to the end: no post. Playing through, then seeking within the last 10%: one post. Playing twice: two posts. Exactly one post per counted play, never a heartbeat. With no owner session the module posts nothing. | P0-7, SEC-9 (risk 8) |
| W4 | `web/src/lib/playlistDefinition.test.ts` (the editor's pure rules; the flows below that need the component are `[agent]` QA until a component test covers them) | Seeds from the stored query, sort and cap; Save is withheld while the text is invalid or a visibility problem holds; Cancel and navigation ask only when the draft differs; Play all reads the saved definition; `#edit` opens the mode; an old `#edit_playlist=` link lands on the playlist with the mode open. | P0-4 |
| W5 | `web/src/lib/components/video/VideoCard.svelte.test.ts` (new) | The watched bar renders only when the API sends the watched fact and Owner view is on; the accessible name gains `, watched`. | P0-9 |

### 40.7 Nav harness

One scenario, `--only playlist-edit-back`, under `backend-stress-open-9600` + `web-9600`: open a
smart playlist, open Edit definition, open a preview tile, press Back: the mode comes back. With a
changed draft, opening the tile asks first (P0-4), and Keep editing keeps the draft; nothing is saved. Take a baseline on `main` first
(the scenario can't run on `main`, which has no editor, so its baseline is a mutation check instead:
see 40.10).

### 40.8 QA checklist (`[smoke]` / `[agent]` / `[human]`)

On a **copy** of the stress fixture (`backend-stress-9300` + `web-9300`, Cinémathèque), signed in
as the owner unless an item says visitor. Run the handoff's
[Cinémathèque QA checklist](design/smart-playlist-rules-handoff.md#cinémathèque-qa-checklist) as
well; it isn't restated here.

1. `[smoke]` **Before and after.** Before switching to this branch's backend, record every smart
   playlist's id list (`GET /playlists/{id}` ids, in order). After the upgrade, every list is
   identical and no playlist shows a cap.
2. `[smoke]` Build the spec's four playlists on the playlist page: `added:<30d` (Newest first),
   `tag:noir` with cap 25, `tag:noir -playlist:"‹one of them›"`, `watched:no director:"‹a director›"`.
   Each saves and shows the expected videos.
3. `[agent]` **Cap.** A playlist matching more than 25 with cap 25 reads `{M} match, showing 25`;
   Freeze keeps exactly those; with Random, two Play all passes differ.
4. `[agent]` **Loop and caps.** Reference A from B, then try to reference B from A: refused,
   naming `A → B → A`. Build a 5-deep chain: the fifth save is refused naming the limit 4.
5. `[agent]` **Resolved field.** On a video whose director came only from `provider-1`,
   `director:` matches it. On a video whose title came from `provider-1`, switch that field's source
   decision to the file's value and reload the playlist: membership follows the decision. (Director
   is a merged list, so it takes no decision.)
6. `[agent]` **Visibility.** Make a playlist using `watched:` public: refused with the owner-only
   copy. Make a public playlist reference a private one: refused naming the private one. Make a
   referenced public playlist private: it succeeds, and its public referrer shows the
   "includes a private playlist" notice with Make private.
7. `[agent]` **Visitor.** Sign out. The public referrer from item 6 shows `This playlist can't be
   shown right now.` and names nothing. A public smart playlist shows name, count, sort and
   `updates automatically`, and no chips. Paste a browse URL with `playlist:<private id>`: the
   same message as an unknown id. A URL with `watched:no` is refused as owner-only. No card has a
   watched bar; the media page has no toggle.
8. `[agent]` **Editor.** Edit definition opens on the page with the field focused; chips, Sort,
   Cap and the live count follow edits; Cancel with changes asks `Discard changes to ‹name›?`;
   Escape twice in the field keeps the draft; a stale notice's Edit definition opens with the chip
   at fault marked.
9. `[agent]` The 375px layout matches the handoff's panel 3, with no sideways page scroll.
10. `[human]` **Plays.** Through `web-9300` only (the dev server's silence, never a backend port):
    sample the first minutes of a video, then skip to the end. It stays unwatched. Watch one
    through, seeking within the last 10%: the media page reads `Watched` on reload and the card has
    the bar. `played:<7d` includes it.
11. `[human]` **Mark.** Mark an unplayed video watched: a `watched:no` playlist drops it on its next
    read. Mark it unwatched: it returns. Neither changes `plays:`.
12. `[human]` **Rolling date.** Leave `added:<30d` saved and check it again on a later day (or
    after adding a video): the set has moved with the date, with no edit.

### 40.9 Requirement and rule map

| Item | Tests |
|---|---|
| P0-1 Dates | Q1–Q3, R6 (compose), W1, QA 2, 12 |
| P0-2 Cap | R11, A4, A5, QA 3 |
| P0-3 Playlist references | Q6, Q7, Q9, R12, A8, A9, W1, QA 4 |
| P0-4 On-page editor | A3, A8, W4, nav `playlist-edit-back`, QA 8, 9 |
| P0-5 Visitors and public playlists | Q8, A1, A2, A11, W2, QA 6, 7 |
| P0-6 Resolved fields | Q4, Q5, R1–R6, A6, A10, W2, QA 5 |
| P0-7 Record plays | R8, R10, A7, W3, QA 10 |
| P0-8 Watch conditions | Q5, R9, A6, QA 2, 7 |
| P0-9 Watched mark | R9, A7, W5, QA 10, 11 |
| SEC-1 Private reads as unknown | A1, QA 7 |
| SEC-2 Owner-only is transitive | Q8, A2, A3 |
| SEC-3 Going private never fails | A2, QA 6 |
| SEC-4 Watch conditions owner-only | Q5, A6 |
| SEC-5 Expansion caps | Q6, A8, QA 4 |
| SEC-6 Cycles | Q7, R12, QA 4 |
| SEC-7 Cap bounds | A4, A5 |
| SEC-8 Winning values only | Q4, Q5, R4, A6 |
| SEC-9 Plays owner-only | A7, W3 |
| SEC-10 Minimal, cascading record | R10, A7 |
| SEC-11 Every write re-checks | A2, A3 |
| Success metric: existing playlists unchanged | R13, QA 1 |

### 40.10 Mutation checks (run once the code exists)

- Drop one `cd_*` trigger, or remove a column from `cd_videos_au` that the resolver reads → R1
  and R2 fail.
- Skip the drain on a visitor query with a resolved condition → R5 fails.
- Make the public test non-transitive (own conditions only) → Q8, A2 fail.
- Return `403` for a visitor's private reference → A1 fails.
- Remove the visited set from expansion → Q7 fails (bounded by the depth cap, never a hang).
- Upsert the summary outside the play-row transaction → R8 fails.
- Evaluate `added:<30d` at save → Q3 fails.
- Raise any of the three reference limits by one → its Q6 case fails.
- Expand references unrestricted, or don't mark an owner-only condition stale → Q8 fails.
- Read a new `videos` field in the resolver, or drop a resolver input's triggers → R1 fails.
- Skip the mark-all on a mapping reload → R3 fails.
- Remove the editor's leave guard → W4 and `playlist-edit-back` fail. Ignore `#edit` → the scenario
  fails.

### 40.11 Standing gaps

- **R1 sees only what fails loudly.** A loader that swallows a read error without logging it would
  look like it doesn't read that table. The fixture also has to reach each query, so it holds one
  row of every kind a loader walks.
- **Trust order (R3)** has no event of its own: precedence comes from the mapping, so the reload case
  stands in for it. A moved boot fingerprint is `cmd/holodex`'s `completeness_boot_test`.
- **Real playback** isn't driven by an agent. The stress fixture's files don't decode, so W3 pins
  the counting rule, the page's wiring was checked with synthetic `timeupdate` and `seeking` events,
  and an element really playing is QA 10's, a `[human]` item.
- **`/query/values`** doesn't drain, so a brand-new value is offered from the next read that does.
- **`search_videos` (MCP)** has no drain, so it refuses mapped fields, `updated:` and `released:`.
- **Performance.** No case times a 16-playlist, 256-condition expansion on the `-big` fixture, or
  `GET /playlists` re-counting every smart playlist (SEC-5's accepted cost). Add one if either is
  reported slow.

## 41. Video trimming (F88, HOLODEX-613)

[Spec](specs/video-trimming.md) · [architecture](architecture/file-maintenance.md) ·
[handoff](design/video-trimming-handoff.md). A trim is the second F77 Maintenance operation, so §25's
swap, hold, restore, lane and exposure tests still apply and aren't repeated here. This section covers
what a trim adds: cuts must land on exact frames, the gate gets looser in three places, and a save as
edition creates a new file and a new library item.

### 41.1 Risks, ranked

1. **A trim lands on the wrong frame and says it checked.** The output starts or ends one frame off
   and the gate passes it. The owner walks away trusting it (spec R6), so nothing else catches this.
2. **The relaxed gate lets real damage through.** Duration, chapters and copied-stream extent are
   exactly the rules a trim loosens, so a dropped stream tail or a mis-shifted chapter could now pass.
3. **The edition silently misses state.** A table holding per-video state isn't cloned, including one
   added later. F86 added two such tables after the clone was designed.
4. **A half-finished edition.** A crash between the file landing and the clone leaves a file with a
   bare item, or a clone with no file. A scanner that sees the file first creates a duplicate row.
5. **Audio out of sync.** Video is cut on a frame and audio on a packet, so an error of more than half
   a packet per end is a defect.
6. **The name is an input to a path.** The edition name reaches the filesystem. A bad name could
   escape the folder or overwrite another file.
7. **The cut margin on variable-frame-rate files.** A margin of half the nominal frame interval reaches
   past frames that sit closer together than that. Tried on 2026-11-06, it landed 2 frames early on a
   clip with 10 ms gaps, which is why the cut uses the midpoint with the real neighbouring frame. T4
   keeps that from regressing.
8. **Sound.** The picker is a second place that opens a video element in the dialog (F84 risk 2).

### 41.2 Fixtures (synthesized in-test; nothing committed)

**The oracle is a frame barcode, not the verifier.** Each picture source carries ten vertical bars
drawn with `geq`, lit by the bits of the frame number `N`. The bars survive a re-encode, so the test
decodes an output frame, thresholds the bars and reads which source frame it is. This shares no code
with the cut check. All fixtures are 320×240 and about 6 s, so the matrix fits §25's image budget.

**Frame accuracy:**

| ID | Container | Video | Why it exists |
|---|---|---|---|
| T1 | MP4 | H.264, 25 fps, B-frames, 1 s keyframe gap | The baseline. Also carries AAC, `mov_text`, 3 chapters, cover art, XMP `Edition`, iTunes title (M1's shape) |
| T2 | MP4 | H.264, 24000/1001 fps | The spike's failure: a cut at the frame's own time landed a frame late on 4 of 8 points |
| T3 | MP4 with an **edit list** and a non-zero start | H.264 with B-frames, cut with `-c copy` so the list is written | Spec success measure. Presented time differs from stored time |
| T4 | MP4 and MKV, **variable frame rate** | H.264, `settb=1/1000` then `setpts` mixing 40 ms and 10 ms gaps, `-fps_mode passthrough -enc_time_base 1:1000`. Without the time base the gaps round to nothing, so the test first asserts the 10 ms gaps exist. Remuxing to MP4 can change the reported `r_frame_rate`, so each container is built and checked | Spec success measure, and risk 7 |
| T5 | MP4 | H.264, one keyframe only in the file | A cut far from any keyframe, and a video track that isn't the first stream |
| K5 | MKV | H.264, 24000/1001 fps | Matroska's millisecond timestamps (the browser reports 1.502 for 1.5015) |
| K6 | MKV | HEVC yuv420p10le, BT.2020/PQ, HDR10 mastering and MaxCLL | K1's shape: two audio tracks, SRT, font attachment, 3 chapters, tags at levels 50/70/30. The spike's HDR case |
| K7 | MKV | H.264 | AC3 and AAC audio |
| K8 | MKV | H.264, video only | The cut pass is skipped, and tags still carry |
| K9 | MKV | H.264 | 24-bit FLAC (HOLODEX-624), named and with a language, through mkvmerge. Two shapes: beside an AC3 track and a subtitle, and with no other track, so nothing is left to cut. The FLAC is pink noise, never periodic, so its samples can be found in the original by content |
| K10 | MKV, written by ffmpeg (never mkvmerge) | H.264 | HOLODEX-641: the cover as an ordinary one-frame mjpeg **still track** tagged `FILENAME`/`MIMETYPE`, between AAC and a subtitle, plus the same picture as a real attachment, the shape found in the library. `TestTrim_RealFiles_StillTrack` asserts preflight passes and the still track's stream hash and the attachment list are unchanged for a cut at both ends and at each end alone. Mutation: with `stillTracks` returning nothing, all three cuts fail |

**Frame content**, one short clip per case with no barcode, because a barcode would make the frames
distinct:

| ID | Content | Expected |
|---|---|---|
| C1 | One still image | The screen check skips. The cut check ties and passes. Status names a still image |
| C2 | Black | Same, naming a black frame |
| C3 | A slow fade, about 0.2 grey levels per frame | Same, naming a slow fade |
| C4 | `testsrc2` motion | The screen check runs |

**Captures** stand in for the browser, since CI has no decoder that matches it. Each is a JPEG from
ffmpeg of a chosen frame, with `eq` shifting brightness by about 20 grey levels to imitate HDR tone
mapping. The real browser is covered by QA items 2 and 9.

**Edition state:** `seedFullVideo` fills every table in the §41.5 list for a source video, including
a part number, a `manual` edition decision and a filename carrying an edition marker.

### 41.3 Go unit

| # | Case | Guards risk |
|---|---|---|
| U1 | Cut times are the midpoints with the real neighbouring frames, given uneven frame times. A cut at the file's first or last frame gives no seek or no stop on that side | 1, 7 |
| U2 | Chapters table: wholly inside (shifted), wholly outside (dropped), straddling the start, straddling the end, ending exactly on the cut, spanning the whole range, all dropped (no chapters block) | 2 |
| U3 | NCC ignores brightness: a frame and the same frame shifted 25 grey levels score about 1. MAD picks n among n−2…n+2 | 1 |
| U4 | Distinct test around the 0.02 threshold: 0.019 skips, 0.021 runs, and the reason is recorded per end | 1 |
| U5 | `checkedCut`: one correction across both checks. A cut off once re-encodes, off twice fails naming the end and offset, a screen disagreement twice costs no encode, and there is never a third run | 1 |
| U6 | Edition target name: replaces an existing marker and never doubles it, sanitises separators, braces, control characters and a leading dot, caps length with a multi-byte name, and a name that sanitises to nothing is refused | 6 |
| U7 | Preflight: empty name, name equal to the original's edition, existing target, a symlink at the target (`Lstat`), free space of `1.5 × size × kept fraction` for an edition and F77's rule for a replace | 6 |
| U8 | Gate, one failing candidate per rule, all expected to be refused: one frame too long; one frame short; a chapter not shifted; a dropped audio tail; an audio packet changed inside the range; a stale `_STATISTICS` on a copied track; a second tag differing on an edition; an unchanged edition tag on an edition | 2 |
| U9 | Gate, must pass: the boundary packet at each end differs, and a neighbour tying n on identical frames | 2 |
| U10 | Recovery at boot, `stage='landed'`: target present with no clone runs the clone once; target present with a clone changes nothing; target absent restarts from the original | 4 |
| U11 | Captures go when a job succeeds or a failed one is dismissed, stay for Retry after a failure, and a boot sweep removes any folder no queue row names | 6 |
| U12 | A capture resembling no reference (another scene) fails the screen check instead of matching the least-bad neighbour | 1 |
| U13 | Still tracks (HOLODEX-641): `isCoverArt` takes `attached_pic` and an mjpeg/png/bmp/webp track with an image MIME tag, and refuses Motion-JPEG footage with no tag and an H.264 track with one; a still track before the film is never `MainVideo`. The Matroska cut leaves still tracks out (`-d !0,2,4`), the rebuild takes them whole from the original as a third input in their own place, an image attachment shifts no track id, and a file with no still track reads the original no third time. The gate copies a still track whole: a changed or dropped one fails | — |

### 41.4 Per-container file proof (`-tags integration`, `make test-image`)

`internal/maintenance/trim_integration_test.go`, `TestTrim_RealFiles`, runs through the real worker
inside the built image. For each of T1–T5 and K5–K7, at both ends together and each end alone:

1. **Barcode oracle.** The output's first and last frames read as exactly the chosen numbers, and the
   decoded frame count is `out − in + 1`.
2. **Metadata oracle, independent of `Verify`.** As §25.5 step 4, with the documented exceptions only:
   duration, statistics and, on an edition, the edition tag.
3. **Chapters oracle.** `ffprobe` chapters equal a list the test computes by hand for that fixture.
4. **Stream oracle.** Audio and subtitle packet hashes inside the range equal the original's. Track
   order and flags match. The font attachment and cover art are byte-identical. FLAC in MKV is
   re-encoded, so its oracle is the decoded samples instead (`TestTrim_RealFiles_FLAC`): the output's
   samples are a run of the original's bit for bit, starting within 1 ms of the first kept frame's
   original time, lasting as long as the kept video within a frame, at the source's 24 or 32 bits (a
   32-bit case runs video and FLAC only), with the track's name,
   language and position kept. The gate makes the same sample comparison, and a range shifted one
   frame fails it.
5. **Sync oracle.** A click at a known time, found with `silencedetect`, sits at its new time relative
   to the first video frame, within 50 ms, on AAC in MP4, and AC3 and FLAC in MKV.
6. **HDR (K6).** Mastering display and MaxCLL are present on the output, and a capture shifted 20 grey
   levels still passes the screen check.
7. **Timing.** Every output frame's time strictly follows the last. Neither the barcode nor the cut
   check can see frames rounded onto one timestamp: the pictures are right and playback judders.
8. **Save modes.** A replace holds the original and Restore returns its exact bytes. An edition leaves
   the original's hash and row unchanged, and a from-scratch rescan reads the edition from the name.

Then the **real correction path**:
- A capture of frame n+1 sent with the time of frame n. The screen check measures +1, run two starts
  on n+1, and the barcode confirms it.
- A capture of an unrelated scene: the job fails, the original's hash is unchanged and no edition
  exists.

Then **C1–C4**: the status records the expected skip or run for each.

### 41.5 Repo and API integration (real repo, `httptest`)

**The clone (`internal/repo/video_clone_test.go`):**

| # | Case | Guards risk |
|---|---|---|
| R1 | **Every table is classified.** The test lists each table with a `video_id` or `entity_id` column from `sqlite_master` (enrichment, curation and decisions key on `entity_id`) and requires each to appear in one of four lists: copied, not copied, derived, never holds videos. A new table fails until someone decides. This is the guard for risk 3 | 3 |
| R2 | After a clone, each copied table's rows equal the source's apart from the id: `video_people`, `video_tags`, `video_studios`, `film_videos`, `playlist_videos`, `metadata_curation`, `field_source_decisions`, `entity_enrichment`, `facet_not_applicable`, `enrichment_dismissals`, `video_poster_sources` | 3 |
| R3 | Poster slot files for `frame` and `upload` are real copies under the new id. Deleting the edition leaves the source's files | 3 |
| R4 | `part` is copied. `edition` is a `manual` decision with the new name, and it beats a source decision and a stale filename read | 3 |
| R5 | Nothing else differs: the resolved metadata of source and edition are compared field by field | 3 |
| R6 | Not copied: `file_writebacks`, snapshots, `writeback_queue`, `held_originals`, extraction reviews, other `job_runs`, and **`file_renames` and `video_file_names`**, so an edition starts with no rename history and no lock (proposed; the owner can overrule at build) | 3 |
| R7 | One `job_runs` row with op `trim-edition`, attributed to the new video and carrying the source id | 3 |
| R8 | An `entity_keep_separate` row exists in `lo, hi` order, and the pair never enters the duplicates queue | 3 |
| R9 | Independence: an edit, tag or decision on either side leaves the other unchanged, both ways | 3 |
| R10 | A scanner row already at the target is filled in with no second row. Running the clone twice gives the same result | 4 |

**The routes:**

| # | Case | Guards risk |
|---|---|---|
| A1 | Visitor, and owner with Admin mode off: preflight, enqueue and capture upload all refuse, and a job's status is redacted (F77's rule) | 6 |
| A2 | Enqueue refuses in at or after out, a range keeping the whole file, times beyond the duration, an edition with no name, and a missing capture | 1, 6 |
| A3 | The enqueue refuses a non-JPEG and an oversize capture, by content. The stored folder's name is generated by the server, never read from the request | 6 |
| A4 | A second maintenance job on the same video refuses, and a stale dialog is refused at enqueue | — |
| A5 | **With F86.** A rename is refused while a trimmed replace holds the original. A rename that takes the edition's target after preflight makes the landing fail cleanly, with no overwrite. A trim queued behind a rename uses the file's current path when it runs | 4, 6 |
| A6 | Poster kept after a replace: an uploaded poster whose frame was cut stays. A generated thumbnail and the moving thumbnails are regenerated, and duration and size refresh with no rescan | — |

### 41.6 Frontend

**Unit (`video/trimPicker.test.ts`):** the handles' limits (never crossing, one frame apart, both ends
of a very short file); the summary's three forms; the filename preview (replaces a marker, drops
refused characters, matches a shared table of names with U6's Go case).

**Component (`TrimPicker.svelte.test.ts`):**

| # | Case | Guards risk |
|---|---|---|
| P1 | The `<video>` is `muted`, has `volume = 0`, no `controls` and no `autoplay`, and `play` is never called through a drag, keys, the wheel, Back and a save | 8 |
| P2 | Opens on the first and last frames with the first active. ← and → move only the active handle, and do nothing while a button has focus | 1 |
| P3 | Nothing to cut, loading and can't decode each withdraw Review trim… | — |
| P4 | Review arrives with Replace original chosen, and ‹ Back keeps both handles | — |
| P5 | Save as edition reveals the name prefilled "Trimmed" and selected. The primary is withdrawn while checking, refused or with a refused name, and never shown and then pulled away | — |
| P6 | `onconfirm` receives both media times and both captures from the frames at rest. A rejected `onconfirm` keeps the dialog open with the message | 1 |
| P7 | Escape and the backdrop close from either step except while queuing | — |

**`web/src/lib/maintenance.test.ts`:** state selection and copy for trimming, the skipped lines, edition
saved and each failure, one case per row of the handoff's copy table, and an earlier flip's name kept
in the held notice.

### 41.7 Live QA (Cinémathèque; numbered and tagged)

Run through a `web*` dev server only, so nothing can make a sound.

1. `[smoke]` Owner with Admin mode on sees **File** with Flip horizontally… and Trim…. A visitor and
   Admin mode off see neither.
2. `[agent]` On the 84-minute MP4: drag both handles, step with ← → and the wheel, and read `paused`,
   `muted` and `volume` after each step. The frame number moves by exactly one per step.
3. `[agent]` Click each still to change the active end. The 2px border and the slider's focus follow.
4. `[agent]` Geometry at 360, 768 and 1280 px: the rail stacks below `lg`, the review stills stack
   below `sm`, there's no sideways scroll and the footer stays inside the dialog.
5. `[agent]` Keyboard only: Tab between handles, Home and End to the limits, and focus lands on the
   "Review trim" heading. The summary is announced once a handle comes to rest.
6. `[agent]` Name refusals on a stress video: empty, the original's edition, and a file that already
   exists. Each shows its copy and withdraws Save edition.
7. `[agent]` Replace on a test copy. The pill reads queued, then trimming. The notice appears with its
   date, and the player and thumbnail reload with no hard refresh. Restore brings back the full length.
8. `[agent]` Save as edition on a test copy. The title, actors, director, studio and Tags match on the
   new item. Its history starts "Trimmed from {title}", linking back, and Duplicates doesn't list the pair.
9. `[human]` Frame truth on the spike's two long files, an MKV tagged HDR and an MP4, at both ends:
   step to a clear frame, trim, then open the output. Its first and last frames are the ones chosen.
10. `[human]` Trim a still or black ending. The notice says the screen check was skipped and why.
11. `[human]` Watch both cut points with sound on your own player, outside the dev environment: no
    audible slip, and a visual check of the re-encode's quality.

### 41.8 Mutation checks

Run on 2026-11-06 with a script that applied each break, ran its named test and restored the file: 49
breaks, every one now red. The first pass caught 42 cleanly. Four survived because the test passed by
coincidence: an even brightness shift that plain pixel comparison also handles, a correction test doing
its own sum instead of using the production line, a mid-move test checking only the final state, and a
check-in-progress test whose first check had no earlier answer to fall back on. Three breaks had to be
rebuilt, because two didn't compile and one failed only by crashing. Rebuilt, one of them survived too,
since nothing tested a trashed row holding the edition's name. All five survivors now have tests that go
red.

Beyond the list below, the pass broke the capture bounds, the packet comparison, the clone's copy
list, the fold's trim links, the owner gate, the journal after a failed landing, and the picker's handle
limits and silence.

Where a break is caught isn't always where this plan first guessed. Removing the margin, and using half
the nominal interval, fail the length rule or a decode before the barcode reads anything. Removing
`-seek_timestamp` is now caught by the cut check itself, because references no longer share the cut's
seek. Put references back on that broken seek as well and the cut check goes quiet: K5 is then caught
only by the length rule and K6 only by the barcode.

Each change must turn its named test red:
- Remove the margin and seek to the frame's own time → `TestTrim_RealFiles` T2 barcode oracle.
- Remove `-seek_timestamp` → K5 and K6, where audio priming makes the start time negative.
- Decode references through the cut's own seek, with `-seek_timestamp` removed too → K6 goes red only
  on the barcode oracle.
- Correct the cut the wrong way → `TestTrim_RealFiles_CutCheckCorrects`.
- Remove `-enc_time_base` → step 7, the strictly increasing times.
- Remove the cover's `-copypriorss` → T1's stream count.
- Use half of `r_frame_rate`'s interval instead of the midpoint → U1, and the T4 MKV barcode oracle.
- Compare with absolute pixels instead of NCC → step 6 (K6).
- Let a third run happen after a second mismatch → U5.
- Land before the frame checks → the failed-correction case's original hash.
- Keep the boundary packets in the hash → U9.
- Stop recomputing statistics on copied streams → U8, and K6's metadata oracle.
- Remove one table from the clone → R1 and R2.
- Add a `video_id` table with no classification → R1.
- Skip the `entity_keep_separate` row → R8.
- Build the target without `Lstat` → U7.
- Skip the landing-time target re-check → A5.
- Call `play()` in the picker → P1.

### 41.9 Coverage targets and standing gaps

- **Targets:** `internal/maintenance` stays at or above §25.9's 90%, and every output-contract rule owns
  at least one failing case. The clone has 100% of its tables classified. The real-file matrix passes
  under `make test-image` before the PR is marked ready, recorded in the worklog.
- **Gaps:**
  - **No real browser in CI.** Captures are simulated (§41.2). Browser and ffmpeg agreement rests on
    the spike and QA 9.
  - **Not in CI:** `make test-image` isn't wired into a workflow (§25.9).
  - **FLAC in MP4** has no fixture. It travels MP4's one-pass packet copy like AAC.
  - **TrueHD, DTS-HD MA and Atmos** have no fixture. They travel the same packet-copy path as AC3,
    and nothing decodes them.
  - **Dolby Vision** remains unit-only, and is refused as in F77.
  - **A long encode's shutdown** is covered by §25's cancel-and-requeue test, not a real one.
  - **Sync is measured at one click per codec,** and judged by ear in QA 11.

**First real-file run (2026-11-06, `holodex:test-image`, no audio played):** every fixture and every
range passes, and the flip's real-file tests still do. The run found five things the unit tests
couldn't: a negative container start time landing cuts a frame early, with the cut check blind to it
because its references shifted too; mkvmerge's `--split` also cutting the re-encoded track; FLAC being
unsplittable; `-copypriorss 0` dropping cover art; and midpoint seeks rounding frames onto one
timestamp. §41.8's mutation pass has since run, and `TestFoldMovedVideoCarriesTrimLinks` covers the fold.

**First run in the app (2026-11-06, `web-9700` against the built image, silent test files):** a replace
on an MP4 chosen at 6.12 s and 21.92 s kept source frames 153 to 548, read from the barcode. An edition
on an MKV chosen at 0.40 s and 28.96 s kept frames 10 to 724, carried the sanitized name in its file
name and tag, and left the original alone. Real browser captures passed the screen check on both.
Restore returned the full length. The run also found a bug no test had: an edition on an MP4 with no
XMP failed the gate on exiftool's toolkit stamp, so `TestTrim_RealFiles_EditionTag` now covers that
file too. QA items 1, 3 and 4 (at 1280 and 375 px), 7 and 8 are covered by this
run; 2, 5, 6, 9, 10 and 11 are still to do.

**Tried before writing this plan (2026-11-06, ffmpeg, no audio):** the barcode read correctly through
an x264 re-encode at 24000/1001. Midpoint cuts landed exactly on 17 of 17 cuts across a constant-rate
MP4, a variable-rate MKV and MP4, and an MP4 with a real edit list.

## 42. Person conditions and the generated search help (F87 P0-11, P0-12, HOLODEX-638)

[Spec P0-11, P0-12, RD3–RD7](specs/query-language.md) ·
[handoff, "the search help"](design/query-language-handoff.md) ·
[person index and computed fields in SQL](architecture/field-resolution.md#a-persons-winning-values-get-a-sibling-index-computed-fields-are-rewritten-to-sql-over-their-inputs).
This extends §38 (F87) and §40 (the video `resolved_values` index). Two new things reach a query:
a `person:( … )` bracket that tests one credited person's winning values through a new
`person_resolved_values` index, and `age`, which is compiled to SQL rather than read from storage.
The help in the search panel is built from `GET /query/fields`, so it has a source of truth to drift
from.

The invariant behind every test below: **a person condition answers exactly what the person's page
shows (the same winning value, the same age, the same visitor-hidden fields), and the help lists
exactly what the parser accepts for this reader.**

### 42.1 Risks, ranked by how quietly they would fail

1. **SQL `age` disagrees with the person's page.** It's off by one around a birthday, a Feb 29
   birthdate, an invalid date that SQLite's date math accepts and Go's `parseDate` refuses, or a
   person who has died. The query returns a plausible but wrong set (P0-11, RD5).
2. **The person index goes stale.** A write path changes a person's winning value and no trigger
   marks the person dirty, so a bracket on that field keeps matching the old winner. Nothing errors.
3. **One bracket matches across two people.** `person:(age:>30 age:<40)` compiles to two `EXISTS`
   instead of one, so a video with a 25-year-old and a 45-year-old matches (P0-11).
4. **A visitor reads a hidden Person field through a query,** or through its coverage line in the help
   (P0-8, P0-12).
5. **`-person:( … )` drops unknowns.** NOT over a NULL comparison removes videos whose people have no
   value, when the spec keeps them (P0-11).
6. **The help drifts from the parser.** The frontend's hard-coded `QUERY_FIELDS` list stays, and a new
   built-in is accepted but never listed. That is the bug P0-12 exists to end (RD6).
7. **The clock leaks.** SQLite's `'now'` or `time.Now()` inside the compiler makes `age` tests pass
   today and fail on a birthday.

### 42.2 Fixtures

Synthesized in each test over the seeded-SQLite helpers; nothing committed.

- **Clock.** The handler's clock seam is set in every case that compiles `age`, as in §40.2.
- **People.** P1 born 1990-06-15, living. P2 born 2000-02-29, living. P3 born 1950-01-10, died
  2010-01-09 (age at death 59). P4 with no birthdate. P5 with birthdate `1970` (year only). P6 with
  `1970-05`. P7 whose birthdate comes only from `provider-1`, and a second provider value the
  owner's source decision rejects. P8 with a birthdate in the future.
- **A Person field in the test mapping** that every library can have, with a file-tag or curation
  source and a `provider-1` source, standing in for the owner's eye colour. A second Person field the
  test mapping hides from visitors.
- **Videos.** V1 credits P1 and P3 (ages 36 and 59 at the fixture clock 2026-12-01), V2 credits
  P1 alone, V3 credits P4 alone, V4 credits P1 as director and P3 as actor (any credit counts, RD4),
  and V5 credits nobody.

### 42.3 Go unit: the age rewrite (`internal/repo`, must-have)

| # | Case | Proves |
|---|---|---|
| G1 | **Parity table.** For each (birthdate, deathdate, today) row, run the compiled `age` SQL over a one-row table and compare with Go: `deriveAge` for a living person, `deriveAgeAtDeath` for one who has died. NULL in SQL must match "no row" in Go. Rows: the day before, on and after a birthday; Feb 29 birthdate on Feb 28, Feb 29 and Mar 1, in leap and non-leap years; Dec 31 / Jan 1 across a year boundary; died the day before and on the birthday; `1970`, `1970-05`, `1970-5-1`, `2001-02-30`, `1970-13-01`, ` 1970-05-01 ` (spaces, which `parseDate` trims), an empty string; a future birthdate; a death before birth. | P0-11, RD5 (risk 1) |
| G2 | The parity table's Go side is the live `resolver` functions, never a copy of the formula. A change to `wholeYearsBetween` must fail G1 until the SQL follows. | risk 1 |
| G3 | Clock: the same compiled `person:(age:<30)` bound at two clocks a day apart, either side of P1's birthday, gives two different results. The SQL text has no `'now'`, `date(`, or `CURRENT_`. | risk 7 |
| G4 | A computed Person field with no SQL rewrite (`age_at_death` unless the build gives it one) is an unknown field in the parser and absent from `/query/fields`. | arch "Computed fields" |

### 42.4 Go unit: the parser (`internal/query`, `make test`)

| # | Case | Proves |
|---|---|---|
| Q1 | `person:(age:<30)`, `person:(age:>30 age:<40)`, `person:(‹stand-in field›:x OR age:<30)`, `-person:(age:<30)` and `person:(-age:<30)` parse, print canonically and round-trip (§38 Q2). `person:Name` and `person:"Name"` keep their F87 meaning. | P0-11, RD3 |
| Q2 | Refusals, each with the offset of the bad token: a video field inside (`person:(tag:comedy)`), a nested `person:(person:(…))`, an empty `person:()`, an unknown field inside. | P0-11, P0-7 |
| Q3 | Caps: the bracket counts one depth level and its inner conditions count toward the 64 condition limit; seven levels of parentheses plus a bracket parse, eight plus a bracket are refused (§38 Q4). | P0-11, P0-9 |
| Q4 | `OwnerOnly` covers a visitor-hidden Person field inside a bracket, under NOT, and inside an OR group in the bracket. A visible Person field passes for a visitor. | P0-11, P0-8 (risk 4) |
| Q5 | Recording builder: a bracket compiles to exactly one `EXISTS` with its inner AND, OR and NOT parenthesised inside it. The field key comes only from the allowlist lookup, and every value is a bound argument. | P0-11, risk 3, perimeter |
| Q6 | `FuzzParse` (§38 Q3) gains bracket seeds; never panics, round-trips. | P0-9 |

### 42.5 Repo and integration (`make test`, real SQLite)

| # | File | Case | Proves |
|---|---|---|---|
| R1 | `person_resolved_values_test.go` | **The index equals the resolver.** After a drain, every fixture person's rows equal the live resolver's winning values. P7 has the decided value, never the rejected `provider-1` one. No row has a `_` key or a computed field. `birthdate` and `deathdate` are present even if the test mapping doesn't make them queryable. | P0-11, RD5 (risk 2) |
| R2 | same | **Stale read after each write path.** One row per path: curation on a Person field, set or clear a source decision, upsert and delete an enrichment row, merge two people, alias add, a credit added to a video. Each writes, then queries `person:( … )` with no explicit drain, and sees the new result. | risk 2 |
| R3 | same | **Mark-all events** (mapping reload, trust order, a moved boot fingerprint) leave every person dirty, and the next person query reflects the change. Mirrors §40 R3. | risk 2 |
| R4 | same | **Drain on read.** A visitor query holding a bracket drains the person dirty set first; one without a bracket leaves it untouched. While the boot drain flag is up, the query reads the index as is. | arch "Invalidation and drain" |
| R5 | `query_person_test.go` | The spec's examples on the fixture: `person:(age:<30) person:(age:>60)` needs two people and returns nothing on V1 (36 and 59); `person:(age:>30 age:<40)` returns V1, V2 and V4; a video with a 25 and a 45 is not returned. | P0-11 (risk 3) |
| R6 | same | Unknowns: `person:(age:<30)` never returns V3 (P4 has no birthdate); `-person:(age:<30)` returns V3 and V5. People with `1970` or `1970-05` behave as unknown. | P0-11 (risk 5) |
| R7 | same | Any credit: V4 matches through its director and its actor. | RD4 |
| R8 | same | Composition with video conditions: `person:(age:>30) -tag:noir`, `(person:(age:<30) OR studio:X)`. Count, sort and offset paging over a bracket agree with the id list. | P0-11 |
| R9 | `person_coverage_test.go` | Coverage is the share of people with a value per Person field, against the person count, and `age`'s share is the share whose compiled `age` is non-NULL at the clock. The fixture's numbers are pinned. | P0-12 |
| R10 | `smart_playlists_test.go` | A smart playlist holding `person:(age:<30)` saves canonically and re-evaluates with the clock (no frozen ages). Existing playlists are unchanged (§38 A9, §40 R13 golden tests still pass). A merge of a person referenced as `person:Name` still rewrites, and a bracket holds no ids to rewrite. | P0-10 |

### 42.6 API (`internal/api`, `httptest` over the real repo)

| # | Case | Proves |
|---|---|---|
| A1 | `GET /media?expr=person:(…)` as a visitor with a hidden Person field is a `401` with the owner-only body shape (§38 A6); with a visible field it returns results. | P0-11, P0-8 (risk 4) |
| A2 | **Visitor parity.** For each Person field in the test mapping, a visitor may query it exactly when the visitor's person-page payload includes it. The test walks both lists, so a field hidden on one surface and not the other fails. | risk 4 |
| A3 | `GET /query/fields` returns every built-in the parser accepts (the Go list, compared by name), the owner's mapped video fields, and the Person fields usable in a bracket, each with its group and owner-only flag. A visitor's response has no owner-only entry and no hidden Person field. | P0-12, RD6 (risk 6) |
| A4 | Coverage rides on the Person entries for owner and visitor alike. A hidden Person field's coverage never reaches a visitor. | P0-12 (risk 4) |
| A5 | `GET /query/parse` with an unknown field returns the unknown-field error with its offset (the panel turns it into "See what you can search"). A video field inside a bracket gets its own message. | P0-12, P0-7 |
| A6 | `search_videos` (MCP) refuses a bracket, as it refuses mapped fields today (§40.11, no drain), or drains and accepts it. Pin whichever the build picks. | perimeter |

### 42.7 Frontend (`cd web && npm run test`)

| # | File | Case | Proves |
|---|---|---|---|
| W1 | `query.test.ts` | No hard-coded field list. The help's groups come from a `/query/fields` response fixture. A response with an extra built-in lists it, and an owner-only one is muted for the owner and absent for a visitor. | P0-12, RD6 (risk 6) |
| W2 | `query.test.ts` | Lexer and caret: `person:(` switches to query mode, and the field under the caret inside a bracket is a Person field, so suggestions offer only Person fields. A video field typed there is flagged. | P0-11, P0-5 |
| W3 | `entity/QuerySuggestPanel.svelte.test.ts` | The focused, empty box shows the field hint and `What can I search?` under recent searches. Clicking it opens the help in plain mode as well as query mode. `Hide help` closes it, and typing plain words closes it while query mode keeps it open (handoff States). | P0-12 |
| W4 | same | Coverage reads "known for 64% of people", and "under 1%" for a share that rounds to zero. While the field list loads there is a loading state, never an empty list. | P0-12 |
| W5 | same | An unknown-field error renders `See what you can search`, and it opens the help. The error echo still uses text nodes only (§38 W3). | P0-12, P0-7 |
| W6 | same | Accessibility per the handoff: the help is reachable by keyboard, its link has a name, and opening it doesn't take focus from the combobox. | handoff Accessibility |

### 42.8 QA checklist (`[smoke]` / `[agent]` / `[human]`)

On the stress fixture (`backend-stress-9300` + `web-9300`, or the `-open-9600` pair for the harness),
Cinémathèque. Run the handoff's
[Cinémathèque QA checklist](design/query-language-handoff.md#cinémathèque-qa-checklist), items 9 to
13; they aren't restated here.

1. `[smoke]` `person:(age:<30)` returns videos, and opening one shows a credited person whose page
   says an age under 30.
2. `[agent]` Take three people whose pages show an age, one of them dead (age at death). For each,
   `person:(age:N)` with the page's exact age includes their videos, and `N±1` doesn't. Birthday
   edges are G1's job; nothing here moves a clock.
3. `[agent]` Change a Person field's source decision on a person's page, then rerun a bracket on that
   field: the result follows with no restart.
4. `[agent]` Sign out. The help lists no owner-only field and still shows coverage. A bracket on a
   hidden Person field is refused as owner-only.
5. `[agent]` `-person:(age:<30)` keeps a video whose only person has no birthdate.


### 42.9 Requirement map

| Item | Tests |
|---|---|
| P0-11 brackets, logic, refusals | Q1–Q3, Q5, R5, R8, W2, QA 1 |
| P0-11 resolved value | R1–R4, QA 3 |
| P0-11 calculated `age` | G1–G4, R5, R6, R9, R10, QA 2 |
| P0-11 unknowns never match | G1, R6, QA 5 |
| P0-11 visitors | Q4, A1, A2, QA 4 |
| P0-11 caps | Q3, Q6 |
| P0-12 hint and help | W3, A3, W1, handoff QA 9–13 |
| P0-12 coverage | R9, A4, W4 |
| P0-12 visitor help | A3, A4, W1, QA 4 |
| P0-12 unknown field offers help | A5, W5 |
| RD4 any credit | R7 |
| RD6 built from the server's list | A3, W1 |
| Existing playlists unchanged | R10 |

### 42.10 Mutation checks (run once the code exists)

- Replace the `age` SQL's month-day comparison with a day count / 365.25 → G1's Feb 29 and
  birthday-eve rows fail.
- Use `substr` on the birthdate without a validity check → G1's `2001-02-30` and `1970-05` rows fail.
- Compute `age` from today for a dead person → G1's death rows and R5 fail.
- Bind `'now'` in SQL instead of the clock → G3 fails.
- Compile a bracket's AND as two `EXISTS` → Q5 and R5's 25-and-45 case fail.
- Compile `-person:(…)` as `EXISTS (… NOT …)` → R6 fails.
- Skip the person drain on a visitor bracket → R4 fails. Drop the person `cd_*` trigger for one
  write path → its R2 row fails.
- Put the hard-coded `QUERY_FIELDS` back in the help → W1 fails.
- Leave hidden Person fields in a visitor's `/query/fields` → A3 and A4 fail.

### 42.11 Standing gaps

- **No per-field visitor gating for Person fields exists yet** (`HiddenFromVisitors` covers file
  facts). A2 pins parity with whatever the person page hides; if both hide nothing, the visitor rows
  pass trivially. The security review decides whether that is acceptable.
- **Eye colour isn't mapped** in any worktree's config. Tests use a stand-in Person field (42.2), and
  the owner's own query is checked once the live mapping has it (worklog Up next 3).
- **Performance.** No case times a bracket on the `-big` fixture. The `(field_key, norm_value)` index
  bounds the join, but `age` isn't indexed and scans people with a birthdate. Add a timing case if it
  is reported slow.

### 42.12 Promoted fields (P0-13, RD8, HOLODEX-639)

The risk is quiet: a provider key that is sent but never promoted would match values no page shows,
and a promoted one missing from the catalogue would be refused although the page shows it. Both cases
run over HTTP in `internal/api/query_promoted_test.go`, against the real repo, its triggers and the drain.

| # | Case | Proves |
|---|---|---|
| P1 | A video key a provider sends is refused 400, naming the field, and is absent from `/query/fields` until it is promoted. Promoted, `key:word` matches as text (contains, any case), `-key:` keeps the rest, and a visitor's query matches the same. The help lists it under the library group with the promotion's label and kind `text`. | P0-13 |
| P2 | With two providers sending different values, the owner's source decision decides which one matches. The other never does. An enrich that then omits the key leaves the last value matching. | P0-13 resolved value, provider drops a key, SEC-8 |
| P3 | Clearing the promotion makes the same query a 400 again and drops it from the help. | P0-13 un-promote |
| P4 | A Person key promoted with render `chips` is a list inside `person:( … )`: one whole value matches, a word fragment doesn't, and OR works. Used outside a bracket it is refused, and un-promoted it is refused inside one too. | P0-13 on people |
| P5 | The Promote editor's search note (`PromoteFieldEditor.svelte.test.ts`, browser Vitest): the video term, the `person:( … )` term, the line changing with the render select (chips → one whole value, image → can't be searched), and no line for a studio. | P0-13 promote-time note |

Mutation check: drop the `addPromotedQueryFields` call from `queryFields` → P1 and P4 fail (checked
2026-12-02).

A smart playlist naming an un-promoted field reads as out of date through the existing gone-field path:
`ParseStored` marks a field missing from the catalogue as gone. No new case covers it, because the
catalogue is the only change.

## 43. Title Case for a video title (F92, HOLODEX-647)

[Spec](specs/video-title-case.md) · [handoff](design/video-title-case-handoff.md). Frontend only:
the save is the existing title decision, already covered by §§ on the title collision check, so no
Go test changes.

The invariant: **a conversion changes letter case and nothing else, never saves on its own, and the
suggestion never shows to a visitor or after the owner has saved a title by hand.**

### 43.1 Risks, ranked by how quietly they would fail

1. A conversion that changes more than case (spacing, punctuation, a dropped character). Caught by
   the "changes letter case only" property in the unit test.
2. Not idempotent: the button keeps changing an already-converted title. Caught by the idempotence
   property.
3. A word the owner already fixed (`iPhone`, `NYC`) gets flattened. Covered by the mixed-title cases.
4. The suggestion keeps nagging after a deliberate save. Covered by QA 2 (it depends on the page's
   decision check, which has no unit seam).
5. The button saves by itself. Covered by the component test's "does not save until Save".

### 43.2 Frontend (`cd web && npm run test`)

- `src/lib/titleCase.test.ts` (node): every P0-1 example, spacing kept exactly, idempotence and
  case-only change over a set of titles, `isOneCase` for lowercase, uppercase, mixed, digits and a
  caseless script, and `suggestTitleCase` returning null for mixed, caseless and correct titles.
- `src/lib/components/entity/NameEditControl.svelte.test.ts` (browser): convert → Undo → convert →
  type drops the undo; no `onCommit` until Save; `open(start)` holds the start text with the
  original as the undo; no button unless `titleCase` is set.

### 43.3 QA checklist

The handoff's QA list (1–9) is the checklist for this feature: run the `[agent]` items in
Cinémathèque against the stress fixture before merge, and leave `[human]` 9 to the owner after the
merge to main.

### 43.4 Requirement map

| Requirement | Covered by |
|---|---|
| P0-1 conversion | `titleCase.test.ts` |
| P0-2 suggestion | `suggestTitleCase` unit cases; QA 1–4, 7–8 |
| P0-3 button + undo | `NameEditControl.svelte.test.ts`; QA 5 |
| P0-4 save unchanged | component "does not save until Save"; QA 2; existing title collision tests |

## 44. Provider link and field filters, the enriched count, the score retired (F90, HOLODEX-626)

[Spec](specs/provider-and-field-filters.md) · [handoff](design/provider-and-field-filters-handoff.md) ·
[presence cache](architecture/field-resolution.md#field-presence-and-provider-contribution-are-cached-in-entity_field_state-for-all-three-entity-types) ·
[perimeter, SEC-12 to SEC-15](architecture/security-perimeter.md#field-and-link-filters-has-the-enriched-sort-and-the-people-and-studios-filters-are-owner-only).
This extends §38 (F87), §40 (F89), §20 (F73) and §33 (F82's Table view). It also retires the
score, ring and Done-column tests in §4. Those rows go with the code they cover, at build, not
before.

F90 adds one cache that can go stale (`entity_field_state`) and narrows what `matched:` means.
The invariant behind every test below: **a filter's answer equals what the entity's own page
shows, and only the owner can ask.**

### 44.1 Risks, ranked by how quietly they would fail

1. **The cache disagrees with the page.** A write path marks nothing dirty, or a poster writer
   moves neither `video_poster_sources` nor `thumbnail_state`, and `-has:poster` keeps an entity
   that now has one. Nothing errors (P0-5).
2. **"Shown" is computed differently from the page:**
   - the automatic thumbnail counted as a poster;
   - a value hidden by the owner's source decision counted;
   - a not-applicable field read as present (P0-2, RD4).
3. **Owner data leaks to a visitor** through `has:`, an enriched sort, a People or Studios filter,
   or a list response that carries the count or link state (P0-8).
4. **`matched:` moves more than intended.** An empty or misread declared-provider list makes
   nothing linked, or saved playlists shift beyond the one exception P0-9 names.
5. **The retired score breaks a reader.** An old `?sort=` errors, or the queue fails once
   `entity_completeness` is dropped (P0-6, P0-7).
6. **The enriched count is wrong:**
   - it counts a field twice;
   - it counts filename, internal or image data;
   - ties repeat or skip an item across pages (P0-4).
7. **The panel rewrites a query it can't show** (P0-3).

### 44.2 Fixtures

Synthesized in each test over the seeded-SQLite helpers, so nothing is committed beyond Go test
data.

- **Declared providers.** The test config declares `provider-1` and `provider-2`; `filename` is
  never declared.
  - §38.2's query fixture has to declare `provider-1` too, or *Para Matched* stops counting.
  - That is the first test the fix breaks, by design. Declare it in the fixture rather than
    weakening the assertion.
- **Test mapping.** Title, actors, director, studio, a release date and a person's birthdate.
- **Video fixture:**

  | Video | Set up as |
  |---|---|
  | V1 | Director from file tags only |
  | V2 | Director from `provider-1` only |
  | V3 | Director from both, the owner's decision choosing the file |
  | V4 | No director |
  | V5 | Only filename data |
  | V6 | Linked only through its Film |
  | V7 | Only an automatic thumbnail |
  | V8 | A file-cover poster |
  | V9 | A malformed release date that still displays |
  | V10 | Director marked not applicable, with no value |

- **People:** P1 with a birthdate from `provider-1`, P2 with none, P3 with a headshot only.
- **Studios:** S1 linked, S2 not linked, S3 with a branding image.

### 44.3 Go unit, `internal/query` (`make test`)

| # | Case | Proves |
|---|---|---|
| Q1 | `has:director`, `-has:poster` and `has:released` parse and print canonically. `has:_x`, a computed field, `has:cover` and an unmapped name are each F87's unknown-field error at the right offset. A mapped field named like a condition (`studio`) is a `has:` field, while `studio:` stays the entity condition and its values never enter `resolved_values`. | P0-2 |
| Q2 | `OwnerOnly` is true for `has:` and for each enriched sort, alone, under NOT and inside an OR group. | P0-8 (risk 3) |
| Q3 | A stored Completeness sort key reads as the list's default sort, with no error. **Green**: `TestValidSortMatchesOrderBy`, `TestCompletenessScoreIsRetired`. | P0-6 (risk 5) |

### 44.4 Repo (`make test`, real SQLite)

| # | Case | Proves |
|---|---|---|
| R1 | **The cache equals the page.** After a drain, for every fixture entity of all three types and every field, `shown` equals whether that entity's detail response displays a value. The detail response is read through the same code the page uses. `enriched` equals "a declared provider stored data mapping to this field". V7 has no poster, V8 has one, V9 has a release date, V10 lacks a director, and V3's `provider-1` director is enriched but not what's shown. **Green** (`TestFieldStateCacheEqualsThePage`, `field_state_oracle_test.go`): 12 videos, 3 people and 3 studios, each cached row against its owner detail response. "Displayed" is read from the response's values, not its winning source, so the oracle doesn't repeat the cache's own rule. V3's decision is on title, since director's sources always merge. V6 is A2's. Mutation-checked: the automatic slot counted as a poster, `shownValue` always true, and the drain ignoring curation, decisions, held slots, the file cover, the headshot or the studio image all fail it. | P0-2, P0-4 (risks 1, 2) |
| R2 | **Stale read after each write path.** Extends §40's R2 table. It adds: set and clear a headshot; set a studio image role; set the poster's local slot; a file cover arriving on rescan; a regenerated thumbnail; a source decision; clearing a provider; curation removing a value. Each writes, then at once reads a `has:`, linked or enriched-sort query, with no explicit drain. **Green** (`TestFieldStateFreshAfterEachWrite`, `field_state_writes_test.go`, 13 rows through the real routes). A cover extract and a regenerate need ffmpeg, so those rows make the slot and `thumbnail_state` writes the pipeline makes. It found that `/media/ids` and a smart playlist under an enriched sort read the cache without draining; `drainForFilter` now drains for those sorts. Mutation-checked: removing that drain, firing the `thumbnail_state` trigger only on a change, and dropping the person or studio image insert trigger each fail it. Dropping the `video_poster_sources` insert trigger alone survives, because an upload also moves the decision; R3 pins that trigger by itself. | P0-5 (risk 1) |
| R3 | **Every input has a trigger.** §40's R1 extended to the image tables, `video_poster_sources` and `thumbnail_state`, so a new poster writer that bypasses both fails here. A `thumbnail_state` set that keeps the same value still dirties the video, since a cover-art re-extract into an `embedded` video does exactly that. | P0-5 (risk 1) |
| R4 | **Not applicable.** V10 is in `-has:director` and out of the queue's director group. | P0-7, RD4 |
| R5 | **The enriched count.** Two providers on one field count 1. Filename, `_` keys, images and unmapped fields count 0. Most and Least enriched over many ties, paged in threes, return every id exactly once. **Green** (`field_state_drain_test.go`): `TestEnrichedCountCountsFieldsNotProviders` maps filename and a `_` key onto director, so their zero is tested rather than unmapped; `TestEnrichedSortManyTiesPagedInThrees` pages 8 videos and 7 people both ways. Mutation-checked: counting undeclared providers or `_` keys, and dropping either tiebreak. | P0-4 (risk 6) |
| R6 | **Migration.** Up drops `entity_completeness` and keeps `completeness_dirty` and `entity_completeness_missing`; the queue reads still work; down restores the table. A library migrated with existing rows fills `entity_field_state` on the boot drain. **Green**: `TestMigration0077_RetiresTheScoreTable`, which also pins the delete trigger order (a deleted video leaves no dirty row), and `TestBootDrainFillsFieldStateAfterUpgrade`: a library built at 0075, upgraded by `db.Open` and drained as `cmd/holodex` boots, has rows for its video, person and studio. Mutation-checked by not queuing existing videos or people in 0076. | P0-6, P0-7 (risk 5) |
| R7 | **Boot drain in flight.** List reads return at once while the drain runs, and reflect every entity once it ends. **Green** (`TestListReadsDoNotWaitForTheBootDrain`): a second connection holds the write lock so the drain is stuck mid-run; owner reads of Media (plain, enriched sort, `has:`) and People each answer within 2 s, then every entity is cached once the lock is released. Mutation-checked by making reads drain during the boot drain. While it runs, reads are as current as the cache was. | P0-5 |
| R8 | **A sources reload.** Removing `provider-2` from the declared list makes an entity linked only through it read as not linked, with no data change. | P0-1 |

### 44.5 API (`internal/api`, `httptest` over the real repo)

| # | Case | Proves |
|---|---|---|
| A1 | **Written first.** `TestQueryMatchedAnyIgnoresFilename` (`query_test.go`): a video whose only shadow-store rows are `filename`'s is out of `matched:any` and in `-matched:any`. It failed against the code on 2026-11-09, which confirmed the spec's premise, and passes with the fix. Its fixture and MCP's `TestSearchVideosExpr` declare `provider-1`. | P0-1, P0-9 (risk 4) |
| A2 | `matched:provider-1` matches V2; V6 is not linked; a video whose only provider was cleared is not linked; suggestions after `matched:` never list `filename`. **Green** (`TestMatchedCountsOnlyTheVideosOwnDeclaredProviders`, `field_state_api_test.go`; the cleared provider is R2's). `matched:filename` or an undeclared name is refused with suggestions of only `provider-1`. Mutation-checked: no declared-provider restriction, a Film's data counting, undeclared names suggested. | P0-1 |
| A3 | `has:` on `/media` composes under AND, OR and NOT, and `/media`, `/media/ids` and the count agree for each P0-2 criterion. | P0-2 |
| A4 | People with *Birthdate missing* return exactly P2 and P3; Studios *Not linked* returns S2. Each filtered URL round-trips to the same ids and count. The Films list endpoint is unchanged by the new parameters. **Green** (`TestPeopleAndStudiosFilters`, `TestNamedFilterURLsRoundTrip`, `TestFilmsListIgnoresTheNewParameters`). Mutation-checked: the count ignoring the filters, Films honouring a sort. | P0-3 |
| A5 | **Visitor refusal, at every entry point.** A visitor's `has:` is refused as F87 refuses `matched:` at `/media?expr=`, `/query/parse`, a public smart playlist read and MCP `search_videos`. So are the People and Studios filter parameters and an enriched sort. A visitor's list response has no count or link-state key. **Green** (`TestVisitorHasRefusedAtEveryEntryPoint`, MCP `TestSearchHasOwnerOnlyAndMatchedDeclared`, `TestNamedListFiltersAreOwnerOnly`, `TestListItemsCarryEnrichedCountForOwnerOnly`). Mutation-checked: `has` out of `OwnerOnly`, `enriched` on a visitor's People item. | P0-8 (risk 3) |
| A6 | Making a smart playlist public is refused while it uses `has:` or an enriched sort; a frozen snapshot of it publishes. | P0-8 |
| A7 | **Saved queries.** §40's R13 golden test, extended: every stored fixture query returns identical ids, except `matched:any` dropping filename-only videos. A playlist stored with the Completeness sort opens with the default sort. `has:` works in a smart playlist and in `search_videos`. **Green**: the golden test is §38 A9's `TestQueryExistingPlaylistsUnchanged` (`query_test.go`), now with stored `expr` queries (OR, NOT, `matched:`) and a filename-only video that leaves only `matched:any`; `TestSavedPlaylistsAfterTheScoreRetired`; `search_videos` is A11's. Mutation-checked: no declared-provider restriction, an unknown sort falling back to oldest first, a Completeness sort read as owner-only. | P0-6, P0-9 (risk 4) |
| A8 | Detail responses carry no score; the queue keeps its groups and its split between ready to apply and needs research. **Green** for the detail response (`TestCompletenessScoreIsRetired`); the queue tests (`completeness_queue_test.go`) pass unchanged. | P0-6, P0-7 |
| A9 | **Promoted fields filter.** A field the owner promoted on People is refused by `has=` and absent from the Fields control before promotion; after it, the control offers it under the promotion's label, `has=` and `missing=` narrow by it, and Studios still refuses it. **Green** (`TestPromotedFieldJoinsEntityFilters`, mutation-checked). | P0-3, SEC-14 |
| A10 | **Promoted video fields in `has:` and the Fields control.** A field the owner promoted on videos is refused by `has:` and absent from Media's Fields control before promotion; after it, the control offers it under the promotion's label and `has:`/`-has:` narrow by it, beside the value search §42.12 covers. **Green** (`TestPromotedFieldJoinsHas`). | P0-2, P0-3, SEC-14 |
| A11 | **`has:` in the search tool.** Over HTTP, `search_videos` parses with the server's catalogue and drains before an index-reading read, so `has:`/`-has:` split the library as `/media` does, and a query that reads no index doesn't drain. Over stdio the same condition is refused with a message naming `/mcp`. **Green** (`TestSearchHasDrainsOverHTTP` with a stand-in drain, mutation-checked by removing the drain call; the real `*api.Handlers` wiring is compile-checked in `cmd/holodex`). | P0-9 |

### 44.6 Frontend (`cd web && npm run test`)

| # | File | Case | Proves |
|---|---|---|---|
| W1 | `fieldConditions.test.ts` (chips) | The handoff's chip labels, in the owner's 2026-11-14 wording: Linked, Not linked, Linked: provider-1, Director: has, Poster: missing, each with the key glyph. `-has:` never reads "not Director: has". **Green.** | P0-2 |
| W2 | `fieldConditions.test.ts` (Media panel) | Linked and Not linked write the condition; Any removes it; Has and Missing flip one condition in place. A query with `has:director OR has:actors`, `matched:provider-1` or a `has:` inside a NOT group leaves the controls unset and is rewritten byte-identical; before a parse returns, a write appends rather than drops text. **Green**; opening and closing the panel was checked in the browser. | P0-3 (risk 7) |
| W3 | `FieldConditions` | The add-field list: mapping order, case-insensitive substring filter, chosen fields left out, "All fields added", "No field matches". Checked in the browser on 2026-11-14; no component test yet. The order and the allowlist come from `GET /filter-fields`, pinned by `TestFilterFieldsListEachListsFields`. | P0-3 |
| W4 | `listColumns.test.ts` and the sort lists | `enriched` is owner-only, 5rem and right-aligned; Studios has Name, Videos and Enriched; the owner sort group reads Most enriched and Least enriched. **Green**; a saved Completeness sort falls back to the default (`readSort` and `parseList` reject an unknown key). | P0-4, P0-6 |
| W5 | `fieldConditions.test.ts`, `api.test.ts` | Filters round-trip through the URL; repeated `has`/`missing` reach the server; the owner is passed to `listController` up front, so an owner-only sort resolves before the first parse. **Green.** | P0-3 |

The ring has no test of its own: its component and modules are deleted, so a remaining import fails
the build. QA covers what's rendered.

### 44.7 Browser harnesses

- **Geometry (§12):** the panel on People and Studios at 375 and 1280, the chips row and the
  Studios Table view. No overflow, and the 375 layout is the bottom sheet.
- **Nav (§20.6):** one scenario, `--only people-filter-back`. Under Most enriched with *Birthdate
  missing* set, open a person, press Back: the filter, the sort and the scroll position return. Take
  a baseline on `main` first. `main` has no filter, so its baseline is the same scenario without
  one. **Green** on `backend-stress-open-9600` + `web-9600` (2026-12-03). The baseline was taken
  on this branch's stack rather than `main`'s: the unfiltered People scroll scenario
  (`back-after-reload-restores-scroll`) passed beside it. `back-restores-owner-only-sort-scroll`
  now sorts by `enriched_asc`, because the retired `completeness_asc` reads as the default sort
  and no longer tests an owner-only one. Mutation-checked: handing the People `listController`
  `false` for the owner makes Back lose the sort.

### 44.8 QA checklist (`[smoke]` / `[agent]` / `[human]`)

On a **copy** of the stress fixture (`backend-stress-9300` + `web-9300`, Cinémathèque), signed in as
the owner unless an item says visitor. Run the handoff's
[QA checklist](design/provider-and-field-filters-handoff.md#cinémathèque-qa-checklist) as well; it
isn't restated here.

1. `[smoke]` **Before and after.** Before switching backends, record every smart playlist's id
   list. After the upgrade, only `matched:any` playlists differ, and only by filename-only videos.
2. `[agent]` **The five questions** in the spec's Problem Statement each return a set. For ten
   sampled results of each, the entity's page agrees.
3. `[agent]` **Current.** Change a video's source decision for a field, and the `has:` list follows
   on reload. Clear a video's only provider: it reads Not linked and its Enriched count drops.
4. `[agent]` **Visitor.** Sign out. No Provider link, Fields, enriched sorts or Enriched column
   anywhere. A pasted URL with `has:` is refused as owner-only, and no card, row or hover card has a
   ring.
5. `[human]` **On the real library** (`backend`, read-only), repeat item 2 for the success metrics.

### 44.9 Requirement map

| Item | Tests |
|---|---|
| P0-1 One meaning of linked | A1, A2, R8 |
| P0-2 `has` on Media | Q1, R1, A3, W1 |
| P0-3 Filters control | A4, W2, W3, W5, nav, QA 2 |
| P0-4 Enriched sort and column | R1, R5, W4 |
| P0-5 Answers are current | R2, R3, R7, QA 3 |
| P0-6 Score retired | Q3, R6, A7, A8, W4, QA 4 |
| P0-7 Queue and detail list | R4, R6, A8 |
| P0-8 Owner-only | Q2, A5, A6, QA 4 |
| P0-9 Saved queries | A1, A7, QA 1 |
| SEC-12 `has:` and enriched sorts owner-only | Q2, A5, A6 |
| SEC-13 People and Studios filters refused for visitors | A5 |
| SEC-14 Names from an allowlist, bound | Q1, A2 |
| SEC-15 No link state or count for visitors | A5, QA 4 |
| Success metrics | QA 2, 4, 5 |

### 44.10 Mutation checks (run once the code exists)

| Mutation | Fails |
|---|---|
| Drop the declared-provider restriction from `matched` | A1, R8 |
| Drop the trigger on `video_poster_sources` or `thumbnail_state` | R2 (`thumbnail_state`), R3 |
| Skip the drain before an enriched sort on `/media/ids` or a playlist | R2 |
| Count the automatic slot as a poster | R1 (V7) |
| Count `filename` or images toward the enriched count | R5 |
| Count rows rather than distinct fields | R5 |
| Remove the enriched sort's tiebreak | R5 paging |
| Remove `has` from `OwnerOnly` | Q2, A5 |
| Rewrite the expr when the panel opens | W2 |

### 44.11 Standing gaps

- **R1's oracle is the detail-page code.** A bug shared by the page and the cache passes R1, so QA
  items 2 and 5 compare against what the page shows.
- **Performance:** nothing times `has:` or the enriched sort on the `-big` fixture with a full
  mapping. Add a case if either is reported slow.

## 45. Decisions left on a video (F91, HOLODEX-646)

[Spec](specs/decisions-left.md) · [handoff](design/decisions-left-handoff.md) ·
[undecided conflicts](architecture/field-resolution.md#field-presence-and-provider-contribution-are-cached-in-entity_field_state-for-all-three-entity-types) ·
[perimeter, SEC-12 and SEC-15](architecture/security-perimeter.md#field-and-link-filters-has-the-enriched-sort-and-the-people-and-studios-filters-are-owner-only).
This extends §44 (F90's field-state cache) and §38 (F87's query language).

F91 adds one flag to §44's cache. The invariant behind every test below: **a video's count is
the number of fields on its page where the owner still has a choice to make, and only the owner
can see or ask for it.**

### 45.1 Risks, ranked by how quietly they would fail

1. **The count disagrees with the page.** A field with a visible provider/file difference reads as
   settled, or a decided field keeps counting (P0-1, P0-2), or the Write to file dialog's To decide
   group holds different fields from the ones the list counts (P0-8, HOLODEX-675).
2. **The wrong things count:** a file-empty fill, an image, a merge field, a field whose file value
   the owner removed (RD1, RD9, RD10).
3. **Owner data leaks to a visitor** through the condition, the sort, a public playlist or a card's
   payload (P0-7).
4. **A card surface shows no chip or a stale one,** because its read didn't stamp or refresh the
   summary (P0-2, P0-6).

### 45.2 Fixtures

Synthesized in each test over §44's helpers (`newWritePathEnv`, `newFSEnv`): the `fake`
provider is declared, and title is the one field both a provider and the file offer, so a
video's count is 0 or 1. A full Film (Films on) offers its name as a title (RD7).

### 45.3 Go unit (`make test`)

| # | Case | Proves |
|---|---|---|
| Q1 | `decisions:` parses its comparisons, prints them canonically, needs the drain, and refuses a non-number. **Green** (`TestDecisionsParsesAndPrints`, `internal/query`). | P0-4 |
| Q2 | `decisions:` is owner-only alone, under NOT and inside an OR group. **Green** (`TestDecisionsIsOwnerOnly`); `decisions` is a reserved name (`fields_test.go`). | P0-7 (risk 3) |
| U1 | One field per rule: differs with no decision counts; a standing decision, agreement, a file-empty fill, no candidates and a file-only field don't; two providers count once; a Film value counts; a removed file value doesn't, a removed provider value still does; a field the cache doesn't hold (an image) never gains a row. **Green** (`TestMarkUndecided`, `TestMarkUndecidedSkipsFieldsTheCacheDoesNotHold`, `internal/api`). | P0-1, RD1, RD7–RD10 (risk 2) |

### 45.4 Repo and migration (`make test`, real SQLite)

| # | Case | Proves |
|---|---|---|
| R1 | **Migration 0078.** Up adds the column and dirties every video; down drops flag-only rows, then the column. 0077's own test pins its version so it no longer assumes it is the newest. **Green** (`TestMigration0078_AddsUndecided`). | P0-2 |
| R2 | **Link state.** Linked by a declared provider; dismissed only when every provider that supports videos is dismissed; a partial dismissal, an undeclared provider and no providers read unlinked. **Green** (`TestVideoLinkStates`). | P0-6 |

### 45.5 API (`internal/api`, `httptest` over the real repo)

| # | Case | Proves |
|---|---|---|
| A1 | **Through the real drain.** A differing provider title sets the flag; a decision, an agreeing provider, no provider and a removed file title leave it clear; a full Film's title sets it; choosing a source clears it on the next read. **Green** (`TestDrainWritesUndecided`). | P0-1, P0-2, RD7, RD10 (risks 1, 2) |
| A2 | **The condition.** `decisions:>0`, `>=2`, `0`, `-decisions:>0` and a range return exactly their videos, and the first read drains. **Green** (`TestDecisionsCondition`). | P0-4 |
| A3 | **The sort and payload.** Most to decide puts every video with decisions first, ties newest first whatever the link state; owner items carry `decisions {left, link}`; a visitor is refused the sort and never sees the field. **Green** (`TestMostToDecideSortAndPayload`). | P0-3, P0-5, P0-7 |
| A4 | **Every card surface.** A playlist read and the related shelves stamp a current summary for the owner, none for a visitor. **Green** (`TestPlaylistReadShowsCurrentDecisions`, `TestRelatedShelvesCarryDecisions`). The Film page takes the same lookup; its routes mount only with Films on at startup, so it is QA item 3. | P0-2, P0-6 (risk 4) |
| A5 | **Visitor refusal at every entry point.** `/media`, `/query/parse` (code `owner_only`), and a smart playlist that can't be made public with the condition or the sort, and that reads as `owner_only` with no items if forced public. MCP shares the same `OwnerOnly` check (Q2). **Green** (`TestVisitorDecisionsRefusedAtEveryEntryPoint`). | P0-7, SEC-12 (risk 3) |
| A6 | **The page names the counted fields** (HOLODEX-675). The owner's media detail marks `to_decide` on exactly the fields the drain flags, so their number equals the list's `decisions.left` for the same video: a differing title is marked, its undecided differing poster, a file-empty fill and an agreeing field are not, a decided title is not. A visitor's detail carries no mark. | P0-8, P0-7 (risk 1) |
| A7 | **Both directions** (HOLODEX-675). Least to decide puts settled videos first, ties newest first; Size largest and smallest order by file size, ties newest first; a visitor is refused `decisions_asc`, `size_desc` and `size_asc`. | P0-3, F82 P0-5 / RD7, P0-7 |

### 45.6 Frontend (`cd web && npm run test`)

| # | File | Case | Proves |
|---|---|---|---|
| W1 | `decisionsMark.test.ts` | The handoff's state and accessibility tables: count, `99+` from 100, a check only when linked and settled, and every spoken label. **Green.** | P0-6 |
| W2 | `VideoCard.svelte.test.ts` | The chip shows the mark and count and names them on the link; it is never inside the link and takes no clicks; it comes before the part badge in one row; it is gone with Owner view off or without the fact. **Green.** | P0-6, P0-7 |
| W3 | `listColumns.test.ts`, `query.test.ts` | To decide is owner-only, right-aligned, hidden below `lg`, sorting Most to decide only; `decisions:` chips read as the handoff words them, `-decisions:>0` and `-decisions:0` fold into plain words, and only the owner is offered the field. **Green.** HOLODEX-675: To decide and Size each sort both ways, and the Sort menu lists Size — largest, Size — smallest and Least to decide as owner-only. | P0-3, P0-4, P0-5 |
| W4 | `writebackCockpit.test.ts` | The dialog's grouping is pure: a `to_decide` row goes to To decide; a lead row (picked value the file lags, an out-of-step set row) to To write; every other row, the poster and a matching field included, to Other values on offer; the group is read from the open-time value, so a pick never moves a row. | P0-8 |
| W5 | `WritebackFormDialog.svelte.test.ts` | Captions read `To write`, `To decide · 1` and `Other values on offer`, each only when its group has rows; empty To write reads "Nothing to write — the file has every value you picked."; no `Not yet decided` caption remains. | P0-8, P0-9 |
| W6 | `f36.test.ts` | The page button's label is `Write 2 to file` for two, `Write 1 to file` for one and `Write to file` for none; it never says "change". | P0-9 |

### 45.7 QA checklist (`[smoke]` / `[agent]` / `[human]`)

On the stress fixture (`backend-stress` + `web` + `enrich-stub`, Cinémathèque), signed in as the
owner. The fixture has no file/provider conflicts, so give a few attached Film scenes an `Album`
tag that differs from the Film's name, with the backend stopped. Run the handoff's
[QA checklist](design/decisions-left-handoff.md#cinémathèque-qa-checklist) as well.

1. `[agent]` **Most to decide** lists the conflicting scenes first with 1, and a scene whose
   `Album` matches its Film's name counts 0. Done 2026-12-04.
2. `[agent]` **Chip states:** linked with a check, unlinked with a count, unlinked alone, dismissed
   (all ten providers dismissed through the app); every chip 18px; chip before the part badge.
   Done 2026-12-04.
3. `[agent]` **Film page:** a conflicting scene's card shows the chip with its count. Done
   2026-12-04.
4. `[agent]` **Owner view off:** no chip, no column, no owner sort. Done 2026-12-04.
5. `[human]` **On the real library** (`backend`, read-only): Most to decide's top videos each show a
   provider/file difference on their page, and deciding one drops it on the next load.
6. `[agent]` **Same number, both places** (HOLODEX-675): for three videos counting 0, 1 and 2, the
   Write to file dialog's To decide caption shows the same number, its rows are the conflicting
   fields, and the poster sits under Other values on offer.
7. `[agent]` **Words** (HOLODEX-675): the page button reads `Write N to file` or `Write to file`;
   no "change" or "Not yet decided" on the page or in the dialog.
8. `[agent]` **Every header sorts both ways** (HOLODEX-675): in Table view at `lg`, clicking Size and
   To decide each flips direction, the Sort select follows, and Back restores the list's scroll
   position under Least to decide (an owner-only sort, per the Back gotcha).
9. `[human]` **On the real library:** pick a video the list says has decisions left, open Write to
   file, and confirm the To decide group is what you'd expect to decide.

### 45.8 Requirement map

| Item | Tests |
|---|---|
| P0-1 One count | U1, A1 |
| P0-2 Answers are current | R1, A1, A4 |
| P0-3 To decide sort | A3, W3 |
| P0-4 The `decisions` condition | Q1, A2, W3 |
| P0-5 To decide column | A3, W3 |
| P0-6 Card chip | R2, A4, W1, W2, QA 2–3 |
| P0-7 Owner-only | Q2, A3, A4, A5, A6, A7, W2, QA 4 |
| P0-8 The page says the same number | A6, W4, W5, QA 6, 9 |
| P0-9 One word per question | W5, W6, QA 7 |
| F82 RD7 Every Media column sorts both ways | A7, W3, QA 8 |
| SEC-12, SEC-15 | Q2, A3, A5 |

### 45.9 Mutation checks (each run, each caught)

| Mutation | Fails |
|---|---|
| Drop the `markUndecided` call from the drain | A1 |
| Ignore a standing decision | U1, A1 |
| Count a file-empty fill | U1 |
| Ignore a removed file value | U1, A1 |
| Sort ascending instead of descending | A3 |
| Stop stamping the summary on tiles | A3 |
| Take `decisions_desc` out of the owner-only sorts | A3 |
| Skip the drain before a playlist read | A4 |
| Stop stamping related shelves | A4 |
| Skip the drain before a `decisions:` read | A2 |
| Take `decisions` out of `OwnerOnly` | A2, A5 |
| Stop marking `to_decide` on the detail payload | A6, W4 |
| Mark `to_decide` on an undecided differing poster | A6 |
| Make `decisions_asc` sort descending | A7 |
| Take `size_desc` out of the owner-only sorts | A7 |
| Group a matching undecided row under To decide | W4 |

### 45.10 Standing gaps

- **The Film page has no automated test,** because its routes mount only with Films on at
  startup; QA item 3 covers it.
- **Performance:** nothing times Most to decide on the `-big` fixture. It is the same correlated
  count as the enriched sort, which §44 leaves the same way.

## 46. Studio hover card (F94, HOLODEX-653)

[Spec](specs/studio-hover-card.md) · [handoff](design/studio-hover-card-handoff.md) · sibling of the
F68 row in §4 (person hover card) and its §12 geometry rungs. No architecture doc: no technology fork.

The invariant behind every test below: **a studio card behaves exactly as a person card does, shows
only facts the studio has, and every studio image is drawn by one box.** F94 also moves F68's
trigger into a shared component, so F68's contract is re-proved, not assumed.

### 46.1 Risks, ranked by how quietly they would fail

1. **The lift breaks the person card.** Moving the trigger into `entity/EntityHoverChip` changes a
   timer, the focus handling or the single-open latch, and F68 regresses on a surface nobody
   re-hovers (P0-1).
2. **Two cards open at once,** because person and studio keep separate open latches (RD5).
3. **The card is clipped or breaks a row:** the table cell's `overflow: hidden` clips it, or wrapping
   the list row's link shrinks its `::after` stretch so the row stops navigating (P0-2, P0-5).
4. **A placeholder appears for a missing fact** ("0 films", an empty alias line) (P0-3).
5. **The logo box drifts:** a surface keeps a hand-rolled image, or the queue shows the icon where a
   logo exists (P0-6).

### 46.2 Go (`make test`, `internal/api`, `httptest` over the real repo)

| # | Case | Proves |
|---|---|---|
| A1 | **Shape.** `GET /api/v1/studios/{id}/card` returns `id`, `ref` = `studio:{id}`, `name`, `video_count`, `film_count`, `aliases`, `external_links`, `logo_url`, `icon_url`, `image_halo`; `display_name` only when a name decision stands; `Cache-Control` starts `private`. (`TestStudioCard`, `internal/api/studio_card_test.go`.) | P0-3, P0-7 |
| A2 | **Unknown or deleted studio → 404.** (`TestStudioCard`.) | P0-4 |
| A3 | **Sparse omits keys.** A studio with no aliases, links or images omits each key rather than nulling it; `film_count` is 0 with Films off. (`TestStudioCard_SparseOmitsKeys`.) | P0-3 |
| A4 | **Visitor = owner.** The same studio read with and without the owner token yields byte-identical JSON. | P0-7, RD9 |
| A5 | **Queue row carries the logo.** The completeness queue's studio rows include `logo_url` and the per-role `image_halo`, not only the icon. | P0-6 |

### 46.3 Frontend (`cd web && npm run test`)

| # | File | Case | Proves |
|---|---|---|---|
| W1 | `entity/hoverCard.test.ts` (moved from `person/personCard.test.ts`) | `placeCard`'s six F68 cases, unchanged, pinned to the OQ1 probe numbers; the lease cache: one flight per key, a failed flight is dropped so the next load retries, releasing the last waiter aborts. One cache serves both kinds without key collisions (`person:7` vs `studio:7`). | P0-2, P0-4, risk 1 |
| W2 | `entity/StudioHoverCard.svelte.test.ts` | Absent-segment rules: `film_count` 0 → no films segment and no Films link; no aliases → no line; four aliases → three shown; no links → no badges, Videos still there; `display_name` wins over `name`; `card` null → name only, empty slot, no link row. A wordmark-shaped logo still renders the name and the `img` has `alt=""`. **Provider chips are links:** an `external_links` entry with a `url` renders an `<a>` whose `href` is exactly that payload `url` (the server-built one, never rebuilt client-side), `target="_blank"`, `rel` containing `noopener`; an entry without a `url` renders a non-interactive `<span>` labelled "Known to {provider}". | P0-3, P0-4, RD2, RD4, risk 4 |
| W3 | `entity/StudioLogoBox.svelte.test.ts` | `size="sm"` renders the 24 px box classes, `md` the 48 px with the 192 px cap (`max-w-48`), `card` the 48 px with the 128 px cap (`max-w-32`), and the card mounts `size="card"` (spec RD11); logo → icon → monogram order at both sizes; plate only under the monogram; `decorative` forces `alt=""` even when the logo is a wordmark; without it the caption rule (`studioLogo.ts`) is unchanged. | P0-6, risk 5 |
| W4 | `entity/EntityHoverChip.svelte.test.ts` | With fake timers: nothing before 250 ms, open after; close after 150 ms of leave, re-entry cancels; focus on the link opens at once; opening a second chip of the **other** kind closes the first (one shared `openToken`); under a coarse-pointer `matchMedia` nothing mounts. If `web/` still has no component harness for this, W4 is the live `[agent]` pass below instead, as F68's was. | P0-1, RD5, risks 1–2 |

### 46.4 Geometry harness (§12)

- **Rungs `studio-card-no-page-overflow` and `studio-card-inside-gutter`** (built, HOLODEX-654),
  under a `studio-card-open` preparation on the right-most Studios list row at every width cell: no
  horizontal page scroll, ≥ 16 px right gutter. **They do not exercise `placeCard`'s clamp**, and
  the planned mutation could not hold: the card anchors to the row's left edge, and no studio trigger
  sits within 288 + 16 px of the viewport's right edge at any width cell, so a `placeCard` returning
  `shiftX: 0` still passes both (measured). What they guard is the card's own width and anchoring:
  dropping the card's width cap (`w-[600px]`, no `max-w`) fails both at the phone cell (measured).
  The clamp is proved by W1 and the F68 rungs, which still pass after the lift and fail under the
  `shiftX: 0` mutation (measured, risk 1).
- **The table cell:** with the card open from the Studios table view's name cell, the card is drawn
  whole, not clipped by the cell (the name column is `noClip`). Live check, done 2026-12-06 on the
  stress fixture. The harness's metrics read `getBoundingClientRect`, which a clipping ancestor does
  not change, so they cannot see a clip.

### 46.5 QA checklist

The handoff's [QA checklist](design/studio-hover-card-handoff.md#qa-checklist) (items 1–19) is the
live pass. In addition, re-run F68's live `[agent]` contract (§4 row) on one person surface after the
lift, because the shared trigger replaces the person chip's internals.

### 46.6 Requirement map

| Item | Tests |
|---|---|
| P0-1 Opens and closes like a person card | W4, QA 2–5, 13 |
| P0-2 Always on screen | W1, §46.4, QA 7, 11 |
| P0-3 Content | A1, A3, W2, QA 9–10, 18–19 |
| P0-4 Loading and failure | A2, W1, W2, QA 12 |
| P0-5 Surfaces | QA 6–8, 15 |
| P0-6 One logo box | A5, W3, QA 14–16 |
| P0-7 Public | A1, A4 |
| P0-8 Looks | QA 2 |

### 46.7 Standing gaps

- **The film page studio** mounts only with Films on at startup; it is QA item 5, not automated.
- **The card's wordmark cap (spec RD11)** needs real layout, so it is asserted live, not in jsdom:
  for a 12:1 logo the card's logo box measures ≤ 128 px wide (and the name ≥ 120 px), while the
  same studio's `StudioLinkCard` box measures 192 px. Handoff QA item 16.
- **A provider chip really opening the provider's page** is human QA item 19; W2 pins the link.

## 47. Why a tag shows 0, and deleting a tag by hand (HOLODEX-657)

[Spec](specs/tag-governance-and-video-enrichment.md) ("Why a tag shows 0", "Deleting a tag by hand") ·
[handoff](design/unused-tag-visibility-and-delete-handoff.md). No architecture doc: no technology fork.

The invariant: **the owner can see why a count leaves videos out, and a deleted tag is gone everywhere
and comes back only when the owner let it.** A visitor sees nothing new.

### 47.1 Risks, ranked by how quietly they would fail

1. **A visitor sees the hidden counts.** They come out of every tag read, so the owner gate is
   the API's, not the page's.
2. **A deleted tag comes back on the next scan** although the owner ticked "Also deny".
3. **A delete leaves debris:** a link, alias, category membership or a child still pointing at it.
4. **The counts are wrong:** a trashed missing video counted twice, or a watchable one counted.

### 47.2 Go (`make test`)

| # | Case | Proves |
|---|---|---|
| G1 | **Counts.** One watchable, one missing and one trashed video on a tag: detail and list read (1, 1, 1), and `file_tagged_count` is 3 (`TestTagHiddenCounts`, `internal/repo/tag_delete_test.go`). A watchable-only tag reads (0, 0) (`TestTagHiddenCounts_NoneForWatchableOnly`). | risk 4 |
| G2 | **Delete cleans up.** Links, aliases and category memberships are gone, the child drops to the top level, the name is not denied, and a second delete is `ErrNotFound` (`TestDeleteTag_RemovesLinksAndOwnerData`). | risk 3 |
| G3 | **Deny holds across a rescan.** With deny, re-upserting a file that carries the tag doesn't re-create it (`TestDeleteTag_DenyStopsRescanRecreating`); without deny it does, which is why the dialog's default exists (`TestDeleteTag_WithoutDenyRescanRecreates`). | risk 2 |
| G4 | **API.** The owner gets the counts on the detail and the list, and a visitor gets none of the three keys (`TestTagHiddenCountsOwnerOnly`, `internal/api/tag_delete_test.go`). `DELETE /tags/{id}` is 401 without the token, 404 for an unknown id and 204 on success, and `?deny=1` deny-lists the name (`TestTagDeleteEndpoint`). | risks 1–2 |

### 47.3 Frontend (`cd web && npm run test`)

| # | File | Case |
|---|---|---|
| W1 | `format.test.ts` | `hiddenReason`: empty with nothing hidden; "N missing" (warn) before "N in trash" (muted), each only when non-zero. |

### 47.4 Mutation checks (run 2026-12-06, each caught)

- `clearTagOwnerCounts` emptied → G4 fails on the visitor detail and list.
- The deny step skipped → G3 and G4 fail.

### 47.5 QA (live, stress fixture, 2026-12-06)

`[agent]`: chips, Table and tag page show "0 · 1 missing", "45 · 1 missing · 1 in trash" with
"missing" in `--warn`; Owner view off shows today's counts; the ⋯ menu's "Delete tag…" sits below a
divider in warn; the dialog ticks "Also deny" for a file-carried tag; delete from `/tags` removes the
row and deny-lists the name; delete from the tag page with deny unticked lands on `/tags` and leaves
the name undenied. `[human]`: run the production backlog (34 missing-file tags) through it once.

### 47.6 Standing gaps

- **No component test for `TagDeleteDialog`.** Its copy and default are QA'd live; the default rests on
  `file_tagged_count`, which G1 pins.

## 48. Missing videos go to Trash on their own (F95, HOLODEX-522)

[Spec](specs/missing-videos-to-trash.md) ·
[architecture](architecture/media-ingest.md#missing-videos-stamped-by-the-scanner-trashed-by-the-purge-pass) ·
[handoff](design/missing-videos-handoff.md). This extends §26 (F79's move recognition, which
decides what counts as "found again") and F24's Trash and purge.

The invariant behind every test below: **a video leaves the library on its own only when Holodex
has positively seen its file gone for the whole set time, it carries none of the owner's work, and
no file is ever deleted on the way out.** Every failure mode that matters is quiet: rows vanish
with nothing on screen to say so.

### 48.1 Risks, ranked by how quietly they would fail

1. **A present file's video goes to Trash.** Possible causes: a folder the scan couldn't read, a
   transient stat error, or a reactivation path that forgets to clear the clock, so an old stamp
   outlives the return (P0-1, P0-3).
2. **Purge deletes a file** for a video trashed because it was missing, for example when a file has
   reappeared at its path while it sat in Trash (P0-8).
3. **The owner's work is trashed.** The held-back predicate misses a work family, or the trash
   step and the Trash page's held-back list disagree (P0-4).
4. **The clock is wrong.** It is unset, so the cleanup never runs; or it is backdated by the
   migration, so 3,500 rows go to Trash on upgrade day instead of 30 days later; or it isn't
   re-stamped on restore (P0-1, P0-5, P0-7).
5. **The setting misbehaves.** 0 doesn't disable the step; a lowered value never takes effect; a
   negative or non-integer value is accepted (P0-2).
6. **The Trash page misleads:** a wrong "go to Trash on" count or date, a `Missing` chip on an
   owner-deleted row, or disk-delete copy on a missing row (P0-6, P0-7).

### 48.2 Fixtures

- **Repo and scanner:** the real SQLite repo plus a `t.TempDir()` media root, as §26 does. A
  "missing" row is made by deleting its file and running a pass. The clock is moved by the injected
  `now` the trash step takes, never by sleeping.
- **An unreadable subdirectory:** `os.Chmod(dir, 0)` on Unix. Windows can't make a directory
  unreadable this way, so the test is `//go:build !windows`, and a walker unit test with an
  injected `ReadDir` error covers the rule on every OS.
- **Owner work:** one fixture video per family: a `metadata_curation` row, a
  `field_source_decisions` row, a `playlist_videos` row, a `film_videos` row. A provider-only video
  (`entity_enrichment` only) is the negative.
- **Purge:** the real repo with `RemoveFiles: true`, and a real temp file recreated at the trashed
  row's old path, to prove it survives.

### 48.3 Repo and migration (`make test`, real SQLite)

| # | Case | Proves |
|---|---|---|
| R1 | **Migration 0080** (the next free number at build time). Up adds `missing_since` and stamps the migration time on every `active = 0 AND deleted_at IS NULL` row only: active rows and trashed rows stay NULL. Down drops the column. The previous migration's test pins its own version. | P0-5 (risk 4) |
| R2 | **`DeactivateExcept` stamps** `missing_since = now` on exactly the rows it flips, and leaves an already-missing row's older stamp alone (no re-stamp on every pass). | P0-1 (risk 4) |
| R3 | **Every reactivation path clears the stamp:** the fast-path reactivate, `UpsertVideo`, `RepointVideo`, the fold survivor. This is one table-driven test, with one row per path. The schema-walking guard from §26 is extended so a new path that sets `active = 1` without clearing fails. | P0-1 (risk 1) |
| R4 | **Unreadable directories are spared.** `DeactivateExcept` given a set of unreadable dirs leaves rows under them `active = 1` with no stamp, including nested paths and a sibling directory whose name shares the prefix (`/a/b` must not spare `/a/bc/x.mp4`). | P0-3 (risk 1) |
| R5 | **The owner-work predicate.** Each of the four families holds a row back; provider data alone doesn't; a row with work in a family that later empties is released. The trash-candidates query and the held-back list query return complementary sets over the same fixture: one shared predicate, asserted by set equality. | P0-4 (risk 3) |
| R6 | **Candidates.** Only rows that are `active = 0`, not deleted, and stamped at or before `now - days` are candidates. One second short isn't; trashed rows and active rows never are. | P0-2 |
| R7 | **Restore re-stamps.** Restoring an `active = 0` trashed row clears `deleted_at` and sets `missing_since = now`. Restoring an owner-trashed `active = 1` row leaves `missing_since` NULL. | P0-7 (risk 4) |

### 48.4 Scanner (`make test`, temp media root over the real repo)

| # | Case | Proves |
|---|---|---|
| S1 | Delete a file, then scan: the row is missing and stamped. Put it back, then scan: active, no stamp. Move it to a new path F79 matches: active, no stamp. | P0-1 |
| S2 | **Unreadable subdirectory** (`!windows`). Make a subdirectory unreadable, then scan: its rows stay active and unstamped, the pass records an error, and files elsewhere are scanned normally. | P0-3 (risk 1) |
| S3 | **Walker unit, every OS.** An injected `ReadDir` error at depth > 0 adds the directory to the pass's unreadable set; at depth 0 it fails the pass, as today. | P0-3 |
| S4 | **Empty walk** still deactivates nothing and stamps nothing (existing guard, re-asserted with the new column). | P0-3 |

### 48.5 Purge pass (`make test`, `internal/purge`)

| # | Case | Proves |
|---|---|---|
| P1 | **The trash step through the real repo.** Rows past the limit with no work go to Trash, ones with work and rows short of the limit don't, and the job row's `detail` reads "N missing videos sent to Trash; M held back", empty when both are 0. | P0-2, P0-4, P0-9 |
| P2 | **The stat guard.** A candidate whose path now exists is not trashed. A candidate whose `os.Stat` returns an error other than `ErrNotExist` (injected `statFn`) is not trashed and is retried the next tick. | P0-3 (risk 1) |
| P3 | **Setting.** 0 trashes nothing and lists nothing as held back. Lowering 30 → 5 trashes a 10-day row on the next sweep. Raising the value never restores anything. | P0-2 (risk 5) |
| P4 | **Purge never unlinks an `active = 0` row's path.** A trashed missing row whose old path now holds a real file is purged: the row is gone, and the file is still there with the same bytes. Check it with `RemoveFiles` both true and false, by the sweep and by purge-now. An owner-trashed `active = 1` row's file is still removed (F24 unchanged). | P0-8 (risk 2) |
| P5 | **Order in one sweep.** A row trashed by this sweep's trash step is not purged by the same sweep's expiry step: its `deleted_at` is now, inside the grace period. | P0-2 |

### 48.6 API and settings (`internal/api`, `httptest` over the real repo)

| # | Case | Proves |
|---|---|---|
| A1 | **The settings key.** `missing_trash_after_days` round-trips (write, restart, effective); defaults to 30 with no row; refuses -1, `"x"` and `1.5`; is owner-only (a visitor or a missing token gets `401`). | P0-2 (risk 5) |
| A2 | **The Trash read** carries `missing: true` and the days missing on `active = 0` rows only, plus the rule summary: setting, count due at the next check, and its date. A visitor gets `401`, as today. | P0-6, P0-7 (risk 6) |
| A3 | **The held-back list** returns exactly R5's held set, with each row's work summary (fields, playlist count, film link), paged. It's empty with the rule at 0. It's owner-only. | P0-4, P0-6 |
| A4 | **Send to Trash** on a held-back video is the existing owner soft-delete. The video leaves the held-back list and appears in Trash marked missing. | P0-6 |

### 48.7 Frontend (`cd web && npm run test`)

| # | File | Case | Proves |
|---|---|---|---|
| W1 | `owner/trash` page test | The rule panel renders the setting and the next-check sentence in all four copy states (some due, counting down, none missing, off). Save is enabled only when the value is dirty. A Save error lands in the warn banner. | P0-6 (risk 6) |
| W2 | same | Held back is hidden at count 0 or with the rule off. A row shows "missing {d} days · {carries}". Send to Trash opens the confirm dialog with the handoff's copy and the grace period read from the API. | P0-4, P0-6 |
| W3 | same | A missing Trash row has the dashed `Missing` chip and "the file isn't touched", and its Delete permanently dialog shows no path. An owner-deleted row shows neither. | P0-7, P0-8 (risk 6) |
| W4 | `format` unit | The day-count wording: `missing today`, `missing 1 day`, `missing 46 days`. | P0-7 |

### 48.8 QA checklist (`[smoke]` / `[agent]` / `[human]`)

On the stress fixture (`backend-stress` + `web`, Cinémathèque), signed in as the owner. Make a few
videos missing by moving their files out of the media root, then rescan. Backdate their clocks with
the backend stopped (`UPDATE videos SET missing_since = datetime('now','-40 days') WHERE id IN (…)`
on the stress data dir only). Give one of them a manual title. Run the handoff's
[QA checklist](design/missing-videos-handoff.md#cinémathèque-qa-checklist) as well.

1. `[smoke]` `/owner/trash` loads with the rule panel; the next-check line names the backdated count.
2. `[agent]` Wait for one purge tick, or restart: the work-free missing videos are in Trash with the
   `Missing` chip, and the manually titled one is under Held back.
3. `[agent]` Put one trashed missing video's file back at its path, then Delete permanently: the
   row is gone and the file is still on disk.
4. `[agent]` Restore a still-missing video: it leaves Trash, and the rule panel's counting-down
   count includes it again.
5. `[agent]` `chmod 000` a subfolder (WSL or Docker) and rescan: its videos stay visible, and the
   scan records an error.
6. `[human]` **After deploy, on production** (read-only probe, counts only): the missing count is
   unchanged and the clock is stamped on all ~3,532 rows. 30 days later, missing ≈ held back
   (~11) plus whatever went missing in between. After the orphan grace period, the 0-count tags
   held only by missing videos (34 on 2026-12-06) are gone.

### 48.9 Requirement map

| Item | Tests |
|---|---|
| P0-1 Missing since | R2, R3, S1 |
| P0-2 Trash after the set time | R6, P1, P3, P5, A1 |
| P0-3 Never on doubt | R4, S2, S3, S4, P2, QA 5 |
| P0-4 Held back | R5, P1, A3, W2, QA 2 |
| P0-5 Clock from the upgrade | R1, QA 6 |
| P0-6 Trash page | A2, A3, A4, W1, W2, QA 1 |
| P0-7 Why it's in Trash; restore | R7, A2, W3, W4, QA 4 |
| P0-8 Purge never touches disk | P4, W3, QA 3 |
| P0-9 Activity record | P1 |

### 48.10 Mutation checks (run once the code exists)

| Mutation | Must fail |
|---|---|
| Drop the stamp from `DeactivateExcept` | R2, S1 |
| Re-stamp on every pass (overwrite instead of `COALESCE`) | R2 |
| Forget to clear the stamp in `RepointVideo` (one path) | R3, S1 |
| Spare by string prefix without a separator | R4 |
| Drop `film_videos` from the owner-work predicate | R5, P1 |
| Treat any `os.Stat` error as gone | P2 |
| Remove the `active = 0` check from `purgeItem` | P4 |
| Backdate the migration's stamp to the epoch | R1 |
| Accept a negative setting | A1 |
| Run the expiry step before the trash step's rows settle (grace ignored) | P5 |

### 48.11 Standing gaps

- **An unplugged secondary drive** looks the same as deleted files. That's a spec trade-off (P0-3),
  not a test gap: no test can tell them apart, and the defaults' 37 days are the defence.
- **Windows can't make a directory unreadable**, so S2 runs only in Linux CI. S3 holds the rule on
  every OS.
- **Performance:** the trash step is one indexed range scan plus one `os.Stat` per candidate. The
  first run after the upgrade stats about 3,500 paths once. Nothing times it; the purge interval
  (1h) dwarfs it.

## 49. Edit and remove a video's part and edition (HOLODEX-659)

[Spec](specs/media-parts.md) (RD8a; edition: [entity-identity-card.md](specs/entity-identity-card.md)
RD6) · [handoff](design/part-edition-edit-remove-handoff.md). No architecture doc: no technology fork
(part joins the existing clear allowlist).

The invariant: **a removed part or edition stays removed and leaves no tag in the file, and only an
explicit clear removes one.**

### 49.1 Risks, ranked by how quietly they would fail

1. **The file keeps the part after a "successful" write.** Matroska's `PART_NUMBER` didn't pass the
   delete-name check, and ffmpeg reads it as its `track` key, so a delete by name copied it straight
   through. Both were real, and both were found by the delete proof below.
2. **A removed value comes back** on a re-scan or from the filename marker.
3. **Remove leaks** onto another row (studio has its own remove, and other fields can't be cleared).
4. **The header edit drifts from "+ Set"**: an unchanged Enter that saves, or an emptied input that
   saves a blank instead of clearing.

### 49.2 Go (`make test`, `make test-image`)

| # | Case | Proves |
|---|---|---|
| G1 | **Delete proof.** A Holodex-written part is deleted on MP4 (exiftool), Matroska via mkvpropedit and Matroska via ffmpeg, Title is untouched, and no placeholder reaches the file (`TestPartClear_RealFiles`, `internal/writeback/part_clear_integration_test.go`, run under `make test-image`). | risk 1 |
| G2 | **Delete names.** Matroska clears `PART_NUMBER`, `PartNumber`, `DiskNumber`; MP4 clears `DiskNumber`, `PartNumber`; an underscore opens nothing else (`_all`, `PART_*`, a foreign name) (`TestClearTagNames_Part`). | risk 1 |
| G3 | **API lifecycle.** A part clear is 204 and stores a standing empty decision with write target `PART_NUMBER`; a re-scan keeps it removed; the writeback request enqueues three deletes and no value (`TestPartClear_Lifecycle`, `internal/api/part_clear_test.go`). | risks 1–2 |
| G4 | `TestPartRoundTrip_BothContainers` still passes: the ffmpeg `track` mapping doesn't change a part write. | risk 1 |

### 49.3 Frontend (`cd web && npm run test`)

| # | File | Case |
|---|---|---|
| W1 | `partEditionNone.test.ts` | Remove is offered on edition and part only, last in the row (after Custom, a saved manual value included); a row already removed opens on Remove; a staged Remove writes `{field, clear: true}` and needs a clear decision unless one stands; against a file with no part it saves the decision only; on a field without None it's no clear. |
| W2 | `studioClear.test.ts` | Unchanged: studio still seeds a clear onto the blank Custom and offers no Remove. |

### 49.4 Mutation checks (run 2026-12-08, each caught)

- `part` dropped from the allowlist → G3 fails.
- The ffmpeg `part_number` → `track` mapping removed → G1 fails on Matroska/ffmpeg.
- The underscore dropped from the delete-name pattern → G2 fails.
- Remove's `needsDecision` branch removed → W1 fails.

### 49.5 QA (live, stress fixture, 2026-12-08)

`[agent]`: "+ Set edition" then click the pill → the input opens prefilled, and an edit saves; the
part pill's × removes it, the server holds a standing clear, and focus lands on "+ Set part"; the
writeback dialog opens Part on Remove with "Removes the Part tag from the file.", and Edition offers
Remove after Custom; with Owner view off the pill is plain text with no buttons. The fixture has no
media files, so the write itself fails there; G1 covers it. `[human]`: remove a part and an edition
on a real MKV and MP4, write, and re-scan.

### 49.6 Standing gaps

- **No component test for the header pill.** Its states are QA'd live; the decision calls it makes
  are pinned by G3 and by studio's clear tests.

## 50. Write and remove a video's collection (HOLODEX-660)

[Spec](specs/films-entity.md) (P0-7, HOLODEX-660 amendment) ·
[handoff](design/part-edition-edit-remove-handoff.md) §2a. No architecture doc: no technology fork
(collection joins the existing tag table and clear allowlist).

The invariant: **a collection Holodex writes reads back as the same value, a removed collection
leaves no tag in the file, and the dialog never offers to remove a value the video's film
supplies.**

### 50.1 Risks, ranked by how quietly they would fail

1. **The write lands somewhere the scanner doesn't read**, so the row never reaches `=` and the
   owner re-writes forever.
2. **The file keeps the collection after a "successful" delete**, on one writer but not another.
3. **A removal is silently undone by the film**: the film default resolving over a standing clear.
4. **Remove shows on a film-supplied row**, inviting a removal the film will contradict.

### 50.2 Go (`make test`, `make test-image`)

| # | Case | Proves |
|---|---|---|
| G1 | **Write and delete proof.** A collection written through each backend reads back as `Album` = the value; clearing it leaves no Album, Title untouched, no placeholder — MP4 (exiftool), Matroska via mkvpropedit, Matroska via ffmpeg (`TestCollectionClear_RealFiles`, `internal/writeback/collection_clear_integration_test.go`; run under `make test-image` 2026-12-08, all three backends). | risks 1–2 |
| G2 | **Delete names.** Every written container clears `Album` and the mapping's `Collection`, bare; a tag outside the field doesn't pass (`TestClearTagNames_Collection`). | risk 2 |
| G3 | **API lifecycle.** An MP4 collection carries write target `QuickTime:Album`; a clear is 204 and stores a standing empty decision; a re-scan keeps it removed; the writeback enqueues deletes of `Album`, `Collection` and no value (`TestCollectionClear_Lifecycle`, `internal/api/collection_clear_test.go`). | risks 1–2 |
| G4 | **A removal beats the film.** On a film-attached video the film decides by default; a clear empties the field and keeps the film candidate; re-picking the film restores it (`TestCollectionClear_BeatsAttachedFilm`). | risk 3 |

### 50.3 Frontend (`cd web && npm run test`)

| # | File | Case |
|---|---|---|
| W1 | `partEditionNone.test.ts` | Collection offers Remove for a file or manual value, not while a film decides (default or standing pick), and a cleared collection opens on Remove. |

### 50.4 Mutation checks (run 2026-12-08, each caught)

- `collection` dropped from the allowlist → G3 fails.
- The MP4 write target dropped → G3 fails; the Matroska write target dropped → G2 fails.
- The film exclusion dropped, or collection dropped from the Remove rows → W1 fails.

### 50.5 QA (live, stress fixture, 2026-12-08)

`[agent]`: a sole-film video (9012) opens the dialog with the Film row's film chip picked and no
Remove; after an API clear the row leads the dialog, opens on Remove, and shows `→ QuickTime:Album`;
deleting the decision restores the film default. The fixture files carry no Album and no media, so
the write itself fails there; G1 covers it. `[human]`: on a real MKV and MP4, write a collection,
re-scan, then remove it and re-scan.

## 51. Enrichment picker: search by ID, and search on Enter (F96, HOLODEX-666, HOLODEX-667, HOLODEX-669, HOLODEX-671, HOLODEX-672)

Spec: [enrich-picker-id-search.md](specs/enrich-picker-id-search.md). Handoff:
[enrich-picker-id-search-handoff.md](design/enrich-picker-id-search-handoff.md).

### 51.1 Risks

1. A seeded or swept query that happens to look like an ID is read as one, so "1917" opens on the wrong film (RD1).
2. A typed ID still spends a text search, or the text query rides along with it (RD3).
3. A pasted link is misread, for example the slug kept or another site's link accepted.
4. Enter applies a stale list instead of searching the edited text (RD4).
5. Typing still sends requests.
6. A typed ID reaches the provider without its text, so a provider that finds records from the query finds nothing (RD6).
7. Opening a picker still searches, spending provider requests nobody asked for (RD7).
8. The Search button and Enter disagree, or the button applies a match (RD8).

### 51.2 Backend (`go test ./...`)

| # | Test | Covers |
|---|---|---|
| I1 | `TestParseIDQuery` (`internal/enrich/idquery_test.go`). Table: `ns:value` for a declared namespace in any case, an undeclared namespace refused, a bare number to the first namespace, no namespaces refused, `tt…` or `nm…` to imdb only when declared, a TMDB link with slug, an IMDb link with query string and no `www`, another host refused, plain text refused, spaces refused. | risk 3 |
| I2 | `TestResolve_ParseIDQuery` (`internal/enrich`, fake provider). With the flag on, a typed `603` reaches the provider as `query: "tmdb:603"` and `external_ids: ["tmdb:603"]` (HOLODEX-672), and `searched` reports the ID. With the flag off, the same text goes out as a query. | risks 1–2, 6 |
| I3 | `TestEnrichVideoResolve_TypedID` (`internal/api`). A typed `603` is looked up by ID. The seeded query is never read as an ID, even when it is all digits. | risk 1 |
| I4 | `TestResolveMovie_UnknownTMDBID` (`providers/tmdb`). A 404 from the details call gives no candidates, not an error. | P0-4 |
| I5 | `TestEnrichEntityResolve_TypedID` (`internal/api`, HOLODEX-667). For a person, a studio and a film, a typed `603` reaches the provider as `external_ids: ["tmdb:603"]` with `tmdb:603` as the query (HOLODEX-672), and the response carries `searched`. Text equal to the entity's own name is searched as words, even when the name is all digits. | risk 1, P0-3 |
| I6 | `TestTMDBResolve_UnknownPersonAndCompanyID` (`providers/tmdb`, HOLODEX-667). An unknown `tmdb:` person or company id gives no candidates, not an error. | P0-4 |
| I7 | `TestServiceResolve_ParseIDQuery` (`internal/enrich`, HOLODEX-671). The looked-up ID goes out with no `fields` or `filename`. When the provider returns the exact ID among others, only the exact one comes back; with no exact hit, every candidate stays. | P0-2 |
| I8 | `TestEnrichVideoResolve_QueueTitleNotID` (`internal/api`, HOLODEX-669). A video titled `1917`, opened from the review queue, searches `1917` as words even though its provider pattern renders more; typed `603` on it is still `tmdb:603`. | RD1 |
| I9 | `TestTMDBResolve_TypedIDNeverSearched` (`providers/tmdb`, HOLODEX-672). For a video, a person and a studio, an unknown ID sent as both query and external ID (query in another letter case) gives no candidates and makes no search request. | P0-4, RD6 |

### 51.3 Frontend (`cd web && npm run test`)

| # | File | Case |
|---|---|---|
| W1 | `enrichPickerEnter.test.ts` (`#lib/enrichPickerEnter.ts`) | Enter searches when the text differs from the last searched text; it applies when they match; it does nothing for one non-digit character; a single digit is searchable. The Search button (`searchButtonEnabled`, HOLODEX-673) is enabled exactly where Enter searches, disabled where Enter applies, while a search runs and under two characters, and enabled for a dismissed provider with searchable text (risk 8, RD8). |

### 51.4 Mutation checks (run 2026-12-16, each caught)

- The handler always sets the ID flag (seeded text read as an ID) → I3 fails.
- The text query left on the wire beside the ID → I2 fails.
- The sidecar returns its 404 instead of no candidates → I4 fails.
- HOLODEX-667: the entity's own name read as an ID too → I5 fails.
- HOLODEX-671: the exact-ID filter removed, or the video hints kept beside the ID → I7 fails.
- HOLODEX-669: the video handler without its own-title check → I8 fails.
- HOLODEX-672 (run 2026-12-17): the query dropped from the ID hint again → I2 fails; the sidecar's
  query-is-the-ID guard removed → I9 fails. RD7, no search on open, has no unit test (no component
  harness): §51.5 covers it.

### 51.5 QA

`[agent]` done 2026-12-16 on `backend-stress` + `enrich-stub` (video 9146, Re-match… on `alpha`):
the placeholder reads "by name or ID"; typing `603` sent no request and showed "Press Enter to search
alpha."; Enter sent exactly one; the caption read "Searched alpha:603". HOLODEX-667, done the same day
on studio 20406 with `twins`: the placeholder read "by name or ID", typing sent nothing, Enter sent
one, and the caption read "Searched twins:603". The person and film pickers share the component, and
I5 covers their handlers. The stub ignores
`external_ids`, so the lookup itself is covered by I2–I4. Still to do, `[agent]`: on a stress-fixture video with the TMDB sidecar, open "Match…". Typing sends no `/resolve`
(network log). Enter sends one. `603` lists one strong match with "Searched tmdb:603". A pasted TMDB
link does the same. An unknown ID shows "No matches". Enter on the listed result applies it.
`[human]`: match a real film by pasting its TMDB link.

HOLODEX-672, `[agent]`: on a video's details page and on a review-queue row, opening the picker sends
no `/resolve` (network log) and the status line reads "Press Enter to search {provider}."; Enter on
the opening text sends one, with the video's details; typing `603` and Enter sends one whose hint
carries `query` and `external_ids` both `{provider}:603`. `[human]`: in production, `<provider>:<id>`
and a bare `<id>` each find their record.

## 52. Line breaks in long-text fields (HOLODEX-668)

Spec: [metadata-curation.md](specs/metadata-curation.md) F30.6d. Architecture:
[metadata-providers.md](architecture/metadata-providers.md), "Unit separator between stored multi-values".

### 52.1 Risks, ranked by how quietly they would fail

1. A multi-line summary is stored and read back as several values, so it shows as one value or is
   written to the file as "a, b".
2. The anti-spoofing rule weakens: a name, title or id keeps a line break.
3. The migration mixes up old separators and real line breaks, so a multi-value field merges into
   one value or an old undo snapshot of a summary splits.
4. The page shows a line break as a space, or the template's indentation shows as a blank first line.
5. The separator character reaches a file.

### 52.2 Go (`make test`; the integration test needs `-tags integration`)

| # | Test | Covers |
|---|---|---|
| L1 | `TestSanitizeFieldValue` (`internal/enrich/enrich_test.go`). `overview`, `bio` and `description` keep `\n`; `\r\n` and a lone `\r` become `\n`; tabs, other control characters and the unit separator go; `title`, `actors` and an unnamed field collapse to a space; provider fields go through the same rule. | risks 2, 5 |
| L2 | `TestEnrichmentMultiValueSeparator` (`internal/repo`). A multi-line overview reads back as one value; `actors` still splits into two. | risk 1 |
| L3 | `TestMigration0082MultiValueUnitSeparator` (`internal/db`). Up: enrichment and audit newlines become the separator, a snapshot of `actors` converts, a snapshot of `overview` keeps its line break. Down: separators become newlines again, and a line break stored after the up becomes a space. | risk 3 |
| L4 | `TestDecisionAPI_OverviewReplaceField` (`internal/api`). A manual overview with `\r\n\r\n` resolves to one value with `\n\n`; a manual title with `\n` resolves with a space. | risks 1–2 |
| L6 | `TestChangeSigIgnoresSeparatorMigration` (`internal/repo`). Rewriting a stored row from newline-joined to separator-joined leaves the video's fingerprint and changed_at alone, so the upgrade doesn't reorder the Updated sort. | risk 3 |
| L5 | `TestOverviewRoundTrip_KeepsLineBreaks` (`internal/writeback`, integration). A three-line overview written to MKV and MP4 reads back unchanged through the snapshot read. | risks 1, 5 |

### 52.3 Frontend (`cd web && npm run test`)

| # | File | Case |
|---|---|---|
| W1 | `ExpandableText.svelte.test.ts` | The text renders with its `\n\n` intact and no extra line, and the paragraph carries `whitespace-pre-line`. |

### 52.4 Mutation checks (run 2026-12-16, each caught)

- `MultiValueSep` set back to `"\n"` → L2 fails.
- `isLongText` always false → L1 fails.
- The change fingerprint hashes the raw value, so migration 0082 moves every multi-value video's
  changed_at → L6 fails.

### 52.5 QA

`[agent]` done 2026-12-16 on `backend-stress-open-9600` + `web-9600` (video 9146): a manual overview
with `\r\n\r\n` and `\n` shows as three lines with a blank line between the first two (computed
`white-space: pre-line`, four line-heights tall), and the Edit Overview modal's Custom box opens with
the same lines. `[human]`: on a real library, write a multi-line summary to a file, then rescan, then
undo the write; each step keeps the paragraphs.

### 52.6 Standing gaps

- An operator mapping that sets `display: long_text` on its own field still collapses line breaks:
  the rule follows the registry's long-text fields only (HOLODEX-670).
