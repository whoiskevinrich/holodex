package api_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"holodex/internal/model"
)

const overviewMapping = "fields:\n" +
	"  - canonical: title\n    label: Title\n    sources: [file:title, provider-1:title]\n" +
	"  - canonical: overview\n    label: Overview\n    sources: [file:Comment, provider-1:overview]\n"

// HOLODEX-705: once a provider's overview is in the file and reads back as written, the file is
// its decision. Everything else keeps the choice the owner made.
func TestWrittenOverviewBecomesTheFileChoice(t *testing.T) {
	const text = "First line.\n\nSecond line."
	for _, tc := range []struct {
		name     string
		field    string
		decision map[string]any // sent with the write; nil leaves the stored provider choice
		stored   string
		onFile   string // what the file reads back as
		writeErr error
		during   string // a choice made while the write runs
		want     string
	}{
		{name: "sent with the write", field: "overview", decision: map[string]any{"source": "provider:provider-1"}, onFile: text, want: "file|"},
		{name: "already stored", field: "overview", stored: "provider:provider-1", onFile: text, want: "file|"},
		{name: "reads back different", field: "overview", stored: "provider:provider-1", onFile: "First line.", want: "provider:provider-1|"},
		{name: "not read back", field: "overview", stored: "provider:provider-1", want: "provider:provider-1|"},
		{name: "write failed", field: "overview", stored: "provider:provider-1", onFile: text, writeErr: errors.New("disk full"), want: "provider:provider-1|"},
		{name: "newer choice", field: "overview", stored: "provider:provider-1", onFile: text, during: "provider:provider-2", want: "provider:provider-2|"},
		{name: "custom", field: "overview", decision: map[string]any{"source": "manual", "manual_value": text}, onFile: text, want: "manual|" + text},
		{name: "film", field: "overview", stored: "provider:film:1", onFile: text, want: "provider:film:1|"},
		{name: "undecided", field: "overview", onFile: text, want: ""},
		{name: "another field", field: "title", stored: "provider:provider-1", onFile: text, want: "provider:provider-1|"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			e := clearServer(t, overviewMapping)
			id := onePickVideo(t, e.r, "/m/a.mp4", "Old", "Acme")
			if err := e.r.UpsertEnrichment(ctx, model.EnrichEntityVideo, id, "provider-1", "1", map[string][]string{"overview": {text}, "title": {text}}); err != nil {
				t.Fatal(err)
			}
			if tc.stored != "" {
				if err := e.r.SetDecision(ctx, model.EnrichEntityVideo, id, tc.field, tc.stored, ""); err != nil {
					t.Fatal(err)
				}
			}
			e.writeErr = tc.writeErr
			e.readBack = func(path string) {
				var extra []model.ExtraMetadata
				if tc.onFile != "" {
					extra = append(extra, model.ExtraMetadata{SourceKey: "Comment", Value: tc.onFile})
				}
				if _, err := e.r.UpsertVideo(ctx, &model.Video{FilePath: path, FileSize: 2, Title: text, Container: "MP4",
					FileMtime: time.Now().UTC().Truncate(time.Second)}, extra); err != nil {
					t.Error(err)
				}
				if tc.during != "" {
					if err := e.r.SetDecision(ctx, model.EnrichEntityVideo, id, tc.field, tc.during, ""); err != nil {
						t.Error(err)
					}
				}
			}
			body := map[string]any{"fields": []map[string]any{{"field": tc.field, "values": []string{text}, "source": "provider-1:" + tc.field}}}
			if tc.decision != nil {
				tc.decision["field"] = tc.field
				body["decisions"] = []map[string]any{tc.decision}
			}
			if code, res := rawRequest(t, http.MethodPost, mediaWritebackURL(e.srv.URL, id, ""), body); code != http.StatusAccepted {
				t.Fatalf("writeback = %d %v", code, res)
			}
			e.drain(t)
			if len(e.writes("/m/a.mp4")) == 0 {
				t.Fatal("no write ran")
			}
			if got := saved(t, e.r, id)[tc.field]; got != tc.want {
				t.Errorf("decision = %q, want %q", got, tc.want)
			}
		})
	}
}
