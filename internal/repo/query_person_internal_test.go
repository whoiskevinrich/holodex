package repo

import (
	"strings"
	"testing"
	"time"

	"holodex/internal/query"
)

var personCompileFields = query.Fields{
	query.PersonFieldPrefix + "nationality":  {Kind: query.KindText},
	query.PersonFieldPrefix + query.FieldAge: {Kind: query.KindNumber},
}

// Q5 (testing-strategy §42.4): one bracket compiles to exactly one EXISTS over the
// credits, with its AND, OR and NOT inside it; the field key and every value are bound.
func TestCompilePersonBracket(t *testing.T) {
	q, err := query.ParseWith(`person:(age:>71 (nationality:"west iceland" OR -age:<77)) -person:(age:43..47)`, personCompileFields)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	sql, args := compileEnv{now: now}.expr(q.Root)

	if n := strings.Count(sql, "FROM video_people vp"); n != 2 {
		t.Errorf("%d credit EXISTS for two brackets:\n%s", n, sql)
	}
	if !strings.Contains(sql, "NOT (EXISTS (SELECT 1 FROM video_people vp") {
		t.Errorf("-person:( … ) isn't NOT over the whole bracket:\n%s", sql)
	}
	first := sql[:strings.Index(sql, ") AND (NOT (EXISTS")]
	if !strings.Contains(first, ") OR (") || !strings.Contains(first, "NOT (COALESCE(") {
		t.Errorf("the first bracket's OR and NOT aren't inside its EXISTS:\n%s", first)
	}
	for _, input := range []string{"west", "iceland", "nationality", "birthdate", "deathdate", "71", "77", "43", "47", "2026"} {
		if strings.Contains(sql, input) {
			t.Errorf("SQL contains %q:\n%s", input, sql)
		}
	}
	if n := strings.Count(sql, "?"); n != len(args) {
		t.Errorf("%d placeholders, %d args", n, len(args))
	}
	for _, want := range []any{"nationality", "birthdate", "deathdate", "%west%", "%iceland%", int64(71), int64(77), int64(43), int64(47)} {
		found := false
		for _, a := range args {
			if a == want {
				found = true
			}
		}
		if !found {
			t.Errorf("arg %v not bound; args %v", want, args)
		}
	}
}

// A bracket with no `age` joins no birthdate or deathdate rows.
func TestCompilePersonBracketJoinsAgeInputsOnlyForAge(t *testing.T) {
	q, err := query.ParseWith(`person:(nationality:x)`, personCompileFields)
	if err != nil {
		t.Fatal(err)
	}
	sql, _ := compileEnv{now: time.Now()}.expr(q.Root)
	if strings.Contains(sql, "LEFT JOIN") {
		t.Errorf("joined age inputs for a bracket without age:\n%s", sql)
	}
}
