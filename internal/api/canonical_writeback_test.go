package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"testing"

	"holodex/internal/model"
	"holodex/internal/repo"
)

// HOLODEX-680: writeback carries an entity's canonical name, never a film's display
// spelling or a studio's alias. People: TestWriteback_PersonDisplayNameNeverReachesFile.

const canonicalWritebackYAML = "fields:\n" +
	"  - canonical: title\n    label: Title\n    sources: [file:title]\n" +
	"  - canonical: collection\n    label: Film\n    sources: [file:Album]\n" +
	"  - canonical: studio\n    label: Studio\n    sources: [file:Publisher, tmdb:studio]\n"

// submitResolved posts a field's resolved value as the dialog does and returns what
// reached the file.
func submitResolved(t *testing.T, env *clearEnv, vid int64, path, field string) []string {
	t.Helper()
	rf := resolvedField(t, env.srv, vid, field)
	vals, _ := rf["values"].([]any)
	if len(vals) != 1 {
		t.Fatalf("%s values = %v, want one", field, vals)
	}
	return submitValue(t, env, vid, path, field, vals[0].(string))
}

func submitValue(t *testing.T, env *clearEnv, vid int64, path, field, value string) []string {
	t.Helper()
	raw, _ := json.Marshal(map[string]any{
		"fields": []map[string]any{{"field": field, "values": []string{value}}},
	})
	resp, err := http.Post(env.srv.URL+"/api/v1/media/"+itoa(vid)+"/writeback", "application/json", bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("POST writeback: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusAccepted {
		t.Fatalf("writeback status = %d, want 202", resp.StatusCode)
	}
	env.drain(t)
	writes := env.writes(path)
	if len(writes) != 1 {
		t.Fatalf("writes = %+v, want one field", writes)
	}
	return writes[0].Values
}

func TestWriteback_FilmDisplayNameNeverReachesFile(t *testing.T) {
	env := clearServer(t, canonicalWritebackYAML)
	ctx := context.Background()
	const path = "/m/full.mkv"
	vid, err := env.r.UpsertVideo(ctx, &model.Video{FilePath: path, FileSize: 1, Title: "File Title", Container: "Matroska"},
		[]model.ExtraMetadata{{SourceKey: "Album", Value: "Shown Film"}})
	if err != nil {
		t.Fatal(err)
	}
	film, err := env.r.CreateFilm(ctx, "Canonical Film", 2020)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := env.r.AttachFilmVideo(ctx, film, vid, nil, true); err != nil {
		t.Fatal(err)
	}
	if err := env.r.SetDecision(ctx, model.EnrichEntityFilm, film, "name", "manual", "Shown Film"); err != nil {
		t.Fatal(err)
	}

	// The display spelling on file is not the film's name, so the row has work to do.
	if got := resolvedField(t, env.srv, vid, "collection")["in_sync"]; got != false {
		t.Errorf("collection in_sync = %v, want false while the file holds the display spelling", got)
	}
	for _, field := range []string{"collection", "title"} {
		if got := submitResolved(t, env, vid, path, field); !slices.Equal(got, []string{"Canonical Film"}) {
			t.Errorf("written %s = %v, want the canonical name", field, got)
		}
	}

	// The Films section is a page surface: it keeps the display spelling.
	_, body := getJSON(t, env.srv.URL+"/api/v1/media/"+itoa(vid))
	films, _ := body["films"].([]any)
	if len(films) != 1 || films[0].(map[string]any)["film_name"] != "Shown Film" {
		t.Errorf("films = %v, want the display spelling", films)
	}
}

// aliasedStudio creates the studio Warner Bros. with the alias WB, through a video that
// carries it, and gives it a display name no write may use.
func aliasedStudio(t *testing.T, r *repo.Repo) int64 {
	t.Helper()
	ctx := context.Background()
	seedTaggedStudioVideo(t, r, "/m/other.mkv", "Other", "Publisher", "Warner Bros.")
	id, ok, err := r.LookupEntityIDByName(ctx, model.EnrichEntityStudio, "Warner Bros.")
	if err != nil || !ok {
		t.Fatalf("lookup studio: ok=%v err=%v", ok, err)
	}
	if _, err := r.AddEntityAlias(ctx, model.EnrichEntityStudio, id, "WB"); err != nil {
		t.Fatal(err)
	}
	if err := r.SetDecision(ctx, model.EnrichEntityStudio, id, "name", "manual", "Shown Studio"); err != nil {
		t.Fatal(err)
	}
	return id
}

func TestWriteback_StudioAliasWritesCanonicalName(t *testing.T) {
	for _, tc := range []struct {
		name, source, manual string
		enrich               map[string][]string
		byID                 bool
	}{
		{name: "provider alias", source: "provider:tmdb", enrich: map[string][]string{"studio": {"WB"}}},
		{name: "custom alias", source: "manual", manual: "WB"},
		{name: "provider id", source: "provider:tmdb", byID: true, enrich: map[string][]string{
			"studio": {"W. Pictures"}, model.StudioExternalIDsField: {"tmdb:7 W. Pictures"},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := clearServer(t, canonicalWritebackYAML)
			ctx := context.Background()
			studio := aliasedStudio(t, env.r)
			if tc.byID {
				if err := env.r.AttachExternalID(ctx, model.EnrichEntityStudio, studio, "tmdb:7"); err != nil {
					t.Fatal(err)
				}
			}
			const path = "/m/a.mkv"
			vid := seedTaggedStudioVideo(t, env.r, path, "A", "Publisher", "Warner Bros.")
			if tc.enrich != nil {
				if err := env.r.UpsertEnrichment(ctx, model.EnrichEntityVideo, vid, "tmdb", "1", tc.enrich); err != nil {
					t.Fatal(err)
				}
			}
			if err := env.r.SetDecision(ctx, model.EnrichEntityVideo, vid, "studio", tc.source, tc.manual); err != nil {
				t.Fatal(err)
			}

			rf := resolvedField(t, env.srv, vid, "studio")
			if rf["in_sync"] != true {
				t.Errorf("in_sync = %v, want true: the file already holds the canonical name", rf["in_sync"])
			}
			for _, raw := range rf["candidates"].([]any) {
				if v := raw.(map[string]any)["value"]; v != "Warner Bros." {
					t.Errorf("candidate = %v, want only the canonical name offered", raw)
				}
			}
			if got := submitResolved(t, env, vid, path, "studio"); !slices.Equal(got, []string{"Warner Bros."}) {
				t.Errorf("written studio = %v, want the canonical name", got)
			}
		})
	}
}

// A Custom value typed in the dialog reaches the server as typed, before any re-read.
func TestWriteback_TypedStudioAliasWritesCanonicalName(t *testing.T) {
	env := clearServer(t, canonicalWritebackYAML)
	aliasedStudio(t, env.r)
	const path = "/m/a.mkv"
	vid := seedTaggedStudioVideo(t, env.r, path, "A", "Publisher", "Old Studio")
	if got := submitValue(t, env, vid, path, "studio", "WB"); !slices.Equal(got, []string{"Warner Bros."}) {
		t.Errorf("written studio = %v, want the canonical name", got)
	}
}

// The file's own value stays as the file spells it, so the dialog can compare against it.
func TestGetMedia_StudioFileCandidateKeepsFileSpelling(t *testing.T) {
	env := clearServer(t, canonicalWritebackYAML)
	aliasedStudio(t, env.r)
	vid := seedTaggedStudioVideo(t, env.r, "/m/a.mkv", "A", "Publisher", "WB")
	if err := env.r.SetDecision(context.Background(), model.EnrichEntityVideo, vid, "studio", "manual", "Warner Bros."); err != nil {
		t.Fatal(err)
	}
	rf := resolvedField(t, env.srv, vid, "studio")
	if got := rf["candidates"].([]any)[0].(map[string]any)["value"]; got != "WB" {
		t.Errorf("file candidate = %v, want the file's spelling", got)
	}
	if rf["in_sync"] != false {
		t.Errorf("in_sync = %v, want false: the file holds an alias", rf["in_sync"])
	}
}

// A casing rule recases the file's value, never the canonical name, and the row must
// still read in sync once the file holds that name.
func TestGetMedia_StudioInSyncUnderCasingRule(t *testing.T) {
	env := clearServer(t, "fields:\n"+
		"  - canonical: studio\n    label: Studio\n    casing: title\n    sources: [file:Publisher]\n")
	vid := seedTaggedStudioVideo(t, env.r, "/m/a.mkv", "A", "Publisher", "MGM")
	if err := env.r.SetDecision(context.Background(), model.EnrichEntityVideo, vid, "studio", "manual", "MGM"); err != nil {
		t.Fatal(err)
	}
	if got := resolvedField(t, env.srv, vid, "studio")["in_sync"]; got != true {
		t.Errorf("in_sync = %v, want true: the file holds the canonical name", got)
	}
}

// With no file source to read back, the write ledger says whether the file is in sync.
func TestGetMedia_StudioInSyncFromLedger(t *testing.T) {
	env := clearServer(t, "fields:\n"+
		"  - canonical: studio\n    label: Studio\n    sources: [tmdb:studio]\n")
	aliasedStudio(t, env.r)
	const path = "/m/a.mkv"
	vid := seedTaggedStudioVideo(t, env.r, path, "A", "Publisher", "Warner Bros.")
	if err := env.r.SetDecision(context.Background(), model.EnrichEntityVideo, vid, "studio", "manual", "WB"); err != nil {
		t.Fatal(err)
	}
	if got := submitResolved(t, env, vid, path, "studio"); !slices.Equal(got, []string{"Warner Bros."}) {
		t.Fatalf("written studio = %v, want the canonical name", got)
	}
	if got := resolvedField(t, env.srv, vid, "studio")["in_sync"]; got != true {
		t.Errorf("in_sync after the write = %v, want true", got)
	}
}

func TestCascadeFilmStudio_AliasWritesCanonicalName(t *testing.T) {
	env := clearServer(t, canonicalWritebackYAML)
	ctx := context.Background()
	aliasedStudio(t, env.r)
	const path = "/m/scene.mkv"
	vid := seedTaggedStudioVideo(t, env.r, path, "Scene", "Publisher", "Old Studio")
	film, err := env.r.CreateFilm(ctx, "Some Film", 2020)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := env.r.AttachFilmVideo(ctx, film, vid, nil, false); err != nil {
		t.Fatal(err)
	}
	if code, body := cascadePost(t, env.srv, "", film, "manual", "WB"); code != http.StatusAccepted {
		t.Fatalf("cascade status = %d, body = %v", code, body)
	}
	env.drain(t)
	writes := env.writes(path)
	if len(writes) != 1 || !slices.Equal(writes[0].Values, []string{"Warner Bros."}) {
		t.Errorf("writes = %+v, want the canonical name", writes)
	}
}
