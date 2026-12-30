# Entity relationships

This doc owns how entities link to videos and to each other: derived person and studio links, the
tag join with its hierarchy, deny-list and categories, person tags that follow a mapped value, and films as owner-asserted groupings of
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
(`file`, `manual` or `provider:<name>`, default `file`) borrows the `fieldsource` vocabulary but is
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

A mapping puts a tag on every person who shows a value
([provider-value-tags.md](../specs/provider-value-tags.md) owns the rules). A `person_tags` row can't say that
the owner *and* a mapping want the tag, or that two mappings do. The mappings' reasons live in their own table,
and the link stays the one answer to "is this tag on them".

- **The mapping.** `tag_mappings(id, field_key, match_kind, norm_value, value)`, unique on field, kind and
  `norm_value`. `match_kind` is `whole` or `ending`. The tags it gives are rows of
  `tag_mapping_tags(mapping_id, tag_id)`, keyed on both, each cascading. A mapping always has at least one. No
  constraint can say so, so the two writers that could leave none see to it: a save refuses, and deleting a tag
  deletes the mappings it empties in the same transaction.
- **The ledger.** `person_mapped_tags(person_id, mapping_id, tag_id, given)`, keyed on the first three columns, all
  cascading. A row is one tag of one mapping that fits this person. With `given = 1` the mapping gives them the tag
  now. With `given = 0` they are waiting for it.
- **The link.** `person_tags` gains a `source` column. `mapping` means only mappings want the tag. `manual`, the
  default, is the owner's, and always takes the row over. Three statements, run at the end of every
  transaction that touches a link, a removal or the ledger, restore the invariant for the people involved: a removal
  goes where the owner has the tag on, a `mapping` link with no `given` row or with a removal goes, and a `given` tag
  with no link and no removal gets a `mapping` link.
- **Waiting is per tag.** When the owner saves with "as each one is refreshed", an added tag gets a `given = 0` row
  on every current match with no row for it. A row that is there stays as it is, so putting back a tag never takes it
  off someone who still has it. A removed tag's `given = 1` rows stay, and a row whose tag is no longer the mapping's
  is what marks the wait to lose it. Nothing else records it. A row with `given = 0` whose tag leaves the mapping goes
  at once, since there is nothing to take off. *No* row for a tag that the applying mapping has means the match is new,
  or was skipped because the tag is denied. Either way it is given at the next settle that may, so a wait must have
  its row.
- **Outranked mappings.** While a closer mapping has any `given = 0` row on a person, the ones it outranks keep the
  rows they have there, and their own edits still reach that person. An outranked mapping with no row there never gets
  one, and counts under "more specific". When the closer mapping's last `given = 0` row goes, so do the outranked rows.
- **A refresh that would leave nothing changes nothing.** When every tag the applying mapping has is denied and still
  waiting, a refresh leaves the person's stale and outranked rows alone, as it did with one tag. Once it gives them at
  least one of its tags, both go, even if a denied tag is still waiting.
- **Removals.** `person_tag_removals(person_id, tag_id)` is written when a detached tag has a ledger row, or
  belongs to a mapping with any ledger row on that person. The mapping's other tags are untouched. A `manual` link
  always clears it, after a merge too.
- **Merge.** `person_tags` moves with `UPDATE OR IGNORE`, which would keep a survivor's `mapping` row over a
  loser's `manual` one. So a step before the move turns the survivor's row `manual` where the loser's is.
  Merging tags repoints `tag_mapping_tags`, the ledger and the removals the same way. When one mapping has both
  tags, the loser's rows collide and cascade away with it, so a step before that move turns the survivor's ledger
  row `given` where the loser's is. Without it, a merge could take the tag off someone who had it. Merging people
  moves the removals and drops the loser's ledger rows, and the survivor is settled again (next section).
- **Files.** Nothing new. A mapped tag is a `person_tags` row, so `videos.person_file_tags`
  [already records it](writeback.md#tags-written-because-of-an-actor-are-recorded-per-video-and-never-linked-from-the-file).

**Rejected:** a link row per reason (`source` in the primary key). Every tag count, search and writeback reads
one row per tag, and each would need a `DISTINCT`. **Rejected:** working mapped tags out at read time. Every
reader of `person_tags` would union a second source, and "as each one is refreshed" needs stored state anyway.
**Rejected:** a `mapping:<id>` source with no ledger. Two mappings to one tag would overwrite each other's
reason. **Rejected:** one mapping row per tag, by adding `tag_id` to the unique key. "Which mapping applies" is a
question about the match, so the editor, the list and the outranking rule would all have to regroup the rows, and one
save would write several mappings. **Rejected:** a list of tag ids in one column. It has no foreign keys, so merge,
delete and rename would each have to rewrite it. **Rejected:** working out both kinds of wait from missing rows. A
tag skipped because it is denied would look the same as one the owner chose to delay.

### From one tag per mapping to several

Migration 0086 shipped with `tag_mappings.tag_id` and one ledger row per person and mapping, whose `tag_id` was `NULL`
or the old tag while it waited. The next migration (0087, or the next free number at build) moves both without
settling anyone. `person_tags` and `person_tag_removals` are not touched.

| 0086 ledger row | becomes |
|---|---|
| `tag_id` is the mapping's own | that tag, `given = 1` |
| `tag_id` is `NULL` | the mapping's tag, `given = 0` |
| `tag_id` is another tag | that tag, `given = 1`, and the mapping's tag, `given = 0` |

Order matters, because `foreign_keys` is on and dropping `tag_mappings` would cascade into the ledger. The up
migration fills `tag_mapping_tags`, builds and fills the new ledger, swaps it in, drops `idx_tag_mappings_tag`, and
only then drops the `tag_id` column. That keeps `tag_mappings` and its ids in place.

**The down migration loses tags.** The 0086 tables hold one tag per mapping, so each mapping keeps the one with the
lowest id. Its other tags leave the mapping, and leave everyone who had them only from it, as in 0086's own down.
Hand-added tags and removals are kept.

| This person's rows for the mapping | 0086 `tag_id` |
|---|---|
| The kept tag, `given = 1` | the kept tag |
| The kept tag, `given = 0`, and a tag waiting to come off | that tag, the lowest id if there are several |
| The kept tag, `given = 0`, and none waiting to come off | `NULL` |
| No row for the kept tag, because it was denied | no row |

A mapping with one tag, whose matches have had at most one change waiting, comes back exactly as it was. SQLite can't
add a `NOT NULL` reference back to a table, so the down builds both old tables under temporary names, fills them,
drops the new ones and renames. Both directions were tried on the driver the app uses.

Decided in [`ac4d46fb`](https://github.com/whoiskevinrich/holodex/commit/ac4d46fb) (HOLODEX-707). Several tags per
mapping: pending squash (HOLODEX-709).

## Mapped tags settle where a value can move, with the completeness drain as the backstop

*Settling* a person compares their shown values with the mappings, rewrites their ledger rows and restores the
links. One function does it, given the person's resolved fields. It has two halves. The first decides which mapping
fits and writes the ledger. The second, `restoreMappedLinks`, reads only the ledger, the removals and the links, and
knows nothing of values.

- **At once.** Enrich apply and refresh, a provider clear, a decision, a curation and a merge settle the person
  after their write commits. An enrich or refresh also ends the wait on all of the person's rows, and a decision
  or curation on that field's rows only.
- **A save ends or starts waits for its own tags only.** It names the tags it adds and removes. With "now", those tags'
  waits end for this mapping and its other rows stay as they are. With "as each one is refreshed", only the added tags
  get `given = 0` rows. Either way, a save that takes off the last tag a closer mapping was waiting for puts it fully
  in force, and what it outranks goes at once.
- **Backstop.** Some changes reach many people with no write to each: a mapping-file reload, a promotion, a
  claimed key, a new provider order. They already flag
  [`completeness_dirty`](field-resolution.md#completeness-is-a-materialized-cache-invalidated-by-sql-triggers-into-a-dirty-set),
  and the drain already resolves each flagged person under `writeMu`, so it settles from that same pass. A
  drain **never ends a wait**: boot and a reload flag the whole library, which would apply every deferred
  mapping at once. Settling flags nobody, because `person_tags` has no completeness trigger.
- **No result, no change.** The drain scores nothing for a person with no watchable video. Their ledger stays
  as it is, and a video coming back flags them.
- **Matching is one Go function** over a value, never SQL. `whole` compares `query.NormValue`'s form. `ending`
  compares the last comma-separated parts, each trimmed. The most specific mapping wins per value,
  and gives all its tags.
- **Counting and saving** read the
  [person value index](field-resolution.md#a-persons-winning-values-get-a-sibling-index-computed-fields-are-rewritten-to-sql-over-their-inputs):
  the matcher runs over a field's distinct values, then the ids come from those values. The index is widened to
  every field that can be mapped, auto-registered ones included. Both drain first, and **wait** for a boot
  drain rather than skip it: a match missing from the index would later look new and be tagged at once, though
  the owner chose to wait. For the same reason, both resolve the people the index leaves out, those with no
  watchable video, directly. The save settles all its matches in one transaction. A
  preview is that transaction rolled back, always run as "now", and its numbers are the difference in `person_tags`
  before and after, for each changed tag and for any other tag that people lose to it. They can't disagree with the save.
- **Deleting a mapping**, or a tag that mappings give, reads the affected ids from the ledger before the cascade
  clears it, and settles them in the same transaction. A less specific mapping then takes over at once. No
  trigger flags them, so the drain would not.
- **Denied tags.** While a tag is denied, a new match gets no ledger row for it and a waiting one keeps waiting. Rows
  already applied stay, and the mapping's other tags settle as usual. Denying settles nobody. Lifting the denial
  settles that tag's mappings.

**Rejected:** settling only in the drain. It runs on some owner reads, so a person's page could show the
old tag just after a correction. **Rejected:** settling only at the write paths. A reload or a
promotion has none, and a path added later would be missed without a sign. **Rejected:** SQL triggers.
They would have to repeat the resolver. **Rejected:** a separate dirty set. It needs the same triggers on the
same tables.

### Calls the owner's pages make

All are owner-only. A **match** is `{"field_key", "match_kind": "whole"|"ending", "value"}`. A **mapping** is a match
plus `{"id", "label", "tags": [{"id", "name", "blocked", "tagged"}], "tagged"}`. Tags come by name, and one that only
waits to come off isn't listed. A tag's `tagged` counts the people who have it because of this mapping, and the mapping's own
counts the people who have at least one of those listed.

| Call | Body | Returns |
|---|---|---|
| `GET /admin/tag-mappings` | | `Mapping[]`, by label, then value |
| `POST /admin/tag-mappings/preview` | a match, `add: [name]`, `remove: [tag id]` | the counts below. Writes nothing |
| `PUT /admin/tag-mappings` | the same, and `existing: "now"\|"refresh"` | `{"mapping", "changed"}`. `changed` is how many people gained or lost a tag |
| `GET /admin/tag-mappings/{id}/delete-preview` | | `{"people", "tags": [{"id", "name", "lose", "keep", "keep_reason"}]}` |
| `DELETE /admin/tag-mappings/{id}` | | `{"lost"}`, the people who lost at least one tag |

Preview counts are `{"matches", "more_specific", "people", "add": [...], "remove": [...], "outranked": [...]}`.
`people` counts everyone who would gain or lose any tag, once each. At 0 the page shows no choice and sends `"now"`.

- `add`, one per name sent and in that order: `{"sent", "id", "name", "gain", "already", "removed", "saved_to_files",
  "near_miss"}`. `sent` is the text as sent, `name` the tag it leads to, and `id` is `null` for a new tag. A name that
  leads to a tag the mapping has, or to an earlier entry's, comes back too with `gain` 0, and the page drops it by `id`
  or `name`.
- `remove`: `{"id", "name", "lose", "keep", "keep_reason": "manual"|"other"|""}`.
- `outranked`: `{"id", "name", "lose"}`, tags that a less specific mapping stops giving because this one now applies.

The delete preview's `tags` has the mapping's tags and any that still wait to come off, since deleting takes both.

A save sends **what changed**, not the whole list. A full list would send back a tag that was denied after it was
mapped, and the name check would refuse the save. It would also undo a change made in another tab. An added tag that
the mapping has, a removed one it doesn't have, and a tag that is in both lists are no change. A save that would leave
no tag is a 422. Name refusals keep their status codes and gain `"tag_name"`, so the page knows which name to correct.

`GET /people/{id}` keeps its shape: `options[].mapping` is a mapping as above, and `mapped_from` is already per tag.
`GET /tags/{id}` splits its count: `tag_mapping_count` is the mappings that give the tag, and `tag_mapping_only_count`
those that give no other.

### How a calculated rule could attach later

A rule that works from something other than one value (HOLODEX-711) would decide its own matches and reuse the second
half: a ledger of its own shaped like `person_mapped_tags`, which `restoreMappedLinks` and the "why is this tag here"
read take together with it. A link's `mapping` source already means "not the owner's", and `person_tag_removals`
names no mapping, so an owner's own tag and a removal would hold against a rule too. The detach, both merges and the
settle after a tag's deletion would each have to cover the new ledger.

What stands in the way today:

- **Age in a video** belongs to one person in one video. `person_tags` has no video, and `video_tags` has one `source`
  per link, no ledger and no removals. Tagging videos needs those first, and a rescan and writeback that respect them.
- **Tag combinations** read the table they write. Settling runs when a value moves, not when a tag does, so a rule on
  tags needs a settle after every `person_tags` write, and a check that refuses rules that feed each other in a circle.

Nothing for either is built: no rule types, columns or settings.

Decided in [`ac4d46fb`](https://github.com/whoiskevinrich/holodex/commit/ac4d46fb) (HOLODEX-707). Several tags per
mapping: pending squash (HOLODEX-709).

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
