package mcp

import (
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mark3labs/mcp-go/mcp"

	"holodex/internal/api"
	"holodex/internal/cache"
	"holodex/internal/db"
	"holodex/internal/mapping"
	"holodex/internal/model"
	"holodex/internal/query"
	"holodex/internal/repo"
)

// F89/F90 P0-9: over stdio this tool has no drain, so it refuses what reads the index or the
// change stamp, mapped fields included, rather than answer from stale values.
// A6: a visitor's search_videos is refused the watch conditions before any SQL.
func TestSearchRefusesWatchConditionsForVisitor(t *testing.T) {
	s, _ := newTestServer(t)
	for _, expr := range []string{`watched:no`, `-watched:no`, `plays:>1`, `played:<7d`} {
		req := mcp.CallToolRequest{}
		req.Params.Arguments = map[string]any{"expr": expr}
		res, err := s.searchVideos(context.Background(), req)
		if err != nil {
			t.Fatalf("%s: %v", expr, err)
		}
		if !res.IsError {
			t.Errorf("%s ran for a visitor", expr)
		}
	}
}

func TestSearchRefusesIndexConditions(t *testing.T) {
	s, _ := newTestServer(t)
	for _, expr := range []string{`updated:<30d`, `released:2026`, `director:x`} {
		req := mcp.CallToolRequest{}
		req.Params.Arguments = map[string]any{"expr": expr}
		res, err := s.searchVideos(context.Background(), req)
		if err != nil {
			t.Fatalf("%s: %v", expr, err)
		}
		if !res.IsError {
			t.Errorf("%s ran", expr)
		}
	}
}

// fakeIndex stands in for the server's catalogue and drain: its drain writes the field-state
// row the real one would, so a has: answer proves the drain ran before the read.
type fakeIndex struct {
	db      *sql.DB
	videoID int64
	drains  int
}

func (f *fakeIndex) QueryFields(context.Context) query.Fields {
	return query.Fields{"director": {Kind: query.KindText, Label: "Director"}}
}

func (f *fakeIndex) ShowTitles(context.Context, []model.Video) error { return nil }

func (f *fakeIndex) DrainForQuery(ctx context.Context, _ query.Node, _ ...repo.MappedFilter) {
	f.drains++
	_, _ = f.db.ExecContext(ctx, `INSERT OR IGNORE INTO entity_field_state (entity_type, entity_id, field_key, shown) VALUES ('video', ?, 'director', 1)`, f.videoID)
}

// §44 A11, P0-9: over HTTP the tool parses with the server's catalogue and drains before an
// index-reading read, so has: answers as /media does; over stdio it refuses, naming /mcp.
func TestSearchHasDrainsOverHTTP(t *testing.T) {
	database, err := db.Open(filepath.Join(t.TempDir(), "mcp.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })
	r := repo.New(database)
	seed(t, r, "/m/a.mkv", "Sunrise", 120, 1280, nil, nil)
	seed(t, r, "/m/b.mkv", "Sunset", 60, 1280, nil, nil)
	ix := &fakeIndex{db: database}
	if err := database.QueryRow(`SELECT id FROM videos WHERE file_path = '/m/a.mkv'`).Scan(&ix.videoID); err != nil {
		t.Fatal(err)
	}
	stdio := New(r, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, api.NewAuth(""), false)
	if res := call(t, stdio.searchVideos, map[string]any{"expr": "has:released"}); !res.IsError || !strings.Contains(resultText(t, res), "/mcp") {
		t.Errorf("stdio has:released = %+v, want a refusal naming /mcp", res)
	}

	s := New(r, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, api.NewAuth(""), false).WithIndex(ix)
	titles := func(expr string) []string {
		t.Helper()
		res := call(t, s.searchVideos, map[string]any{"expr": expr})
		if res.IsError {
			t.Fatalf("%s: %s", expr, resultText(t, res))
		}
		var resp searchResponse
		if err := json.Unmarshal([]byte(resultText(t, res)), &resp); err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, it := range resp.Results {
			out = append(out, it.Title)
		}
		return out
	}
	if got := titles("has:director"); !slices.Equal(got, []string{"Sunrise"}) {
		t.Errorf("has:director = %v, want [Sunrise]", got)
	}
	if got := titles("-has:director"); !slices.Equal(got, []string{"Sunset"}) {
		t.Errorf("-has:director = %v, want [Sunset]", got)
	}
	drains := ix.drains
	titles("Sunrise")
	if ix.drains != drains {
		t.Error("a query that reads no index drained")
	}
}

func newTestServer(t *testing.T) (*Server, *repo.Repo) {
	t.Helper()
	database, err := db.Open(filepath.Join(t.TempDir(), "mcp.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	r := repo.New(database)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	return New(r, log, nil, api.NewAuth(""), false), r
}

func seed(t *testing.T, r *repo.Repo, path, title string, dur, w int, people, tags []string) {
	t.Helper()
	rec := time.Date(2023, 1, 15, 12, 0, 0, 0, time.UTC)
	v := &model.Video{
		FilePath: path, Title: title, Duration: dur, Width: w, Height: w * 9 / 16,
		VideoCodec: "h264", AudioCodec: "aac", BitrateKbps: 5000, Container: "MP4",
		FileMtime: time.Now().UTC().Truncate(time.Second), RecordedAt: &rec,
	}
	for _, p := range people {
		v.People = append(v.People, model.Person{Name: p})
	}
	for _, tg := range tags {
		v.Tags = append(v.Tags, model.Tag{Name: tg})
	}
	ctx := context.Background()
	id, err := r.UpsertVideo(ctx, v, nil)
	if err != nil {
		t.Fatalf("seed %s: %v", path, err)
	}
	// video_people is no longer written by UpsertVideo (F40, ADR-072) — link it via
	// the resolved-derivation path.
	if len(people) > 0 {
		links := make([]repo.PersonRoleName, len(people))
		for i, p := range people {
			links[i] = repo.PersonRoleName{Name: p, Role: "actor"}
		}
		if err := r.ReconcileVideoPeople(ctx, id, links, nil); err != nil {
			t.Fatalf("seed %s: link people: %v", path, err)
		}
	}
}

// call invokes a tool handler directly (bypassing the HTTP/stdio transports that
// normally populate the owner context), as an owner — matching the trusted-caller
// assumption of every existing test. TestGetVideoRedactsForVisitor exercises the
// non-owner path explicitly.
func call(t *testing.T, h func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error), args map[string]any) *mcp.CallToolResult {
	t.Helper()
	var req mcp.CallToolRequest
	req.Params.Arguments = args
	res, err := h(withOwner(context.Background(), true), req)
	if err != nil {
		t.Fatalf("handler error: %v", err)
	}
	return res
}

func resultText(t *testing.T, r *mcp.CallToolResult) string {
	t.Helper()
	for _, c := range r.Content {
		if tc, ok := c.(mcp.TextContent); ok {
			return tc.Text
		}
	}
	t.Fatalf("no text content in result: %+v", r)
	return ""
}

func TestSearchVideos(t *testing.T) {
	s, r := newTestServer(t)
	seed(t, r, "/m/a.mkv", "Sunrise", 120, 3840, []string{"Alice"}, []string{"nature"})
	seed(t, r, "/m/b.mkv", "Sunset", 60, 1280, []string{"Bob"}, []string{"city"})

	// Plain query.
	var resp searchResponse
	if err := json.Unmarshal([]byte(resultText(t, call(t, s.searchVideos, map[string]any{"query": "sun"}))), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Total != 2 || resp.Page != 1 || resp.PageSize != 20 {
		t.Errorf("query: total=%d page=%d size=%d", resp.Total, resp.Page, resp.PageSize)
	}

	// Filter by a person name → one result, resolution classified from width.
	resp = searchResponse{}
	json.Unmarshal([]byte(resultText(t, call(t, s.searchVideos, map[string]any{"people": []any{"Alice"}}))), &resp)
	if resp.Total != 1 || len(resp.Results) != 1 || resp.Results[0].Title != "Sunrise" {
		t.Fatalf("person filter: %+v", resp)
	}
	if resp.Results[0].Resolution != "4K" {
		t.Errorf("resolution = %q, want 4K", resp.Results[0].Resolution)
	}
	if resp.Results[0].People[0] != "Alice" {
		t.Errorf("people = %v", resp.Results[0].People)
	}

	// Unknown person name → empty (AND semantics can't match).
	resp = searchResponse{}
	json.Unmarshal([]byte(resultText(t, call(t, s.searchVideos, map[string]any{"people": []any{"Nobody"}}))), &resp)
	if resp.Total != 0 || len(resp.Results) != 0 {
		t.Errorf("unknown person should be empty: %+v", resp)
	}

	// resolution + date filters.
	resp = searchResponse{}
	json.Unmarshal([]byte(resultText(t, call(t, s.searchVideos, map[string]any{"resolution": "4K", "date_from": "2023-01-01", "date_to": "2023-12-31"}))), &resp)
	if resp.Total != 1 || resp.Results[0].Title != "Sunrise" {
		t.Errorf("resolution+date filter: %+v", resp)
	}
}

func TestGetVideo(t *testing.T) {
	s, r := newTestServer(t)
	seed(t, r, "/m/a.mp4", "Clip", 90, 1920, []string{"Alice"}, []string{"demo"})
	id := "1"

	var d videoDetail
	if err := json.Unmarshal([]byte(resultText(t, call(t, s.getVideo, map[string]any{"id": id}))), &d); err != nil {
		t.Fatal(err)
	}
	if d.Title != "Clip" || d.VideoCodec != "h264" || d.AudioCodec != "aac" || d.Container != "MP4" || d.BitrateKbps != 5000 {
		t.Errorf("detail = %+v", d)
	}
	if d.Resolution != "FHD" {
		t.Errorf("resolution = %q, want FHD", d.Resolution)
	}
	if len(d.People) != 1 || d.People[0].Name != "Alice" {
		t.Errorf("people = %+v", d.People)
	}

	// Unknown id → tool error result (not a transport error).
	res := call(t, s.getVideo, map[string]any{"id": "99999"})
	if !res.IsError {
		t.Errorf("missing id should be an error result")
	}
}

// TestGetVideoRedactsForVisitor confirms get_video blanks file_path/codec/bitrate/
// container, and leaves out the file's size and raw tags (HOLODEX-718), for a
// non-owner caller (HOLODEX-114 follow-up), mirroring the REST API's
// redactFileMetadataForVisitor — without an owner context (as an
// unauthenticated MCP HTTP client would see), while leaving title/people intact.
func TestGetVideoRedactsForVisitor(t *testing.T) {
	s, r := newTestServer(t)
	if _, err := r.UpsertVideo(context.Background(), &model.Video{
		FilePath: "/m/a.mp4", FileSize: 7, Title: "Clip", Width: 1920, Duration: 90,
		VideoCodec: "h264", AudioCodec: "aac", Container: "MP4", BitrateKbps: 5000,
		People: []model.Person{{Name: "Alice"}},
	}, []model.ExtraMetadata{{SourceKey: "Description", Value: "File text"}}); err != nil {
		t.Fatal(err)
	}
	if err := r.ReconcileVideoPeople(context.Background(), 1, []repo.PersonRoleName{{Name: "Alice", Role: "actor"}}, nil); err != nil {
		t.Fatal(err)
	}
	owner := resultText(t, call(t, s.getVideo, map[string]any{"id": "1"}))
	if !strings.Contains(owner, `"file_size":7`) || !strings.Contains(owner, "File text") {
		t.Errorf("the owner's detail lost the size or the raw tags: %s", owner)
	}

	var req mcp.CallToolRequest
	req.Params.Arguments = map[string]any{"id": "1"}
	res, err := s.getVideo(context.Background(), req)
	if err != nil {
		t.Fatalf("handler error: %v", err)
	}

	var d videoDetail
	if err := json.Unmarshal([]byte(resultText(t, res)), &d); err != nil {
		t.Fatal(err)
	}
	if d.FilePath != "" || d.VideoCodec != "" || d.AudioCodec != "" || d.Container != "" || d.BitrateKbps != 0 {
		t.Errorf("non-owner detail should have file metadata redacted: %+v", d)
	}
	if got := resultText(t, res); strings.Contains(got, "file_size") || strings.Contains(got, "metadata") || strings.Contains(got, "File text") {
		t.Errorf("non-owner detail carries the file's size or raw tags: %s", got)
	}
	if d.Title != "Clip" || len(d.People) != 1 || d.People[0].Name != "Alice" {
		t.Errorf("non-owner detail should keep non-file fields: %+v", d)
	}
}

func TestSearchMappedFields(t *testing.T) {
	database, err := db.Open(filepath.Join(t.TempDir(), "mcp.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	r := repo.New(database)

	rec := time.Date(2023, 1, 15, 12, 0, 0, 0, time.UTC)
	v := &model.Video{FilePath: "/m/a.mkv", Title: "Studio Film", Width: 1920, FileMtime: time.Now().UTC().Truncate(time.Second), RecordedAt: &rec}
	ctx := context.Background()
	id, err := r.UpsertVideo(ctx, v, []model.ExtraMetadata{{SourceKey: "Publisher", Value: "Acme"}, {SourceKey: "Album", Value: "Old Film"}})
	if err != nil {
		t.Fatalf("seed: %v", err)
	}
	if err := r.ReconcileVideoStudios(ctx, id, []string{"Acme"}, nil); err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(t.TempDir(), "metadata-mappings.yaml")
	if err := os.WriteFile(path, []byte("fields:\n  - canonical: studio\n    label: Studio\n    sources: [Publisher, Label]\n    filterable: true\n"+
		"  - canonical: collection\n    label: Film\n    sources: [Album]\n    filterable: true\n"+
		"  - canonical: title\n    label: Title\n    sources: [file:title]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	store, err := mapping.NewStore(path)
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	s := New(r, slog.New(slog.NewTextHandler(io.Discard, nil)), store, api.NewAuth(""), false)

	var resp searchResponse
	json.Unmarshal([]byte(resultText(t, call(t, s.searchVideos, map[string]any{"fields": map[string]any{"studio": "Acme"}}))), &resp)
	if resp.Total != 1 || len(resp.Results) != 1 || resp.Results[0].Title != "Studio Film" {
		t.Errorf("studio=Acme: %+v", resp)
	}

	resp = searchResponse{}
	json.Unmarshal([]byte(resultText(t, call(t, s.searchVideos, map[string]any{"fields": map[string]any{"studio": "Other"}}))), &resp)
	if resp.Total != 0 {
		t.Errorf("studio=Other should be empty: %+v", resp)
	}

	// HOLODEX-723: other fields read the resolved-value index, which stdio can't drain.
	film := func(name string) map[string]any { return map[string]any{"fields": map[string]any{"collection": name}} }
	if res := call(t, s.searchVideos, film("Old Film")); !res.IsError || !strings.Contains(resultText(t, res), "/mcp") {
		t.Errorf("stdio collection = %+v, want a refusal naming /mcp", res)
	}

	// Over HTTP a replaced value finds nothing, and both tools give the title the pages show.
	h := api.NewHandlers(r, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, t.TempDir(), nil, nil)
	h.SetMetadataFields(store, cache.Noop{})
	s.WithIndex(h)
	for field, value := range map[string]string{"collection": "New Film", "title": "Shown Title"} {
		if err := r.SetDecision(ctx, model.EnrichEntityVideo, id, field, "manual", value); err != nil {
			t.Fatal(err)
		}
	}
	for name, want := range map[string]int{"Old Film": 0, "New Film": 1} {
		resp = searchResponse{}
		json.Unmarshal([]byte(resultText(t, call(t, s.searchVideos, film(name)))), &resp)
		if resp.Total != want || (want == 1 && resp.Results[0].Title != "Shown Title") {
			t.Errorf("collection=%s: %+v, want %d", name, resp, want)
		}
	}
	// HOLODEX-726: while the video waits to be indexed again, only the owner still finds it by its old value.
	if _, err := database.Exec(`CREATE TRIGGER stuck BEFORE DELETE ON completeness_dirty BEGIN SELECT RAISE(ABORT, 'stuck'); END`); err != nil {
		t.Fatal(err)
	}
	if err := r.SetDecision(ctx, model.EnrichEntityVideo, id, "collection", "manual", "Newer Film"); err != nil {
		t.Fatal(err)
	}
	for owner, want := range map[bool]int{false: 0, true: 1} {
		var req mcp.CallToolRequest
		req.Params.Arguments = film("New Film")
		res, err := s.searchVideos(withOwner(ctx, owner), req)
		if err != nil {
			t.Fatal(err)
		}
		resp = searchResponse{}
		json.Unmarshal([]byte(resultText(t, res)), &resp)
		if resp.Total != want {
			t.Errorf("owner %v: a replaced value found %d, want %d", owner, resp.Total, want)
		}
	}
	if got := resultText(t, call(t, s.getVideo, map[string]any{"id": model.Ref(model.KindVideo, id)})); !strings.Contains(got, "Shown Title") || strings.Contains(got, `"title":"Studio Film"`) {
		t.Errorf("get_video title: %s", got)
	}
}

func TestListPeopleAndTags(t *testing.T) {
	s, r := newTestServer(t)
	seed(t, r, "/m/a.mkv", "A", 60, 1920, []string{"Alice", "Bob"}, []string{"nature"})
	seed(t, r, "/m/b.mkv", "B", 60, 1920, []string{"Alice"}, []string{"nature", "city"})

	var people []namedCount
	json.Unmarshal([]byte(resultText(t, call(t, s.listPeople, map[string]any{"sort": "count"}))), &people)
	if len(people) != 2 || people[0].Name != "Alice" || people[0].VideoCount != 2 {
		t.Errorf("people by count = %+v", people)
	}

	// Substring filter.
	var filtered []namedCount
	json.Unmarshal([]byte(resultText(t, call(t, s.listPeople, map[string]any{"query": "bo"}))), &filtered)
	if len(filtered) != 1 || filtered[0].Name != "Bob" {
		t.Errorf("people query=bo: %+v", filtered)
	}

	var tags []namedCount
	json.Unmarshal([]byte(resultText(t, call(t, s.listTags, map[string]any{"sort": "count"}))), &tags)
	if len(tags) != 2 || tags[0].Name != "nature" || tags[0].VideoCount != 2 {
		t.Errorf("tags by count = %+v", tags)
	}
}

// list_tags counts people as well as videos, and says 0 rather than leaving a count out;
// list_people has no such field.
func TestListTagsCountsPeople(t *testing.T) {
	s, r := newTestServer(t)
	seed(t, r, "/m/a.mkv", "A", 60, 1920, []string{"Alice"}, []string{"nature"})
	alice, ok, err := r.PersonIDByName(context.Background(), "Alice")
	if err != nil || !ok {
		t.Fatalf("find Alice: ok=%v err=%v", ok, err)
	}
	if _, err := r.AttachTagToPerson(context.Background(), alice, "comedian"); err != nil {
		t.Fatal(err)
	}

	want := `[{"id":2,"ref":"tag:2","name":"comedian","video_count":0,"people_count":1},` +
		`{"id":1,"ref":"tag:1","name":"nature","video_count":1,"people_count":0}]`
	if got := resultText(t, call(t, s.listTags, nil)); got != want {
		t.Errorf("list_tags = %s\nwant %s", got, want)
	}
	want = `[{"id":1,"ref":"person:1","name":"Alice","video_count":1}]`
	if got := resultText(t, call(t, s.listPeople, nil)); got != want {
		t.Errorf("list_people = %s\nwant %s", got, want)
	}
}

// get_video takes the `video:N` reference every result carries as well as a
// bare id; a foreign kind is rejected naming the expected one (F60 RD1).
func TestGetVideoAcceptsRef(t *testing.T) {
	s, r := newTestServer(t)
	seed(t, r, "/m/a.mp4", "Clip", 90, 1920, []string{"Alice"}, []string{"demo"})

	bare := resultText(t, call(t, s.getVideo, map[string]any{"id": "1"}))
	ref := resultText(t, call(t, s.getVideo, map[string]any{"id": "video:1"}))
	if bare != ref {
		t.Errorf("ref body differs from bare body\nbare: %s\nref:  %s", bare, ref)
	}
	var d videoDetail
	if err := json.Unmarshal([]byte(bare), &d); err != nil {
		t.Fatal(err)
	}
	if d.Ref != "video:1" || len(d.People) != 1 || d.People[0].Ref != "person:1" || len(d.Tags) != 1 || d.Tags[0].Ref != "tag:1" {
		t.Errorf("detail refs = %q people=%+v tags=%+v", d.Ref, d.People, d.Tags)
	}

	res := call(t, s.getVideo, map[string]any{"id": "person:1"})
	if !res.IsError || resultText(t, res) != "expected a video ref, got person:1" {
		t.Errorf("person:1 → %+v", res)
	}

	var items []namedCount
	if err := json.Unmarshal([]byte(resultText(t, call(t, s.listPeople, map[string]any{}))), &items); err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Ref != "person:1" {
		t.Errorf("list_people = %+v, want ref person:1", items)
	}
	var search searchResponse
	if err := json.Unmarshal([]byte(resultText(t, call(t, s.searchVideos, map[string]any{}))), &search); err != nil {
		t.Fatal(err)
	}
	if len(search.Results) != 1 || search.Results[0].Ref != "video:1" {
		t.Errorf("search_videos = %+v, want ref video:1", search.Results)
	}
}

// F102: an actor's Always tag finds and counts a video here as in the app, and get_video says
// nothing of whose it is.
func TestAlwaysTagsReachVideos(t *testing.T) {
	s, r := newTestServer(t)
	ctx := context.Background()
	seed(t, r, "/m/a.mkv", "A", 60, 1920, []string{"Alice"}, []string{"nature"})
	alice, ok, err := r.PersonIDByName(ctx, "Alice")
	if err != nil || !ok {
		t.Fatalf("find Alice: ok=%v err=%v", ok, err)
	}
	for _, name := range []string{"comedian", "singer"} {
		tag, err := r.AttachTagToPerson(ctx, alice, name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := r.SetPersonTagAlways(ctx, alice, tag.ID, name == "comedian"); err != nil {
			t.Fatal(err)
		}
	}
	if got := resultText(t, call(t, s.listTags, nil)); !strings.Contains(got, `"name":"comedian","video_count":1`) || !strings.Contains(got, `"name":"singer","video_count":0`) {
		t.Errorf("list_tags = %s, want comedian on 1 video and singer on none", got)
	}
	for args, want := range map[string]string{"comedian": `"total":1`, "singer": `"total":0`} {
		if got := resultText(t, call(t, s.searchVideos, map[string]any{"tags": []any{args}})); !strings.Contains(got, want) {
			t.Errorf("search for %s = %s, want %s", args, got, want)
		}
	}
	got := resultText(t, call(t, s.getVideo, map[string]any{"id": "1"}))
	if !strings.Contains(got, `"name":"comedian"`) || strings.Contains(got, "singer") || strings.Contains(got, `"source"`) {
		t.Errorf("get_video = %s, want comedian with no source, and no singer", got)
	}
}
