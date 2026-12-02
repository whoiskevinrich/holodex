package repo

import (
	"fmt"
	"strings"
	"time"
)

// AgeInputs are the Person fields ageExpr reads, which the person index stores even when
// they aren't otherwise queryable.
var AgeInputs = []string{"birthdate", "deathdate"}

// ageExpr compiles the computed Person field `age` to SQL over its stored inputs
// (field-resolution.md, "computed fields are rewritten to SQL over their inputs"). birth
// and death are SQL expressions yielding the person's winning birthdate and deathdate
// text (or NULL); pass plain column references (a join onto the person index), since
// each is repeated throughout the expression. The result is whole years from birthdate to deathdate, or to today
// when there is no valid deathdate, and NULL wherever resolver.Derive gives no age row:
// a birthdate that isn't a valid YYYY-MM-DD, or an end before the birth.
//
// Today comes from now, the handler's clock seam, bound as two arguments (its year and
// its month*100+day in now's own location, as wholeYearsBetween reads them). The SQL
// never reads SQLite's clock, and validates dates by arithmetic rather than date(), so
// it accepts exactly what the resolver's parseDate accepts. TestAgeExprParity (G1)
// holds the two together.
func ageExpr(birth, death string, now time.Time) (string, []any) {
	b, d := trimSQL(birth), trimSQL(death)
	endYear := fmt.Sprintf("CASE WHEN %s THEN %s ELSE ? END", validDateSQL(d), yearSQL(d))
	endMD := fmt.Sprintf("CASE WHEN %s THEN %s ELSE ? END", validDateSQL(d), monthDaySQL(d))
	age := fmt.Sprintf("(%s) - %s - ((%s) < %s)", endYear, yearSQL(b), endMD, monthDaySQL(b))
	sql := fmt.Sprintf("(CASE WHEN %s THEN NULLIF(max(%s, -1), -1) END)", validDateSQL(b), age)
	return sql, []any{int64(now.Year()), int64(int(now.Month())*100 + now.Day())}
}

// trimSQL strips the same characters as Go's strings.TrimSpace (every Unicode White_Space
// code point), as parseDate trims before parsing.
func trimSQL(x string) string {
	return "trim(" + x + ", char(9,10,11,12,13,32,133,160,5760,8192,8193,8194,8195,8196,8197,8198,8199,8200,8201,8202,8232,8233,8239,8287,12288))"
}

func yearSQL(x string) string  { return "CAST(substr(" + x + ",1,4) AS INTEGER)" }
func monthSQL(x string) string { return "CAST(substr(" + x + ",6,2) AS INTEGER)" }
func daySQL(x string) string   { return "CAST(substr(" + x + ",9,2) AS INTEGER)" }

// monthDaySQL is month*100+day, so "end before the birthday this year" is one compare.
func monthDaySQL(x string) string { return "(" + monthSQL(x) + "*100 + " + daySQL(x) + ")" }

// validDateSQL is true when x is a real calendar date written YYYY-MM-DD, the layout
// time.Parse("2006-01-02") accepts: four, two and two digits, a month of 1–12 and a day
// within that month, with Feb 29 only in a Gregorian leap year.
func validDateSQL(x string) string {
	y := yearSQL(x)
	leap := fmt.Sprintf("((%[1]s %% 4 = 0 AND %[1]s %% 100 <> 0) OR %[1]s %% 400 = 0)", y)
	days := fmt.Sprintf("CASE %s WHEN 2 THEN 28 + %s WHEN 4 THEN 30 WHEN 6 THEN 30 WHEN 9 THEN 30 WHEN 11 THEN 30 ELSE 31 END", monthSQL(x), leap)
	return strings.Join([]string{
		"(" + x + " GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]'",
		monthSQL(x) + " BETWEEN 1 AND 12",
		daySQL(x) + " BETWEEN 1 AND " + days + ")",
	}, " AND ")
}
