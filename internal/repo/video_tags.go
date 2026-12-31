package repo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"holodex/internal/fieldsource"
	"holodex/internal/model"
)

// Video↔tag attach/detach (F50, ADR-075 P0-7) — the owner's media-page add/remove
// chips. Resolves through the same shared name-identity spine as the scanner and
// materialization (resolveOrCreateByName), so a manually-typed name converges with
// any existing tag/alias exactly as a scanned one would. Rows land with
// source='manual' (fieldsource.Manual), which replaceAssociations' rescan-scoped
// delete (ADR-075 D3) never touches — a manual tag survives every future rescan.

// resolveOrCreateTagName resolves-or-creates a tag by name inside an already-open
// tx and reads back its canonical name -- a plain name-only read, not the heavier
// GetTag (which also joins a video-count aggregate and fetches aliases neither
// caller uses). The shared step behind the video attach, materialization, person
// attach and ResolveOrCreateTag (categories.go's bare resolve, no video link), which
// differ only in what happens with the resolved id afterward.
func resolveOrCreateTagName(ctx context.Context, tx *sql.Tx, name string) (int64, string, error) {
	tid, err := resolveOrCreateByName(ctx, tx, model.EntityTag, name, "")
	if err != nil {
		return 0, "", err
	}
	var tagName string
	if err := tx.QueryRowContext(ctx, `SELECT name FROM tags WHERE id = ?`, tid).Scan(&tagName); err != nil {
		return 0, "", fmt.Errorf("resolve or create tag: %w", err)
	}
	return tid, tagName, nil
}

// linkTagTx links tagID to videoID with the given provenance, inside an already-open tx,
// unless the owner took the tag off this video (F102 P0-5). The shared step behind
// AttachTagToVideo, which lifts that removal first, and AttachMaterializedTags.
func linkTagTx(ctx context.Context, tx *sql.Tx, videoID, tagID int64, source string) error {
	// ON CONFLICT upgrades an existing link's source away from 'file' (so a
	// scanner-discovered tag that's later manually attached or materialized
	// survives future rescans, ADR-075 D3) but never downgrades one that's
	// already durable -- re-running materialization must not clobber a manual
	// attach, and vice versa.
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO video_tags (video_id, tag_id, source)
		 SELECT ?1, ?2, ?3 WHERE NOT EXISTS (
			SELECT 1 FROM video_tag_removals WHERE video_id = ?1 AND tag_id = ?2)
		 ON CONFLICT (video_id, tag_id) DO UPDATE SET source = excluded.source
		 WHERE video_tags.source = ?4`,
		videoID, tagID, source, fieldsource.File); err != nil {
		return fmt.Errorf("attach tag: %w", err)
	}
	return nil
}

// liftTagRemovalTx undoes DetachTagFromVideo's record of a tag taken off a video: its
// removal and the suppress of its spellings in genres. It adds no link. Reports whether
// there was a removal.
func liftTagRemovalTx(ctx context.Context, tx *sql.Tx, videoID, tagID int64) (bool, error) {
	res, err := tx.ExecContext(ctx,
		`DELETE FROM video_tag_removals WHERE video_id = ? AND tag_id = ?`, videoID, tagID)
	if err != nil {
		return false, fmt.Errorf("lift tag removal: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	spellings, err := tagSpellingsTx(ctx, tx, tagID)
	if err != nil {
		return false, err
	}
	if _, err := clearCurationsLocked(ctx, tx, model.EnrichEntityVideo, videoID, genresField, spellings, CurationSuppress); err != nil {
		return false, err
	}
	return n > 0, nil
}

// AttachTagToVideo resolves-or-creates a tag by name and links it to videoID with
// source='manual', whether the owner typed it, took a suggestion or put back a tag they
// had taken off. Idempotent: re-attaching an already-linked tag is a no-op.
// Returns the resolved tag. ErrNotFound if videoID doesn't exist (or is
// soft-deleted); ErrTagDenied / ErrTagNameTooLong / ErrTagNameCollidesWithCategory
// propagate from resolveOrCreateByName so the caller can translate them to the
// owner-facing 422/400/409 the manual-attach path gets (unlike the scanner's
// silent skip).
func (r *Repo) AttachTagToVideo(ctx context.Context, videoID int64, name string) (*model.Tag, error) {
	r.writeMu.Lock()
	defer r.writeMu.Unlock()

	// writeMu is already held, so no concurrent writer can delete videoID between
	// this check and the insert below -- a plain pre-tx read (reusing the same
	// existence guard the thumbnail handler uses) is as safe as a tx-scoped one.
	if visible, err := r.VideoVisible(ctx, videoID); err != nil {
		return nil, err
	} else if !visible {
		return nil, ErrNotFound
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback() //nolint:errcheck // no-op after Commit

	tid, tagName, err := resolveOrCreateTagName(ctx, tx, name)
	if err != nil {
		return nil, err
	}
	// Adding the tag back lifts what an earlier detach left (HOLODEX-614, F102).
	if _, err := liftTagRemovalTx(ctx, tx, videoID, tid); err != nil {
		return nil, err
	}
	if err := linkTagTx(ctx, tx, videoID, tid, fieldsource.Manual); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &model.Tag{ID: tid, Name: tagName}, nil
}

// MaterializedTag is one enrichment-resolved value to attach as a tag, with the
// provenance to record on its video_tags row (F50 P0-9, ADR-075 D4).
type MaterializedTag struct {
	Name   string
	Source string
}

// AttachMaterializedTags attaches every value in tags to videoID in a single
// transaction (F50 P0-9, ADR-075 D4) — the enrichment-materialization counterpart to
// AttachTagToVideo, called once per enrich-apply with the video's whole resolved
// `genres` set rather than once per value. A denied, oversized, or category-colliding
// name is silently skipped, not surfaced: enrichment is unattended, so there is no
// owner to show a 422/400/409 to (ADR-075 D2; ADR-078 D3), matching
// replaceAssociations' precedent for the scanner.
// A tag the owner took off this video is skipped too, whatever it is called now (F102 P0-5).
// Re-running against an already-materialized video is a no-op (idempotent). No
// video-existence check: the caller (MaterializeVideoTags) already resolved the video's fields, which only succeeds for a video that exists.
func (r *Repo) AttachMaterializedTags(ctx context.Context, videoID int64, tags []MaterializedTag) error {
	if len(tags) == 0 {
		return nil
	}
	r.writeMu.Lock()
	defer r.writeMu.Unlock()

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck // no-op after Commit

	for _, t := range tags {
		tid, _, err := resolveOrCreateTagName(ctx, tx, t.Name)
		if errors.Is(err, ErrTagDenied) || errors.Is(err, ErrTagNameTooLong) || errors.Is(err, ErrTagNameCollidesWithCategory) {
			continue
		}
		if err != nil {
			return err
		}
		if err := linkTagTx(ctx, tx, videoID, tid, t.Source); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// PromoteIgnoredFileTags re-sources videoID's file-sourced links to tags with
// writeback turned off from 'file' to 'manual' (ADR-110 D4). A genres writeback
// removes those tags from the file, and replaceAssociations only manages 'file'
// links on rescan, so without this the tag would vanish from the video the next
// time the file is read. Called only after the write succeeded; one-way on
// purpose — the tag is now Holodex's, no longer a fact about the file.
func (r *Repo) PromoteIgnoredFileTags(ctx context.Context, videoID int64) (int64, error) {
	r.writeMu.Lock()
	defer r.writeMu.Unlock()

	res, err := r.db.ExecContext(ctx,
		`UPDATE video_tags SET source = ?
		 WHERE video_id = ? AND source = ?
		   AND tag_id IN (SELECT id FROM tags WHERE writeback_enabled = 0)`,
		fieldsource.Manual, videoID, fieldsource.File)
	if err != nil {
		return 0, fmt.Errorf("promote ignored file tags: %w", err)
	}
	return res.RowsAffected()
}

// genresField is the canonical field a video's tags are written through (F50 P0-10).
const genresField = "genres"

// tagSpellingsTx returns tagID's name and every alias — each spelling the file or a
// provider might carry the tag under.
func tagSpellingsTx(ctx context.Context, tx *sql.Tx, tagID int64) ([]string, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT name FROM tags WHERE id = ?
		 UNION SELECT alias FROM entity_aliases WHERE entity_type = ? AND entity_id = ?`,
		tagID, model.EntityTag, tagID)
	if err != nil {
		return nil, fmt.Errorf("tag spellings: %w", err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// DetachTagFromVideo takes tagID off videoID: its own link, if it has one, and a removal
// row that keeps an actor's Always tag off it (F102 P0-5). On a tag an actor only suggests,
// that row dismisses the suggestion. ErrNotFound if the tag is neither the video's own nor
// on any of its actors — surfaced, not a silent no-op, so the owner UI can tell a stale
// chip apart from a real removal.
//
// It also suppresses the tag's name and aliases in the video's genres
// (HOLODEX-614), in the same transaction: otherwise the raw genres union — the file's
// own Genre, a provider's genres — puts it straight back into the write set, and the
// next enrich attaches it again. The suppress is a spelling, so it is the removal row that
// holds after a rename or a merge. AttachTagToVideo and RestoreTagToVideo lift both.
func (r *Repo) DetachTagFromVideo(ctx context.Context, videoID, tagID int64) error {
	r.writeMu.Lock()
	defer r.writeMu.Unlock()

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck // no-op after Commit

	res, err := tx.ExecContext(ctx,
		`DELETE FROM video_tags WHERE video_id = ? AND tag_id = ?`, videoID, tagID)
	if err != nil {
		return fmt.Errorf("detach tag: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		var onActor bool
		if err := tx.QueryRowContext(ctx, `
			SELECT EXISTS (SELECT 1 FROM video_people vp JOIN person_tags pt ON pt.person_id = vp.person_id
			                WHERE vp.video_id = ? AND vp.role = 'actor' AND pt.tag_id = ?)`,
			videoID, tagID).Scan(&onActor); err != nil {
			return fmt.Errorf("detach tag: on an actor: %w", err)
		}
		if !onActor {
			return ErrNotFound
		}
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO video_tag_removals (video_id, tag_id) VALUES (?, ?) ON CONFLICT DO NOTHING`, videoID, tagID); err != nil {
		return fmt.Errorf("detach tag: record removal: %w", err)
	}
	spellings, err := tagSpellingsTx(ctx, tx, tagID)
	if err != nil {
		return err
	}
	for _, s := range spellings {
		if err := r.setCurationLocked(ctx, tx, model.EnrichEntityVideo, videoID, genresField, s, CurationSuppress); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// RestoreTagToVideo puts back a tag the owner took off videoID, without making it the
// video's own: it returns as its actors' Always tag (F102 P0-6). ErrNotFound if it wasn't
// taken off.
func (r *Repo) RestoreTagToVideo(ctx context.Context, videoID, tagID int64) error {
	r.writeMu.Lock()
	defer r.writeMu.Unlock()

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck // no-op after Commit
	switch lifted, err := liftTagRemovalTx(ctx, tx, videoID, tagID); {
	case err != nil:
		return err
	case !lifted:
		return ErrNotFound
	}
	return tx.Commit()
}

// RemovedVideoTags returns the ids of the tags the owner took off videoID, as a set.
func (r *Repo) RemovedVideoTags(ctx context.Context, videoID int64) (map[int64]bool, error) {
	ids, err := queryIDs(ctx, r.db, `SELECT tag_id FROM video_tag_removals WHERE video_id = ?`, videoID)
	if err != nil {
		return nil, fmt.Errorf("removed video tags: %w", err)
	}
	out := make(map[int64]bool, len(ids))
	for _, id := range ids {
		out[id] = true
	}
	return out, nil
}

// ActorTag is a tag that actors of one video have, with those actors in name order.
type ActorTag struct {
	ID     int64
	Name   string
	People []model.EntityRef
}

// VideoActorTags sorts the tags on a video's actors by what each means for the video (F102),
// every list in name order.
type VideoActorTags struct {
	// Always is the actors who have a tag as Always, for each such tag the video has, its own
	// included.
	Always map[int64][]model.EntityRef
	// Suggested is the tags the video doesn't have that an actor has as Suggested, with those
	// actors. A tag the owner took off or dismissed, or that is on the deny-list, isn't here.
	Suggested []ActorTag
	// Off is the tags the owner took off the video that an actor has as Always, with those actors.
	Off []ActorTag
}

// VideoActorTags reads the tags on videoID's actors.
func (r *Repo) VideoActorTags(ctx context.Context, videoID int64) (*VideoActorTags, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT t.id, t.name, p.id, p.name, pt.always,
		       EXISTS (SELECT 1 FROM video_tags o WHERE o.video_id = vp.video_id AND o.tag_id = t.id),
		       EXISTS (SELECT 1 FROM video_tag_removals x WHERE x.video_id = vp.video_id AND x.tag_id = t.id)
		  FROM video_people vp
		  JOIN person_tags pt ON pt.person_id = vp.person_id
		  JOIN tags t ON t.id = pt.tag_id
		  JOIN people p ON p.id = vp.person_id
		 WHERE vp.video_id = ? AND vp.role = 'actor'
		 ORDER BY t.name COLLATE NOCASE, t.id, p.name COLLATE NOCASE, p.id`, videoID)
	if err != nil {
		return nil, fmt.Errorf("video actor tags: %w", err)
	}
	defer rows.Close()
	type actorTag struct {
		id                int64
		name              string
		own, removed      bool
		always, suggested []model.EntityRef
	}
	var tags []actorTag
	for rows.Next() {
		var t actorTag
		var p model.EntityRef
		var always bool
		if err := rows.Scan(&t.id, &t.name, &p.ID, &p.Name, &always, &t.own, &t.removed); err != nil {
			return nil, err
		}
		if n := len(tags); n == 0 || tags[n-1].id != t.id {
			tags = append(tags, t)
		}
		last := &tags[len(tags)-1]
		if always {
			last.always = append(last.always, p)
		} else {
			last.suggested = append(last.suggested, p)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	names := make([]string, len(tags))
	for i, t := range tags {
		names[i] = t.name
	}
	denied, err := r.DeniedTagSet(ctx, names)
	if err != nil {
		return nil, err
	}
	out := &VideoActorTags{Always: map[int64][]model.EntityRef{}}
	for _, t := range tags {
		switch {
		case t.own, !t.removed && len(t.always) > 0:
			if len(t.always) > 0 {
				out.Always[t.id] = t.always
			}
		case t.removed:
			if len(t.always) > 0 {
				out.Off = append(out.Off, ActorTag{t.id, t.name, t.always})
			}
		case !denied[t.name]:
			out.Suggested = append(out.Suggested, ActorTag{t.id, t.name, t.suggested})
		}
	}
	return out, nil
}
