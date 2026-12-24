-- 0083: a person's own tags (HOLODEX-39, docs/architecture/entity-relationships.md
-- "Person tags are their own join"). Every row is the owner's, so there is no source
-- column. Nothing here marks completeness_dirty: no score reads a person's tags.
CREATE TABLE person_tags (
    person_id INTEGER NOT NULL REFERENCES people(id) ON DELETE CASCADE,
    tag_id    INTEGER NOT NULL REFERENCES tags(id)   ON DELETE CASCADE,
    PRIMARY KEY (person_id, tag_id)
) WITHOUT ROWID;
CREATE INDEX idx_person_tags_tag ON person_tags(tag_id);

-- Two link tables now keep a tag alive (0059 had one): either delete trigger stamps
-- only when neither still links the tag.
DROP TRIGGER video_tags_ad_orphan;
CREATE TRIGGER video_tags_ad_orphan AFTER DELETE ON video_tags BEGIN
    UPDATE tags SET orphaned_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
     WHERE id = old.tag_id AND orphaned_at IS NULL
       AND NOT EXISTS (SELECT 1 FROM video_tags  WHERE tag_id = old.tag_id)
       AND NOT EXISTS (SELECT 1 FROM person_tags WHERE tag_id = old.tag_id);
END;
CREATE TRIGGER person_tags_ad_orphan AFTER DELETE ON person_tags BEGIN
    UPDATE tags SET orphaned_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
     WHERE id = old.tag_id AND orphaned_at IS NULL
       AND NOT EXISTS (SELECT 1 FROM video_tags  WHERE tag_id = old.tag_id)
       AND NOT EXISTS (SELECT 1 FROM person_tags WHERE tag_id = old.tag_id);
END;
CREATE TRIGGER person_tags_ai_orphan AFTER INSERT ON person_tags BEGIN
    UPDATE tags SET orphaned_at = NULL WHERE id = new.tag_id AND orphaned_at IS NOT NULL;
END;
-- A tag merge repoints tag_id in place (identity_ops.go idMoves), which is no INSERT: a
-- survivor that was unused would keep an old stamp, and lose its 30 days later.
CREATE TRIGGER person_tags_au_orphan AFTER UPDATE OF tag_id ON person_tags BEGIN
    UPDATE tags SET orphaned_at = NULL WHERE id = new.tag_id AND orphaned_at IS NOT NULL;
END;
