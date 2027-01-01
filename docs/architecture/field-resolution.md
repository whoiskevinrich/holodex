# Field resolution

This doc owns how an entity's displayed field values are produced: the canonical field registry and
operator mapping, the pure resolver that merges every layer, the owner-authored stores it reads
(source decisions, promotions, claims), computed fields, and how the completeness score is stored and
kept fresh. Where provider values come from belongs to [metadata-providers.md](metadata-providers.md);
how a decided value reaches the file belongs to [writeback.md](writeback.md). What the completeness
score counts is a product rule in the [completeness spec](../specs/entity-completeness-score.md).

## Capture every file tag; map tags to canonical fields in `metadata-mappings.yaml`

The scanner stores every human-meaningful container-level tag of a video in `video_metadata`
(`video_id`, `source_key`, `value`, indexed on `(source_key, value)`), mapped or not, so a mapping
change re-interprets stored rows and never needs a rescan. `metadata-mappings.yaml` (gitignored;
`.example` committed) maps one or more case-insensitive source keys to one canonical field with a
label and `filterable` / `multi` / `merge` flags. A source is bare (a file tag) or namespaced
(`file:`, `filename:`, `<provider>:`). `filterable` fields become browse facets and API query
parameters. The mapping governs video only; person, studio and film field sets are synthesized in
code. Per-field facts that are code rather than deployment config (label, display, `Computed`,
`Criticality`, `OfferWhenEmpty`) live on `registry.FieldDef` in `internal/registry`.

**Rejected:** a JSON column of tags — a key/value table keeps facet queries index-friendly.

Decided in [`3561addf`](https://github.com/whoiskevinrich/holodex/commit/3561addf).

## A pure resolver over a `BaselineSource` is the sole merge point

`internal/resolver` is the only place a resolved field is built. `ResolveFields(baseline, enrichment,
curation, fields, opts)` is the entity-agnostic core; `Resolve` is a thin wrapper over
`NewVideoBaseline`. Every input is pre-loaded (baseline, enrichment shadow, value curation,
decisions); the resolver does no I/O and reads no clock. Enrichment is an additive shadow, never
flattened into the baseline, so every layer stays recoverable.

`BaselineSource.Baseline(src)` returns `(vals, true)` for a source in the entity's own baseline
namespace, even when empty, so a baseline source never falls through to a provider, and `(nil,
false)` otherwise. The baseline, not the resolver, owns which namespace is intrinsic: the file layer
for video, the record for person, studio and film. The internal token stays `file` for all of them;
the person/studio API presents it as `record`. A new entity type joins by implementing one
`BaselineSource`.

**Rejected:** passing the baseline as raw video-shaped data — it bakes the video shape into the core.

Decided in [`8e8884dc`](https://github.com/whoiskevinrich/holodex/commit/8e8884dc).

## Standing per-field source decisions in `field_source_decisions`, file-first by default

A decision is `(entity_type, entity_id, field_key) → source`, `source ∈ {file, provider:<name>,
manual}`, plus `local:<kind>` for `poster_url` (next section); the grammar is in
`internal/fieldsource`. One row per decided field, `manual_value` used only by `manual`. Set is an upsert; clear is a delete
back to the default.

- **Pin the source, not the value.** `file` and `provider:<name>` follow the live layer, so a rescan
  or re-enrich flows through; only `manual` is a frozen literal. A write moves two decisions to `file`: a poster,
  and a provider's overview ([writeback.md](writeback.md)).
- **Replace fields only.** Merge fields (`multi`/`merge`) resolve as a deduplicated union and are
  curated per value in `metadata_curation`; there is no winner.
- **Undecided default.** Under `default_source: file` (the default, `holodex.yaml`) the baseline
  wins and providers are candidates; `provider_trust_order` ranks providers among themselves;
  `default_source: mapping` restores first-configured-source-wins.
- One decision drives display and writeback; `ResolvedField` carries the marker, candidates and
  `in_sync`.

**Rejected:** a value-less pin row in `metadata_curation` — that table is keyed by normalized value.

Decided in [`12a984b6`](https://github.com/whoiskevinrich/holodex/commit/12a984b6).

## A poster Holodex holds is a `local:<kind>` decision source over a fixed slot

`poster_url` is the one field whose decision may name an image Holodex stores instead of a namespace:
`local:frame`, `local:upload` or `local:automatic`, a closed kind set in `internal/fieldsource`. Each
kind is one source slot per video ([media-ingest.md](media-ingest.md)). Like `file` and
`provider:<name>`, the decision pins the source, not the bytes: a newer frame or upload replaces its
slot and the standing decision follows it unchanged.

- **Resolved value.** A `local:<kind>` decision resolves to the token `local:<kind>#<sha256>`, the
  content hash of the slot's current bytes. The caller pre-loads the hashes into `resolver.Options`
  (one query, as with `LastWritten`), so the resolver never reads disk, and the token moves whenever
  the slot does. The write ledger compares that token ([writeback.md](writeback.md)).
- **Not a layer.** A local slot never enters the enrichment shadow store and no baseline reads it,
  so it never wins undecided. The `poster_url` candidates list each held slot from the same
  pre-loaded rows, so the chooser can offer it before any decision. A decision whose slot is empty
  resolves through the undecided default.
- **Set where the image is made.** The owner-gated frame and upload routes write the slot and upsert
  the decision in one request; removing the upload deletes a `local:upload` decision with it. An
  owner image reaches the media file only through this decision and an explicit writeback.
- **Moves to `file` once written.** After a writeback embeds a poster from any source and its art is
  read back, the decision becomes `file` ([writeback.md](writeback.md)).

**Rejected:** a page-level poster slot with no decision (an `uploaded` thumbnail state) — writeback
cannot see it, so the page and the file answer "which poster" from two places, and every writer of the
shared slot can overwrite it. **Rejected:** a `manual` decision whose value is the image's path or
route URL — `manual` is a frozen literal, so every new frame would rewrite the decision, and the
writeback worker would be handed a path to trust.

Decided in: pending squash (HOLODEX-599).

## A cleared field is a `manual` decision with an empty value

"No value" is stored as `source = manual`, `manual_value = ''`; grammar, schema and resolver are
unchanged (a standing decision keeps the empty field in `resolved[]`). The decision API writes it only
on an explicit `clear: true`, only for the `clearableFields` allowlist in `internal/api/decisions.go`
(replace fields that are neither identity keys nor images, each admitted with a real-file tag-delete
test per container: `studio`, `edition`, `part`). F76's label-as-editions writes the same cleared decision
inside its own transaction. An empty `manual` without `clear` is still
refused, so `manual` + `''` always means cleared; the SPA tests it through one helper, `isCleared`.

**Rejected:** a new `none` source — "no value" is a value, and a new source widens every switch on it.

Decided in [`4e2e782b`](https://github.com/whoiskevinrich/holodex/commit/4e2e782b).

## A sole linked film is the undecided winner for its fields

An attached film reaches the resolver as a synthetic `film:<id>` namespace (how it is injected is
[entity-relationships.md](entity-relationships.md)). With no standing decision and exactly one
`film:<id>` offering a value, `soleFilmNamespace` puts it first inside the normal
`resolvePrecedence` walk, so manual adds and suppressions still apply. Several films are ambiguous
and nothing auto-wins; any standing decision beats the film. A default film winner reports a real
`in_sync` against the file tag.

**Rejected:** writing a decision at attach time — it outlives a detach where a read-time rule suffices.

Decided in [`ceac6253`](https://github.com/whoiskevinrich/holodex/commit/ceac6253).

## Empty replace fields are offered through the resolver, per registry flag

A replace field with no value, decision or film candidate is dropped from `resolved[]` unless
`resolver.Options.Offer(canonical)` is true; then it keeps the ordinary undecided shape (empty values,
a `file` candidate, a non-standing decision). The API builds `Offer` from
`registry.FieldDef.OfferWhenEmpty` and passes it only for owner requests. Merge, multi, entity-link
and identity fields are never offered. The client never synthesizes a row the server offers.

**Rejected:** building the empty row in the page — a second row builder with no write target.

Decided in [`e375c173`](https://github.com/whoiskevinrich/holodex/commit/e375c173).

## Adoption gates the shadow store; precedence decides over it

Two mechanisms, never merged. **Adoption** decides whether a candidate enters `entity_enrichment`,
judged only against the entity's own baseline; its state is transient review rows and durable
dismissals, and it never stores or compares a competing provider value. **Precedence** is the
standing per-field decision over every stored namespace.

- **A new source is a namespace, not a subsystem.** A provider, filename extraction or future import
  writes `entity_enrichment` under its own namespace and becomes a candidate wherever the mapping
  lists it.
- **Adoption storage is generic only where the question is:** `enrichment_dismissals` is keyed
  `(entity_type, entity_id, provider)`; `metadata_extraction_review` is video-only.
- An adoption that enqueues a file write returns the job id, so callers wait on completion.
- Not covered: tags and categories, merge fields, entity-link fields, identity fields.

**Rejected:** one combined control — the two questions differ in lifetime and comparand.

Decided in [`4a96084d`](https://github.com/whoiskevinrich/holodex/commit/4a96084d).

## In-app promotion (`field_promotions`) is presentation tier 0

A `field_promotions` row (`PRIMARY KEY (entity_type, field_key)`; `label`, `render`, `hint_group`,
`ord`, empty = inherit) makes an auto-registered non-canonical key a curatable field. The app never
writes `metadata-mappings.yaml`. Presentation resolves top-down, first answer wins: (0)
`field_promotions`, non-canonical only; (1) operator mapping; (2) `registry.FieldDef`, sole authority
for canonical keys; (3) persisted provider hint (`provider_field_hints`), non-canonical only;
(4) title-case.

`mergePromotions` materializes each promotion as a synthetic `mapping.Field` (replace-or-append by
canonical) before resolve: `ParsedSources` is one `provider:<ns>` per namespace holding the key for
that entity, `Multi = render == "chips"`, `Filterable` always false. Canonical and `_`-prefixed keys
cannot be promoted. Decisions and curation are keyed by `field_key`, so they survive de-promotion.

**Rejected:** the app editing YAML — video-only, races hand edits, needs a reload.

Decided in [`7cdd9a7f`](https://github.com/whoiskevinrich/holodex/commit/7cdd9a7f).

## Claimed provider keys; auto-registration suppression derives from the merged field set

A canonical field claims a differently named provider key via an operator `sources:` entry or a
`field_claims` row (`PRIMARY KEY (entity_type, provider, field_key)`, plus `canonical`). Both
materialize as a `mapping.Source` appended to the target: `mergeClaims` runs after
`mergePromotions`, appends at lowest precedence sorted by `(provider, field_key)`, and skips (but
keeps) a claim whose target is absent. A claim carries no precedence and no presentation.

`resolver.ClaimedKeys(effective)` derives the claimed `provider:key` set from the merged fields, and
`AutoRegisterFields` suppresses a key that is claimed or that names a rendered canonical; both checks
are needed. Only namespaced provider sources claim. Because suppression reads materialized fields, a
key is never hidden without its value landing somewhere. A key is promoted or claimed, never both,
enforced at write time in one transaction.

A claimed key is its own decision source, `provider:<name>#<key>`, because one provider can supply both the
field's own key and a claimed one. Only `field_claims` keys get the qualified form; several keys of one provider
in a YAML `sources:` list still share `provider:<name>`. A decision whose key is no longer claimed is kept but
resolves as undecided, so claiming the key again brings the pick back.

**Rejected:** suppressing from `field_claims` rows directly — a dangling claim could hide a value.
**Rejected:** deleting decisions on unclaim — undo would have to rebuild every entity's pick.

Decided in [`4086013a`](https://github.com/whoiskevinrich/holodex/commit/4086013a).

## Computed fields are a pure `Derive(resolved, now)` post-pass; the clock enters at the handler

A computed field is a `registry.FieldDef` with `Computed: true` and `DependsOn`. A closed Go formula
registry (`internal/resolver/derive.go`) computes it from resolved values and inserts a display-only
row after its primary dependency, or no row if an input is missing. Nothing is stored. Rows carry
`WinningSource = computed:<canonical>` and no decision; `computed` stays out of
`fieldsource.Valid()` and the decision API rejects it, so a computed field can never be pinned. The
clock is the `Handlers.now` seam passed into `Derive`; a test asserts `internal/resolver` never calls
`time.Now`.

**Rejected:** storing derived values — stale once written. **Rejected:** a formula DSL.

Decided in [`cf8a42ce`](https://github.com/whoiskevinrich/holodex/commit/cf8a42ce).

## Completeness criticality is registry metadata; not-applicable is its own table

`registry.FieldDef.Criticality` (`critical`, `nice_to_have`, `optional`; empty = unscored) is
compiled in beside the field; `Computed` fields are never tagged. `resolver.Complete` is a pure
post-pass over `[]ResolvedField` reading presence and tier from `WinningSource`; its formula is a
spec rule. An owner's "does not apply here" is a value-less row in `facet_not_applicable` (`PRIMARY
KEY (entity_type, entity_id, canonical_field)`), checked before and independent of any decision.

**Rejected:** a weights file or table — criticality is code-reviewed field metadata.
**Rejected:** `source = 'not_applicable'` — it names no live source, which writeback relies on.

Decided in [`bf329409`](https://github.com/whoiskevinrich/holodex/commit/bf329409).

## Completeness is a materialized cache invalidated by SQL triggers into a dirty set

`entity_completeness_missing` caches `resolver.Complete`'s missing facets per `(entity_type,
entity_id)`, so the missing-field filter is SQL with paging and facet counts are a `GROUP BY`. It is
never a source of truth: the detail page computes live and rewrites a differing row
(`selfHealCompleteness`); the remediation queue scans live. The score table beside it,
`entity_completeness`, was dropped with the score (migration 0077, F90 P0-6).

- **Invalidation.** `AFTER INSERT/UPDATE/DELETE` triggers on every input table insert the owner
  entity into `completeness_dirty` (`INSERT … WHERE NOT EXISTS`, not `OR IGNORE`); link tables flag
  both sides, film spelling inputs flag every linked video. A test enumerates input tables, so a new
  input cannot ship without a trigger. A trigger that cannot name the videos it affects flags every
  video, but only active ones: the drain scores nothing for a missing or trashed video, and
  reactivation flags it. A tag delete and a deny-list add name theirs (migration 0081): the links'
  own triggers flag linked videos, and the genre index in `resolved_values` finds a video whose
  genres name the tag, hold the denied term, or hold the name of a tag the term is an alias of. A tag edit, an un-deny and deleting an ignored tag
  still flag every active video.
- **Mark-all** on promotion, claim and hint writes (in SQL), on mapping reload, and at boot when the
  fingerprint below moves.
- **Drain** on owner-gated reads, best-effort. Visitors never drain. Every read
  under the missing-field filter drains first: the list, `/media/ids` and a smart playlist's count.
  The drain snapshots the dirty set and works through it in chunks of 500. Each chunk holds
  `writeMu` across its read, recompute and clear, so no input write slips between them, and
  releases it before the next chunk, so a write waits for one chunk, never the whole drain. A
  write between chunks re-flags its entities for a later chunk or the next drain. A chunk
  recomputes only the ids still dirty, so two drains in flight never score an id twice.

**Rejected:** recompute at each Go write site — ~30 sites, no choke point. **Rejected:** recompute
in the trigger — duplicates the resolver in SQL. **Rejected:** a global generation counter.
**Rejected:** holding `writeMu` for the whole drain. A whole-library drain on a 7,676-video library
held it for about 30 s, and every write queued behind it (HOLODEX-658). **Rejected:** recomputing
outside `writeMu` and clearing under it. That needs a per-row generation to tell a flag set during
the recompute from the one it read, and a chunk's hold is already short.

Decided in [`e7e765ec`](https://github.com/whoiskevinrich/holodex/commit/e7e765ec); chunked
holds and the narrowed tag triggers decided in: pending squash (HOLODEX-658).

## Winning values are indexed in `resolved_values` for queries, on the completeness dirty set

A query condition on a resolved field (F89 P0-6, and `released:`) matches only the resolver's winning
value (SEC-8). `resolved_values(video_id, field_key, norm_value, value)` stores that value for
every queryable field, one row per value for multi-value fields, indexed on
`(field_key, norm_value)`. The query compiler emits an `EXISTS` over it, so a resolved condition
composes with F87's other conditions under AND, OR and NOT, and count, sort, offset paging and
`/media/ids` stay SQL. Like the completeness store it is a cache, never a source of truth: the
media detail page still resolves live.

- **Which fields.** Mapped fields and video promotions, less `_`-prefixed keys (SEC-8), computed
  fields, images and names the query language keeps for itself. The catalogue reads the promotions
  each time it is built, so a promotion needs no code or schema change to be queried, and it is
  folded in the way `mergePromotions` folds it: a promotion replaces a mapped field of its key, and
  takes its label and render from the provider hints where it sets none. The promotion triggers
  already mark everything dirty, so the index catches up on the next drain. Dates are stored as `YYYY-MM-DD`, so a range compares
  lexically; a year or year-month stands for its first day.
- **Invalidation.** It reuses the completeness triggers and `completeness_dirty` rather than adding
  a second dirty set. A drain runs the resolver once per dirty video and rewrites both caches from
  that one pass. Mark-all events (mapping reload, promotion, claim, hint, trust-order change, the
  boot fingerprint) cover both.
- **Drain.** Draining the dirty set before evaluation applies to any query whose expression holds a
  resolved condition or `updated:`, or that sorts by Updated, including a visitor's. The mapped-field
  filters (`GET /facets` and the `?<canonical>=` parameters) read the index too, so they drain the same way. That is the one exception to "visitors never drain";
  the work is the same idempotent recompute under `writeMu`. While the boot background drain
  runs, request-path drains return at once and the query reads the index as it is, less the videos
  still waiting when a visitor asks ([SEC-8](security-perimeter.md)).
- **The change stamp.** `videos.changed_at` (`updated:` and the Updated sort, F89 RD2) is set by
  the drain when `videos.change_sig` differs: a fingerprint of the video's links, enrichment, curation
  and decisions, without timestamps or `_` keys. `UpsertVideo` sets it when the file changed, as it
  does `indexed_at`; what's read from an unchanged file stays out of the fingerprint. Triggers can't
  do this: a rescan of an unchanged file deletes and re-inserts its Tag rows, and a provider refresh
  can rewrite identical values. The first fingerprint moves nothing, so the backfill leaves the library alone.

**Rejected:** resolving in memory after SQL narrows the candidates. It's always exact, but a query
whose only condition is resolved resolves the whole library on every read. SQL also can't count,
sort or page what Go filters afterwards, so it needs a second evaluator for the whole expression.
**Rejected:** `EXISTS` over raw `entity_enrichment` and `video_metadata` rows. It also matches
values that lost to another source, which SEC-8 forbids. **Rejected:** refreshing at each write
site. There are about 30 of them, the same reason the completeness store rejected it.
**Rejected:** stamping `changed_at` from triggers on every input table. Unchanged rescans and
refreshes would mark untouched videos as updated. **Rejected:** comparing the resolved rows. A Tag
or a losing provider value wouldn't count, and a mapping edit would stamp the whole library.

Decided in: pending squash (HOLODEX-619).

## Field presence and provider contribution are cached in `entity_field_state`, for all three entity types

F90 asks, for videos, people and studios alike, whether a field shows a value and how many mapped
fields providers contributed to. `resolved_values` can't answer either. It holds videos only, keyed
by a video foreign key. It drops images, and drops values that fail `NormValue`. It also keeps only
the winning value, while the enriched count reads what providers stored whether or not it won.

`entity_field_state(entity_type, entity_id, field_key, shown, enriched, undecided)` holds one row
per mapped field that is shown, enriched or undecided. It is keyed on the first three columns, with
an index on `(entity_type, field_key)`. `shown` is set when the resolver displays a value for the
field, from any source. It is set even when the value fails `NormValue`, so presence never depends
on parsability. `enriched` is set when a declared provider stored data that maps to the field,
whether or not that data won. `undecided` (F91) is set on a video's replace field when the
resolver's candidates include a provider or film value that differs from the file candidate, the
field has no standing decision, and the owner hasn't suppressed the file value through curation.

- **Fields.** For a video: its mapped fields, plus `released` and `poster`. For a person or studio:
  the synthetic field set the detail pages already use (`personFields`, `studioFields`), plus
  `photo` or `branding`. The cache leaves out `_` keys, computed fields and fields outside the
  mapping, as `resolved_values` does. Images are never `enriched`.
- **Images.** These come from the presence of an asset, not from a value:
  - A person's photo: a headshot in `person_images`.
  - A studio's branding: any `studio_images` role.
  - A video's poster: whatever the page would present, other than the automatic slot. So the drain
    resolves the poster with the same local-slot and file-cover options the detail page uses.
  - Triggers on `video_poster_sources` and on `videos.thumbnail_state` mark the video dirty. Every
    writer of the file slot must go through one of those two. The `thumbnail_state` trigger fires
    on every set, not only a change, because a cover-art re-extract into a video already marked
    `embedded` rewrites the file slot without moving the state.
- **Linked** stays a live `EXISTS` over `entity_enrichment` for the entity's type. The query
  carries the provider names that `metadata-sources.yaml` declares as bound parameters. So `matched:any` and the People and Studios
  equivalent count only declared providers, and `filename` (`internal/extract`) never counts,
  because it isn't declared. A sources reload
  already re-fingerprints, so a removed provider stops counting with no data change.
- **Invalidation and drain.** It reuses `completeness_dirty`, its triggers and the drain that
  `resolved_values` rides. One resolver pass per dirty entity rewrites that entity's rows, for all
  three types. The `has` and enriched conditions and sorts are owner-only, so visitors never reach
  this cache, and the "visitors never drain" rule stands for it.
- **The search tool.** The MCP HTTP transport runs in the server process, so it gets the server's
  catalogue and drain and answers index-reading conditions as `/media` does. The stdio transport is
  a separate process (`docker exec`), and nothing in it may drain: that would make it a second
  writer on the database. It refuses those conditions and names the HTTP endpoint instead.
  **Rejected:** answering stdio from the cache as it stands. The drain is request-driven, with no
  background pass, so the cache can be behind by any amount of time.
- **Reads.** `has:x` is an `EXISTS` over `shown = 1`, and `-has:x` its `NOT EXISTS`. An entity not
  yet drained therefore reads as missing everything, never as having it. The enriched sort is a
  correlated `COUNT` of `enriched = 1` rows, with the list's default order as tiebreak. Every read
  that uses either drains first: the lists, `/media/ids` and a smart playlist's read alike.
- **Undecided conflicts (F91).** The drain already holds each field's `ResolvedField`, so the flag
  comes from the same pass with no extra resolve. On replace fields that means `Candidates` and
  `Decision.Standing`.
  - **Comparison.** It's on the candidate values as `replaceMarkers` builds them, after the field's
    casing. That way the flag agrees with the chips the video page shows side by side.
  - **Exclusions.** Images never set it, and neither do the poster's `local:*` slots. Merge and
    entity-link fields have no candidates, so they never set it either.
  - **What it doesn't read.** It ignores `enrichment_dismissals`, as the resolver does: a dismissed
    provider has stored nothing to differ.
  - **Reads.** "Decisions left" is a correlated `COUNT` of `undecided = 1` rows. The To decide sort
    and the owner-only `decisions:` condition read it the same way the enriched sort reads its rows,
    and drain first.
  - **Backfill.** The migration that adds the column marks every video dirty, as 0076 did, so the
    next drain fills it. No boot fingerprint bump is needed.
- **What outlived the score.** Retiring the score dropped `entity_completeness` (0077). The dirty
  set and the drain stay, now owned by this cache and `resolved_values`. `entity_completeness_missing`
  stays too, because the owner's queue reads it, with its criticality bands and its not-applicable
  rule.

**Rejected:** widening `resolved_values` with an `entity_type` column, plus sentinel rows for images
and unparsable values. That loses the video foreign key's cascade, and puts rows that aren't values
in a value index that `released:` and resolved conditions compare against. It also still has no
place for data that lost but was stored. **Rejected:** answering `has` from
`entity_completeness_missing`. It holds only scored, applicable gaps. An entity not yet drained
would read as having every field, and widening it would change the queue it exists for.
**Rejected:** resolving in memory for People and Studios, for the reason the section above gives
for videos: SQL can't count, sort or page what Go filters afterwards. **Rejected:** a trigger-only
or SQL-only enriched count. Mapping a provider's keys to canonical fields lives in
`metadata-mappings.yaml`, which SQL can't see. **Rejected:** excluding `filename` by name in the
`matched` SQL. Any later internal namespace would count until someone remembered to add it; the
declared-provider list can't drift that way. **Rejected for F91:** a separate count table with its
own triggers. It would duplicate this dirty set's invalidation, and two caches of one resolver
pass could drift apart. **Rejected:** counting undecided fields per read. SQL can't sort or page a
count that Go computes afterwards, the same reason as above.

Decided in [`a2cc306f`](https://github.com/whoiskevinrich/holodex/commit/a2cc306f) (HOLODEX-626);
the `undecided` flag in [`4d0d780e`](https://github.com/whoiskevinrich/holodex/commit/4d0d780e) (HOLODEX-646).

## A person's winning values get a sibling index; computed fields are rewritten to SQL over their inputs

`person:( … )` (F87 P0-11) tests a credited person's winning values, so people get the index videos
have: `person_resolved_values(person_id, field_key, norm_value, value)`, indexed on
`(field_key, norm_value)`. The condition compiles to `EXISTS` over `video_people` joined to it, and
the bracket's inner expression compiles against the person row with the same type tests
(`resolvedTest`) the video index uses. One bracket is one `EXISTS`, which is what makes it one
person. It is a cache like the video index; the person page still resolves live.

- **Which fields.** The person's merged fields, Person promotions included, under the same
  exclusions as the video index (`_` keys, computed fields, images, reserved names), plus every field a
  [tag mapping](entity-relationships.md#mapped-tags-settle-where-a-value-can-move-with-the-completeness-drain-as-the-backstop)
  can use, auto-registered keys included (only the catalogue makes a field queryable), and the inputs a computed Person field depends on (`birthdate`, `deathdate`)
  even when they aren't otherwise queryable.
- **Invalidation and drain.** The person branch of the completeness drain already resolves each
  dirty person; it writes these rows from that same pass, on the same triggers and mark-all events.
  A query holding a `person:( … )` condition drains first, visitors included, as a resolved video
  condition does. The per-field share of people with a value (P0-12) is a `GROUP BY field_key` over
  this table against the person count.
- **A second reader, by key.** The People list's
  [clicked-value filter](browse-and-list-state.md#a-clicked-value-is-its-own-pair-of-people-list-keys-never-an-expr-condition)
  reads these rows for any field a tag mapping can use, without the query catalogue. So a field that isn't promoted can
  be clicked but not typed.
- **Computed fields.** A condition on a computed field is rewritten at compile time into SQL over its
  stored inputs, with today's date bound as a parameter from the handler's clock seam, never from
  SQLite's `'now'`. `age` is whole years from `birthdate` to `deathdate`, or to today when there is
  none, written as year difference less one when the end's month-day falls before the birthday's.
  A table test runs that SQL and `wholeYearsBetween` over the same dates, including Feb 29 and
  year-only or year-month birthdates; an input `Derive` gives no row for yields `NULL` and never
  matches. A computed field with no SQL rewrite is not queryable.

**Rejected:** one `resolved_values` table keyed by entity type and id. It needs a rebuild of the hot
video table and its key for no query that joins the two. **Rejected:** resolving credited people in
Go per query, for the reasons the video index gives. **Rejected:** storing computed values and
re-draining daily. It's stale between runs, adds a scheduled job, and goes against "nothing computed
is stored" above.

Decided in [`7297c24e`](https://github.com/whoiskevinrich/holodex/commit/7297c24e).

## Boot re-scores completeness only when an input fingerprint moves, in the background

At boot (`cmd/holodex/completeness_boot.go`) a SHA-256 over the executable's bytes plus
length-prefixed `metadata-mappings.yaml` and `metadata-sources.yaml` is compared with
`settings['completeness.inputs_fingerprint']`. If it differs or is absent, `MarkAllCompletenessDirty`
then record it; if hashing fails, mark dirty and record nothing. It lives in the database so a
restored `/data` from another build re-scores. Before listening, `DrainCompletenessInBackground`
raises a flag; while it runs, request-path drains return immediately and serve the store as is.

**Rejected:** a hand-bumped score version — forgetting fails silently.

Decided in [`dbb4bfcd`](https://github.com/whoiskevinrich/holodex/commit/dbb4bfcd).
