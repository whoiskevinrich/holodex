package repo

import (
	"context"
	"strings"
	"testing"

	"holodex/internal/model"
)

// F101: the attribute filter is answered by the (field_key, norm_value) index, never by a
// scan of every person's values (browse-and-list-state.md; testing-strategy §69).
func TestPeopleAttrUsesTheValueIndex(t *testing.T) {
	f := newPatternFixture(t)
	f.video("v", []string{"Ann", "Bo"}, nil)
	filter := NamedListFilter{AttrKey: "nationality", AttrNorm: "british"}
	list, args := namedCountQuery("people", "video_people", "person_id", model.EnrichEntityPerson, filter, false, nil)
	rows, err := f.db.Query("EXPLAIN QUERY PLAN "+list, args...)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var plan []string
	for rows.Next() {
		var id, parent, unused int
		var detail string
		if err := rows.Scan(&id, &parent, &unused, &detail); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(detail, "person_resolved_values") {
			plan = append(plan, detail)
		}
	}
	if len(plan) != 1 || !strings.Contains(plan[0], "idx_person_resolved_values_field (field_key=? AND norm_value=?)") {
		t.Errorf("plan reads person_resolved_values as %q, want one search of its value index", plan)
	}
}

func TestFirstPersonWithValueIsAListedOne(t *testing.T) {
	f := newPatternFixture(t)
	trashed := f.video("gone", []string{"Ann"}, nil)
	f.video("here", []string{"Bo", "Cy"}, nil)
	f.exec(`INSERT INTO person_resolved_values (person_id, field_key, norm_value, value) SELECT id, 'nationality', 'british', 'British' FROM people`)
	f.exec(`UPDATE videos SET deleted_at = '2026-01-01T00:00:00Z' WHERE id = ?`, trashed)
	var bo int64
	if err := f.db.QueryRow(`SELECT id FROM people WHERE name = 'Bo'`).Scan(&bo); err != nil {
		t.Fatal(err)
	}
	for norm, want := range map[string]int64{"british": bo, "french": 0} {
		if got, err := f.r.FirstPersonWithValue(context.Background(), "nationality", norm); err != nil || got != want {
			t.Errorf("%s = %d %v, want %d", norm, got, err, want)
		}
	}
}
