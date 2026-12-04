package mcp

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"

	"holodex/internal/api"
	"holodex/internal/db"
	"holodex/internal/extract"
	"holodex/internal/model"
	"holodex/internal/query"
	"holodex/internal/repo"
)

// §43.5 A5, A2, SEC-12: search_videos refuses a visitor's has: as F87 refuses matched:, over
// HTTP and over stdio, and the owner's matched:any counts only declared providers.
func TestSearchHasOwnerOnlyAndMatchedDeclared(t *testing.T) {
	database, err := db.Open(filepath.Join(t.TempDir(), "mcp.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })
	r := repo.New(database)
	r.SetDeclaredProviders([]string{"provider-1"})
	ctx := context.Background()
	seed(t, r, "/m/a.mkv", "Linked", 120, 1280, nil, nil)
	seed(t, r, "/m/b.mkv", "Named", 60, 1280, nil, nil)
	ids := map[string]int64{}
	for _, title := range []string{"Linked", "Named"} {
		var id int64
		if err := database.QueryRow(`SELECT id FROM videos WHERE title = ?`, title).Scan(&id); err != nil {
			t.Fatal(err)
		}
		ids[title] = id
	}
	if err := r.UpsertEnrichment(ctx, model.EnrichEntityVideo, ids["Linked"], "provider-1", "x", map[string][]string{"title": {"Linked"}}); err != nil {
		t.Fatal(err)
	}
	if err := r.UpsertEnrichment(ctx, model.EnrichEntityVideo, ids["Named"], extract.Provider, "", map[string][]string{"title": {"Named"}}); err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	httpSrv := New(r, log, nil, api.NewAuth(""), false).WithIndex(&fakeIndex{db: database, videoID: ids["Linked"]})
	stdio := New(r, log, nil, api.NewAuth(""), false)

	search := func(s *Server, ctx context.Context, expr string) (*mcp.CallToolResult, searchResponse) {
		t.Helper()
		var req mcp.CallToolRequest
		req.Params.Arguments = map[string]any{"expr": expr}
		res, err := s.searchVideos(ctx, req)
		if err != nil {
			t.Fatalf("%s: %v", expr, err)
		}
		var resp searchResponse
		if !res.IsError {
			if err := json.Unmarshal([]byte(resultText(t, res)), &resp); err != nil {
				t.Fatal(err)
			}
		}
		return res, resp
	}
	visitor, owner := withOwner(ctx, false), withOwner(ctx, true)
	for _, expr := range []string{"has:director", "-has:director", "Linked OR has:director"} {
		if res, _ := search(httpSrv, visitor, expr); !res.IsError || !strings.Contains(resultText(t, res), query.CodeOwnerOnly) {
			t.Errorf("visitor %s over HTTP = %+v, want %s", expr, res, query.CodeOwnerOnly)
		}
		if res, _ := search(stdio, visitor, expr); !res.IsError {
			t.Errorf("visitor %s over stdio ran", expr)
		}
	}
	if res, resp := search(httpSrv, owner, "has:director"); res.IsError || resp.Total != 1 {
		t.Errorf("owner has:director = %+v total %d, want 1", res, resp.Total)
	}

	titles := func(expr string) []string {
		t.Helper()
		res, resp := search(stdio, owner, expr)
		if res.IsError {
			t.Fatalf("owner %s: %s", expr, resultText(t, res))
		}
		var out []string
		for _, it := range resp.Results {
			out = append(out, it.Title)
		}
		return out
	}
	if got := titles("matched:any"); len(got) != 1 || got[0] != "Linked" {
		t.Errorf("owner matched:any = %v, want [Linked]", got)
	}
	if got := titles("-matched:any"); len(got) != 1 || got[0] != "Named" {
		t.Errorf("owner -matched:any = %v, want [Named]", got)
	}
}
