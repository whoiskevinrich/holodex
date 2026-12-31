# Browse and list state

This doc owns how a set of videos is queried, ordered and searched, where a list page keeps its
state, and how playlists hold or re-run such a set. FTS5 as the engine is in [stack.md](stack.md);
the `active` / `deleted_at` read seam every query here flows through is in
[media-ingest.md](media-ingest.md); the playlist visibility read gate and the owner-only input checks
are in [security-perimeter.md](security-perimeter.md).

## One clause builder: `VideoFilter.build()` + `orderBy()`

Every video list reads through `repo.VideoFilter`: `build()` assembles the WHERE clause (starting
with the visibility seam), `orderBy()` the ORDER BY from a whitelisted sort key. Three readers share
them, so membership and order cannot drift: `ListVideos` (paged, capped at `maxListLimit`),
`ListAllVideos` (full rows, for scans) and `ListVideoIDs` (ids only, uncapped, in order). The query string reaches a `VideoFilter` only through `videoFilterFromQuery`, wrapped by
`mediaFilterFor`, which also sets `HideFullFilmVideos` and `MissingFacets` and refuses owner-only
inputs for a visitor. It is the one path from a query to a filter for `listMedia`, `/media/ids` and
smart playlist reads. Person, tag and studio grids load through `GET /media?person=|tag=|studio_id=`
with browse's paging, not a bespoke capped endpoint, so every query-backed grid's query is a plain
`/media` filter. `sort` is validated against a fixed per-endpoint set before `orderBy()`; no raw
string reaches the ORDER BY. The client's sort vocabulary is `MEDIA_SORTS` in `web/src/lib/filters.ts`.

**Rejected:** a flag on `ListVideos` for uncapped id reads — a sibling reader over the same builder
keeps the page reader's cap intact.

Decided in [`8ea55a0e`](https://github.com/whoiskevinrich/holodex/commit/8ea55a0e).

## Seeded shuffle: `holo_shuffle(id, seed)` for paged lists, client PRNG for unpaged

A paged random sort must tile across `LIMIT`/`OFFSET` windows, which `ORDER BY RANDOM()` cannot.
`internal/db/shuffle.go` registers `holo_shuffle(id, seed)` (a splitmix64-style mix in Go) as a
deterministic scalar function at DB open, so every connection has it. `sort=random` orders by
`holo_shuffle(v.id, :seed), v.id`; the trailing `v.id` makes the order total. `seed` is an `int64`
bound parameter; the client sends its session seed (`sortPreference.svelte.ts`, `sessionStorage`)
on the API call, never in the page URL. Unpaged lists (People, Studios, Films, Tags) return canonical
order and shuffle in the client with `seededShuffle` (`web/src/lib/shuffle.ts`) under the same seed.

**Rejected:** inline arithmetic hash in SQL — lumpy distribution, untestable. **Rejected:** a
materialized per-seed ordering table — state and eviction for a cosmetic sort.

Decided in [`f483a0b9`](https://github.com/whoiskevinrich/holodex/commit/f483a0b9).

## FTS prefix queries for the filter `q` and the global search

Title search in the clause builder is `v.id IN (SELECT rowid FROM videos_fts WHERE videos_fts MATCH ?)`.
Global search (`GET /api/v1/search`, `Repo.Search`) is a separate, grouped mixed-entity reader over the
name FTS tables (`people_fts`, `tags_fts` and siblings), capped per group. Both build the MATCH
argument with `ftsPrefixQuery`: each whitespace token has `"` stripped and becomes `"token"*`, so
user input can never inject FTS5 operators and results update as the user types. The tables use
`unicode61` with `remove_diacritics=2` and are kept in sync by triggers in migrations.

**Rejected:** `LIKE '%term%'` — no tokenization, no diacritic folding, slow at library scale.

Decided in [`3561addf`](https://github.com/whoiskevinrich/holodex/commit/3561addf).

## Boolean queries: an `expr` key, parsed once in Go, compiled through the builder's fragments

F87 ([query-language.md](../specs/query-language.md)) adds AND / OR / NOT with grouping. The query is
**text**: one new filter key, `expr`, holds the F87 grammar wherever a filter travels — the page URL,
a smart playlist's stored `query`, and the MCP `search_videos` tool. `expr` is ANDed with the flat keys,
which keep their meaning, so stored queries need no `query_version` bump and every existing smart
playlist reads unchanged.

- **One implementation of the grammar, in Go** (`internal/query`): a hand-written recursive-descent
  parser to an in-memory tree (`Or`, `And`, `Not`, `Cond{field, op, value}`, `Word`). Precedence is
  NOT, then AND (adjacency), then OR. Depth, node count and input length are capped in the parser,
  before any name lookup or SQL; the values are in [security-perimeter.md](security-perimeter.md).
- **Canonicalisation binds identity.** Tag, person and studio names resolve by the identity
  lookup's own name and alias keys ([entity-identity.md](entity-identity.md)). `ExactEntityMatch`
  stops at the canonical name, so the query resolver reads the name and every alias match to tell
  ambiguity apart. Unknown or ambiguous names are typed errors carrying the input offset. A
  canonical printer writes ids (`tag:12`; a star pattern such as `tag:sci*` stays text), seconds for durations and a fixed spacing, and that
  string is what goes into the URL and the stored query. An unquoted number is an id (falling back
  to a name of those digits only when no such id exists); a name made of digits is quoted
  (`tag:"2001"`). A stored query is only parsed, never re-canonicalised, so a deleted id there is a
  stale ref rather than a digit name.
  **Bare words stay text** and resolve at read time (title FTS or exact Tag name), so a Tag created
  later widens a saved query without rewriting it.
- **Compilation reuses the flat keys' clauses.** Each per-condition clause in `build()` becomes a
  fragment function that both the flat key and the tree compiler call, so `tag:12` and `?tag=12`
  cannot drift (descendant Tags included). The compiler recurses: `And` joins with `AND`, `Or` with
  `OR`, `Not` wraps `NOT (…)`, all parenthesised, with positional args. A bare word compiles to the
  title MATCH (through `ftsPrefixQuery`) `OR` an exact-Tag subtree match. A tag or category fragment is
  `v.id IN (…)` over
  [`video_all_tags`](entity-relationships.md#a-videos-full-tag-set-is-a-view-over-its-own-tags-and-its-actors-always-tags),
  so a video's own Tags and its actors' Always Tags both match. `matched:` compiles to an
  `EXISTS` on the enrichment store's video rows for that provider, limited to declared providers for
  `any` ([field-resolution.md](field-resolution.md#field-presence-and-provider-contribution-are-cached-in-entity_field_state-for-all-three-entity-types)),
  and `has:` to an `EXISTS` on `entity_field_state` from the same section.
- **The client never parses.** `GET /api/v1/query/parse?expr=` returns the canonical string, a
  display tree with current names, and errors with offsets; chips and error marks render from it.
  The client keeps only a lexer that tells autocomplete which field it is in. The display tree is an
  output shape only, never accepted as input.
- **Existing seams carry `expr`.** Owner-only conditions are refused by one check every entry point
  calls ([security-perimeter.md](security-perimeter.md#query-expressions-are-untrusted-input-bounded-before-any-lookup)).
  `canonicalPlaylistQuery` accepts `expr` and stores its canonical form. Ids inside `expr` feed the stale-ref check, and
  `rewriteSmartPlaylistRefs` rewrites them by parse → rewrite → canonical print. `search_videos`
  gains an `expr` argument next to its existing name arguments; a tool sends names and gets back
  the canonical string, under the same limits and owner gate.

- **The People list takes the inside of a `person:( … )` bracket.** `GET /people?expr=` holds
  conditions on one person, `tag` only, parsed by the same parser starting inside the bracket and
  compiled by the same person compiler against the listed person instead of a credited one. So
  `/people?expr=tag:12` and `person:(tag:12)` cannot drift. Inside a bracket `tag` compiles to an
  `EXISTS` on `person_tags` over the tag's subtree, never to the video fragment, and its ids join the
  stale-ref check and `rewriteSmartPlaylistRefs`. `GET /query/parse?list=people` reads `expr` the same
  way, for the page's chips and errors. Both are open to visitors
  ([SEC-18](security-perimeter.md#people-filters-a-visitor-may-use-an-attribute-value-and-a-tag-query)).

**Rejected:** a flat `tag` parameter on `/people` — it can't say OR or NOT, and it would be a second
meaning of a tag filter beside the bracket's. **Rejected:** a JSON rule tree as the stored or exchanged form — a second grammar to keep in step
with the text (the smart-playlist section's rejection stands). **Rejected:** a TypeScript parser
mirroring Go's — two implementations of one grammar. **Rejected:** grouped flat keys (`tag_any`,
`tag_not`) — they cannot nest, and the spec's first query needs nesting. **Rejected:** giving `q` the
new meaning — bare words would then match Tags inside existing stored queries, a silent broadening
that needs a version bump and a rewrite.

Decided in [`7906048d`](https://github.com/whoiskevinrich/holodex/commit/7906048d).

## A clicked value is its own pair of People list keys, never an `expr` condition

F101 ([clickable-attribute-values.md](../specs/clickable-attribute-values.md)) filters People by a value clicked on a
person's page. `GET /people` takes `attr=<field key>&value=<text>`, and the People page's URL carries the same two
keys. They are ANDed with `q`, `expr` and the F90 filters in the one list builder, so the rows, the total and the
A–Z offsets can't disagree.

- **Exact match on the index.** The clause is `e.id IN (SELECT person_id …)` over
  [`person_resolved_values`](field-resolution.md#a-persons-winning-values-get-a-sibling-index-computed-fields-are-rewritten-to-sql-over-their-inputs)
  with `field_key = ?` and `norm_value = ?`. The value is normalised by `query.NormValue`, the function that wrote the
  row. The subquery stands alone, so the `(field_key, norm_value)` index can answer it. An `EXISTS` tied to each person
  invites a probe per person instead. The build checks the query plan.
- **The index must be current, or the request fails.** The request drains dirty people first, visitors included, and
  people only: a failing video or studio can't hold it up. If the boot re-score hasn't reached every dirty person, or
  the drain fails, the answer is a `503` and no rows. `person:( … )` conditions serve what is stored instead; here the
  row is the only thing between a visitor and a value the owner removed.
- **Both keys or neither.** One without the other, a key given twice, a value that normalises to nothing, or one over
  1,000 bytes is a `400`.
- **The server says which values are links.** Each resolved field of `GET /people/{id}` lists the values that can be
  filtered by. One pair of tests, on the key and on the value, picks them and also guards the request, so a link the
  page offers is never refused. They are [SEC-16](security-perimeter.md#people-filters-a-visitor-may-use-an-attribute-value-and-a-tag-query)'s,
  and the row must also pass `mappablePersonField`. The client builds the link and holds no rule of its own. Other entities' payloads don't carry the list.
- **The server names the chip.** The list response carries the attribute's label, because a reload or a shared link has
  only the key. Whose label it is, is a [security rule](security-perimeter.md#people-filters-a-visitor-may-use-an-attribute-value-and-a-tag-query) (SEC-19).
- **Back and reload reopen Details in two ways.** The person's page keeps the clicked link in SvelteKit's per-entry
  `snapshot`, so only Back to that very entry reopens it. A reload deletes that entry's snapshot on a page that isn't
  rendered on the server (`@sveltejs/kit` 3.1), so the page also saves it to sessionStorage as it unloads
  (`detailsReturn.ts`), and uses that only on a load that isn't a fresh navigation.
- `q` stays the only key that Clear keeps. The pair joins the list's restart and snapshot keys like any other filter.

**Rejected:** an exact operator in the `expr` grammar. The catalogue would have to accept unpromoted fields, for clicked
queries only, so one string would be valid or not depending on how it was made. It would also reach smart playlists
and the MCP tool, which have no use for it. **Rejected:** one key per attribute (`?nationality=British`), as Media's
mapped facets do: a provider can name a key `sort` or `q`. **Rejected:** `attr=<key>:<value>` in one key: provider keys
aren't barred from holding a colon. **Rejected:** matching in the client: the list is paged on the server.
**Rejected:** the label in the URL: anyone could then make the chip say anything.

Decided in: pending squash (HOLODEX-710).

## Related media: one endpoint, seedless `ORDER BY RANDOM()` kept out of the builder

`GET /media/{id}/related` (`Repo.Related`) returns a person block and a tag block in one response.
The tag key is the item's tag maximizing `c · (1 − c / N)` (global count `c`, active total `N`);
the person key is the highest global count. Each block's items are a `... AND v.id != ? ORDER BY
RANDOM() LIMIT ?` select. This is the project's only `ORDER BY RANDOM()`, kept local to `Related`
so the general list path stays deterministic. Rule: **seedless for single-draw fetch-and-hold,
seeded for paginated.** Stability per page view is the client holding the response.

**Rejected:** a seed for related — fetch-and-hold already gives stability.

Decided in [`296dbe1b`](https://github.com/whoiskevinrich/holodex/commit/296dbe1b).

## Resolution buckets computed at read time from width

The resolution bucket is never stored. `internal/metadata/resolution.go` holds the thresholds:
`ClassifyResolution(width)` labels a video, and `ResolutionWidthRange(bucket)` turns a
`?resolution=` filter into an index-friendly `[min, max)` width predicate. Buckets, by frame width
with a 10% downward tolerance off each nominal tier (1280 / 1920 / 3840): **SD** `< 1152`,
**HD** `1152–1727`, **FHD** `1728–3455`, **4K** `≥ 3456`. Changing a boundary is a constant edit with
no reindex. The `resolution_*` sorts order by width to match.

**Rejected:** bucketing by height — a 2.39:1 4K master (3840×1606) would read as FHD.

Decided in [`3561addf`](https://github.com/whoiskevinrich/holodex/commit/3561addf).

## List state: the URL holds the view, storage holds only preferences

`web/src/lib/listState.ts` is the one contract for every list page: each page declares a schema, and
the module provides `parse(url)`, canonical `serialize` (defaults omitted, keys sorted), `commit` and
`exitAfterRemoval`.

- **Query** keys (filters, entity-scope chips, Tags `type`, `q`) live in the URL only. `sort` lives
  in the URL and localStorage; view and density in localStorage only; the seed in the session.
- State derives **reactively from `page.url`**, not once in `onMount`, because SvelteKit reuses the
  component on a same-route navigation. `sort` precedence: URL, then storage, then default; a
  non-default resolved sort is written back into the URL.
- Storage is written only from a control's change handler, never by an effect over derived state, so
  a shared link never overwrites a preference. `commit` is the single SvelteKit `replaceState` (never
  raw `history.replaceState`).
- After a destructive action, `exitAfterRemoval(listHref)` is `history.back()` for an in-app visit,
  otherwise `goto` the bare list.

**Rejected:** storage as source of truth with the URL as mirror — shared links fight stored state,
filters reappear hidden, tabs clobber each other. **Rejected:** a `?returnTo=` param or a
sessionStorage "last list" for the removal exit — open-redirect surface or a stale second copy of
history.

Decided in [`de97c861`](https://github.com/whoiskevinrich/holodex/commit/de97c861).

## Snapshots keyed by the canonical query string; scroll survives reload

Two snapshot stores restore a list on Back, both keyed by the list's canonical query string, so a
snapshot restores only into exactly the same view:

- **`browseCache`** (`web/src/lib/browse.svelte.ts`) — the Media grid's loaded pages and scroll in a
  module-scoped store, seeded **synchronously** on mount so page height exists before the scroll
  restore (keep it synchronous). Memory only: a full reload rebuilds from the URL.
- **`listScroll`** (`createNavSnapshotRegistry`, `navSnapshot.svelte.ts`) — scroll-only slots for the
  other lists, Search and entity video grids, mirrored to `sessionStorage` under `${namespace}:${id}`.
  `take` reads memory then storage and clears both. Storage access is best-effort `try/catch`.

Both stores restore only on a **returning arrival** (HOLODEX-573). `take` always spends the
snapshot, but returns it only when `lastNavigation.type` (`web/src/lib/lastNavigation.ts`) is
`popstate` or `enter` (a reload). The root layout records that type in `onNavigate`, before the new
page mounts, because the Media grid takes its snapshot in its first `$effect`, and that can run
ahead of `afterNavigate`. A link or `goto` to a list visited earlier starts fresh.

**Rejected:** SvelteKit `snapshot` for the Media grid — serializing hundreds of videos per navigation.
**Rejected:** gating at each call site — seven `take` callers would each need the same check, and a
new list would miss it.
**Rejected:** localStorage for scroll — shared across tabs, outlives the history it restores into.

Decided in [`8d8ce859`](https://github.com/whoiskevinrich/holodex/commit/8d8ce859).

## A snapshot that holds list data is checked against one app-wide write count

Only `createNavSnapshot` snapshots carry list **data**: today that is `browseCache`. Every other list
re-fetches on mount and restores scroll alone, so a write can't leave it stale. A data snapshot
goes stale the moment any write lands, and the list can't know which writes touched it. So
freshness is not routed per mutation. `checkRedirect(res, true)` in `web/src/lib/api.ts` is the path
every successful owner write already takes, and it calls `markDataChanged()`, which bumps one
counter. `save` stamps the counter and `take` reports `stale` when it has moved. A stale restore
seeds the grid and scroll synchronously as before, then re-fetches the whole loaded range in one
request (the server's `maxListLimit` caps it) and swaps it in place. "Load more" resumes from
`videos.length`. A new list that caches data must use `createNavSnapshot` and honour `stale`; a new
write is covered as long as it goes through `checkRedirect(res, true)`, which re-auth needs anyway.

**Rejected:** invalidating or patching the snapshot at each mutation site (HOLODEX-478's
`forgetVideo`, HOLODEX-572's clear on Restore). Every write site has to know which lists might hold
its item, so a new mutation or a new entity list silently reintroduces the bug. **Rejected:** a
time-to-live on the snapshot. It still restores stale data inside the window, and it re-fetches
when nothing changed. **Rejected:** dropping a stale snapshot outright. That loses the scroll and
the loaded pages after every edit.

Decided in [`81b6edd1`](https://github.com/whoiskevinrich/holodex/commit/81b6edd1) (HOLODEX-190).

## Playlists are containers: `playlists` + `playlist_videos`, membership plus a sort

A playlist is not an entity: own tables, repo methods and handlers, no baseline, alias, external-id,
enrichment, resolver or completeness row. It borrows only the `kind:id` handle (`model.KindPlaylist`).

- `playlist_videos` is a set (`PRIMARY KEY (playlist_id, video_id)`) with a `position`.
- `playlists.sort` is any browse sort or `manual` (validated at the API against `repo.ValidSort`
  plus `manual`; no `CHECK`). Read order is `orderBy()` over the membership join; `manual` is
  `position ASC`.
- **Snapshot producer:** `POST /playlists` with `from_query` goes through the browse parser into
  `ListVideoIDs`, then one chunked `INSERT OR IGNORE` under `writeMu`, `position` = rank. A `random`
  source stores `manual` with the order on screen. `from_query` reaches SQL only as a `VideoFilter`.
- Purge removes membership rows by `ON DELETE CASCADE`; trash is decided by the read seam.

**Rejected:** an identity-spine entity — the spine reconciles several sources; a playlist has one.
**Rejected:** a tag with a flag — tags are file metadata and get written back.

Decided in [`8ea55a0e`](https://github.com/whoiskevinrich/holodex/commit/8ea55a0e).

## Smart playlists store the canonical browse query and re-run it on read

A playlist is smart iff `playlists.query IS NOT NULL`; it then has no `playlist_videos` rows, and
membership writes and `sort = manual` are refused. *Freeze* evaluates once, writes membership and
nulls `query` in one transaction.

- `canonicalPlaylistQuery` is the only writer of `query`: it rejects unknown keys, strips `sort`,
  `limit`, `offset`, `seed`, and normalizes (keys sorted, ids de-duplicated and sorted). Sort lives in
  `playlists.sort`.
- The filter grammar is persisted: `query_version` is bumped, with a migration rewriting stored
  queries, only when an existing key changes meaning. New keys and operators need no bump.
- Reads evaluate live through `mediaFilterFor`, `ListVideos` (tiles) and `ListVideoIDs` (ordered ids).
  No cache. Visibility and owner-only posture are in [security-perimeter.md](security-perimeter.md).
- Merges call `rewriteSmartPlaylistRefs` inside their transaction. At read, a dead id facet or a
  vanished mapped key yields `stale_refs` and **no evaluation**, never a silently broadened set.

**Rejected:** a structured JSON rule tree — a second grammar to keep in step. **Rejected:** a side
table of referenced ids — a second copy of the query that can drift.

Decided in [`8ea55a0e`](https://github.com/whoiskevinrich/holodex/commit/8ea55a0e).

## Playlist references inline as subqueries; the cap is a filter field

A `playlist:N` condition (F89 P0-3) compiles to `v.id IN (…)`. For a snapshot playlist that is its
`playlist_videos` rows. For a smart playlist it is that playlist's own compiled filter, ordered by
its sort and cut with `LIMIT cap` when it has a cap, so a reference sees exactly what the
referenced playlist shows.

- The api layer expands references before compiling (`playlist_refs.go`) and hands the compiler a
  map of them on `VideoFilter.Refs`. The expansion is where the loop, depth, fan-out and
  visibility rules run (SEC-1 to SEC-6 in [security-perimeter.md](security-perimeter.md)), each
  reported as a stale ref. A condition with no expanded ref compiles to false, so a gap never
  widens a set.
- Nothing is cached: a playlist reached twice is expanded twice, and SEC-5's condition count covers
  both. Each read runs one SQL statement, with every referenced playlist nested inside it.
- `playlists.cap` becomes `VideoFilter.Cap`. `CountVideos`, `ListVideos` and `ListVideoIDs` all
  apply it, so the count, each page, the run's ids and Freeze see the same capped set.
  `MatchCount` is the uncapped count for the owner's readout.
- `added:` reads `videos.added_at`, set on insert only and backfilled from `indexed_at`. Relative
  dates are kept as written and bound at compile time from `VideoFilter.Now`, in whole days of the
  server's zone.
- The editor asks whether a draft would save with `PATCH /playlists/{id}?check=1`: every rule of the save runs and nothing is written, so there is no second copy of the rules and no new route (SEC-11).

**Rejected:** materialising a smart playlist's membership for references. It would need a refresh
on every input change, the problem the resolved-values index solves for fields. **Rejected:** the
cap as a query term. Browse, links and MCP would then meet a cap they can't express.

Decided in: pending squash (HOLODEX-619).

## Runs are client-held state over an id list fetched once

Play all and Shuffle are a run (`web/src/lib/run.ts`, `runContext.ts`): a source (a query, a
playlist or a film), the source-order ids fetched once (`GET /media/ids` or the playlist's ordered
ids), and a play order. Shuffle is a seeded Fisher–Yates (`mulberry32`) in the client, so a mid-run
toggle needs no request. The run lives in `sessionStorage`; the URL carries the run id plus its
source so a lost run is rebuilt. Runs never write to the server. `playlists.play_shuffled` only tells
the client which mode to start in.

**Rejected:** server `sort=random&seed` for shuffle mode — two orders from two requests could
disagree. **Rejected:** server-side runs — a table and a write per play for per-tab state.

Decided in [`8ea55a0e`](https://github.com/whoiskevinrich/holodex/commit/8ea55a0e).
