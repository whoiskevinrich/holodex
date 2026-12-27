package db_test

import "testing"

// TestMigration0085SimilarPeople (F99): the table refuses a self-link and a repeated row,
// its rows go with either person, and down removes it.
func TestMigration0085SimilarPeople(t *testing.T) {
	db, m := openAt(t)
	if err := m.Migrate(85); err != nil {
		t.Fatalf("migrate to 85: %v", err)
	}
	mustExec(t, db, `INSERT INTO people (id, name) VALUES (1, 'Ana'), (2, 'Bo')`)
	mustExec(t, db, `INSERT INTO similar_people (person_id, similar_id) VALUES (1, 2), (2, 1)`)
	for _, q := range []string{
		`INSERT INTO similar_people (person_id, similar_id) VALUES (1, 1)`,
		`INSERT INTO similar_people (person_id, similar_id) VALUES (1, 2)`,
		`INSERT INTO similar_people (person_id, similar_id) VALUES (1, 9)`,
	} {
		if _, err := db.Exec(q); err == nil {
			t.Errorf("%s was accepted", q)
		}
	}
	mustExec(t, db, `DELETE FROM people WHERE id = 2`)
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM similar_people`).Scan(&n); err != nil || n != 0 {
		t.Errorf("rows after deleting a person = %d (err %v), want 0", n, err)
	}

	if err := m.Migrate(84); err != nil {
		t.Fatalf("migrate down: %v", err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE name LIKE '%similar%'`).Scan(&n); err != nil || n != 0 {
		t.Errorf("objects left after down = %d (err %v), want 0", n, err)
	}
	if err := m.Up(); err != nil {
		t.Fatalf("migrate up again: %v", err)
	}
}
