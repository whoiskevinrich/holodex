package api_test

import (
	"bytes"
	"context"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"holodex/internal/model"
	"holodex/internal/rename"
)

// HOLODEX-661: adding a person back after removing them lifts the removal, so the
// writeback's cast carries them, not just the People grid.
func TestCuration_ReaddPersonReachesWriteback(t *testing.T) {
	cases := []struct {
		name string
		add  string
		want []string
	}{
		{"same person re-added", "Person Two", []string{"Person One", "Person Two"}},
		{"re-added in another case", "person two", []string{"Person One", "person two"}},
		{"unrelated person", "Person Three", []string{"Person One", "Person Three"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			srv, _, vid, written, _ := castSetServer(t, "")
			curateActor(t, srv.URL, vid, "Person Two", "suppress")
			curateActor(t, srv.URL, vid, c.add, "add")

			body := `{"fields":[{"field":"actors","values":["Stale Name"],"source":"curation"}]}`
			resp, err := http.Post(srv.URL+"/api/v1/media/"+itoa(vid)+"/writeback", "application/json", bytes.NewBufferString(body))
			if err != nil {
				t.Fatal(err)
			}
			resp.Body.Close()
			if resp.StatusCode >= 300 || len(*written) != 1 {
				t.Fatalf("writeback status %d, written %+v", resp.StatusCode, *written)
			}
			if got := (*written)[0].Values; !slices.Equal(got, c.want) {
				t.Errorf("written cast = %v, want %v", got, c.want)
			}
		})
	}
}

// HOLODEX-661: a removal reaches every spelling of a person (HOLODEX-555), so adding
// them back under an alias lifts all of it — the alias no longer stays suppressed.
func TestCuration_ReaddPersonByAliasLiftsEverySpelling(t *testing.T) {
	srv, _, vid := personAliasServer(t)
	curation := srv.URL + "/api/v1/media/" + itoa(vid) + "/curation"
	for _, b := range []map[string]any{
		{"field": "actors", "value": "John Doe", "action": "suppress"},
		{"field": "actors", "value": "Johnny D", "action": "add"},
	} {
		if code := sendDecision(t, http.MethodPost, curation, "", b); code != http.StatusNoContent {
			t.Fatalf("curate %v: want 204, got %d", b, code)
		}
	}
	if values, _, _ := fetchActors(t, srv, vid); !slices.Equal(values, []string{"John Doe", "Jane Roe"}) {
		t.Fatalf("actors after re-adding by alias = %v, want [John Doe Jane Roe]", values)
	}
}

// HOLODEX-661: the rename plan's {people} names a person added back after a removal.
func TestRenamePeopleIncludeReaddedPerson(t *testing.T) {
	f := renameServer(t, "secret")
	ctx := context.Background()
	path := filepath.Join(f.lib, "junk.mkv")
	if err := os.WriteFile(path, []byte("junk"), 0o644); err != nil {
		t.Fatal(err)
	}
	vid, err := f.r.UpsertVideo(ctx, &model.Video{FilePath: path, Title: "Gala",
		FileMtime: time.Now().UTC().Truncate(time.Second)}, []model.ExtraMetadata{
		{SourceKey: "Artist", Value: "Jane Doe"}, {SourceKey: "Artist", Value: "Bo Bee"},
	})
	if err != nil {
		t.Fatal(err)
	}
	f.put(t, rename.KeyTemplates, `["{title} - {people}"]`)
	f.put(t, rename.KeyMode, rename.ModePlan)
	cur := f.srv.URL + "/api/v1/media/" + itoa(vid) + "/curation"
	for _, b := range []map[string]any{
		{"field": "actors", "value": "Bo Bee", "action": "suppress"},
		{"field": "actors", "value": "Bo Bee", "action": "add"},
	} {
		if code, _ := doJSON(t, http.MethodPost, cur, "secret", b); code >= 300 {
			t.Fatalf("curate %v: %d", b, code)
		}
	}
	rows := f.plan(t, "?reason=all&video_id="+itoa(vid))["rows"].([]any)
	if name := rows[0].(map[string]any)["name"]; name != "Gala - Jane Doe, Bo Bee.mkv" {
		t.Errorf("name = %v, want Gala - Jane Doe, Bo Bee.mkv", name)
	}
}
