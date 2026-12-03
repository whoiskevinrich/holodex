package api_test

import (
	"context"
	"net/http"
	"net/url"
	"testing"

	"holodex/internal/repo"
)

// F87 P0-13 (testing-strategy §42.12): a promoted field is searchable by its key for as
// long as it stays promoted, on videos and inside `person:( … )`, over the resolved value.

// refused asserts expr is refused 400 with a query error naming field.
func (e *rvEnv) refused(t *testing.T, expr, field string) {
	t.Helper()
	code, body := getJSONTok(t, e.srv.URL+"/api/v1/media/ids?expr="+url.QueryEscape(expr), "s3cret")
	if code != http.StatusBadRequest {
		t.Fatalf("%s = %d %v, want 400", expr, code, body)
	}
	if qe, _ := body["query_error"].(map[string]any); qe == nil || qe["field"] != field {
		t.Errorf("%s: refusal %v doesn't name %s", expr, body, field)
	}
}

// helpRow returns the GET /query/fields row for field in group, nil when absent.
func (e *rvEnv) helpRow(t *testing.T, group, field string) map[string]any {
	t.Helper()
	code, body := getJSONTok(t, e.srv.URL+"/api/v1/query/fields", "s3cret")
	if code != http.StatusOK {
		t.Fatalf("query fields: %d %v", code, body)
	}
	rows, _ := body["fields"].([]any)
	for _, r := range rows {
		if m, _ := r.(map[string]any); m["group"] == group && m["field"] == field {
			return m
		}
	}
	return nil
}

func TestPromotedVideoFieldIsSearchable(t *testing.T) {
	e := newRVEnv(t)
	ctx := context.Background()
	v1 := e.video(t, "/m/1.mkv")
	v2 := e.video(t, "/m/2.mkv")
	for id, val := range map[int64]string{v1: "Night Shift", v2: "Day Shift"} {
		if err := e.repo.UpsertEnrichment(ctx, "video", id, "fake", "x", map[string][]string{"shift_note": {val}}); err != nil {
			t.Fatal(err)
		}
	}

	// A provider sending a key doesn't make it searchable.
	e.refused(t, `shift_note:night`, "shift_note")
	if e.helpRow(t, "library", "shift_note") != nil {
		t.Error("an unpromoted key is in the help")
	}

	if err := e.repo.SetPromotion(ctx, "video", "shift_note", "Shift note", "", "", 0); err != nil {
		t.Fatal(err)
	}
	e.want(t, `shift_note:night`, v1)
	e.want(t, `shift_note:shift`, v1, v2)
	e.want(t, `-shift_note:night`, v2)
	if got := e.ids(t, `shift_note:night`, ""); len(got) != 1 || got[0] != v1 {
		t.Errorf("visitor shift_note:night = %v, want [%d]", got, v1)
	}
	if row := e.helpRow(t, "library", "shift_note"); row == nil || row["label"] != "Shift note" || row["kind"] != "text" {
		t.Errorf("help row = %v, want the promotion's label as a text field", row)
	}

	// The resolved value: the source the owner chooses is what matches, the other never.
	if err := e.repo.UpsertEnrichment(ctx, "video", v2, "other", "y", map[string][]string{"shift_note": {"Night Owl"}}); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		source string
		want   []int64
	}{{"provider:other", []int64{v1, v2}}, {"provider:fake", []int64{v1}}} {
		if err := e.repo.SetDecision(ctx, "video", v2, "shift_note", c.source, ""); err != nil {
			t.Fatal(err)
		}
		e.want(t, `shift_note:night`, c.want...)
	}

	// A provider that stops sending the key leaves its last value searchable.
	if err := e.repo.UpsertEnrichment(ctx, "video", v1, "fake", "x", map[string][]string{"other_note": {"x"}}); err != nil {
		t.Fatal(err)
	}
	e.want(t, `shift_note:night`, v1)

	// Un-promoted, it is an unknown field again.
	if _, err := e.repo.ClearPromotion(ctx, "video", "shift_note"); err != nil {
		t.Fatal(err)
	}
	e.refused(t, `shift_note:night`, "shift_note")
	if e.helpRow(t, "library", "shift_note") != nil {
		t.Error("an un-promoted key is still in the help")
	}
}

func TestPromotedPersonFieldIsSearchable(t *testing.T) {
	e := newRVEnv(t)
	ctx := context.Background()
	v1 := e.video(t, "/m/1.mkv")
	v2 := e.video(t, "/m/2.mkv")
	for v, name := range map[int64]string{v1: "P One", v2: "P Two"} {
		if err := e.repo.ReconcileVideoPeople(ctx, v, []repo.PersonRoleName{{Name: name, Role: "actor"}}, nil); err != nil {
			t.Fatal(err)
		}
	}
	for name, moods := range map[string][]string{"P One": {"Calm", "Bright"}, "P Two": {"Calmer"}} {
		pid, _, err := e.repo.PersonIDByName(ctx, name)
		if err != nil {
			t.Fatal(err)
		}
		if err := e.repo.UpsertEnrichment(ctx, "person", pid, "fake", "x", map[string][]string{"moods": moods}); err != nil {
			t.Fatal(err)
		}
	}

	e.refused(t, `person:(moods:calm)`, "moods")

	// Shown as chips, it is a list: one whole value matches.
	if err := e.repo.SetPromotion(ctx, "person", "moods", "Moods", "chips", "", 0); err != nil {
		t.Fatal(err)
	}
	e.want(t, `person:(moods:calm)`, v1)
	e.want(t, `person:(moods:calmer)`, v2)
	e.want(t, `person:(moods:cal)`)
	e.want(t, `person:(moods:calm OR moods:calmer)`, v1, v2)
	if row := e.helpRow(t, "person", "moods"); row == nil || row["kind"] != "list" {
		t.Errorf("help row = %v, want a person list field", row)
	}
	// A promoted Person field is a person's, not a video's.
	e.refused(t, `moods:calm`, "moods")

	if _, err := e.repo.ClearPromotion(ctx, "person", "moods"); err != nil {
		t.Fatal(err)
	}
	e.refused(t, `person:(moods:calm)`, "moods")
}
