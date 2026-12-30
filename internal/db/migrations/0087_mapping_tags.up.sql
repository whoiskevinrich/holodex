-- 0087: several tags per mapping (F100, HOLODEX-709; docs/architecture/entity-relationships.md
-- "From one tag per mapping to several"). Nobody is settled here, and no link or removal moves.
--
-- foreign_keys is on, so tag_mappings is altered in place: dropping it would empty the ledger.
CREATE TABLE tag_mapping_tags (
    mapping_id INTEGER NOT NULL REFERENCES tag_mappings(id) ON DELETE CASCADE,
    tag_id     INTEGER NOT NULL REFERENCES tags(id)         ON DELETE CASCADE,
    PRIMARY KEY (mapping_id, tag_id)
) WITHOUT ROWID;
INSERT INTO tag_mapping_tags (mapping_id, tag_id) SELECT id, tag_id FROM tag_mappings;
CREATE INDEX idx_tag_mapping_tags_tag ON tag_mapping_tags(tag_id);

-- A row is one tag of one mapping that matches this person: given now (1), or waiting for a
-- refresh (0). One whose tag has left the mapping is waiting to come off.
CREATE TABLE person_mapped_tags_new (
    person_id  INTEGER NOT NULL REFERENCES people(id)       ON DELETE CASCADE,
    mapping_id INTEGER NOT NULL REFERENCES tag_mappings(id) ON DELETE CASCADE,
    tag_id     INTEGER NOT NULL REFERENCES tags(id)         ON DELETE CASCADE,
    given      INTEGER NOT NULL CHECK (given IN (0, 1)),
    PRIMARY KEY (person_id, mapping_id, tag_id)
) WITHOUT ROWID;
INSERT INTO person_mapped_tags_new (person_id, mapping_id, tag_id, given)
SELECT person_id, mapping_id, tag_id, 1 FROM person_mapped_tags WHERE tag_id IS NOT NULL;
INSERT INTO person_mapped_tags_new (person_id, mapping_id, tag_id, given)
SELECT pm.person_id, pm.mapping_id, m.tag_id, 0
  FROM person_mapped_tags pm JOIN tag_mappings m ON m.id = pm.mapping_id
 WHERE pm.tag_id IS NOT m.tag_id;
DROP TABLE person_mapped_tags;
ALTER TABLE person_mapped_tags_new RENAME TO person_mapped_tags;
CREATE INDEX idx_person_mapped_tags_mapping ON person_mapped_tags(mapping_id);
CREATE INDEX idx_person_mapped_tags_tag ON person_mapped_tags(tag_id);

DROP INDEX idx_tag_mappings_tag;
ALTER TABLE tag_mappings DROP COLUMN tag_id;
