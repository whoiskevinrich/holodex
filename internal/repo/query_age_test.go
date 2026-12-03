package repo

import (
	"database/sql"
	"strconv"
	"strings"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	"holodex/internal/resolver"
)

// G1 (testing-strategy §42.3): the compiled `age` SQL agrees with the person page on
// every row. The Go side is the live resolver.Derive (G2), never a copy of the formula:
// deriveAge for a living person, deriveAgeAtDeath for one who has died. NULL in SQL must
// match "no row" in Go.
func TestAgeExprParity(t *testing.T) {
	type row struct {
		name         string
		birth, death *string // nil = the person has no such value
		today        string
	}
	s := func(v string) *string { return &v }
	rows := []row{
		{"day before birthday", s("1990-06-15"), nil, "2026-06-14"},
		{"on birthday", s("1990-06-15"), nil, "2026-06-15"},
		{"day after birthday", s("1990-06-15"), nil, "2026-06-16"},

		{"Feb 29 born, Feb 28 leap year", s("2000-02-29"), nil, "2028-02-28"},
		{"Feb 29 born, Feb 29 leap year", s("2000-02-29"), nil, "2028-02-29"},
		{"Feb 29 born, Mar 1 leap year", s("2000-02-29"), nil, "2028-03-01"},
		{"Feb 29 born, Feb 28 non-leap year", s("2000-02-29"), nil, "2027-02-28"},
		{"Feb 29 born, Mar 1 non-leap year", s("2000-02-29"), nil, "2027-03-01"},
		{"Feb 29 in a non-leap century", s("1900-02-29"), nil, "2026-12-01"},

		{"born Dec 31, on Dec 31", s("1990-12-31"), nil, "2026-12-31"},
		{"born Dec 31, on Jan 1", s("1990-12-31"), nil, "2027-01-01"},
		{"born Jan 1, on Dec 31", s("1991-01-01"), nil, "2026-12-31"},
		{"born Jan 1, on Jan 1", s("1991-01-01"), nil, "2027-01-01"},

		{"died the day before the birthday", s("1950-01-10"), s("2010-01-09"), "2026-12-01"},
		{"died on the birthday", s("1950-01-10"), s("2010-01-10"), "2026-12-01"},
		{"died after today", s("1950-01-10"), s("2030-01-10"), "2026-12-01"},
		{"death before birth", s("1950-01-10"), s("1940-01-10"), "2026-12-01"},
		{"died the day they were born", s("1950-01-10"), s("1950-01-10"), "2026-12-01"},
		{"unparseable deathdate reads as living", s("1950-01-10"), s("2010"), "2026-12-01"},
		{"empty deathdate reads as living", s("1950-01-10"), s(""), "2026-12-01"},
		{"deathdate with no birthdate", nil, s("2010-01-09"), "2026-12-01"},

		{"year only", s("1970"), nil, "2026-12-01"},
		{"year and month", s("1970-05"), nil, "2026-12-01"},
		{"unpadded month and day", s("1970-5-1"), nil, "2026-12-01"},
		{"Feb 30", s("2001-02-30"), nil, "2026-12-01"},
		{"Apr 31", s("2001-04-31"), nil, "2026-12-01"},
		{"month 13", s("1970-13-01"), nil, "2026-12-01"},
		{"month 0", s("1970-00-10"), nil, "2026-12-01"},
		{"day 0", s("1970-05-00"), nil, "2026-12-01"},
		{"surrounding spaces, trimmed", s(" 1970-05-01 "), nil, "2026-12-01"},
		{"tab and newline, trimmed", s("\t1970-05-01\n"), nil, "2026-12-01"},
		{"Unicode spaces, trimmed", s(" 1970-05-01　"), nil, "2026-12-01"},
		{"zero-width space, not trimmed", s("​1970-05-01"), nil, "2026-12-01"},
		{"inner space", s("1970-05 -01"), nil, "2026-12-01"},
		{"time of day appended", s("1970-05-01T00:00:00Z"), nil, "2026-12-01"},
		{"empty string", s(""), nil, "2026-12-01"},
		{"no birthdate", nil, nil, "2026-12-01"},
		{"future birthdate", s("2030-01-01"), nil, "2026-12-01"},
		{"born today", s("2026-12-01"), nil, "2026-12-01"},
		{"born tomorrow", s("2026-12-02"), nil, "2026-12-01"},
	}

	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1) // every :memory: connection is its own empty database
	if _, err := db.Exec(`CREATE TABLE p (birth TEXT, death TEXT)`); err != nil {
		t.Fatal(err)
	}

	for _, r := range rows {
		t.Run(r.name, func(t *testing.T) {
			today, err := time.Parse("2006-01-02", r.today)
			if err != nil {
				t.Fatal(err)
			}
			want, wantOK := goAge(t, r.birth, r.death, today)

			if _, err := db.Exec(`DELETE FROM p`); err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec(`INSERT INTO p (birth, death) VALUES (?, ?)`, r.birth, r.death); err != nil {
				t.Fatal(err)
			}
			expr, args := ageExpr("p.birth", "p.death", today)
			var got sql.NullInt64
			if err := db.QueryRow(`SELECT `+expr+` FROM p`, args...).Scan(&got); err != nil {
				t.Fatalf("%v\n%s", err, expr)
			}

			switch {
			case got.Valid != wantOK:
				t.Errorf("SQL age %v (valid %v), Go age %q (row %v)", got.Int64, got.Valid, want, wantOK)
			case wantOK && strconv.FormatInt(got.Int64, 10) != want:
				t.Errorf("SQL age %d, Go age %s", got.Int64, want)
			}
		})
	}
}

// goAge is what the person page shows: the age or age_at_death row resolver.Derive
// emits for these inputs at today, or ok=false when it emits neither.
func goAge(t *testing.T, birth, death *string, today time.Time) (string, bool) {
	t.Helper()
	var in []resolver.ResolvedField
	if birth != nil {
		in = append(in, resolver.ResolvedField{Canonical: "birthdate", Values: []string{*birth}})
	}
	if death != nil {
		in = append(in, resolver.ResolvedField{Canonical: "deathdate", Values: []string{*death}})
	}
	var value string
	found := 0
	for _, f := range resolver.Derive(in, today) {
		if f.Canonical == "age" || f.Canonical == "age_at_death" {
			value = f.Values[0]
			found++
		}
	}
	if found > 1 {
		t.Fatalf("Derive emitted both age and age_at_death")
	}
	return value, found == 1
}

// G3, the half that needs no index: the SQL reads no clock of its own, so today
// arrives only as bound arguments.
func TestAgeExprReadsNoClock(t *testing.T) {
	expr, args := ageExpr("p.birth", "p.death", time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC))
	for _, banned := range []string{"'now'", "date(", "CURRENT_", "julianday(", "strftime("} {
		if strings.Contains(strings.ToLower(expr), strings.ToLower(banned)) {
			t.Errorf("age SQL contains %s:\n%s", banned, expr)
		}
	}
	if n := strings.Count(expr, "?"); n != len(args) {
		t.Errorf("%d placeholders, %d args", n, len(args))
	}
}
