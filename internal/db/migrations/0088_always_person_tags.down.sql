-- Reverse 0088. Each person's setting and every tag taken off a video for its actors are lost.
DROP VIEW video_all_tags;
DROP TABLE video_tag_removals;
DROP INDEX idx_person_tags_always;
ALTER TABLE person_tags DROP COLUMN always;
