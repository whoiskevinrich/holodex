-- 0075: F87 P0-11 person conditions (field-resolution.md, "A person's winning values get a
-- sibling index").
--
-- person_resolved_values holds each person's winning value per queryable Person field, plus
-- birthdate and deathdate, the inputs `age` is compiled over. Like resolved_values it is a
-- cache rewritten by the completeness drain, never a source of truth. Every person starts
-- dirty, so the next drain fills it.
--
-- value is the stored text as the resolver returned it. The compiled `age` reads value, not
-- norm_value, because the date normalisation widens `1970` to `1970-01-01`, and the person
-- page shows no age for a year alone.
CREATE TABLE person_resolved_values (
    person_id  INTEGER NOT NULL REFERENCES people(id) ON DELETE CASCADE,
    field_key  TEXT NOT NULL,
    norm_value TEXT NOT NULL,
    value      TEXT NOT NULL,
    PRIMARY KEY (person_id, field_key, norm_value)
);
CREATE INDEX idx_person_resolved_values_field ON person_resolved_values (field_key, norm_value);

-- The drain reads only people with an active video, so a person drained while all their
-- videos were inactive or trashed has no rows. When a video comes back (or goes), its
-- people are drained again.
CREATE TRIGGER cd_videos_people_au AFTER UPDATE OF active, deleted_at ON videos
WHEN new.active IS NOT old.active OR new.deleted_at IS NOT old.deleted_at
BEGIN
    INSERT OR IGNORE INTO completeness_dirty (entity_type, entity_id)
        SELECT 'person', person_id FROM video_people WHERE video_id = new.id;
END;

INSERT OR IGNORE INTO completeness_dirty (entity_type, entity_id) SELECT 'person', id FROM people;
