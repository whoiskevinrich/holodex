# Security perimeter

This doc owns who may reach what: the owner gate on mutations and owner-only surfaces, the signed
session cookie that carries owner identity in the browser, the network perimeter around metadata
providers (the `base_url` and `asset_hosts` allowlists), the bound on metadata-built file names, and the read gates that keep non-public
content from visitors. The provider contract itself lives in [metadata-providers.md](metadata-providers.md);
how config is loaded and layered lives in [config-and-settings.md](config-and-settings.md).

## One owner gate: `requireOwner` over an optional `ADMIN_TOKEN`

Owner identity is a single optional secret, `ADMIN_TOKEN` (env or config). `internal/api/auth.go`'s
`Auth` is the one choke point; every check goes through `Auth.authorized(r)`.

- **Token set:** owner-only routes require a credential — the `X-Admin-Token` header (compared with
  `subtle.ConstantTimeCompare`, never `==`) or a valid session cookie (next section). Missing or
  wrong is `401`.
- **Token unset:** the gate is a pass-through, so a zero-config local install behaves as owner. When
  the server also binds beyond loopback, `controlsUnauthenticated()` raises the fail-loud
  `controls_unauthenticated` signal on the activity payload.
- **Routes:** owner-only routes are mounted inside the `r.Use(h.requireOwner)` group in
  `Handlers.Mount`; adding one means mounting it there. A public handler with an owner-only branch
  (an owner-only sort or filter input) calls `requireOwnerInline`, which is the same check, renewal and
  dead-cookie clearing without the middleware wrapper. No handler hand-rolls its own token check.
- **Ungated by design:** `/healthz`, `/readyz` and `/metrics` (read-only, secret-free, needed by
  orchestrators and scrapers), `GET /capabilities`, and the `POST`/`DELETE /session` exchange.
- **Capability signal:** `GET /api/v1/capabilities` reports `owner` and `auth_required`; the SPA renders
  owner controls only from that flag and never decides owner-ness itself.
- **Other transports share it:** the MCP server calls the exported `Auth.Authorized` so it applies the
  same gate as REST on the same bind address.
- **Swap point:** real multi-user auth, if it ever lands, replaces the identity source behind `Auth`;
  call sites and the capability flag do not move.

**Rejected:** an auth framework or user/session store — a single-owner tool needs one secret, not
accounts, and the project keeps a lean `go.mod`.
**Rejected:** default-closed when no token is set — it would break the zero-config local install; the
non-loopback warning covers the exposed case instead.

Decided in [`e7495f8e`](https://github.com/whoiskevinrich/holodex/commit/e7495f8e).

## HttpOnly signed session cookie, no server-side store

The browser never holds `ADMIN_TOKEN` in a JS-readable place. It exchanges it once at
`POST /api/v1/session` (token in the `X-Admin-Token` header, never a URL or body) for the
`holodex_session` cookie; `DELETE /api/v1/session` expires it and is idempotent.

- **Value:** `base64(payload).base64(HMAC-SHA256(payload, secret))`, payload `iat|exp|class`. Never the
  raw token. Validation recomputes the HMAC (`hmac.Equal`) and checks expiry. No session table exists.
- **Secret:** derived as `HMAC-SHA256(ADMIN_TOKEN, "holodex/session/v1")`, so no new required config and
  rotating the token invalidates every session. Optional `SESSION_SECRET` overrides it to rotate
  sessions independently.
- **Attributes:** `HttpOnly`, `SameSite=Strict`, `Path=/`, bounded `Max-Age`, and `Secure` unless the
  request is plain HTTP to a loopback host (`secureCookie`), so local dev works and every exposed
  deployment gets `Secure`.
- **CSRF:** `SameSite=Strict` is the mitigation for the cookie path; the SPA and API share one origin
  ([deployment.md](deployment.md)). The header path stays CSRF-immune for scripts.
- **Lifetimes:** two server-defined classes (`sessionShortTTL` 7 days default, `sessionLongTTL` 30 days
  on `?remember=1`); the client picks a class, never a `Max-Age`. Past half-life, `maybeRenewSession`
  re-issues with the same class, capped at `sessionMaxAge` (90 days from first issue). A renewal never
  resurrects an expired cookie or upgrades its class.
- **Dead cookies:** an invalid or expired cookie counts as no credential, and the `401` response expires
  it so the browser stops resending it.
- With the gate open, `POST /session` is a `204` no-op and no cookie is ever set.

**Rejected:** `localStorage` / `sessionStorage` for the token — JS-readable, so one XSS exfiltrates it.
**Rejected:** a server-side session store keyed by an opaque cookie — it buys instant revocation at the
cost of new persistent state for one user; the 90-day cap and token rotation bound the risk instead.
**Rejected:** `SameSite=Lax` — no cross-site flow needs the cookie, so Strict's stronger guarantee is free.

Decided in [`8efa124e`](https://github.com/whoiskevinrich/holodex/commit/8efa124e).

## Provider SSRF perimeter: trust comes only from operator config

Every outbound provider request is dialled from `metadata-sources.yaml`, never from a URL found in a
provider response or a file. That file's `base_url` per source **is** the allowlist for API calls;
core never builds a request URL from provider or file data.

- **API client** (`internal/enrich/client.go`): requests go only to the source's `base_url`; cross-host
  redirects are not followed (`CheckRedirect` returns the 30x as final), at most 5 same-host hops;
  bodies capped at `maxResponseBytes` (1 MiB); request timeout bounded.
- **Untrusted responses:** values are length-capped (`maxFieldLen`) and run through `SanitizeValue`; a
  malformed response fails that one fetch, not the server. `SanitizeValue` removes control
  characters and turns a line break into a space, so a name or id can't fake an extra line. A
  `long_text` field is the one exception and keeps `\n`
  ([metadata-providers.md](metadata-providers.md#unit-separator-between-stored-multi-values)). Core holds no upstream API keys and never
  serializes a `base_url` to the client.
- **Enrichment is on demand only.** Every enrich route sits behind the owner gate and there is no
  enrichment scheduler, so provider egress only ever follows an owner action. One action isn't a
  click on an enrich control: opening a person's page can refresh providers already linked to them
  ([F22.6c](../specs/metadata-plugins.md#f226--on-demand-only)). It's a separate owner-gated `POST`
  that the page sends. Reading a person (`GET`) never calls a provider, so with an owner token set, a
  crawler, a prefetch or a visitor can't cause egress.

Decided in [`90b3b4a0`](https://github.com/whoiskevinrich/holodex/commit/90b3b4a0).

## Asset-host allowlist: `{base_url host} ∪ asset_hosts`

Provider-supplied asset URLs (portraits, logos, posters) are fetched by core synchronously during an
owner's enrich, through a per-source `AssetClient` (`internal/enrich/assets.go`).

- **Allowed hosts:** the source's own `base_url` host (implicit) plus any host the operator lists in that
  source's `asset_hosts` in `metadata-sources.yaml`. Exact host match, no wildcards. A provider can name
  only a host the operator already approved; it cannot add one. Absent `asset_hosts` means
  same-host-only.
- **Scheme:** `http` or `https` for the `base_url` host (internal sidecars), `https` required for any
  other host.
- **Guards:** cross-host redirects refused, at most 5 same-host hops, `maxAssetBytes` (16 MiB) cap,
  15 s timeout. The bytes go through the image normalizer before touching disk ([images.md](images.md)).
- **The same gate covers URLs that reach the browser.** `assetHostAllowed` also decides whether a
  provider `image_url` value may render as an `<img>` (`Service.ImageURLAllowed`) and whether a
  candidate's `image_url` survives `sanitizeImageURL`; anything else is cleared. Studio logos are
  fetched through `Service.FetchAsset` under the winning provider's allowlist.
- Asset URLs are fetch-soon: the stored artifact is the image, never a long-lived URL.

**Rejected:** trusting whatever host a provider names — a compromised provider could point core at
cloud metadata or intranet services.
**Rejected:** strict same-host only — every CDN-backed provider (TMDB serves from `image.tmdb.org`)
would have to proxy image bytes through its sidecar.
**Rejected:** providers re-hosting all bytes so core has no internet egress — kept as the escape hatch if
a fully network-isolated core becomes a requirement; today it would tax every provider author.
**Rejected:** deferring downloads to a background job or lazy-on-view — the first fights the
no-scheduler posture, the second moves egress to a public viewer-triggered GET.

Decided in [`f6c58805`](https://github.com/whoiskevinrich/holodex/commit/f6c58805).

## Rename names: metadata becomes a path component only through one builder

A file rename ([file-rename.md](file-rename.md)) is the one place a value from metadata, which may
come from a provider or a filename, reaches a filesystem path. Every name passes through one builder
in Go, and the worker runs it again on every job. The checks in the enqueue request are never
enough on their own.

- **Inputs.** A rename request carries only video ids. The folder comes from `videos.file_path`, never
  from a request or a payload. The name is built from the sanitised values the
  [spec](../specs/file-rename.md) defines (P0-4) and must contain no separator. The character and
  reserved-name rules are checked again on the **whole** built name, template text included, not
  only on each value. Braces are the one exception: the builder's own identity, edition and part
  markers and the ` {hx-<id>}` disambiguator carry them, and template text can't, so a brace in
  the built name came from the builder. The name must be valid UTF-8 and satisfy `filepath.IsLocal(name)`,
  `filepath.Base(name) == name` and `filepath.Dir(join(dir, name)) == dir`.
- **Names for files outside the library.** One route takes file names and tags from the request, not
  video ids, and answers with built names. It never opens, stats or renames anything: a name in the
  body is text, and one with a separator is refused. The body, the number of files, each name and
  each file's raw Matroska elements are bounded before they are parsed. The caller renames on its own
  machine and does its own checks there.
- **Root bound, held to the rename.** The video's folder, resolved with `EvalSymlinks`, must sit
  inside the canonical `MEDIA_PATH` (`filepath.Rel` then `filepath.IsLocal`). With symlinks followed,
  a file's canonical path can resolve outside the library; such a video is refused, never renamed in
  place. On Linux the folder is opened once (`O_DIRECTORY`) and the bound is checked on the
  descriptor's own path (`/proc/self/fd/<n>`), not on a path resolved before the open. Every
  `Lstat` and rename for the job is then made relative to that descriptor (`fstatat` with
  `AT_SYMLINK_NOFOLLOW`, `renameat2`/`renameat`). A folder swapped for a symlink can't redirect the
  rename.
  The Windows development primitive stays path-based.
- **No symlinked targets.** The current file, the target and the via name are each `Lstat`ed, and a
  symlink is refused, as maintenance's `refuseSymlink` does for its sibling files.
- **No overwrite.** The rename primitive itself refuses an existing target
  ([file-rename.md](file-rename.md#no-overwrite-rename-rename_noreplace-where-the-mount-supports-it-every-name-compared-case-folded)).
- **Templates widen nothing.** Templates are owner-written `settings`, but they only feed the
  builder. No template can name a folder, an extension or a path outside the file's own folder. The
  template rules run in the key's own validator on the settings allowlist, so every path that writes
  the key runs them. The settle window is range-checked there too.
- **Read-back is untrusted input.** An identity token read back from a name may come from any
  file in the library, not only one Holodex wrote. Its capture is limited to the provider's id
  characters (`[A-Za-z0-9_-]`, bounded length), and it reaches the provider only escaped for
  wherever the provider client places it.
- **Owner gate.** Every rename, plan, drift, lock, undo, history and template route sits behind
  `requireOwner`. The apply body is bounded with `MaxBytesReader`, and SameSite=Strict keeps a
  cross-site page from applying a plan.
- **Names stay with the owner.** Name state, history and the rename job's error never join a
  visitor's `/media` payload or an MCP tool result. A failed rename's error wraps `os` errors that
  carry both absolute paths, so it follows the writeback rule: owner reads only. The System
  activity report holds counts, never names. Server logs may carry paths, because they are the
  operator's.

**Rejected:** trusting the checks made when the plan or template is saved. Values change between
the plan and the job, and a provider value is untrusted input every time it is read.
**Rejected:** path-based renames after the root check on Linux. The check and the rename would name
the folder twice, and anything that can write the library could swap it for a symlink in between.

Decided in: pending squash (HOLODEX-602).

## Trims: an owner's name and two browser images enter a job

A trim ([file-maintenance.md](file-maintenance.md)) adds two inputs to an owner-gated route and a write
path that creates a file in the library.

- **Owner gate.** The trim enqueue, its preflight and its dismissals sit behind `requireOwner`. The
  outcome, the "trimmed from" link and the job's error join only the owner's maintenance block.
- **The edition name is one path component.** `EditionTarget` is its only way to a path, and the worker
  runs it again when the job starts. Separators, braces, control characters and leading dots are
  removed, and the whole file name must satisfy `filepath.IsLocal(name)` and
  `filepath.Base(name) == name`. The folder and stem come from `videos.file_path`, never a request.
- **Landing uses the rename primitive.** `rename.OpenFolder` holds the folder to the library bound, and
  `Folder.Move` refuses a symlink on either side and never replaces a file.
- **Captures reach ffmpeg only.** A capture must pass `jpeg.DecodeConfig`, by content, within a size
  bound. ffmpeg opens it with the demuxer and decoder forced and only the `file` protocol, so a polyglot
  can't reach another demuxer. Its folder name is 16 random bytes generated by the server, and no route
  serves that folder.
- **The journal isn't a request field.** `Stage`, `Target` and `Captures` in the queue payload are
  written only by the server. The route builds the payload field by field, and the flip route re-marshals
  its own.

**Rejected:** passing captures through the image normalizer, as a poster does. A poster's bytes reach a
media file and a served route, and a capture's reach neither. It is decoded once, scaled to 240×135 and
deleted, so re-encoding would add a generation of loss to the image the screen check compares and protect
nothing.

Decided in: pending squash (HOLODEX-613).

## A local poster image crosses no network perimeter

Embedding a `local:<kind>` poster ([writeback.md](writeback.md)) makes no outbound request. The
provider SSRF perimeter and the asset-host allowlist therefore do not apply: the guarded image
fetcher is never called and `metadata-sources.yaml` has no say. Three other guards apply instead.

- **Owner gate.** Only owner-gated routes write a frame or upload slot, choose a poster decision, or
  enqueue a writeback. The `file` and `auto` slots come from Holodex's own exiftool and ffmpeg runs
  over the media file.
- **Normalization at ingest.** Owner bytes pass the image normalizer ([images.md](images.md)) before
  they are stored, so the media file receives a Holodex-encoded JPEG, never bytes a browser sent.
- **Path confinement.** The writer builds the slot path from config, the job's video id and the closed
  kind set; no request or payload value names a file.

**Rejected:** fetching local images through the asset client with Holodex's own host allowlisted —
any provider-named URL on that host could then reach internal routes.

Decided in: pending squash (HOLODEX-599).

## Read gates: owner-ness is a request property, applied at read time

Reads of mixed public/private content are not router-gated; the handler computes
`isOwner := h.auth.authorized(r)` once and passes it down so the repo or response filter applies it.

- **Field redaction:** file-metadata fields, the file's size included, are stripped for visitors by
  `redactFileMetadataForVisitors` before a video list or detail is serialized. The MCP `get_video` tool strips the same
  fields and the raw file tags. Never wrap whole content in an owner check.
- **Detail pages:** a visitor's read of a person, studio, film or video carries only what that page draws
  ([SEC-21](#detail-pages-a-visitor-is-sent-only-what-the-page-draws)).
- **Private rows (playlists):** `playlists.visibility ∈ {private, public}`, default `private`, validated
  at the API, not by a `CHECK`. `ListPlaylists` / `GetPlaylist` take a `publicOnly` flag set from
  `!isOwner`. A visitor's request for a private id returns a `404` identical to an unknown id; a `403`
  would confirm the id exists. Visibility is checked first, ahead of any other check that could answer
  differently for a private id. Playlist mutations mount in the `requireOwner` group.
- **Smart playlists** evaluate their stored query under the reader's own posture, so an owner-only
  input on a public playlist is evaluated as a visitor `/media` call would be.
- **Trash** is decided by the shared `v.active = 1 AND v.deleted_at IS NULL` read seam, which playlist
  reads join through rather than restating.
- The ungated `/capabilities` exposes only a count (`public_playlists`), never ids or names.

Decided in [`8ea55a0e`](https://github.com/whoiskevinrich/holodex/commit/8ea55a0e).

## Query expressions are untrusted input, bounded before any lookup

An F87 `expr` ([browse-and-list-state.md](browse-and-list-state.md#boolean-queries-an-expr-key-parsed-once-in-go-compiled-through-the-builders-fragments))
arrives from visitors, shared links, stored playlists and the MCP tool alike, and every path goes
through the same parser and the same checks.

- **Caps in the parser, for owner and visitor alike:** input at most 1,000 bytes, nesting depth at
  most 8, at most 64 conditions, at most 3 stars in one value. Past a cap the parse fails before any name lookup or SQL is built.
  The SQL a valid tree compiles to is bounded by those caps, and every value is a bound parameter.
- **The canonical text has the same 1,000-byte cap**, checked at the end of canonicalisation, because
  it is what the URL and a saved playlist hold and it can be longer than the typed text. A definition
  already saved is read under a 4,000-byte cap instead, so one saved before that check, or one a merge
  rewrote to longer ids, still opens. Only the owner can supply that text, by saving a playlist or by
  `/query/parse?stored=1`. The depth, condition and star caps are the same for both.
- **Owner-only conditions** (`matched:`) are refused for a visitor by one check in `internal/query`
  that takes the caller's owner status, and every entry point calls it: `mediaFilterFor` (browse,
  `/media/ids`, smart playlist reads), the parse endpoint, smart playlist save, and the MCP
  `search_videos` tool, which builds its filter without `mediaFilterFor`. REST callers get the same
  `401` as `missing_facet`. Saving a public smart playlist whose `expr` holds an owner-only condition
  is refused, as for today's owner-only keys.
- **A person's Tags are open to visitors inside `person:( … )`**, because the person's page shows them.
  The same conditions as `GET /people?expr=` are open too, under
  [SEC-18](#people-filters-a-visitor-may-use-an-attribute-value-and-a-tag-query).
- **Name resolution answers alike for every reader.** No Tag, person or studio is hidden from
  visitors, so unknown and ambiguous names report the same way to both. Any future per-entity
  visibility must make a hidden name resolve as unknown for a visitor.

**Rejected:** a statement timeout or query-cost estimate in SQLite — the caps bound the work
structurally, with no tuning. **Rejected:** a rate limit on `/query/parse` and `/media?expr=` — the
caps bound each request, and `/search` has none either. **Rejected:** an owner check in each caller —
one forgotten caller (the MCP tool already bypasses `mediaFilterFor`) would leak owner-only results.

Decided in [`7906048d`](https://github.com/whoiskevinrich/holodex/commit/7906048d).

## Smart playlist rules: references, watch history and resolved fields stay inside the query perimeter

HOLODEX-619 adds playlist references, watch-history conditions, resolved-field conditions, relative
dates and a per-playlist cap to the query a smart playlist stores. Each one goes through the
[query perimeter](#query-expressions-are-untrusted-input-bounded-before-any-lookup) and the
[read gates](#read-gates-owner-ness-is-a-request-property-applied-at-read-time) above, not around
them. The spec cites these rules by number.

**Visibility of what a query can name**

- **SEC-1 — A reference resolves under the reader's visibility** (spec P0-3, P0-5). For a visitor, a `playlist:` condition
  naming a private playlist resolves exactly like an id that doesn't exist: same error code, same
  message, same position. It is never a `401` or `403`, because either would confirm the id. This
  holds at every entry point: `mediaFilterFor`, the parse endpoint, smart-playlist reads and the MCP
  `search_videos` tool.
- **SEC-2 — Owner-only is transitive through references** (spec P0-3, P0-5). A query is owner-only when it holds an
  owner-only condition, references a private playlist, or references a playlist whose own expansion
  is owner-only. `query.OwnerOnly` stays the single test, now with the expansion. `CheckOwner`,
  `usesOwnerOnlyInputs` and `smartPlaylistFilter` all use it, so a public playlist is refused at save
  if it would need a private reference, and reports `owner_only` at read if a reference becomes
  private later.
- **SEC-3 — Making a referenced playlist private never fails** (spec P0-3, P0-5). The visibility change goes through,
  and any public playlist that references it reads as stale `owner_only` (SEC-2), showing no results
  until the owner edits it. Deleting a referenced playlist reads as stale `missing`, as deleted
  entities already do. Owner's choice, 2026-11-01.
- **SEC-4 — Watch-history conditions and sorts are owner-only** (spec P0-8). `watched:`, `plays:` and `played:`,
  and any sort over play data, sit in the same owner-only set as `matched:` and the completeness
  sorts. A visitor can never run them, and a public playlist can never store them. A frozen snapshot stores
  no condition, only videos, so the owner may publish one (spec RD14).

**Bounding the work a stored query triggers**

- **SEC-5 — References expand under hard caps, checked before any SQL** (spec P0-3). A stored reference expands
  to the referenced playlist's definition. Two caps apply:
  - the expansion is at most 4 references deep;
  - the fully expanded tree names at most 16 distinct playlists and holds at most 256 conditions.

  The 1,000-byte, depth-8 and 64-condition parser caps still bound each stored string on its own.
  Past a cap the read reports stale `invalid` and the save is refused. Values stay bound parameters.
- **SEC-6 — Cycles are refused at save and caught at read** (spec P0-3). The save (create, or a `PATCH` of the
  query) walks the reference graph from the new definition and refuses one that reaches itself. Two
  separate edits could still close a loop between them, so expansion also keeps a visited set and
  reports stale `invalid` on a repeat. It never recurses unbounded.
- **SEC-7 — The cap is a bounded integer, validated at the API** (spec P0-2). A playlist's result cap is empty or
  an integer from 1 to 10,000, checked in the handler the way `visibility` is. It shows a visitor
  nothing beyond the match count the same query already returns in browse, because SEC-2 keeps every
  public query evaluable by a visitor.
- **Accepted:** `GET /playlists` re-counts every smart playlist on every read. Each count is bounded by
  SEC-5, and the owner alone controls how many playlists exist. Caching the counts was rejected,
  because a cache would need invalidating on every library write and every reference change.

**What a resolved-field condition may see**

- **SEC-8 — A query matches only what that reader could be shown** (spec P0-1, P0-6).
  - It compares against the resolver's winning value, never a losing candidate or a raw
    `entity_enrichment` payload. Otherwise a visitor could probe shadow values the page never
    displays.
  - A field redacted for visitors (the file-metadata fields `redactFileMetadataForVisitor` blanks)
    is an owner-only condition.
  - The mapped-field filters follow it too: `GET /facets`, the field parameters on `/media`, a playlist saved from
    them, and `fields` in the MCP `search_videos` tool. `studio` compares with the linked studio's name, which is
    what the pages show. A technical file field is never offered as a filter, to the owner either.
  - A visitor's filters and typed queries on a video's fields leave out a video whose stored values may be out of date:
    one still waiting after the request's own drain (the update that brings them up to date), or during the re-score at
    startup, which requests don't wait for. `GET /facets` leaves out its values too. The check is in the same SQL as the
    match and covers the whole filter, so a NOT can't let such a video back in. The owner's reads keep it, or a playlist
    saved from one would be short for good. **Rejected:** SEC-17's `503`. One waiting video would stop every visitor's
    filter, and the list of playlists with it.
  - The same goes for the values suggested while typing a query (`GET /query/values`), which never bring the index up
    to date themselves, and for `person:( … )`, which leaves out a video when a person credited on it is waiting. A
    condition on a person's Tags reads no stored value, so it leaves nothing out.
  - Not yet: title search and the title sort still read the title stored from the file (HOLODEX-725).
  - If a read behind the shown values fails while the index is brought up to date (the list under SEC-21), nothing is
    stored and the video, person or studio keeps waiting, so a hidden value never becomes one visitors can filter by.
  - `_`-prefixed enrichment keys are never query fields.
  - A field name reaches SQL only after a lookup in the registry's allowlist, never as text from the
    request. That includes a JSON path into stored values.
  - `released:` follows the same rule.

**The new write paths**

- **SEC-9 — Recording a play is an owner-only write** (spec P0-7). The play-recording route mounts in the
  `requireOwner` group. A visitor's playback records nothing, and the client never sends their plays.
  There is no visitor-reachable write, so it needs no rate limit beyond the owner gate.
- **SEC-10 — Play history is a minimal private record that lives as long as its video** (spec
  P0-7, P0-9).
  - A play row holds the video, a timestamp and how far playback got. It never holds an IP address,
    user agent or session id.
  - Rows are kept for as long as the video exists. There is no clear-all and no per-video clear.
  - Purging a video cascades to its plays, which is the only delete path.
  - The manual watched/unwatched mark is a separate owner-only write in the same `requireOwner`
    group as SEC-9. It sets or unsets the mark and never adds or removes a play row.
  - Play data and the mark never appear in a visitor response or a visitor MCP result.
  - Database backups include it. The owner knows that, since they hold the backups.

  Owner's choice, 2026-11-01. Rejected: automatic expiry and owner-run clearing. The record is
  already minimal, and the watched mark corrects a mistaken play without deleting history.
- **SEC-11 — The on-page editor adds no write route** (spec P0-4).
  - The definition editor saves through the existing owner-gated `PATCH /playlists/{id}` (query,
    sort, cap), and previews through the existing reads (`GET /query/parse`, `GET /media?expr=`).
  - Every write that can change what a playlist evaluates re-runs the whole check: create, a `PATCH`
    of the query, sort or cap, a change of visibility to public, and freeze. The check is
    canonicalisation, `CheckOwner`, SEC-2's public test, SEC-5's caps and SEC-6's cycle walk.
  - A change of visibility to public must apply SEC-2 transitively, not only to the playlist's own
    conditions.

**Rejected:** evaluating a referenced smart playlist under the *owner's* posture when a visitor reads
a public playlist. It would let a public playlist launder owner-only results through a private
reference. **Rejected:** a separate permission check per new field. As the query section above notes,
one forgotten caller leaks, so the new fields join the one `OwnerOnly` set.

Decided in: pending squash (HOLODEX-619).

## Field and link filters: `has:`, the enriched sort and the People and Studios filters are owner-only

HOLODEX-626 adds a `has:` condition, link and field filters on People and Studios, and an enriched
count shown as a sort and a column. All of it reads the
[`entity_field_state` cache](field-resolution.md#field-presence-and-provider-contribution-are-cached-in-entity_field_state-for-all-three-entity-types),
which records what the owner sees, including what's missing, so none of it reaches a visitor. The
spec cites these rules by number.

- **SEC-12 — `has:` and the enriched sorts join the one `OwnerOnly` set** (spec P0-8). F91's
  `decisions:` condition and Most to decide sort (`decisions_desc`) join it the same way, as do
  HOLODEX-675's Least to decide (`decisions_asc`) and the Size sorts (`size_desc`, `size_asc`):
  a file's size is already withheld from visitors, so its order is too.
  - They join `matched:`, the watch conditions and the retired completeness sorts, so every
    entry point the [query perimeter](#query-expressions-are-untrusted-input-bounded-before-any-lookup)
    names refuses them for a visitor with the same `401`.
  - A public smart playlist can't store them, directly or through a reference (SEC-2), and a frozen
    snapshot can still be published.
- **SEC-13 — The People and Studios filters are a second entry point, and one check gates it**
  (spec P0-3, P0-8).
  - Their link, field and enriched-sort parameters are URL parameters, not an `expr`, so they never
    pass through `internal/query`.
  - `listPeople` and `listStudios` call one shared check that refuses any of them for a visitor
    before any SQL, with the `401` that `missing_facet` and the completeness sorts get today.
  - They are refused, not ignored. An ignored filter would hand a visitor an unfiltered list that
    looks filtered, and it hides a handler that forgot the check.
- **SEC-14 — A field or provider name reaches SQL only as a bound value from an allowlist**
  (spec P0-1, P0-2).
  - A `has:` field, a People or Studios field condition, and the enriched sort's field set come from
    a lookup in the mapping's field list for that entity type, plus `released`, `poster`, `photo` and
    `branding`. On People and Studios that list is the entity's own fields plus the owner's stored
    promotions for that type; Media's `has:` reads the query catalogue, which carries the stored
    video promotions. They are never request text.
  - `_` keys and computed fields fail the lookup.
  - Linked binds the names `metadata-sources.yaml` declares as parameters, and
    `matched:<name>` binds its name. Neither is ever spliced into SQL.
- **SEC-15 — Visitor responses carry no link state or count** (spec P0-8).
  - The enriched count, F91's `decisions {left, link}` summary and any link state are added to a
    list or detail item only when the request is the owner's, at the same read gate as file-metadata
    redaction. The refresh that summary reads first runs on the owner's path only.
  - A visitor's JSON has no such key, not even an empty one.
  - The suggestions after `has:` and the field list behind the Filters panel are owner-only reads.

**Rejected:** a separate permission check in each list handler, for the query section's reason:
one forgotten caller leaks. **Rejected:** letting visitors use `has:` on fields a visitor
can already see. It would tell a visitor which fields the owner has left empty, and it would split
one rule into a per-field one.

Decided in [`a2cc306f`](https://github.com/whoiskevinrich/holodex/commit/a2cc306f) (HOLODEX-626).

## People filters a visitor may use: an attribute value and a tag query

F101 opens two `GET /people` filters to visitors: the clicked value (`attr` and `value`) and the tag query (`expr`).
People's pages already show visitors every value and tag these can match, so each filter answers only what reading
every page would. The spec cites these rules by number.

- **SEC-16 — The key and the value each pass one fixed test, the same for every caller.**
  - The key is trimmed and lower-cased first. It must be one a tag mapping may use (`mappableFieldKey`) and not one
    `HiddenFromVisitors` names. That excludes the name, `_` keys, bio, dates, website, computed fields and every key
    registered for another entity.
  - The value must not be blank, a link or a full date (`linkOrDate`), or over 1,000 bytes.
  - The tests read the request and the code's own field registry, never the library, the mapping file, promotions or
    provider declarations. So a refusal says nothing about this library. It is a `400` with one message.
  - A key that passes but that nobody has is an empty list, the same as a value nobody has.
  - A provider's own long-text key passes, since only the registry is read. If the owner promoted it, a typed address can
    match its text, which people's pages show in full.
  - A field added later that visitors can't see must be added to `HiddenFromVisitors`. If hiding ever becomes the
    owner's choice, that field must answer visitors with the empty list, because a refusal would then reveal the choice.
- **SEC-17 — It matches winning values only** (SEC-8), of people the list would show that visitor anyway.
  - It reads `person_resolved_values`, never `entity_enrichment`. A value that lost, was suppressed or was replaced has
    no row once its person is drained.
  - It never reads rows that may be out of date: while any person is still dirty after the request's own drain, the
    request is a `503`. The body is the same whoever is dirty and whatever was asked.
  - The list's own join on active, untrashed videos applies to the rows, the total and the letter offsets alike.
- **SEC-18 — The tag query is open to visitors as `person:( … )` already is.** It takes `tag` conditions only, under
  the same caps, through the one parse, owner check and canonicalisation. `/query/parse?list=people` no longer marks
  them owner-only. Tag names resolve alike for every reader, as they do for `/media?expr=`.
- **SEC-19 — The label is one a person's page shows.** An unpromoted key's label can come from a provider's
  declaration, which visitors have no other way to read. So the response takes it from the resolved row of one person
  who matches the value and passes the same active-video join: the lowest id, so that it doesn't change. `q` and the other
  filters don't count here, or the chip's name would change as they do. With no such person there is no label, and the
  client writes the key as words. The label is never looked up from the promotions or declarations directly.
- **SEC-20 — Owner-only inputs still refuse the whole request.** SEC-13's check runs first and is unchanged: `link`,
  `has`, `missing`, `missing_facet` and the enriched sorts are a `401` for a visitor, whatever else the request holds.
  Nothing is dropped to make the rest run, in the server or in the People page: when a visitor's URL holds `link`, `has`
  or `missing`, the page shows the refusal and asks for no list. An owner-only sort narrows nothing, so the page falls
  back to the visitor's own sort before it asks. SEC-15 holds: a visitor's rows gain no key.
- **Cost.** The attribute clause is one lookup by an index, and the label is one more and a single person's resolve. The
  key and value are bound parameters. The tag query's caps bound it as they do on `/media`, over a smaller table. The drain covers
  every dirty person, which after a promotion or a provider change can be all of them. A visitor's `person:( … )` query
  can already set off that much and more, and a repeat finds nothing to do.

**Rejected:** a `401` for a refused attribute key. It would say that the field exists and belongs to the owner.
**Rejected:** checking the key against the fields this library has. The answer would then tell visitors which ones.
**Rejected:** dropping owner-only filters from a visitor's request, for SEC-13's reason.
**Rejected:** serving stored rows when the drain can't finish, as `person:( … )` does. A person could be found by a value
the owner had just removed, for as long as the drain kept failing.

Decided in: pending squash (HOLODEX-710).

## Detail pages: a visitor is sent only what the page draws

The owner's controls on a person, studio, film or video page need more than the page shows: every source's value
for a field, the owner's choice, and how each value compares with the file. The four detail reads are public, so
hiding those in the page alone is not enough.

- **SEC-21 — One filter removes the owner's working data from a visitor's detail read.** `redactResolvedForVisitor`
  is the last step on `resolved[]` in `getPerson`, `getStudio`, `getFilm` and `getMedia`.
  - It removes the offered values, the decision, the sync and write markers, the promotion flag, removed values, and
    the names that are only on the file.
  - It copies the keys a visitor's page draws instead of blanking the others, so a key added to
    `resolver.ResolvedField` later is withheld until it is listed.
  - It runs last because completeness and the tag comparison read some of what it removes.
  - It keeps every row, even one with no value, and each value's sources: the visitor's page uses them.
  - On a video it also covers the raw file tags and raw provider values, which only the owner's source panel shows, and
    each tag's source, file status and the actors it comes from, with the suggested and taken-off tags. A person's tags
    lose their Always setting. The mapped file values (`fields`) are the owner's too, even when `resolved[]` is
    empty: a mapped value nobody removed always resolves, so what is left then is what the owner removed.
  - On a video, `video.title` is the title the page shows, not the one stored from the file. Every card a visitor
    sees takes its title the same way as browse, and the MCP video tools give the shown title (over stdio,
    which is the owner's alone, the file's).
  - On a video, person, studio or film page, on the person and studio hover cards, and wherever a card's title is
    resolved, if a read behind the shown values fails (the film links, provider values, removals, choices, promoted
    fields, attached keys, or the tags taken off a video or denied), a visitor's request fails too, as a replaced or
    removed value could otherwise show again. The owner's page still opens with what could be read. A film's stored
    year isn't filled from such a read. (The owner's person page also needs its tag mappings, and fails without them.)
  - **Accepted:** with no title to show, because the owner removed it or chose a source that has none now, a visitor gets
    the title stored from the file. A page needs a title, and the owner chose it over "Untitled video" (2027-01-01).
  - On a film the provider's billed cast is left out too: only the owner's scene coverage shows it.
  - The keys are absent, not empty, as in SEC-15. The owner's read is untouched.

**Rejected:** leaving the values out inside the resolver. It would need to know who is asking, and completeness and the
stored indexes read the same result.
**Rejected:** a separate visitor response type. Four reads and the page's shared rows would each need a second shape for
the same values.

Decided in: pending squash (HOLODEX-715).
