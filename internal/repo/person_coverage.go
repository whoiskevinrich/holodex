package repo

import (
	"context"
	"fmt"
	"time"

	"holodex/internal/query"
)

// PersonFieldCoverage is how often each Person field is known (F87 P0-12): known[field]
// people with a value, out of of. Both count only people credited on an active video,
// the people the person index holds (field-resolution.md, "A person's winning values get
// a sibling index"). `age` counts the people its SQL gives an age at now, the same set a
// person:(age:…) condition can match, and `tag` those with a Tag of their own (P0-15).
func (r *Repo) PersonFieldCoverage(ctx context.Context, now time.Time) (known map[string]int, of int, err error) {
	const credited = `EXISTS (SELECT 1 FROM video_people vp JOIN videos v ON v.id = vp.video_id
		WHERE vp.person_id = %s AND v.active = 1 AND v.deleted_at IS NULL)`
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM people p WHERE `+fmt.Sprintf(credited, "p.id")).Scan(&of); err != nil {
		return nil, 0, fmt.Errorf("person field coverage: people: %w", err)
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT rv.field_key, COUNT(DISTINCT rv.person_id) FROM person_resolved_values rv
		WHERE `+fmt.Sprintf(credited, "rv.person_id")+` GROUP BY rv.field_key`)
	if err != nil {
		return nil, 0, fmt.Errorf("person field coverage: fields: %w", err)
	}
	defer rows.Close()
	known = map[string]int{}
	for rows.Next() {
		var field string
		var n int
		if err := rows.Scan(&field, &n); err != nil {
			return nil, 0, err
		}
		known[field] = n
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	age, ageArgs := ageExpr("pb.value", "pd.value", now)
	var withAge int
	if err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM people p
		LEFT JOIN person_resolved_values pb ON pb.person_id = p.id AND pb.field_key = ?
		LEFT JOIN person_resolved_values pd ON pd.person_id = p.id AND pd.field_key = ?
		WHERE `+fmt.Sprintf(credited, "p.id")+` AND `+age+` IS NOT NULL`,
		append([]any{AgeInputs[0], AgeInputs[1]}, ageArgs...)...).Scan(&withAge); err != nil {
		return nil, 0, fmt.Errorf("person field coverage: age: %w", err)
	}
	known[query.FieldAge] = withAge

	var tagged int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(DISTINCT pt.person_id) FROM person_tags pt
		WHERE `+fmt.Sprintf(credited, "pt.person_id")).Scan(&tagged); err != nil {
		return nil, 0, fmt.Errorf("person field coverage: tags: %w", err)
	}
	known[query.FieldTag] = tagged
	return known, of, nil
}
