package api_test

import (
	"context"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"

	"holodex/internal/repo"
)

// F101 (HOLODEX-710): the People list filtered by one attribute value. The SEC numbers are
// security-perimeter.md's; testing-strategy §69.

var bothReaders = []struct{ name, token string }{{"visitor", ""}, {"owner", "s3cret"}}

func attrQuery(key, value string) string {
	return "attr=" + url.QueryEscape(key) + "&value=" + url.QueryEscape(value)
}

// peopleList GETs /people?query, and returns the status, the body and the names in order.
func (e *rvEnv) peopleList(t *testing.T, token, query string) (int, map[string]any, []string) {
	t.Helper()
	code, body := getJSONTok(t, e.srv.URL+"/api/v1/people?"+query, token)
	names := []string{}
	items, _ := body["items"].([]any)
	for _, it := range items {
		names = append(names, it.(map[string]any)["name"].(string))
	}
	return code, body, names
}

// wantPeople checks that the owner and a visitor both get exactly these people and total.
func (e *rvEnv) wantPeople(t *testing.T, when, query string, want ...string) {
	t.Helper()
	for _, reader := range bothReaders {
		code, body, got := e.peopleList(t, reader.token, query)
		if code != http.StatusOK || !slices.Equal(got, want) && len(got)+len(want) > 0 || body["total"] != float64(len(want)) {
			t.Errorf("%s: %s %s = %d %v (total %v), want %v", when, reader.name, query, code, got, body["total"], want)
		}
	}
}

// filterable is the values person pid's page marks as filterable, by field.
func (e *rvEnv) filterable(t *testing.T, pid int64, token string) map[string][]string {
	t.Helper()
	code, body := getJSONTok(t, e.srv.URL+"/api/v1/people/"+itoa(pid), token)
	if code != http.StatusOK {
		t.Fatalf("person %d: %d %v", pid, code, body)
	}
	out := map[string][]string{}
	for _, r := range body["resolved"].([]any) {
		f := r.(map[string]any)
		if values, ok := f["filterable"].([]any); ok {
			for _, v := range values {
				out[f["canonical"].(string)] = append(out[f["canonical"].(string)], v.(string))
			}
		}
	}
	return out
}

func (e *rvEnv) exec(t *testing.T, q string, args ...any) {
	t.Helper()
	if _, err := e.db.Exec(q, args...); err != nil {
		t.Fatalf("%s: %v", q, err)
	}
}

// hint declares how a provider wants one of its fields shown.
func (e *rvEnv) hint(t *testing.T, provider, key, label, render string) {
	t.Helper()
	e.exec(t, `INSERT INTO provider_field_hints (provider, field_key, label, render, updated_at)
		VALUES (?, ?, ?, ?, '2026-01-01T00:00:00Z')`, provider, key, label, render)
}

// P0-2: the whole value, ignoring case and spacing, whatever its source, promoted or not.
func TestPeopleAttr_MatchesTheWholeValue(t *testing.T) {
	e := newTMEnv(t)
	ctx := context.Background()
	e.from(t, "Ann", "British")
	e.from(t, "Bo", "  british ")
	e.from(t, "Cy", "British Indian")
	custom := e.from(t, "Di", "French")
	other := e.from(t, "Ed", "")
	e.from(t, "Flo", "")
	if err := e.repo.SetDecision(ctx, "person", custom, "nationality", "manual", "BRITISH"); err != nil {
		t.Fatal(err)
	}
	e.enrich(t, "person", other, "provider-2", map[string][]string{"nationality": {"British"}})

	british := []string{"Ann", "Bo", "Di", "Ed"}
	e.wantPeople(t, "as shown", attrQuery("nationality", "British"), british...)
	e.wantPeople(t, "case and spaces", attrQuery(" NATIONALITY ", " bRITISH  "), british...)
	e.wantPeople(t, "two words", attrQuery("nationality", "british   indian"), "Cy")
	e.wantPeople(t, "part of a value", attrQuery("nationality", "Brit"))
	e.wantPeople(t, "wildcards are text", attrQuery("nationality", "Brit%"))
	e.wantPeople(t, "a losing value", attrQuery("nationality", "French"))

	// Never promoted: one short text, one several values, one value with commas in it.
	ann, bo := personByName(t, e.repo, "Ann"), personByName(t, e.repo, "Bo")
	e.hint(t, "provider-1", "skills", "Skills", "chips")
	e.enrich(t, "person", ann, "provider-1", map[string][]string{
		"nationality": {"British"}, "skills": {"Juggling", "Piano"}, "hometown": {"London, England, United Kingdom"}})
	e.enrich(t, "person", bo, "provider-1", map[string][]string{"skills": {"piano"}, "hometown": {"London"}})
	e.wantPeople(t, "chips", attrQuery("skills", "Piano"), "Ann", "Bo")
	e.wantPeople(t, "one chip", attrQuery("skills", "Juggling"), "Ann")
	e.wantPeople(t, "commas", attrQuery("hometown", "London, England, United Kingdom"), "Ann")
}

// P0-1 and SEC-16: every value a page marks opens a list with that person in it, and the
// owner's page and a visitor's mark the same ones.
func TestPeopleAttr_PageMarksWhatTheListTakes(t *testing.T) {
	e := newTMEnv(t)
	ann := e.from(t, "Ann", "")
	e.hint(t, "provider-1", "skills", "Skills", "chips")
	e.hint(t, "provider-1", "story", "Story", "long_text")
	e.hint(t, "provider-1", "homepage_two", "Page", "url")
	long := strings.Repeat("é", 501) // 1,002 bytes
	fits := strings.Repeat("é", 500)
	e.enrich(t, "person", ann, "provider-1", map[string][]string{
		"nationality": {"British"}, "bio": {"A long story"}, "birthdate": {"1990-06-15"}, "website": {"https://example.test"},
		"skills":       {"Juggling", "https://example.test/x", "2020-01-02", "1999", long, fits},
		"story":        {"Once"},
		"homepage_two": {"example.test"},
		"container":    {"mkv"}, // a file fact's name: hidden from visitors wherever it comes from
		"_secret":      {"x"},
	})
	want := map[string][]string{"nationality": {"British"}, "skills": {"Juggling", "1999", fits}}
	for _, reader := range bothReaders {
		got := e.filterable(t, ann, reader.token)
		if len(got) != len(want) || !slices.Equal(got["nationality"], want["nationality"]) || !slices.Equal(got["skills"], want["skills"]) {
			t.Errorf("%s: filterable = %.200v, want %.200v", reader.name, got, want)
		}
	}
	for key, values := range want {
		for _, v := range values {
			e.wantPeople(t, "a marked value", attrQuery(key, v), "Ann")
		}
	}
}

// SEC-16: a refusal is one answer, for every reader, whether or not the library has the
// field; a usable key nobody has is an empty list.
func TestPeopleAttr_RefusalsSayNothing(t *testing.T) {
	bare, full := newTMEnv(t), newTMEnv(t)
	ann := full.from(t, "Ann", "British")
	full.enrich(t, "person", ann, "provider-1", map[string][]string{
		"nationality": {"British"}, "bio": {"x"}, "birthdate": {"1990-06-15"}, "website": {"https://example.test"},
		"container": {"x"}, "_secret": {"x"}, "tagline": {"x"}})
	bare.from(t, "Bo", "")

	refused := []string{
		attrQuery("name", "Ann"), attrQuery("Name ", "Ann"), attrQuery("_secret", "x"), attrQuery("bio", "x"),
		attrQuery("birthdate", "1990"), attrQuery("deathdate", "x"), attrQuery("website", "x"), attrQuery("age", "36"),
		attrQuery("age_at_death", "36"), attrQuery("title", "x"), attrQuery("director", "x"), attrQuery("tagline", "x"),
		attrQuery("container", "x"), attrQuery(" File_Path", "x"), attrQuery("video_codec", "x"),
		attrQuery("audio_codec", "x"), attrQuery("bitrate_kbps", "x"),
		attrQuery("", "x"), attrQuery("  ", "x"), attrQuery("nationality", ""), attrQuery("nationality", " \t "),
		attrQuery("nationality", "https://example.test"), attrQuery("nationality", "  HTTP://example.test"),
		attrQuery("nationality", "1990-06-15"), attrQuery("nationality", " 1990-06-15 "),
		attrQuery("nationality", strings.Repeat("x", 1001)),
		"attr=nationality", "value=British", "attr=", "value=", "attr=&value=",
		"attr=nationality&attr=hometown&value=x", "attr=nationality&value=x&value=y",
	}
	_, answer := full.call(t, "", http.MethodGet, "/people?"+refused[0], nil)
	for _, q := range refused {
		for _, reader := range bothReaders {
			for library, e := range map[string]*tmEnv{"has it": full, "hasn't": bare} {
				if code, raw := e.call(t, reader.token, http.MethodGet, "/people?"+q, nil); code != http.StatusBadRequest || raw != answer {
					t.Errorf("%s, library %s: %.60s = %d %.100s, want 400 %s", reader.name, library, q, code, raw, answer)
				}
			}
		}
	}
	for _, q := range []string{attrQuery("nationality", "Martian"), attrQuery("no_such_field", "x"), attrQuery("nationality", strings.Repeat("x", 1000))} {
		full.wantPeople(t, "nobody has it", q)
		_, a := full.call(t, "", http.MethodGet, "/people?"+q, nil)
		_, b := bare.call(t, "", http.MethodGet, "/people?"+q, nil)
		if a != b || strings.Contains(a, "attr_label") {
			t.Errorf("%.60s: the empty lists differ or carry a label: %s and %s", q, a, b)
		}
	}
}

// SEC-17: a value that lost, was replaced or was removed finds nobody, from the next read,
// a visitor's included.
func TestPeopleAttr_OnlyValuesShownNow(t *testing.T) {
	e := newTMEnv(t)
	ctx := context.Background()
	ann := e.from(t, "Ann", "British")
	british, french := attrQuery("nationality", "British"), attrQuery("nationality", "French")
	step := func(name string, write error, wantBritish, wantFrench []string) {
		t.Helper()
		if write != nil {
			t.Fatal(name, write)
		}
		// The visitor goes first in wantPeople, so it is the visitor's read that drains.
		e.wantPeople(t, name, british, wantBritish...)
		e.wantPeople(t, name, french, wantFrench...)
	}
	them, nobody := []string{"Ann"}, []string{}
	step("provider's value", nil, them, nobody)
	step("replaced", e.repo.SetDecision(ctx, "person", ann, "nationality", "manual", "French"), nobody, them)
	_, err := e.repo.ClearDecision(ctx, "person", ann, "nationality")
	step("put back", err, them, nobody)
	e.enrich(t, "person", ann, "provider-2", map[string][]string{"nationality": {"French"}})
	step("another source's losing value", nil, them, nobody)
	step("the other source chosen", e.repo.SetDecision(ctx, "person", ann, "nationality", "provider:provider-2", ""), nobody, them)

	// A chip removed from a promoted field.
	e.enrich(t, "person", ann, "provider-1", map[string][]string{"skills": {"Juggling", "Piano"}})
	e.ok(t, http.MethodPut, "/admin/field-promotions/person/skills", map[string]any{"label": "Skills", "render": "chips"})
	e.wantPeople(t, "before the removal", attrQuery("skills", "Piano"), "Ann")
	e.ok(t, http.MethodPost, "/people/"+itoa(ann)+"/curation", map[string]any{"field": "skills", "action": "suppress", "value": "Piano"})
	e.wantPeople(t, "removed", attrQuery("skills", "Piano"))
	e.wantPeople(t, "its neighbour", attrQuery("skills", "Juggling"), "Ann")
}

// SEC-17: people the list hides add nothing to the rows, the total or the letters.
func TestPeopleAttr_HiddenPeopleStayHidden(t *testing.T) {
	e := newTMEnv(t)
	for _, name := range []string{"Ann", "Bo", "Cy"} {
		e.from(t, name, "British")
	}
	q := attrQuery("nationality", "British")
	e.wantPeople(t, "all listed", q, "Ann", "Bo", "Cy")
	// Trashed and missing after the drain, so their rows are still in the index.
	e.exec(t, `UPDATE videos SET deleted_at = '2026-01-01T00:00:00Z' WHERE file_path = '/m/Bo.mkv'`)
	e.exec(t, `UPDATE videos SET active = 0 WHERE file_path = '/m/Cy.mkv'`)
	e.wantPeople(t, "hidden", q, "Ann")
	for _, reader := range bothReaders {
		_, body, _ := e.peopleList(t, reader.token, q+"&letters=1")
		if letters := body["letters"].(map[string]any); len(letters) != 1 || letters["A"] != float64(0) {
			t.Errorf("%s: letters = %v, want A alone", reader.name, letters)
		}
		for _, it := range body["items"].([]any) {
			if _, has := it.(map[string]any)["enriched"]; has != (reader.token != "") {
				t.Errorf("%s: a row's owner key present = %v (SEC-15)", reader.name, has)
			}
		}
	}
	e.exec(t, `UPDATE videos SET active = 0 WHERE file_path = '/m/Ann.mkv'`)
	if _, body, names := e.peopleList(t, "", q); len(names) != 0 || body["attr_label"] != nil {
		t.Errorf("only hidden people have it: %v, label %v; want neither", names, body["attr_label"])
	}
}

// P0-3: it narrows with everything else the list takes.
func TestPeopleAttr_WithTheOtherFilters(t *testing.T) {
	e := newTMEnv(t)
	ann, bo := e.from(t, "Ann", "British"), e.from(t, "Bo", "British")
	cy := e.from(t, "Cy", "French")
	for _, id := range []int64{ann, cy} {
		e.tag(t, id, "comedian")
	}
	e.enrich(t, "person", bo, "provider-1", map[string][]string{"nationality": {"British"}, "birthdate": {"1990-06-15"}})
	q := attrQuery("nationality", "British")
	e.wantPeople(t, "with a search", q+"&q=an", "Ann")
	e.wantPeople(t, "with a tag query", q+"&expr=tag:comedian", "Ann")
	e.wantPeople(t, "with a negated tag query", q+"&expr=-tag:comedian", "Bo")
	e.wantPeople(t, "sorted by count", q+"&sort=count", "Ann", "Bo")
	if _, body, names := e.peopleList(t, "", q+"&limit=1&offset=1"); !slices.Equal(names, []string{"Bo"}) || body["total"] != float64(2) {
		t.Errorf("page two = %v of %v", names, body["total"])
	}
	if _, _, names := e.peopleList(t, "s3cret", q+"&has=birthdate"); !slices.Equal(names, []string{"Bo"}) {
		t.Errorf("with the owner's filter = %v, want Bo", names)
	}
}

// SEC-20: an owner-only input refuses a visitor's whole request, whatever is beside it.
func TestPeopleAttr_OwnerOnlyInputsRefuseTheRequest(t *testing.T) {
	e := newTMEnv(t)
	e.from(t, "Ann", "British")
	for _, owner := range []string{"link=linked", "has=nationality", "missing=nationality", "missing_facet=bio", "sort=" + repo.SortEnrichedDesc} {
		_, alone := e.call(t, "", http.MethodGet, "/people?"+owner, nil)
		for _, beside := range []string{attrQuery("nationality", "British"), attrQuery("bio", "x"), "expr=tag:x", "attr=nationality"} {
			code, raw := e.call(t, "", http.MethodGet, "/people?"+owner+"&"+beside, nil)
			if code != http.StatusUnauthorized || raw != alone {
				t.Errorf("%s with %s = %d %s, want 401 as alone", owner, beside, code, raw)
			}
		}
	}
}

// SEC-17: while anyone may be out of date the answer is the same 503 for everybody. A video
// that can't be scored doesn't hold it up.
func TestPeopleAttr_UnavailableWhileOutOfDate(t *testing.T) {
	e := newTMEnv(t)
	ann := e.from(t, "Ann", "British")
	e.from(t, "Bo", "French")
	british := attrQuery("nationality", "British")
	e.wantPeople(t, "current", british, "Ann")

	unavailable := func(when string) {
		t.Helper()
		answers := map[string]bool{}
		for _, reader := range bothReaders {
			for _, q := range []string{british, attrQuery("nationality", "Martian"), british + "&q=bo"} {
				code, raw := e.call(t, reader.token, http.MethodGet, "/people?"+q, nil)
				answers[raw] = true
				if code != http.StatusServiceUnavailable {
					t.Errorf("%s: %s %s = %d %s, want 503", when, reader.name, q, code, raw)
				}
			}
		}
		if len(answers) != 1 {
			t.Errorf("%s: the answers differ: %v", when, answers)
		}
		if code, _, names := e.peopleList(t, "", ""); code != http.StatusOK || len(names) != 2 {
			t.Errorf("%s: the plain list = %d %v, want it to open", when, code, names)
		}
	}
	if err := e.repo.SetDecision(context.Background(), "person", ann, "nationality", "manual", "French"); err != nil {
		t.Fatal(err)
	}
	e.h.SetBootDrain(true)
	unavailable("the boot re-score is running")
	e.h.SetBootDrain(false)

	e.exec(t, `CREATE TRIGGER stuck BEFORE DELETE ON completeness_dirty WHEN OLD.entity_type = 'person'
		BEGIN SELECT RAISE(ABORT, 'stuck'); END`)
	unavailable("the drain fails")
	e.exec(t, `DROP TRIGGER stuck`)
	e.wantPeople(t, "recovered", british)

	// The boot re-score has reached every person: nothing to wait for.
	e.h.SetBootDrain(true)
	e.wantPeople(t, "people done, videos not", attrQuery("nationality", "French"), "Ann", "Bo")
	e.h.SetBootDrain(false)

	e.exec(t, `CREATE TRIGGER stuck BEFORE DELETE ON completeness_dirty WHEN OLD.entity_type = 'video'
		BEGIN SELECT RAISE(ABORT, 'stuck'); END`)
	e.video(t, "/m/new.mkv")
	e.from(t, "Di", "British")
	e.wantPeople(t, "a stuck video", british, "Di")
}

// SEC-19: the label is the one the lowest matching listed person's page shows.
func TestPeopleAttr_LabelIsOneAPageShows(t *testing.T) {
	e := newTMEnv(t)
	label := func(token, q string) any {
		t.Helper()
		code, body, _ := e.peopleList(t, token, q)
		if code != http.StatusOK {
			t.Fatalf("%s = %d %v", q, code, body)
		}
		return body["attr_label"]
	}
	zed, ann := e.from(t, "Zed", "British"), e.from(t, "Ann", "British")
	e.hint(t, "provider-1", "hometown", "From", "text")
	e.hint(t, "provider-2", "hometown", "Grew up in", "text")
	e.enrich(t, "person", zed, "provider-2", map[string][]string{"hometown": {"York"}})
	e.enrich(t, "person", ann, "provider-1", map[string][]string{"nationality": {"British"}, "hometown": {"York"}})
	york := attrQuery("hometown", "york")
	for _, reader := range bothReaders {
		if got := label(reader.token, attrQuery("nationality", "British")); got != "Nationality" {
			t.Errorf("%s: label = %v, want Nationality", reader.name, got)
		}
		// Zed has the lower id. A search that hides Zed, or everyone, doesn't change it.
		for _, more := range []string{"", "&q=ann", "&q=nobody", "&limit=1&offset=1", "&sort=count"} {
			if got := label(reader.token, york+more); got != "Grew up in" {
				t.Errorf("%s: label%s = %v, want Zed's", reader.name, more, got)
			}
		}
		// Declared by a provider, but on nobody's page with this value.
		if got := label(reader.token, attrQuery("hometown", "Leeds")); got != nil {
			t.Errorf("%s: a label for a value nobody has: %v", reader.name, got)
		}
	}
	e.exec(t, `UPDATE videos SET deleted_at = '2026-01-01T00:00:00Z' WHERE file_path = '/m/Zed.mkv'`)
	if got := label("", york); got != "From" {
		t.Errorf("Zed is hidden: label = %v, want Ann's", got)
	}
	if got := label("", ""); got != nil {
		t.Errorf("an unfiltered list has a label: %v", got)
	}
}
