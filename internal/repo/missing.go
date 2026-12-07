package repo

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// F95 (missing-videos-to-trash.md): a video missing for longer than the owner's setting goes to
// Trash on its own, unless it carries the owner's work. The scanner stamps the clock
// (videos.missing_since, migration 0080); these reads and the one write serve the purge pass's
// trash step and the Trash page.

// videoOwnerWorkSQL is true when video v carries the owner's own work (P0-4): the families
// VideoWorkFor counts — a field decision, a curation edit, a not-applicable mark, a manual tag,
// a playlist place, a film link. Provider data alone is not work. It is the one predicate both
// the trash step and the held-back list use, so the two can never disagree.
const videoOwnerWorkSQL = `(
	   EXISTS (SELECT 1 FROM field_source_decisions w WHERE w.entity_type = 'video' AND w.entity_id = v.id)
	OR EXISTS (SELECT 1 FROM metadata_curation w WHERE w.entity_type = 'video' AND w.entity_id = v.id)
	OR EXISTS (SELECT 1 FROM facet_not_applicable w WHERE w.entity_type = 'video' AND w.entity_id = v.id)
	OR EXISTS (SELECT 1 FROM video_tags w WHERE w.video_id = v.id AND w.source = 'manual')
	OR EXISTS (SELECT 1 FROM playlist_videos w WHERE w.video_id = v.id)
	OR EXISTS (SELECT 1 FROM film_videos w WHERE w.video_id = v.id))`

// missingPastSQL selects missing, untrashed videos whose clock started at or before ?.
const missingPastSQL = `v.active = 0 AND v.deleted_at IS NULL AND v.missing_since IS NOT NULL AND v.missing_since <= ?`

// MissingVideo is one missing video past (or counting toward) the limit.
type MissingVideo struct {
	ID           int64     `json:"id"`
	Title        string    `json:"title"`
	FilePath     string    `json:"-"`
	MissingSince time.Time `json:"missing_since"`
}

func scanMissing(rows *sql.Rows) ([]MissingVideo, error) {
	defer rows.Close()
	var out []MissingVideo
	for rows.Next() {
		var (
			m  MissingVideo
			ts string
		)
		if err := rows.Scan(&m.ID, &m.Title, &m.FilePath, &ts); err != nil {
			return nil, err
		}
		m.MissingSince, _ = time.Parse(timeLayout, ts)
		out = append(out, m)
	}
	return out, rows.Err()
}

// MissingDue lists the videos the trash step should send to Trash: missing since cutoff or
// earlier, carrying no owner work. Oldest first.
func (r *Repo) MissingDue(ctx context.Context, cutoff time.Time) ([]MissingVideo, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT v.id, v.title, v.file_path, v.missing_since FROM videos v
		 WHERE `+missingPastSQL+` AND NOT `+videoOwnerWorkSQL+`
		 ORDER BY v.missing_since, v.id`, cutoff.UTC().Format(timeLayout))
	if err != nil {
		return nil, fmt.Errorf("missing due: %w", err)
	}
	return scanMissing(rows)
}

// MissingHeldBack lists the videos past the limit that carry owner work (P0-4), longest
// missing first, a page at a time, with the total.
func (r *Repo) MissingHeldBack(ctx context.Context, cutoff time.Time, limit, offset int) ([]MissingVideo, int, error) {
	c := cutoff.UTC().Format(timeLayout)
	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT count(*) FROM videos v
		 WHERE `+missingPastSQL+` AND `+videoOwnerWorkSQL, c).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("held back count: %w", err)
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT v.id, v.title, v.file_path, v.missing_since FROM videos v
		 WHERE `+missingPastSQL+` AND `+videoOwnerWorkSQL+`
		 ORDER BY v.missing_since, v.id LIMIT ? OFFSET ?`, c, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("held back: %w", err)
	}
	items, err := scanMissing(rows)
	return items, total, err
}

// MissingOutlook is what the Trash page's rule panel says about the next checks (P0-6).
type MissingOutlook struct {
	Due      int        `json:"due"`                  // past the limit, no work: next purge tick
	Counting int        `json:"counting"`             // missing, no work, not yet past the limit
	Next     *time.Time `json:"next,omitempty"`       // when the first counting video is due
	NextDay  int        `json:"next_count,omitempty"` // counting videos due on Next's UTC day
}

// MissingOutlook counts, for a limit of days, the work-free missing videos that are due now and
// those still counting down, and when the first of the latter falls due.
func (r *Repo) MissingOutlook(ctx context.Context, now time.Time, days int) (MissingOutlook, error) {
	var o MissingOutlook
	cutoff := now.Add(-time.Duration(days) * 24 * time.Hour).UTC().Format(timeLayout)
	var first sql.NullString
	err := r.db.QueryRowContext(ctx, `
		SELECT count(*) FILTER (WHERE v.missing_since <= ?1),
		       count(*) FILTER (WHERE v.missing_since > ?1),
		       min(v.missing_since) FILTER (WHERE v.missing_since > ?1)
		  FROM videos v
		 WHERE v.active = 0 AND v.deleted_at IS NULL AND v.missing_since IS NOT NULL
		   AND NOT `+videoOwnerWorkSQL, cutoff).Scan(&o.Due, &o.Counting, &first)
	if err != nil {
		return o, fmt.Errorf("missing outlook: %w", err)
	}
	if !first.Valid {
		return o, nil
	}
	ts, err := time.Parse(timeLayout, first.String)
	if err != nil {
		return o, fmt.Errorf("missing outlook: %w", err)
	}
	next := ts.Add(time.Duration(days) * 24 * time.Hour)
	o.Next = &next
	if err := r.db.QueryRowContext(ctx, `
		SELECT count(*) FROM videos v
		 WHERE v.active = 0 AND v.deleted_at IS NULL AND v.missing_since > ?
		   AND substr(v.missing_since, 1, 10) = substr(?, 1, 10)
		   AND NOT `+videoOwnerWorkSQL, cutoff, first.String).Scan(&o.NextDay); err != nil {
		return o, fmt.Errorf("missing outlook day: %w", err)
	}
	return o, nil
}

// TrashMissing sends one missing video to Trash, re-checking every condition in the same
// statement, so a row the scanner found again or the owner edited since MissingDue read it
// stays where it is. Reports whether the row was trashed.
func (r *Repo) TrashMissing(ctx context.Context, id int64, cutoff time.Time) (bool, error) {
	r.writeMu.Lock()
	defer r.writeMu.Unlock()
	res, err := r.db.ExecContext(ctx, `
		UPDATE videos SET deleted_at = ?
		 WHERE id = (SELECT v.id FROM videos v
		              WHERE v.id = ? AND `+missingPastSQL+` AND NOT `+videoOwnerWorkSQL+`)`,
		time.Now().UTC().Format(timeLayout), id, cutoff.UTC().Format(timeLayout))
	if err != nil {
		return false, fmt.Errorf("trash missing: %w", err)
	}
	n, err := res.RowsAffected()
	return n == 1, err
}
