package api_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"holodex/internal/model"
	"holodex/internal/repo"
)

// One request that saves the dialog's choices and queues the write (HOLODEX-699, F36 P1-8,
// testing-strategy §62).

func onePickVideo(t *testing.T, r *repo.Repo, path, title, studio string) int64 {
	t.Helper()
	ctx := context.Background()
	id, err := r.UpsertVideo(ctx, &model.Video{
		FilePath: path, FileSize: 1, Title: title, Container: "MP4",
		FileMtime: time.Now().UTC().Truncate(time.Second),
	}, []model.ExtraMetadata{{SourceKey: "Publisher", Value: studio}})
	if err != nil {
		t.Fatalf("seed video: %v", err)
	}
	if err := r.ReconcileVideoStudios(ctx, id, []string{studio}, nil); err != nil {
		t.Fatalf("link studio: %v", err)
	}
	return id
}

// saved reads a video's stored decisions as field → "source|manual value".
func saved(t *testing.T, r *repo.Repo, id int64) map[string]string {
	t.Helper()
	rows, err := r.DecisionsForEntity(context.Background(), model.EnrichEntityVideo, id)
	if err != nil {
		t.Fatalf("decisions: %v", err)
	}
	out := map[string]string{}
	for _, d := range rows {
		out[d.FieldKey] = d.Source + "|" + d.ManualValue
	}
	return out
}

func TestWritebackDecisions_SavedWithTheJob(t *testing.T) {
	e := studioClearServer(t)
	id := onePickVideo(t, e.r, "/m/a.mp4", "Old", "Acme")
	url := mediaWritebackURL(e.srv.URL, id, "")

	code, body := rawRequest(t, http.MethodPost, url, map[string]any{
		"decisions": []map[string]any{
			{"field": "title", "source": "manual", "manual_value": "New"},
			{"field": "overview", "source": "file"},
			{"field": "studio", "source": "manual", "clear": true},
		},
		"fields": []map[string]any{
			{"field": "title", "values": []string{"New"}, "source": "manual:title"},
			{"field": "studio", "clear": true},
		},
	})
	if code != http.StatusAccepted || body["job_id"] == nil {
		t.Fatalf("save and write = %d %v, want 202 with a job", code, body)
	}
	if got := saved(t, e.r, id); got["title"] != "manual|New" || got["overview"] != "file|" || got["studio"] != "manual|" {
		t.Errorf("decisions = %v", got)
	}
	e.drain(t)
	if len(e.writes("/m/a.mp4")) == 0 {
		t.Error("nothing reached the file")
	}
	studios, err := e.r.StudiosForVideos(context.Background(), []int64{id})
	if err != nil {
		t.Fatal(err)
	}
	if len(studios[id]) != 0 {
		t.Errorf("cleared studio still linked: %v", studios[id])
	}

	// Decisions alone queue nothing.
	other := onePickVideo(t, e.r, "/m/b.mp4", "Other", "Beta")
	code, _ = rawRequest(t, http.MethodPost, mediaWritebackURL(e.srv.URL, other, ""), map[string]any{
		"decisions": []map[string]any{{"field": "title", "source": "file"}},
		"fields":    []any{},
	})
	if code != http.StatusNoContent {
		t.Fatalf("decisions only = %d, want 204", code)
	}
	if got := saved(t, e.r, other); got["title"] != "file|" {
		t.Errorf("decisions = %v", got)
	}
	e.drain(t)
	if w := e.writes("/m/b.mp4"); len(w) != 0 {
		t.Errorf("decisions alone wrote %v", w)
	}
}

func TestWritebackDecisions_RefusedAsAWhole(t *testing.T) {
	e := studioClearServer(t)
	id := onePickVideo(t, e.r, "/m/a.mp4", "Old", "Acme")
	good := map[string]any{"field": "title", "source": "manual", "manual_value": "New"}
	write := []map[string]any{{"field": "title", "values": []string{"New"}, "source": "manual:title"}}

	for name, tc := range map[string]struct {
		decisions []map[string]any
		fields    []map[string]any
		want      int
	}{
		"unknown field":      {[]map[string]any{good, {"field": "nope", "source": "file"}}, write, http.StatusNotFound},
		"unmatched provider": {[]map[string]any{good, {"field": "studio", "source": "provider:tmdb"}}, write, http.StatusBadRequest},
		"decided twice":      {[]map[string]any{good, good}, write, http.StatusBadRequest},
		"blank custom":       {[]map[string]any{good, {"field": "overview", "source": "manual", "manual_value": " "}}, write, http.StatusBadRequest},
		"override":           {[]map[string]any{{"field": "title", "source": "manual", "manual_value": "New", "override": true}}, write, http.StatusBadRequest},
		"bad write entry":    {[]map[string]any{good}, []map[string]any{{"field": "overview", "values": []string{}}}, http.StatusBadRequest},
		"clear not decided":  {[]map[string]any{good}, []map[string]any{{"field": "studio", "clear": true}}, http.StatusBadRequest},
	} {
		t.Run(name, func(t *testing.T) {
			code, body := rawRequest(t, http.MethodPost, mediaWritebackURL(e.srv.URL, id, ""),
				map[string]any{"decisions": tc.decisions, "fields": tc.fields})
			if code != tc.want {
				t.Errorf("status = %d %v, want %d", code, body, tc.want)
			}
			if got := saved(t, e.r, id); len(got) != 0 {
				t.Errorf("saved %v, want nothing", got)
			}
			e.drain(t)
			if w := e.writes("/m/a.mp4"); len(w) != 0 {
				t.Errorf("wrote %v, want nothing", w)
			}
		})
	}
}

func TestWritebackDecisions_CollisionSavesNothing(t *testing.T) {
	e := studioClearServer(t)
	taken := onePickVideo(t, e.r, "/m/taken.mp4", "Taken", "Acme")
	sameStudio := onePickVideo(t, e.r, "/m/s.mp4", "Mine", "Acme")
	sameTitle := onePickVideo(t, e.r, "/m/t.mp4", "Taken", "Beta")
	neither := onePickVideo(t, e.r, "/m/n.mp4", "Mine", "Beta")

	title := map[string]any{"field": "title", "source": "manual", "manual_value": "Taken"}
	studio := map[string]any{"field": "studio", "source": "manual", "manual_value": "Acme"}
	overview := map[string]any{"field": "overview", "source": "file"}
	for name, tc := range map[string]struct {
		id        int64
		path      string
		decisions []map[string]any
	}{
		"title":           {sameStudio, "/m/s.mp4", []map[string]any{overview, title}},
		"studio":          {sameTitle, "/m/t.mp4", []map[string]any{overview, studio}},
		"only both do it": {neither, "/m/n.mp4", []map[string]any{overview, title, studio}},
	} {
		t.Run(name, func(t *testing.T) {
			code, body := rawRequest(t, http.MethodPost, mediaWritebackURL(e.srv.URL, tc.id, ""), map[string]any{
				"decisions": tc.decisions,
				"fields":    []map[string]any{{"field": "title", "values": []string{"Taken"}, "source": "manual:title"}},
			})
			conflict, _ := body["conflict"].(map[string]any)
			if code != http.StatusConflict || conflict == nil || int64(conflict["id"].(float64)) != taken {
				t.Fatalf("status = %d %v, want 409 naming video %d", code, body, taken)
			}
			if got := saved(t, e.r, tc.id); len(got) != 0 {
				t.Errorf("saved %v, want nothing", got)
			}
			e.drain(t)
			if w := e.writes(tc.path); len(w) != 0 {
				t.Errorf("wrote %v, want nothing", w)
			}
		})
	}

	// Moving away on one axis while matching on the other isn't a duplicate.
	code, body := rawRequest(t, http.MethodPost, mediaWritebackURL(e.srv.URL, sameStudio, ""), map[string]any{
		"decisions": []map[string]any{title, {"field": "studio", "source": "manual", "manual_value": "Gamma"}},
	})
	if code != http.StatusNoContent {
		t.Errorf("title taken, studio changed = %d %v, want 204", code, body)
	}
}

// A part chosen in the same request counts, whichever source it names: parts tell two
// otherwise identical videos apart.
func TestWritebackDecisions_CollisionReadsTheChosenPart(t *testing.T) {
	e := clearServer(t, "fields:\n"+
		"  - canonical: title\n    label: Title\n    sources: [file:title]\n"+
		"  - canonical: part\n    label: Part\n    sources: [file:PartNumber]\n")
	ctx := context.Background()
	seed := func(path, title string) int64 {
		id, err := e.r.UpsertVideo(ctx, &model.Video{
			FilePath: path, FileSize: 1, Title: title, Container: "MP4",
			FileMtime: time.Now().UTC().Truncate(time.Second),
		}, []model.ExtraMetadata{{SourceKey: "PartNumber", Value: "1"}})
		if err != nil {
			t.Fatalf("seed video: %v", err)
		}
		return id
	}
	seed("/m/taken.mp4", "Taken")
	mine := seed("/m/mine.mp4", "Mine")
	if err := e.r.SetDecision(ctx, model.EnrichEntityVideo, mine, "part", "manual", "2"); err != nil {
		t.Fatal(err)
	}

	send := func(part map[string]any) int {
		code, _ := rawRequest(t, http.MethodPost, mediaWritebackURL(e.srv.URL, mine, ""), map[string]any{
			"decisions": []map[string]any{{"field": "title", "source": "manual", "manual_value": "Taken"}, part},
		})
		return code
	}
	if code := send(map[string]any{"field": "part", "source": "file"}); code != http.StatusConflict {
		t.Errorf("back to the file's part 1 = %d, want 409", code)
	}
	if got := saved(t, e.r, mine); got["part"] != "manual|2" || got["title"] != "" {
		t.Errorf("a refused request changed the decisions: %v", got)
	}
	if code := send(map[string]any{"field": "part", "source": "manual", "manual_value": "3"}); code != http.StatusNoContent {
		t.Errorf("part 3 = %d, want 204", code)
	}
}

// HOLODEX-700: the read-back learns which choice a written poster came from: the one sent
// with the write, else the stored one. A write with no poster hands it none.
func TestWritebackPoster_CarriesItsDecision(t *testing.T) {
	const url = "https://img.provider-1.example/poster.jpg"
	poster := map[string]any{"field": "poster_url", "values": []string{url}, "source": "provider-1:poster_url"}
	for _, tc := range []struct {
		name string
		body map[string]any
		want *repo.WrittenPoster
	}{
		{"stored", map[string]any{"fields": []any{poster}}, &repo.WrittenPoster{Decided: "provider:provider-1", Value: url}},
		{"sent with the write", map[string]any{"fields": []any{poster}, "decisions": []map[string]any{{"field": "poster_url", "source": "file"}}},
			&repo.WrittenPoster{Decided: "file", Value: url}},
		{"no poster", map[string]any{"fields": []map[string]any{{"field": "title", "values": []string{"New"}, "source": "manual:title"}}}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := clearServer(t, "fields:\n"+
				"  - canonical: title\n    label: Title\n    sources: [file:title]\n"+
				"  - canonical: poster_url\n    label: Poster\n    sources: [provider-1:poster_url]\n")
			id := onePickVideo(t, e.r, "/m/a.mp4", "Old", "Acme")
			if err := e.r.SetDecision(context.Background(), model.EnrichEntityVideo, id, "poster_url", "provider:provider-1", ""); err != nil {
				t.Fatal(err)
			}
			if code, body := rawRequest(t, http.MethodPost, mediaWritebackURL(e.srv.URL, id, ""), tc.body); code != http.StatusAccepted {
				t.Fatalf("writeback = %d %s", code, body)
			}
			e.drain(t)
			e.mu.Lock()
			defer e.mu.Unlock()
			if (e.poster == nil) != (tc.want == nil) || (tc.want != nil && *e.poster != *tc.want) {
				t.Fatalf("poster = %+v, want %+v", e.poster, tc.want)
			}
		})
	}
}
