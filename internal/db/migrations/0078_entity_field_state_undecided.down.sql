-- 0078 down: drop F91's undecided flag. Rows that held only the flag go first, so no row is
-- left that is neither shown nor enriched.
DELETE FROM entity_field_state WHERE shown = 0 AND enriched = 0;
ALTER TABLE entity_field_state DROP COLUMN undecided;
