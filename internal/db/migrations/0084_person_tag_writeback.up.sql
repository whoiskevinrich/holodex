-- HOLODEX-690 (docs/architecture/writeback.md, "Tags written because of an actor"):
-- the actor switch on a tag, off for every tag; the names a genres write put on a
-- video's file only because of an actor; and that record as it was before a write, for undo.
ALTER TABLE tags ADD COLUMN writeback_from_people INTEGER NOT NULL DEFAULT 0;
ALTER TABLE videos ADD COLUMN person_file_tags TEXT NOT NULL DEFAULT '[]';
ALTER TABLE file_writeback_snapshots ADD COLUMN person_tags TEXT NOT NULL DEFAULT '[]';
