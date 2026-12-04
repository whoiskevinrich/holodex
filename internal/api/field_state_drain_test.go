package api_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	migsqlite "github.com/golang-migrate/migrate/v4/database/sqlite"
	"github.com/golang-migrate/migrate/v4/source/iofs"

	"holodex/internal/api"
	"holodex/internal/cache"
	"holodex/internal/db"
	"holodex/internal/db/migrations"
	"holodex/internal/extract"
	"holodex/internal/mapping"
	"holodex/internal/model"
	"holodex/internal/repo"
)

// F90 (testing-strategy §44.4): the enriched count as the owner's lists show it, and the
// boot drain that fills entity_field_state.

// enrichedOf GETs an owner list and returns each item's enriched count by its title or name.
func enrichedOf(t *testing.T, base, path string) map[string]any {
	t.Helper()
	code, body := getJSONTok(t, base+"/api/v1/"+path, "s3cret")
	if code != http.StatusOK {
		t.Fatalf("%s: %d %v", path, code, body)
	}
	out := map[string]any{}
	for _, it := range body["items"].([]any) {
		m := it.(map[string]any)
		name, _ := m["name"].(string)
		if name == "" {
			name, _ = m["title"].(string)
		}
		out[name] = m["enriched"]
	}
	return out
}

func (e *rvEnv) enrich(t *testing.T, entityType string, id int64, provider string, fields map[string][]string) {
	t.Helper()
	if err := e.repo.UpsertEnrichment(context.Background(), entityType, id, provider, "x", fields); err != nil {
		t.Fatal(err)
	}
}

// §44 R5, P0-4: two declared providers storing data for one field count that field once.
// The filename provider, `_` keys, images and keys no field maps from add nothing.
func TestEnrichedCountCountsFieldsNotProviders(t *testing.T) {
	e := newFSEnv(t)
	// director also maps from the filename parser and from a `_` key, as a library's mapping may.
	m := strings.Replace(fsMappings, "[fake:director, gone:director, file:Director]",
		"[fake:director, gone:director, filename:director, fake:_internal, file:Director]", 1)
	if err := os.WriteFile(e.mpath, []byte(m), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := e.store.Reload(); err != nil {
		t.Fatal(err)
	}
	e.repo.SetDeclaredProviders([]string{"fake", "gone"})
	// What every video below also carries, none of which counts.
	noise := func(id int64) {
		e.enrich(t, "video", id, extract.Provider, map[string][]string{"director": {"Del Moss"}, "title": {"From the name"}})
		e.enrich(t, "video", id, "fake", map[string][]string{"_internal": {"x"}, "poster_url": {"http://img/p.jpg"}, "tagline": {"x"}})
		e.enrich(t, "video", id, "gone", map[string][]string{"title": {"unmapped for gone"}})
	}
	both := e.video(t, "/m/both.mkv")
	noise(both)
	e.enrich(t, "video", both, "fake", map[string][]string{"director": {"Ann Lee"}})
	e.enrich(t, "video", both, "gone", map[string][]string{"director": {"Bo Diaz"}})
	two := e.video(t, "/m/two.mkv")
	noise(two)
	e.enrich(t, "video", two, "fake", map[string][]string{"title": {"Lost"}})
	e.enrich(t, "video", two, "gone", map[string][]string{"director": {"Bo Diaz"}})
	bare := e.video(t, "/m/bare.mkv")
	noise(bare)

	got := enrichedOf(t, e.srv.URL, "media")
	for title, want := range map[string]float64{"both.mkv": 1, "two.mkv": 2, "bare.mkv": 0} {
		if got[title] != want {
			t.Errorf("video %s enriched = %v, want %v", title, got[title], want)
		}
	}

	// A person: two providers' bio is one field; a headshot, a `_` key, an unmapped key and an
	// undeclared provider's birthdate add nothing.
	var person int64
	if err := e.db.QueryRow(`INSERT INTO people (name) VALUES ('Ann Lee') RETURNING id`).Scan(&person); err != nil {
		t.Fatal(err)
	}
	if _, err := e.db.Exec(`INSERT INTO video_people (video_id, person_id, role) VALUES (?, ?, 'actor')`, both, person); err != nil {
		t.Fatal(err)
	}
	e.enrich(t, model.EnrichEntityPerson, person, "fake", map[string][]string{
		"bio": {"An actor."}, "_internal": {"x"}, "photo": {"http://img/h.jpg"}, "headshot_url": {"http://img/h.jpg"}, "tagline": {"x"},
	})
	e.enrich(t, model.EnrichEntityPerson, person, "gone", map[string][]string{"bio": {"Another bio."}})
	e.enrich(t, model.EnrichEntityPerson, person, "other", map[string][]string{"birthdate": {"1970-01-01"}}) // not declared
	if p := enrichedOf(t, e.srv.URL, "people"); p["Ann Lee"] != float64(1) {
		t.Errorf("person enriched = %v, want 1", p["Ann Lee"])
	}
}

// §44 R5, P0-4: Most and Least enriched over many ties, paged in threes, return every entity
// exactly once, ties in the list's default order (newest first for media, name for people).
func TestEnrichedSortManyTiesPagedInThrees(t *testing.T) {
	e := newFSEnv(t)
	var ids []int64
	for i := range 8 {
		ids = append(ids, e.video(t, fmt.Sprintf("/m/%d.mkv", i)))
	}
	// Two videos with one enriched field; six tie at 0.
	for _, id := range []int64{ids[2], ids[5]} {
		e.enrich(t, "video", id, "fake", map[string][]string{"director": {"Ann Lee"}})
	}
	pageIDs := func(sort string) []int64 {
		t.Helper()
		var out []int64
		for off := 0; off < 9; off += 3 {
			code, body := getJSONTok(t, e.srv.URL+"/api/v1/media?limit=3&sort="+sort+"&offset="+fmt.Sprint(off), "s3cret")
			if code != http.StatusOK || body["total"].(float64) != 8 {
				t.Fatalf("%s offset %d: %d total %v", sort, off, code, body["total"])
			}
			for _, it := range body["items"].([]any) {
				out = append(out, int64(it.(map[string]any)["id"].(float64)))
			}
		}
		return out
	}
	newestFirst := func(in ...int64) []int64 {
		s := slices.Clone(in)
		slices.Sort(s)
		slices.Reverse(s)
		return s
	}
	zeros := newestFirst(ids[0], ids[1], ids[3], ids[4], ids[6], ids[7])
	if got, want := pageIDs("enriched_desc"), append(newestFirst(ids[2], ids[5]), zeros...); !slices.Equal(got, want) {
		t.Errorf("media enriched_desc paged = %v, want %v", got, want)
	}
	if got, want := pageIDs("enriched_asc"), append(slices.Clone(zeros), newestFirst(ids[2], ids[5])...); !slices.Equal(got, want) {
		t.Errorf("media enriched_asc paged = %v, want %v", got, want)
	}

	// People, inserted out of name order so a missing tiebreak shows.
	names := []string{"Gus", "Fay", "Eve", "Dot", "Cal", "Bea", "Al"}
	for _, n := range names {
		var id int64
		if err := e.db.QueryRow(`INSERT INTO people (name) VALUES (?) RETURNING id`, n).Scan(&id); err != nil {
			t.Fatal(err)
		}
		if _, err := e.db.Exec(`INSERT INTO video_people (video_id, person_id, role) VALUES (?, ?, 'actor')`, ids[0], id); err != nil {
			t.Fatal(err)
		}
		if n == "Eve" {
			e.enrich(t, model.EnrichEntityPerson, id, "fake", map[string][]string{"bio": {"x"}})
		}
	}
	var paged []string
	for off := 0; off < 9; off += 3 {
		code, body := getJSONTok(t, e.srv.URL+"/api/v1/people?limit=3&sort=enriched_desc&offset="+fmt.Sprint(off), "s3cret")
		if code != http.StatusOK || body["total"].(float64) != 7 {
			t.Fatalf("people offset %d: %d total %v", off, code, body["total"])
		}
		for _, it := range body["items"].([]any) {
			paged = append(paged, it.(map[string]any)["name"].(string))
		}
	}
	if want := []string{"Eve", "Al", "Bea", "Cal", "Dot", "Fay", "Gus"}; !slices.Equal(paged, want) {
		t.Errorf("people enriched_desc paged = %v, want %v", paged, want)
	}
}

// envOn builds the same server as newFSEnv over an existing database file.
func envOn(t *testing.T, dbPath string) *rvEnv {
	t.Helper()
	database, err := db.Open(dbPath) // migrates to the latest schema, as boot does
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	dir := filepath.Dir(dbPath)
	r := repo.New(database)
	r.SetDeclaredProviders([]string{"fake"})
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	h := api.NewHandlers(r, log, nil, filepath.Join(dir, "thumbnails"), nil, nil)
	h.SetAuth(api.NewAuth("s3cret"), false)
	h.SetFilmsEnabled(true)
	mpath := filepath.Join(dir, "metadata-mappings.yaml")
	if err := os.WriteFile(mpath, []byte(fsMappings), 0o644); err != nil {
		t.Fatal(err)
	}
	store, err := mapping.NewStore(mpath)
	if err != nil {
		t.Fatalf("load mappings: %v", err)
	}
	h.SetMetadataFields(store, cache.Noop{})
	srv := httptest.NewServer(api.Router(log, api.NewHealth(), h, nil))
	t.Cleanup(srv.Close)
	return &rvEnv{srv: srv, h: h, repo: r, db: database, store: store, mpath: mpath}
}

// waitDone waits for the boot drain's done channel.
func waitDone(t *testing.T, done <-chan struct{}) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(20 * time.Second):
		t.Fatal("boot drain did not finish")
	}
}

// fieldStateCount is how many entity_field_state rows one entity has.
func fieldStateCount(t *testing.T, d *sql.DB, entityType string, id int64) int {
	t.Helper()
	var n int
	if err := d.QueryRow(`SELECT COUNT(*) FROM entity_field_state WHERE entity_type = ? AND entity_id = ?`, entityType, id).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// §44 R6, P0-6: a library from before F90, already fully drained, gets entity_field_state
// filled for every video, person and studio by the boot drain after the upgrade.
func TestBootDrainFillsFieldStateAfterUpgrade(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	old, err := sql.Open("sqlite", "file:"+path+"?"+url.Values{"_pragma": []string{"busy_timeout(5000)", "foreign_keys(ON)"}}.Encode())
	if err != nil {
		t.Fatal(err)
	}
	src, err := iofs.New(migrations.FS, ".")
	if err != nil {
		t.Fatal(err)
	}
	driver, err := migsqlite.WithInstance(old, &migsqlite.Config{})
	if err != nil {
		t.Fatal(err)
	}
	m, err := migrate.NewWithInstance("iofs", src, "sqlite", driver)
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Migrate(75); err != nil {
		t.Fatalf("migrate to 0075: %v", err)
	}
	// The library as it stood: a video with a file director, its person and studio, and the
	// dirty set already drained, so only the upgrade can mark them for the cache. Seeded in
	// SQL, not through UpsertVideo: today's repo writes columns a 0075 schema doesn't have.
	var videoID int64
	if err := old.QueryRow(`INSERT INTO videos (file_path, file_size, title, duration_sec, file_mtime, indexed_at, active)
		VALUES ('/m/old.mkv', 1, 'Old', 60, '2023-11-14T22:13:20Z', '2023-11-14T22:13:20Z', 1) RETURNING id`).Scan(&videoID); err != nil {
		t.Fatal(err)
	}
	if _, err := old.Exec(`INSERT INTO video_metadata (video_id, source_key, value) VALUES (?, 'Director', 'Ann Lee')`, videoID); err != nil {
		t.Fatal(err)
	}
	var person, studio int64
	if err := old.QueryRow(`INSERT INTO people (name) VALUES ('Ann Lee') RETURNING id`).Scan(&person); err != nil {
		t.Fatal(err)
	}
	if err := old.QueryRow(`INSERT INTO studios (name) VALUES ('Acme') RETURNING id`).Scan(&studio); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		fmt.Sprintf(`INSERT INTO video_people (video_id, person_id, role) VALUES (%d, %d, 'director')`, videoID, person),
		fmt.Sprintf(`INSERT INTO video_studios (video_id, studio_id) VALUES (%d, %d)`, videoID, studio),
		`DELETE FROM completeness_dirty`,
	} {
		if _, err := old.Exec(q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	if err := old.Close(); err != nil {
		t.Fatal(err)
	}

	e := envOn(t, path)
	waitDone(t, e.h.DrainCompletenessInBackground(context.Background()))
	for _, ent := range []struct {
		typ string
		id  int64
	}{{"video", videoID}, {"person", person}, {"studio", studio}} {
		if n := fieldStateCount(t, e.db, ent.typ, ent.id); n == 0 {
			t.Errorf("%s %d has no entity_field_state rows after the boot drain", ent.typ, ent.id)
		}
	}
	e.want(t, `has:director`, videoID)
	if got, _ := (&namedEnv{rvEnv: e}).list(t, "people?has=name", "s3cret"); !slices.Equal(got, []string{"Ann Lee"}) {
		t.Errorf("people?has=name = %v, want [Ann Lee]", got)
	}
}

// §44 R7, P0-5: while the boot drain runs, owner list reads answer from the cache as it stands
// instead of waiting for the drain; once it ends they reflect every entity. The drain is held
// mid-flight by another connection's write lock, which it waits on while holding writeMu.
func TestListReadsDoNotWaitForTheBootDrain(t *testing.T) {
	e := newFSEnv(t)
	ctx := context.Background()
	var ids []int64
	for i := range 12 {
		ids = append(ids, e.video(t, fmt.Sprintf("/m/%d.mkv", i), tag("Director", "Ann Lee")))
	}
	var person int64
	if err := e.db.QueryRow(`INSERT INTO people (name) VALUES ('Ann Lee') RETURNING id`).Scan(&person); err != nil {
		t.Fatal(err)
	}
	if _, err := e.db.Exec(`INSERT INTO video_people (video_id, person_id, role) VALUES (?, ?, 'director')`, ids[0], person); err != nil {
		t.Fatal(err)
	}

	lock, err := e.db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	if _, err := lock.ExecContext(ctx, `BEGIN IMMEDIATE`); err != nil {
		t.Fatal(err)
	}
	released := false
	release := func() {
		if !released {
			released = true
			if _, err := lock.ExecContext(ctx, `COMMIT`); err != nil {
				t.Fatal(err)
			}
		}
	}
	defer release()

	done := e.h.DrainCompletenessInBackground(ctx)
	time.Sleep(200 * time.Millisecond) // let the drain reach its first write and wait there

	// Each read must come back well inside the 5 s busy timeout the drain is waiting on.
	read := func(path string) map[string]any {
		t.Helper()
		type res struct {
			code int
			body map[string]any
			err  error
		}
		ch := make(chan res, 1)
		go func() { // no t here: FailNow off the test goroutine would only end this one
			req, _ := http.NewRequest(http.MethodGet, e.srv.URL+"/api/v1/"+path, nil)
			req.Header.Set(api.AdminTokenHeader, "s3cret")
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				ch <- res{err: err}
				return
			}
			defer resp.Body.Close()
			var body map[string]any
			_ = json.NewDecoder(resp.Body).Decode(&body)
			ch <- res{code: resp.StatusCode, body: body}
		}()
		select {
		case r := <-ch:
			if r.err != nil {
				t.Fatalf("%s during the drain: %v", path, r.err)
			}
			if r.code != http.StatusOK {
				t.Fatalf("%s during the drain: %d %v", path, r.code, r.body)
			}
			return r.body
		case <-time.After(2 * time.Second):
			release() // unblock the server so the test can end cleanly
			t.Fatalf("%s waited for the boot drain", path)
			return nil
		}
	}
	for _, path := range []string{"media", "media?sort=enriched_desc", "media/ids?expr=" + url.QueryEscape("has:director"), "people"} {
		read(path)
	}
	if body := read("media"); body["total"].(float64) != 12 {
		t.Errorf("media total during the drain = %v, want 12", body["total"])
	}
	select {
	case <-done:
		t.Fatal("the drain finished while its write was held; the reads above proved nothing")
	default:
	}

	release()
	waitDone(t, done)
	if got := numIDs(read("media/ids?expr=" + url.QueryEscape("has:director"))["ids"]); len(got) != len(ids) {
		t.Errorf("has:director after the drain = %d ids, want %d", len(got), len(ids))
	}
	for _, id := range ids {
		if fieldStateCount(t, e.db, "video", id) == 0 {
			t.Errorf("video %d has no entity_field_state rows after the drain", id)
		}
	}
	if fieldStateCount(t, e.db, "person", person) == 0 {
		t.Error("the person has no entity_field_state rows after the drain")
	}
}
