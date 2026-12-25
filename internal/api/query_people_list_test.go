package api_test

import (
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"

	"holodex/internal/query"
)

// F87 P0-16 (testing-strategy §57): GET /people?expr=, the owner's tag query on the People
// list, over newPersonTagFixture's people: P One stand-up (a child of comedian), P Older
// comedian, P Three musician.

// people GETs the People list for expr plus more parameters, and returns the names in order.
func (f *personTagFixture) people(t *testing.T, expr, more string) []string {
	t.Helper()
	code, body := getJSONTok(t, f.peopleURL(expr)+more, "s3cret")
	if code != http.StatusOK {
		t.Fatalf("people %s%s = %d %v", expr, more, code, body)
	}
	names := []string{}
	for _, it := range body["items"].([]any) {
		names = append(names, it.(map[string]any)["name"].(string))
	}
	if total := int(body["total"].(float64)); !strings.Contains(more, "limit=") && total != len(names) {
		t.Errorf("people %s%s: total %d for %v", expr, more, total, names)
	}
	return names
}

func (f *personTagFixture) peopleURL(expr string) string {
	return f.e.srv.URL + "/api/v1/people?expr=" + url.QueryEscape(expr)
}

func TestPeopleListTagQuery(t *testing.T) {
	f := newPersonTagFixture(t)
	f.tagPeople(t)
	f.tagPerson(t, "P Three", "comedian") // two Tags on one person
	for expr, want := range map[string][]string{
		`tag:comedian`:                               {"P Older", "P One", "P Three"}, // P One by a child Tag
		`tag:` + itoa(f.tag["comedian"]):             {"P Older", "P One", "P Three"},
		`tag:"Funny Person"`:                         {"P Older", "P One", "P Three"}, // the alias
		`TAG:stand-up`:                               {"P One"},
		`tag:comedian tag:musician`:                  {"P Three"},
		`tag:stand-up OR tag:musician`:               {"P One", "P Three"},
		`tag:comedian -tag:musician`:                 {"P Older", "P One"},
		`-tag:comedian`:                              {"P Five", "P Four", "P Six", "P Young"},
		`tag:comedian -(tag:musician OR tag:*up)`:    {"P Older"},
		`tag:come*`:                                  {"P Older", "P One", "P Three"},
		`tag:zzz*`:                                   {},
		`tag:comet`:                                  {},
		`NOT (tag:comedian AND tag:musician) tag:c*`: {"P Older", "P One"},
	} {
		if got := f.people(t, expr, ""); !slices.Equal(got, want) {
			t.Errorf("%s = %v, want %v", expr, got, want)
		}
	}
}

// Whatever the conditions, the list holds exactly the people `person:( … )` matches. Each
// person gets a video of their own, so a matching video names the person who met the bracket.
func TestPeopleListAgreesWithPersonBracket(t *testing.T) {
	f := newPersonTagFixture(t)
	f.tagPeople(t)
	f.tagPerson(t, "P Three", "comedian")
	solo := map[int64]string{}
	for _, name := range []string{"P One", "P Three", "P Four", "P Five", "P Six", "P Young", "P Older"} {
		v := f.e.video(t, "/m/solo "+name+".mkv")
		if _, err := f.e.db.Exec(`INSERT INTO video_people (video_id, person_id, role) VALUES (?, ?, 'actor')`, v, personByName(t, f.e.repo, name)); err != nil {
			t.Fatal(err)
		}
		solo[v] = name
	}
	for _, expr := range []string{
		`tag:comedian`, `tag:stand-up`, `-tag:comedian`, `tag:comedian tag:musician`, `tag:stand-up OR tag:musician`,
		`(tag:comedian -tag:stand-up) OR -tag:c*`, `tag:"funny person"`, `tag:*up`, `tag:zzz*`, `-(tag:comedian OR tag:musician)`,
	} {
		want := []string{}
		for _, v := range f.e.ids(t, `person:(`+expr+`)`, "s3cret") {
			if name, ok := solo[v]; ok {
				want = append(want, name)
			}
		}
		slices.Sort(want)
		if got := f.people(t, expr, ""); !slices.Equal(got, want) {
			t.Errorf("%s: the list has %v, person:( … ) matches %v", expr, got, want)
		}
	}
}

// A person the list hides (no active video) stays hidden, whether they have the Tag or not.
func TestPeopleListTagQueryKeepsHiddenPeopleHidden(t *testing.T) {
	f := newPersonTagFixture(t)
	f.tagPeople(t)
	f.tagPerson(t, "P Four", "comedian")
	if got := f.people(t, `tag:comedian`, ""); !slices.Contains(got, "P Four") {
		t.Fatalf("P Four isn't listed to begin with: %v", got)
	}
	if _, err := f.e.db.Exec(`UPDATE videos SET deleted_at = '2026-01-01T00:00:00Z' WHERE id = ?`, f.v3); err != nil {
		t.Fatal(err)
	}
	for _, expr := range []string{`tag:comedian`, `-tag:musician`} {
		if got := f.people(t, expr, ""); slices.Contains(got, "P Four") {
			t.Errorf("%s lists a hidden person: %v", expr, got)
		}
	}
}

// The query narrows together with the Filters, a name search, the sort, paging and the A–Z
// index, an OR in it included.
func TestPeopleListTagQueryWithFiltersAndSort(t *testing.T) {
	f := newPersonTagFixture(t)
	f.tagPeople(t)
	f.tagPerson(t, "P Four", "comedian") // the one person with no birthdate
	const expr = `tag:comedian OR tag:musician`
	for more, want := range map[string][]string{
		"":                             {"P Four", "P Older", "P One", "P Three"},
		"&missing=birthdate":           {"P Four"},
		"&has=birthdate":               {"P Older", "P One", "P Three"},
		"&q=three":                     {"P Three"},
		"&sort=count":                  {"P One", "P Three", "P Four", "P Older"},
		"&sort=count&limit=2&offset=1": {"P Three", "P Four"},
		"&has=birthdate&sort=count":    {"P One", "P Three", "P Older"},
	} {
		if got := f.people(t, expr, more); !slices.Equal(got, want) {
			t.Errorf("%s%s = %v, want %v", expr, more, got, want)
		}
	}
	_, body := getJSONTok(t, f.peopleURL(`tag:musician`)+"&letters=1", "s3cret")
	if letters, _ := body["letters"].(map[string]any); len(letters) != 1 || letters["P"] != float64(0) {
		t.Errorf("letters = %v, want the filtered list's", body["letters"])
	}
}

// Only `tag` conditions are taken, each refusal pointing at the part at fault.
func TestPeopleListTakesOnlyTagConditions(t *testing.T) {
	f := newPersonTagFixture(t)
	f.tagPeople(t)
	for expr, code := range map[string]string{
		`tag:comedian duration:<2m`:   query.CodeUnknownField,
		`studio:Acme`:                 query.CodeUnknownField,
		`age:<40`:                     query.CodeUnknownField,
		`name:one`:                    query.CodeUnknownField,
		`matched:any`:                 query.CodeUnknownField,
		`tag:comedian funny`:          query.CodeUnknownField,
		`person:(tag:comedian)`:       query.CodeUnknownField,
		`tag:comedian OR person:"x"`:  query.CodeUnknownField,
		`tag:`:                        query.CodeBadValue,
		`(tag:comedian`:               query.CodeSyntax,
		` `:                           query.CodeEmpty,
		`tag:99999`:                   query.CodeUnknownName, // a deleted Tag
		strings.Repeat("tag:a ", 65):  query.CodeTooMany,
		strings.Repeat("tag:a ", 200): query.CodeTooLong,
	} {
		status, body := getJSONTok(t, f.peopleURL(expr), "s3cret")
		qe, _ := body["query_error"].(map[string]any)
		if status != http.StatusBadRequest || qe["code"] != code {
			t.Errorf("%.40q = %d %v, want 400 %s", expr, status, body, code)
		}
	}
	_, body := getJSONTok(t, f.peopleURL(`tag:comedian duration:<2m`), "s3cret")
	if qe := body["query_error"].(map[string]any); qe["start"] != float64(13) || qe["end"] != float64(25) {
		t.Errorf("points at %v..%v, want the duration condition", qe["start"], qe["end"])
	}
}

// A visitor is refused before the query is read: a broken one answers exactly as a good one,
// so nothing about it reaches them. The list without it still opens.
func TestPeopleListTagQueryIsOwnerOnly(t *testing.T) {
	f := newPersonTagFixture(t)
	f.tagPeople(t)
	for _, expr := range []string{`tag:comedian`, `tag:nobody-has-this`, `((`, ` `, `duration:<2m`, strings.Repeat("x", 2000)} {
		code, body := getJSONTok(t, f.peopleURL(expr), "")
		if code != http.StatusUnauthorized || body["query_error"] != nil || body["items"] != nil {
			t.Errorf("visitor %.20q = %d %v, want a bare 401", expr, code, body)
		}
	}
	if code, body := getJSONTok(t, f.e.srv.URL+"/api/v1/people", ""); code != http.StatusOK || body["total"] != float64(7) {
		t.Errorf("visitor list = %d %v, want all seven people", code, body["total"])
	}
}

// The parse the page draws its chips from reads the query as the list does: `tag` alone,
// each condition carrying the owner key, fixes from Tags people have, a visitor refused. The
// default parse is unchanged.
func TestPeopleListParse(t *testing.T) {
	f := newPersonTagFixture(t)
	f.tagPeople(t)
	parse := func(expr, more, token string) (int, map[string]any) {
		t.Helper()
		return getJSONTok(t, f.e.srv.URL+"/api/v1/query/parse?expr="+url.QueryEscape(expr)+more, token)
	}
	code, body := parse(`tag:"funny person"`, "&list=people", "s3cret")
	tree, _ := body["tree"].(map[string]any)
	if code != http.StatusOK || body["canonical"] != "tag:"+itoa(f.tag["comedian"]) || tree["label"] != "comedian" || tree["owner_only"] != true {
		t.Errorf("people parse = %d %v", code, body)
	}
	if code, body = parse(`tag:comedian`, "", ""); code != http.StatusOK || body["tree"].(map[string]any)["owner_only"] != nil {
		t.Errorf("a video query's tag = %d %v, want it open with no key", code, body)
	}
	code, body = parse(`tag:come`, "&list=people", "s3cret")
	qe, _ := body["query_error"].(map[string]any)
	if got, _ := qe["suggestions"].([]any); code != http.StatusBadRequest || len(got) != 1 || got[0] != "comedian" {
		t.Errorf("fixes for tag:come = %d %v, want comedian alone (nobody has comet)", code, qe)
	}
	code, body = parse(`tag:comedian`, "&list=people", "")
	if qe, _ = body["query_error"].(map[string]any); code != http.StatusUnauthorized || qe["code"] != query.CodeOwnerOnly {
		t.Errorf("visitor people parse = %d %v, want 401 owner_only", code, body)
	}
}
