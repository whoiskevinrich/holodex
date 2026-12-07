-- HOLODEX-658: a tag delete or a deny-list add no longer marks every video for a
-- completeness re-score. On a 7,676-video library that mark cost a ~30 s re-score under
-- writeMu at the next owner read, and a tag delete queued behind it.
--
-- What a tag feeds a video's resolve: its links (video_tags, whose own triggers mark the
-- linked videos, FK cascades included) and the genre writeback union
-- (genreWritebackItemsFrom): attached tags, plus raw genre values that are not denied
-- and not an ignored tag (writeback_enabled = 0), a value naming a tag written as that
-- tag's canonical name. The union is what resolved_values stores under 'genres', so:
--
--   * Deleting a tag changes the union only for a video whose genres carry the tag's
--     canonical name: linked (the cascade marks it) or naming it through a raw value
--     (resolved_values finds it). An ignored tag's raw values were dropped from the union,
--     so nothing records which videos carry them; deleting one still marks every video.
--     Children's parent_tag_id SET NULL fires cd_tags_au as before.
--   * Denying a term drops it from the raw side only, so it changes the union only for a
--     video whose genres hold that term now. Same match as DeniedTagSet: the tag name key
--     (lower-cased, spaces removed). A term that is a tag's alias also matches the tag's
--     name, which is how the union holds a raw value spelled as the alias.
--   * Un-denying a term brings back raw values the union dropped, which nothing records:
--     still every video.
--
-- Every mark skips missing and trashed videos (active = 0 or deleted_at set): the drain
-- scores nothing for them, and cd_videos_au marks a video when it comes back.
--
-- Inserts use WHERE NOT EXISTS, not OR IGNORE, like every completeness trigger: an outer
-- statement's conflict clause overrides a trigger's own (field-resolution.md).

DROP TRIGGER cd_tags_ad;
CREATE TRIGGER cd_tags_ad AFTER DELETE ON tags BEGIN
    INSERT INTO completeness_dirty (entity_type, entity_id)
        SELECT DISTINCT 'video', rv.video_id FROM resolved_values rv JOIN videos v ON v.id = rv.video_id
         WHERE rv.field_key = 'genres' AND rv.norm_value = old.name
           AND v.active = 1 AND v.deleted_at IS NULL
           AND NOT EXISTS (SELECT 1 FROM completeness_dirty d WHERE d.entity_type = 'video' AND d.entity_id = rv.video_id);
    INSERT INTO completeness_dirty (entity_type, entity_id)
        SELECT 'video', id FROM videos
         WHERE old.writeback_enabled = 0 AND active = 1 AND deleted_at IS NULL
           AND id NOT IN (SELECT entity_id FROM completeness_dirty WHERE entity_type = 'video');
END;

DROP TRIGGER cd_denied_tags_ai;
CREATE TRIGGER cd_denied_tags_ai AFTER INSERT ON denied_tags BEGIN
    INSERT INTO completeness_dirty (entity_type, entity_id)
        SELECT DISTINCT 'video', rv.video_id FROM resolved_values rv JOIN videos v ON v.id = rv.video_id
         WHERE rv.field_key = 'genres'
           AND (replace(rv.norm_value, ' ', '') = new.term_key
                -- A raw value spelled as a tag's alias sits in the union as that tag's name.
                OR rv.norm_value IN (SELECT t.name FROM entity_aliases a JOIN tags t ON t.id = a.entity_id
                                      WHERE a.entity_type = 'tag' AND a.alias_key = new.term_key))
           AND v.active = 1 AND v.deleted_at IS NULL
           AND NOT EXISTS (SELECT 1 FROM completeness_dirty d WHERE d.entity_type = 'video' AND d.entity_id = rv.video_id);
END;

DROP TRIGGER cd_denied_tags_ad;
CREATE TRIGGER cd_denied_tags_ad AFTER DELETE ON denied_tags BEGIN
    INSERT INTO completeness_dirty (entity_type, entity_id)
        SELECT 'video', id FROM videos WHERE active = 1 AND deleted_at IS NULL
           AND id NOT IN (SELECT entity_id FROM completeness_dirty WHERE entity_type = 'video');
END;

DROP TRIGGER cd_tags_au;
CREATE TRIGGER cd_tags_au AFTER UPDATE OF name, parent_tag_id, writeback_enabled ON tags BEGIN
    INSERT INTO completeness_dirty (entity_type, entity_id)
        SELECT 'video', id FROM videos WHERE active = 1 AND deleted_at IS NULL
           AND id NOT IN (SELECT entity_id FROM completeness_dirty WHERE entity_type = 'video');
END;
