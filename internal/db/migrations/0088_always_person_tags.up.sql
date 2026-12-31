-- 0088: a person's tag is Suggested or Always (F102, HOLODEX-685,
-- docs/architecture/entity-relationships.md "A video's full tag set is a view").
-- An Always tag is on every video that credits the person as an actor, unless the owner took
-- it off that video.
ALTER TABLE person_tags ADD COLUMN always INTEGER NOT NULL DEFAULT 0;

-- What is saved to files today keeps being saved: a tag whose actor switch is on, and a tag
-- that only passes up to a parent whose switch is on.
WITH RECURSIVE below(id) AS (
    SELECT id FROM tags WHERE writeback_from_people = 1
    UNION
    SELECT t.id FROM tags t JOIN below b ON t.parent_tag_id = b.id
)
UPDATE person_tags SET always = 1 WHERE tag_id IN (SELECT id FROM below);

CREATE INDEX idx_person_tags_always ON person_tags(tag_id) WHERE always = 1;

-- Tags the owner took off one video. It starts empty: a tag taken off before this said
-- nothing about an actor's tag.
CREATE TABLE video_tag_removals (
    video_id INTEGER NOT NULL REFERENCES videos(id) ON DELETE CASCADE,
    tag_id   INTEGER NOT NULL REFERENCES tags(id)   ON DELETE CASCADE,
    PRIMARY KEY (video_id, tag_id)
) WITHOUT ROWID;
CREATE INDEX idx_video_tag_removals_tag ON video_tag_removals(tag_id);

-- Taking a tag off or putting it back is an owner's change to the video, so it moves Updated
-- (videoChangeSigs), as an own tag's link does. The re-score this asks for scores the same.
CREATE TRIGGER cd_video_tag_removals_ai AFTER INSERT ON video_tag_removals BEGIN
    INSERT INTO completeness_dirty (entity_type, entity_id)
        SELECT 'video', new.video_id WHERE NOT EXISTS (SELECT 1 FROM completeness_dirty WHERE entity_type = 'video' AND entity_id = new.video_id);
END;
CREATE TRIGGER cd_video_tag_removals_ad AFTER DELETE ON video_tag_removals BEGIN
    INSERT INTO completeness_dirty (entity_type, entity_id)
        SELECT 'video', old.video_id WHERE NOT EXISTS (SELECT 1 FROM completeness_dirty WHERE entity_type = 'video' AND entity_id = old.video_id);
END;

-- Every tag a video has: its own, and its actors' Always tags.
CREATE VIEW video_all_tags AS
SELECT video_id, tag_id FROM video_tags
UNION
SELECT vp.video_id, pt.tag_id
  FROM video_people vp
  JOIN person_tags pt ON pt.person_id = vp.person_id AND pt.always = 1
 WHERE vp.role = 'actor'
   AND NOT EXISTS (SELECT 1 FROM video_tag_removals r
                    WHERE r.video_id = vp.video_id AND r.tag_id = pt.tag_id);
