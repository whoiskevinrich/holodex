package db_test

import (
	"database/sql"
	"sort"
	"strconv"
	"testing"
)

// Migration 0049 (F65, ADR-099 D4): completeness_dirty is fed by triggers on
// every table resolver.Complete reads from. This test is the enumeration the
// ADR calls for — one write per input table, each of which must leave a dirty
// row — and it cross-checks the table list against the migrated triggers, so a
// new input table cannot be added without extending both the trigger set and
// this list.

// completenessInputs is the exhaustive list: table → a write against it plus
// the (entity_type, entity_id) the write must dirty. Ids refer to the fixture
// seeded by seedCompletenessFixture (video 1, person 1, studio 1, tag 1, film 1;
// film 2 is already linked to video 1).
var completenessInputs = []struct {
	table      string
	write      string
	entityType string
	entityID   int64
}{
	{"videos", `UPDATE videos SET title = 'renamed' WHERE id = 1`, "video", 1},
	{"people", `INSERT INTO people (name) VALUES ('new person')`, "person", 2},
	{"studios", `INSERT INTO studios (name) VALUES ('new studio')`, "studio", 2},
	{"video_metadata", `INSERT INTO video_metadata (video_id, source_key, value) VALUES (1, 'Publisher', 'Acme')`, "video", 1},
	{"entity_enrichment", `INSERT INTO entity_enrichment (entity_type, entity_id, provider, field_key, value, fetched_at) VALUES ('person', 1, 'tmdb', 'bio', 'x', '2026-09-18T00:00:00Z')`, "person", 1},
	{"metadata_curation", `INSERT INTO metadata_curation (entity_type, entity_id, field_key, norm_value, value, action, created_at) VALUES ('video', 1, 'genres', 'x', 'x', 'add', '2026-09-18T00:00:00Z')`, "video", 1},
	{"field_source_decisions", `INSERT INTO field_source_decisions (entity_type, entity_id, field_key, source, created_at) VALUES ('studio', 1, 'description', 'manual', '2026-09-18T00:00:00Z')`, "studio", 1},
	{"facet_not_applicable", `INSERT INTO facet_not_applicable (entity_type, entity_id, canonical_field, created_at) VALUES ('video', 1, 'external_provider_id', '2026-09-18T00:00:00Z')`, "video", 1},
	{"entity_aliases", `INSERT INTO entity_aliases (entity_type, entity_id, alias) VALUES ('person', 1, 'Also Known As')`, "person", 1},
	{"video_people", `INSERT INTO video_people (video_id, person_id, role) VALUES (1, 1, 'actor')`, "video", 1},
	{"video_studios", `INSERT INTO video_studios (video_id, studio_id) VALUES (1, 1)`, "video", 1},
	{"video_tags", `INSERT INTO video_tags (video_id, tag_id) VALUES (1, 1)`, "video", 1},
	{"video_tag_removals", `INSERT INTO video_tag_removals (video_id, tag_id) VALUES (1, 1)`, "video", 1},
	{"film_videos", `INSERT INTO film_videos (film_id, video_id, created_at) VALUES (1, 1, '2026-09-18T00:00:00Z')`, "video", 1},
	{"films", `UPDATE films SET name = 'Renamed' WHERE id = 2`, "video", 1},
	{"person_images", `INSERT INTO person_images (person_id, role, source, width, height, byte_size, created_at) VALUES (1, 'headshot', 'upload', 1, 1, 1, '2026-09-18T00:00:00Z')`, "person", 1},
	{"studio_images", `INSERT INTO studio_images (studio_id, role, source, width, height, byte_size, created_at) VALUES (1, 'logo', 'upload', 1, 1, 1, '2026-09-18T00:00:00Z')`, "studio", 1},
	{"tags", `UPDATE tags SET writeback_enabled = 0 WHERE id = 1`, "video", 1},
	{"denied_tags", `INSERT INTO denied_tags (term_key, term, created_at) VALUES ('gnome', 'Gnome', '2026-09-18T00:00:00Z')`, "video", 1},
	{"field_promotions", `INSERT INTO field_promotions (entity_type, field_key, created_at, updated_at) VALUES ('person', 'height', '2026-09-18T00:00:00Z', '2026-09-18T00:00:00Z')`, "person", 1},
	{"field_claims", `INSERT INTO field_claims (entity_type, provider, field_key, canonical, created_at, updated_at) VALUES ('studio', 'tmdb', 'hq', 'country', '2026-09-18T00:00:00Z', '2026-09-18T00:00:00Z')`, "studio", 1},
	{"provider_field_hints", `INSERT INTO provider_field_hints (provider, field_key, updated_at) VALUES ('tmdb', 'height', '2026-09-18T00:00:00Z')`, "video", 1},
	// F90 (0076): the poster is a cached field, so the held slots and the file slot's
	// lifecycle are inputs too.
	{"video_poster_sources", `INSERT INTO video_poster_sources (video_id, kind, hash, updated_at) VALUES (1, 'frame', 'h', '2026-09-18T00:00:00Z')`, "video", 1},
	{"videos", `UPDATE videos SET thumbnail_state = 'ready' WHERE id = 1`, "video", 1},
}

func seedCompletenessFixture(t *testing.T, db *sql.DB) {
	t.Helper()
	mustExec(t, db, `INSERT INTO videos (id, file_path, file_size, title, duration_sec, width, height, indexed_at, file_mtime, active) VALUES (1, '/m/a.mkv', 1, 'A', 1, 1, 1, '2026-09-18T00:00:00Z', '2026-09-18T00:00:00Z', 1)`)
	mustExec(t, db, `INSERT INTO people (id, name) VALUES (1, 'Ada')`)
	mustExec(t, db, `INSERT INTO studios (id, name) VALUES (1, 'Acme')`)
	mustExec(t, db, `INSERT INTO tags (id, name) VALUES (1, 'drama')`)
	mustExec(t, db, `INSERT INTO films (id, name) VALUES (1, 'Film')`)
	mustExec(t, db, `INSERT INTO films (id, name) VALUES (2, 'Linked Film')`)
	mustExec(t, db, `INSERT INTO film_videos (film_id, video_id, created_at) VALUES (2, 1, '2026-09-18T00:00:00Z')`)
	mustExec(t, db, `DELETE FROM completeness_dirty`)
}

func TestMigration0049_EveryCompletenessInputDirtiesItsEntity(t *testing.T) {
	db, m := openAt(t)
	if err := m.Up(); err != nil {
		t.Fatalf("migrate up: %v", err)
	}
	seedCompletenessFixture(t, db)
	// A deny-list add flags only the videos whose indexed genres hold the term (0081).
	mustExec(t, db, `INSERT INTO resolved_values (video_id, field_key, norm_value, value) VALUES (1, 'genres', 'gnome', 'Gnome')`)

	for _, tc := range completenessInputs {
		t.Run(tc.table, func(t *testing.T) {
			mustExec(t, db, `DELETE FROM completeness_dirty`)
			mustExec(t, db, tc.write)
			q := `SELECT COUNT(*) FROM completeness_dirty WHERE entity_type = '` + tc.entityType + `' AND entity_id = ` + strconv.FormatInt(tc.entityID, 10)
			if n := count(t, db, q); n != 1 {
				t.Errorf("write to %s left %d dirty rows for %s/%d, want 1", tc.table, n, tc.entityType, tc.entityID)
			}
		})
	}
}

// Migration 0076: a cover-art re-extract rewrites the file slot and sets the thumbnail state the
// video already had, so the trigger must fire on a set that changes nothing.
func TestMigration0076_ThumbnailStateSetDirtiesEvenUnchanged(t *testing.T) {
	db, m := openAt(t)
	if err := m.Up(); err != nil {
		t.Fatalf("migrate up: %v", err)
	}
	seedCompletenessFixture(t, db)
	mustExec(t, db, `UPDATE videos SET thumbnail_state = 'embedded' WHERE id = 1`)
	mustExec(t, db, `DELETE FROM completeness_dirty`)
	mustExec(t, db, `UPDATE videos SET thumbnail_state = 'embedded' WHERE id = 1`)
	if n := count(t, db, `SELECT COUNT(*) FROM completeness_dirty WHERE entity_type = 'video' AND entity_id = 1`); n != 1 {
		t.Errorf("unchanged thumbnail_state set left %d dirty rows, want 1", n)
	}
}

// Migration 0076: entity_field_state has no foreign key, so deleting an entity must take
// its rows, and only its own type's.
func TestMigration0076_DeletingAnEntityClearsItsFieldState(t *testing.T) {
	db, m := openAt(t)
	if err := m.Up(); err != nil {
		t.Fatalf("migrate up: %v", err)
	}
	seedCompletenessFixture(t, db)
	for _, et := range []string{"video", "person", "studio"} {
		mustExec(t, db, `INSERT INTO entity_field_state (entity_type, entity_id, field_key, shown) VALUES ('`+et+`', 1, 'title', 1)`)
	}
	mustExec(t, db, `DELETE FROM people WHERE id = 1`)
	if n := count(t, db, `SELECT COUNT(*) FROM entity_field_state WHERE entity_type = 'person'`); n != 0 {
		t.Errorf("person delete left %d rows", n)
	}
	mustExec(t, db, `DELETE FROM studios WHERE id = 1`)
	mustExec(t, db, `DELETE FROM videos WHERE id = 1`)
	if n := count(t, db, `SELECT COUNT(*) FROM entity_field_state`); n != 0 {
		t.Errorf("deletes left %d rows", n)
	}
}

// F90 P0-6 (testing-strategy §44.4 R6): 0077 drops the score table and keeps the queue's
// rows and the dirty set; deleting a video still clears both, the cascade's re-dirty
// included; down restores the table and marks everything for the drain to refill.
func TestMigration0077_RetiresTheScoreTable(t *testing.T) {
	db, m := openAt(t)
	if err := m.Migrate(77); err != nil { // pinned, so the one step down below is 0077's
		t.Fatalf("migrate to 77: %v", err)
	}
	table := func(name string) int {
		return count(t, db, `SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = '`+name+`'`)
	}
	if table("entity_completeness") != 0 || table("entity_completeness_missing") != 1 || table("completeness_dirty") != 1 {
		t.Fatal("0077 up: want entity_completeness gone, the missing and dirty tables kept")
	}
	seedCompletenessFixture(t, db)
	mustExec(t, db, `INSERT INTO entity_completeness_missing (entity_type, entity_id, canonical, band) VALUES ('video', 1, 'title', 'critical')`)
	mustExec(t, db, `INSERT INTO entity_enrichment (entity_type, entity_id, provider, field_key, value, fetched_at) VALUES ('video', 1, 'p', 'title', 'x', 'x')`)
	mustExec(t, db, `DELETE FROM videos WHERE id = 1`)
	for _, tbl := range []string{"entity_completeness_missing", "completeness_dirty"} {
		if n := count(t, db, `SELECT COUNT(*) FROM `+tbl+` WHERE entity_type = 'video' AND entity_id = 1`); n != 0 {
			t.Errorf("%s still has %d rows for the deleted video", tbl, n)
		}
	}
	if err := m.Steps(-1); err != nil {
		t.Fatalf("0077 down: %v", err)
	}
	if table("entity_completeness") != 1 {
		t.Error("0077 down did not restore entity_completeness")
	}
	if n := count(t, db, `SELECT COUNT(*) FROM completeness_dirty WHERE entity_type = 'person'`); n != count(t, db, `SELECT COUNT(*) FROM people`) || n == 0 {
		t.Errorf("0077 down left %d people dirty, want all of them", n)
	}
}

// F91: 0078 adds entity_field_state.undecided and marks every video dirty so the drain fills
// it; down drops rows that held only the flag, then the column.
func TestMigration0078_AddsUndecided(t *testing.T) {
	db, m := openAt(t)
	if err := m.Migrate(77); err != nil {
		t.Fatalf("migrate to 77: %v", err)
	}
	seedCompletenessFixture(t, db)
	mustExec(t, db, `DELETE FROM completeness_dirty`)
	if err := m.Migrate(78); err != nil {
		t.Fatalf("migrate to 78: %v", err)
	}
	if n := count(t, db, `SELECT COUNT(*) FROM completeness_dirty WHERE entity_type = 'video'`); n != count(t, db, `SELECT COUNT(*) FROM videos`) || n == 0 {
		t.Errorf("0078 up left %d videos dirty, want all of them", n)
	}
	mustExec(t, db, `INSERT INTO entity_field_state (entity_type, entity_id, field_key, shown, enriched, undecided) VALUES ('video', 1, 'title', 1, 0, 1), ('video', 1, 'director', 0, 0, 1)`)
	if err := m.Steps(-1); err != nil {
		t.Fatalf("0078 down: %v", err)
	}
	if n := count(t, db, `SELECT COUNT(*) FROM pragma_table_info('entity_field_state') WHERE name = 'undecided'`); n != 0 {
		t.Error("0078 down kept the undecided column")
	}
	if n := count(t, db, `SELECT COUNT(*) FROM entity_field_state WHERE entity_id = 1`); n != 1 {
		t.Errorf("0078 down left %d rows for video 1, want only the shown title", n)
	}
}

// Link tables flag BOTH sides: no person/studio facet reads a link, but a
// person with no active video has no store row (the drain clears it), so
// re-linking must re-flag the person or it lists with no ring.
func TestMigration0049_LinkTablesDirtyBothSides(t *testing.T) {
	db, m := openAt(t)
	if err := m.Up(); err != nil {
		t.Fatalf("migrate up: %v", err)
	}
	seedCompletenessFixture(t, db)

	mustExec(t, db, `INSERT INTO video_people (video_id, person_id, role) VALUES (1, 1, 'actor')`)
	mustExec(t, db, `INSERT INTO video_studios (video_id, studio_id) VALUES (1, 1)`)
	for _, want := range []string{"('video', 1)", "('person', 1)", "('studio', 1)"} {
		if n := count(t, db, `SELECT COUNT(*) FROM completeness_dirty WHERE (entity_type, entity_id) = `+want); n != 1 {
			t.Errorf("link insert left %d dirty rows for %s, want 1", n, want)
		}
	}
	mustExec(t, db, `DELETE FROM completeness_dirty`)
	mustExec(t, db, `DELETE FROM video_people WHERE video_id = 1 AND person_id = 1`)
	if n := count(t, db, `SELECT COUNT(*) FROM completeness_dirty WHERE (entity_type, entity_id) = ('person', 1)`); n != 1 {
		t.Errorf("link delete left %d dirty rows for the person, want 1", n)
	}
}

// Shadow-table writes for an entity type nothing scores (a film's enrichment,
// a tag's alias) must not leave dirty rows that exist only to be cleared. A
// film's overview reaches no video's resolution, so even a linked film's
// non-name fetch dirties nothing (0058 fans out only the name inputs).
func TestMigration0049_UnscoredEntityTypesNeverDirty(t *testing.T) {
	db, m := openAt(t)
	if err := m.Up(); err != nil {
		t.Fatalf("migrate up: %v", err)
	}
	seedCompletenessFixture(t, db)
	mustExec(t, db, `INSERT INTO entity_enrichment (entity_type, entity_id, provider, field_key, value, fetched_at) VALUES ('film', 2, 'tmdb', 'overview', 'x', '2026-09-18T00:00:00Z')`)
	mustExec(t, db, `INSERT INTO field_source_decisions (entity_type, entity_id, field_key, source, created_at) VALUES ('film', 2, 'overview', 'manual', '2026-09-18T00:00:00Z')`)
	mustExec(t, db, `INSERT INTO entity_aliases (entity_type, entity_id, alias) VALUES ('tag', 1, 'Drama')`)
	if n := count(t, db, `SELECT COUNT(*) FROM completeness_dirty`); n != 0 {
		t.Errorf("unscored entity-type writes left %d dirty rows, want 0", n)
	}
}

// Migration 0058 (HOLODEX-515, ADR-122): a film's spelling feeds its linked
// videos' collection/title candidates, so every input DisplayNames reads — the
// canonical name, the `name` decision, the provider's stored `title` — dirties
// each linked video, and only those, and never a 'film' row.
func TestMigration0058_FilmNameInputsDirtyLinkedVideos(t *testing.T) {
	db, m := openAt(t)
	if err := m.Up(); err != nil {
		t.Fatalf("migrate up: %v", err)
	}
	seedCompletenessFixture(t, db)
	mustExec(t, db, `INSERT INTO videos (id, file_path, file_size, title, duration_sec, width, height, indexed_at, file_mtime, active) VALUES (2, '/m/b.mkv', 1, 'B', 1, 1, 1, '2026-09-18T00:00:00Z', '2026-09-18T00:00:00Z', 1)`)
	mustExec(t, db, `INSERT INTO film_videos (film_id, video_id, created_at) VALUES (2, 2, '2026-09-18T00:00:00Z')`)

	writes := []struct{ name, write string }{
		{"decision insert", `INSERT INTO field_source_decisions (entity_type, entity_id, field_key, source, manual_value, created_at) VALUES ('film', 2, 'name', 'manual', 'Spelled', '2026-09-18T00:00:00Z')`},
		{"decision update", `UPDATE field_source_decisions SET manual_value = 'Respelled' WHERE entity_type = 'film' AND entity_id = 2`},
		{"decision delete", `DELETE FROM field_source_decisions WHERE entity_type = 'film' AND entity_id = 2`},
		{"provider title insert", `INSERT INTO entity_enrichment (entity_type, entity_id, provider, field_key, value, fetched_at) VALUES ('film', 2, 'tmdb', 'title', 'T', '2026-09-18T00:00:00Z')`},
		{"provider title update", `UPDATE entity_enrichment SET value = 'T2' WHERE entity_type = 'film' AND entity_id = 2`},
		{"provider title delete", `DELETE FROM entity_enrichment WHERE entity_type = 'film' AND entity_id = 2`},
		{"rename", `UPDATE films SET name = 'Renamed' WHERE id = 2`},
	}
	for _, w := range writes {
		t.Run(w.name, func(t *testing.T) {
			mustExec(t, db, `DELETE FROM completeness_dirty`)
			mustExec(t, db, w.write)
			if n := count(t, db, `SELECT COUNT(*) FROM completeness_dirty WHERE entity_type = 'video' AND entity_id IN (1, 2)`); n != 2 {
				t.Errorf("dirtied %d of the film's 2 videos, want 2", n)
			}
			if n := count(t, db, `SELECT COUNT(*) FROM completeness_dirty WHERE entity_type != 'video'`); n != 0 {
				t.Errorf("left %d non-video dirty rows, want 0", n)
			}
		})
	}

	mustExec(t, db, `DELETE FROM completeness_dirty`)
	mustExec(t, db, `UPDATE films SET name = name, year = 2001 WHERE id = 2`)
	mustExec(t, db, `UPDATE films SET name = 'Elsewhere' WHERE id = 1`)
	if n := count(t, db, `SELECT COUNT(*) FROM completeness_dirty`); n != 0 {
		t.Errorf("a same-name rewrite and an unlinked film's rename dirtied %d rows, want 0", n)
	}
}

// F78 (migration 0062): a film entering or leaving Trash withdraws or restores its
// title/collection candidate, so its linked videos re-score; a write that leaves
// deleted_at alone dirties nothing.
func TestMigration0062_FilmTrashDirtiesLinkedVideos(t *testing.T) {
	db, m := openAt(t)
	if err := m.Up(); err != nil {
		t.Fatalf("migrate up: %v", err)
	}
	seedCompletenessFixture(t, db)
	mustExec(t, db, `INSERT INTO videos (id, file_path, file_size, title, duration_sec, width, height, indexed_at, file_mtime, active) VALUES (2, '/m/b.mkv', 1, 'B', 1, 1, 1, '2026-09-18T00:00:00Z', '2026-09-18T00:00:00Z', 1)`)
	mustExec(t, db, `INSERT INTO film_videos (film_id, video_id, created_at) VALUES (2, 2, '2026-09-18T00:00:00Z')`)

	for _, w := range []struct{ name, write string }{
		{"trash", `UPDATE films SET deleted_at = '2026-10-11T00:00:00Z' WHERE id = 2`},
		{"restore", `UPDATE films SET deleted_at = NULL WHERE id = 2`},
	} {
		t.Run(w.name, func(t *testing.T) {
			mustExec(t, db, `DELETE FROM completeness_dirty`)
			mustExec(t, db, w.write)
			if n := count(t, db, `SELECT COUNT(*) FROM completeness_dirty WHERE entity_type = 'video' AND entity_id IN (1, 2)`); n != 2 {
				t.Errorf("dirtied %d of the film's 2 videos, want 2", n)
			}
		})
	}

	mustExec(t, db, `DELETE FROM completeness_dirty`)
	mustExec(t, db, `UPDATE films SET deleted_at = NULL, year = 2001 WHERE id = 2`)
	if n := count(t, db, `SELECT COUNT(*) FROM completeness_dirty`); n != 0 {
		t.Errorf("a write leaving deleted_at unchanged dirtied %d rows, want 0", n)
	}
}

// Upgrading re-scores every film-linked video: their stored scores predate the
// film sources.
func TestMigration0058_DirtiesFilmLinkedVideosOnUpgrade(t *testing.T) {
	db, m := openAt(t)
	if err := m.Migrate(57); err != nil {
		t.Fatalf("migrate to 57: %v", err)
	}
	seedCompletenessFixture(t, db)
	if err := m.Migrate(58); err != nil {
		t.Fatalf("migrate to 58: %v", err)
	}
	if n := count(t, db, `SELECT COUNT(*) FROM completeness_dirty WHERE entity_type = 'video' AND entity_id = 1`); n != 1 {
		t.Errorf("film-linked video dirty rows after upgrade = %d, want 1", n)
	}
	if err := m.Migrate(57); err != nil {
		t.Fatalf("migrate down to 57: %v", err)
	}
	if n := count(t, db, `SELECT COUNT(*) FROM sqlite_master WHERE type = 'trigger' AND (name = 'cd_films_au' OR name LIKE 'cd\_film\_%' ESCAPE '\') AND name NOT LIKE 'cd\_film\_videos\_%' ESCAPE '\'`); n != 0 {
		t.Errorf("%d 0058 triggers survive the down migration, want 0", n)
	}
}

// The scanner rewrites every videos row on every scan (UpsertVideo's ON CONFLICT
// DO UPDATE lists title among its SET columns even when unchanged); the videos
// update trigger must fire only on a real change to a column Complete reads.
func TestMigration0049_VideoUpdateDirtiesOnlyOnScoredColumnChange(t *testing.T) {
	db, m := openAt(t)
	if err := m.Up(); err != nil {
		t.Fatalf("migrate up: %v", err)
	}
	seedCompletenessFixture(t, db)

	mustExec(t, db, `UPDATE videos SET title = title, file_size = 2, duration_sec = 9 WHERE id = 1`)
	if n := count(t, db, `SELECT COUNT(*) FROM completeness_dirty`); n != 0 {
		t.Errorf("a scan-shaped rewrite (same title, other columns changed) dirtied %d rows, want 0", n)
	}
	mustExec(t, db, `UPDATE videos SET deleted_at = '2026-09-18T00:00:00Z' WHERE id = 1`)
	if n := count(t, db, `SELECT COUNT(*) FROM completeness_dirty WHERE entity_type = 'video' AND entity_id = 1`); n != 1 {
		t.Errorf("soft-delete dirtied %d rows, want 1", n)
	}
}

// A conflict clause on the firing statement overrides the one inside a trigger
// body in SQLite, which is why 0049 uses INSERT ... WHERE NOT EXISTS rather than
// INSERT OR IGNORE: an already-dirty entity written again via an upsert must
// neither fail nor duplicate.
func TestMigration0049_TriggersSurviveUpsertConflictPolicy(t *testing.T) {
	db, m := openAt(t)
	if err := m.Up(); err != nil {
		t.Fatalf("migrate up: %v", err)
	}
	seedCompletenessFixture(t, db)
	mustExec(t, db, `INSERT INTO completeness_dirty (entity_type, entity_id) VALUES ('video', 1)`)
	mustExec(t, db, `INSERT OR REPLACE INTO video_metadata (id, video_id, source_key, value) VALUES (1, 1, 'Publisher', 'Acme')`)
	mustExec(t, db, `INSERT INTO facet_not_applicable (entity_type, entity_id, canonical_field, created_at) VALUES ('video', 1, 'poster_url', 'x')
		ON CONFLICT (entity_type, entity_id, canonical_field) DO UPDATE SET created_at = excluded.created_at`)
	if n := count(t, db, `SELECT COUNT(*) FROM completeness_dirty WHERE entity_type = 'video' AND entity_id = 1`); n != 1 {
		t.Errorf("dirty rows for video 1 = %d, want exactly 1", n)
	}
}

// Deleting an entity row must drop every derived row, not leave a dirty
// tombstone the drain can never resolve.
func TestMigration0049_EntityDeleteDropsDerivedRows(t *testing.T) {
	db, m := openAt(t)
	if err := m.Up(); err != nil {
		t.Fatalf("migrate up: %v", err)
	}
	seedCompletenessFixture(t, db)
	mustExec(t, db, `INSERT INTO entity_completeness_missing (entity_type, entity_id, canonical, band) VALUES ('person', 1, 'photo', 'critical')`)
	mustExec(t, db, `INSERT INTO completeness_dirty (entity_type, entity_id) VALUES ('person', 1)`)
	mustExec(t, db, `DELETE FROM people WHERE id = 1`)
	for _, tbl := range []string{"entity_completeness_missing", "completeness_dirty"} {
		if n := count(t, db, `SELECT COUNT(*) FROM `+tbl+` WHERE entity_type = 'person' AND entity_id = 1`); n != 0 {
			t.Errorf("%s still has %d rows for the deleted person", tbl, n)
		}
	}
}

// The test list above and the migrated schema's cd_* trigger set (0049,
// extended by 0058) must name the same tables: this is what makes "the
// migration is the list" enforceable. Reading sqlite_master after a full up —
// not the migration text — holds every later extension (or drop) to the list.
func TestMigration0049_TriggerSetMatchesEnumeratedInputs(t *testing.T) {
	db, m := openAt(t)
	if err := m.Up(); err != nil {
		t.Fatalf("migrate up: %v", err)
	}
	inMigration := completenessTriggerTables(t, db)
	enumerated := map[string]bool{}
	for _, tc := range completenessInputs {
		enumerated[tc.table] = true
	}
	if diff := setDiff(inMigration, enumerated); len(diff) > 0 {
		t.Errorf("tables with a cd_* trigger but no entry in completenessInputs: %v", diff)
	}
	if diff := setDiff(enumerated, inMigration); len(diff) > 0 {
		t.Errorf("tables enumerated in completenessInputs with no cd_* trigger: %v", diff)
	}
}

// completenessTriggerTables returns the tables carrying a live cd_* trigger.
func completenessTriggerTables(t *testing.T, db *sql.DB) map[string]bool {
	t.Helper()
	rows, err := db.Query(`SELECT tbl_name FROM sqlite_master WHERE type = 'trigger' AND name LIKE 'cd\_%' ESCAPE '\'`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var tbl string
		if err := rows.Scan(&tbl); err != nil {
			t.Fatal(err)
		}
		out[tbl] = true
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

func setDiff(a, b map[string]bool) []string {
	var out []string
	for k := range a {
		if !b[k] {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}
