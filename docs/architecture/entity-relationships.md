# Entity relationships

This doc owns how entities link to videos and to each other: derived person and studio links, the
tag join with its hierarchy, deny-list and categories, tags that follow a mapped value, and films as owner-asserted groupings of
videos with their field vocabulary. What makes two rows the same entity belongs to
[entity-identity.md](entity-identity.md); how a resolved value is chosen, including the sole-linked-film
default, to [field-resolution.md](field-resolution.md); how a value reaches the file to
[writeback.md](writeback.md); image storage to [images.md](images.md).

## Person and studio links are a derived index over resolved entity-typed fields

`video_people` and `video_studios` are never authored. Each is rebuilt from the video's *resolved*
fields, so grouping, navigation and the media detail always read one resolution.

- **The marker.** `registry.FieldDef.EntityKind` (`person` or `studio`) declares which video fields
  name linkable entities; `Role` names the `video_people.role` a person-typed field links as. The
  relink, the extractor's person-key list and the link picker's target set all read the marker; no
  field name is hardcoded outside `internal/registry`.
- **One writer per table.** `Handlers.RelinkVideoEntity` (`internal/api/person_links.go`) loads the
  resolve inputs once and calls `repo.ReconcileVideoStudios` and `repo.ReconcileVideoPeople`, each a
  full replace (insert desired∖current, delete current∖desired) in one transaction under `writeMu`.
  Names go through `resolveOrCreateByName`, so aliases and provider ids route links.
- **Role is derived, not authored.** `video_people` has `PRIMARY KEY (video_id, person_id, role)`, so
  one person can hold two roles on a video. A role-less person field stores the `''` sentinel, not
  `NULL`, because SQLite treats `NULL`s as distinct in a composite key.
- **Triggers.** Every path that can move a resolved entity-typed value, and only those: scan (the
  scanner's `SetRelinker`), enrich apply and refresh (`afterEnrichApply`), decision set/clear and
  curation add/suppress/clear. Relink runs in its own transaction after the triggering write commits,
  never at read time; a lag from a crash between the two self-heals on the next trigger.
- **A link is a curation add.** The owner links a person or studio to a video by curating the field,
  and the resolved value flows to the file through the ordinary writeback map (`actors → Artist`,
  `studio → Publisher`). A studio entity has no file, but its value lives in the video's `Publisher`
  tag, so studios get the same link-and-write treatment as people.
- **Neither reconcile deletes.** A person or studio left with no link is orphan-stamped, not pruned;
  see the next section.

**Rejected:** links from raw file extraction at scan time — an adopted or curated value would display
one entity and group under another until the next rescan. **Rejected:** a separate manual-link table —
every reader would union two tables.

Decided in [`9ccbdc2f`](https://github.com/whoiskevinrich/holodex/commit/9ccbdc2f).

## People, studios and tags share one orphan stamp and one sweep

An entity is never deleted in the transaction that removes its last video link. People, studios and
tags each carry an `orphaned_at` column, and one sweep deletes them later under one rule.

- **Stamp.** Triggers on `video_people`, `video_studios` and `video_tags` (migration 0059) own the
  stamp. A delete that leaves the entity with no link stamps `orphaned_at`, keeping the earliest
  stamp. An insert clears it. A tag insert stamps a bare tag. No Go path stamps. That covers
  reconcile, tag attach and detach, rescan, merge, and the FK cascade of a purged video (cascade
  deletes fire child-table triggers), plus any link path added later. A tag has a second link table,
  `person_tags`; see [Person tags are their own join](#person-tags-are-their-own-join-read-through-credits-and-never-copied-to-videos).
- **FTS.** The `people_au`, `studios_au` and `tags_au` name mirrors fire only on `UPDATE OF name`.
  Unscoped, every stamp would rewrite the FTS entry. The bare-tag stamp would also run before
  `tags_ai` indexes the new row, which corrupts the index. For the same reason the completeness
  trigger `cd_tags_au`, which dirties every video, fires only on `name`, `parent_tag_id` and
  `writeback_enabled`.
- **Sweep.** `internal/orphansweep` (the generalized `personorphan`, an observable job of kind
  `orphan-sweep`) runs `SweepOrphans`. It deletes rows orphaned longer than `GraceDays` (default 30)
  that still have no link, which makes a stale stamp harmless. It skips any row that has authored
  data, and counts skips. One per-kind predicate (`orphanAuthoredSQL`) defines authored data:
  - **all three:** an alias (which covers merge history), a keep-separate pair, a field decision, or
    a curation row
  - **person:** an owner-made person image (`upload` or `promoted`), a rejected headshot
    (`person_image_suppressions`), a film credit (`film_people_roles`, which would otherwise
    cascade away), a tag of their own (a `manual` `person_tags` row, likewise), or a mapped tag they lost
    to the owner (`person_tag_removals`)
  - **studio:** an uploaded studio image, or a halo choice (`studio_image_halo`)

  A provider-downloaded image (`source = 'enrichment'`) is not authored data: the next enrich fetches
  it again, and every cast member a video enrich creates carries one. The owner settings on such an
  image that an enrich cannot restore (a rejection, a halo) are.
  - **tag:** a category, a parent or child tag, writeback exclusion, its actor switch turned on, or a
    mapping that points at it (`tag_mappings`)
- **Cleanup.** In the same transaction, the sweep deletes the row's `entity_enrichment` and
  `identity_review_queue` rows. Both tables are polymorphic and have no trigger, and people and
  studios can reuse an id, so a stale review pair would attach to a new entity. The FK cascades and
  the `*_ad_*` triggers handle the rest.
- **Visibility.** Studio and person lists already hide unlinked rows. `ListTags` lists zero-video
  tags deliberately, so an orphaned tag stays visible until the sweep deletes it.

**Rejected:** stamping from each Go path that removes a link. There are at least five such paths,
plus an FK cascade with no Go code at all, and a future path would silently skip the stamp.
**Rejected:** immediate prune guarded by authored data. A studio or tag that a rescan briefly
unlinks would lose its id and provider enrichment, and studios and tags would follow a different rule
from people. **Rejected:** never deleting orphans. Rescan churn would pile up without limit in
`/tags` and the identity tables. **Rejected:** immediate prune for people. A file pulled offline for
maintenance would destroy curated identity.

Decided in [`a715b975`](https://github.com/whoiskevinrich/holodex/commit/a715b975) (HOLODEX-548).

## A people curation edit relinks inside the curation lock

A people curation edit builds its link set from the current `video_people` rows plus the edited value
instead of re-resolving. Since the reconcile is a full replace, `Repo.SetCurationChecked(…, check,
commit)` runs the collision `check`, the curation write and `commit` under one `writeMu` hold, and
`commit` calls `ReconcileVideoPeopleLocked` (the lock-free core; the `Locked` suffix and doc comment are
the only enforcement). A relink failure is logged, never returned; the two writes are serialized but
are not one SQL transaction.

**Rejected:** re-resolving from source inside `check` — pays the four-query resolve on every edit to
close a narrow race.

Decided in [`44486cf6`](https://github.com/whoiskevinrich/holodex/commit/44486cf6).

## Tag links carry provenance; a rescan replaces only file rows

Tags stay on the scan-time pattern, not the resolved-field derivation above. `video_tags.source`
(`file`, `manual`, `provider:<name>` or `mapping`, default `file`) borrows the `fieldsource` vocabulary but is
not validated as a decision source; tags are outside the field-resolution model.
`replaceAssociations` deletes and reinserts only `source = 'file'` rows, so manual and provider tags
survive every rescan (`TestUpsertPreservesNonFileTags`).

Provider tags are materialized as rows. `afterEnrichApply`, the post-apply dispatcher shared by
manual apply, refresh and refresh-all, calls `materializeTags`, which attaches each value of the
video's *resolved* `genres` (the union across providers) via `AttachMaterializedTags`: a write, unlike
the pure computed-field pass. Genre writeback (`GenreWritebackValues`) is the ancestor-expanded tags
unioned with the deny-filtered resolved `genres`, overriding any client-sent value.

**Rejected:** a separate curated-tags table — every `video_tags` reader would need a second join.

Decided in [`f4ec870e`](https://github.com/whoiskevinrich/holodex/commit/f4ec870e).

## Person tags are their own join, read through credits and never copied to videos

`person_tags (person_id, tag_id, source)` links a person to a tag. The two ids are the primary key and
cascade on delete. `source` is `manual` for the owner's own, or `mapping`: see
[Mapped tags keep their reasons](#mapped-tags-keep-their-reasons-in-a-ledger-beside-the-tag-links).
Attaching goes through `resolveOrCreateByName`, so aliases, spelling and the deny-list hold with no second
check. What the feature does belongs to [person-tags.md](../specs/person-tags.md).

- **Orphan stamp.** Two link tables now keep a tag alive. Triggers on `person_tags` stamp and clear
  `tags.orphaned_at` as the `video_tags` ones do, and both delete triggers stamp only when neither table
  still links the tag. The sweep re-checks both, so a stale stamp stays harmless. A person's `manual` tags
  count as authored data for the person.
- **Merge.** `person_tags` is an extra moved reference on both the person and the tag side. A row the
  survivor already has is ignored, and the loser's copy cascades away. The move updates `tag_id` in place,
  which is no insert, so `person_tags` also has an update trigger that clears the stamp. Without it, an
  unused tag that gains people in a merge would keep its old date.
- **Completeness.** `person_tags` has no completeness trigger, because no video or person score reads it.
- **Files.** A person's tag can be written to a video's file without becoming a `video_tags` row: see
  [writeback.md](writeback.md#tags-written-because-of-an-actor-are-recorded-per-video-and-never-linked-from-the-file).

**Rejected:** copying a person's tags into `video_tags`. Every credit change would have to add or remove
rows, and an inherited row would be hard to tell from the owner's own. Should videos ever match a person's
tag, `video_people` joined to `person_tags` answers it at read time with no data to undo.
**Rejected:** one polymorphic `entity_tags (entity_type, entity_id, tag_id)`. It would replace `video_tags`
under every reader, and lose the foreign-key cascade that purge and merge rely on.

Decided in [`63a4d698`](https://github.com/whoiskevinrich/holodex/commit/63a4d698) (HOLODEX-39).

## Mapped tags keep their reasons in a ledger beside the tag links

A mapping puts a tag on every person or video that shows a value
([provider-value-tags.md](../specs/provider-value-tags.md) owns the rules). A tag link has one row and one
`source`, so it can't say that a mapping *also* wants the tag. The mappings' reasons live in their own tables,
and the link stays the one answer to "is this tag on it".

- **The mapping.** `tag_mappings(id, entity_type, field_key, match_kind, norm_value, value, tag_id)`, unique on
  entity type, field, kind and `norm_value`. `match_kind` is `whole` or `ending`. `tag_id` cascades.
- **The ledger.** `person_mapped_tags(person_id, mapping_id, tag_id)` and `video_mapped_tags(video_id,
  mapping_id, tag_id)`, keyed on the first two columns, both cascading. A row means "this mapping matches
  here". Its `tag_id` is the tag the mapping gives here **now**, and goes to `NULL` if that tag is deleted.
- **The link.** `source = 'mapping'` means only mappings want the tag. `person_tags` gains a `source` column,
  `manual` by default. Any other reason takes the row over from `mapping`, and `mapping` never takes over
  another. One statement pair, run at the end of every transaction that touches a link, a removal or the
  ledger, restores the invariant for the entities involved: a ledger tag with no link and no removal gets a
  `mapping` link, and a `mapping` link with no ledger row goes. So a rescan that drops a `file` link leaves the
  mapping's.
- **Waiting matches.** When the owner saves with "as each one is refreshed", every current match gets a ledger
  row that keeps what it had: `NULL` for a new mapping, the old tag for a repointed one. A row whose `tag_id`
  differs from its mapping's is therefore waiting, with no extra flag. A mapping that a waiting one outranks
  keeps its row, and so its tag, until that wait ends.
- **Removals.** A video's removal is already recorded by the `genres` suppress that `DetachTagFromVideo`
  writes. It holds spellings, and a rename or merge keeps the old name as an alias, so checking all of a tag's
  spellings survives both. People have no such field, so `person_tag_removals(person_id, tag_id)` holds theirs,
  written when a tag with a ledger row is detached, and moved by both merges. A `manual` link always clears
  a removal, after a merge too.

**Rejected:** a link row per reason (`source` in the primary key). Every tag count, search, playlist and
clone reads one row per tag, and each would need a `DISTINCT`. **Rejected:** working mapped tags out at read
time. Every reader of `video_tags` and `person_tags` would union a second source, and "as each one is
refreshed" needs stored state anyway. **Rejected:** a `mapping:<id>` source with no ledger. Two mappings to one
tag, or a mapping and the file, would overwrite each other's reason. **Rejected:** one polymorphic ledger,
for the lost foreign keys, as with person tags.

### What the existing paths must respect

- **Merge.** `person_tags` moves with `UPDATE OR IGNORE`, which would keep a survivor's `mapping` row over a
  loser's `manual` one. It needs an upgrading insert like `video_tags` has, and that one must rank `mapping`
  below `file`. Merging tags repoints `tag_mappings`, the ledgers and the removals. Merging people drops the
  loser's ledger rows, and the survivor is settled again from what its page shows.
- **Copies.** The ledger is *derived* in `CloneTables`: a trim's new edition settles its own. Keeping one of
  two duplicates carries only `manual` tags, and must treat a `mapping` link on the kept copy as it
  does a `file` one, so the owner's tag still carries.
- **Orphan sweep.** Only `manual` person tags and a person's removals are authored data. For a tag, a mapping
  that points at it is.
- **Files.** A mapped tag that Holodex wrote must not come back from the file as the file's own: see
  [writeback.md](writeback.md#tags-written-because-of-a-mapping-are-recorded-per-video-too).

Decided in: pending squash (HOLODEX-707).

## Mapped tags settle where a value can move, with the completeness drain as the backstop

*Settling* an entity compares its shown values with the mappings, rewrites its ledger rows and restores the
links. One function does it, given the entity's resolved fields.

- **At once.** The paths that relink a video (scan, enrich apply and refresh, decision, curation, extraction)
  also settle it, after their write commits. A person has the same paths, less the scan. These are also the
  moments that count as "refreshed": an enrich or a scan ends the wait on all of the entity's rows, and a
  decision or curation on that field's rows only.
- **Backstop.** Some changes reach many entities with no write to each: a mapping-file reload, a promotion, a
  claimed key, a new provider order, a film's own fields. They already flag
  [`completeness_dirty`](field-resolution.md#completeness-is-a-materialized-cache-invalidated-by-sql-triggers-into-a-dirty-set),
  and the drain already resolves each flagged entity under `writeMu`, so it settles from that same pass. A
  drain **never ends a wait**: boot and a reload flag the whole library, which would apply every deferred
  mapping at once.
- **It converges.** The drain clears an entity's flag before settling it. A tag that settling adds flags the
  video again, and the next pass finds nothing to change. Genres can't be mapped, so a mapped tag never
  feeds a mapped value.
- **No result, no change.** The drain scores nothing for a video that is missing or in the trash, or for a
  person with no watchable video. Their ledger stays as it is, and coming back flags them.
- **Matching is one Go function** over a value, never SQL. `whole` compares `query.NormValue`'s form. `ending`
  compares the last comma-separated parts, each trimmed. The most specific mapping wins per value.
- **Counting and saving** read the [value index](field-resolution.md#winning-values-are-indexed-in-resolved_values-for-queries-on-the-completeness-dirty-set):
  the matcher runs over a field's distinct values, then the ids come from those values. The index is widened to every
  field that can be mapped, auto-registered ones included. Both drain first, and **wait** for a boot drain
  rather than skip it: a match missing from the index would later look new and be tagged at once, though the
  owner chose to wait. The save settles all its matches in one transaction.
- **What the index leaves out.** It has no rows for a missing or trashed video, or for a person with no
  watchable video. The save resolves those directly, for the same reason: a restored video must find its
  waiting row.
- **Deleting a mapping**, or a tag that has some, reads the affected ids from the ledger before the cascade
  clears it, and settles them in the same transaction. A less specific mapping then takes over at once. No
  trigger flags them, so the drain would not.
- **Denied tags.** While a mapping's tag is denied, a new match gets no ledger row and a waiting one keeps
  waiting. Rows already applied stay. Lifting the denial settles that tag's mappings.

**Rejected:** settling only in the drain. It runs on some owner reads, so a person's page could show the
old tag just after a correction. **Rejected:** settling only at the write paths. A reload or a
promotion has none, and a path added later would be missed without a sign. **Rejected:** SQL triggers.
They would have to repeat the resolver. **Rejected:** a separate dirty set. It needs the same triggers on the
same tables.

Decided in: pending squash (HOLODEX-707).

## A link between similar people is stored as two mirrored rows

`similar_people (person_id, similar_id)` links two people. Each link is two rows, one per direction, written
and deleted together in one transaction. Both columns are the primary key, both cascade on delete, and a
`CHECK (person_id <> similar_id)` refuses a self-link. An index on `similar_id` serves the cascade and the
merge. There is no `source` column: every row is the owner's. What the feature does belongs to
[similar-people.md](../specs/similar-people.md).

- **Read.** A person's links are one primary-key range scan on `person_id`.
- **Merge.** Both columns are extra moved references on the person side (`idMoves`). The generic
  `UPDATE OR IGNORE` skips a row the survivor already has. It also skips, through the `CHECK`, the link
  between the two people being merged. Skipped rows cascade away with the loser, and each pair stays mirrored.
- **Orphans.** A link counts as authored data in the sweep, so a linked person is never swept.
- **Completeness and search.** No trigger: nothing reads these rows but the person page.

**Rejected:** one row per pair with the lower id first, as `entity_keep_separate` does. A merge can change
which id is lower, so the generic move would break the order and need its own SQL, and every read would have
to match either column. It saves only a second small row per link.
**Rejected:** reusing `entity_keep_separate` with a kind column. It has no foreign keys, and it records that
two names are not the same person, which says nothing about whether they are alike.

Decided in HOLODEX-696.

## Tag hierarchy is a parent pointer; the deny-list is its own table checked in the resolve spine

- **Hierarchy.** `tags.parent_tag_id` (nullable self-reference, `ON DELETE SET NULL`) is a strict
  tree. `SetTagParent` refuses self-parenting and any descendant (`ErrTagCycle`) by walking the
  subtree in the application, since SQLite cannot express the constraint. Descendants are expanded at
  query time with a `WITH RECURSIVE` CTE (`tagSubtreeQuery`), which tag browse filters use. Nothing is
  cached. Merge repoints the loser's children to the survivor through the generic `idMoves` step.
- **Deny-list.** `denied_tags(term_key, term, created_at)` blocks a bare term with no entity
  dimension. `resolveOrCreateByName` checks it (and the `model.MaxNameLen` cap) for tags only,
  returning `ErrTagDenied` / `ErrTagNameTooLong`. Every tag-creating path (scanner, manual attach,
  materialization) inherits the check and translates the sentinel itself. Denial is forward-only.

**Rejected:** a closure table or materialized path — write upkeep on every reparent and merge for a
read win this scale does not need. **Rejected:** a `denied` column on `tags` — a denied term must never
become a row.

Decided in [`f4ec870e`](https://github.com/whoiskevinrich/holodex/commit/f4ec870e).

## Categories group tags outside the identity spine, with a DB-enforced name collision

`categories(id, name)` carries `ux_categories_namekey` on the tag fold
(`replace(lower(trim(name)), ' ', '')`), and `category_tags(category_id, tag_id)` mirrors
`video_tags`: composite key, both sides `ON DELETE CASCADE`, no provenance, since the owner is the
only writer. Category CRUD lives in `internal/repo/categories.go`, not in `resolveOrCreateByName`, so
categories get no aliases, merge, near-miss or deny-list. A tag and a category may never share a
folded name: paired `BEFORE INSERT` / `UPDATE OF name` triggers on both tables
(`trg_tags_no_category_collision` and siblings) are the guarantee, and the app checks first only to
return a clean `409`. A browse category filter expands to member tag ids (`VideoFilter.CategoryIDs`).

**Rejected:** an app-only check — a future insert path that skips it breaks the invariant silently.
**Rejected:** a shared `names` table — a permanent sync obligation for a two-table rule.

Decided in [`9e586abf`](https://github.com/whoiskevinrich/holodex/commit/9e586abf).

## Film membership is an asserted link with no reconciler

A film groups videos by owner assertion. `film_videos(film_id, video_id, scene_number, is_full_film,
created_at)` has `PRIMARY KEY (film_id, video_id)` and `UNIQUE (film_id, scene_number)`; the
uniqueness relies on `NULL` being distinct, so unnumbered scenes coexist (the opposite of the
`video_people.role` sentinel). Its only writers are the owner-gated `AttachFilmVideo`,
`BulkAttachFilmVideos`, scene renumber and detach in `internal/repo/films.go`. There is no relink
function for films, so scan, enrich, decision and curation paths cannot touch the table, and nothing
prunes it. A video may belong to several films.

With `films_enabled` off, film routes, `films_fts` and the MCP film tools are not registered and no
film candidates are injected; migrations still run and decisions naming a film are kept, so
re-enabling restores the same resolution.

Decided in [`1d83511b`](https://github.com/whoiskevinrich/holodex/commit/1d83511b).

## A linked film reaches its videos only as a synthetic resolver namespace

The caller assembling a video's resolver inputs, not `internal/resolver`, injects each attached film
as enrichment-shaped candidates under namespace `film:<id>`: `collection` for every attachment, and
`title` only for an `is_full_film` link. The value is the film's canonical name
(`FilmAttachment.CanonicalName`), since writeback puts it in the file; the display spelling
(`repo.AttachFilmDisplayNames`) reaches only `FilmName`, which the page's Films section shows.
Injection happens on the media-detail read and on list tiles
(`applyBrowseTitles`, one batched `FilmsForVideos` lookup per page). Search, title sort, MCP and the
film's scene list read the file title, because full-film videos are hidden from those surfaces when
films are on.

A decision pins it as `provider:film:<id>`. `resolveDecided` and `gather` match the reserved `film:`
prefix exactly and read the canonical key directly, because a film namespace is never declared in the
mapping. When films are off, nothing is injected and the decision resolves empty through the existing
unmatched-provider path, rather than falling back to the file. How a sole film wins an undecided field
is in [field-resolution.md](field-resolution.md).

**Rejected:** films as a pseudo-provider in `metadata-sources.yaml` — runtime, unbounded rows have no
config line. **Rejected:** the film writing `Album`/`Title` directly — a video in two films would
silently overwrite instead of surfacing two candidates.

Decided in [`46e1d7a4`](https://github.com/whoiskevinrich/holodex/commit/46e1d7a4).

## A film's cast, tags and studios are read-time unions; nothing on a film writes to its videos

A film has no cast, tag or studio column. `FilmStudios` and the film cast and tag reads are live
`SELECT DISTINCT` unions over `film_videos` joined to `video_people`, `video_tags` and
`video_studios`. Provider cast for a film is never stored: the billed-but-absent set is the
enrichment shadow's `actors` minus the scene union, computed per request (`filmBilledCast`), so
clearing the provider empties it. Nothing in film enrichment writes `video_people`, decisions or
writeback jobs on attached videos, and no Person row is created for a billed performer.
`film_people_roles(film_id, person_id, role, billing_order)` is owner-asserted only
(`AddFilmPersonRole` and siblings).

**Rejected:** copying billed cast into `film_people_roles` — forces a Person row per billed name, which
fills `/people` with entities that have no footage.

Decided in [`0a32445a`](https://github.com/whoiskevinrich/holodex/commit/0a32445a).

## The film studio cascade is N independent per-video decisions and one writeback batch

The one film-to-video write path is `POST /films/{id}/studio/cascade` (`cascadeFilmStudio`). For each
`VideoIDsForFilm` video it calls `decideStudioForVideo`, the same helper the single-video studio
decision uses (collision gate, `SetDecisionChecked`, relink), always with the gate on. Each video's
decision commits on its own; a collision or error excludes only that video. The decided names of
every successful video go into one `writequeue.EnqueueMany` batch, polled and reverted through the
existing batch-status endpoints. It is film-scoped on purpose; there is no generic bulk-decide
primitive.

**Rejected:** abort on first failure — earlier videos have already committed.

Decided in [`3e481ab0`](https://github.com/whoiskevinrich/holodex/commit/3e481ab0).

## Films enrich as their own entity type; the year is an identity column filled from `release_date`

- **Entity type.** Film enrichment uses `entity_type: "film"` (`model.EnrichEntityFilm`), never
  `video`, because a film resolves with zero, one or many attached videos. The TMDB sidecar remaps
  its movie payload by entity type (`overview` → `description`, poster and backdrop as assets).
- **Vocabulary.** `description` and `release_date` are resolved film scalars. Poster and banner are
  `film_images` assets (`model.FilmImagePoster`, `FilmImageBanner`); see [images.md](images.md).
  A provider `title` is a candidate source for the synthesized `name` field (display only), and
  `aliases` is written into `entity_aliases`. Apart from `actors`, which the billed-cast read takes
  back out, every other provider key stays in the `entity_enrichment` shadow store and is not
  surfaced: film resolution does not run the
  auto-registration pass that person, studio and video resolution do (HOLODEX-579).
- **Year.** `films.year` is half the film's identity key, not a resolved field. `FillFilmYear` fills a
  blank year from the resolved `release_date` on enrich apply/clear and decision set/clear, and never
  overwrites. `SetFilmYear` is the owner's overwrite. Both share the identity collision probe; a
  collision withholds only the year write, never the enrich, which stays additive. A divergent
  `release_date` is never reconciled. The canonical `name` column is never written by a provider
  (see [entity-identity.md](entity-identity.md)).

**Rejected:** overwriting the year from a provider — silently changes identity, and with no stored
prior value clearing the provider could not restore it.

Decided in [`0a32445a`](https://github.com/whoiskevinrich/holodex/commit/0a32445a).
