-- Reverse 0083. Drops every person's tags. A tag only people used is unused afterwards, so
-- it is stamped here (DROP TABLE fires no delete trigger).
DROP TRIGGER person_tags_au_orphan;
DROP TRIGGER person_tags_ai_orphan;
DROP TRIGGER person_tags_ad_orphan;
DROP TRIGGER video_tags_ad_orphan;
DROP TABLE person_tags;
CREATE TRIGGER video_tags_ad_orphan AFTER DELETE ON video_tags BEGIN
    UPDATE tags SET orphaned_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
     WHERE id = old.tag_id AND orphaned_at IS NULL
       AND NOT EXISTS (SELECT 1 FROM video_tags WHERE tag_id = old.tag_id);
END;
UPDATE tags SET orphaned_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
 WHERE orphaned_at IS NULL AND NOT EXISTS (SELECT 1 FROM video_tags WHERE tag_id = tags.id);
