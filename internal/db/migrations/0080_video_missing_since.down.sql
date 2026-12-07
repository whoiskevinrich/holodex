DROP TRIGGER IF EXISTS videos_missing_since_clear;
DROP TRIGGER IF EXISTS videos_missing_since_stamp;
DROP INDEX IF EXISTS idx_videos_missing_since;
ALTER TABLE videos DROP COLUMN missing_since;
