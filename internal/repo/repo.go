// Package repo is the data-access layer: all SQL lives here so the scanner and
// API handlers work against typed methods, never raw queries (ADR-003/006).
//
// The videos/people/tags FTS5 mirrors are external-content tables kept in sync
// by triggers (migration 0001), so writes here only touch the base tables.
package repo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"holodex/internal/fieldsource"
	"holodex/internal/model"
	"holodex/internal/query"
)

// ErrNotFound is returned by single-row getters when no row matches.
var ErrNotFound = errors.New("not found")

// Repo is the data-access layer. SQLite permits only one writer at a time, so
// concurrent scanner workers are serialized through writeMu to avoid SQLITE_BUSY
// (ADR-003/018). Reads are not locked — WAL allows them to run concurrently.
type Repo struct {
	db      *sql.DB
	writeMu sync.Mutex
	// galleryCap overrides the per-person 'extra' gallery cap (PERSON_GALLERY_MAX,
	// F25). Zero means "unset" — GalleryCapValue then falls back to GalleryCap so a
	// bare New(db) (tests, MCP stdio) keeps the built-in default.
	galleryCap int
	// promotions caches field_promotions rows keyed by entity type behind an atomic
	// pointer (F44 follow-up, mirrors enrich.Service.fieldHints) — lazily loaded and
	// invalidated on SetPromotion/ClearPromotion, so the per-detail-resolve visitor
	// read path never queries the table.
	promotions atomic.Pointer[map[string][]PromotionRow]
	// claims caches field_claims rows keyed by entity type behind the same atomic
	// pointer idiom as promotions (F49, ADR-074) — lazily loaded and invalidated on
	// SetClaim/ClearClaim, so the per-detail-resolve visitor read path never queries
	// the table.
	claims atomic.Pointer[map[string][]ClaimRow]
	// providers is the provider names metadata-sources.yaml declares (field-resolution.md,
	// entity_field_state "Linked"): `matched:` counts only these, so an internal
	// namespace such as filename parsing never makes a video linked.
	providers atomic.Pointer[[]string]
	// personValues resolves people's shown values for mapped tags (tag_mappings.go).
	personValues PersonValuesFunc
}

func New(db *sql.DB) *Repo { return &Repo{db: db} }

// SetDeclaredProviders records the declared provider names, at boot and on each
// sources reload.
func (r *Repo) SetDeclaredProviders(names []string) {
	names = slices.Clone(names)
	r.providers.Store(&names)
}

// DeclaredProviders is the last SetDeclaredProviders list; none before the first call.
func (r *Repo) DeclaredProviders() []string {
	if p := r.providers.Load(); p != nil {
		return *p
	}
	return nil
}

// SetGalleryCap overrides the per-person 'extra' gallery cap (F25). A value < 1 is
// ignored, leaving the built-in default. Called once at startup from config.
func (r *Repo) SetGalleryCap(n int) {
	if n >= 1 {
		r.galleryCap = n
	}
}

// GalleryCapValue is the effective per-person gallery cap: the configured override
// or the built-in GalleryCap default. Exposed so the API can advertise it to the SPA.
func (r *Repo) GalleryCapValue() int {
	if r.galleryCap >= 1 {
		return r.galleryCap
	}
	return GalleryCap
}

// timeLayout is the storage format for timestamps (ISO-8601, UTC).
const timeLayout = time.RFC3339

// maxListLimit bounds any caller-supplied page/result limit before it's used as both a
// SQL LIMIT and a slice capacity hint. Without this cap, a request like
// GET /media?limit=999999999 would flow straight into make([]T, 0, limit) and attempt an
// excessive allocation (CodeQL: "Slice memory allocation with excessive size value").
const maxListLimit = 1000

// MaxListLimit exports maxListLimit for the handlers that page a list in Go rather than
// in SQL (the owner queues, HOLODEX-587), so both clamp to the same ceiling.
const MaxListLimit = maxListLimit

// ---------------------------------------------------------------------------
// Write path (scanner)
// ---------------------------------------------------------------------------

// VideoStat is the minimal row the scanner reads to decide whether a file needs
// re-extraction (ADR-018). Active lets the change-detection fast-path notice a row
// that was deactivated (e.g. by a transient empty walk) so it can be reactivated
// without re-extraction when the file reappears unchanged (issue #26).
type VideoStat struct {
	ID     int64
	Size   int64
	Mtime  time.Time
	Active bool
	// Deleted is true when the owner soft-deleted the row (F24, ADR-037). The
	// scanner short-circuits a soft-deleted row before the change-detection
	// fast-path so a delete is never undone by a re-scan of a still-present file.
	Deleted bool
	// FileTagsKnown is false while videos.file_tags or videos.file_cast is NULL —
	// the row predates migration 0054 or 0079 and its file has never been re-read.
	// The fast-path treats that as changed so the next scan fills both once
	// (HOLODEX-468, ADR-111 D1, F72 P0-6).
	FileTagsKnown bool
	// FingerprintKnown is false while videos.content_fp is NULL. The scanner
	// fingerprints such a row's unchanged file without re-extracting it (F79).
	FingerprintKnown bool
}

// StatByPath returns the stored (id, size, mtime, active, deleted, file-tags
// known, fingerprint known) for a canonical path, or ok=false if the file has
// never been indexed.
func (r *Repo) StatByPath(ctx context.Context, path string) (VideoStat, bool, error) {
	var (
		st       VideoStat
		mtimeStr string
	)
	err := r.db.QueryRowContext(ctx,
		`SELECT id, file_size, file_mtime, active, deleted_at IS NOT NULL,
		        file_tags IS NOT NULL AND file_cast IS NOT NULL, content_fp IS NOT NULL
		   FROM videos WHERE file_path = ?`, path,
	).Scan(&st.ID, &st.Size, &mtimeStr, &st.Active, &st.Deleted, &st.FileTagsKnown, &st.FingerprintKnown)
	if errors.Is(err, sql.ErrNoRows) {
		return VideoStat{}, false, nil
	}
	if err != nil {
		return VideoStat{}, false, fmt.Errorf("stat by path: %w", err)
	}
	st.Mtime, _ = time.Parse(timeLayout, mtimeStr)
	return st, true, nil
}

// UpsertVideo inserts or updates a video and fully replaces its people, tags,
// and raw metadata associations, in a single transaction. Returns the video id.
func (r *Repo) UpsertVideo(ctx context.Context, v *model.Video, extra []model.ExtraMetadata) (int64, error) {
	r.writeMu.Lock()
	defer r.writeMu.Unlock()

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback() //nolint:errcheck // no-op after Commit

	now := time.Now().UTC().Format(timeLayout)
	args := append([]any{v.FilePath}, fileLayerArgs(v)...)
	args = append(args, now, v.ContentFP, now, now)

	// Upsert the base row by unique file_path. Every SET expression reads the
	// row as it was, so the indexed_at CASE compares the old size and mtime.
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO videos (file_path, `+fileLayerList("")+`, indexed_at, content_fp, active, added_at, changed_at)
		VALUES (?, `+placeholders(len(fileLayerColumns))+`, ?, NULLIF(?, ''), 1, ?, ?)
		ON CONFLICT(file_path) DO UPDATE SET
			`+fileLayerSet(func(c string) string { return "excluded." + c })+`,
			indexed_at   = CASE WHEN videos.file_size IS excluded.file_size
			                     AND videos.file_mtime IS excluded.file_mtime
			                    THEN videos.indexed_at ELSE excluded.indexed_at END,
			changed_at   = CASE WHEN videos.file_size IS excluded.file_size
			                     AND videos.file_mtime IS excluded.file_mtime
			                    THEN videos.changed_at ELSE excluded.changed_at END,
			content_fp   = excluded.content_fp,
			active       = 1`,
		// indexed_at is "when the file itself last changed" (F12.7): a re-upsert of an
		// unchanged file — manual refresh, the file_tags backfill, a re-extract — keeps
		// it, so the Updated sort only moves on a real change (HOLODEX-567).
		// added_at is set on the INSERT only, so it never moves (F89 P0-1). A changed file
		// also moves changed_at, which the drain moves for every other change (F89 RD2).
		// NB: deleted_at is deliberately NOT in the UPDATE set — a soft-deleted row
		// whose file changes on disk stays soft-deleted (F24/ADR-037). The scanner
		// also short-circuits soft-deleted rows before reaching here.
		args...,
	); err != nil {
		return 0, fmt.Errorf("upsert video: %w", err)
	}

	// Resolve the id by the unique file_path rather than LastInsertId(): on the
	// ON CONFLICT update path the latter reflects the connection's last INSERT —
	// which may be an unrelated row (e.g. an enrichment write between scans) — so
	// it can return the wrong id. The unique-key lookup is always correct.
	var id int64
	if err := tx.QueryRowContext(ctx,
		`SELECT id FROM videos WHERE file_path = ?`, v.FilePath).Scan(&id); err != nil {
		return 0, fmt.Errorf("resolve video id: %w", err)
	}

	if err := replaceAssociations(ctx, tx, id, v.Tags, extra); err != nil {
		return 0, err
	}
	if err := recordFileTags(ctx, tx, id, v.Tags); err != nil {
		return 0, err
	}
	if err := recordFileCast(ctx, tx, id, extra); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit upsert: %w", err)
	}
	return id, nil
}

// replaceAssociations clears and re-links tags and raw metadata for a video so
// re-extraction is idempotent. People are NOT written here (ADR-072 P0-3):
// video_people is derived from resolved person-typed fields by
// RelinkVideoPeople/RelinkVideoEntity, called post-commit by the scanner via
// SetRelinker — the sole writer of that table. Tags remain raw-extraction
// (documented asymmetry, ADR-053/ADR-072).
func replaceAssociations(ctx context.Context, tx *sql.Tx, videoID int64, tags []model.Tag, extra []model.ExtraMetadata) error {
	// Scoped to source=fieldsource.File (ADR-075 D3): a manually-attached or
	// enrichment-materialized tag must survive every future rescan, since the
	// file on disk has no way to re-supply it if this delete ever widened back
	// to unconditional.
	tagDelete := fmt.Sprintf(`DELETE FROM video_tags WHERE video_id = ? AND source = '%s'`, fieldsource.File)
	// A tag the owner took off this video stays off, whatever it is called now (F102 P0-5).
	tagInsert := fmt.Sprintf(`INSERT OR IGNORE INTO video_tags (video_id, tag_id, source)
		SELECT ?1, ?2, '%s' WHERE NOT EXISTS (
			SELECT 1 FROM video_tag_removals WHERE video_id = ?1 AND tag_id = ?2)`, fieldsource.File)

	for _, stmt := range []string{
		tagDelete,
		`DELETE FROM video_metadata WHERE video_id = ?`,
	} {
		if _, err := tx.ExecContext(ctx, stmt, videoID); err != nil {
			return fmt.Errorf("clear associations: %w", err)
		}
	}

	// A tag the owner removed from this video stays off it while the file still
	// carries it (HOLODEX-614): its spellings are suppressed in the video's genres.
	suppressed := map[string]bool{}
	rows, err := tx.QueryContext(ctx,
		`SELECT norm_value FROM metadata_curation
		 WHERE entity_type = ? AND entity_id = ? AND field_key = ? AND action = ?`,
		model.EnrichEntityVideo, videoID, genresField, CurationSuppress)
	if err != nil {
		return fmt.Errorf("suppressed tags: %w", err)
	}
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			rows.Close()
			return err
		}
		suppressed[n] = true
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	// Tags resolve through the shared name-identity spine (F43, ADR-061) so
	// case/whitespace variants converge and a merged-away name routes to the
	// canonical entity — the merge survives re-scans.
	// A name Holodex put on the file only because of an actor is not the video's own tag
	// (F98 P0-3). This is the one place file names become links, so the one place it is checked.
	recorded, err := personFileTags(ctx, tx, videoID)
	if err != nil {
		return err
	}
	fromPeople := PersonFileTagKeys(recorded)
	for _, t := range tags {
		if suppressed[curationNorm(t.Name)] || fromPeople[TagNameKey(t.Name)] {
			continue
		}
		// A denied, oversized, or category-colliding term is skipped silently
		// (ADR-075 D2/item 11; ADR-078 D3): the scanner has no owner present to
		// surface a rejection to, unlike the manual-attach endpoint (422/400/409).
		tid, err := resolveOrCreateByName(ctx, tx, model.EntityTag, t.Name, "")
		if errors.Is(err, ErrTagDenied) || errors.Is(err, ErrTagNameTooLong) || errors.Is(err, ErrTagNameCollidesWithCategory) {
			continue
		}
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, tagInsert, videoID, tid); err != nil {
			return fmt.Errorf("link tag: %w", err)
		}
	}
	for _, m := range extra {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO video_metadata (video_id, source_key, value) VALUES (?, ?, ?)`,
			videoID, m.SourceKey, m.Value); err != nil {
			return fmt.Errorf("insert metadata: %w", err)
		}
	}
	return nil
}

// DeactivateExcept marks active=0 for every active video whose id is not in
// seenIDs, returning the number deactivated (ADR-018 removal reconciliation).
// Rows whose file_path starts with any of spare are left alone: spare holds the
// directories the walk couldn't read, each ending in a path separator, so a read
// error never makes a video missing (F95 P0-3). The missing_since clock is
// stamped by a trigger on the 1 -> 0 edge (migration 0080).
func (r *Repo) DeactivateExcept(ctx context.Context, seenIDs []int64, spare []string) (int64, error) {
	r.writeMu.Lock()
	defer r.writeMu.Unlock()

	// A video mid-rename counts as seen: its file may be between names (F86, file-rename.md).
	// A soft-deleted row is the owner's to settle: leaving its active flag alone keeps
	// active = 0 on a trashed row meaning "trashed while missing" (F95 P0-8), so a file
	// the owner deleted while present is still removed by purge.
	q := `UPDATE videos SET active = 0 WHERE active = 1 AND deleted_at IS NULL
		AND id NOT IN (SELECT video_id FROM file_renames WHERE state = 'pending')`
	var args []any
	if len(seenIDs) > 0 {
		q += ` AND id NOT IN (` + placeholders(len(seenIDs)) + `)`
		args = append(args, toAnySlice(seenIDs)...)
	}
	// substr/length count characters on both sides, so a multibyte path compares correctly.
	for _, dir := range spare {
		q += ` AND substr(file_path, 1, length(?)) <> ?`
		args = append(args, dir, dir)
	}
	res, err := r.db.ExecContext(ctx, q, args...)
	if err != nil {
		return 0, fmt.Errorf("deactivate missing: %w", err)
	}
	return res.RowsAffected()
}

// Reactivate flips active=1 for a single row whose file has reappeared unchanged
// (issue #26). It is the cheap counterpart to a full re-index: the metadata is
// already current (size + mtime matched), so the scanner only needs to undo a
// prior deactivation, no ffprobe/exiftool re-extraction.
func (r *Repo) Reactivate(ctx context.Context, id int64) error {
	r.writeMu.Lock()
	defer r.writeMu.Unlock()

	if _, err := r.db.ExecContext(ctx,
		`UPDATE videos SET active = 1 WHERE id = ?`, id,
	); err != nil {
		return fmt.Errorf("reactivate: %w", err)
	}
	return nil
}

// SetContentFingerprint stores the content fingerprint of a row whose file is
// unchanged but was never fingerprinted: the scanner's lazy backfill (F79). It
// touches nothing else, so indexed_at and the extracted facts stay as they are.
func (r *Repo) SetContentFingerprint(ctx context.Context, id int64, fp string) error {
	r.writeMu.Lock()
	defer r.writeMu.Unlock()

	if _, err := r.db.ExecContext(ctx,
		`UPDATE videos SET content_fp = ? WHERE id = ?`, fp, id,
	); err != nil {
		return fmt.Errorf("set content fingerprint: %w", err)
	}
	return nil
}

// ---------------------------------------------------------------------------
// Read path (API)
// ---------------------------------------------------------------------------

// hideFullFilmVideosClause excludes videos marked as representing their film's
// entire runtime (RD6/HOLODEX-282). Shared between VideoFilter.build() and
// randomSiblings, which can't use VideoFilter directly (see its own doc comment)
// but must apply the identical predicate — a single definition keeps them in sync.
// A film in Trash stands in for nothing (F78), so its full-film files show again.
const hideFullFilmVideosClause = "NOT EXISTS (SELECT 1 FROM film_videos fv JOIN films f ON f.id = fv.film_id WHERE fv.video_id = v.id AND fv.is_full_film = 1 AND f.deleted_at IS NULL)"

// VideoFilter expresses the browse/search query (F4). Zero-valued fields are
// ignored. People/Tags use AND semantics: a video must match every selected id.
type VideoFilter struct {
	Query     string
	PersonIDs []int64
	// PersonIDsAny matches videos credited to ANY of these people (OR), unlike
	// PersonIDs which ANDs. Used by global search to fold a matched person's media
	// (incl. alias matches) into the results (F23, ADR-036).
	PersonIDsAny []int64
	TagIDs       []int64
	// StudioIDs matches videos linked to ALL of these studios (AND), like TagIDs —
	// the entity-backed browse facet filter ?studio_id (F38, ADR-053).
	StudioIDs []int64
	// StudioIDsAny / TagIDsAny are PersonIDsAny for studios and tags: ANY-of (OR),
	// used by global search to fold a matched studio's or tag's media into the
	// results (F43 P0-9, HOLODEX-511). TagIDsAny is descendant-inclusive like TagIDs.
	StudioIDsAny []int64
	TagIDsAny    []int64
	// CategoryIDs matches videos tagged with ANY member tag of ALL of these
	// categories (AND across categories, OR within one category's member
	// tags) — the browse-page "Categories" facet (HOLODEX-240, ADR-078 D2).
	// Expands to member tag ids at query time via category_tags; no new
	// filtering primitive beyond the TagIDs EXISTS(...) clause shape below.
	CategoryIDs                    []int64
	DurationMinSec, DurationMaxSec int
	WidthMin, WidthMax             int
	YearMin, YearMax               int
	// DateFrom/DateTo are inclusive ISO dates (YYYY-MM-DD) matched against
	// recorded_at — finer-grained than Year*, used by the MCP search tool (F10.2).
	DateFrom, DateTo string
	// MappedFilters constrain by configurable mapped fields (F20.5); each must
	// match (AND), like People/Tags.
	MappedFilters []MappedFilter
	// SkipOutOfDate leaves out a video whose resolved_values rows may be out of date, when
	// the filter reads them: a visitor's read, which must not match a value the owner has
	// just replaced or removed (SEC-8). The owner's reads keep such videos, so a list saved
	// from one is complete.
	SkipOutOfDate bool
	// UnattachedToAnyFilm excludes videos already attached to any film (F56) —
	// the film→video picker's default scope (design handoff §4).
	UnattachedToAnyFilm bool
	// ExcludeAttachedToFilmID excludes videos already attached to this specific
	// film (F56) — keeps a film's video-candidates picker from re-offering
	// videos it already owns. Ignored when zero.
	ExcludeAttachedToFilmID int64
	// HideFullFilmVideos excludes videos marked as representing their film's
	// entire runtime (film_videos.is_full_film) — the RD6 subtractive hide
	// (HOLODEX-282): set from h.filmsEnabled by every list surface (browse,
	// search, EntityVideos-backing person/studio/tag reads). The video's own
	// detail page (GetVideo) is unaffected — it stays reachable by direct URL.
	HideFullFilmVideos bool
	Limit, Offset      int
	// Sort is a canonical sort key (F12.1); empty/unknown falls back to
	// newest-indexed-first. See orderBy for the allowed set.
	Sort string
	// Seed parameterizes the "random" sort's deterministic shuffle (ADR-045): a
	// fixed seed makes holo_shuffle(id, seed) a stable order, so LIMIT/OFFSET
	// pages tile without duplicate or skipped rows. Ignored unless Sort=="random".
	Seed int64
	// MissingFacets restricts to videos whose materialized completeness row
	// (entity_completeness_missing, ADR-099 D3) lacks every listed canonical —
	// AND semantics, like TagIDs/StudioIDs. The browse "Missing facet" chip.
	MissingFacets []string
	// IDs restricts to exactly these video ids (any order; the sort still
	// applies). The completeness drain's "only the dirty ones" read.
	IDs []int64
	// Expr is a canonical F87 query (internal/query), ANDed with every key above
	// (browse-and-list-state.md, "Boolean queries"). The caller has parsed it,
	// canonicalised it and run its owner check; nil means none.
	Expr query.Node
	// Refs are the playlists Expr's `playlist:` conditions name, keyed by id (F89 P0-3),
	// expanded and checked by the caller.
	Refs map[int64]*PlaylistRef
	// Cap keeps only the first Cap matches in Sort order (F89 P0-2): the count, every
	// page and the id list all see the capped set. Zero is no cap.
	Cap int
	// Now is the clock relative dates count from; zero is the current time.
	Now time.Time
}

// MappedFilter matches videos that show Value for the mapped field Field (F20.5): a winning
// value, never one the owner replaced or removed (SEC-8). Value is in query.NormValue's form,
// except for studio, which is a studio's name. An empty Value matches nothing.
type MappedFilter struct {
	Field string
	Value string
}

// videoUpToDate is true of a video whose resolved_values rows are what its page shows.
const videoUpToDate = "NOT EXISTS (SELECT 1 FROM completeness_dirty cd WHERE cd.entity_type = '" + model.EnrichEntityVideo + "' AND cd.entity_id = v.id)"

// creditsUpToDate is true of a video whose credited people's person_resolved_values rows
// are what their pages show.
const creditsUpToDate = "NOT EXISTS (SELECT 1 FROM video_people vp JOIN completeness_dirty cd ON cd.entity_type = '" + model.EnrichEntityPerson +
	"' AND cd.entity_id = vp.person_id WHERE vp.video_id = v.id)"

// readsResolvedValues reports whether f, or a playlist it names, matches on the
// resolved-value index, and on the people's one (`person:( … )`).
func (f VideoFilter) readsResolvedValues() (videos, people bool) {
	read := func(g VideoFilter) {
		videos = videos || slices.ContainsFunc(g.MappedFilters, func(mf MappedFilter) bool { return mf.Field != query.FieldStudio })
		if g.Expr == nil {
			return
		}
		for _, c := range query.Conds(g.Expr) {
			if c.InPerson {
				people = people || c.Kind != "" // a person's Tags have no kind, and aren't in the index
			} else {
				videos = videos || c.Kind != "" || c.Field == query.FieldReleased
			}
		}
	}
	read(f)
	for _, ref := range f.Refs {
		read(ref.Filter)
	}
	return videos, people
}

// mappedFilterClause reads the resolved-value index, which the caller has drained. Studio
// isn't in it: the pages show the linked studio, so the filter follows the link.
func mappedFilterClause(mf MappedFilter) (string, []any) {
	if mf.Value == "" {
		return "0", nil
	}
	if mf.Field == query.FieldStudio {
		return "EXISTS (SELECT 1 FROM video_studios vs WHERE vs.video_id = v.id AND vs.studio_id IN (" + studioByNameQuery + "))",
			[]any{mf.Value, mf.Value}
	}
	return "EXISTS (SELECT 1 FROM resolved_values rv WHERE rv.video_id = v.id AND rv.field_key = ? AND rv.norm_value = ?)",
		[]any{mf.Field, mf.Value}
}

// studioByNameQuery selects the studio whose name or alias is the bound name, given twice.
var studioByNameQuery = fmt.Sprintf(
	`SELECT id FROM studios WHERE %s = %s UNION SELECT entity_id FROM entity_aliases WHERE entity_type = '%s' AND alias_key = %s`,
	nameKeyExpr(model.EnrichEntityStudio, "name"), nameKeyExpr(model.EnrichEntityStudio, "?"),
	model.EnrichEntityStudio, nameKeyExpr(model.EnrichEntityStudio, "?"))

// orderBy maps the sort key to a safe ORDER BY clause (whitelist — the key is
// never interpolated) plus any bound args the clause needs. The id tiebreaker
// keeps pagination stable. "Resolution" sorts by width, consistent with the
// width-based resolution buckets (ADR-012). "random" orders by the deterministic
// holo_shuffle(id, seed) function (ADR-045) with the seed as a bound parameter, so
// one seed yields a single shuffle that tiles across LIMIT/OFFSET pages.
//
// "added" is arrival order: id is AUTOINCREMENT and survives a same-path re-upsert,
// so it never moves when a file is edited or refreshed (F12.1, HOLODEX-567).
// "updated" is when anything about the video last changed — changed_at (F89 RD2).
func (f VideoFilter) orderBy() (string, []any) {
	switch f.Sort {
	case "title_asc":
		return "v.title COLLATE NOCASE ASC, v.id ASC", nil
	case "title_desc":
		return "v.title COLLATE NOCASE DESC, v.id DESC", nil
	case "added_asc":
		return "v.id ASC", nil
	case "updated_desc":
		return "v.changed_at DESC, v.id DESC", nil
	case "updated_asc":
		return "v.changed_at ASC, v.id ASC", nil
	case "duration_desc":
		return "v.duration_sec DESC, v.id DESC", nil
	case "duration_asc":
		return "v.duration_sec ASC, v.id ASC", nil
	case "resolution_desc":
		return "v.width DESC, v.height DESC, v.id DESC", nil
	case "resolution_asc":
		return "v.width ASC, v.height ASC, v.id ASC", nil
	case "random":
		return "holo_shuffle(v.id, ?), v.id ASC", []any{f.Seed}
	case SortEnrichedDesc:
		return enrichedOrder(model.EnrichEntityVideo, "v.id", "DESC") + ", v.id DESC", nil
	case SortEnrichedAsc:
		return enrichedOrder(model.EnrichEntityVideo, "v.id", "ASC") + ", v.id DESC", nil
	case SortDecisionsDesc: // ties keep the default order (F91 P0-3)
		return decisionsOrder("v.id", "DESC") + ", v.id DESC", nil
	case SortDecisionsAsc:
		return decisionsOrder("v.id", "ASC") + ", v.id DESC", nil
	case SortSizeDesc: // ties keep the default order, as the enriched sorts do
		return "v.file_size DESC, v.id DESC", nil
	case SortSizeAsc:
		return "v.file_size ASC, v.id DESC", nil
	default: // "added_desc" and anything unrecognized
		return "v.id DESC", nil
	}
}

// CountVideos is the total ListVideos reports, alone: the live item_count of a smart
// playlist on the playlists list (ADR-121 D3) needs the count, not a page.
func (r *Repo) CountVideos(ctx context.Context, f VideoFilter) (int, error) {
	where, args := f.build(r.DeclaredProviders())
	var total int
	if err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM videos v `+where, args...).Scan(&total); err != nil {
		return 0, fmt.Errorf("count videos: %w", err)
	}
	if f.Cap > 0 {
		total = min(total, f.Cap)
	}
	return total, nil
}

// MatchCount is how many videos match f before its cap: the "31 match" half of a capped
// playlist's readout (F89 P0-2).
func (r *Repo) MatchCount(ctx context.Context, f VideoFilter) (int, error) {
	f.Cap = 0
	return r.CountVideos(ctx, f)
}

// ListVideos returns a page of active videos matching filter plus the total
// match count (for pagination). Ordering follows filter.Sort, defaulting to
// newest-indexed first (F3.4 / F12.1).
func (r *Repo) ListVideos(ctx context.Context, f VideoFilter) ([]model.Video, int, error) {
	total, err := r.CountVideos(ctx, f)
	if err != nil {
		return nil, 0, err
	}
	where, args := f.build(r.DeclaredProviders())

	limit := f.Limit
	if limit <= 0 {
		limit = 50
	}
	limit = min(limit, maxListLimit)
	offset := max(f.Offset, 0) // a negative one would widen the cap's limit below
	if f.Cap > 0 {
		// A page never reaches past the cap: the last page is cut short, and one that
		// starts beyond it is empty.
		if offset >= f.Cap {
			return []model.Video{}, total, nil
		}
		limit = min(limit, f.Cap-offset)
	}
	orderClause, orderArgs := f.orderBy()
	q := `SELECT v.id, v.file_path, v.file_size, v.title, v.duration_sec, v.width,
	             v.height, v.video_codec, v.audio_codec, v.bitrate_kbps, v.container,
	             v.recorded_at, v.indexed_at, v.file_mtime, v.thumbnail_state
	      FROM videos v ` + where +
		` ORDER BY ` + orderClause + ` LIMIT ? OFFSET ?`
	// Order args (the random seed) sit between the WHERE args and LIMIT/OFFSET,
	// matching the clause position. Build a fresh slice so args isn't mutated.
	qArgs := make([]any, 0, len(args)+len(orderArgs)+2)
	qArgs = append(qArgs, args...)
	qArgs = append(qArgs, orderArgs...)
	qArgs = append(qArgs, limit, offset)
	rows, err := r.db.QueryContext(ctx, q, qArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("list videos: %w", err)
	}
	defer rows.Close()

	// Non-nil so a zero-row page marshals as `[]`, never `null` (HOLODEX-275). Not
	// capacity-hinted to limit: limit is caller-supplied, and sizing an allocation
	// directly off it is exactly the excessive-allocation pattern CodeQL flags, even
	// once limit is capped elsewhere (its own value is still attacker-influenced).
	out := []model.Video{}
	for rows.Next() {
		v, err := scanVideo(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, v)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	if err := r.attachAssociations(ctx, out); err != nil {
		return nil, 0, err
	}
	return out, total, nil
}

// ListAllVideos returns every active video matching filter, ignoring Limit/Offset —
// the full-scan read the F55 list-wide completeness resolve needs (ADR-081 D4): a
// compute-on-read score can't be pushed into SQL ORDER BY/WHERE, so sort/filter-by-
// completeness must see every candidate before it can rank and page in Go. Bounded
// by this app's personal-library scale, the same assumption the extraction review
// queue's full-table read (ExtractionQueue) already leans on.
func (r *Repo) ListAllVideos(ctx context.Context, f VideoFilter) ([]model.Video, error) {
	where, args := f.build(r.DeclaredProviders())
	orderClause, orderArgs := f.orderBy()
	q := `SELECT v.id, v.file_path, v.file_size, v.title, v.duration_sec, v.width,
	             v.height, v.video_codec, v.audio_codec, v.bitrate_kbps, v.container,
	             v.recorded_at, v.indexed_at, v.file_mtime, v.thumbnail_state
	      FROM videos v ` + where +
		` ORDER BY ` + orderClause
	qArgs := make([]any, 0, len(args)+len(orderArgs))
	qArgs = append(qArgs, args...)
	qArgs = append(qArgs, orderArgs...)
	rows, err := r.db.QueryContext(ctx, q, qArgs...)
	if err != nil {
		return nil, fmt.Errorf("list all videos: %w", err)
	}
	defer rows.Close()

	// Non-nil so a zero-row result marshals as `[]`, never `null`, if a caller ever
	// serializes this directly (HOLODEX-275) — today's callers all re-wrap it first.
	out := []model.Video{}
	for rows.Next() {
		v, err := scanVideo(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := r.attachAssociations(ctx, out); err != nil {
		return nil, err
	}
	return out, nil
}

// ListVideoIDs returns the ids of every active video matching filter in filter's
// order, ignoring Limit/Offset — the set reader a playlist snapshot needs (F69,
// ADR-104 D3): ListVideos is a page reader capped at maxListLimit, and
// ListAllVideos scans and hydrates full rows. Same build()/orderBy() as both, so
// the snapshot's membership and order can never disagree with browse's.
func (r *Repo) ListVideoIDs(ctx context.Context, f VideoFilter) ([]int64, error) {
	where, args := f.build(r.DeclaredProviders())
	orderClause, orderArgs := f.orderBy()
	qArgs := make([]any, 0, len(args)+len(orderArgs))
	qArgs = append(qArgs, args...)
	qArgs = append(qArgs, orderArgs...)
	q := `SELECT v.id FROM videos v ` + where + ` ORDER BY ` + orderClause
	if f.Cap > 0 {
		q += ` LIMIT ?`
		qArgs = append(qArgs, f.Cap)
	}
	rows, err := r.db.QueryContext(ctx, q, qArgs...)
	if err != nil {
		return nil, fmt.Errorf("list video ids: %w", err)
	}
	defer rows.Close()
	ids := []int64{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// ValidSort reports whether s is a browse sort key orderBy handles explicitly.
// The browse handler itself is permissive (an unknown key falls to added_desc);
// this is for callers that persist a sort and must not store a key that would
// silently degrade later — playlists (F69).
func ValidSort(s string) bool {
	switch s {
	case "added_desc", "added_asc", "updated_desc", "updated_asc", "title_asc", "title_desc", "duration_desc", "duration_asc",
		"resolution_desc", "resolution_asc", "random", SortEnrichedDesc, SortEnrichedAsc, SortDecisionsDesc, SortDecisionsAsc,
		SortSizeDesc, SortSizeAsc:
		return true
	}
	return false
}

// build assembles the shared WHERE clause + args for list and count queries. providers
// is the declared provider list a `matched:` condition counts.
func (f VideoFilter) build(providers []string) (string, []any) {
	var clauses []string
	var args []any
	// Library visibility: a row is visible only when on disk (active, ADR-018) AND
	// not owner-soft-deleted (deleted_at NULL, F24/ADR-037). This is the central
	// read-path seam every list/count/search surface flows through; the by-id reads
	// (GetVideo/PathByID/Related subject) carry the same `deleted_at IS NULL` guard.
	clauses = append(clauses, "v.active = 1 AND v.deleted_at IS NULL")

	add := func(s string, a []any) {
		clauses = append(clauses, s)
		args = append(args, a...)
	}
	if q := strings.TrimSpace(f.Query); q != "" {
		add(titleClause(q))
	}
	for _, pid := range f.PersonIDs {
		add(personClause(pid))
	}
	if len(f.PersonIDsAny) > 0 {
		clauses = append(clauses, "EXISTS (SELECT 1 FROM video_people vp WHERE vp.video_id = v.id AND vp.person_id IN ("+placeholders(len(f.PersonIDsAny))+"))")
		args = append(args, toAnySlice(f.PersonIDsAny)...)
	}
	for _, tid := range f.TagIDs {
		add(tagClause(tid)) // descendant-inclusive
	}
	for _, sid := range f.StudioIDs {
		add(studioClause(sid))
	}
	if len(f.StudioIDsAny) > 0 {
		clauses = append(clauses, "EXISTS (SELECT 1 FROM video_studios vs WHERE vs.video_id = v.id AND vs.studio_id IN ("+placeholders(len(f.StudioIDsAny))+"))")
		args = append(args, toAnySlice(f.StudioIDsAny)...)
	}
	if len(f.TagIDsAny) > 0 {
		// Descendant-inclusive like TagIDs, over the union of every tag's subtree.
		clauses = append(clauses, taggedClause(tagSubtreesQuery(len(f.TagIDsAny))))
		args = append(args, toAnySlice(f.TagIDsAny)...)
	}
	for _, cid := range f.CategoryIDs {
		add(categoryClause(cid))
	}
	for _, c := range f.MissingFacets {
		clauses = append(clauses, missingFacetClause("video", "v.id"))
		args = append(args, c)
	}
	if len(f.IDs) > 0 {
		clauses = append(clauses, "v.id IN ("+placeholders(len(f.IDs))+")")
		args = append(args, toAnySlice(f.IDs)...)
	}
	if f.DurationMinSec > 0 {
		add(durationClause(query.OpGe, int64(f.DurationMinSec)))
	}
	if f.DurationMaxSec > 0 {
		add(durationClause(query.OpLe, int64(f.DurationMaxSec)))
	}
	if f.WidthMin > 0 || f.WidthMax > 0 {
		add(widthClause(f.WidthMin, f.WidthMax))
	}
	if f.YearMin > 0 {
		add(yearMinClause(int64(f.YearMin)))
	}
	if f.YearMax > 0 {
		add(yearMaxClause(int64(f.YearMax)))
	}
	// recorded_at is stored RFC3339; a bare date sorts lexicographically before
	// that day's timestamps, so >= DateFrom and <= DateTo+end-of-day are inclusive.
	if f.DateFrom != "" {
		clauses = append(clauses, "v.recorded_at >= ?")
		args = append(args, f.DateFrom)
	}
	if f.DateTo != "" {
		clauses = append(clauses, "v.recorded_at <= ?")
		args = append(args, f.DateTo+"T23:59:59Z")
	}
	if f.UnattachedToAnyFilm {
		clauses = append(clauses, "NOT EXISTS (SELECT 1 FROM film_videos fv JOIN films f ON f.id = fv.film_id WHERE fv.video_id = v.id AND f.deleted_at IS NULL)")
	}
	if f.ExcludeAttachedToFilmID > 0 {
		clauses = append(clauses, "NOT EXISTS (SELECT 1 FROM film_videos fv WHERE fv.video_id = v.id AND fv.film_id = ?)")
		args = append(args, f.ExcludeAttachedToFilmID)
	}
	if f.HideFullFilmVideos {
		clauses = append(clauses, hideFullFilmVideosClause)
	}
	for _, mf := range f.MappedFilters {
		add(mappedFilterClause(mf))
	}
	// On the whole filter, never inside a playlist condition, where a NOT would turn it round.
	if f.SkipOutOfDate {
		videos, people := f.readsResolvedValues()
		if videos {
			clauses = append(clauses, videoUpToDate)
		}
		if people {
			clauses = append(clauses, creditsUpToDate)
		}
	}
	if f.Expr != nil {
		env := compileEnv{now: f.Now, refs: f.Refs, providers: providers}
		if env.now.IsZero() {
			env.now = time.Now()
		}
		s, a := env.expr(f.Expr)
		add("("+s+")", a)
	}
	return "WHERE " + strings.Join(clauses, " AND "), args
}

// PeopleForVideos returns the people linked to each of the given videos, keyed by
// video id (mirrors StudiosForVideos) — used by merge-writeback propagation (F48.8)
// to look up each affected video's full, post-merge People tag value in one query
// rather than one GetVideo call per video. Videos with no person link are absent
// from the map.
func (r *Repo) PeopleForVideos(ctx context.Context, ids []int64) (map[int64][]model.Person, error) {
	if len(ids) == 0 {
		return map[int64][]model.Person{}, nil
	}
	q := `SELECT vp.video_id, p.id, p.name, vp.role
	      FROM video_people vp JOIN people p ON p.id = vp.person_id
	      WHERE vp.video_id IN (` + placeholders(len(ids)) + `)
	      ORDER BY p.name COLLATE NOCASE`
	rows, err := r.db.QueryContext(ctx, q, toAnySlice(ids)...)
	if err != nil {
		return nil, fmt.Errorf("people for videos: %w", err)
	}
	defer rows.Close()
	out := make(map[int64][]model.Person, len(ids))
	for rows.Next() {
		var vid int64
		var p model.Person
		if err := rows.Scan(&vid, &p.ID, &p.Name, &p.Role); err != nil {
			return nil, err
		}
		out[vid] = append(out[vid], p)
	}
	return out, rows.Err()
}

// VideoIDsForPerson returns the active/non-deleted video ids a person is linked to
// in any role — the rename-writeback scope (HOLODEX-551), mirroring VideoIDsForFilm.
func (r *Repo) VideoIDsForPerson(ctx context.Context, personID int64) ([]int64, error) {
	return r.videoIDsForLink(ctx, "video_people", "person_id", personID)
}

// VideoIDsForStudio is VideoIDsForPerson for studios (HOLODEX-553).
func (r *Repo) VideoIDsForStudio(ctx context.Context, studioID int64) ([]int64, error) {
	return r.videoIDsForLink(ctx, "video_studios", "studio_id", studioID)
}

// videoIDsForLink returns the active/non-deleted video ids linked to entityID through
// an association table. assoc and fk are trusted literals, never user input.
func (r *Repo) videoIDsForLink(ctx context.Context, assoc, fk string, entityID int64) ([]int64, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT DISTINCT v.id FROM `+assoc+` a JOIN videos v ON v.id = a.video_id
		WHERE a.`+fk+` = ? AND v.active = 1 AND v.deleted_at IS NULL
		ORDER BY v.id`, entityID)
	if err != nil {
		return nil, fmt.Errorf("video ids for %s: %w", assoc, err)
	}
	defer rows.Close()
	var out []int64
	for rows.Next() {
		var videoID int64
		if err := rows.Scan(&videoID); err != nil {
			return nil, err
		}
		out = append(out, videoID)
	}
	return out, rows.Err()
}

// GetVideo returns a single (active-or-inactive) non-soft-deleted video with its
// people, tags, and raw metadata, or ErrNotFound. A soft-deleted row 404s here
// just as it is absent from every list surface (F24.2/ADR-037 §4).
func (r *Repo) GetVideo(ctx context.Context, id int64) (*model.Video, []model.ExtraMetadata, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT id, file_path, file_size, title, duration_sec, width, height,
		        video_codec, audio_codec, bitrate_kbps, container,
		        recorded_at, indexed_at, file_mtime, thumbnail_state
		   FROM videos WHERE id = ? AND deleted_at IS NULL`, id)
	v, err := scanVideo(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil, ErrNotFound
	}
	if err != nil {
		return nil, nil, err
	}
	one := []model.Video{v}
	if err := r.attachAssociations(ctx, one); err != nil {
		return nil, nil, err
	}
	// The detail's Cast grid draws each person's poster from poster_version (the
	// image row id, == its ?v= cache-buster). Without it the SPA builds a versionless
	// URL that the immutable image cache pins forever, so a replaced poster never
	// shows here. Detail-only: list cards never draw people images.
	if err := r.attachPersonImageVersions(ctx, one[0].People); err != nil {
		return nil, nil, err
	}
	if err := r.attachPersonDisplayNames(ctx, one[0].People); err != nil {
		return nil, nil, err
	}
	extra, err := r.videoMetadata(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	return &one[0], extra, nil
}

// PathByID returns the canonical file path for a video, used by the streaming
// handler so clients never supply paths (ADR-015 security).
func (r *Repo) PathByID(ctx context.Context, id int64) (string, error) {
	var path string
	// Soft-deleted rows 404 from streaming too — the bytes are hidden during the
	// grace window (F24/ADR-037 §4). The purge job reads the path via PurgePath,
	// which deliberately ignores deleted_at.
	err := r.db.QueryRowContext(ctx,
		`SELECT file_path FROM videos WHERE id = ? AND deleted_at IS NULL`, id).Scan(&path)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return path, err
}

// ---------------------------------------------------------------------------
// Thumbnails (ADR-009)
// ---------------------------------------------------------------------------

// ThumbnailCandidate is the minimal row a generation worker needs to produce a
// thumbnail for one video.
type ThumbnailCandidate struct {
	ID          int64
	FilePath    string
	DurationSec int
}

// SetThumbnailState records the per-video thumbnail pipeline state (ADR-009).
func (r *Repo) SetThumbnailState(ctx context.Context, id int64, state string) error {
	r.writeMu.Lock()
	defer r.writeMu.Unlock()
	if _, err := r.db.ExecContext(ctx,
		`UPDATE videos SET thumbnail_state = ? WHERE id = ?`, state, id); err != nil {
		return fmt.Errorf("set thumbnail state: %w", err)
	}
	return nil
}

// ResetThumbnailState clears the state (NULL) so the pipeline regenerates the
// image on the next sweep / enqueue (used by the regenerate endpoint).
func (r *Repo) ResetThumbnailState(ctx context.Context, id int64) error {
	r.writeMu.Lock()
	defer r.writeMu.Unlock()
	if _, err := r.db.ExecContext(ctx,
		`UPDATE videos SET thumbnail_state = NULL WHERE id = ?`, id); err != nil {
		return fmt.Errorf("reset thumbnail state: %w", err)
	}
	return nil
}

// ThumbnailBackfillCandidates returns active videos still needing a generated
// thumbnail — never attempted (NULL) or previously failed (retried on restart) —
// newest first so a fresh library fills the most-recently-added items sooner.
func (r *Repo) ThumbnailBackfillCandidates(ctx context.Context, limit int) ([]ThumbnailCandidate, error) {
	if limit <= 0 {
		limit = 1000
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, file_path, duration_sec FROM videos
		WHERE active = 1 AND deleted_at IS NULL AND (thumbnail_state IS NULL OR thumbnail_state = ?)
		ORDER BY indexed_at DESC, id DESC LIMIT ?`, model.ThumbnailFailed, limit)
	if err != nil {
		return nil, fmt.Errorf("thumbnail backfill candidates: %w", err)
	}
	defer rows.Close()
	var out []ThumbnailCandidate
	for rows.Next() {
		var c ThumbnailCandidate
		if err := rows.Scan(&c.ID, &c.FilePath, &c.DurationSec); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// ThumbnailCandidateByID resolves one candidate row, ok=false if the id is gone
// (e.g. the file was removed between enqueue and processing).
func (r *Repo) ThumbnailCandidateByID(ctx context.Context, id int64) (ThumbnailCandidate, bool, error) {
	var c ThumbnailCandidate
	err := r.db.QueryRowContext(ctx,
		`SELECT id, file_path, duration_sec FROM videos WHERE id = ?`, id).
		Scan(&c.ID, &c.FilePath, &c.DurationSec)
	if errors.Is(err, sql.ErrNoRows) {
		return ThumbnailCandidate{}, false, nil
	}
	if err != nil {
		return ThumbnailCandidate{}, false, fmt.Errorf("thumbnail candidate: %w", err)
	}
	return c, true, nil
}

// attachAssociations fills People and Tags for a page of videos using two
// batched IN queries (avoids an N+1 of two queries per video). Tags are every tag the
// video has; one that isn't its own has the source model.TagSourcePerson (F102).
func (r *Repo) attachAssociations(ctx context.Context, videos []model.Video) error {
	if len(videos) == 0 {
		return nil
	}
	ids := make([]int64, len(videos))
	idx := make(map[int64]int, len(videos))
	for i, v := range videos {
		ids[i] = v.ID
		idx[v.ID] = i
	}
	in := "(" + placeholders(len(ids)) + ")"
	args := toAnySlice(ids)

	prows, err := r.db.QueryContext(ctx,
		`SELECT vp.video_id, p.id, p.name, vp.role FROM people p
		 JOIN video_people vp ON vp.person_id = p.id
		 WHERE vp.video_id IN `+in+` ORDER BY vp.video_id, p.name COLLATE NOCASE, vp.role`, args...)
	if err != nil {
		return fmt.Errorf("batch people: %w", err)
	}
	defer prows.Close()
	for prows.Next() {
		var vid int64
		var p model.Person
		if err := prows.Scan(&vid, &p.ID, &p.Name, &p.Role); err != nil {
			return err
		}
		videos[idx[vid]].People = append(videos[idx[vid]].People, p)
	}
	if err := prows.Err(); err != nil {
		return err
	}

	trows, err := r.db.QueryContext(ctx,
		`SELECT a.video_id, t.id, t.name, COALESCE(own.source, '`+model.TagSourcePerson+`')
		 FROM video_all_tags a
		 JOIN tags t ON t.id = a.tag_id
		 LEFT JOIN video_tags own ON own.video_id = a.video_id AND own.tag_id = a.tag_id
		 WHERE a.video_id IN `+in+` ORDER BY a.video_id, t.name COLLATE NOCASE`, args...)
	if err != nil {
		return fmt.Errorf("batch tags: %w", err)
	}
	defer trows.Close()
	for trows.Next() {
		var vid int64
		var t model.Tag
		if err := trows.Scan(&vid, &t.ID, &t.Name, &t.Source); err != nil {
			return err
		}
		videos[idx[vid]].Tags = append(videos[idx[vid]].Tags, t)
	}
	return trows.Err()
}

func (r *Repo) videoMetadata(ctx context.Context, videoID int64) ([]model.ExtraMetadata, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT source_key, value FROM video_metadata WHERE video_id = ? ORDER BY source_key`, videoID)
	if err != nil {
		return nil, fmt.Errorf("video metadata: %w", err)
	}
	defer rows.Close()
	// Non-nil so a zero-row result marshals as `[]`, never `null` (HOLODEX-275).
	out := []model.ExtraMetadata{}
	for rows.Next() {
		var m model.ExtraMetadata
		if err := rows.Scan(&m.SourceKey, &m.Value); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// ExtraMetadataForVideos returns video_metadata rows for a batch of video IDs,
// grouped by id — a single query so the F55 list-wide completeness resolve (ADR-081
// D4) avoids N+1. File-tag-sourced fields (e.g. studio, actors — see
// metadata-mappings.yaml.example) live only here, not on model.Video, so a list
// read that skipped this would misreport them as missing rather than curated.
// Missing keys mean no extra metadata for that video.
func (r *Repo) ExtraMetadataForVideos(ctx context.Context, ids []int64) (map[int64][]model.ExtraMetadata, error) {
	return r.extraMetadataForVideos(ctx, ids, nil)
}

// ExtraMetadataForVideosByKey is ExtraMetadataForVideos narrowed to the given
// source keys, for a list-path resolve of one file-tag-sourced field (HOLODEX-389
// `part`): the caller wants two keys per video, not the whole tag set.
func (r *Repo) ExtraMetadataForVideosByKey(ctx context.Context, ids []int64, keys []string) (map[int64][]model.ExtraMetadata, error) {
	if len(keys) == 0 {
		return nil, nil
	}
	return r.extraMetadataForVideos(ctx, ids, keys)
}

func (r *Repo) extraMetadataForVideos(ctx context.Context, ids []int64, keys []string) (map[int64][]model.ExtraMetadata, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	q := `
		SELECT video_id, source_key, value
		FROM video_metadata
		WHERE video_id IN (` + placeholders(len(ids)) + `)`
	args := toAnySlice(ids)
	if len(keys) > 0 {
		q += ` AND source_key IN (` + placeholders(len(keys)) + `)`
		args = append(args, toAnySlice(keys)...)
	}
	rows, err := r.db.QueryContext(ctx, q+` ORDER BY video_id, source_key`, args...)
	if err != nil {
		return nil, fmt.Errorf("extra metadata for videos: %w", err)
	}
	defer rows.Close()

	out := make(map[int64][]model.ExtraMetadata, len(ids))
	for rows.Next() {
		var (
			vid int64
			m   model.ExtraMetadata
		)
		if err := rows.Scan(&vid, &m.SourceKey, &m.Value); err != nil {
			return nil, err
		}
		out[vid] = append(out[vid], m)
	}
	return out, rows.Err()
}

// ---------------------------------------------------------------------------
// Configurable metadata fields (F20, ADR-013)
// ---------------------------------------------------------------------------

// FacetValue is one distinct mapped-field value with its video count.
type FacetValue struct {
	Value string `json:"value"`
	Count int    `json:"count"`
}

// FacetValues returns the distinct values (with counts) that videos show for a mapped
// field, over the same rows MappedFilter matches, so a count is what picking the value
// finds. hideFullFilm and skipOutOfDate are VideoFilter's HideFullFilmVideos and
// SkipOutOfDate. Drives the filter facet value list (F20.4).
func (r *Repo) FacetValues(ctx context.Context, field string, hideFullFilm, skipOutOfDate bool) ([]FacetValue, error) {
	visible := "v.active = 1 AND v.deleted_at IS NULL"
	if hideFullFilm {
		visible += " AND " + hideFullFilmVideosClause
	}
	if skipOutOfDate && field != query.FieldStudio {
		visible += " AND " + videoUpToDate
	}
	q := `SELECT MIN(rv.value) AS value, COUNT(*) AS cnt
	      FROM resolved_values rv JOIN videos v ON v.id = rv.video_id
	      WHERE rv.field_key = ? AND ` + visible + `
	      GROUP BY rv.norm_value ORDER BY cnt DESC, rv.norm_value`
	args := []any{field}
	if field == query.FieldStudio {
		q = `SELECT s.name AS value, COUNT(DISTINCT v.id) AS cnt
		     FROM video_studios vs JOIN studios s ON s.id = vs.studio_id JOIN videos v ON v.id = vs.video_id
		     WHERE ` + visible + `
		     GROUP BY s.id ORDER BY cnt DESC, s.name COLLATE NOCASE`
		args = nil
	}
	rows, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("facet values: %w", err)
	}
	defer rows.Close()
	// Non-nil so a facet with no values marshals as `[]`, never `null`: MappedFacets.svelte
	// reads facet.values.length unconditionally (HOLODEX-275).
	out := []FacetValue{}
	for rows.Next() {
		var fv FacetValue
		if err := rows.Scan(&fv.Value, &fv.Count); err != nil {
			return nil, err
		}
		out = append(out, fv)
	}
	return out, rows.Err()
}

// MetadataKey is a distinct raw source key with its occurrence count and a few
// sample values — the library-wide mapping-authoring aid (F20.9).
type MetadataKey struct {
	SourceKey string   `json:"source_key"`
	Count     int      `json:"count"`
	Samples   []string `json:"samples"`
}

// MetadataKeys enumerates all distinct source keys across active videos, most
// frequent first, each with up to sampleLimit sample values (F20.9).
func (r *Repo) MetadataKeys(ctx context.Context, sampleLimit int) ([]MetadataKey, error) {
	if sampleLimit <= 0 {
		sampleLimit = 3
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT m.source_key, COUNT(DISTINCT m.video_id) AS cnt
		FROM video_metadata m
		JOIN videos v ON v.id = m.video_id AND v.active = 1 AND v.deleted_at IS NULL
		GROUP BY m.source_key COLLATE NOCASE
		ORDER BY cnt DESC, m.source_key COLLATE NOCASE`)
	if err != nil {
		return nil, fmt.Errorf("metadata keys: %w", err)
	}
	defer rows.Close()
	var keys []MetadataKey
	for rows.Next() {
		var k MetadataKey
		if err := rows.Scan(&k.SourceKey, &k.Count); err != nil {
			return nil, err
		}
		keys = append(keys, k)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// Distinct-key cardinality is small (tens), so a sample query per key on this
	// cold discovery view is fine.
	for i := range keys {
		srows, err := r.db.QueryContext(ctx,
			`SELECT DISTINCT value FROM video_metadata WHERE source_key COLLATE NOCASE = ? LIMIT ?`,
			keys[i].SourceKey, sampleLimit)
		if err != nil {
			return nil, fmt.Errorf("metadata key samples: %w", err)
		}
		for srows.Next() {
			var v string
			if err := srows.Scan(&v); err != nil {
				srows.Close()
				return nil, err
			}
			keys[i].Samples = append(keys[i].Samples, v)
		}
		srows.Close()
	}
	return keys, nil
}

// ---------------------------------------------------------------------------
// People & Tags navigation (F5, F6)
// ---------------------------------------------------------------------------

// PersonIDByName resolves a person id by exact, case-insensitive name; ok=false
// if absent. Used by the MCP search tool to filter by names rather than ids.
func (r *Repo) PersonIDByName(ctx context.Context, name string) (int64, bool, error) {
	return idByName(ctx, r.db, "people", name)
}

// TagIDByName mirrors PersonIDByName for tags.
func (r *Repo) TagIDByName(ctx context.Context, name string) (int64, bool, error) {
	return idByName(ctx, r.db, "tags", name)
}

// idByName looks up a row id by unique name (case-insensitive). table is a
// trusted literal ("people" | "tags"), never user input.
func idByName(ctx context.Context, db *sql.DB, table, name string) (int64, bool, error) {
	var id int64
	err := db.QueryRowContext(ctx,
		"SELECT id FROM "+table+" WHERE name = ? COLLATE NOCASE", strings.TrimSpace(name)).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, fmt.Errorf("%s id by name: %w", table, err)
	}
	return id, true, nil
}

// namedCountQuery returns every row of table with its active-video count.
// Shared by ListPeople and ListStudios; ListTags has its own row set (tagsBaseQuery).
//
// The query selects a fourth column, lbl: the spelling the row is shown and name-sorted
// by (labelExpr). A set f.Limit pages it (F80); zero reads every row.
func namedCountQuery(table, junction, fk, entityType string, f NamedListFilter, declared []string) (string, []any) {
	base, args := namedBaseQuery(table, junction, fk, entityType, f, true, declared)
	return namedPageQuery(base, args, entityType, f)
}

// namedPageQuery orders and pages a base row set of (id, name, cnt, lbl).
func namedPageQuery(base string, args []any, entityType string, f NamedListFilter) (string, []any) {
	order, orderArgs := f.orderBy(entityType, "b.id")
	q := `SELECT b.id, b.name, b.cnt, b.lbl FROM (` + base + `) b ORDER BY ` + order
	args = append(args, orderArgs...)
	if f.Limit > 0 {
		q += ` LIMIT ? OFFSET ?`
		args = append(args, f.Limit, max(f.Offset, 0))
	}
	return q, args
}

// namedBaseQuery is namedCountQuery's unordered, unpaged row set, which namedCount
// also counts. withLabel=false selects a NULL lbl, sparing a count the person label's
// per-row correlated subquery.
func namedBaseQuery(table, junction, fk, entityType string, f NamedListFilter, withLabel bool, declared []string) (string, []any) {
	label := "NULL"
	if withLabel {
		label = labelExpr(entityType, "e.id")
	}
	where, args := f.build(entityType, "e.id", declared)
	return fmt.Sprintf(`
		SELECT e.id AS id, e.name AS name, COUNT(v.id) AS cnt, %s AS lbl
		FROM %s e
		JOIN %s j     ON j.%s = e.id
		JOIN videos v ON v.id = j.video_id AND v.active = 1 AND v.deleted_at IS NULL
		%s
		GROUP BY e.id, e.name`, label, table, junction, fk, where), args
}

// tagsBaseQuery is the Tags list's row set, in namedBaseQuery's columns. It has a row for
// every tag, 0 videos included (HOLODEX-243: a tag can be created bare on /tags). The counts
// are grouped before the join to tags: joining video_all_tags row by row sorts the whole
// view for the outer grouping as well.
func tagsBaseQuery(f NamedListFilter, declared []string) (string, []any) {
	where, args := f.build(model.EntityTag, "e.id", declared)
	return `
		SELECT e.id AS id, e.name AS name, COALESCE(c.n, 0) AS cnt, e.name AS lbl
		FROM tags e
		LEFT JOIN (
			SELECT a.tag_id, COUNT(*) AS n FROM video_all_tags a
			JOIN videos v ON v.id = a.video_id AND v.active = 1 AND v.deleted_at IS NULL
			GROUP BY a.tag_id
		) c ON c.tag_id = e.id
		` + where, args
}

// labelExpr is the SQL for the spelling an entity's list row shows: a person's
// Displayed As (HOLODEX-461), else the canonical name.
func labelExpr(entityType, idCol string) string {
	if entityType == model.EnrichEntityPerson {
		return personLabelExpr(idCol)
	}
	return "e.name"
}

// namedCount is the number of rows namedCountQuery reads with f's paging removed:
// the list's total (F80 EL2).
func (r *Repo) namedCount(ctx context.Context, table, junction, fk, entityType string, f NamedListFilter) (int, error) {
	base, args := namedBaseQuery(table, junction, fk, entityType, f, false, r.DeclaredProviders())
	var n int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM (`+base+`)`, args...).Scan(&n); err != nil {
		return 0, fmt.Errorf("count %s: %w", table, err)
	}
	return n, nil
}

// namedLetterOffsets maps each A–Z index letter to the offset of the first row under
// it in f's name order, so a letter restarts the list there (F80 EL6). A letter with
// no rows is absent. f's sort and paging are ignored: the offsets are name-order ones.
func (r *Repo) namedLetterOffsets(ctx context.Context, table, junction, fk, entityType string, f NamedListFilter) (map[string]int, error) {
	f.Sort, f.Limit, f.Offset = "name", 0, 0
	// Read the ordered query itself: a subquery's ORDER BY isn't guaranteed to survive.
	q, args := namedCountQuery(table, junction, fk, entityType, f, r.DeclaredProviders())
	rows, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("letter offsets %s: %w", table, err)
	}
	defer rows.Close()
	out := map[string]int{}
	for i := 0; rows.Next(); i++ {
		var id int64
		var name, lbl string
		var cnt int
		if err := rows.Scan(&id, &name, &cnt, &lbl); err != nil {
			return nil, err
		}
		if _, seen := out[IndexLetter(lbl)]; !seen {
			out[IndexLetter(lbl)] = i
		}
	}
	return out, rows.Err()
}

// IndexLetter buckets a label under the A–Z index: its first letter, upper-cased,
// or "#" for anything that doesn't start with an ASCII letter (digits, symbols, and
// accented or non-Latin initials), matching the page's plain A–Z bar.
func IndexLetter(label string) string {
	s := strings.TrimSpace(label)
	if s == "" {
		return "#"
	}
	c := s[0]
	if c >= 'a' && c <= 'z' {
		c -= 'a' - 'A'
	}
	if c >= 'A' && c <= 'Z' {
		return string(c)
	}
	return "#"
}

// NamedListFilter is the people / studios / tags list read's options: the sort
// key ("name" default, "count", "random" or an enriched key) plus the two store-backed
// restrictions VideoFilter also carries (MissingFacets, IDs).
type NamedListFilter struct {
	Sort          string
	MissingFacets []string
	IDs           []int64
	// Query keeps the rows whose name, or a person's shown spelling, contains it
	// (case-insensitive; the list pages' in-place search, F80 EL5).
	Query string
	// Link, Has and Missing are the People and Studios filters (F90 P0-3): the Provider
	// link (LinkLinked, LinkUnlinked or empty for any), and fields whose value the page
	// must show or must not. The api layer allowlists the field keys (SEC-14).
	Link         string
	Has, Missing []string
	// TagID keeps the people with this tag or one under it (F97, the tag page); 0 for any.
	// People only.
	TagID int64
	// Expr is the People list's tag query (F87 P0-16), a canonical query.ParsePeople tree;
	// nil for none. People only.
	Expr query.Node
	// AttrKey and AttrNorm keep the people whose winning value for a field is this one
	// (F101), AttrNorm in query.NormValue's form; an empty key for any. People only. The
	// index must be current (PeopleDirty), or a value the owner removed still matches.
	AttrKey, AttrNorm string
	// SimilarTo keeps the people linked to this one as similar (F99); 0 for any. People only.
	SimilarTo int64
	// Seed fixes the "random" sort's shuffle (ADR-045), so pages tile.
	Seed int64
	// Limit pages the read (F80); zero reads every row. Offset skips rows.
	Limit, Offset int
}

// build is the WHERE for f; declared is the declared provider list the Provider link reads.
func (f NamedListFilter) build(entityType, idCol string, declared []string) (string, []any) {
	var clauses []string
	var args []any
	if q := strings.TrimSpace(f.Query); q != "" {
		clause := "instr(lower(e.name), lower(?)) > 0"
		args = append(args, q)
		if entityType == model.EnrichEntityPerson {
			clause = "(" + clause + " OR instr(lower(" + personLabelExpr(idCol) + "), lower(?)) > 0)"
			args = append(args, q)
		}
		clauses = append(clauses, clause)
	}
	for _, c := range f.MissingFacets {
		clauses = append(clauses, missingFacetClause(entityType, idCol))
		args = append(args, c)
	}
	switch f.Link {
	case LinkLinked, LinkUnlinked:
		clause, a := linkedClause(entityType, idCol, declared)
		if f.Link == LinkUnlinked {
			clause = "NOT " + clause
		}
		clauses, args = append(clauses, clause), append(args, a...)
	}
	for _, k := range f.Has {
		clauses, args = append(clauses, shownClause(entityType, idCol)), append(args, k)
	}
	for _, k := range f.Missing {
		clauses, args = append(clauses, "NOT "+shownClause(entityType, idCol)), append(args, k)
	}
	if f.TagID != 0 {
		clause, a := personTagClause(&query.Cond{Field: query.FieldTag, ID: f.TagID}, idCol)
		clauses, args = append(clauses, clause), append(args, a...)
	}
	if f.SimilarTo != 0 {
		clauses = append(clauses, idCol+" IN (SELECT similar_id FROM similar_people WHERE person_id = ?)")
		args = append(args, f.SimilarTo)
	}
	if f.Expr != nil {
		clause, a := compileEnv{personCol: idCol}.expr(f.Expr)
		clauses, args = append(clauses, "("+clause+")"), append(args, a...)
	}
	if f.AttrKey != "" {
		// Not tied to the row, so the (field_key, norm_value) index answers it once.
		clauses = append(clauses, idCol+" IN (SELECT person_id FROM person_resolved_values WHERE field_key = ? AND norm_value = ?)")
		args = append(args, f.AttrKey, f.AttrNorm)
	}
	if len(f.IDs) > 0 {
		clauses = append(clauses, idCol+" IN ("+placeholders(len(f.IDs))+")")
		args = append(args, toAnySlice(f.IDs)...)
	}
	if len(clauses) == 0 {
		return "", nil
	}
	return "WHERE " + strings.Join(clauses, " AND "), args
}

// orderBy orders namedCountQuery's outer select, the base row set aliased b. Rows sort
// by their shown label (a person's Displayed As spelling, HOLODEX-461), and every order
// ends on the id so a page boundary never splits ties differently twice (F80).
func (f NamedListFilter) orderBy(entityType, idCol string) (string, []any) {
	name := "b.lbl COLLATE NOCASE ASC, " + idCol + " ASC"
	switch f.Sort {
	case "count":
		return "b.cnt DESC, " + name, nil
	case "random":
		return "holo_shuffle(" + idCol + ", ?), " + idCol + " ASC", []any{f.Seed}
	case SortEnrichedDesc:
		return enrichedOrder(entityType, idCol, "DESC") + ", " + name, nil
	case SortEnrichedAsc:
		return enrichedOrder(entityType, idCol, "ASC") + ", " + name, nil
	default:
		return name, nil
	}
}

// personLabelExpr is the SQL for a person's shown spelling: the one DisplayNames
// selects for a standing name decision, else the canonical e.name. The constants
// interpolated are trusted fieldsource values, never request input.
func personLabelExpr(idCol string) string {
	return fmt.Sprintf(`COALESCE(NULLIF(TRIM((
		SELECT CASE WHEN d.source = '%s' THEN d.manual_value ELSE COALESCE(en.value, '') END
		FROM field_source_decisions d
		LEFT JOIN entity_enrichment en
		       ON en.entity_type = d.entity_type AND en.entity_id = d.entity_id
		      AND %s
		WHERE d.entity_type = '%s' AND d.entity_id = %s AND d.field_key = 'name' AND d.source != '%s')), ''), e.name)`,
		fieldsource.Manual, strings.Replace(decidedNameJoin("en"), "?", "'name'", 1), model.EnrichEntityPerson, idCol, fieldsource.File)
}

// missingFacetClause is the store-backed "entity is missing facet ?" predicate
// (F55.6 — the chip's counts and the filter read the same rows, ADR-099 D3).
func missingFacetClause(entityType, idCol string) string {
	return "EXISTS (SELECT 1 FROM entity_completeness_missing m WHERE m.entity_type = '" + entityType + "' AND m.entity_id = " + idCol + " AND m.canonical = ?)"
}

// ListPeople returns every person with at least one active video, with counts and the
// headshot/poster image ids (the list read's ?v= cache-busters, so avatar/poster URLs
// refresh when either image changes — F25.29, F55 P0-6). f picks the order (name,
// count, or the store-backed completeness sort) and the optional missing-facet / id
// restrictions. ListPeople is the pre-F65 name/count-only form.
func (r *Repo) ListPeople(ctx context.Context, sortByCount bool) ([]model.Person, error) {
	return r.ListPeopleFiltered(ctx, countSortFilter(sortByCount))
}

func countSortFilter(sortByCount bool) NamedListFilter {
	if sortByCount {
		return NamedListFilter{Sort: "count"}
	}
	return NamedListFilter{}
}

func (r *Repo) ListPeopleFiltered(ctx context.Context, f NamedListFilter) ([]model.Person, error) {
	q, args := namedCountQuery("people", "video_people", "person_id", model.EnrichEntityPerson, f, r.DeclaredProviders())
	rows, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("list people: %w", err)
	}
	defer rows.Close()
	// Non-nil so a zero-person library marshals as `[]`, never `null` (HOLODEX-275).
	out := []model.Person{}
	for rows.Next() {
		var p model.Person
		var lbl string
		if err := rows.Scan(&p.ID, &p.Name, &p.VideoCount, &lbl); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := r.attachPersonImageVersions(ctx, out); err != nil {
		return nil, err
	}
	if err := r.attachPersonDisplayNames(ctx, out); err != nil {
		return nil, err
	}
	return out, nil
}

// CountPeople is the number of people ListPeopleFiltered reads with f's paging removed.
func (r *Repo) CountPeople(ctx context.Context, f NamedListFilter) (int, error) {
	return r.namedCount(ctx, "people", "video_people", "person_id", model.EnrichEntityPerson, f)
}

// FirstPersonWithValue is the lowest id among the listed people (an active video) whose
// winning value for key is norm; 0 for nobody. The index must be current, as for AttrKey.
func (r *Repo) FirstPersonWithValue(ctx context.Context, key, norm string) (int64, error) {
	var id int64
	err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE(MIN(rv.person_id), 0) FROM person_resolved_values rv
		WHERE rv.field_key = ? AND rv.norm_value = ? AND EXISTS (
			SELECT 1 FROM video_people j
			JOIN videos v ON v.id = j.video_id AND v.active = 1 AND v.deleted_at IS NULL
			WHERE j.person_id = rv.person_id)`, key, norm).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("first person with value: %w", err)
	}
	return id, nil
}

// PeopleLetterOffsets is the People list's A–Z restart offsets (namedLetterOffsets).
func (r *Repo) PeopleLetterOffsets(ctx context.Context, f NamedListFilter) (map[string]int, error) {
	return r.namedLetterOffsets(ctx, "people", "video_people", "person_id", model.EnrichEntityPerson, f)
}

// personImageVersions returns personID -> {role: rowID} for every person in ids, in ONE
// batch query — mirrors studioImageVersions (F51, ADR-079), the pattern this codebase
// already uses to avoid an N-way per-entity correlated subquery as a list read grows to
// track more than one core role's version (headshot, now also poster — F55 P0-6; banner
// would extend here with zero new query shapes if it ever needs list-level tracking too).
// 'extra' gallery rows are excluded — this only tracks the single-slot core roles.
// PersonImageVersions is the exported single-slot role→version read for callers
// that want one person's headshot/poster versions without a list row (F68 card).
func (r *Repo) PersonImageVersions(ctx context.Context, ids []int64) (map[int64]map[string]int64, error) {
	return r.personImageVersions(ctx, ids)
}

func (r *Repo) personImageVersions(ctx context.Context, ids []int64) (map[int64]map[string]int64, error) {
	out := make(map[int64]map[string]int64, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT person_id, role, id FROM person_images
		WHERE person_id IN (`+placeholders(len(ids))+`) AND role <> 'extra'`, toAnySlice(ids)...)
	if err != nil {
		return nil, fmt.Errorf("person image versions: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var personID, rowID int64
		var role string
		if err := rows.Scan(&personID, &role, &rowID); err != nil {
			return nil, err
		}
		if out[personID] == nil {
			out[personID] = map[string]int64{}
		}
		out[personID][role] = rowID
	}
	return out, rows.Err()
}

// attachPersonImageVersions fills HeadshotVersion/PosterVersion on each person from
// person_images in one batch query (mirrors attachStudioImages, F51/ADR-079).
func (r *Repo) attachPersonImageVersions(ctx context.Context, people []model.Person) error {
	if len(people) == 0 {
		return nil
	}
	ids := make([]int64, len(people))
	for i, p := range people {
		ids[i] = p.ID
	}
	versions, err := r.personImageVersions(ctx, ids)
	if err != nil {
		return err
	}
	for i := range people {
		roles := versions[people[i].ID]
		people[i].HeadshotVersion = roles[model.PersonImageHeadshot]
		people[i].PosterVersion = roles[model.PersonImagePoster]
	}
	return nil
}

// attachPersonDisplayNames fills DisplayName on a Cast grid's people (HOLODEX-461):
// outside the person's own page a person is labelled by their Displayed As spelling,
// never the canonical name (which stays in Name for linking).
func (r *Repo) attachPersonDisplayNames(ctx context.Context, people []model.Person) error {
	if len(people) == 0 {
		return nil
	}
	disp, err := r.DisplayNames(ctx, model.EnrichEntityPerson, "name")
	if err != nil {
		return err
	}
	for i := range people {
		people[i].DisplayName = disp[people[i].ID]
	}
	return nil
}

// ListTags mirrors ListPeople for tags.
func (r *Repo) ListTags(ctx context.Context, sortByCount bool) ([]model.Tag, error) {
	return r.ListTagsFiltered(ctx, countSortFilter(sortByCount))
}

// CountTags is the number of tags ListTagsFiltered reads with f's paging removed.
func (r *Repo) CountTags(ctx context.Context, f NamedListFilter) (int, error) {
	where, args := f.build(model.EntityTag, "e.id", r.DeclaredProviders())
	var n int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM tags e `+where, args...).Scan(&n); err != nil {
		return 0, fmt.Errorf("count tags: %w", err)
	}
	return n, nil
}

// ListTagsFiltered is ListTags with the full NamedListFilter (search, seeded random,
// paging — F80).
func (r *Repo) ListTagsFiltered(ctx context.Context, f NamedListFilter) ([]model.Tag, error) {
	base, args := tagsBaseQuery(f, r.DeclaredProviders())
	q, args := namedPageQuery(base, args, model.EntityTag, f)
	rows, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("list tags: %w", err)
	}
	defer rows.Close()
	// Non-nil so a zero-row result marshals as `[]`, never `null` (HOLODEX-275).
	out := []model.Tag{}
	for rows.Next() {
		var t model.Tag
		var lbl string
		if err := rows.Scan(&t.ID, &t.Name, &t.VideoCount, &lbl); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// No aliases here: the tag detail page shows and manages them (HOLODEX-507), and a
	// 200-pill page carrying them was twice F80's 15KB target (HOLODEX-589).
	ids := make([]int64, len(out))
	for i, t := range out {
		ids[i] = t.ID
	}
	// parent_tag_id isn't part of namedCountQuery (shared with ListStudios, which
	// has no such column) -- attach it in its own batch.
	parents, err := r.tagParents(ctx, ids)
	if err != nil {
		return nil, err
	}
	// writeback_enabled isn't part of namedCountQuery either (HOLODEX-239,
	// ADR-077) -- same batch-attach pattern as parent_tag_id above.
	writebackEnabled, err := r.tagWritebackEnabled(ctx, ids)
	if err != nil {
		return nil, err
	}
	// The Posters view's image (F82) — same batch-attach pattern.
	images, err := r.tagImageVersions(ctx, ids)
	if err != nil {
		return nil, err
	}
	for i := range out {
		if p, ok := parents[out[i].ID]; ok {
			out[i].ParentTagID = &p.id
			out[i].ParentName = p.name
		}
		out[i].WritebackEnabled = writebackEnabled[out[i].ID]
		out[i].ImageVersion = images[out[i].ID]
	}
	hidden, err := r.tagHiddenCounts(ctx, ids)
	if err != nil {
		return nil, err
	}
	people, err := r.tagPeopleCounts(ctx, ids)
	if err != nil {
		return nil, err
	}
	for i := range out {
		h := hidden[out[i].ID]
		out[i].MissingCount, out[i].TrashedCount = h.missing, h.trashed
		out[i].PeopleCount = people[out[i].ID]
	}
	return out, nil
}

// tagVideoCounts returns, per tag id, how many active videos have exactly that tag. A tag
// with none is absent.
func (r *Repo) tagVideoCounts(ctx context.Context, ids []int64) (map[int64]int, error) {
	out := make(map[int64]int, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := r.db.QueryContext(ctx,
		`SELECT a.tag_id, COUNT(*) FROM video_all_tags a
		 JOIN videos v ON v.id = a.video_id AND v.active = 1 AND v.deleted_at IS NULL
		 WHERE a.tag_id IN (`+placeholders(len(ids))+`) GROUP BY a.tag_id`, toAnySlice(ids)...)
	if err != nil {
		return nil, fmt.Errorf("tag video counts: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var n int
		if err := rows.Scan(&id, &n); err != nil {
			return nil, err
		}
		out[id] = n
	}
	return out, rows.Err()
}

type tagHidden struct{ missing, trashed int }

// tagHiddenCounts returns, per tag id, its videos the video count leaves out
// (HOLODEX-657): missing from disk (inactive, not in Trash) and in Trash. A tag with
// neither is absent from the map.
func (r *Repo) tagHiddenCounts(ctx context.Context, ids []int64) (map[int64]tagHidden, error) {
	out := make(map[int64]tagHidden, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := r.db.QueryContext(ctx,
		`SELECT vt.tag_id,
		        SUM(v.deleted_at IS NULL), SUM(v.deleted_at IS NOT NULL)
		 FROM video_all_tags vt JOIN videos v ON v.id = vt.video_id
		 WHERE vt.tag_id IN (`+placeholders(len(ids))+`)
		   AND (v.active = 0 OR v.deleted_at IS NOT NULL)
		 GROUP BY vt.tag_id`,
		toAnySlice(ids)...)
	if err != nil {
		return nil, fmt.Errorf("tag hidden counts: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var h tagHidden
		if err := rows.Scan(&id, &h.missing, &h.trashed); err != nil {
			return nil, err
		}
		out[id] = h
	}
	return out, rows.Err()
}

type tagParent struct {
	id   int64
	name string
}

// tagParents returns each id's parent tag (id and name), keyed by id — absent from
// the map when the tag is a root (nil parent).
func (r *Repo) tagParents(ctx context.Context, ids []int64) (map[int64]tagParent, error) {
	out := make(map[int64]tagParent, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := r.db.QueryContext(ctx,
		`SELECT t.id, p.id, p.name FROM tags t JOIN tags p ON p.id = t.parent_tag_id
		 WHERE t.id IN (`+placeholders(len(ids))+`)`,
		toAnySlice(ids)...)
	if err != nil {
		return nil, fmt.Errorf("tag parents: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var p tagParent
		if err := rows.Scan(&id, &p.id, &p.name); err != nil {
			return nil, err
		}
		out[id] = p
	}
	return out, rows.Err()
}

// WritebackDisabledTagSet returns the subset of names that resolve (name key,
// then alias — the scanner's resolution) to a tag with writeback turned off,
// keyed by the name as given. The genres writeback drops these from its raw
// resolved side too, or an ignored tag would reach Genre through file:Genre
// (ADR-110 D1). A name resolving to no tag is simply absent.
func (r *Repo) WritebackDisabledTagSet(ctx context.Context, names []string) (map[string]bool, error) {
	idByName := make(map[string]int64, len(names))
	ids := make([]int64, 0, len(names))
	for _, n := range names {
		id, ok, err := r.LookupEntityIDByName(ctx, model.EntityTag, n)
		if err != nil {
			return nil, err
		}
		if ok {
			idByName[n] = id
			ids = append(ids, id)
		}
	}
	enabled, err := r.tagWritebackEnabled(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make(map[string]bool, len(idByName))
	for n, id := range idByName {
		if on, found := enabled[id]; found && !on {
			out[n] = true
		}
	}
	return out, nil
}

// tagWritebackEnabled returns each id's writeback_enabled flag, keyed by id
// (HOLODEX-239, ADR-077).
func (r *Repo) tagWritebackEnabled(ctx context.Context, ids []int64) (map[int64]bool, error) {
	out := make(map[int64]bool, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, writeback_enabled FROM tags WHERE id IN (`+placeholders(len(ids))+`)`,
		toAnySlice(ids)...)
	if err != nil {
		return nil, fmt.Errorf("tag writeback enabled: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var enabled bool
		if err := rows.Scan(&id, &enabled); err != nil {
			return nil, err
		}
		out[id] = enabled
	}
	return out, rows.Err()
}

// GetPerson returns a person by id with video count, or ErrNotFound.
func (r *Repo) GetPerson(ctx context.Context, id int64) (*model.Person, error) {
	var p model.Person
	err := r.db.QueryRowContext(ctx, `
		SELECT p.id, p.name,
		       (SELECT COUNT(*) FROM video_people vp JOIN videos v ON v.id = vp.video_id
		        WHERE vp.person_id = p.id AND v.active = 1 AND v.deleted_at IS NULL)
		FROM people p WHERE p.id = ?`, id).Scan(&p.ID, &p.Name, &p.VideoCount)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	// Attach owner-curated aliases (F23, ADR-036) for the detail view.
	if p.Aliases, err = r.AliasesForPerson(ctx, id); err != nil {
		return nil, err
	}
	if p.Tags, err = r.tagsForPerson(ctx, id); err != nil {
		return nil, err
	}
	return &p, nil
}

// PersonExists reports a person id is present (ErrNotFound otherwise), skipping
// the video-count and alias fetches GetPerson does — for cheap existence checks
// on the write path (e.g. before adding an alias).
func (r *Repo) PersonExists(ctx context.Context, id int64) error {
	var x int
	err := r.db.QueryRowContext(ctx, `SELECT 1 FROM people WHERE id = ?`, id).Scan(&x)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

// GetTag returns a tag by id with video count, or ErrNotFound.
func (r *Repo) GetTag(ctx context.Context, id int64) (*model.Tag, error) {
	var t model.Tag
	var parentID sql.NullInt64
	err := r.db.QueryRowContext(ctx, `
		SELECT t.id, t.name, t.parent_tag_id, t.writeback_enabled, t.writeback_from_people
		FROM tags t WHERE t.id = ?`, id).Scan(&t.ID, &t.Name, &parentID, &t.WritebackEnabled, &t.WritebackFromPeople)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if parentID.Valid {
		t.ParentTagID = &parentID.Int64
	}
	videos, err := r.tagVideoCounts(ctx, []int64{id})
	if err != nil {
		return nil, err
	}
	t.VideoCount = videos[id]
	if t.Aliases, err = r.AliasesForEntity(ctx, model.EntityTag, id); err != nil {
		return nil, err
	}
	if t.Ancestors, err = r.AncestorNamesForTag(ctx, id); err != nil {
		return nil, err
	}
	if t.Children, err = r.ChildrenForTag(ctx, id); err != nil {
		return nil, err
	}
	if t.Categories, err = r.CategoriesForTag(ctx, id); err != nil {
		return nil, err
	}
	images, err := r.tagImageVersions(ctx, []int64{id})
	if err != nil {
		return nil, err
	}
	t.ImageVersion = images[id]
	hidden, err := r.tagHiddenCounts(ctx, []int64{id})
	if err != nil {
		return nil, err
	}
	t.MissingCount, t.TrashedCount = hidden[id].missing, hidden[id].trashed
	if err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM video_tags WHERE tag_id = ? AND source = 'file'`, id).Scan(&t.FileTaggedCount); err != nil {
		return nil, fmt.Errorf("tag file-tagged count: %w", err)
	}
	people, err := r.tagPeopleCounts(ctx, []int64{id})
	if err != nil {
		return nil, err
	}
	t.PeopleCount = people[id]
	if err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM person_tags WHERE tag_id = ?`, id).Scan(&t.TaggedPeopleCount); err != nil {
		return nil, fmt.Errorf("tagged people count: %w", err)
	}
	return &t, nil
}

// ---------------------------------------------------------------------------
// Related media — "More with …" shelves (ADR-031, QW2/QW3)
// ---------------------------------------------------------------------------

// RelatedShelf is one "More with <entity>" set: the chosen person or tag and up to
// N random sibling videos, excluding the source item. Items is always non-nil (an
// empty shelf is valid — the entity exists on the item but has no other siblings).
type RelatedShelf struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	// DisplayName is the person shelf's decided name spelling (HOLODEX-461); empty
	// for the tag shelf and for an undecided person.
	DisplayName string        `json:"display_name,omitempty"`
	Items       []model.Video `json:"items"`
}

// RelatedMedia carries the person- and tag-keyed shelves for a media item. Either
// field is nil when the item has no people / no tags (ADR-031).
type RelatedMedia struct {
	Person *RelatedShelf `json:"person"`
	Tag    *RelatedShelf `json:"tag"`
}

// Related builds the two "More with …" shelves for a media item (ADR-031): one keyed
// to its most-connected person, one to its most distinctive tag, each filled with up
// to `limit` random sibling videos (excluding the item). Returns ErrNotFound if the
// item is missing or inactive. hideFullFilmVideos excludes full-film videos from the
// sibling shelves (RD6/HOLODEX-282) — pass h.filmsEnabled.
func (r *Repo) Related(ctx context.Context, videoID int64, limit int, hideFullFilmVideos bool) (*RelatedMedia, error) {
	if limit <= 0 {
		limit = 5
	}
	// The subject item must itself be visible (on disk, not soft-deleted) — a
	// soft-deleted item has no "more with" shelves, consistent with its 404 detail.
	var active int
	switch err := r.db.QueryRowContext(ctx,
		`SELECT active FROM videos WHERE id = ? AND deleted_at IS NULL`, videoID).Scan(&active); {
	case errors.Is(err, sql.ErrNoRows):
		return nil, ErrNotFound
	case err != nil:
		return nil, fmt.Errorf("related: load item: %w", err)
	case active == 0:
		return nil, ErrNotFound
	}

	out := &RelatedMedia{}
	var err error

	// Person shelf — the item's person with the highest global active-video count
	// (most-connected → most likely to populate the shelf); tie-break lowest id.
	if out.Person, err = r.relatedShelf(ctx, videoID, limit, hideFullFilmVideos, "person", "video_people", "person_id", `
		SELECT p.id, p.name
		FROM people p
		JOIN video_people vp ON vp.person_id = p.id
		WHERE vp.video_id = ?
		ORDER BY (SELECT COUNT(*) FROM video_people vp2 JOIN videos v ON v.id = vp2.video_id
		          WHERE vp2.person_id = p.id AND v.active = 1 AND v.deleted_at IS NULL) DESC,
		         p.id ASC
		LIMIT 1`); err != nil {
		return nil, err
	}
	// The shelf's "More with …" title is the person's Displayed As spelling (HOLODEX-461).
	if out.Person != nil {
		disp, err := r.DisplayNames(ctx, model.EnrichEntityPerson, "name")
		if err != nil {
			return nil, err
		}
		out.Person.DisplayName = disp[out.Person.ID]
	}

	// Tag shelf — the item's most *distinctive* tag: maximize c·(1 − c/N), where c is
	// the tag's global active-video count and N is the total active videos. Rewards
	// shared tags but demotes near-universal ones (ADR-031); tie-break higher c, lowest id.
	if out.Tag, err = r.relatedShelf(ctx, videoID, limit, hideFullFilmVideos, "tag", "video_all_tags", "tag_id", `
		SELECT id, name FROM (
			SELECT t.id AS id, t.name AS name, COUNT(*) AS cnt
			FROM video_all_tags a
			JOIN videos v ON v.id = a.video_id AND v.active = 1 AND v.deleted_at IS NULL
			JOIN tags t ON t.id = a.tag_id
			WHERE a.tag_id IN (SELECT tag_id FROM video_all_tags WHERE video_id = ?)
			GROUP BY t.id, t.name
		)
		CROSS JOIN (SELECT COUNT(*) AS total FROM videos WHERE active = 1 AND deleted_at IS NULL) AS n
		ORDER BY (cnt * (1.0 - cnt * 1.0 / n.total)) DESC, cnt DESC, id ASC
		LIMIT 1`); err != nil {
		return nil, err
	}

	return out, nil
}

// relatedShelf picks one keyed entity for a media item via pickQuery (which scans
// id, name and takes the video id as its only arg), then fills the shelf with random
// siblings sharing that entity through junction/fk. Returns (nil, nil) when the item
// has no such entity — a present-but-empty shelf still comes back with id/name.
func (r *Repo) relatedShelf(ctx context.Context, videoID int64, limit int, hideFullFilmVideos bool, label, junction, fk, pickQuery string) (*RelatedShelf, error) {
	var id int64
	var name string
	switch err := r.db.QueryRowContext(ctx, pickQuery, videoID).Scan(&id, &name); {
	case errors.Is(err, sql.ErrNoRows):
		return nil, nil
	case err != nil:
		return nil, fmt.Errorf("related: pick %s: %w", label, err)
	}
	items, err := r.randomSiblings(ctx, junction, fk, id, videoID, limit, hideFullFilmVideos)
	if err != nil {
		return nil, err
	}
	return &RelatedShelf{ID: id, Name: name, Items: items}, nil
}

// randomSiblings returns up to `limit` active videos that share entity keyID via the
// junction table (video_people/person_id or video_all_tags/tag_id), excluding excludeID,
// in random order. junction and fk are caller-controlled constants, never user input.
// This is the project's only ORDER BY RANDOM() (ADR-031) — kept here rather than in
// VideoFilter so the general list path stays deterministically ordered.
// hideFullFilmVideos additionally excludes videos marked full_film for their linked
// film (RD6/HOLODEX-282), matching VideoFilter.HideFullFilmVideos elsewhere.
func (r *Repo) randomSiblings(ctx context.Context, junction, fk string, keyID, excludeID int64, limit int, hideFullFilmVideos bool) ([]model.Video, error) {
	q := `SELECT v.id, v.file_path, v.file_size, v.title, v.duration_sec, v.width, v.height,
	             v.video_codec, v.audio_codec, v.bitrate_kbps, v.container,
	             v.recorded_at, v.indexed_at, v.file_mtime, v.thumbnail_state
	      FROM videos v
	      WHERE v.active = 1 AND v.deleted_at IS NULL AND v.id != ?
	        AND v.id IN (SELECT j.video_id FROM ` + junction + ` j WHERE j.` + fk + ` = ?)`
	if hideFullFilmVideos {
		q += ` AND ` + hideFullFilmVideosClause
	}
	q += ` ORDER BY RANDOM() LIMIT ?`
	rows, err := r.db.QueryContext(ctx, q, excludeID, keyID, limit)
	if err != nil {
		return nil, fmt.Errorf("related siblings: %w", err)
	}
	defer rows.Close()
	out := make([]model.Video, 0, limit) // non-nil → empty shelf serializes as []
	for rows.Next() {
		v, err := scanVideo(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := r.attachAssociations(ctx, out); err != nil {
		return nil, err
	}
	return out, nil
}

// ---------------------------------------------------------------------------
// Global search (ADR-017, F4.10)
// ---------------------------------------------------------------------------

// SearchResult is the mixed-entity payload for the global search box.
type SearchResult struct {
	Videos  []model.Video  `json:"videos"`
	People  []model.Person `json:"people"`
	Tags    []model.Tag    `json:"tags"`
	Studios []model.Studio `json:"studios"`
	Films   []model.Film   `json:"films"`
}

// Search runs a prefix FTS query across videos, people, tags, studios, and (when
// filmsEnabled) films (limit per group). filmsEnabled also excludes full-film
// videos from the video results, same as every other list surface (RD6/
// HOLODEX-282, F56/HOLODEX-283) — the one caller passes h.filmsEnabled.
func (r *Repo) Search(ctx context.Context, query string, limit int, filmsEnabled bool) (SearchResult, error) {
	if limit <= 0 {
		limit = 10
	}
	limit = min(limit, maxListLimit)
	q := strings.TrimSpace(query)
	if q == "" {
		// Non-nil so an empty query marshals every field as `[]`, never `null`
		// (HOLODEX-275), without paying for capacity no result will ever fill.
		return SearchResult{
			Videos:  []model.Video{},
			People:  []model.Person{},
			Tags:    []model.Tag{},
			Studios: []model.Studio{},
			Films:   []model.Film{},
		}, nil
	}
	// Non-nil so a zero-hit category marshals as `[]`, never `null` (HOLODEX-275). Not
	// capacity-hinted to limit: limit is caller-supplied, and sizing an allocation
	// directly off it is exactly the excessive-allocation pattern CodeQL flags, even
	// once limit is capped above (its own value is still attacker-influenced). Videos
	// is populated wholesale from ListVideos (already non-nil) below.
	res := SearchResult{
		People:  []model.Person{},
		Tags:    []model.Tag{},
		Studios: []model.Studio{},
		Films:   []model.Film{},
	}
	match := ftsPrefixQuery(q)

	// People first (so their media can be folded into the video results below):
	// canonical-name matches, then alias-only matches (F23, ADR-036), deduped by id
	// so a person matching both its name and an alias appears once.
	pr, err := r.db.QueryContext(ctx, `
		SELECT p.id, p.name FROM people_fts f JOIN people p ON p.id = f.rowid
		WHERE people_fts MATCH ? `+searchNameOrder("p")+` LIMIT ?`, match, q, limit)
	if err != nil {
		return res, fmt.Errorf("search people: %w", err)
	}
	defer pr.Close()
	seen := make(map[int64]struct{})
	for pr.Next() {
		var p model.Person
		if err := pr.Scan(&p.ID, &p.Name); err != nil {
			return res, err
		}
		seen[p.ID] = struct{}{}
		res.People = append(res.People, p)
	}
	if err := pr.Err(); err != nil {
		return res, err
	}
	if remaining := limit - len(res.People); remaining > 0 {
		aliasHits, err := r.searchPeopleByAlias(ctx, match, remaining)
		if err != nil {
			return res, err
		}
		for _, p := range aliasHits {
			if _, dup := seen[p.ID]; dup {
				continue
			}
			seen[p.ID] = struct{}{}
			res.People = append(res.People, p)
			if len(res.People) >= limit {
				break
			}
		}
	}
	// Display spellings (F60 RD9, HOLODEX-378): the row shows what a standing name
	// decision selects, and an entity whose display spelling — but not its canonical
	// name or an alias — matches still surfaces.
	disp, extra, err := r.displayNameMatches(ctx, model.EnrichEntityPerson, "name", q, seen, limit-len(res.People))
	if err != nil {
		return res, err
	}
	for i := range res.People {
		res.People[i].DisplayName = disp[res.People[i].ID]
	}
	if len(extra) > 0 {
		er, err := r.db.QueryContext(ctx, `SELECT id, name FROM people WHERE id IN (`+placeholders(len(extra))+`)`, toAnySlice(extra)...)
		if err != nil {
			return res, fmt.Errorf("search people by display name: %w", err)
		}
		defer er.Close()
		for er.Next() {
			var p model.Person
			if err := er.Scan(&p.ID, &p.Name); err != nil {
				return res, err
			}
			p.DisplayName = disp[p.ID]
			seen[p.ID] = struct{}{}
			res.People = append(res.People, p)
		}
		if err := er.Err(); err != nil {
			return res, err
		}
	}

	tr, err := r.db.QueryContext(ctx, `
		SELECT t.id, t.name FROM tags_fts f JOIN tags t ON t.id = f.rowid
		WHERE tags_fts MATCH ? `+searchNameOrder("t")+` LIMIT ?`, match, q, limit)
	if err != nil {
		return res, fmt.Errorf("search tags: %w", err)
	}
	defer tr.Close()
	seenTags := make(map[int64]struct{})
	for tr.Next() {
		var t model.Tag
		if err := tr.Scan(&t.ID, &t.Name); err != nil {
			return res, err
		}
		seenTags[t.ID] = struct{}{}
		res.Tags = append(res.Tags, t)
	}
	if err := tr.Err(); err != nil {
		return res, err
	}
	// Then alias-only tag matches (F43 P0-9, HOLODEX-507), deduped by id like people
	// above, so a tag matching its name and an alias appears once, by its name.
	if remaining := limit - len(res.Tags); remaining > 0 {
		aliasHits, err := r.searchTagsByAlias(ctx, match, remaining)
		if err != nil {
			return res, err
		}
		for _, t := range aliasHits {
			if _, dup := seenTags[t.ID]; dup {
				continue
			}
			seenTags[t.ID] = struct{}{}
			res.Tags = append(res.Tags, t)
		}
	}
	// Every tag hit carries its aliases (HOLODEX-612), so the add-tag input can match
	// the typed text against them. A name hit needs them too: "science-fiction" FTS-
	// matches the name's words but is only a substring of its dashed alias.
	tagHitIDs := make([]int64, len(res.Tags))
	for i, t := range res.Tags {
		tagHitIDs[i] = t.ID
	}
	tagAliases, err := r.AliasesForEntities(ctx, model.EntityTag, tagHitIDs)
	if err != nil {
		return res, err
	}
	for i := range res.Tags {
		res.Tags[i].Aliases = tagAliases[res.Tags[i].ID]
	}

	// Studios: FTS name matches, a new entity group (F38, ADR-053).
	sr, err := r.db.QueryContext(ctx, `
		SELECT s.id, s.name FROM studios_fts f JOIN studios s ON s.id = f.rowid
		WHERE studios_fts MATCH ? `+searchNameOrder("s")+` LIMIT ?`, match, q, limit)
	if err != nil {
		return res, fmt.Errorf("search studios: %w", err)
	}
	defer sr.Close()
	seenS := make(map[int64]struct{})
	for sr.Next() {
		var s model.Studio
		if err := sr.Scan(&s.ID, &s.Name); err != nil {
			return res, err
		}
		seenS[s.ID] = struct{}{}
		res.Studios = append(res.Studios, s)
	}
	if err := sr.Err(); err != nil {
		return res, err
	}
	// Then alias-only studio matches (F43 P0-9, HOLODEX-508), deduped by id like tags
	// above, so a studio matching its name and an alias appears once, by its name.
	if remaining := limit - len(res.Studios); remaining > 0 {
		aliasHits, err := r.searchStudiosByAlias(ctx, match, remaining)
		if err != nil {
			return res, err
		}
		for _, s := range aliasHits {
			if _, dup := seenS[s.ID]; dup {
				continue
			}
			seenS[s.ID] = struct{}{}
			res.Studios = append(res.Studios, s)
		}
	}
	dispS, extraS, err := r.displayNameMatches(ctx, model.EnrichEntityStudio, "name", q, seenS, limit-len(res.Studios))
	if err != nil {
		return res, err
	}
	for i := range res.Studios {
		res.Studios[i].DisplayName = dispS[res.Studios[i].ID]
	}
	if len(extraS) > 0 {
		er, err := r.db.QueryContext(ctx, `SELECT id, name FROM studios WHERE id IN (`+placeholders(len(extraS))+`)`, toAnySlice(extraS)...)
		if err != nil {
			return res, fmt.Errorf("search studios by display name: %w", err)
		}
		defer er.Close()
		for er.Next() {
			var s model.Studio
			if err := er.Scan(&s.ID, &s.Name); err != nil {
				return res, err
			}
			s.DisplayName = dispS[s.ID]
			res.Studios = append(res.Studios, s)
		}
		if err := er.Err(); err != nil {
			return res, err
		}
	}

	// Active-video counts on the entity hits (HOLODEX-586): the bounded pickers that
	// replaced whole-list reads (merge picker, add-tag input) show a count per row and
	// in the merge confirm. Same count the list reads give (direct links only).
	if err := fillSearchVideoCounts(ctx, r, "video_people", "person_id", res.People, func(p *model.Person) (int64, *int) { return p.ID, &p.VideoCount }); err != nil {
		return res, err
	}
	if err := fillSearchVideoCounts(ctx, r, "video_all_tags", "tag_id", res.Tags, func(t *model.Tag) (int64, *int) { return t.ID, &t.VideoCount }); err != nil {
		return res, err
	}
	tagPeople, err := r.tagPeopleCounts(ctx, tagHitIDs)
	if err != nil {
		return res, err
	}
	for i := range res.Tags {
		res.Tags[i].PeopleCount = tagPeople[res.Tags[i].ID]
	}
	if err := fillSearchVideoCounts(ctx, r, "video_studios", "studio_id", res.Studios, func(s *model.Studio) (int64, *int) { return s.ID, &s.VideoCount }); err != nil {
		return res, err
	}
	// Image versions + halo on the studio hits, batched (F94): the studio hover card on a
	// search result shows the logo box without a second fetch.
	if err := r.attachStudioImages(ctx, res.Studios); err != nil {
		return res, err
	}

	// Videos: title matches first, then the media of every matched entity (incl.
	// alias matches) so searching its name OR alias returns its library — the merge
	// promise (F23, ADR-036; F43 P0-9, HOLODEX-511). Specific → broad: person, then
	// studio, then tag (sub-tags included, like the tag page), so a broad tag can't
	// crowd out a person's media. Deduped by id, capped at limit.
	titleVids, _, err := r.ListVideos(ctx, VideoFilter{Query: q, Limit: limit, HideFullFilmVideos: filmsEnabled})
	if err != nil {
		return res, err
	}
	res.Videos = titleVids
	seenV := make(map[int64]struct{}, len(res.Videos))
	for _, v := range res.Videos {
		seenV[v.ID] = struct{}{}
	}
	var peopleIDs, studioIDs, tagIDs []int64
	for _, p := range res.People {
		peopleIDs = append(peopleIDs, p.ID)
	}
	for _, s := range res.Studios {
		studioIDs = append(studioIDs, s.ID)
	}
	for _, t := range res.Tags {
		tagIDs = append(tagIDs, t.ID)
	}
	for _, f := range []VideoFilter{{PersonIDsAny: peopleIDs}, {StudioIDsAny: studioIDs}, {TagIDsAny: tagIDs}} {
		if len(res.Videos) >= limit {
			break
		}
		if len(f.PersonIDsAny)+len(f.StudioIDsAny)+len(f.TagIDsAny) == 0 {
			continue
		}
		f.Limit, f.HideFullFilmVideos = limit, filmsEnabled
		more, _, err := r.ListVideos(ctx, f)
		if err != nil {
			return res, err
		}
		for _, v := range more {
			if _, dup := seenV[v.ID]; dup {
				continue
			}
			seenV[v.ID] = struct{}{}
			res.Videos = append(res.Videos, v)
			if len(res.Videos) >= limit {
				break
			}
		}
	}

	// Films: FTS name matches, a new entity group gated on filmsEnabled (F56/
	// HOLODEX-283) — reuses SearchFilms rather than a hand-rolled query so poster/
	// video_count stay in sync with the dedicated /films?q= endpoint.
	if filmsEnabled {
		films, err := r.SearchFilms(ctx, q, limit)
		if err != nil {
			return res, err // SearchFilms already wraps with its own "search films: " context
		}
		res.Films = films
		seenF := make(map[int64]struct{}, len(films))
		for _, f := range films {
			seenF[f.ID] = struct{}{}
		}
		// The film title's provider spelling is stored under `title` (ADR-086 §3).
		dispF, extraF, err := r.displayNameMatches(ctx, model.EnrichEntityFilm, "title", q, seenF, limit-len(res.Films))
		if err != nil {
			return res, err
		}
		for i := range res.Films {
			res.Films[i].DisplayName = dispF[res.Films[i].ID]
		}
		if len(extraF) > 0 {
			fr, err := r.db.QueryContext(ctx, `SELECT `+filmSelectCols+` FROM films f WHERE f.deleted_at IS NULL AND f.id IN (`+placeholders(len(extraF))+`)`, toAnySlice(extraF)...)
			if err != nil {
				return res, fmt.Errorf("search films by display name: %w", err)
			}
			defer fr.Close()
			more, err := scanFilms(fr)
			if err != nil {
				return res, err
			}
			if err := r.attachFilmImages(ctx, more); err != nil {
				return res, err
			}
			for _, f := range more {
				f.DisplayName = dispF[f.ID]
				res.Films = append(res.Films, f)
			}
		}
	}
	return res, nil
}

// searchNameOrder ranks a Search entity leg's FTS hits: the exact name first (so a
// typed name always survives the LIMIT — the bounded pickers resolve against it,
// HOLODEX-586), then by name. Its one bind argument is the trimmed query.
func searchNameOrder(alias string) string {
	return "ORDER BY (" + alias + ".name = ? COLLATE NOCASE) DESC, " + alias + ".name COLLATE NOCASE"
}

// fillSearchVideoCounts sets each Search hit's active-video count in one grouped
// read over the junction table; a hit with no active video keeps 0.
func fillSearchVideoCounts[T any](ctx context.Context, r *Repo, junction, fk string, hits []T, field func(*T) (int64, *int)) error {
	if len(hits) == 0 {
		return nil
	}
	ids := make([]int64, len(hits))
	for i := range hits {
		ids[i], _ = field(&hits[i])
	}
	rows, err := r.db.QueryContext(ctx, `SELECT j.`+fk+`, COUNT(*) FROM `+junction+` j
		JOIN videos v ON v.id = j.video_id AND v.active = 1 AND v.deleted_at IS NULL
		WHERE j.`+fk+` IN (`+placeholders(len(ids))+`) GROUP BY j.`+fk, toAnySlice(ids)...)
	if err != nil {
		return fmt.Errorf("search video counts (%s): %w", junction, err)
	}
	defer rows.Close()
	counts := make(map[int64]int, len(ids))
	for rows.Next() {
		var id int64
		var n int
		if err := rows.Scan(&id, &n); err != nil {
			return err
		}
		counts[id] = n
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for i := range hits {
		id, n := field(&hits[i])
		*n = counts[id]
	}
	return nil
}

// displayNameMatches is Search's display-spelling leg for one entity kind: the
// spellings selected by standing name decisions (for overlaying onto rows already
// found) plus the ids — not yet seen, capped at room, id-ordered for stable output —
// whose spelling matches the query.
func (r *Repo) displayNameMatches(ctx context.Context, entityType, providerKey, q string, seen map[int64]struct{}, room int) (map[int64]string, []int64, error) {
	disp, err := r.DisplayNames(ctx, entityType, providerKey)
	if err != nil {
		return nil, nil, err
	}
	var extra []int64
	for id, v := range disp {
		if _, dup := seen[id]; dup || !matchesDisplayQuery(v, q) {
			continue
		}
		extra = append(extra, id)
	}
	slices.Sort(extra)
	if room < 0 {
		room = 0
	}
	if len(extra) > room {
		extra = extra[:room]
	}
	return disp, extra, nil
}

// ---------------------------------------------------------------------------
// helpers
// ---------------------------------------------------------------------------

// rowScanner is satisfied by both *sql.Row and *sql.Rows.
type rowScanner interface{ Scan(...any) error }

func scanVideo(s rowScanner) (model.Video, error) {
	var (
		v          model.Video
		recorded   sql.NullString
		indexedStr string
		mtimeStr   string
		thumbState sql.NullString
	)
	if err := s.Scan(&v.ID, &v.FilePath, &v.FileSize, &v.Title, &v.Duration,
		&v.Width, &v.Height, &v.VideoCodec, &v.AudioCodec, &v.BitrateKbps, &v.Container,
		&recorded, &indexedStr, &mtimeStr, &thumbState); err != nil {
		return model.Video{}, err
	}
	v.ThumbnailState = thumbState.String
	if recorded.Valid && recorded.String != "" {
		if t, err := time.Parse(timeLayout, recorded.String); err == nil {
			v.RecordedAt = &t
		}
	}
	v.IndexedAt, _ = time.Parse(timeLayout, indexedStr)
	v.FileMtime, _ = time.Parse(timeLayout, mtimeStr)
	v.Active = true
	return v, nil
}

// ftsPrefixQuery turns free text into a prefix MATCH expression so results
// update as the user types: "the sun" -> `"the"* "sun"*`. Quoting each token
// neutralizes FTS5 operator characters in user input.
func ftsPrefixQuery(s string) string {
	fields := strings.Fields(s)
	parts := make([]string, 0, len(fields))
	for _, f := range fields {
		f = strings.ReplaceAll(f, `"`, "")
		if f == "" {
			continue
		}
		parts = append(parts, `"`+f+`"*`)
	}
	if len(parts) == 0 {
		return `""`
	}
	return strings.Join(parts, " ")
}

func placeholders(n int) string {
	if n <= 0 {
		return ""
	}
	return strings.TrimSuffix(strings.Repeat("?,", n), ",")
}

// toAnySlice boxes a typed slice into []any for variadic query args.
func toAnySlice[T any](in []T) []any {
	out := make([]any, len(in))
	for i, v := range in {
		out[i] = v
	}
	return out
}
