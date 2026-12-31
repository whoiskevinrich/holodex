package repo

import (
	"context"
	"fmt"

	"holodex/internal/model"
)

// Person tags (F97, HOLODEX-39): a person's own tags, from the one tag vocabulary. A row's
// source says whether the owner added it or only a mapping wants it (F100, tag_mappings.go).
// Each is Suggested or Always (F102): an Always tag is also on the videos that credit the
// person as an actor, which every read of a video's tags gets from the video_all_tags view.

// AttachTagToPerson resolves-or-creates a tag by name and links it to personID as the
// owner's, which takes over a mapped link and undoes an earlier removal.
// Idempotent. ErrNotFound if the person doesn't exist; ErrTagDenied / ErrTagNameTooLong /
// ErrTagNameCollidesWithCategory propagate, as in AttachTagToVideo. A tag the person already
// has keeps its setting (F102 P0-1); a new one is Suggested.
func (r *Repo) AttachTagToPerson(ctx context.Context, personID int64, name string) (*model.Tag, error) {
	r.writeMu.Lock()
	defer r.writeMu.Unlock()

	if err := r.PersonExists(ctx, personID); err != nil {
		return nil, err
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback() //nolint:errcheck // no-op after Commit

	tid, _, err := resolveOrCreateTagName(ctx, tx, name)
	if err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO person_tags (person_id, tag_id, source) VALUES (?, ?, ?)
		 ON CONFLICT DO UPDATE SET source = excluded.source`, personID, tid, personTagManual); err != nil {
		return nil, fmt.Errorf("attach person tag: %w", err)
	}
	if err := restoreMappedLinks(ctx, tx, []int64{personID}); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return r.personTag(ctx, personID, tid)
}

// SetPersonTagAlways makes a person's tag Always or Suggested (F102 P0-1). Their videos'
// tags follow at once; no file is written. ErrNotFound if the person doesn't have it.
func (r *Repo) SetPersonTagAlways(ctx context.Context, personID, tagID int64, always bool) (*model.Tag, error) {
	r.writeMu.Lock()
	defer r.writeMu.Unlock()

	res, err := r.db.ExecContext(ctx,
		`UPDATE person_tags SET always = ? WHERE person_id = ? AND tag_id = ?`, always, personID, tagID)
	if err != nil {
		return nil, fmt.Errorf("set person tag: %w", err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return nil, err
	} else if n == 0 {
		return nil, ErrNotFound
	}
	return r.personTag(ctx, personID, tagID)
}

// personTag is one of tagsForPerson.
func (r *Repo) personTag(ctx context.Context, personID, tagID int64) (*model.Tag, error) {
	tags, err := r.tagsForPerson(ctx, personID)
	if err != nil {
		return nil, err
	}
	for i := range tags {
		if tags[i].ID == tagID {
			return &tags[i], nil
		}
	}
	return nil, ErrNotFound
}

// DetachTagFromPerson removes tagID's link to personID, leaving the tag itself. When a
// mapping gives the person this tag, or will at their next refresh, the removal is recorded
// so that none puts it back.
// ErrNotFound if the person doesn't have it.
func (r *Repo) DetachTagFromPerson(ctx context.Context, personID, tagID int64) error {
	r.writeMu.Lock()
	defer r.writeMu.Unlock()

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck // no-op after Commit
	res, err := tx.ExecContext(ctx,
		`DELETE FROM person_tags WHERE person_id = ? AND tag_id = ?`, personID, tagID)
	if err != nil {
		return fmt.Errorf("detach person tag: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO person_tag_removals (person_id, tag_id)
		SELECT ?1, ?2 WHERE EXISTS (
			SELECT 1 FROM person_mapped_tags pm WHERE pm.person_id = ?1 AND (pm.tag_id = ?2 OR EXISTS (
				SELECT 1 FROM tag_mapping_tags mt WHERE mt.mapping_id = pm.mapping_id AND mt.tag_id = ?2)))
		ON CONFLICT DO NOTHING`, personID, tagID); err != nil {
		return fmt.Errorf("detach person tag: record removal: %w", err)
	}
	return tx.Commit()
}

// tagsForPerson returns a person's tags in name order (nil for none), each with its setting.
func (r *Repo) tagsForPerson(ctx context.Context, personID int64) ([]model.Tag, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT t.id, t.name, pt.always, t.writeback_from_people FROM person_tags pt JOIN tags t ON t.id = pt.tag_id
		 WHERE pt.person_id = ? ORDER BY t.name COLLATE NOCASE`, personID)
	if err != nil {
		return nil, fmt.Errorf("tags for person: %w", err)
	}
	defer rows.Close()
	var out []model.Tag
	for rows.Next() {
		var t model.Tag
		if err := rows.Scan(&t.ID, &t.Name, &t.Always, &t.SavedFromPeople); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// tagPeopleCounts returns, per tag id, how many people have exactly that tag, leaving out
// the people the People list hides (no watchable video). A tag with none is absent.
func (r *Repo) tagPeopleCounts(ctx context.Context, ids []int64) (map[int64]int, error) {
	out := make(map[int64]int, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := r.db.QueryContext(ctx,
		`SELECT pt.tag_id, COUNT(*) FROM person_tags pt
		 WHERE pt.tag_id IN (`+placeholders(len(ids))+`)
		   AND EXISTS (SELECT 1 FROM video_people vp JOIN videos v ON v.id = vp.video_id
		               WHERE vp.person_id = pt.person_id AND v.active = 1 AND v.deleted_at IS NULL)
		 GROUP BY pt.tag_id`, toAnySlice(ids)...)
	if err != nil {
		return nil, fmt.Errorf("tag people counts: %w", err)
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

// attachRefTagCounts fills VideoCount and PeopleCount on tag refs (the merge and near-miss
// prompts); a no-op for every other entity type.
func (r *Repo) attachRefTagCounts(ctx context.Context, entityType string, refs ...*model.EntityRef) error {
	if entityType != model.EntityTag {
		return nil
	}
	ids := make([]int64, len(refs))
	for i, ref := range refs {
		ids[i] = ref.ID
	}
	videos, err := r.tagVideoCounts(ctx, ids)
	if err != nil {
		return err
	}
	people, err := r.tagPeopleCounts(ctx, ids)
	if err != nil {
		return err
	}
	for _, ref := range refs {
		ref.VideoCount, ref.PeopleCount = videos[ref.ID], people[ref.ID]
	}
	return nil
}
