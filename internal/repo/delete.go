package repo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"time"
)

// TrashItem is a soft-deleted video as shown in the owner's Trash view and as
// consumed by the purge sweep (F24, ADR-037). FilePath is included for the purge
// job (disk removal) — the Trash API response drops it (the detail page 404s).
type TrashItem struct {
	ID        int64     `json:"id"`
	Kind      string    `json:"kind"` // TrashKindMedia | TrashKindFilm (F78)
	Title     string    `json:"title"`
	FilePath  string    `json:"-"`
	DeletedAt time.Time `json:"deleted_at"`
	// Missing: the video went to Trash with its file already gone (F95 P0-7), so its
	// purge never touches disk (P0-8). MissingSince is when its file went missing.
	Missing      bool       `json:"missing,omitempty"`
	MissingSince *time.Time `json:"missing_since,omitempty"`
}

// The kinds of thing Trash holds: media items (F24) and films (F78).
const (
	TrashKindMedia = "media"
	TrashKindFilm  = "film"
)

// SoftDelete marks a video soft-deleted (F24.1): it disappears from every read
// surface immediately but its row and file survive the grace period. Idempotent —
// a second delete leaves the original deleted_at untouched and still succeeds.
// Returns ErrNotFound only when the id doesn't exist at all.
func (r *Repo) SoftDelete(ctx context.Context, id int64) error {
	r.writeMu.Lock()
	defer r.writeMu.Unlock()

	res, err := r.db.ExecContext(ctx,
		`UPDATE videos SET deleted_at = ? WHERE id = ? AND deleted_at IS NULL`,
		time.Now().UTC().Format(timeLayout), id)
	if err != nil {
		return fmt.Errorf("soft delete: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 1 {
		return nil // newly soft-deleted
	}
	// Zero rows updated: the row is either already soft-deleted (idempotent success)
	// or absent (ErrNotFound). Distinguish by existence.
	var x int
	if err := r.db.QueryRowContext(ctx,
		`SELECT 1 FROM videos WHERE id = ?`, id).Scan(&x); errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	} else if err != nil {
		return fmt.Errorf("soft delete existence: %w", err)
	}
	return nil // already soft-deleted
}

// Restore clears deleted_at so the item returns to every view (F24.6). Returns
// ErrNotFound when the id isn't currently soft-deleted (nothing to restore).
func (r *Repo) Restore(ctx context.Context, id int64) error {
	r.writeMu.Lock()
	defer r.writeMu.Unlock()

	// A video restored while its file is still missing starts its clock again
	// today (F95 P0-7); one trashed while present keeps a NULL clock.
	res, err := r.db.ExecContext(ctx,
		`UPDATE videos SET deleted_at = NULL,
		        missing_since = CASE WHEN active = 0 THEN ? ELSE missing_since END
		  WHERE id = ? AND deleted_at IS NOT NULL`,
		time.Now().UTC().Format(timeLayout), id)
	if err != nil {
		return fmt.Errorf("restore: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// Trash lists every soft-deleted media item and film (F24.7, F78 RD7) as one list,
// newest deletion first. FilePath is populated for media; the handler decides what of
// it to send.
func (r *Repo) Trash(ctx context.Context) ([]TrashItem, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, title, file_path, deleted_at, active = 0, missing_since FROM videos
		WHERE deleted_at IS NOT NULL`)
	if err != nil {
		return nil, fmt.Errorf("trash list: %w", err)
	}
	media, err := scanTrash(rows)
	rows.Close()
	if err != nil {
		return nil, err
	}
	films, err := r.FilmTrash(ctx)
	if err != nil {
		return nil, err
	}
	out := append(media, films...)
	sort.SliceStable(out, func(i, j int) bool {
		if !out[i].DeletedAt.Equal(out[j].DeletedAt) {
			return out[i].DeletedAt.After(out[j].DeletedAt)
		}
		return out[i].ID > out[j].ID
	})
	return out, nil
}

// ExpiredSoftDeleted returns soft-deleted items whose deleted_at is at or before
// cutoff — the grace-period purge candidates (F24.4). deleted_at is stored as a
// fixed-width RFC3339 UTC string, so the lexical comparison is chronological.
func (r *Repo) ExpiredSoftDeleted(ctx context.Context, cutoff time.Time) ([]TrashItem, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, title, file_path, deleted_at, active = 0, missing_since FROM videos
		WHERE deleted_at IS NOT NULL AND deleted_at <= ?
		ORDER BY deleted_at ASC, id ASC`, cutoff.UTC().Format(timeLayout))
	if err != nil {
		return nil, fmt.Errorf("expired soft-deleted: %w", err)
	}
	defer rows.Close()
	return scanTrash(rows)
}

func scanTrash(rows *sql.Rows) ([]TrashItem, error) {
	var out []TrashItem
	for rows.Next() {
		var (
			it      TrashItem
			delStr  string
			missing sql.NullString
		)
		if err := rows.Scan(&it.ID, &it.Title, &it.FilePath, &delStr, &it.Missing, &missing); err != nil {
			return nil, err
		}
		it.Kind = TrashKindMedia
		it.DeletedAt, _ = time.Parse(timeLayout, delStr)
		if it.Missing && missing.Valid {
			if ts, err := time.Parse(timeLayout, missing.String); err == nil {
				it.MissingSince = &ts
			}
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

// PurgePath returns a video's file path regardless of soft-delete state — the one
// read that deliberately ignores deleted_at, for the purge job and purge-now
// (F24.5). Returns ErrNotFound if the row is already gone.
// missing reports active = 0: the file was already gone, so purge must not touch the
// path (F95 P0-8). The scanner never reactivates a soft-deleted row, so a file that has
// since reappeared there still reads as missing and is left alone.
func (r *Repo) PurgePath(ctx context.Context, id int64) (path string, missing bool, err error) {
	err = r.db.QueryRowContext(ctx,
		`SELECT file_path, active = 0 FROM videos WHERE id = ?`, id).Scan(&path, &missing)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, ErrNotFound
	}
	return path, missing, err
}

// HardDelete removes a video row permanently (F24.4/F24.5). The ON DELETE CASCADE
// foreign keys (video_people/video_tags/video_metadata/video_studios/
// file_writebacks/writeback_queue) and the videos_ad FTS trigger clean up the
// junctions and search index automatically; the videos_ad_* triggers drop the
// FK-less per-entity rows (enrichment, decisions, curation, not-applicable marks,
// dismissals). A no-op (0 rows) is not an error —
// the desired end state is "the row is gone". Every video_* child table must
// carry ON DELETE CASCADE on its video_id FK, or this fails with a FOREIGN KEY
// constraint error for any video with rows there (see migration 0042 —
// file_writebacks/writeback_queue originally lacked it).
func (r *Repo) HardDelete(ctx context.Context, id int64) error {
	r.writeMu.Lock()
	defer r.writeMu.Unlock()

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck // no-op after Commit
	if _, err := tx.ExecContext(ctx, `DELETE FROM videos WHERE id = ?`, id); err != nil {
		return fmt.Errorf("hard delete: %w", err)
	}
	// A kept-both duplicate-video pair (F76) has no FK to videos; drop it with the row.
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM entity_keep_separate WHERE entity_type = 'video' AND ? IN (id_lo, id_hi)`, id); err != nil {
		return fmt.Errorf("hard delete keep-separate: %w", err)
	}
	return tx.Commit()
}

// VideoVisible reports whether a video exists and is not soft-deleted — the cheap
// guard the thumbnail-serving handler uses to 404 a soft-deleted cover during the
// grace window without resolving the full row (F24/ADR-037 §4).
func (r *Repo) VideoVisible(ctx context.Context, id int64) (bool, error) {
	var x int
	err := r.db.QueryRowContext(ctx,
		`SELECT 1 FROM videos WHERE id = ? AND deleted_at IS NULL`, id).Scan(&x)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("video visible: %w", err)
	}
	return true, nil
}
