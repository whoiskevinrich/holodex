-- HOLODEX-650 / F72 P0-6: the names the extractor last read from the file's cast write tag
-- (Artist; QuickTime:Artist on MP4 reads back as Artist), as a JSON array, whatever file: keys
-- the actors mapping reads. NULL = never read since this shipped (unknown); '[]' = read, no cast.
-- No backfill: the scanner re-extracts an unchanged file once while this is NULL (HOLODEX-468).
ALTER TABLE videos ADD COLUMN file_cast TEXT;
