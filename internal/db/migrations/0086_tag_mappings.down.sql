-- Reverse 0086. A tag only a mapping gave goes with it, or it would become the owner's own.
DELETE FROM person_tags WHERE source = 'mapping';
ALTER TABLE person_tags DROP COLUMN source;
DROP TABLE person_tag_removals;
DROP TABLE person_mapped_tags;
DROP TABLE tag_mappings;
