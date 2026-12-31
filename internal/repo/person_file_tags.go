package repo

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"holodex/internal/fieldsource"
	"holodex/internal/mapping"
	"holodex/internal/model"
)

// Saving an actor's tags to a video's file (F98, HOLODEX-690; writeback.md "Tags written
// because of an actor"). A genres write can carry an actor's Always tag that isn't the video's own.
// videos.person_file_tags holds the names Holodex put on the file only for that reason, so
// reading the file back never makes one the video's own.

// SavedPersonTag is a tag that at least one of a video's actors has as Always, itself or
// through one of its child tags, and whose actor switch is on, with those actors in name order.
type SavedPersonTag struct {
	ID     int64
	Name   string
	People []model.EntityRef
}

// SavedPersonTags returns the tags a video's actors save to its file, in name order. Like the
// video's own (videoTagAncestorsQuery) they include every parent, and each name follows its own
// switch, not that of the tag that led to it. A tag taken off the video leads to none (F102 P0-7).
func (r *Repo) SavedPersonTags(ctx context.Context, videoID int64) ([]SavedPersonTag, error) {
	rows, err := r.db.QueryContext(ctx, `
		WITH RECURSIVE held(person_id, tag_id) AS (
			SELECT vp.person_id, pt.tag_id FROM video_people vp
			  JOIN person_tags pt ON pt.person_id = vp.person_id
			 WHERE vp.video_id = ? AND vp.role = 'actor' AND pt.always = 1
			   AND NOT EXISTS (SELECT 1 FROM video_tag_removals x
			                    WHERE x.video_id = vp.video_id AND x.tag_id = pt.tag_id)
			UNION
			SELECT h.person_id, t.parent_tag_id FROM held h
			  JOIN tags t ON t.id = h.tag_id
			 WHERE t.parent_tag_id IS NOT NULL
		)
		SELECT t.id, t.name, p.id, p.name
		  FROM held h
		  JOIN tags t ON t.id = h.tag_id AND t.writeback_from_people = 1
		  JOIN people p ON p.id = h.person_id
		 ORDER BY t.name COLLATE NOCASE, t.id, p.name COLLATE NOCASE, p.id`, videoID)
	if err != nil {
		return nil, fmt.Errorf("saved person tags: %w", err)
	}
	defer rows.Close()
	var out []SavedPersonTag
	for rows.Next() {
		var t SavedPersonTag
		var p model.EntityRef
		if err := rows.Scan(&t.ID, &t.Name, &p.ID, &p.Name); err != nil {
			return nil, err
		}
		if n := len(out); n == 0 || out[n-1].ID != t.ID {
			out = append(out, t)
		}
		last := &out[len(out)-1]
		last.People = append(last.People, p)
	}
	return out, rows.Err()
}

// PersonFileTags returns the names on videoID's file that Holodex wrote only because of an actor.
func (r *Repo) PersonFileTags(ctx context.Context, videoID int64) ([]string, error) {
	return personFileTags(ctx, r.db, videoID)
}

func personFileTags(ctx context.Context, q queryRower, videoID int64) ([]string, error) {
	var raw string
	switch err := q.QueryRowContext(ctx, `SELECT person_file_tags FROM videos WHERE id = ?`, videoID).Scan(&raw); {
	case errors.Is(err, sql.ErrNoRows):
		return nil, ErrNotFound
	case err != nil:
		return nil, fmt.Errorf("person file tags: %w", err)
	}
	var names []string
	if err := json.Unmarshal([]byte(raw), &names); err != nil {
		return nil, fmt.Errorf("decode person file tags: %w", err)
	}
	return names, nil
}

func setPersonFileTags(ctx context.Context, tx *sql.Tx, videoID int64, names []string) error {
	if names == nil {
		names = []string{}
	}
	raw, err := json.Marshal(names)
	if err != nil {
		return fmt.Errorf("encode person file tags: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE videos SET person_file_tags = ? WHERE id = ?`, string(raw), videoID); err != nil {
		return fmt.Errorf("record person file tags: %w", err)
	}
	return nil
}

// MarkPersonFileTags runs before a write that puts names on videoID's file because of an
// actor. It adds them to the record and, in the same transaction, turns the video's own
// 'file' links to those tags into 'manual', because the read-back will no longer supply them.
// A crash or a failed write therefore leaves extra names on the record, never missing ones.
func (r *Repo) MarkPersonFileTags(ctx context.Context, videoID int64, names []string) error {
	if len(names) == 0 {
		return nil
	}
	r.writeMu.Lock()
	defer r.writeMu.Unlock()

	ids := make([]int64, 0, len(names))
	for _, n := range readBackNames(names) {
		id, ok, err := r.LookupEntityIDByName(ctx, model.EntityTag, n)
		if err != nil {
			return err
		}
		if ok {
			ids = append(ids, id)
		}
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck // no-op after Commit

	recorded, err := personFileTags(ctx, tx, videoID)
	if err != nil {
		return err
	}
	for _, n := range names {
		if !slices.ContainsFunc(recorded, func(o string) bool { return TagNameKey(o) == TagNameKey(n) }) {
			recorded = append(recorded, n)
		}
	}
	if err := setPersonFileTags(ctx, tx, videoID, recorded); err != nil {
		return err
	}
	if len(ids) > 0 {
		args := append([]any{fieldsource.Manual, videoID, fieldsource.File}, toAnySlice(ids)...)
		if _, err := tx.ExecContext(ctx,
			`UPDATE video_tags SET source = ? WHERE video_id = ? AND source = ? AND tag_id IN (`+placeholders(len(ids))+`)`,
			args...); err != nil {
			return fmt.Errorf("keep own tags: %w", err)
		}
	}
	return tx.Commit()
}

// SettlePersonFileTags runs after a genres write succeeds and before the file is read back:
// the record becomes exactly the names that write put there because of an actor.
func (r *Repo) SettlePersonFileTags(ctx context.Context, videoID int64, names []string) error {
	r.writeMu.Lock()
	defer r.writeMu.Unlock()
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck // no-op after Commit
	if err := setPersonFileTags(ctx, tx, videoID, names); err != nil {
		return err
	}
	return tx.Commit()
}

// readBackNames is every name a read of the file can give for names: each one, and the parts
// of one that contains a separator, because the scanner splits a Genre value on those.
func readBackNames(names []string) []string {
	var out []string
	for _, n := range names {
		out = append(append(out, n), mapping.SplitMulti(n)...)
	}
	return out
}

// PersonFileTagKeys is the TagNameKeys that recorded names are read back under. The record
// holds the spelling Holodex wrote, so a name on the file is matched to it by spelling:
// resolving either through aliases would let a merge turn the video's own tag into the person's.
func PersonFileTagKeys(recorded []string) map[string]bool {
	out := make(map[string]bool, len(recorded))
	for _, n := range readBackNames(recorded) {
		out[TagNameKey(n)] = true
	}
	return out
}

// tagSyncScopes are the three reasons a sync of a tag writes a video's file, as a query of
// (video_id, reason) over n selected tags; a video can appear under more than one reason.
//
//	0 the video has the tag
//	1 an actor on it has the tag or one of its child tags as Always, that one wasn't taken off
//	  the video, and the tag's actor switch is on
//	2 its file still has the tag because of an actor
func tagSyncScopes(n int) string {
	in := numberedPlaceholders(1, n)
	recorded := nameKeyExpr(model.EntityTag, "j.value")
	return `
		SELECT v.id AS video_id, s.reason FROM videos v JOIN (
			SELECT video_id, 0 AS reason FROM video_tags WHERE tag_id IN (` + in + `)
			UNION
			SELECT vp.video_id, 1 FROM video_people vp
			  JOIN person_tags pt ON pt.person_id = vp.person_id
			 WHERE vp.role = 'actor' AND pt.always = 1
			   AND NOT EXISTS (SELECT 1 FROM video_tag_removals x
			                    WHERE x.video_id = vp.video_id AND x.tag_id = pt.tag_id)
			   AND pt.tag_id IN (
			       WITH RECURSIVE sub(id) AS (
			           SELECT id FROM tags WHERE writeback_from_people = 1 AND id IN (` + in + `)
			           UNION
			           SELECT t.id FROM tags t JOIN sub ON t.parent_tag_id = sub.id)
			       SELECT id FROM sub)
			UNION
			SELECT rv.id, 2 FROM videos rv, json_each(rv.person_file_tags) j
			 WHERE rv.person_file_tags <> '[]' AND ` + recorded + ` IN (
			       SELECT ` + nameKeyExpr(model.EntityTag, "name") + ` FROM tags WHERE id IN (` + in + `)
			       UNION SELECT alias_key FROM entity_aliases WHERE entity_type = 'tag' AND entity_id IN (` + in + `))
		) s ON s.video_id = v.id
		WHERE v.active = 1 AND v.deleted_at IS NULL`
}

// TagWritebackCounts counts the videos a sync of tag id writes, each once and under the
// first reason that applies.
func (r *Repo) TagWritebackCounts(ctx context.Context, id int64) (*model.TagWritebackCounts, error) {
	var c model.TagWritebackCounts
	err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(reason = 0), 0), COALESCE(SUM(reason = 1), 0), COALESCE(SUM(reason = 2), 0)
		  FROM (SELECT MIN(reason) AS reason FROM (`+tagSyncScopes(1)+`) GROUP BY video_id)`, id,
	).Scan(&c.Tagged, &c.FromActors, &c.Leaving)
	if err != nil {
		return nil, fmt.Errorf("tag writeback counts: %w", err)
	}
	return &c, nil
}
