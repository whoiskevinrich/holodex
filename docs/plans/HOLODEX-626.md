---
# Flightplan worklog — one epic, one worklog, one definition of done.
# Copy to <worklog.dir>/<KEY>.md (SessionStart scaffolds this automatically if missing).
# Schema + design: see the Flightplan plugin's own README and ADR-001 (in the plugin repo).
key: HOLODEX-626                 # the tracker key; must match the branch key regex
status: in-progress                 # DERIVED from the Gates below — nothing settled is todo, some movement
                             # is in-progress, all settled with a release_note is in-review. Only
                             # `done` and `released` are read from here (a merge and a release are
                             # facts the checklist can't see). Any other value is ignored, so this
                             # field cannot drift. If the status looks wrong, a gate is wrong.
profile: full                # the gate posture (see flightplan.yaml `postures:`). Which gates this
                             # epic HAS — a judgment, so no hook sets it. SessionStart prompts every
                             # session until it does, and the Gates rows below are matched to it.
depends-on: [HOLODEX-619]               # [KEY-…] cross-epic deps that must land first
release_note: Owners can now filter and sort videos, people and studios by provider link, by whether a field has a value, and by how much providers contributed, which replaces the Completeness score and ring.
                             # Release-Note: git trailer → release notes. An epic can't close with all
                             # gates [x] but this empty.
approved:
  design:
    on: 2026-12-04
    at: a09ee1b1
# approved:                  # the owner's sign-offs on `approve: true` gates (ADR-007). [x] means the
#   design:                  # artifact is committed; THIS means the owner looked and said yes. Written
#     on: 2026-09-20         # only by /implement (which asks) or /handoff (for a yes given this session);
#     at: 3f2a9c1            # `at` is the commit the yes was given against — change the artifact after it
                             # and the sign-off is stale: re-confirmed with the diff, never revoked.
---

# HOLODEX-626 · Filter and sort on provider links and field values (F90)

Done means the owner can ask which videos, people and studios are linked to a provider, which have or
lack a field's value, and how much providers contributed, with the Completeness score and ring gone.

**Design package:** [spec F90](../specs/provider-and-field-filters.md) · architecture: [field-resolution.md](../architecture/field-resolution.md#field-presence-and-provider-contribution-are-cached-in-entity_field_state-for-all-three-entity-types) · handoff: [provider-and-field-filters-handoff.md](../design/provider-and-field-filters-handoff.md) · testing-strategy: [§44](../testing-strategy.md#44-provider-link-and-field-filters-the-enriched-count-the-score-retired-f90-holodex-626)

## Gates — definition of done

<!-- These rows are GENERATED at scaffold time from flightplan.yaml `gates:`, filtered to the
     `postures:` default; an empty roster leaves no rows at all, and status then comes from the
     release note alone. The rows below are only the unscaffolded template's. Once `profile:` is set,
     match them to that posture, adding rows as well as removing them. States: [ ] not started · [/] in progress · [~] deliberately
     skipped · [x] done. [~] and [x] both count as SETTLED — an epic can reach a full count with a
     documented skip (ADR-004). PostToolUse(Skill) flips a gate to [/] when its skill runs; ONLY
     /handoff writes [~] or [x]. -->

- [x] spec `write-spec` → `docs/specs/**` — F90 written; F55, F73 and F87 point to it
- [x] architecture `architecture` → `docs/architecture/**` — `entity_field_state` cache and declared-provider `matched` in field-resolution.md
- [x] design `design-handoff` → `docs/design/**` — provider-and-field-filters-handoff.md + two SVGs; owner picked option A and a Studios Table view; signed off, re-confirmed 2026-12-03; pinned to the squash commit a2cc306f, where the design files are identical
- [x] backend → `{cmd,internal,providers}/**` — `matched` counts only declared providers; `entity_field_state` (0076) is drained for all three types; `has:` works on Media; People and Studios take `link`, `has`, `missing`; Most/Least enriched sorts and an owner-only `enriched` count on every list item; the score is retired (0077 drops `entity_completeness`, completeness sorts read as the default)
- [x] frontend → `web/src/**` — Filters panel (Provider link, add-a-field Has/Missing) on Media, People and Studios; Linked and "Label: has|missing" chips; Most/Least enriched sorts; Enriched column and a Studios Table view; the ring removed. `CompletenessPanel` is the field list behind Show fields / Hide fields. Browser-checked on the stress fixture
- [x] testing `testing-strategy` — every §44 row is green and mutation-checked (R1–R8, A1–A11, Q1–Q3, W1–W5) and the `people-filter-back` nav scenario passes; `make test`, `npm run check` and `npm run test` green 2026-12-03 on the merged tree. Owner compared the build with both signed-off mockups (/handoff §3d) and said it matches
- [x] security `security-review` — rules SEC-12 to SEC-15 in security-perimeter.md; the built-code review (2026-12-03, through d46e71e4) found no vulnerability, MCP HTTP drain path included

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

1. [ ] [backend] F90 has 0076 and 0077 (renumbered after HOLODEX-638 took 0075); the next is 0078. Re-check against origin/main before adding one — `internal/db/migrations/`

## Session log — append-only (cap: last 8 sessions; older → archive/)

<!-- One entry per session, newest at the top. PostToolUse(Skill) creates the entry + appends the
     `- skills:` line mechanically; /handoff writes the `- handoff:` sentence the next SessionStart
     banner echoes. Shape:
### 2026-07-10 · what happened this session
- skills: write-spec, architecture
- handoff: the sentence the next session should wake up to
-->

### 2026-12-04 · F55 untangled from the poster view
- skills: handoff
- Owner's call: keep F55 as its own spec (only P0-4 is a filter) rather than fold it into a sort-and-filter spec. People poster view (HOLODEX-255) renumbered F55 → F93 across its spec, handoff, list-views, testing-strategy and five code comments. F90's spec now points to F55's Missing field filter and says how it differs from Missing.
- The F93 renumber touched two design handoffs (four number-only lines); the owner re-confirmed the design sign-off at 83d28d79, re-pinned to #613's squash a09ee1b1 (design files identical) so it names a commit on main.
- The guard still refused the F55 retitle: 312 old branches carried the pre-F93 poster view. On the owner's call it was fixed first (#614, 7934f4ea: a branch claims only specs whose heading it changed), then the F55 spec retitled "Metadata gaps — the owner's queue, field list and missing-field filter (F55)".
- handoff: F90 is fully closed out: F55 has one owner and its new title, the poster view is F93; only the migration-number reminder is left in Up next.

### 2026-12-03 · the rest of §43 (R1, R2, R5–R7, A2, A4, A5, A7, nav)
- skills: code-review, handoff
- R2 `TestFieldStateFreshAfterEachWrite` (13 write paths through the real routes) found that `/media/ids` and smart playlists under an enriched sort read the cache undrained; fixed in `drainForFilter` (aa96830c). New: R1 page oracle, R5 distinct-field count and paging, R6 boot fill from 0075, R7 reads during a stuck boot drain, A2/A4/A5/A7 at API and MCP, the `people-filter-back` nav scenario (and the owner-only sort scenario moved off retired `completeness_asc`). Every new test mutation-checked; §43 rows updated. The pre-existing `missing_facet` half of the same drain gap → HOLODEX-649
- Merged origin/main (6 commits, F92 Title Case among them): main's F92 took §43, so on the owner's yes F90's testing strategy is now §44 (heading, sub-sections, the test comments and the worklog link); migrations unchanged (0076, 0077)
- Owner compared the build with both signed-off mockups (Filters panel; lists, Studios Table, ring gone) and said it matches; re-confirmed the design sign-off at c494fa78 (the delta was only F92 and duplicates design files from main); testing ticked
- handoff: Every gate is settled and main is merged in; #589 is ready for review — next is the merge, then Up next 1–4 (F55 rename, close HOLODEX-628, pin the squash commit in the architecture docs).

### 2026-12-03 · §43 A6 and R8 tests
- skills: code-review
- A6 `TestHasKeepsAPlaylistPrivate`: has: refused on a public create, on making public and on a public query edit; a frozen snapshot publishes (the enriched-sort half was already in TestSmartPlaylistVisibility). R8 `TestSourcesReloadChangesLinked`: dropping provider-2 and reloading config un-links its video. Both mutation-checked (has: out of OwnerOnly; reload not pushing declared providers); api and query packages green
- handoff: A6 and R8 are in; testing is the only open gate — start at Up next 1, the §43 R2 write-path table.

### 2026-12-03 · security review of the built code
- skills: security-review, handoff
- handoff pass: owner re-confirmed the design sign-off (delta was only HOLODEX-638/639 design files from main); backend, frontend and security ticked; a §43 coverage audit kept testing open and filled Up next 1–4, handoff
- reviewed the branch's code against SEC-12 to SEC-15: owner gates on Media (`mediaFilterFor`, `CheckOwner`), People and Studios (`gateNamedList` before SQL), playlists (public smart playlists with `has:` read as stale, can't be made public), `/filter-fields`, MCP HTTP (owner from auth, drain only after the owner check); every new SQL piece binds field and provider names; visitor JSON carries no `enriched` or link state; no `{@html}`. No findings. Minor, unreported: a visitor's `has:<unknown>` gets 400 while `has:<known>` gets 401, which reveals field names (not values)
- handoff: Backend, frontend and security are settled and the owner re-confirmed the design sign-off at f7837696; only testing is open, so the PR stays Draft — start at Up next 1, the missing §43 A6 and R8 tests.

### 2026-12-03 · poster-slot writers audited
- skills: code-review
- audited every writer of the file poster slot: ExtractEmbedded (scanner, re-extract route, poster removal, writeback), BackfillSlots (runs before the boot drain) and the trim/maintenance resets all set `thumbnail_state` or `video_poster_sources`. Gap found: the `thumbnail_state` trigger fired only on a change, so a re-extract into an already-`embedded` video never dirtied it. 0076 (unshipped) edited in place to fire on every set; new trigger test (mutation-checked); field-resolution.md and §43 R3 updated. Local data dirs that already ran 0076 keep the old trigger until reseeded. Go green
- handoff: Every file-poster writer now dirties the cache; next is the security review against SEC-12 to SEC-15, and the design sign-off still needs re-confirming at /handoff.

### 2026-12-03 · drain's cover cost
- skills: code-review
- the field-state drain now loads every video's poster slots in one query (`PosterSourcesForVideos`) and checks the file's cover art with a stat instead of reading and hashing it; the detail page keeps the hash. `has:poster` test gains a file-cover video and an empty slot (mutation-checked); Go green
- handoff: The drain no longer hashes cover art or queries poster slots per video; next is confirming every writer of the file poster slot fires the poster trigger, and the design sign-off still needs re-confirming at /handoff.

### 2026-12-03 · main merged (HOLODEX-639)
- merged origin/main (9e9b84c8) for Auto-fix: main's promotion-aware query catalogue (query-language P0-13) supersedes F90's has-only promoted fields, so the has-only flag is gone and A10 now expects the value search; stdio MCP keeps the mapping-only catalogue; Go, web check and vitest green
- handoff: Main's promoted-field search is merged in and F90's `has:` and Fields control read the same catalogue; the design sign-off shows stale only because the merge brought main's design files, so re-confirm it at /handoff; next is the drain's cover-hash cost.

### 2026-12-02 · main merged (HOLODEX-638)
- merged origin/main (7297c24e) for Auto-fix: person index kept beside the field-state cache, migrations renumbered to 0076/0077 after 638's 0075, F90's testing strategy is now §43 (638 keeps §42); Go, web check and vitest green
- handoff: Main's `person:( … )` work is merged in with F90 intact; F90's migrations are now 0076 and 0077 and its testing strategy §43; next is the drain's cover-hash cost.

### 2026-11-15 · has: in the MCP search tool
- skills: code-review, handoff
- handoff: `search_videos` over HTTP now parses with the server's catalogue and drains first, so `has:`, `updated:`, `released:` and mapped fields answer as /media does; stdio still refuses them and names /mcp (owner's choice; §42.5 A11, field-resolution.md "The search tool"); next is the drain's cover-hash cost.

### 2026-11-15 · promoted video fields in has:
- skills: code-review, handoff
- handoff: Media's Fields control and `has:` now accept any field the owner promoted on videos, under the promotion's label and has-only (a value search on it is refused and it is never indexed; §42.5 A10, mutation-checked); next is `has:` in the MCP `search_videos` tool.

### 2026-11-14 · promoted fields filter People and Studios
- skills: code-review, handoff
- handoff: People and Studios filters and their Fields control now accept any field the owner promoted for that entity type, under the promotion's label (§42.5 A9, mutation-checked), and saving a promotion refreshes the web app's Fields list; next is the same for videos on Media.

### 2026-11-14 · score retired
- skills: code-review, handoff
- handoff: The Completeness score is retired: migration 0074 drops its table, the completeness sorts read as the default, list items and the person card carry no bands, and the detail panel is the field list behind Show fields / Hide fields; the F55 spec, §4 rows and §42 Q3/R6/A8 are updated; the owner confirmed the Show fields label and the design sign-off is re-pinned at 3d486061; next is the promoted-field allowlist for People and Studios filters.

### 2026-11-14 · frontend filters panel
- skills: code-review, handoff
- merged origin/main (a24c6286) for Auto-fix: one api.test.ts conflict, both appended describe blocks kept; web and Go tests green
- handoff: The owner's Filters panel (Provider link, add-a-field Has/Missing), the enriched sorts, the Enriched column, a Studios Table view and the ring removal are built and browser-checked; the owner chose "Label: has/missing" chips over "No born"; next is retiring the score itself (P0-6), with CompletenessPanel's score and bar.

### 2026-11-14 · enriched count on list items
- skills: code-review, handoff
- handoff: The owner's Media, People and Studios list items carry an `enriched` count (0 when nothing was contributed; absent for visitors), so F90's list backend is complete; next is the frontend Filters panel, sorts and Enriched column.

### 2026-11-13 · People and Studios filters, enriched sorts
- skills: code-review, handoff
- handoff: People and Studios take `link=`, `has=` and `missing=`, and all three lists sort by `enriched_desc`/`enriched_asc`, owner-only through one shared check (SEC-13) and mutation-checked; next is the per-item enriched count for the Table column, then the frontend.

### 2026-11-12 · has:studio allowed
- skills: code-review, handoff
- handoff: The owner allowed `has:` on mapped fields named like a condition, so `has:studio` works while `studio:` stays the entity condition; next is the People and Studios filter params and the enriched sorts.

### 2026-11-11 · field-state cache and has:
- skills: code-review, handoff
- handoff: `entity_field_state` (migration 0073) is drained for videos, people and studios, and `has:` works on Media, owner-only and mutation-checked; next is the People and Studios filter params and the enriched sorts., handoff

### 2026-11-10 · design-stage security review
- skills: security-review, handoff, code-review
- handoff: Perimeter rules SEC-12 to SEC-15 are written, and `matched:` now counts only providers declared in metadata-sources.yaml (A1 green, mutation-checked); the owner chose to refuse a saved `matched:<undeclared>` (recorded under spec P0-9); next is the `entity_field_state` cache.

### 2026-11-09 · testing strategy
- skills: handoff
- handoff: Testing strategy §42 is written and the `matched:any` premise is confirmed by a failing test (A1, committed skipped); next is the security review, then the backend fix that removes A1's skip.

### 2026-11-08 · crossed into build
- skills: implement
- handoff: Crossed into build — design signed off at f6e95759 (F90 files unchanged since 3cf89354, main merged in); the Draft PR is open. Start at the testing strategy, with its failing `matched:any` test first.

### 2026-11-07 · F89 merged; architecture
- skills: architecture, design-handoff
- handoff: Architecture (one `entity_field_state` cache, declared-provider `matched`) and the design handoff (add-a-field picker, Studios Table view, ring removed) are committed; every design gate is settled, so next is /implement for the owner's sign-off and the Draft PR.

### 2026-11-06 · brainstorm and spec
- skills: write-spec, code-review, handoff
- handoff: Spec F90 is written and pushed from the owner's decisions, assuming F89 (HOLODEX-619, PR 580) lands first, and nothing is built; next, once F89 merges, is the architecture choice for people, studios and images, then the design handoff.

## Dropped — newest first (the reason is the point)

<!-- Up-next items decided AGAINST, moved here by /handoff when dropped (ADR-010). Done items are
     deleted instead — git and the session log already record them; a dropped item has no other
     record, so its reason lives here. Shape:
- [~] [testing] <thing you decided not to do> — dropped 2026-07-29, <why>
-->
