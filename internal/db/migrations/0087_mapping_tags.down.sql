-- Reverse 0087. Each mapping keeps its lowest tag id; the others go, along with the tags only they
-- gave. A NOT NULL reference cannot be added back to a table, so both are rebuilt.
CREATE TABLE tag_mappings_old (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    field_key  TEXT NOT NULL,
    match_kind TEXT NOT NULL CHECK (match_kind IN ('whole', 'ending')),
    norm_value TEXT NOT NULL,
    value      TEXT NOT NULL,
    tag_id     INTEGER NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
    UNIQUE (field_key, match_kind, norm_value)
);
INSERT INTO tag_mappings_old (id, field_key, match_kind, norm_value, value, tag_id)
SELECT m.id, m.field_key, m.match_kind, m.norm_value, m.value, MIN(t.tag_id)
  FROM tag_mappings m JOIN tag_mapping_tags t ON t.mapping_id = m.id GROUP BY m.id;

CREATE TABLE person_mapped_tags_old (
    person_id  INTEGER NOT NULL REFERENCES people(id)           ON DELETE CASCADE,
    mapping_id INTEGER NOT NULL REFERENCES tag_mappings_old(id) ON DELETE CASCADE,
    tag_id     INTEGER          REFERENCES tags(id)             ON DELETE SET NULL,
    PRIMARY KEY (person_id, mapping_id)
) WITHOUT ROWID;
-- A match waiting for the kept tag names one that waits to come off, or NULL.
INSERT INTO person_mapped_tags_old (person_id, mapping_id, tag_id)
SELECT pm.person_id, pm.mapping_id,
       CASE WHEN pm.given = 1 THEN pm.tag_id ELSE (
           SELECT MIN(o.tag_id) FROM person_mapped_tags o
            WHERE o.person_id = pm.person_id AND o.mapping_id = pm.mapping_id AND o.given = 1
              AND NOT EXISTS (SELECT 1 FROM tag_mapping_tags t WHERE t.mapping_id = o.mapping_id AND t.tag_id = o.tag_id)) END
  FROM person_mapped_tags pm JOIN tag_mappings_old m ON m.id = pm.mapping_id AND m.tag_id = pm.tag_id;
DELETE FROM person_tags WHERE source = 'mapping' AND NOT EXISTS (
    SELECT 1 FROM person_mapped_tags_old pm WHERE pm.person_id = person_tags.person_id AND pm.tag_id = person_tags.tag_id);

DROP TABLE person_mapped_tags;
DROP TABLE tag_mapping_tags;
DROP TABLE tag_mappings;
ALTER TABLE tag_mappings_old RENAME TO tag_mappings;
ALTER TABLE person_mapped_tags_old RENAME TO person_mapped_tags;
CREATE INDEX idx_tag_mappings_tag ON tag_mappings(tag_id);
CREATE INDEX idx_person_mapped_tags_mapping ON person_mapped_tags(mapping_id);
CREATE INDEX idx_person_mapped_tags_tag ON person_mapped_tags(tag_id);
