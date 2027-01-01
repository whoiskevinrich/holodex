package repo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"holodex/internal/model"
)

// Films (F56, ADR-085): the first entity whose video membership (film_videos) is an
// owner ASSERTION, not a value derived from resolved fields -- see FilmAttachment's
// doc comment below. Films ride the shared alias/merge identity spine (F43) since
// HOLODEX-376 (ADR-096 D3), on a COMPOSITE key: filmKey = (lower(trim(name)), year),
// ux_films_namekey (migration 0047). A title collision across different years is the
// common, legitimate case here (Superman II 1980 / 2006), so a same-title/other-year
// pair is never folded by the resolve path -- it is queued for the owner (RD4), the
// "detect + prompt, never auto-merge homonyms" posture ADR-061 took for people.

// FilmAttachment is one video's link to a film (F56, ADR-085 §4) -- read to inject
// synthetic "film:<id>" resolver-source candidates at the getMedia call site. Unlike
// StudiosForVideos/PeopleForVideos, film_videos is an asserted owner link with no
// reconciler, so this is a plain read with no relink semantics.
type FilmAttachment struct {
	FilmID     int64  `json:"film_id"`
	FilmName   string `json:"film_name"`
	IsFullFilm bool   `json:"is_full_film"`
	// CanonicalName is films.name, which AttachFilmDisplayNames never overwrites: the
	// spelling the video's "collection"/"title" candidates carry, because writeback
	// writes it to the file (HOLODEX-680). FilmName is for display.
	CanonicalName string `json:"-"`
	// SceneNumber is nil for an unnumbered scene (or a full-film attachment, which
	// carries no scene number) -- added for the media detail page's Films section
	// pill badge (design handoff §3a), which needs "#6" or "Full film", not just the
	// is_full_film flag.
	SceneNumber *int64 `json:"scene_number"`
	// PosterVersion is the film's displayed poster row id, or 0 when the film has no
	// poster. Internal: the API layer turns it into PosterURL, exactly as it does for
	// Film.ImageVersions -- URL shapes live in the API layer, never the repo. Carries
	// filmImageVersions' upload-over-provider precedence, same as the film detail read.
	PosterVersion int64 `json:"-"`
	// PosterURL is the serving URL for the film's poster, filled by the API layer from
	// PosterVersion. Empty when the film has no poster, in which case the SPA renders
	// its monogram plate -- without this the media detail page's Films chips could only
	// ever draw the monogram, since the attachment carried no image at all.
	PosterURL string `json:"poster_url,omitempty"`
}

// FilmsForVideo returns the films a single video is attached to (F56, ADR-085) -- a
// video may belong to zero to many films. Ordered by film name for deterministic
// output. A thin wrapper over FilmsForVideos so the two share one scan.
func (r *Repo) FilmsForVideo(ctx context.Context, videoID int64) ([]FilmAttachment, error) {
	byVideo, err := r.FilmsForVideos(ctx, []int64{videoID})
	if err != nil {
		return nil, err
	}
	return byVideo[videoID], nil
}

// FilmsForVideos returns each of the given videos' film attachments, keyed by
// video id -- a batched form of FilmsForVideo (avoids an N+1 when the film→video
// candidates picker needs to flag "already attached elsewhere" across a page of
// results). Videos with no film link are absent from the map.
func (r *Repo) FilmsForVideos(ctx context.Context, ids []int64) (map[int64][]FilmAttachment, error) {
	if len(ids) == 0 {
		return map[int64][]FilmAttachment{}, nil
	}
	// A trashed film is no attachment at all (F78 RD5/RD9): this one read feeds the
	// media page's chips, the resolver's film candidates, completeness and the pickers.
	q := `SELECT fv.video_id, f.id, f.name, fv.is_full_film, fv.scene_number
	      FROM film_videos fv JOIN films f ON f.id = fv.film_id
	      WHERE fv.video_id IN (` + placeholders(len(ids)) + `) AND ` + liveFilm + `
	      ORDER BY fv.video_id, f.name COLLATE NOCASE`
	rows, err := r.db.QueryContext(ctx, q, toAnySlice(ids)...)
	if err != nil {
		return nil, fmt.Errorf("films for videos: %w", err)
	}
	defer rows.Close()
	out := make(map[int64][]FilmAttachment, len(ids))
	for rows.Next() {
		var vid int64
		var fa FilmAttachment
		var isFull int
		if err := rows.Scan(&vid, &fa.FilmID, &fa.FilmName, &isFull, &fa.SceneNumber); err != nil {
			return nil, err
		}
		fa.IsFullFilm = isFull != 0
		fa.CanonicalName = fa.FilmName
		out[vid] = append(out[vid], fa)
	}
	return out, rows.Err()
}

// AttachFilmPosters fills PosterVersion on each attachment from film_images, in ONE
// batch query -- the same filmImageVersions read the film list/detail paths use, so a
// media page's chip and the film's own page agree on which image wins when a film holds
// both an uploaded and a provider-sourced poster.
//
// Deliberately NOT folded into FilmsForVideos: only the media detail read renders a
// poster. The attach-candidates picker uses attachments to flag "already attached", and
// the studio cascade's membership check reads FilmID alone -- and that one runs once per
// attached video, so welding a poster query into the shared read turned an N-query
// cascade into 2N, half of it discarded.
func (r *Repo) AttachFilmPosters(ctx context.Context, films []FilmAttachment) error {
	ids := make([]int64, len(films))
	for i, fa := range films {
		ids[i] = fa.FilmID
	}
	versions, err := r.filmImageVersions(ctx, ids)
	if err != nil {
		return err
	}
	for i := range films {
		films[i].PosterVersion = versions[films[i].FilmID][model.FilmImagePoster]
	}
	return nil
}

// AttachFilmDisplayNames replaces each attachment's FilmName with the film's display
// spelling when a standing `name` decision picks one (F60 RD9), so the media page's
// chip reads what the film page shows (ADR-122). Takes any number of attachment
// slices — one per video — so a page of videos costs one query. Like
// AttachFilmPosters, kept out of FilmsForVideos: the studio cascade's membership
// check reads FilmID alone and runs once per video.
func (r *Repo) AttachFilmDisplayNames(ctx context.Context, groups ...[]FilmAttachment) error {
	empty := true
	for _, films := range groups {
		if len(films) > 0 {
			empty = false
			break
		}
	}
	if empty {
		return nil
	}
	disp, err := r.DisplayNames(ctx, model.EnrichEntityFilm, "title")
	if err != nil {
		return err
	}
	for _, films := range groups {
		for i := range films {
			if name, ok := disp[films[i].FilmID]; ok {
				films[i].FilmName = name
			}
		}
	}
	return nil
}

// ErrFilmExists is returned by CreateFilm when name+year already names a film --
// get-or-create, not a hard failure (the returned id is the existing film's), so the
// video→film picker's "create new" action is idempotent against a duplicate submit.
var ErrFilmExists = errors.New("film already exists")

// ErrFilmTrashed is returned by CreateFilm when name+year names a film in Trash
// (F78 RD6): the key stays held, so the caller offers that film's restore instead —
// the returned id is the trashed film's.
var ErrFilmTrashed = errors.New("film is in Trash")

// ErrSceneNumberTaken is returned by AttachFilmVideo/BulkAttachFilmVideos when the
// requested scene number is already occupied within the film (spec: reject naming
// the current occupant, never a silent swap or auto-bump renumber).
var ErrSceneNumberTaken = errors.New("scene number already taken")

// ErrFilmVideoAlreadyAttached is returned when the (film, video) pair is already
// linked. Attach is deliberately not an idempotent upsert: a second attach call with
// a different scene number/is_full_film would otherwise silently change the existing
// owner assertion.
var ErrFilmVideoAlreadyAttached = errors.New("video already attached to this film")

// FilmSceneCollision names the video already occupying a scene number, letting the
// API layer's 409 name the occupant instead of just rejecting blind.
type FilmSceneCollision struct {
	VideoID    int64  `json:"video_id"`
	VideoTitle string `json:"video_title"`
}

// FilmYearCollision names the film already holding (name, year), so a rejected
// year fill can say *which* film it clashed with rather than failing blind --
// deliberately the same posture as FilmSceneCollision above (F59/ADR-089 D3; no
// silent swap, no auto-bump).
type FilmYearCollision struct {
	FilmID   int64  `json:"film_id"`
	FilmName string `json:"film_name"`
	Year     int    `json:"year"`
	// Trashed marks an occupant that is in Trash (F78 RD6): the SPA offers its restore
	// rather than a link to a page that 404s.
	Trashed bool `json:"trashed,omitempty"`
}

// nullableYear turns a zero-or-negative "no year" sentinel into SQL NULL --
// films.year is nullable (migration 0043); 0 is not a valid release year.
func nullableYear(year int) any {
	if year <= 0 {
		return nil
	}
	return year
}

// scanFilm reads one films row plus its scene count and full-film flag from a *sql.Row-shaped
// scanner, shared by GetFilm/ListFilmsPage/SearchFilms.
func scanFilm(scan func(...any) error) (model.Film, error) {
	var f model.Film
	var year sql.NullInt64
	if err := scan(&f.ID, &f.Name, &year, &f.VideoCount, &f.HasFullFilm); err != nil {
		return model.Film{}, err
	}
	if year.Valid {
		f.Year = int(year.Int64)
	}
	return f, nil
}

// scanFilms drains a filmSelectCols result set. Non-nil so a zero-row result
// marshals as `[]`, never `null` (HOLODEX-275).
func scanFilms(rows *sql.Rows) ([]model.Film, error) {
	out := []model.Film{}
	for rows.Next() {
		f, err := scanFilm(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

// video_count excludes full-film rows — it's rendered client-side as a scene count
// (the films list's "N scenes" label), and a full-film-only release with no
// separate scene rips would otherwise be mislabeled "1 scene". has_full_film reports
// those rows instead (HOLODEX-683).
const filmSelectCols = `f.id, f.name, f.year,
	(SELECT COUNT(*) FROM film_videos fv JOIN videos v ON v.id = fv.video_id
	 WHERE fv.film_id = f.id AND fv.is_full_film = 0 AND v.active = 1 AND v.deleted_at IS NULL) AS video_count,
	EXISTS (SELECT 1 FROM film_videos fv JOIN videos v ON v.id = fv.video_id
	 WHERE fv.film_id = f.id AND fv.is_full_film = 1 AND v.active = 1 AND v.deleted_at IS NULL) AS has_full_film`

// CreateFilm is films' resolve-or-create (ADR-096 D3 / spec RD4), the film-shaped
// counterpart of resolveOrCreateByName. A `year` of 0 means "no year given". In order:
//
//  1. filmKey match -- same title (nameKey) AND the same year -> that film, ErrFilmExists.
//  2. Alias routing: the title matches another film's canonical name or one of its
//     aliases under a DIFFERENT year. Routes there only when the request carries no
//     year and exactly one film answers to the title (the alias-key is unique per kind,
//     so an alias hit is always exactly one); with a year that disagrees, or with two
//     same-title films and no year to pick between them, nothing is auto-routed.
//  3. Otherwise insert. Every same-title film skipped in step 2 is queued for the owner
//     as a 'same-title' review pair (never folded silently -- Superman II 1980 / 2006
//     are two films), alongside the loose near-miss flag every kind gets on create.
func (r *Repo) CreateFilm(ctx context.Context, name string, year int) (int64, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return 0, fmt.Errorf("create film: name is required")
	}
	r.writeMu.Lock()
	defer r.writeMu.Unlock()

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback() //nolint:errcheck // no-op after Commit

	nameKey := nameKeyExpr(model.EnrichEntityFilm, "?")
	var existing int64
	var trashed bool
	err = tx.QueryRowContext(ctx,
		`SELECT id, deleted_at IS NOT NULL FROM films WHERE `+nameKeyExpr(model.EnrichEntityFilm, "name")+` = `+nameKey+` AND year IS ?`,
		name, nullableYear(year)).Scan(&existing, &trashed)
	switch {
	case err == nil && trashed:
		return existing, ErrFilmTrashed
	case err == nil:
		return existing, ErrFilmExists
	case !errors.Is(err, sql.ErrNoRows):
		return 0, fmt.Errorf("check film exists: %w", err)
	}

	// Same-title films under any other year: canonical name ∪ alias (step 2). A film
	// in Trash is never a routing target (F78 RD5).
	rows, err := tx.QueryContext(ctx, `
		SELECT f.id, f.year FROM films f WHERE `+nameKeyExpr(model.EnrichEntityFilm, "f.name")+` = `+nameKey+` AND `+liveFilm+`
		UNION
		SELECT f.id, f.year FROM entity_aliases a JOIN films f ON f.id = a.entity_id
		WHERE a.entity_type = 'film' AND a.alias_key = `+nameKey+` AND `+liveFilm,
		name, name)
	if err != nil {
		return 0, fmt.Errorf("check film aliases: %w", err)
	}
	type sameTitle struct {
		id   int64
		year int
	}
	var candidates []sameTitle
	for rows.Next() {
		var c sameTitle
		var y sql.NullInt64
		if err := rows.Scan(&c.id, &y); err != nil {
			rows.Close()
			return 0, fmt.Errorf("check film aliases: %w", err)
		}
		c.year = int(y.Int64)
		candidates = append(candidates, c)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, fmt.Errorf("check film aliases: %w", err)
	}
	for _, c := range candidates {
		if year != 0 && c.year == year {
			return c.id, ErrFilmExists // an alias under the requested year
		}
	}
	if year == 0 && len(candidates) == 1 {
		return candidates[0].id, ErrFilmExists
	}

	res, err := tx.ExecContext(ctx, `INSERT INTO films (name, year) VALUES (?, ?)`, name, nullableYear(year))
	if err != nil {
		return 0, fmt.Errorf("create film: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("create film: %w", err)
	}
	// Every candidate skipped above is exactly the same-title set queueFilmSameTitle
	// finds again (the new row is excluded as self).
	if err := queueFilmSameTitle(ctx, tx, id, name); err != nil {
		return 0, err
	}
	if err := FlagNearMiss(ctx, tx, model.EnrichEntityFilm, id); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit create film: %w", err)
	}
	return id, nil
}

// queueFilmSameTitle records a 'same-title' review pair between filmID and every OTHER
// film that answers to `name` — by canonical title or alias, under any year (RD4's
// "otherwise the name goes to the near-miss queue, never auto-routed"). The pair is
// the non-fuzzy kind: it stays until the owner merges or keeps separate, because two
// same-title films are not a spelling near-miss ListReviewPairs could re-validate
// away. Kept-separate pairs are skipped; idempotent. Runs on create (CreateFilm) and on
// a film rename (RenameEntity), the two moments a film acquires a title.
func queueFilmSameTitle(ctx context.Context, ex execer, filmID int64, name string) error {
	nameKey := nameKeyExpr(model.EnrichEntityFilm, "?2")
	_, err := ex.ExecContext(ctx, `
		INSERT OR IGNORE INTO identity_review_queue (entity_type, id_lo, id_hi, variation)
		SELECT 'film', min(o.id, ?1), max(o.id, ?1), 'same-title'
		FROM (SELECT id FROM films WHERE `+nameKeyExpr(model.EnrichEntityFilm, "name")+` = `+nameKey+`
		      UNION SELECT entity_id FROM entity_aliases WHERE entity_type = 'film' AND alias_key = `+nameKey+`) o
		WHERE o.id <> ?1
		  AND o.id IN (SELECT id FROM films WHERE deleted_at IS NULL)
		  AND NOT EXISTS (SELECT 1 FROM entity_keep_separate ks
		                  WHERE ks.entity_type = 'film' AND ks.id_lo = min(o.id, ?1) AND ks.id_hi = max(o.id, ?1))`,
		filmID, name)
	if err != nil {
		return fmt.Errorf("queue same-title film pair: %w", err)
	}
	return nil
}

// FillFilmYear sets films.year from a provider-derived release year, but ONLY when
// the film currently has no year (F59/ADR-089 D3). It is deliberately fill-only,
// never overwrite:
//
//   - films.year is half the (name, year) identity key and is owner-asserted at
//     CreateFilm. Silently rewriting it from a provider would change an entity's
//     identity behind the owner's back.
//   - There is no "previous year" to restore, so an overwrite would be a one-way
//     door: clearing the provider afterwards could not put the owner's value back.
//     Fill-only makes clear-restores-the-prior-year true by construction, because
//     an enrich never took a prior year away in the first place.
//
// Returns (nil, nil) when there is nothing to do: the film already has a year, or
// year <= 0. Returns a non-nil collision -- and writes nothing -- when another film
// already holds (name, year); the caller reports the occupant rather than swapping
// or auto-bumping, matching AttachFilmVideo's scene-number posture.
func (r *Repo) FillFilmYear(ctx context.Context, filmID int64, year int) (*FilmYearCollision, error) {
	if year <= 0 {
		return nil, nil
	}
	r.writeMu.Lock()
	defer r.writeMu.Unlock()

	var name string
	var current sql.NullInt64
	if err := r.db.QueryRowContext(ctx,
		`SELECT name, year FROM films WHERE id = ?`, filmID).Scan(&name, &current); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("read film for year fill: %w", err)
	}
	if current.Valid {
		return nil, nil // already has a year -- fill-only, see above.
	}

	// The uniqueness probe must exclude this film, or a future overwrite variant of
	// this method would report the film colliding with itself. Excluding it now keeps
	// that trap from being introduced later.
	var occupantID int64
	var occupantName string
	var occupantTrashed bool
	err := r.db.QueryRowContext(ctx,
		`SELECT id, name, deleted_at IS NOT NULL FROM films WHERE name = ? COLLATE NOCASE AND year IS ? AND id <> ?`,
		name, nullableYear(year), filmID).Scan(&occupantID, &occupantName, &occupantTrashed)
	switch {
	case err == nil:
		return &FilmYearCollision{FilmID: occupantID, FilmName: occupantName, Year: year, Trashed: occupantTrashed}, nil
	case !errors.Is(err, sql.ErrNoRows):
		return nil, fmt.Errorf("check film year collision: %w", err)
	}

	// UPDATE is still guarded by `year IS NULL` so a concurrent writer that filled the
	// year between the read above and here loses this write rather than overwriting --
	// the single-writer mutex makes that unreachable today, but the guard costs nothing
	// and keeps the fill-only invariant true in the SQL itself, not just in Go.
	if _, err := r.db.ExecContext(ctx,
		`UPDATE films SET year = ? WHERE id = ? AND year IS NULL`, year, filmID); err != nil {
		return nil, fmt.Errorf("fill film year: %w", err)
	}
	return nil, nil
}

// SetFilmYear sets a film's year on an explicit owner action (F59/HOLODEX-317).
//
// Unlike FillFilmYear above this MAY overwrite an existing year. The one-way rule
// there exists because a *provider* must not silently rewrite owner-asserted
// identity; an owner editing the field is the asserting party, so the same guard
// would just be an obstruction. Both still share the one invariant that matters:
// (name, year) never duplicates.
//
// Returns a non-nil collision -- and writes nothing -- when another film already
// holds (name, year).
func (r *Repo) SetFilmYear(ctx context.Context, filmID int64, year int) (*FilmYearCollision, error) {
	if year <= 0 {
		return nil, fmt.Errorf("set film year: year must be positive")
	}
	r.writeMu.Lock()
	defer r.writeMu.Unlock()

	var name string
	if err := r.db.QueryRowContext(ctx, `SELECT name FROM films WHERE id = ?`, filmID).Scan(&name); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("read film for year set: %w", err)
	}

	var occupantID int64
	var occupantName string
	var occupantTrashed bool
	err := r.db.QueryRowContext(ctx,
		`SELECT id, name, deleted_at IS NOT NULL FROM films WHERE name = ? COLLATE NOCASE AND year IS ? AND id <> ?`,
		name, nullableYear(year), filmID).Scan(&occupantID, &occupantName, &occupantTrashed)
	switch {
	case err == nil:
		return &FilmYearCollision{FilmID: occupantID, FilmName: occupantName, Year: year, Trashed: occupantTrashed}, nil
	case !errors.Is(err, sql.ErrNoRows):
		return nil, fmt.Errorf("check film year collision: %w", err)
	}

	if _, err := r.db.ExecContext(ctx, `UPDATE films SET year = ? WHERE id = ?`, year, filmID); err != nil {
		return nil, fmt.Errorf("set film year: %w", err)
	}
	return nil, nil
}

// filmOrders are the /films sorts that come before the name (films-entity spec P0-6), by
// their ?sort= value. The names are filmSelectCols' aliases.
var filmOrders = map[string]string{
	"scenes_desc": "video_count DESC",
	"scenes_asc":  "video_count",
	"full_desc":   "has_full_film DESC",
	"full_asc":    "has_full_film",
	"year_desc":   "f.year DESC NULLS LAST",
	"year_asc":    "f.year NULLS LAST",
}

// FilmListFilter pages the /films list (F80): Sort is "name" (default), a filmOrders key,
// or "random", whose Seed fixes the shuffle (ADR-045) so pages tile.
type FilmListFilter struct {
	Sort          string
	Seed          int64
	Limit, Offset int
}

// ListFilmsPage is one page of the films, in f's order, with active-video counts, plus
// the total. Unlike ListStudios, a zero-count film is NOT excluded: film_videos has no
// prune-on-empty reconciler (it's an assertion, not a derived index), so an empty film
// is a legitimate, persistent record -- e.g. just created and not yet attached to
// anything, or every scene since detached.
func (r *Repo) ListFilmsPage(ctx context.Context, f FilmListFilter) ([]model.Film, int, error) {
	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM films f WHERE `+liveFilm).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count films: %w", err)
	}
	order, args := "f.name COLLATE NOCASE, f.id", []any{}
	if f.Sort == "random" {
		order, args = "holo_shuffle(f.id, ?), f.id", []any{f.Seed}
	} else if by, ok := filmOrders[f.Sort]; ok {
		order = by + ", " + order
	}
	args = append(args, f.Limit, max(f.Offset, 0))
	rows, err := r.db.QueryContext(ctx, `SELECT `+filmSelectCols+` FROM films f WHERE `+liveFilm+
		` ORDER BY `+order+` LIMIT ? OFFSET ?`, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list films: %w", err)
	}
	defer rows.Close()
	films, err := scanFilms(rows)
	if err != nil {
		return nil, 0, err
	}
	if err := r.attachFilmImages(ctx, films); err != nil {
		return nil, 0, err
	}
	return films, total, nil
}

// ListFilmsForEntity returns every film whose video union (film_videos joined
// through video_people/video_studios/video_all_tags) includes the given
// person/studio/tag, name-sorted -- the films row on person/studio/tag detail
// pages (F56). Zero-valued ids are ignored; a call with every id zero behaves
// like an unpaged ListFilmsPage. Multiple non-zero ids AND together (mirrors VideoFilter).
func (r *Repo) ListFilmsForEntity(ctx context.Context, personID, studioID, tagID int64) ([]model.Film, error) {
	where := liveFilm
	var args []any
	for _, dim := range []struct {
		id        int64
		table, fk string
	}{
		{personID, "video_people", "person_id"},
		{studioID, "video_studios", "studio_id"},
		{tagID, "video_all_tags", "tag_id"},
	} {
		if dim.id <= 0 {
			continue
		}
		where += ` AND f.id IN (SELECT fv.film_id FROM film_videos fv JOIN ` + dim.table + ` j ON j.video_id = fv.video_id
			WHERE j.` + dim.fk + ` = ?)`
		args = append(args, dim.id)
	}
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+filmSelectCols+` FROM films f WHERE `+where+` ORDER BY f.name COLLATE NOCASE`, args...)
	if err != nil {
		return nil, fmt.Errorf("list films for entity: %w", err)
	}
	defer rows.Close()
	films, err := scanFilms(rows)
	if err != nil {
		return nil, err
	}
	if err := r.attachFilmImages(ctx, films); err != nil {
		return nil, err
	}
	return films, nil
}

// CountFilmsForPerson counts the films a person appears in — the same
// film_videos ⋈ video_people membership ListFilmsForEntity lists (so the F68
// card's "N films" agrees with the profile's Films row), without the film rows
// or their image batch.
func (r *Repo) CountFilmsForPerson(ctx context.Context, personID int64) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM films f WHERE `+liveFilm+` AND EXISTS (
			SELECT 1 FROM film_videos fv JOIN video_people vp ON vp.video_id = fv.video_id
			WHERE fv.film_id = f.id AND vp.person_id = ?)`, personID).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("count films for person: %w", err)
	}
	return n, nil
}

// CountFilmsForStudio counts the films a studio's videos belong to — the same
// film_videos ⋈ video_studios membership ListFilmsForEntity lists for the studio
// page's Films row, so the studio card's "N films" agrees with it.
func (r *Repo) CountFilmsForStudio(ctx context.Context, studioID int64) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM films f WHERE `+liveFilm+` AND EXISTS (
			SELECT 1 FROM film_videos fv JOIN video_studios vs ON vs.video_id = fv.video_id
			WHERE fv.film_id = f.id AND vs.studio_id = ?)`, studioID).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("count films for studio: %w", err)
	}
	return n, nil
}

// GetFilm returns a live film by id with its active-video count, or ErrNotFound — a
// film in Trash is not found (F78 RD5), which is also what refuses every /films/{id}
// mutation on it.
func (r *Repo) GetFilm(ctx context.Context, id int64) (*model.Film, error) {
	row := r.db.QueryRowContext(ctx, `SELECT `+filmSelectCols+` FROM films f WHERE f.id = ? AND `+liveFilm, id)
	f, err := scanFilm(row.Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	versions, err := r.filmImageVersions(ctx, []int64{id})
	if err != nil {
		return nil, err
	}
	f.ImageVersions = versions[id]
	if f.Aliases, err = r.AliasesForEntity(ctx, model.EnrichEntityFilm, id); err != nil {
		return nil, err
	}
	return &f, nil
}

// GetFilmByExternalID resolves a namespace-qualified provider id ("tmdb:603") to the
// film that owns it (entity_external_ids, ADR-096 D2) -- the "find film by TMDB id"
// lookup that did not exist before F60. (nil, nil) when no film carries the id, so a
// caller can fall through to name matching without an error branch.
func (r *Repo) GetFilmByExternalID(ctx context.Context, externalID string) (*model.Film, error) {
	var id int64
	err := r.db.QueryRowContext(ctx, externalIDSelect, model.EnrichEntityFilm, externalID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("film by external id: %w", err)
	}
	return r.GetFilm(ctx, id)
}

// SearchFilms returns films whose name FTS-matches query (films_fts, migration
// 0043), name-sorted -- the video→film picker's small-scale (low hundreds) name
// search (spec: "results by film name, poster, and year"). An empty query matches
// nothing (mirrors the other _fts searches' MATCH "" behavior); limit defaults/caps
// to 25/100.
func (r *Repo) SearchFilms(ctx context.Context, query string, limit int) ([]model.Film, error) {
	if limit <= 0 || limit > 100 {
		limit = 25
	}
	match := ftsPrefixQuery(query)
	rows, err := r.db.QueryContext(ctx, `
		SELECT `+filmSelectCols+`
		FROM films_fts ft JOIN films f ON f.id = ft.rowid
		WHERE films_fts MATCH ? AND `+liveFilm+`
		ORDER BY f.name COLLATE NOCASE LIMIT ?`, match, limit)
	if err != nil {
		return nil, fmt.Errorf("search films: %w", err)
	}
	defer rows.Close()
	films, err := scanFilms(rows)
	if err != nil {
		return nil, err
	}
	if err := r.attachFilmImages(ctx, films); err != nil {
		return nil, err
	}
	return films, nil
}

// FilmVideo is one scene/full-film row on a film's detail page: the video plus its
// film_videos attachment attributes.
type FilmVideo struct {
	Video       model.Video `json:"video"`
	SceneNumber *int64      `json:"scene_number"`
	IsFullFilm  bool        `json:"is_full_film"`
	// Edition is the file's resolved edition (F60 RD6: Theatrical, Final Cut…),
	// stamped by the API layer for full-film rows only — like Video.ThumbnailURL,
	// it is not a column. The film page renders it; it never resolves it itself.
	Edition string `json:"edition,omitempty"`
}

// FilmVideos returns every video attached to a film, scenes first (ordered by scene
// number, unnumbered last) then full-film files, each ordered by title. The API
// layer splits this into the film detail page's two regions (spec: scenes list vs.
// full-film section) by IsFullFilm.
func (r *Repo) FilmVideos(ctx context.Context, filmID int64) ([]FilmVideo, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT v.id, v.file_path, v.title, v.duration_sec, v.width, v.height,
		       v.file_mtime, fv.scene_number, fv.is_full_film
		FROM film_videos fv JOIN videos v ON v.id = fv.video_id
		WHERE fv.film_id = ? AND v.active = 1 AND v.deleted_at IS NULL
		ORDER BY fv.is_full_film, fv.scene_number IS NULL, fv.scene_number, v.title COLLATE NOCASE`, filmID)
	if err != nil {
		return nil, fmt.Errorf("film videos: %w", err)
	}
	defer rows.Close()
	var out []FilmVideo
	for rows.Next() {
		var fv FilmVideo
		var scene sql.NullInt64
		var isFull int
		var mtimeStr string
		if err := rows.Scan(&fv.Video.ID, &fv.Video.FilePath, &fv.Video.Title, &fv.Video.Duration,
			&fv.Video.Width, &fv.Video.Height, &mtimeStr, &scene, &isFull); err != nil {
			return nil, err
		}
		fv.Video.FileMtime, _ = time.Parse(timeLayout, mtimeStr)
		fv.IsFullFilm = isFull != 0
		if scene.Valid {
			fv.SceneNumber = &scene.Int64
		}
		out = append(out, fv)
	}
	return out, rows.Err()
}

// filmSceneOccupant looks up the video currently holding a scene number within a
// film, for the ErrSceneNumberTaken collision payload. Runs inside the caller's tx.
func filmSceneOccupant(ctx context.Context, q queryRower, filmID, sceneNumber int64) (*FilmSceneCollision, error) {
	var c FilmSceneCollision
	err := q.QueryRowContext(ctx,
		`SELECT v.id, v.title FROM film_videos fv JOIN videos v ON v.id = fv.video_id
		 WHERE fv.film_id = ? AND fv.scene_number = ?`, filmID, sceneNumber).Scan(&c.VideoID, &c.VideoTitle)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

// insertFilmVideo performs one attach inside the caller's tx: reject an already
// attached pair, reject an occupied scene number (returning the occupant alongside
// ErrSceneNumberTaken), then insert. Shared by AttachFilmVideo and
// BulkAttachFilmVideos so the "no silent swap, no auto-bump renumber" invariant is
// enforced in exactly one place. A nil sceneNumber is unnumbered and never collides.
func insertFilmVideo(ctx context.Context, tx *sql.Tx, filmID, videoID int64, sceneNumber *int64, isFullFilm bool, now string) (*FilmSceneCollision, error) {
	var already int
	if err := tx.QueryRowContext(ctx,
		`SELECT 1 FROM film_videos WHERE film_id = ? AND video_id = ?`, filmID, videoID).Scan(&already); err == nil {
		return nil, ErrFilmVideoAlreadyAttached
	} else if !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("check existing attachment: %w", err)
	}

	if sceneNumber != nil {
		occ, err := filmSceneOccupant(ctx, tx, filmID, *sceneNumber)
		if err != nil {
			return nil, fmt.Errorf("check scene collision: %w", err)
		}
		if occ != nil {
			return occ, ErrSceneNumberTaken
		}
	}

	full := 0
	if isFullFilm {
		full = 1
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO film_videos (film_id, video_id, scene_number, is_full_film, created_at) VALUES (?, ?, ?, ?, ?)`,
		filmID, videoID, sceneNumber, full, now); err != nil {
		return nil, fmt.Errorf("attach film video: %w", err)
	}
	return nil, nil
}

// AttachFilmVideo links a video to a film as an owner assertion (F56, ADR-085): no
// reconciler ever calls this or its sibling mutators (see the zero-relink-
// participation regression test, film_links_test.go) -- it is only ever invoked by
// an explicit attach/bulk-attach request. sceneNumber nil means unnumbered (legal,
// non-colliding -- migration 0043's NULL-distinct UNIQUE). Returns
// *FilmSceneCollision wrapped in ErrSceneNumberTaken when sceneNumber is already
// occupied, or ErrFilmVideoAlreadyAttached when the pair already exists.
func (r *Repo) AttachFilmVideo(ctx context.Context, filmID, videoID int64, sceneNumber *int64, isFullFilm bool) (*FilmSceneCollision, error) {
	r.writeMu.Lock()
	defer r.writeMu.Unlock()

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback() //nolint:errcheck // no-op after Commit

	if occ, err := insertFilmVideo(ctx, tx, filmID, videoID, sceneNumber, isFullFilm,
		time.Now().UTC().Format(time.RFC3339)); err != nil {
		return occ, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit attach: %w", err)
	}
	return nil, nil
}

// UpdateFilmVideoScene corrects an already-attached video's scene number (nil =
// unnumbered) without a detach+reattach round trip. Shares insertFilmVideo's
// collision rule via filmSceneOccupant: 409 naming the occupant, no auto-bump --
// except re-setting the video's own current number is a no-op, not a collision.
// ErrNotFound if the pair isn't attached.
func (r *Repo) UpdateFilmVideoScene(ctx context.Context, filmID, videoID int64, sceneNumber *int64) (*FilmSceneCollision, error) {
	r.writeMu.Lock()
	defer r.writeMu.Unlock()

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback() //nolint:errcheck // no-op after Commit

	var already int
	switch err := tx.QueryRowContext(ctx,
		`SELECT 1 FROM film_videos WHERE film_id = ? AND video_id = ?`, filmID, videoID).Scan(&already); {
	case errors.Is(err, sql.ErrNoRows):
		return nil, ErrNotFound
	case err != nil:
		return nil, fmt.Errorf("check existing attachment: %w", err)
	}

	if sceneNumber != nil {
		occ, err := filmSceneOccupant(ctx, tx, filmID, *sceneNumber)
		if err != nil {
			return nil, fmt.Errorf("check scene collision: %w", err)
		}
		if occ != nil && occ.VideoID != videoID {
			return occ, ErrSceneNumberTaken
		}
	}

	if _, err := tx.ExecContext(ctx,
		`UPDATE film_videos SET scene_number = ? WHERE film_id = ? AND video_id = ?`,
		sceneNumber, filmID, videoID); err != nil {
		return nil, fmt.Errorf("update film video scene: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit update scene: %w", err)
	}
	return nil, nil
}

// DetachFilmVideo removes a video's link to a film. ErrNotFound if the pair wasn't
// attached (idempotent-detach is the caller's choice, not this method's -- mirrors
// DeleteStudioImage's non-idempotent counterpart DeleteFilmVideo would otherwise
// mask a stale UI's double-click as silent success).
func (r *Repo) DetachFilmVideo(ctx context.Context, filmID, videoID int64) error {
	r.writeMu.Lock()
	defer r.writeMu.Unlock()
	res, err := r.db.ExecContext(ctx, `DELETE FROM film_videos WHERE film_id = ? AND video_id = ?`, filmID, videoID)
	if err != nil {
		return fmt.Errorf("detach film video: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// BulkAttachFilmVideos attaches many videos to a film in one call, auto-numbering
// them sequentially from startScene (the film→video picker's multi-select attach,
// spec: "sequential auto-numbering from a user-supplied starting scene number"). A
// nil startScene attaches every video unnumbered instead (design handoff §4c: "omitted
// means every selected video attaches unnumbered") -- unnumbered videos never collide,
// so that path skips the per-video occupant check entirely.
// All-or-nothing: every number is checked for a collision before any row is
// inserted, so a mid-batch collision never leaves a partial attach behind -- keeping
// the same "no silent swap/auto-bump" invariant AttachFilmVideo enforces for a
// single video. Already-attached videos in the batch are also a hard failure (same
// ErrFilmVideoAlreadyAttached AttachFilmVideo returns), not a silent skip, so the
// caller sees exactly which video is the problem rather than a batch that quietly
// attached fewer videos than requested.
func (r *Repo) BulkAttachFilmVideos(ctx context.Context, filmID int64, videoIDs []int64, startScene *int64) (*FilmSceneCollision, error) {
	if len(videoIDs) == 0 {
		return nil, nil
	}
	r.writeMu.Lock()
	defer r.writeMu.Unlock()

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback() //nolint:errcheck // no-op after Commit

	now := time.Now().UTC().Format(time.RFC3339)
	for i, videoID := range videoIDs {
		var scenePtr *int64
		if startScene != nil {
			scene := *startScene + int64(i)
			scenePtr = &scene
		}
		occ, err := insertFilmVideo(ctx, tx, filmID, videoID, scenePtr, false, now)
		if err != nil {
			return occ, fmt.Errorf("video %d: %w", videoID, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit bulk attach: %w", err)
	}
	return nil, nil
}

// scanFilmUnionRows drains a (id, name) result set from one of FilmCast/FilmTags'
// identical set-union queries into T, sharing their scan loop. FilmStudios needs
// extra columns (video count, image versions) and scans separately below.
func scanFilmUnionRows[T any](rows *sql.Rows, build func(id int64, name string) T) ([]T, error) {
	out := []T{}
	for rows.Next() {
		var id int64
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, err
		}
		out = append(out, build(id, name))
	}
	return out, rows.Err()
}

// FilmCast returns the read-only set union of people across every video attached to
// a film (spec: "Films should inherit tags and people from its videos/scenes") --
// NOT film_people_roles (film-only additive billing/role data, see
// FilmPeopleRoles in film_people_roles.go). Name-sorted, deduped by person.
func (r *Repo) FilmCast(ctx context.Context, filmID int64) ([]model.Person, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT DISTINCT p.id, p.name
		FROM film_videos fv JOIN video_people vp ON vp.video_id = fv.video_id
		JOIN people p ON p.id = vp.person_id
		WHERE fv.film_id = ?
		ORDER BY p.name COLLATE NOCASE`, filmID)
	if err != nil {
		return nil, fmt.Errorf("film cast: %w", err)
	}
	defer rows.Close()
	cast, err := scanFilmUnionRows(rows, func(id int64, name string) model.Person {
		return model.Person{ID: id, Name: name}
	})
	if err != nil {
		return nil, err
	}
	// poster_version feeds the Cast grid's ?v= cache-buster — see GetVideo.
	if err := r.attachPersonImageVersions(ctx, cast); err != nil {
		return nil, err
	}
	if err := r.attachPersonDisplayNames(ctx, cast); err != nil {
		return nil, err
	}
	return cast, nil
}

// FilmTags returns the read-only set union of tags across every video attached to a
// film. Name-sorted, deduped by tag.
func (r *Repo) FilmTags(ctx context.Context, filmID int64) ([]model.Tag, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT DISTINCT t.id, t.name
		FROM video_all_tags vt JOIN tags t ON t.id = vt.tag_id
		WHERE vt.video_id IN (SELECT video_id FROM film_videos WHERE film_id = ?)
		ORDER BY t.name COLLATE NOCASE`, filmID)
	if err != nil {
		return nil, fmt.Errorf("film tags: %w", err)
	}
	defer rows.Close()
	return scanFilmUnionRows(rows, func(id int64, name string) model.Tag {
		return model.Tag{ID: id, Name: name}
	})
}

// FilmStudios returns the read-only set union of studios across every video
// attached to a film. Name-sorted, deduped by studio. Each Studio carries its
// (library-wide) active-video count and ImageVersions, mirroring
// StudiosForVideos/GetStudio/ListStudios, so StudioLinkCard (HOLODEX-290) has what it
// needs without a second lookup.
func (r *Repo) FilmStudios(ctx context.Context, filmID int64) ([]model.Studio, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT DISTINCT s.id, s.name, `+studioActiveVideoCountSubquery+`
		FROM film_videos fv JOIN video_studios vs ON vs.video_id = fv.video_id
		JOIN studios s ON s.id = vs.studio_id
		WHERE fv.film_id = ?
		ORDER BY s.name COLLATE NOCASE`, filmID)
	if err != nil {
		return nil, fmt.Errorf("film studios: %w", err)
	}
	defer rows.Close()
	out := []model.Studio{}
	for rows.Next() {
		var s model.Studio
		if err := rows.Scan(&s.ID, &s.Name, &s.VideoCount); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := r.attachStudioImages(ctx, out); err != nil {
		return nil, err
	}
	return out, nil
}

// VideoIDsForFilm returns the active/non-deleted video ids attached to a film via
// film_videos — the Studio cascade's per-video scope (ADR-087 D2), mirroring
// VideoIDsForTag's shape (tag_hierarchy.go).
func (r *Repo) VideoIDsForFilm(ctx context.Context, filmID int64) ([]int64, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT v.id FROM film_videos fv JOIN videos v ON v.id = fv.video_id
		WHERE fv.film_id = ? AND v.active = 1 AND v.deleted_at IS NULL
		ORDER BY v.id`, filmID)
	if err != nil {
		return nil, fmt.Errorf("video ids for film: %w", err)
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
