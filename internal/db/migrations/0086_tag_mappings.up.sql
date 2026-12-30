-- 0086: tags from provider values (F100, HOLODEX-707; docs/architecture/entity-relationships.md
-- "Mapped tags keep their reasons in a ledger beside the tag links").
--
-- Nothing here marks completeness_dirty: no score reads a person's tags.
CREATE TABLE tag_mappings (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    field_key  TEXT NOT NULL,
    match_kind TEXT NOT NULL CHECK (match_kind IN ('whole', 'ending')),
    norm_value TEXT NOT NULL,
    value      TEXT NOT NULL,
    tag_id     INTEGER NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
    UNIQUE (field_key, match_kind, norm_value)
);
CREATE INDEX idx_tag_mappings_tag ON tag_mappings(tag_id);

-- A row means "this mapping matches this person". tag_id is the tag it gives them now: one
-- that differs from the mapping's own, NULL included, is a match waiting for a refresh.
CREATE TABLE person_mapped_tags (
    person_id  INTEGER NOT NULL REFERENCES people(id)       ON DELETE CASCADE,
    mapping_id INTEGER NOT NULL REFERENCES tag_mappings(id) ON DELETE CASCADE,
    tag_id     INTEGER          REFERENCES tags(id)         ON DELETE SET NULL,
    PRIMARY KEY (person_id, mapping_id)
) WITHOUT ROWID;
CREATE INDEX idx_person_mapped_tags_mapping ON person_mapped_tags(mapping_id);
CREATE INDEX idx_person_mapped_tags_tag ON person_mapped_tags(tag_id);

-- A mapped tag the owner took off one person. No mapping puts it back.
CREATE TABLE person_tag_removals (
    person_id INTEGER NOT NULL REFERENCES people(id) ON DELETE CASCADE,
    tag_id    INTEGER NOT NULL REFERENCES tags(id)   ON DELETE CASCADE,
    PRIMARY KEY (person_id, tag_id)
) WITHOUT ROWID;
CREATE INDEX idx_person_tag_removals_tag ON person_tag_removals(tag_id);

-- 'manual' is the owner's; 'mapping' means only mappings want the tag. Every existing row
-- is the owner's.
ALTER TABLE person_tags ADD COLUMN source TEXT NOT NULL DEFAULT 'manual';
