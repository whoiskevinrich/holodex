package api_test

import (
	"context"
	"database/sql"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"holodex/internal/api"
	"holodex/internal/db"
	"holodex/internal/model"
	"holodex/internal/purge"
	"holodex/internal/repo"
	"holodex/internal/settings"
)

// F95 Trash API (testing-strategy §48.6): the limit setting, the Trash read's missing rows,
// the rule panel's outlook and the held-back list.

type missingFixture struct {
	srv *httptest.Server
	r   *repo.Repo
	db  *sql.DB
}

func missingServer(t *testing.T, token string) *missingFixture {
	t.Helper()
	dir := t.TempDir()
	database, err := db.Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	r := repo.New(database)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	h := api.NewHandlers(r, log, nil, filepath.Join(dir, "thumbnails"), nil, nil)
	h.SetAuth(api.NewAuth(token), false)
	grace := 7 * 24 * time.Hour
	h.SetDelete(purge.New(r, purge.Config{Grace: grace}, log), grace)
	st := settings.New(r, purge.SettingKeys()...)
	if err := st.Load(context.Background()); err != nil {
		t.Fatal(err)
	}
	h.SetSettings(st)
	srv := httptest.NewServer(api.Router(log, api.NewHealth(), h, nil))
	t.Cleanup(srv.Close)
	return &missingFixture{srv: srv, r: r, db: database}
}

// video seeds a row missing for days (days < 0: present).
func (f *missingFixture) video(t *testing.T, name string, days int) int64 {
	t.Helper()
	id, err := f.r.UpsertVideo(context.Background(), &model.Video{
		FilePath: "/m/" + name, Title: name, FileMtime: time.Now().UTC().Truncate(time.Second),
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if days >= 0 {
		if _, err := f.db.Exec(`UPDATE videos SET active = 0 WHERE id = ?`, id); err != nil {
			t.Fatal(err)
		}
		if _, err := f.db.Exec(`UPDATE videos SET missing_since = ? WHERE id = ?`,
			time.Now().Add(-time.Duration(days)*24*time.Hour).UTC().Format(time.RFC3339), id); err != nil {
			t.Fatal(err)
		}
	}
	return id
}

// TestMissingTrashSetting: the key defaults to 30, round-trips, refuses bad values, and is
// owner-only (A1).
func TestMissingTrashSetting(t *testing.T) {
	f := missingServer(t, "s3cret")
	url := f.srv.URL + "/api/v1/admin/settings/" + purge.KeyMissingAfterDays

	if code, body := getJSONTok(t, f.srv.URL+"/api/v1/admin/settings", "s3cret"); code != http.StatusOK ||
		body[purge.KeyMissingAfterDays] != "30" {
		t.Errorf("settings = %d %v, want the default 30", code, body)
	}
	for _, bad := range []string{"-1", "x", "1.5", "3651"} {
		if code, _ := reqTokBody(t, http.MethodPut, url, "s3cret", map[string]string{"value": bad}); code != http.StatusUnprocessableEntity {
			t.Errorf("PUT %q = %d, want 422", bad, code)
		}
	}
	if code, body := reqTokBody(t, http.MethodPut, url, "s3cret", map[string]string{"value": " 5 "}); code != http.StatusOK || body["value"] != "5" {
		t.Errorf("PUT 5 = %d %v", code, body)
	}
	if code, _ := reqTokBody(t, http.MethodPut, url, "", map[string]string{"value": "0"}); code != http.StatusUnauthorized {
		t.Errorf("visitor PUT = %d, want 401", code)
	}
	if code := sendTok(t, http.MethodGet, f.srv.URL+"/api/v1/admin/trash/missing", ""); code != http.StatusUnauthorized {
		t.Errorf("visitor GET missing = %d, want 401", code)
	}
}

// TestTrashMissingOutlookAndHeldBack: the rule panel counts due and counting-down work-free
// videos, names the first due date, lists the held-back video with its work, and says nothing
// with the rule off (A2, A3).
func TestTrashMissingOutlookAndHeldBack(t *testing.T) {
	f := missingServer(t, "s3cret")
	f.video(t, "due.mkv", 40)
	f.video(t, "soon1.mkv", 20)
	f.video(t, "soon2.mkv", 20)
	f.video(t, "later.mkv", 5)
	held := f.video(t, "held.mkv", 40)
	f.video(t, "present.mkv", -1)
	if _, err := f.db.Exec(`INSERT INTO playlists (id, name) VALUES (1, 'Mine')`); err != nil {
		t.Fatal(err)
	}
	if _, err := f.db.Exec(`INSERT INTO playlist_videos (playlist_id, video_id, position) VALUES (1, ?, 1)`, held); err != nil {
		t.Fatal(err)
	}

	code, body := getJSONTok(t, f.srv.URL+"/api/v1/admin/trash/missing", "s3cret")
	if code != http.StatusOK {
		t.Fatalf("GET missing = %d", code)
	}
	if body["days"] != float64(30) || body["grace_days"] != float64(7) {
		t.Errorf("days/grace = %v/%v", body["days"], body["grace_days"])
	}
	o, _ := body["outlook"].(map[string]any)
	if o["due"] != float64(1) || o["counting"] != float64(3) || o["next_count"] != float64(2) || o["next"] == nil {
		t.Errorf("outlook = %v, want 1 due, 3 counting, 2 on the next day", o)
	}
	h, _ := body["held"].(map[string]any)
	items, _ := h["items"].([]any)
	if h["total"] != float64(1) || len(items) != 1 {
		t.Fatalf("held = %v, want the one video with a playlist place", h)
	}
	it := items[0].(map[string]any)
	work, _ := it["work"].(map[string]any)
	if it["id"] != float64(held) || work["playlists"] != float64(1) {
		t.Errorf("held item = %v", it)
	}

	url := f.srv.URL + "/api/v1/admin/settings/" + purge.KeyMissingAfterDays
	if code, _ := reqTokBody(t, http.MethodPut, url, "s3cret", map[string]string{"value": "0"}); code != http.StatusOK {
		t.Fatal("set 0")
	}
	_, body = getJSONTok(t, f.srv.URL+"/api/v1/admin/trash/missing", "s3cret")
	h, _ = body["held"].(map[string]any)
	if body["days"] != float64(0) || body["outlook"] != nil || h["total"] != float64(0) {
		t.Errorf("rule off = %v, want no outlook and nothing held back", body)
	}
}

// TestTrashListMarksMissingRows: a video sent to Trash while missing reads as missing with no
// path; an owner-deleted present one keeps its path and no flag (A2, A4).
func TestTrashListMarksMissingRows(t *testing.T) {
	f := missingServer(t, "s3cret")
	gone := f.video(t, "gone.mkv", 40)
	here := f.video(t, "here.mkv", -1)
	for _, id := range []int64{gone, here} {
		if code := sendTok(t, http.MethodDelete, f.srv.URL+"/api/v1/media/"+itoa(id), "s3cret"); code != http.StatusNoContent {
			t.Fatalf("delete %d = %d", id, code)
		}
	}
	_, body := getJSONTok(t, f.srv.URL+"/api/v1/admin/trash", "s3cret")
	items, _ := body["items"].([]any)
	byID := map[float64]map[string]any{}
	for _, raw := range items {
		m := raw.(map[string]any)
		byID[m["id"].(float64)] = m
	}
	g, h := byID[float64(gone)], byID[float64(here)]
	if g["missing"] != true || g["missing_since"] == nil || g["path"] != nil {
		t.Errorf("missing row = %v, want missing with no path", g)
	}
	if h["missing"] != nil || h["path"] != "/m/here.mkv" {
		t.Errorf("present row = %v, want its path and no missing flag", h)
	}
}
