package api_test

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"testing"

	"holodex/internal/repo"
)

// F87 P0-11 (testing-strategy §42.5): the person index holds each person's winning
// values, as the person page resolves them, and follows every write path.

func (e *rvEnv) person(t *testing.T, name string) int64 {
	t.Helper()
	ctx := context.Background()
	vid := e.video(t, "/m/"+strings.ReplaceAll(name, " ", "-")+".mkv")
	if err := e.repo.ReconcileVideoPeople(ctx, vid, []repo.PersonRoleName{{Name: name, Role: "actor"}}, nil); err != nil {
		t.Fatalf("link %s: %v", name, err)
	}
	id, _, err := e.repo.PersonIDByName(ctx, name)
	if err != nil {
		t.Fatalf("lookup %s: %v", name, err)
	}
	return id
}

// drainPeople runs the completeness drain through an owner read that triggers it, and
// checks it left no person dirty.
func (e *rvEnv) drainPeople(t *testing.T) {
	t.Helper()
	if code, body := getJSONTok(t, e.srv.URL+"/api/v1/people?sort="+repo.SortCompletenessDesc, "s3cret"); code != http.StatusOK {
		t.Fatalf("drain: %d %v", code, body)
	}
	if n := e.dirtyPeople(t); n != 0 {
		t.Fatalf("%d people still dirty after a drain", n)
	}
}

func (e *rvEnv) dirtyPeople(t *testing.T) (n int) {
	t.Helper()
	if err := e.db.QueryRow(`SELECT COUNT(*) FROM completeness_dirty WHERE entity_type = 'person'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// indexed is the person's index rows as "field=value", sorted.
func (e *rvEnv) indexed(t *testing.T, pid int64) []string {
	t.Helper()
	rows, err := e.db.Query(`SELECT field_key, value FROM person_resolved_values WHERE person_id = ?`, pid)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			t.Fatal(err)
		}
		out = append(out, k+"="+v)
	}
	slices.Sort(out)
	return out
}

// pageValues is what the person page resolves for the given fields, as "field=value".
func (e *rvEnv) pageValues(t *testing.T, pid int64, fields ...string) []string {
	t.Helper()
	code, body := getJSONTok(t, e.srv.URL+"/api/v1/people/"+itoa(pid), "s3cret")
	if code != http.StatusOK {
		t.Fatalf("person %d: %d %v", pid, code, body)
	}
	resolved, _ := body["resolved"].([]any)
	var out []string
	for _, r := range resolved {
		f, _ := r.(map[string]any)
		key, _ := f["canonical"].(string)
		if !slices.Contains(fields, key) {
			continue
		}
		values, _ := f["values"].([]any)
		for _, v := range values {
			if s, _ := v.(string); strings.TrimSpace(s) != "" {
				out = append(out, key+"="+s)
			}
		}
	}
	slices.Sort(out)
	return out
}

func (e *rvEnv) wantIndexed(t *testing.T, pid int64, want ...string) {
	t.Helper()
	slices.Sort(want)
	if got := e.indexed(t, pid); !slices.Equal(got, want) {
		t.Errorf("person %d indexed %v, want %v", pid, got, want)
	}
}

// R1: after a drain each person's rows equal the live resolver's winning values: the
// decided value, never a rejected one; no `_` key and no computed field; birthdate and
// deathdate present.
func TestPersonIndexEqualsResolver(t *testing.T) {
	e := newRVEnv(t)
	ctx := context.Background()
	living := e.person(t, "Ann Lee")
	dead := e.person(t, "Bo Ray")
	decided := e.person(t, "Cy Moss")
	bare := e.person(t, "Di Fox")

	enrich := func(pid int64, provider string, fields map[string][]string) {
		t.Helper()
		if err := e.repo.UpsertEnrichment(ctx, "person", pid, provider, "x", fields); err != nil {
			t.Fatal(err)
		}
	}
	enrich(living, "fake", map[string][]string{"birthdate": {"1990-06-15"}, "nationality": {"Iceland"}, "_internal": {"secret"}})
	enrich(dead, "fake", map[string][]string{"birthdate": {"1950-01-10"}, "deathdate": {"2010-01-09"}})
	enrich(decided, "fake", map[string][]string{"birthdate": {"1970-01-01"}})
	enrich(decided, "other", map[string][]string{"birthdate": {"1980-02-02"}})
	if err := e.repo.SetDecision(ctx, "person", decided, "birthdate", "provider:other", ""); err != nil {
		t.Fatal(err)
	}
	e.drainPeople(t)

	e.wantIndexed(t, living, "name=Ann Lee", "birthdate=1990-06-15", "nationality=Iceland")
	e.wantIndexed(t, dead, "name=Bo Ray", "birthdate=1950-01-10", "deathdate=2010-01-09")
	e.wantIndexed(t, decided, "name=Cy Moss", "birthdate=1980-02-02")
	e.wantIndexed(t, bare, "name=Di Fox")

	compared := []string{"name", "bio", "birthdate", "deathdate", "nationality", "website"}
	for _, pid := range []int64{living, dead, decided, bare} {
		if got, want := e.indexed(t, pid), e.pageValues(t, pid, compared...); !slices.Equal(got, want) {
			t.Errorf("person %d: index %v, person page %v", pid, got, want)
		}
	}
	var bad int
	if err := e.db.QueryRow(`SELECT COUNT(*) FROM person_resolved_values
		WHERE field_key LIKE '\_%' ESCAPE '\' OR field_key IN ('age', 'age_at_death', 'photo', 'alternate_names')`).Scan(&bad); err != nil {
		t.Fatal(err)
	}
	if bad != 0 {
		t.Errorf("%d index rows for an internal, computed or synthetic field", bad)
	}
}

// The inputs `age` is compiled over are stored as written, so a year alone stays `1970`
// (and gives no age, as on the person page).
func TestPersonIndexKeepsAgeInputsRaw(t *testing.T) {
	e := newRVEnv(t)
	pid := e.person(t, "Ann Lee")
	if err := e.repo.UpsertEnrichment(context.Background(), "person", pid, "fake", "x", map[string][]string{"birthdate": {"1970"}}); err != nil {
		t.Fatal(err)
	}
	e.drainPeople(t)
	var value string
	if err := e.db.QueryRow(`SELECT value FROM person_resolved_values WHERE person_id = ? AND field_key = 'birthdate'`, pid).Scan(&value); err != nil {
		t.Fatal(err)
	}
	if value != "1970" {
		t.Errorf("birthdate value %q, want the raw 1970", value)
	}
}

// R2: each write path marks the person dirty, and the next drain rewrites its rows. The
// query-level half (no explicit drain) lands with the bracket compile.
func TestPersonIndexFollowsEachWrite(t *testing.T) {
	e := newRVEnv(t)
	ctx := context.Background()
	pid := e.person(t, "Ann Lee")
	other := e.person(t, "Ann B Lee")
	e.drainPeople(t)

	steps := []struct {
		name  string
		write func() error
		want  []string
	}{
		{"enrichment upsert", func() error {
			return e.repo.UpsertEnrichment(ctx, "person", pid, "fake", "x", map[string][]string{"birthdate": {"1990-06-15"}, "nationality": {"Iceland"}})
		}, []string{"name=Ann Lee", "birthdate=1990-06-15", "nationality=Iceland"}},
		{"second provider", func() error {
			return e.repo.UpsertEnrichment(ctx, "person", pid, "other", "y", map[string][]string{"birthdate": {"1991-07-16"}})
		}, nil},
		{"source decision set", func() error {
			return e.repo.SetDecision(ctx, "person", pid, "birthdate", "provider:other", "")
		}, []string{"name=Ann Lee", "birthdate=1991-07-16", "nationality=Iceland"}},
		{"source decision cleared", func() error {
			_, err := e.repo.ClearDecision(ctx, "person", pid, "birthdate")
			return err
		}, nil},
		{"custom value", func() error {
			return e.repo.SetDecision(ctx, "person", pid, "nationality", "manual", "Norway")
		}, nil},
		{"enrichment deleted", func() error {
			if _, err := e.repo.DeleteEnrichmentByProvider(ctx, "person", pid, "fake"); err != nil {
				return err
			}
			_, err := e.repo.DeleteEnrichmentByProvider(ctx, "person", pid, "other")
			return err
		}, nil},
		{"merge", func() error {
			if err := e.repo.UpsertEnrichment(ctx, "person", other, "fake", "z", map[string][]string{"deathdate": {"2020-03-03"}}); err != nil {
				return err
			}
			e.drainPeople(t)
			return e.repo.MergePersons(ctx, pid, other)
		}, nil},
	}
	for _, s := range steps {
		if err := s.write(); err != nil {
			t.Fatalf("%s: %v", s.name, err)
		}
		if n := e.dirtyPeople(t); n == 0 {
			t.Errorf("%s marked no person dirty", s.name)
		}
		e.drainPeople(t)
		want := s.want
		if want == nil {
			want = e.pageValues(t, pid, "name", "bio", "birthdate", "deathdate", "nationality", "website")
		}
		if got := e.indexed(t, pid); !slices.Equal(got, sorted(want)) {
			t.Errorf("after %s: indexed %v, want %v", s.name, got, sorted(want))
		}
	}
	if got := e.indexed(t, other); len(got) != 0 {
		t.Errorf("the merged-away person kept index rows %v", got)
	}
}

// A person drained while their only video was in the trash has no rows; restoring the
// video brings them back.
func TestPersonIndexFollowsVideoRestore(t *testing.T) {
	e := newRVEnv(t)
	ctx := context.Background()
	pid := e.person(t, "Ann Lee")
	e.drainPeople(t)
	if _, err := e.db.Exec(`UPDATE videos SET deleted_at = '2026-01-01T00:00:00Z'`); err != nil {
		t.Fatal(err)
	}
	if err := e.repo.UpsertEnrichment(ctx, "person", pid, "fake", "x", map[string][]string{"birthdate": {"1990-06-15"}}); err != nil {
		t.Fatal(err)
	}
	e.drainPeople(t)
	e.wantIndexed(t, pid)

	if _, err := e.db.Exec(`UPDATE videos SET deleted_at = NULL`); err != nil {
		t.Fatal(err)
	}
	if n := e.dirtyPeople(t); n != 1 {
		t.Errorf("restoring the video left %d people dirty, want 1", n)
	}
	e.drainPeople(t)
	e.wantIndexed(t, pid, "name=Ann Lee", "birthdate=1990-06-15")
}

// R3: the mark-all events leave every person dirty, and the drain rewrites them all.
func TestPersonIndexMarkAllEvents(t *testing.T) {
	e := newRVEnv(t)
	a := e.person(t, "Ann Lee")
	b := e.person(t, "Bo Ray")
	e.drainPeople(t)
	const now = "'2026-01-01T00:00:00Z'"
	for _, event := range []struct{ name, write string }{
		{"promotion", `INSERT INTO field_promotions (entity_type, field_key, created_at, updated_at) VALUES ('person', 'height', ` + now + `, ` + now + `)`},
		{"claim", `INSERT INTO field_claims (entity_type, provider, field_key, canonical, created_at, updated_at) VALUES ('person', 'fake', 'hq', 'nationality', ` + now + `, ` + now + `)`},
		{"hint", `INSERT INTO provider_field_hints (provider, field_key, updated_at) VALUES ('fake', 'height', ` + now + `)`},
	} {
		if _, err := e.db.Exec(event.write); err != nil {
			t.Fatalf("%s: %v", event.name, err)
		}
		if n := e.dirtyPeople(t); n != 2 {
			t.Errorf("%s left %d people dirty, want all 2", event.name, n)
		}
		e.drainPeople(t)
		e.wantIndexed(t, a, "name=Ann Lee")
		e.wantIndexed(t, b, "name=Bo Ray")
	}
	if err := e.repo.MarkAllCompletenessDirty(context.Background()); err != nil {
		t.Fatal(err)
	}
	if n := e.dirtyPeople(t); n != 2 {
		t.Errorf("mark-all left %d people dirty, want all 2", n)
	}
	e.drainPeople(t)
	e.wantIndexed(t, a, "name=Ann Lee")
}

func sorted(s []string) []string {
	out := slices.Clone(s)
	slices.Sort(out)
	return out
}
