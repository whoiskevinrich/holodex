package api_test

import (
	"bytes"
	"context"
	"database/sql"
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
	"holodex/internal/mapping"
	"holodex/internal/model"
	"holodex/internal/repo"
	"holodex/internal/writeback"
)

// castSetServer seeds one MP4 whose actors mapping reads only file:Cast — the cast is
// written to Artist, so the set row's file side must come from Artist itself (F72 P0-6).
func castSetServer(t *testing.T, token string) (srv *httptest.Server, r *repo.Repo, vid int64, written *[]writeback.FieldWrite, rawDB *sql.DB) {
	t.Helper()
	dir := t.TempDir()
	database, err := db.Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	r = repo.New(database)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))

	mpath := filepath.Join(dir, "metadata-mappings.yaml")
	yaml := "fields:\n  - canonical: actors\n    label: Actors\n    multi: true\n    sources: [file:Cast]\n"
	if err := os.WriteFile(mpath, []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	store, err := mapping.NewStore(mpath)
	if err != nil {
		t.Fatal(err)
	}
	h := api.NewHandlers(r, log, nil, filepath.Join(dir, "thumbnails"), nil, nil)
	h.SetMetadataFields(store, cache.Noop{})
	h.SetAuth(api.NewAuth(token), false)
	written = &[]writeback.FieldWrite{}
	h.SetWriteback(func(_ context.Context, _ string, fields []writeback.FieldWrite) error {
		*written = append(*written, fields...)
		return nil
	})
	srv = httptest.NewServer(api.Router(log, api.NewHealth(), h, nil))
	t.Cleanup(srv.Close)
	return srv, r, upsertCastFile(t, r, "Person One, Person Two", "Person One, Person Two"), written, database
}

// upsertCastFile (re)scans the seeded MP4 with the given Cast (what the mapping reads)
// and Artist (the cast write tag) values; an empty string leaves that tag off the file.
func upsertCastFile(t *testing.T, r *repo.Repo, cast, artist string) int64 {
	t.Helper()
	var extra []model.ExtraMetadata
	if cast != "" {
		extra = append(extra, model.ExtraMetadata{SourceKey: "Cast", Value: cast})
	}
	if artist != "" {
		extra = append(extra, model.ExtraMetadata{SourceKey: "Artist", Value: artist})
	}
	id, err := r.UpsertVideo(context.Background(), &model.Video{
		FilePath: "/m/a.mp4", FileSize: 1, Title: "A", Container: "MP4",
		FileMtime: time.Now().UTC().Truncate(time.Second),
	}, extra)
	if err != nil {
		t.Fatalf("upsert: %v", err)
	}
	return id
}

func curateActor(t *testing.T, base string, vid int64, value, action string) {
	t.Helper()
	body := `{"field":"actors","value":"` + value + `","action":"` + action + `"}`
	resp, err := http.Post(base+"/api/v1/media/"+itoa(vid)+"/curation", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode >= 300 {
		t.Fatalf("curate %s %s: status %d", action, value, resp.StatusCode)
	}
}

type castRow struct {
	items    map[string]string // value → on_file
	fileOnly []string
	inSync   string
	found    bool
}

func fetchCastRow(t *testing.T, base string, vid int64) castRow {
	t.Helper()
	body := fetchTagSetMedia(t, base+"/api/v1/media/"+itoa(vid))
	for _, f := range body.Resolved {
		if !strings.EqualFold(f.Canonical, "actors") {
			continue
		}
		row := castRow{items: map[string]string{}, fileOnly: f.FileOnly, inSync: boolStr(f.InSync), found: true}
		for _, it := range f.Items {
			row.items[it.Value] = boolStr(it.OnFile)
		}
		return row
	}
	return castRow{}
}

// TestGetMedia_CastSetSync covers F72 P0-7 (HOLODEX-650), acceptance 8, 9 and 12: the
// actors row carries Wc against the file's Artist, by person identity.
func TestGetMedia_CastSetSync(t *testing.T) {
	srv, r, vid, _, _ := castSetServer(t, "")
	ctx := context.Background()

	// Matching cast: in sync, every chip on file.
	if row := fetchCastRow(t, srv.URL, vid); row.inSync != "true" || row.items["Person One"] != "true" || len(row.fileOnly) != 0 {
		t.Fatalf("matching cast: %+v, want in_sync true, all on file", row)
	}

	// Add Person Three, remove Person Two (acceptance 9).
	curateActor(t, srv.URL, vid, "Person Three", "add")
	curateActor(t, srv.URL, vid, "Person Two", "suppress")
	row := fetchCastRow(t, srv.URL, vid)
	if row.items["Person One"] != "true" || row.items["Person Three"] != "false" {
		t.Errorf("items = %v, want Person One on file, Person Three not", row.items)
	}
	if _, ok := row.items["Person Two"]; ok {
		t.Errorf("removed Person Two is still in Wc: %v", row.items)
	}
	if !slices.Equal(row.fileOnly, []string{"Person Two"}) || row.inSync != "false" {
		t.Errorf("file_only = %v in_sync = %s, want [Person Two] false", row.fileOnly, row.inSync)
	}

	// An alias of Person One on the file is Person One (acceptance 12).
	if err := r.ReconcileVideoPeople(ctx, vid, []repo.PersonRoleName{{Name: "Person One", Role: "actor"}}, nil); err != nil {
		t.Fatal(err)
	}
	pid, _, err := r.PersonIDByName(ctx, "Person One")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.AddEntityAlias(ctx, model.EnrichEntityPerson, pid, "P. One"); err != nil {
		t.Fatal(err)
	}
	upsertCastFile(t, r, "P. One, Person Three", "P. One, Person Three")
	row = fetchCastRow(t, srv.URL, vid)
	if row.items["Person One"] != "true" || slices.Contains(row.fileOnly, "P. One") {
		t.Errorf("alias on file: items %v file_only %v, want Person One on file and no P. One drop", row.items, row.fileOnly)
	}
}

// TestGetMedia_CastSetSync_EmptyAndUnknown: removing everyone keeps the row so the
// clearing write shows (P0-7d), and an unread file omits every marker (P0-7c).
func TestGetMedia_CastSetSync_EmptyAndUnknown(t *testing.T) {
	srv, r, vid, _, rawDB := castSetServer(t, "")
	upsertCastFile(t, r, "", "Person One")
	row := fetchCastRow(t, srv.URL, vid)
	if !row.found || len(row.items) != 0 || !slices.Equal(row.fileOnly, []string{"Person One"}) || row.inSync != "false" {
		t.Errorf("empty Wc, Artist on file: %+v, want a row with file_only [Person One], in_sync false", row)
	}

	upsertCastFile(t, r, "Person One", "Person One")
	if _, err := rawDB.Exec(`UPDATE videos SET file_cast = NULL WHERE id = ?`, vid); err != nil {
		t.Fatal(err)
	}
	row = fetchCastRow(t, srv.URL, vid)
	if row.inSync != "nil" || row.items["Person One"] != "nil" || row.fileOnly != nil {
		t.Errorf("unknown Fc: %+v, want in_sync, on_file and file_only omitted", row)
	}
}

// TestWritebackMedia_CastIsServerComputed covers F72 P0-8f: the dialog's actors entry is
// replaced by the server's Wc, so a stale list never reaches the file.
func TestWritebackMedia_CastIsServerComputed(t *testing.T) {
	srv, _, vid, written, _ := castSetServer(t, "")
	curateActor(t, srv.URL, vid, "Person Three", "add")
	body := `{"fields":[{"field":"actors","values":["Stale Name"],"source":"curation"}]}`
	resp, err := http.Post(srv.URL+"/api/v1/media/"+itoa(vid)+"/writeback", "application/json", bytes.NewBufferString(body))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode >= 300 {
		t.Fatalf("writeback status %d", resp.StatusCode)
	}
	if len(*written) != 1 || (*written)[0].TagName != "QuickTime:Artist" {
		t.Fatalf("written = %+v, want one QuickTime:Artist write", *written)
	}
	if got := (*written)[0].Values; !slices.Equal(got, []string{"Person One", "Person Two", "Person Three"}) {
		t.Errorf("written cast = %v, want the server's Wc", got)
	}
}

// The cast stamp is owner-only: file_only is the people the owner removed, and removed
// values never reach a visitor (F30.3g).
func TestGetMedia_CastSetSync_VisitorGetsNoMarkers(t *testing.T) {
	srv, r, vid, _, _ := castSetServer(t, "s3cret")
	if err := r.SetCuration(context.Background(), model.EnrichEntityVideo, vid, "actors", "Person Two", "suppress"); err != nil {
		t.Fatal(err)
	}
	row := fetchCastRow(t, srv.URL, vid)
	if row.inSync != "nil" || row.fileOnly != nil || row.items["Person One"] != "nil" {
		t.Errorf("visitor actors row = %+v, want no in_sync, file_only or on_file", row)
	}
}
