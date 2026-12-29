# Media ingest

This doc owns how media files become `videos` rows and how their bytes are served: the scanner
(walk, change detection, symlink policy, workers), metadata extraction, thumbnail and poster
generation and storage, HTTP Range streaming, soft-delete with its `active`/`deleted_at` read seam
and purge job, and the per-item forced refresh. Which media tools ship in the image is
[deployment.md](deployment.md); how captured tags map to canonical fields and merge with providers
is [field-resolution.md](field-resolution.md); the config keys named here are resolved as described
in [config-and-settings.md](config-and-settings.md); job-run recording is
[observability-and-jobs.md](observability-and-jobs.md).

## Incremental scan keyed on (canonical path, size, mtime)

`internal/scanner` walks `MEDIA_PATH` and feeds canonical file paths to a bounded worker pool
(`scan_workers`). Each worker `stat`s the file and compares size and second-truncated mtime with the
row from `repo.StatByPath`: no row → extract and insert; unchanged → skip with no subprocess;
differs → re-extract and `UpsertVideo`. At the end of a pass, `DeactivateExcept` sets `active = 0`
on every row not seen.

- **Triggers.** An initial pass, a periodic ticker (`scan_interval_seconds`), an `fsnotify`
  watcher that only nudges a debounced full pass (it carries no event detail), and an owner
  rescan. All are serialized by `scanMu`; the manual trigger uses `TryLock`, so repeats are dropped.
- **Mid-copy guard.** A file modified within `scan_min_age_seconds` is skipped this pass but still
  recorded as seen, so it is not deactivated.
- **Empty-walk guard.** A pass that sees zero media files skips deactivation, so a transiently empty
  mount cannot hide the library. An unchanged file on an `active = 0` row is reactivated without
  re-extraction.
- Per-file failures increment an error count and never abort the pass, but they do record the
  pass's job row as `error`, as do an unresolvable or unreadable media root (only a *subdirectory*
  is skipped) and an empty walk while active videos exist. A skipped subdirectory's rows count as
  seen, so a read error never deactivates them (see "Missing videos" below).

**Rejected:** content hashing — a full read of every file per pass is too costly at library scale.

Decided in [`3561addf`](https://github.com/whoiskevinrich/holodex/commit/3561addf).

## Moves recognised by a sampled content hash, matched after the walk

A row's identity is its id, not its path. The product rules are in
[video-identity-on-move.md](../specs/video-identity-on-move.md) (F79). This section covers the
evidence, where the match runs, and the fold.

- **The fingerprint.** `videos.content_fp` is a SHA-256 over the byte size followed by three 64 KiB
  samples: the start, the middle (offset `size/2`) and the end. A file shorter than 192 KiB is
  hashed whole. The worker computes it on every insert or re-extract, so a writeback, a flip swap or
  an outside edit refreshes it in the same pass that sees the size or mtime change. An unchanged file
  whose row has no fingerprint is fingerprinted without re-extraction. That is the lazy backfill for
  active rows: about 750 MB of seeks-and-reads across a ~4,000-file library, once.
- **Hold, then match.** A file with no row for its path is extracted and fingerprinted as usual. If
  any non-deleted row already has the same `file_size`, the result is **held** instead of inserted.
  Files with no size twin insert at once, so a first scan holds nothing. After the walk, the seen set
  defines the missing set: rows that are active but unseen, plus rows with `active = 0`, never
  soft-deleted ones. Each held file is paired with missing rows whose fingerprint matches. A
  one-to-one pair is repointed: `file_path` and the extracted facts are updated, `active = 1`, and
  `indexed_at` is untouched. Anything else inserts as new and counts as ambiguous. Repointing runs
  before `DeactivateExcept`, so a repointed row is never hidden.
- **Legacy rows.** A hidden row from before fingerprints existed has `content_fp` NULL, and its file
  is gone, so it can never get one. Such a row matches only when every recorded fact is equal: byte
  size, second-truncated mtime, duration, the stream facts (codecs, width, height, bitrate,
  container) and the captured file tags. Because only those rows have a NULL fingerprint, this rule
  retires itself as they heal or are purged.
- **The fold.** After deactivation, a reconcile query pairs each hidden row with active rows of a
  *higher* id carrying the same evidence. Pairs that are one-to-one on both sides, with no
  `entity_keep_separate('video', …)` row, are folded into the older id in one transaction under
  `writeMu` (`FoldMovedVideo`), and the newer row is then hard-deleted. A pair is held back
  while either side has a pending or running `writeback_queue` entry or a `held_originals` row;
  those jobs carry the id and the path, and a later pass folds it once they settle. The survivor
  keeps its own `indexed_at`; the newer row's insert time is the move, which is not an update.
  Everything is re-keyed *before* the delete, because the cascades and the `videos_ad_*`
  triggers remove whatever is still keyed to the newer id. The carry reuses `applyCarry` from
  duplicate videos ([entity-identity.md](entity-identity.md#duplicate-videos-are-computed-on-demand-not-queued))
  with these differences:
  - every field the newer row has an edit on goes to the newer row: the older row's edits for that
    field are cleared first. The older row was hidden from the move until now, so every edit on the
    newer row is the more recent one. Part and edition carry too, since it is the same file;
  - enrichment rows move too, and for each provider the side with the newer `fetched_at` wins
    whole, so one provider's fields never mix two fetches;
  - dismissals, writeback history and snapshots, extraction reviews, the rename journal and job
    attribution move to the older id, and the newer row's file-name state replaces the older
    row's ([file-rename.md](file-rename.md)).

  The survivor keeps its own thumbnail. The newer id's thumbnail files are left on disk, the same
  as purge leaves them.
- **Renames in flight.** A video with a pending rename-journal row counts as seen, and a file at
  that row's new name belongs to it rather than being held. A repoint that lands on a pending row's
  name finishes that row. This makes move recognition the crash net for an interrupted rename
  ([file-rename.md](file-rename.md#the-scanner-reads-the-journal-a-rename-never-takes-the-scan-lock)).
- **Reporting.** The pass's `job_runs` row carries the counts in its `detail` text (`moveDetail`),
  which the activity history already renders under a scan's numeric columns, so no new column
  or migration is needed ([observability-and-jobs.md](observability-and-jobs.md)). An
  ambiguous file declined by the scan-time match is not counted again when it reappears as an
  ambiguous fold pair in the same pass.

**Rejected:**

- **Full-file hash.** It reads every byte. The backfill would read the whole library, and so would
  every writeback refresh. This is the same cost that rules content hashing out of change detection
  above.
- **Stream-only (packet) hash via ffmpeg.** It survives metadata writeback, but it demuxes the whole
  file. Recomputing the sampled hash on each in-place change covers writeback more cheaply.
- **Size plus stream facts alone for every row.** The spec rules this out as evidence for rows that
  can carry a fingerprint. It survives only as the legacy rule, where it is the most that exists.
- **Insert, then fold.** One code path, but it creates a transient row for every move. Thumbnail
  and enrichment work would be queued for an id about to vanish, and it contradicts the spec's "no
  new video".
- **Stat the old path at match time.** No holding is needed, but a move plus a copy in one pass would
  be decided by worker order, which breaks the spec's ambiguity rule.

Decided in [`f6d72981`](https://github.com/whoiskevinrich/holodex/commit/f6d72981) (HOLODEX-568).

## Symlinks followed and deduplicated by canonical path

With `follow_symlinks` on (the default), every entry is resolved with `filepath.EvalSymlinks`, and
per-pass visited sets of canonical directories and files make each real file indexed once and
symlink loops terminate. `scan_max_depth` is a secondary recursion backstop. Targets outside
`MEDIA_PATH` are followed and indexed, so several drives can be stitched into one library. The
canonical path is what is stored in `videos.file_path`. With following off, symlinked entries are
skipped. Hardlinks have distinct canonical paths and are indexed as separate rows.

The traversal guarantee does not depend on `MEDIA_PATH` containment: every byte-serving endpoint
looks up the stored path by video id, and no client ever supplies a filesystem path.

Decided in [`3561addf`](https://github.com/whoiskevinrich/holodex/commit/3561addf).

## exiftool for tags, ffprobe for stream facts

`metadata.Extractor` runs two subprocesses per file, both with argv (no shell) and an absolute path,
so a filename cannot be parsed as a flag.

- **exiftool** (`-j -api largefilesupport=1`, plus `-ee` for Matroska/WebM so it reads level-1
  elements relocated past the first Cluster) is the only tag source. It produces title, people,
  tags, recording date and the cover-art presence flag. Every other human-meaningful tag goes to
  `Extra`, which lands in `video_metadata` (see [field-resolution.md](field-resolution.md)).
- **ffprobe** (`-show_format -show_streams`) supplies width, height, duration, codecs, bitrate and a
  normalized container label. Its values override exiftool's for those fields. An ffprobe failure
  leaves them empty and does not fail the extract.
- Matroska language suffixes (`Title-und`) are stripped from keys, so MKV SimpleTags and MP4 atoms
  share one key space. An untagged title falls back to the filename stem, a missing date to mtime.

**Rejected:** ffprobe alone — its `format_tags` coverage of encoder-specific tag locations is too
shallow.

Decided in [`3561addf`](https://github.com/whoiskevinrich/holodex/commit/3561addf).

## Only container-level Matroska tags describe the video

The intent: per-video fields come from the file's own (MOVIE/EPISODE, target 50, or untargeted)
tags; track-level tags (target 30), such as an audio track's `TITLE`, never become the video's
title, people or tags; and multi-value fields (people, tags) never inherit from collection or season
levels, which would smear a series' cast across every episode.

**A small Go reader enforces it, because neither tool can.** exiftool's Matroska module ignores
`TargetTypeValue`: only a `TagTrackUID` changes a tag's group, so one occurrence of a key wins
whatever its level. Which one has changed between versions: the first in older ones, the last in
13.25 (what the runtime image ships) and 13.59. ffprobe's `format_tags` is no better; it also ignores the level, and
there the *last* occurrence wins. Holodex's selection must not depend on either order. So for Matroska files
`internal/metadata/matroska.go` walks the Segment's level-1 elements, skipping each by size so
Clusters are never read, and decodes `Info` and `Tags` with each SimpleTag's level and binding.
`selectMatroskaTags` then rewrites exiftool's flat map by the level rule the spec states
([phase-1-mvp.md](../specs/phase-1-mvp.md), open question 2) before `mapExiftool` sees it:

- "Track/chapter tags ignored" is read as any non-zero `Tag*UID`: track, edition, chapter or
  attachment.
- A multi-value key gets every level-50 value joined, so several `ACTOR` SimpleTags all survive,
  which exiftool's flattening dropped. A substituted `DATE_*` value is given exiftool's
  `YYYY:MM:DD` form, so it parses the same.
- An `Info` element exiftool gives the same key (`Title`; `DateUTC` as `DateTimeOriginal`) keeps
  exiftool's value. Info outranks standard tags there too.
- Keys that match no SimpleTag pass through untouched. If the reader can't walk the file (an
  unknown-size Cluster, truncation), exiftool's values are used as before.

Track-bound statistics tags (`BPS`, `NUMBER_OF_FRAMES`, ffmpeg's per-track `ENCODER`) therefore no
longer reach `extra_metadata`.

**Rejected:** `exiftool -G1` and dropping `Track#` groups. It fixes track-level leaks but leaves
collection, season and chapter tags indistinguishable from the episode's own. ffprobe tags: same
blindness to level, opposite winner. A third-party EBML library: the reader needs about a dozen
element IDs, and the parse is bounded (16 MB per element) and read-only.

Decided in [`3561addf`](https://github.com/whoiskevinrich/holodex/commit/3561addf); target-level
selection in [`7a59cde6`](https://github.com/whoiskevinrich/holodex/commit/7a59cde6) (HOLODEX-536).

## Poster source slots on disk, one presenter for the served pair, a throttled generation queue

`internal/thumbnail.Manager` is one in-process instance shared by the scanner and the API. The
per-video lifecycle `videos.thumbnail_state` describes the automatic pipeline only: empty (never
attempted), `embedded`, `generated` or `failed`. An owner image is not a state.

- **Source slots.** Each image a poster can come from has its own file in `DATA_PATH/thumbnails/`, at
  `poster_width`, replaced atomically by the next image of its kind:
  - `{id}-file.jpg`: embedded cover art, pulled with `exiftool -b` at index time when the extractor
    flagged it, and on every post-write read-back.
  - `{id}-auto.jpg`: for a file without art, an ffmpeg frame at `thumbnail_seek_percent` of the
    duration, from the generation queue.
  - `{id}-frame.jpg` and `{id}-upload.jpg`: the owner's newest picked frame and newest upload,
    normalized through `personimage.NormalizeJPEG` ([images.md](images.md)).

  Kinds never share a file, so keeping the newest of each is the layout, not a rule. A
  `video_poster_sources` row per held slot (`frame`, `upload`, `automatic`: video, kind, content
  hash, frame time) carries the hash the `local:<kind>` decision token uses
  ([field-resolution.md](field-resolution.md)).
- **The served pair is a projection of the decision.** `{id}.jpg` (`thumbnail_width`) and
  `{id}-poster.jpg` (`poster_width`) are written only by `Manager.Present(id)`. It loads the
  `poster_url` decision and copies the winning slot: a `local:<kind>` decision's slot, else the `file`
  slot, else the `auto` slot. A `file` or `provider:<name>` decision presents the `file` slot, so a
  provider poster reaches the page through the file once written. A missing chosen slot falls through
  the same order. Every path that changes a slot or the `poster_url` decision (index, read-back,
  generation, frame pick, upload, upload removal, a `poster_url` decision PUT/DELETE, a written
  poster becoming the `file` decision) ends in
  `Present`, and nothing else writes the pair. `Present` leaves the pair untouched when the winning
  slot's bytes already match it, so an unchanged poster keeps its `?v=` token. Re-extracting cover art
  after a writeback therefore refreshes the `file` slot and cannot displace a chosen image.
- **Queue priority:** list responses push visible never-attempted items to the front of the queue
  (`EnqueueHigh`). Previously failed items are left to the startup sweep, so a broken file is not
  retried on every browse.
- Workers are bounded (`thumbnail_workers`). On Unix, ffmpeg runs under `nice` and `ionice -c 3`;
  on Windows it runs unthrottled. `thumbnail_backfill` selects `eager` (sweep the library) or
  `lazy` (only viewed items).
- **Upgrade.** A one-time boot backfill seeds the slots from each existing served pair by
  `thumbnail_state` (`embedded` → file, `generated` → auto), so those images are not regenerated.
  An `uploaded` row's pair becomes the upload slot plus a `local:upload` decision, and its state is
  reset to empty: the pair no longer holds its file art or frame, so the sweep extracts or generates
  those slots, while `Present` keeps showing the upload.
- **Serving:** by id, after `repo.VideoVisible`. Responses use `http.ServeContent` with
  `Cache-Control: no-cache`, so unchanged images return 304. A missing file is a 404, which the
  client treats as "not ready yet". The disk file is the cache.

**Rejected:** one shared slot with a guard in `ExtractEmbedded` that skips an uploaded poster — it
fixes one writer of a shared file; regenerate, read-back and the sweep each need the same guard, and
the next writer forgets it. **Rejected:** resolving the decision on every image GET and serving the
slot directly — a decision query per grid tile, for a choice that changes only on owner actions.
**Rejected:** DB BLOBs — they bloat SQLite and lose sendfile and validators.
**Rejected:** generating at view time — it moves the CPU spike to the moment a grid opens, adding
latency.

Hover montages are a separate tier (next section). Nothing in this section reads, waits on or
writes montage state.

Decided in [`59798d1b`](https://github.com/whoiskevinrich/holodex/commit/59798d1b); source slots and
the presenter in [`e50cec16`](https://github.com/whoiskevinrich/holodex/commit/e50cec16) (HOLODEX-599).

## Hover montages: a silent MP4 tier beside the still pipeline, owner-gated by mode

The montage ([F83](../specs/moving-thumbnails.md)) is a separate derived tier with its own state,
queue, workers, storage and routes. It sits next to the still pipeline, never inside it. The
dependency runs one way: montage code may read the still queue's stats, but `internal/thumbnail`
never imports, calls or reads anything montage-related. A later change to stills therefore needs no
montage work.

- **Package:** `internal/montage.Manager` is its own in-process instance, wired in
  `cmd/holodex` beside the thumbnail manager. It may reuse the deduplicating priority-queue type,
  but each manager owns a separate queue instance.
- **State:** a `video_montages` table (`video_id` PK, `state` of `generated` or `failed`, `error`,
  `updated_at`), where no row means never attempted. It adds no column to `videos` and no value to
  `thumbnail_state`.
- **Format:** H.264 (`yuv420p`), with no audio stream (`-an`) and `+faststart` so the first frame
  plays before the file has fully loaded.
  - It is no wider than `thumbnail_width`, at a reduced frame rate.
  - It is built by **one** ffmpeg invocation: one input-side `-ss … -t 1 -i` per sampled clip,
    joined by the `concat` filter and scaled once.
  - The clip count and the sampling span are the spec's (P0-1, P0-2). The code takes them as
    parameters and doesn't hardcode them.
  - It runs under the same `nice`/`ionice` throttle as stills.
- **Priority:** a montage worker takes a job only while the still queue reports nothing waiting.
  This is the one permitted read across the boundary. Owner requests are pushed to the front of
  the montage queue.
- **Mode:** `montage_mode` is `off`, `manual` or `automatic` (env `MONTAGE_MODE`), and its default
  is `manual`. `montage_workers` (env `MONTAGE_WORKERS`) defaults to `1`. Both are read at startup
  like the thumbnail settings; `runtime-settings.md` is the path if they ever change live.
  - **Manual:** no startup sweep, no enqueue from scans or list responses. Only the owner request
    route enqueues.
  - **Automatic:** adds a startup sweep for videos with no row, and list responses enqueue visible
    never-attempted videos.
  - **Off:** no workers start, and the request route refuses.
  - Changing mode means a restart, and the in-memory queue doesn't survive one, so the spec's "drop
    the rest of the queue" holds without extra code.
- **File changes:** only the maintenance worker's post-write hook calls `Invalidate`, which
  re-enqueues a video's montage only if a row exists. The writeback queue's hook doesn't, because a
  writeback rewrites tags, not frames. Neither goes through the thumbnail manager. Changes to the
  still alone (poster upload, still regenerate, embedded art) do not reach the montage manager at
  all.
- **Storage:** `DATA_PATH/montages/{id}.mp4`, a directory of its own, written to `.tmp` and renamed
  into place. Purge or cleanup rules for montages can therefore differ from stills.
- **Serving:** `GET /api/v1/media/{id}/montage`, by id, after `repo.VideoVisible`, through
  `http.ServeContent`. That supports Range requests (which `<video>` needs), returns 304 for an
  unchanged file, and sends `Cache-Control: no-cache`.
  - The video payload carries `montage_url` (`?v=<mtime>`) **only when the file exists**. The
    client never requests a missing montage, so there is no 404 retry loop like the still's.
- **Owner request and status:** `POST /api/v1/media/{id}/montage` (queue it) and
  `GET /api/v1/media/{id}/montage/status` (none, waiting, making, ready or failed, plus the mode)
  sit inside the `requireOwner` group. Waiting and making come from the in-memory queue, and ready
  and failed from the file and the row.
- **Progress:** the montage queue exposes its own `QueueStats` (depth, high, in flight, workers)
  plus the mode, on the activity surface and in `/metrics`. These are never merged into the
  thumbnail gauge.

**Rejected:** an animated WebP, which is 3–5× larger for the same clip, decoded on the CPU, and has
no faststart-style early first frame.
**Rejected:** a JPEG sprite sheet or storyboard. It shows stepped frames instead of motion and needs
script-driven frame stepping. It fits pointer scrubbing, which F83 leaves out of scope.
**Rejected:** cutting each clip with its own ffmpeg run and concatenating them afterwards. That
means N+1 processes plus temp files per video, instead of one process.
**Rejected:** folding montages into `thumbnail.Manager`, either as a `thumbnail_state` value or as
a second output of the still job. That couples the two lifecycles, so a still change or failure
would have to account for montages (F83 RD5).
**Rejected:** a `montage_state` column on `videos`. A table of its own leaves the hot `videos` row
untouched, and the whole tier can be dropped or rebuilt without touching still state.

Decided in [`6c9efccd`](https://github.com/whoiskevinrich/holodex/commit/6c9efccd) (HOLODEX-578).

## Video bytes streamed by id through `http.ServeContent`

`GET /api/v1/media/{id}/stream` resolves the path with `repo.PathByID`, opens it as an `*os.File`
and hands it to `http.ServeContent` with the file's mtime. The standard library handles `Range`,
`If-Range`, `206`/`Content-Range`, `Accept-Ranges` and conditional requests, and `Content-Type`
comes from the extension. Large files are never buffered whole. This governs delivery only: there
is no transcoding, so codec support is the browser's.

**Rejected:** a hand-rolled read-and-write handler — it breaks seeking and gets range math wrong.

Decided in [`3561addf`](https://github.com/whoiskevinrich/holodex/commit/3561addf).

## Soft-delete as a `deleted_at` axis orthogonal to `active`

`videos.deleted_at` (nullable ISO-8601 UTC, indexed) records owner delete intent. `active` records
disk presence and belongs to the scanner. A row is library-visible iff
`active = 1 AND deleted_at IS NULL`. `purge_at = deleted_at + delete_grace_period_seconds` is
computed and never stored, so changing the grace period reflows every pending purge.

- **The scanner never touches intent.** `index` short-circuits a soft-deleted row before change
  detection and records it as seen, so it is neither reactivated nor re-extracted.
  `UpsertVideo`'s update set omits `deleted_at`. Only the API sets or clears it; only purge removes
  the row.
- **One read seam.** `VideoFilter.build()` carries the visibility clause, so every list, count,
  search, facet, related or MCP surface built on it inherits the clause. Direct-by-id reads that
  bypass it (`GetVideo`, `PathByID`, `VideoVisible`) apply `deleted_at IS NULL` themselves, so a
  trashed item 404s when fetched, streamed or thumbnailed. Purge-side reads (`ExpiredSoftDeleted`,
  `PurgePath`) are the only code that sees soft-deleted rows. Tests enumerate every surface.

**Rejected:** storing delete in `active` — the next scan of a still-present file would reactivate
it.
**Rejected:** a separate deletion table — it adds a join to every read for no extra expressiveness.

Decided in [`6d3cb986`](https://github.com/whoiskevinrich/holodex/commit/6d3cb986).

## A dedicated `internal/purge` ticker hard-deletes expired items

`purge.Purger` runs its own ticker (`purge_interval_seconds`), independent of the scan clock, and
also runs when scanning is disabled. Each pass records a `kind = purge` job run. For each item it
removes the file first (when `delete_remove_files`), then deletes the row. `ON DELETE CASCADE` and
the FTS delete trigger clean up the junction tables and the search index. A file that is already
missing counts as success. A permission failure leaves the row soft-deleted, counts an error and
retries on the next tick, so the row is never deleted while its file survives. A grace period of 0
disables automatic purge.

**Rejected:** folding purge into the scanner — the two run on different clocks, and purge must run
with scanning off.

Decided in [`6d3cb986`](https://github.com/whoiskevinrich/holodex/commit/6d3cb986).

## Missing videos stamped by the scanner, trashed by the purge pass

The product rules are [missing-videos-to-trash.md](../specs/missing-videos-to-trash.md) (F95). Three
pieces carry them: a timestamp the scanner owns, a step in the purge pass, and a narrower deactivation.

- **`videos.missing_since`** (nullable ISO-8601 UTC) is the clock. Two triggers on `active`
  (migration 0080) keep it. The 1 → 0 edge stamps it, and any write that leaves `active = 1` clears
  it. That covers `Reactivate`, `UpsertVideo`, `RepointVideo`, the fold's survivor and any later
  path, with no call site to forget. Like `active`, it belongs to the scanner. The migration stamps
  the upgrade time on every row that is already `active = 0 AND deleted_at IS NULL`, because those
  rows have no earlier evidence.
- **Unreadable subdirectories don't deactivate.** `walkDir` records every directory below the root
  that it fails to read or resolve; a dangling link (`ErrNotExist`) counts as gone, not unreadable.
  `DeactivateExcept` then also spares rows whose `file_path` starts with one of them plus a
  separator. A permission error or a dropped network mount therefore never starts a clock, and the
  pass records "N folders couldn't be read" as an error. This is the subdirectory twin of the
  empty-walk guard.
- **The trash step runs in `purge.Purger.Sweep`**, before the expiry sweep, on the purge ticker. It
  selects `active = 0 AND deleted_at IS NULL AND missing_since <= now - missing_trash_after_days`,
  minus rows that carry owner work. For each remaining row it calls `os.Stat` on the path, and only
  `ErrNotExist` lets the row through: any other result leaves it for the next tick, as `matchHeld`
  does for moves. Surviving rows get `deleted_at = now` under `writeMu`, so from then on they are
  ordinary Trash rows on F24's clock. The counts (trashed, held back) go into the purge job row's
  `detail`, the same carrier `moveDetail` uses, so no new column is needed.
- **Owner work is one SQL predicate** (`videoOwnerWorkSQL`), shared by the trash step and the Trash
  page's held-back list so the two can never disagree. It covers the families `VideoWorkFor`
  (duplicate videos) counts: a `field_source_decisions`, `metadata_curation` or
  `facet_not_applicable` row for the video, a manual `video_tags` row, a `playlist_videos` row or a
  `film_videos` row. `entity_enrichment` deliberately doesn't count. A held-back row's summary is
  `VideoWorkFor`'s, worded as on the duplicates page.
- **The disk rule needs no reason column.** The scanner never reactivates a soft-deleted row (see
  "Soft-delete" above), so `active = 0` on a trashed row reliably means "trashed while missing".
  `purgeItem` skips `os.Remove` when the row's `active = 0`, whatever `delete_remove_files` says. The
  Trash list reads the same flag to label the row as missing. Restore of an `active = 0` row clears
  `deleted_at` and re-stamps `missing_since = now`.
- **The setting is `missing_trash_after_days`**, an integer from 0 to 3650 with default 30, where 0
  disables the step. It is an allowlisted key in the owner settings store
  ([config-and-settings.md](config-and-settings.md#promoting-a-config-value-to-an-owner-editable-runtime-setting)),
  declared by `purge.SettingKeys` with no config seed, and read from memory on each tick. The Trash
  page reads it, the outlook and the held-back list from `GET /admin/trash/missing`.

**Rejected:**

- **Trash at the end of a scan pass.** The scanner already has every missing row at hand. But it
  would stop the clock whenever scanning is off. It would also break this doc's rule that the
  scanner never writes `deleted_at` (delete intent).
- **Deriving the clock from existing columns** (`changed_at`, `indexed_at`, the last scan job row).
  `changed_at` means a content change (F12), and job rows are pruned. None of them records when a
  file disappeared.
- **A `deleted_reason` column** to tell "missing" from "owner deleted". `active` already says it,
  because nothing reactivates a soft-deleted row. A second field could drift from it.
- **A stat-only guard, with no subdirectory record.** The `ErrNotExist` stat at trash time is the
  last line of defence. Without the subdirectory record, a read error would still start clocks and
  show a false "will go to Trash" count on the Trash page for 30 days.
- **Hard-deleting missing rows directly**, without Trash. That needs a second purge path and loses
  restore. Trash already gives a grace period, an undo and a purge job.

Decided in [`c085acc3`](https://github.com/whoiskevinrich/holodex/commit/c085acc3) (HOLODEX-522).

## Per-item refresh: forced re-extract plus re-enrich as one `internal/refresh` operation

`refresh.Service.Refresh(id)` resolves the target (`repo.RefreshTarget`, distinguishing missing from
soft-deleted). It then re-reads the file through `Scanner.BuildVideoFromFile`, which has no size or
mtime check, so tag edits that preserve mtime are caught. The file layer is committed with
`UpsertVideo` before any provider call. Each provider the item is already matched to is then
re-enriched through its stored external id, never through a picker. The result is one typed
`Report` and one `kind = refresh` job run.

- A file-read failure aborts before any write; a provider failure affects only its own result. Each
  layer is written only to its own store (the invariant is [field-resolution.md](field-resolution.md)'s).
- A refresh does not take `scanMu`, so it never waits behind a library pass; racing a scan is
  redundant work, not corruption, since both write the same derived rows under `writeMu`.
- `ReExtract(id)` is the file-only half with no job run. The post-write read-back uses it (see
  [writeback.md](writeback.md)).

**Rejected:** composing the operation in the handler — one click would scatter 1 + N job rows and
leave no single report.
**Rejected:** a forced full rescan — it re-walks the whole library to sync one file.

Decided in [`7a5c03c0`](https://github.com/whoiskevinrich/holodex/commit/7a5c03c0).
