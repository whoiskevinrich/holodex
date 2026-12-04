-- F91 (HOLODEX-646, field-resolution.md "Field presence and provider contribution are cached
-- in entity_field_state", its undecided-conflicts part). A video's field is undecided when a
-- provider or film value differs from the file's and the owner has made no standing decision;
-- decisions left is the count of those rows. The drain writes it from the same resolver pass.
ALTER TABLE entity_field_state ADD COLUMN undecided INTEGER NOT NULL DEFAULT 0;

-- Every video starts dirty, so the next drain fills the new column.
INSERT OR IGNORE INTO completeness_dirty (entity_type, entity_id) SELECT 'video', id FROM videos;
