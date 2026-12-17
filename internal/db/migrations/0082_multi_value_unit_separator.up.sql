-- HOLODEX-668: stored multi-values join on the ASCII unit separator (char(31)),
-- not a newline, so a line break can be content in a long-text field
-- (metadata-providers.md, "Unit separator between stored multi-values").
--
-- entity_enrichment and file_writebacks: every stored newline is a separator,
-- because the sanitizer has always turned a real line break into a space before
-- storage. The WHERE keeps untouched rows out of the completeness_dirty triggers.
UPDATE entity_enrichment
SET value = replace(value, char(10), char(31))
WHERE instr(value, char(10)) > 0;

UPDATE file_writebacks
SET value = replace(value, char(10), char(31))
WHERE instr(value, char(10)) > 0;

-- Undo snapshots were read from the file, so a newline there can be real content.
-- In a long-text field it is: such a field holds one value, and the line break
-- stays. Everywhere else it joined a multi-valued tag's values. The list is the
-- registry's long-text fields as of this migration.
UPDATE file_writeback_snapshots
SET prior_value = replace(prior_value, char(10), char(31))
WHERE instr(prior_value, char(10)) > 0
  AND field_key NOT IN ('overview', 'description', 'bio');
