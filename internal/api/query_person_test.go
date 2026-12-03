package api_test

import (
	"context"
	"net/http"
	"net/url"
	"slices"
	"testing"
	"time"

	"holodex/internal/repo"
)

// F87 P0-11 (testing-strategy §42.2, §42.5): `person:( … )` end to end, over the
// person index, at the fixture clock 2026-12-01.

type personFixture struct {
	e                              *rvEnv
	v1, v2, v3, v4, v5, v6, v7, v8 int64
}

func newPersonFixture(t *testing.T) *personFixture {
	t.Helper()
	e := newRVEnv(t)
	e.h.SetNow(func() time.Time { return time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC) })
	ctx := context.Background()
	f := &personFixture{e: e}
	credit := func(path string, links ...repo.PersonRoleName) int64 {
		t.Helper()
		v := e.video(t, path)
		if len(links) > 0 {
			if err := e.repo.ReconcileVideoPeople(ctx, v, links, nil); err != nil {
				t.Fatalf("credit %s: %v", path, err)
			}
		}
		return v
	}
	actor := func(name string) repo.PersonRoleName { return repo.PersonRoleName{Name: name, Role: "actor"} }
	f.v1 = credit("/m/v1.mkv", actor("P One"), actor("P Three"))
	f.v2 = credit("/m/v2.mkv", actor("P One"))
	f.v3 = credit("/m/v3.mkv", actor("P Four"))
	f.v4 = credit("/m/v4.mkv", repo.PersonRoleName{Name: "P One", Role: "director"}, actor("P Three"))
	f.v5 = credit("/m/v5.mkv")
	f.v6 = credit("/m/v6.mkv", actor("P Five"))
	f.v7 = credit("/m/v7.mkv", actor("P Six"))
	f.v8 = credit("/m/v8.mkv", actor("P Young"), actor("P Older"))

	born := map[string]map[string][]string{
		"P One":   {"birthdate": {"1990-06-15"}, "nationality": {"Iceland"}},  // 36
		"P Three": {"birthdate": {"1950-01-10"}, "deathdate": {"2010-01-09"}}, // 59 at death
		"P Five":  {"birthdate": {"1970"}},                                    // a year alone: no age
		"P Six":   {"birthdate": {"1970-05"}},                                 // no age
		"P Young": {"birthdate": {"2001-06-01"}},                              // 25
		"P Older": {"birthdate": {"1981-06-01"}},                              // 45
	}
	for name, fields := range born {
		pid, _, err := e.repo.PersonIDByName(ctx, name)
		if err != nil {
			t.Fatalf("lookup %s: %v", name, err)
		}
		if err := e.repo.UpsertEnrichment(ctx, "person", pid, "fake", "x", fields); err != nil {
			t.Fatal(err)
		}
	}
	return f
}

// R5: one bracket is one person; two brackets may be two people.
func TestPersonConditionOnePersonPerBracket(t *testing.T) {
	f := newPersonFixture(t)
	f.e.want(t, `person:(age:<30) person:(age:>60)`)
	f.e.want(t, `person:(age:>30 age:<40)`, f.v1, f.v2, f.v4)
	f.e.want(t, `person:(age:>20 age:<30) person:(age:>40 age:<50)`, f.v8)
	f.e.want(t, `person:(age:>40 age:<44)`) // 25 and 45 on one video, nobody in between
	f.e.want(t, `person:(age:59)`, f.v1, f.v4)
	f.e.want(t, `person:(age:59 nationality:iceland)`)
	f.e.want(t, `person:(age:59 OR nationality:iceland)`, f.v1, f.v2, f.v4)
	f.e.want(t, `person:(age:20..30)`, f.v8)
}

// R6: a person with no value never meets a condition, so the negation keeps them.
func TestPersonConditionUnknowns(t *testing.T) {
	f := newPersonFixture(t)
	f.e.want(t, `person:(age:<30)`, f.v8)
	f.e.want(t, `-person:(age:<30)`, f.v1, f.v2, f.v3, f.v4, f.v5, f.v6, f.v7)
	f.e.want(t, `person:(age:>0)`, f.v1, f.v2, f.v4, f.v8)
	f.e.want(t, `person:(-age:<30)`, f.v1, f.v2, f.v3, f.v4, f.v6, f.v7, f.v8)
	f.e.want(t, `person:(-nationality:iceland) -person:(nationality:iceland)`, f.v3, f.v6, f.v7, f.v8)
}

// R7: any credit counts; V4 matches through its director.
func TestPersonConditionAnyCredit(t *testing.T) {
	f := newPersonFixture(t)
	f.e.want(t, `person:(age:36)`, f.v1, f.v2, f.v4)
	f.e.want(t, `person:(nationality:iceland) person:(age:59)`, f.v1, f.v4)
}

// G3: the same query at two clocks a day apart, either side of P One's birthday.
func TestPersonConditionFollowsTheClock(t *testing.T) {
	f := newPersonFixture(t)
	f.e.h.SetNow(func() time.Time { return time.Date(2027, 6, 14, 12, 0, 0, 0, time.UTC) })
	f.e.want(t, `person:(age:37)`)
	f.e.h.SetNow(func() time.Time { return time.Date(2027, 6, 15, 12, 0, 0, 0, time.UTC) })
	f.e.want(t, `person:(age:37)`, f.v1, f.v2, f.v4)
}

// R4 and P0-8: a visitor's bracket drains the person index first and runs, while a query
// with no indexed condition leaves the dirty set alone.
func TestPersonConditionVisitorDrains(t *testing.T) {
	f := newPersonFixture(t)
	if n := f.e.dirtyPeople(t); n == 0 {
		t.Fatal("seed left no person dirty")
	}
	before := f.e.dirtyPeople(t)
	f.e.ids(t, `alien`, "")
	if got := f.e.dirtyPeople(t); got != before {
		t.Errorf("a plain visitor query drained people: %d, want %d", got, before)
	}
	if got := f.e.ids(t, `person:(age:>30 age:<40)`, ""); !slices.Equal(got, []int64{f.v1, f.v2, f.v4}) {
		t.Errorf("visitor person:(age:>30 age:<40) = %v", got)
	}
	if got := f.e.dirtyPeople(t); got != 0 {
		t.Errorf("a visitor bracket left %d people dirty", got)
	}
}

// R2's query-level half: each write shows in the very next bracket query, no drain called.
func TestPersonConditionStaleReadAfterWrite(t *testing.T) {
	f := newPersonFixture(t)
	ctx := context.Background()
	f.e.want(t, `person:(age:<30)`, f.v8)
	pid, _, err := f.e.repo.PersonIDByName(ctx, "P Four")
	if err != nil {
		t.Fatal(err)
	}
	steps := []struct {
		name  string
		write func() error
		expr  string
		want  []int64
	}{
		{"enrichment upsert", func() error {
			return f.e.repo.UpsertEnrichment(ctx, "person", pid, "fake", "x", map[string][]string{"birthdate": {"2006-01-01"}})
		}, `person:(age:<30)`, []int64{f.v3, f.v8}},
		{"custom value", func() error {
			return f.e.repo.SetDecision(ctx, "person", pid, "birthdate", "manual", "1940-01-01")
		}, `person:(age:>80)`, []int64{f.v3}},
		{"decision cleared", func() error {
			_, err := f.e.repo.ClearDecision(ctx, "person", pid, "birthdate")
			return err
		}, `person:(age:<30)`, []int64{f.v3, f.v8}},
		{"curation", func() error {
			return f.e.repo.SetCuration(ctx, "person", pid, "nationality", "Chile", "add")
		}, `person:(nationality:chile)`, []int64{f.v3}},
		{"credit added", func() error {
			return f.e.repo.ReconcileVideoPeople(ctx, f.v5, []repo.PersonRoleName{{Name: "P Four", Role: "actor"}}, nil)
		}, `person:(age:<30)`, []int64{f.v3, f.v5, f.v8}},
		{"enrichment deleted", func() error {
			_, err := f.e.repo.DeleteEnrichmentByProvider(ctx, "person", pid, "fake")
			return err
		}, `person:(age:<30)`, []int64{f.v8}},
	}
	for _, s := range steps {
		if err := s.write(); err != nil {
			t.Fatalf("%s: %v", s.name, err)
		}
		if got := f.e.ids(t, s.expr, "s3cret"); !slices.Equal(got, s.want) {
			t.Errorf("after %s: %s = %v, want %v", s.name, s.expr, got, s.want)
		}
	}
}

// Q2 over HTTP: a video field inside a bracket is refused by name, never run.
func TestPersonConditionRefusesVideoField(t *testing.T) {
	f := newPersonFixture(t)
	code, body := getJSONTok(t, f.e.srv.URL+"/api/v1/media/ids?expr="+url.QueryEscape(`person:(title:x)`), "s3cret")
	if code != http.StatusBadRequest {
		t.Fatalf("person:(title:x) = %d %v, want 400", code, body)
	}
	if e, _ := body["query_error"].(map[string]any); e == nil || e["field"] != "title" {
		t.Errorf("refusal %v doesn't name title", body)
	}
}
