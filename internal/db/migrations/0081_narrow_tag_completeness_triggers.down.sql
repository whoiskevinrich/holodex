-- Restores the whole-library marks from 0049 (cd_tags_au as 0059 scoped it).

DROP TRIGGER cd_tags_ad;
CREATE TRIGGER cd_tags_ad AFTER DELETE ON tags BEGIN
    INSERT INTO completeness_dirty (entity_type, entity_id) SELECT 'video', id FROM videos WHERE id NOT IN (SELECT entity_id FROM completeness_dirty WHERE entity_type = 'video');
END;

DROP TRIGGER cd_denied_tags_ai;
CREATE TRIGGER cd_denied_tags_ai AFTER INSERT ON denied_tags BEGIN
    INSERT INTO completeness_dirty (entity_type, entity_id) SELECT 'video', id FROM videos WHERE id NOT IN (SELECT entity_id FROM completeness_dirty WHERE entity_type = 'video');
END;

DROP TRIGGER cd_denied_tags_ad;
CREATE TRIGGER cd_denied_tags_ad AFTER DELETE ON denied_tags BEGIN
    INSERT INTO completeness_dirty (entity_type, entity_id) SELECT 'video', id FROM videos WHERE id NOT IN (SELECT entity_id FROM completeness_dirty WHERE entity_type = 'video');
END;

DROP TRIGGER cd_tags_au;
CREATE TRIGGER cd_tags_au AFTER UPDATE OF name, parent_tag_id, writeback_enabled ON tags BEGIN
    INSERT INTO completeness_dirty (entity_type, entity_id) SELECT 'video', id FROM videos WHERE id NOT IN (SELECT entity_id FROM completeness_dirty WHERE entity_type = 'video');
END;
