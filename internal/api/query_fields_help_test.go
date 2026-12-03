package api_test

import (
	"net/http"
	"slices"
	"testing"

	"holodex/internal/query"
)

// F87 P0-12 (testing-strategy §42.6 A3, A4): GET /query/fields is the help's one source,
// built from the parser's catalogue, with each Person field's coverage.

type helpField struct {
	field, group string
	ownerOnly    bool
	known, of    float64
	hasCoverage  bool
}

func (e *rvEnv) helpFields(t *testing.T, token string) map[string]helpField {
	t.Helper()
	code, body := getJSONTok(t, e.srv.URL+"/api/v1/query/fields", token)
	if code != http.StatusOK {
		t.Fatalf("query fields: %d %v", code, body)
	}
	out := map[string]helpField{}
	for _, raw := range body["fields"].([]any) {
		m := raw.(map[string]any)
		f := helpField{field: m["field"].(string), group: m["group"].(string)}
		f.ownerOnly, _ = m["owner_only"].(bool)
		f.known, f.hasCoverage = m["known"].(float64)
		f.of, _ = m["of"].(float64)
		key := f.group + ":" + f.field
		if _, dup := out[key]; dup {
			t.Errorf("%s listed twice", key)
		}
		out[key] = f
	}
	return out
}

// A3: every built-in the parser accepts, the mapped video fields and the Person fields,
// each in its group; a visitor's list has no owner-only entry.
func TestQueryFieldsListsWhatTheParserTakes(t *testing.T) {
	f := newPersonFixture(t)
	owner := f.e.helpFields(t, "s3cret")
	for _, b := range query.Builtins() {
		got, ok := owner["video:"+b]
		if !ok {
			t.Errorf("built-in %s missing from the owner's help", b)
			continue
		}
		if got.ownerOnly != query.BuiltinOwnerOnly(b) {
			t.Errorf("built-in %s owner_only = %v", b, got.ownerOnly)
		}
	}
	for _, want := range []string{"library:director", "library:container", "person:age", "person:birthdate", "person:name", "person:nationality"} {
		if _, ok := owner[want]; !ok {
			t.Errorf("%s missing from the owner's help", want)
		}
	}
	for key, hf := range owner {
		if hf.group == "library" && query.IsBuiltin(hf.field) {
			t.Errorf("%s: a built-in listed as a library field", key)
		}
	}
	if _, ok := owner["person:age_at_death"]; ok {
		t.Error("age_at_death offered without a SQL rewrite")
	}

	visitor := f.e.helpFields(t, "")
	for key, hf := range visitor {
		if hf.ownerOnly {
			t.Errorf("visitor offered owner-only %s", key)
		}
	}
	for _, hidden := range []string{"video:matched", "video:watched", "video:plays", "video:played", "library:container"} {
		if _, ok := visitor[hidden]; ok {
			t.Errorf("visitor offered %s", hidden)
		}
	}
	if _, ok := visitor["person:age"]; !ok {
		t.Error("visitor not offered age")
	}
}

// A4: coverage rides on the Person entries for owner and visitor alike, and only there.
// Seven people are credited; six have a birthdate, of which a year alone and a year and
// month give no age, so four have one.
func TestQueryFieldsPersonCoverage(t *testing.T) {
	f := newPersonFixture(t)
	for _, token := range []string{"s3cret", ""} {
		fields := f.e.helpFields(t, token)
		for field, want := range map[string]float64{"name": 7, "birthdate": 6, "deathdate": 1, "nationality": 1, "age": 4, "bio": 0} {
			got := fields["person:"+field]
			if !got.hasCoverage || got.known != want || got.of != 7 {
				t.Errorf("token %q: %s known for %v of %v (coverage %v), want %v of 7", token, field, got.known, got.of, got.hasCoverage, want)
			}
		}
		for key, hf := range fields {
			if hf.group != "person" && hf.hasCoverage {
				t.Errorf("%s carries coverage", key)
			}
		}
	}
	// Trashing P Four's only video takes them out of both counts.
	if _, err := f.e.db.Exec(`UPDATE videos SET deleted_at = '2026-01-01T00:00:00Z' WHERE id = ?`, f.v3); err != nil {
		t.Fatal(err)
	}
	if got := f.e.helpFields(t, "s3cret")["person:name"]; got.known != 6 || got.of != 6 {
		t.Errorf("after trashing a video: name known for %v of %v, want 6 of 6", got.known, got.of)
	}
}

// Only the owner's read drains the person index; a visitor's reads it as it stands.
func TestQueryFieldsDrainsForOwnerOnly(t *testing.T) {
	f := newPersonFixture(t)
	before := f.e.dirtyPeople(t)
	if before == 0 {
		t.Fatal("seed left no person dirty")
	}
	f.e.helpFields(t, "")
	if got := f.e.dirtyPeople(t); got != before {
		t.Errorf("a visitor's field list drained: %d dirty, want %d", got, before)
	}
	f.e.helpFields(t, "s3cret")
	if got := f.e.dirtyPeople(t); got != 0 {
		t.Errorf("the owner's field list left %d people dirty", got)
	}
}

func TestQueryFieldsSorted(t *testing.T) {
	f := newPersonFixture(t)
	_, body := getJSONTok(t, f.e.srv.URL+"/api/v1/query/fields", "s3cret")
	var keys []string
	for _, raw := range body["fields"].([]any) {
		m := raw.(map[string]any)
		keys = append(keys, m["group"].(string)+"\x00"+m["field"].(string))
	}
	if !slices.IsSorted(keys) {
		t.Errorf("fields not sorted by group then name: %q", keys)
	}
}
