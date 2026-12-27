-- 0085: links between similar people (F99, docs/architecture/entity-relationships.md
-- "A link between similar people is stored as two mirrored rows"). Each link is two rows,
-- one per direction. Every row is the owner's, so there is no source column. Nothing here
-- marks completeness_dirty: nothing reads these rows but the person page.
CREATE TABLE similar_people (
    person_id  INTEGER NOT NULL REFERENCES people(id) ON DELETE CASCADE,
    similar_id INTEGER NOT NULL REFERENCES people(id) ON DELETE CASCADE,
    PRIMARY KEY (person_id, similar_id),
    CHECK (person_id <> similar_id)
) WITHOUT ROWID;
CREATE INDEX idx_similar_people_similar ON similar_people(similar_id);
