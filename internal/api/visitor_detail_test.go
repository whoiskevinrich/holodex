package api_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"holodex/internal/api"
	"holodex/internal/cache"
	"holodex/internal/db"
	"holodex/internal/enrich"
	"holodex/internal/mapping"
	"holodex/internal/model"
	"holodex/internal/repo"
)

// SEC-21 / testing-strategy §70: a visitor's detail read carries only what the page draws.

const visitorDetailToken = "owner-token"

// visitorDetailServer seeds one person, studio, film and video. On each, the owner has
// replaced a provider's text ("Provider text") with their own ("Owner text"); the video's
// file holds a third ("File text"), and a tag ("noir") that the owner took off the video.
// The owner also keeps the video's text out of its file ("don't write").
// The provider also bills someone who is in none of the film's scenes ("Billed One").
func visitorDetailServer(t *testing.T) (base string, paths map[string]string) {
	t.Helper()
	ctx := context.Background()
	dir := t.TempDir()
	database, err := db.Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	r := repo.New(database)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))

	mpath := filepath.Join(dir, "metadata-mappings.yaml")
	if err := os.WriteFile(mpath, []byte("fields:\n"+
		"  - canonical: overview\n    label: Overview\n    sources: [file:Description, provider-1:overview]\n"+
		"  - canonical: genres\n    label: Tags\n    multi: true\n    sources: [provider-1:genres]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	mappings, err := mapping.NewStore(mpath)
	if err != nil {
		t.Fatal(err)
	}
	spath := filepath.Join(dir, "sources.yaml")
	if err := os.WriteFile(spath, []byte("sources:\n  - name: provider-1\n    base_url: http://fake:9100\n"+
		"    entity_types: [person, studio, film, video]\n    enabled: true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sources, err := enrich.NewStore(spath, log)
	if err != nil {
		t.Fatal(err)
	}
	h := api.NewHandlers(r, log, nil, filepath.Join(dir, "thumbnails"), nil, nil)
	h.SetMetadataFields(mappings, cache.Noop{})
	h.SetEnrichment(enrich.NewServiceWithClient(sources, r, log,
		func(enrich.Source) enrich.ProviderClient { return enrich.NewFake("provider-1") }))
	h.SetAuth(api.NewAuth(visitorDetailToken), false)
	h.SetFilmsEnabled(true)
	srv := httptest.NewServer(api.Router(log, api.NewHealth(), h, nil))
	t.Cleanup(srv.Close)

	vid, err := r.UpsertVideo(ctx, &model.Video{
		FilePath: "/m/a.mkv", FileSize: 1, Title: "A", Container: "Matroska",
		FileMtime: time.Now().UTC().Truncate(time.Second),
		People:    []model.Person{{Name: "Person One"}},
		Tags:      []model.Tag{{Name: "comedy"}, {Name: "noir"}},
	}, []model.ExtraMetadata{{SourceKey: "Description", Value: "File text"}})
	if err != nil {
		t.Fatal(err)
	}
	linkPeople(t, r, vid, "Person One")
	pid, _, err := r.PersonIDByName(ctx, "Person One")
	if err != nil {
		t.Fatal(err)
	}
	if err := r.ReconcileVideoStudios(ctx, vid, []string{"Studio One"}, nil); err != nil {
		t.Fatal(err)
	}
	sid, _, err := r.LookupEntityIDByName(ctx, model.EnrichEntityStudio, "Studio One")
	if err != nil {
		t.Fatal(err)
	}
	fid, err := r.CreateFilm(ctx, "Film One", 2024)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.AttachFilmVideo(ctx, fid, vid, nil, false); err != nil {
		t.Fatal(err)
	}

	base = srv.URL + "/api/v1"
	paths = map[string]string{}
	for _, e := range []struct {
		kind, path, field string
		id                int64
	}{
		{model.EnrichEntityPerson, "/people/", "bio", pid},
		{model.EnrichEntityStudio, "/studios/", "description", sid},
		{model.EnrichEntityFilm, "/films/", "description", fid},
		{model.EnrichEntityVideo, "/media/", "overview", vid},
	} {
		if err := r.UpsertEnrichment(ctx, e.kind, e.id, "provider-1", "x-1", map[string][]string{
			e.field: {"Provider text"}, "nicknames": {"Nick One"}, "actors": {"Billed One"},
		}); err != nil {
			t.Fatal(err)
		}
		paths[e.kind] = base + e.path + itoa(e.id)
		if code := sendDecision(t, http.MethodPut, paths[e.kind]+"/fields/"+e.field+"/decision", visitorDetailToken,
			map[string]string{"source": "manual", "manual_value": "Owner text"}); code != http.StatusNoContent {
			t.Fatalf("%s: replace %s = %d", e.kind, e.field, code)
		}
	}
	if code := sendDecision(t, http.MethodPut, promoteURL(srv, "person", "nicknames"), visitorDetailToken,
		map[string]any{"label": "Nicknames", "render": "chips"}); code != http.StatusNoContent {
		t.Fatalf("promote nicknames = %d", code)
	}
	noir, _, err := r.LookupEntityIDByName(ctx, model.EntityTag, "noir")
	if err != nil {
		t.Fatal(err)
	}
	if code := sendDecision(t, http.MethodDelete, paths[model.EnrichEntityVideo]+"/tags/"+itoa(noir), visitorDetailToken, nil); code >= 300 {
		t.Fatalf("detach noir = %d", code)
	}
	if code, _ := postTok(t, paths[model.EnrichEntityVideo]+"/curation", visitorDetailToken,
		map[string]string{"field": "overview", "value": "Owner text", "action": "nowrite"}); code != http.StatusNoContent {
		t.Fatalf("don't write = %d", code)
	}
	return base, paths
}

func TestVisitorDetail_OnlyWhatThePageDraws(t *testing.T) {
	_, paths := visitorDetailServer(t)

	// Per kind: the values the owner replaced or took off, and the keys only their controls use.
	cases := []struct {
		kind   string
		hidden []string
		keys   []string
	}{
		{model.EnrichEntityPerson, []string{"Provider text"}, []string{"candidates", "decision", "promoted"}},
		{model.EnrichEntityStudio, []string{"Provider text"}, []string{"candidates", "decision"}},
		{model.EnrichEntityFilm, []string{"Provider text", "Billed One"}, []string{"candidates", "decision", "billed_absent", "billed_total"}},
		{model.EnrichEntityVideo, []string{"Provider text", "File text", "noir"}, []string{
			"candidates", "decision", "in_sync", "write_target", "file_only", "on_file", "written", "no_write",
			"metadata", "enriched", "fields",
		}},
	}
	for _, tc := range cases {
		t.Run(tc.kind, func(t *testing.T) {
			keys := map[string]bool{}
			for _, k := range tc.keys {
				keys[k] = true
			}
			read := func(token string) (raw string, found map[string][]any) {
				t.Helper()
				code, body := getTok(t, paths[tc.kind], token)
				if code != http.StatusOK {
					t.Fatalf("read = %d", code)
				}
				b, _ := json.Marshal(body)
				found = map[string][]any{}
				findKeysAnywhere(body, keys, found)
				return string(b), found
			}

			owner, ownerKeys := read(visitorDetailToken)
			visitor, visitorKeys := read("")
			for _, v := range tc.hidden {
				if !strings.Contains(owner, v) {
					t.Errorf("the owner's read lost %q", v)
				}
				if strings.Contains(visitor, v) {
					t.Errorf("a visitor's read carries %q", v)
				}
			}
			for _, k := range tc.keys {
				if len(ownerKeys[k]) == 0 {
					t.Errorf("the owner's read lost %s", k)
				}
				if len(visitorKeys[k]) != 0 {
					t.Errorf("a visitor's read carries %s: %v", k, visitorKeys[k])
				}
			}
			if !strings.Contains(owner, "Owner text") || !strings.Contains(visitor, "Owner text") {
				t.Error("a read lost the value the page shows")
			}
		})
	}
}

// What the page does draw is the same for both readers: every row, its values and where each came from.
func TestVisitorDetail_KeepsWhatThePageDraws(t *testing.T) {
	_, paths := visitorDetailServer(t)
	drawn := []string{"canonical", "label", "display", "values", "multi", "winning_source", "auto_registered", "computed", "derived_from", "filterable"}
	rows := func(body map[string]any) []string {
		var out []string
		for _, raw := range body["resolved"].([]any) {
			f := raw.(map[string]any)
			row := map[string]any{}
			for _, k := range drawn {
				row[k] = f[k]
			}
			var items []any
			list, _ := f["items"].([]any)
			for _, it := range list {
				m := it.(map[string]any)
				items = append(items, []any{m["value"], m["sources"], m["manual"]})
			}
			row["items"] = items
			b, _ := json.Marshal(row)
			out = append(out, string(b))
		}
		slices.Sort(out) // the owner's genres row has its own place
		return out
	}
	for kind, path := range paths {
		_, owner := getTok(t, path, visitorDetailToken)
		_, visitor := getTok(t, path, "")
		if o, v := rows(owner), rows(visitor); len(v) == 0 || !slices.Equal(o, v) {
			t.Errorf("%s: a visitor's rows are\n%s\nwant the owner's\n%s", kind, strings.Join(v, "\n"), strings.Join(o, "\n"))
		}
	}
}

// No list a visitor can open embeds a field's working data either.
func TestVisitorLists_CarryNoResolvedWorkingData(t *testing.T) {
	base, _ := visitorDetailServer(t)
	for _, path := range []string{"/media", "/people", "/studios", "/films", "/search?q=one", "/search?q=a"} {
		code, body := getTok(t, base+path, "")
		if code != http.StatusOK {
			t.Fatalf("%s = %d", path, code)
		}
		found := map[string][]any{}
		findKeysAnywhere(body, map[string]bool{"resolved": true, "candidates": true, "decision": true, "in_sync": true}, found)
		b, _ := json.Marshal(body)
		if len(found) != 0 || strings.Contains(string(b), "Provider text") || strings.Contains(string(b), "File text") {
			t.Errorf("%s carries a field's working data: %s", path, b)
		}
	}
}

// HOLODEX-719: once the owner has removed every value, nothing resolves. The file still holds them, and a
// visitor must not get them back from there.
func TestVisitorDetail_RemovedFileValuesStayHidden(t *testing.T) {
	srv, _, id := studioServer(t, visitorDetailToken)
	path := srv.URL + "/api/v1/media/" + itoa(id)
	if _, body := getTok(t, path, ""); body["fields"] != nil {
		t.Errorf("with a resolved field, a visitor got fields = %v", body["fields"])
	}
	for _, v := range []string{"Acme", "Acme Films"} {
		if code, _ := postTok(t, path+"/curation", visitorDetailToken, map[string]string{"field": "studio", "value": v, "action": "suppress"}); code != http.StatusNoContent {
			t.Fatalf("suppress %s = %d", v, code)
		}
	}
	_, body := getTok(t, path, "")
	if rows, _ := body["resolved"].([]any); len(rows) != 0 {
		t.Fatalf("resolved = %v, want none", rows)
	}
	if b, _ := json.Marshal(body); body["fields"] != nil || strings.Contains(string(b), "Acme") {
		t.Errorf("a visitor got a removed value back: %s", b)
	}
	if _, owner := getTok(t, path, visitorDetailToken); owner["fields"] == nil {
		t.Error("the owner's read lost fields")
	}
}

// HOLODEX-718: a file's size is the owner's, in every response that carries a video.
func TestVisitorReads_NoFileSize(t *testing.T) {
	base, paths := visitorDetailServer(t)
	video := paths[model.EnrichEntityVideo]
	for _, path := range []string{video, video + "/related", paths[model.EnrichEntityFilm], base + "/media", base + "/search?q=a"} {
		sizes := func(token string) []any {
			code, body := getTok(t, path, token)
			if code != http.StatusOK {
				t.Fatalf("%s = %d", path, code)
			}
			found := map[string][]any{}
			findKeysAnywhere(body, map[string]bool{"file_size": true}, found)
			return found["file_size"]
		}
		if got := sizes(""); len(got) != 0 {
			t.Errorf("%s: a visitor got file_size %v", path, got)
		}
		// The fixture has one video, so /related has no sibling to carry a size, and a film's
		// scenes are read without one.
		noSize := strings.HasSuffix(path, "/related") || path == paths[model.EnrichEntityFilm]
		if got := sizes(visitorDetailToken); len(got) == 0 && !noSize {
			t.Errorf("%s: the owner's read lost file_size", path)
		}
	}
}
