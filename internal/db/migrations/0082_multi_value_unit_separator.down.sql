-- Reverse of 0082: back to newline-joined multi-values. A line break kept in a
-- long-text value since the up becomes a space first, restoring the old rule that
-- a stored newline is always a separator.
UPDATE entity_enrichment
SET value = replace(replace(value, char(10), ' '), char(31), char(10))
WHERE instr(value, char(10)) > 0 OR instr(value, char(31)) > 0;

UPDATE file_writebacks
SET value = replace(replace(value, char(10), ' '), char(31), char(10))
WHERE instr(value, char(10)) > 0 OR instr(value, char(31)) > 0;

UPDATE file_writeback_snapshots
SET prior_value = replace(prior_value, char(31), char(10))
WHERE instr(prior_value, char(31)) > 0;
