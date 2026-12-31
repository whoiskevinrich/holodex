package api_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"holodex/internal/api"
	"holodex/internal/cache"
	"holodex/internal/db"
	"holodex/internal/mapping"
	"holodex/internal/model"
	"holodex/internal/repo"
	"holodex/internal/writeback"
	"holodex/internal/writequeue"
)

// F98 (HOLODEX-690): saving an actor's tags to a video's file. testing-strategy §58.
//
// personTagLib runs the real API, queue and database over pretend files that hold only a
// Genre list, and reads each file back after a write the way the scanner does.
type personTagLib struct {
	t     *testing.T
	r     *repo.Repo
	db    *sql.DB
	srv   *httptest.Server
	mu    sync.Mutex
	files map[string][]string
	fail  bool // the next writes fail
}

const ptToken = "owner-token"

func newPersonTagLib(t *testing.T) *personTagLib {
	t.Helper()
	dir := t.TempDir()
	database, err := db.Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	l := &personTagLib{t: t, r: repo.New(database), db: database, files: map[string][]string{}}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))

	q := writequeue.New(l.r, func(_ context.Context, path string, fields []writeback.FieldWrite) error {
		l.mu.Lock()
		defer l.mu.Unlock()
		if l.fail {
			return errors.New("disk full")
		}
		for _, f := range fields {
			if f.TagName == "Genre" {
				l.files[path] = slices.Clone(f.Values)
			}
		}
		return nil
	}, log, 1, "")
	q.SetPostWrite(func(_ context.Context, _ int64, path string, _ *repo.WrittenPoster) { l.rescan(path) })
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	q.Start(ctx)

	mpath := filepath.Join(dir, "metadata-mappings.yaml")
	if err := os.WriteFile(mpath, []byte("fields:\n  - canonical: genres\n    label: Tags\n    multi: true\n    sources: [provider-1:genres]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	store, err := mapping.NewStore(mpath)
	if err != nil {
		t.Fatal(err)
	}
	h := api.NewHandlers(l.r, log, nil, filepath.Join(dir, "thumbnails"), nil, nil)
	h.SetMetadataFields(store, cache.Noop{})
	h.SetWriteQueue(q)
	h.SetAuth(api.NewAuth(ptToken), false)
	l.srv = httptest.NewServer(api.Router(log, api.NewHealth(), h, nil))
	t.Cleanup(l.srv.Close)
	return l
}

// rescan reads path's Genre list into the library, creating the video the first time.
func (l *personTagLib) rescan(path string) int64 {
	l.t.Helper()
	l.mu.Lock()
	v := &model.Video{FilePath: path, FileSize: 1, Title: filepath.Base(path), Container: "Matroska",
		FileMtime: time.Now().UTC().Truncate(time.Second)}
	for _, g := range l.files[path] {
		v.Tags = append(v.Tags, model.Tag{Name: g})
	}
	l.mu.Unlock()
	id, err := l.r.UpsertVideo(context.Background(), v, nil)
	if err != nil {
		l.t.Errorf("rescan %s: %v", path, err)
	}
	return id
}

func (l *personTagLib) video(path string, genres ...string) int64 {
	l.mu.Lock()
	l.files[path] = genres
	l.mu.Unlock()
	return l.rescan(path)
}

func (l *personTagLib) exec(q string, args ...any) {
	l.t.Helper()
	if _, err := l.db.Exec(q, args...); err != nil {
		l.t.Fatalf("%s: %v", q, err)
	}
}

// actor adds a person to a video's cast, with tags as Always.
func (l *personTagLib) actor(name string, videoID int64, tags ...string) int64 {
	l.t.Helper()
	l.exec(`INSERT OR IGNORE INTO people (name) VALUES (?)`, name)
	var id int64
	if err := l.db.QueryRow(`SELECT id FROM people WHERE name = ?`, name).Scan(&id); err != nil {
		l.t.Fatal(err)
	}
	l.exec(`INSERT INTO video_people (video_id, person_id, role) VALUES (?, ?, 'actor')`, videoID, id)
	for _, tag := range tags {
		if _, err := l.r.AttachTagToPerson(context.Background(), id, tag); err != nil {
			l.t.Fatal(err)
		}
		l.setAlways(id, tag, true)
	}
	return id
}

func (l *personTagLib) setAlways(personID int64, tag string, on bool) {
	l.t.Helper()
	if _, err := l.r.SetPersonTagAlways(context.Background(), personID, l.tagID(tag), on); err != nil {
		l.t.Fatal(err)
	}
}

func (l *personTagLib) tagID(name string) int64 {
	l.t.Helper()
	id, ok, err := l.r.LookupEntityIDByName(context.Background(), model.EntityTag, name)
	if err != nil || !ok {
		l.t.Fatalf("tag %q: ok=%v err=%v", name, ok, err)
	}
	return id
}

func (l *personTagLib) req(method, path, token string, body any, want int) map[string]any {
	l.t.Helper()
	buf, _ := json.Marshal(body)
	req, _ := http.NewRequest(method, l.srv.URL+"/api/v1"+path, strings.NewReader(string(buf)))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set(api.AdminTokenHeader, token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		l.t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	if resp.StatusCode != want {
		l.t.Fatalf("%s %s = %d %v, want %d", method, path, resp.StatusCode, out, want)
	}
	return out
}

// setSwitches sets a tag's switches; nil leaves one alone.
func (l *personTagLib) setSwitches(tag string, body map[string]any) map[string]any {
	l.t.Helper()
	return l.req(http.MethodPatch, "/tags/"+itoa(l.tagID(tag))+"/writeback", ptToken, body, http.StatusOK)["tag"].(map[string]any)
}

func (l *personTagLib) saveFromActors(tag string, on bool) {
	l.t.Helper()
	l.setSwitches(tag, map[string]any{"from_people": on})
}

func (l *personTagLib) drain() {
	l.t.Helper()
	waitQueueDrained(l.t, l.r)
	// A claimed job isn't pending; its row goes when it is finished.
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		var n int
		if err := l.db.QueryRow(`SELECT COUNT(*) FROM writeback_queue WHERE status IN ('pending', 'running')`).Scan(&n); err != nil {
			l.t.Fatal(err)
		}
		if n == 0 {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	l.t.Fatal("the queue did not drain")
}

func (l *personTagLib) write(videoID int64) {
	l.t.Helper()
	// The client's values must not matter: the server works out the set.
	l.req(http.MethodPost, "/media/"+itoa(videoID)+"/writeback", ptToken, map[string]any{
		"fields": []map[string]any{{"field": "genres", "values": []string{"client-value"}, "person": []string{"client-person"}}},
	}, http.StatusAccepted)
	l.drain()
}

func (l *personTagLib) wantFile(path string, want ...string) {
	l.t.Helper()
	l.mu.Lock()
	got := slices.Clone(l.files[path])
	l.mu.Unlock()
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		l.t.Errorf("%s holds %v, want %v", path, got, want)
	}
}

func (l *personTagLib) wantOwn(videoID int64, want ...string) {
	l.t.Helper()
	v, _, err := l.r.GetVideo(context.Background(), videoID)
	if err != nil {
		l.t.Fatal(err)
	}
	got := []string{}
	for _, t := range v.Tags {
		if t.Source != model.TagSourcePerson {
			got = append(got, t.Name)
		}
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		l.t.Errorf("the video's own tags are %v, want %v", got, want)
	}
}

func (l *personTagLib) detail(videoID int64, token string) map[string]any {
	l.t.Helper()
	return l.req(http.MethodGet, "/media/"+itoa(videoID), token, nil, http.StatusOK)
}

func genresRow(detail map[string]any) map[string]any {
	for _, f := range detail["resolved"].([]any) {
		if row := f.(map[string]any); row["canonical"] == "genres" {
			return row
		}
	}
	return nil
}

// P0-2, P0-3, P0-4: the spec's example, start to finish.
func TestPersonFileTags_SpecExample(t *testing.T) {
	l := newPersonTagLib(t)
	const path = "/m/a.mkv"
	vid := l.video(path, "heist")
	one := l.actor("Actor One", vid, "british", "blonde")
	l.saveFromActors("british", true)
	l.wantFile(path, "heist") // changing a switch writes nothing

	l.write(vid)
	l.wantFile(path, "heist", "british")
	l.wantOwn(vid, "heist")
	l.rescan(path)
	l.wantOwn(vid, "heist")

	if err := l.r.DetachTagFromPerson(context.Background(), one, l.tagID("british")); err != nil {
		t.Fatal(err)
	}
	l.rescan(path)
	l.wantOwn(vid, "heist")
	l.write(vid)
	l.wantFile(path, "heist")
	l.wantOwn(vid, "heist")
}

// P0-1's table: which files a tag reaches, for each pair of settings.
func TestPersonFileTags_SwitchTable(t *testing.T) {
	for _, tc := range []struct {
		name              string
		video, actor      bool
		tagged, fromActor bool // saved to a video with the tag; to one with an actor who has it
	}{
		{"on off", true, false, true, false},
		{"on on", true, true, true, true},
		{"off on", false, true, false, true},
		{"off off", false, false, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			l := newPersonTagLib(t)
			tagged := l.video("/m/tagged.mkv", "british")
			cast := l.video("/m/cast.mkv")
			both := l.video("/m/both.mkv", "british")
			l.actor("Actor One", cast, "british")
			l.exec(`INSERT INTO video_people (video_id, person_id, role) SELECT ?, id, 'actor' FROM people`, both)
			l.setSwitches("british", map[string]any{"enabled": tc.video, "from_people": tc.actor})
			for _, v := range []int64{tagged, cast, both} {
				l.write(v)
				l.write(v) // the second write sees what the first left behind
			}
			for path, want := range map[string]bool{
				"/m/tagged.mkv": tc.tagged, "/m/cast.mkv": tc.fromActor, "/m/both.mkv": tc.tagged || tc.fromActor,
			} {
				if want {
					l.wantFile(path, "british")
				} else {
					l.wantFile(path)
				}
			}
			l.wantOwn(tagged, "british")
			l.wantOwn(cast)
			l.wantOwn(both, "british")
		})
	}
}

// P0-1: the defaults, that each switch keeps its value when the other changes, and who sees them.
func TestPersonFileTags_Switches(t *testing.T) {
	l := newPersonTagLib(t)
	vid := l.video("/m/a.mkv", "heist")
	l.actor("Actor One", vid, "british")
	tag := l.req(http.MethodGet, "/tags/"+itoa(l.tagID("british")), ptToken, nil, http.StatusOK)["tag"].(map[string]any)
	if tag["writeback_enabled"] != true || tag["writeback_from_people"] != false {
		t.Errorf("a new tag has switches %v / %v, want on / off", tag["writeback_enabled"], tag["writeback_from_people"])
	}
	tag = l.setSwitches("british", map[string]any{"from_people": true})
	if tag["writeback_enabled"] != true || tag["writeback_from_people"] != true {
		t.Errorf("after the actor switch: %v", tag)
	}
	tag = l.setSwitches("british", map[string]any{"enabled": false})
	if tag["writeback_enabled"] != false || tag["writeback_from_people"] != true {
		t.Errorf("after the video switch: %v", tag)
	}
	// The bulk action changes only the video switch.
	l.req(http.MethodPatch, "/tags/writeback", ptToken, map[string]any{"tag_ids": []int64{l.tagID("british")}, "enabled": true}, http.StatusNoContent)
	got, err := l.r.GetTag(context.Background(), l.tagID("british"))
	if err != nil {
		t.Fatal(err)
	}
	if !got.WritebackEnabled || !*got.WritebackFromPeople {
		t.Errorf("after the bulk action: %+v", got)
	}

	l.req(http.MethodPatch, "/tags/"+itoa(got.ID)+"/writeback", ptToken, map[string]any{}, http.StatusBadRequest)
	l.req(http.MethodPatch, "/tags/"+itoa(got.ID)+"/writeback", "", map[string]any{"from_people": false}, http.StatusUnauthorized)
	visitor := l.req(http.MethodGet, "/tags/"+itoa(got.ID), "", nil, http.StatusOK)["tag"].(map[string]any)
	for _, k := range []string{"writeback_from_people", "writeback_counts"} {
		if _, ok := visitor[k]; ok {
			t.Errorf("a visitor sees %s", k)
		}
	}
}

// P0-1: a parent and its child each follow their own switch. P0-2: written once, whoever has it.
func TestPersonFileTags_WrittenOnceAndByItsOwnSwitch(t *testing.T) {
	l := newPersonTagLib(t)
	const path = "/m/a.mkv"
	vid := l.video(path, "comedy")
	l.actor("Actor One", vid, "british", "comedy")
	l.actor("Actor Two", vid, "british")
	l.exec(`INSERT INTO people (name) VALUES ('Director')`)
	l.exec(`INSERT INTO video_people (video_id, person_id, role) SELECT ?, id, 'director' FROM people WHERE name = 'Director'`, vid)
	l.exec(`INSERT INTO tags (name) VALUES ('european'), ('meticulous')`)
	l.exec(`UPDATE tags SET parent_tag_id = (SELECT id FROM tags WHERE name = 'european') WHERE name = 'british'`)
	l.exec(`INSERT INTO person_tags (person_id, tag_id, always) SELECT p.id, t.id, 1 FROM people p, tags t WHERE p.name = 'Director' AND t.name = 'meticulous'`)
	for _, n := range []string{"british", "comedy", "meticulous"} {
		l.saveFromActors(n, true)
	}
	l.write(vid)
	l.wantFile(path, "british", "comedy")
	l.wantOwn(vid, "comedy")

	// The parent's switch alone: saved because an actor has its child tag, and synced for it.
	tag := l.setSwitches("european", map[string]any{"from_people": true})
	if n := tag["writeback_counts"].(map[string]any)["from_actors"]; n != 1.0 {
		t.Errorf("a parent's sync reaches %v videos through actors, want 1", n)
	}
	l.saveFromActors("british", false)
	l.write(vid)
	l.wantFile(path, "european", "comedy")
	l.wantOwn(vid, "comedy")
}

// P0-4: each reason a tag stops being saved takes it off at the next write.
func TestPersonFileTags_ComesOff(t *testing.T) {
	for name, stop := range map[string]func(l *personTagLib, vid int64){
		"removed from the cast": func(l *personTagLib, vid int64) { l.exec(`DELETE FROM video_people WHERE video_id = ?`, vid) },
		"switch turned off":     func(l *personTagLib, _ int64) { l.saveFromActors("british", false) },
		"tag deleted":           func(l *personTagLib, _ int64) { l.exec(`DELETE FROM tags WHERE name = 'british'`) },
	} {
		t.Run(name, func(t *testing.T) {
			l := newPersonTagLib(t)
			vid := l.video("/m/a.mkv", "heist")
			l.actor("Actor One", vid, "british")
			l.saveFromActors("british", true)
			l.write(vid)
			l.wantFile("/m/a.mkv", "heist", "british")
			stop(l, vid)
			l.rescan("/m/a.mkv") // must not bring the tag back as the video's own
			l.wantOwn(vid, "heist")
			l.write(vid)
			l.wantFile("/m/a.mkv", "heist")
		})
	}
}

// P0-3: a failed write leaves the video's own tags alone, and a later one still works.
func TestPersonFileTags_FailedWrite(t *testing.T) {
	l := newPersonTagLib(t)
	vid := l.video("/m/a.mkv", "heist", "british")
	l.actor("Actor One", vid, "british")
	l.setSwitches("british", map[string]any{"enabled": false, "from_people": true})
	l.mu.Lock()
	l.fail = true
	l.mu.Unlock()
	l.write(vid)
	l.rescan("/m/a.mkv")
	l.wantOwn(vid, "heist", "british")
	l.mu.Lock()
	l.fail = false
	l.mu.Unlock()
	l.write(vid)
	l.wantFile("/m/a.mkv", "heist", "british")
	l.wantOwn(vid, "heist", "british")
}

// P0-5: search, counts and completeness are the same before and after a tag is saved.
func TestPersonFileTags_NothingElseChanges(t *testing.T) {
	l := newPersonTagLib(t)
	vid := l.video("/m/a.mkv") // no tags of its own
	l.actor("Actor One", vid, "british")
	british := l.tagID("british")
	state := func() string {
		d := l.detail(vid, ptToken)
		byTag := l.req(http.MethodGet, "/media?tag="+itoa(british), ptToken, nil, http.StatusOK)
		tag := l.req(http.MethodGet, "/tags/"+itoa(british), ptToken, nil, http.StatusOK)["tag"].(map[string]any)
		buf, _ := json.Marshal([]any{d["completeness"], byTag["total"], tag["video_count"], tag["file_tagged_count"]})
		return string(buf)
	}
	before := state()
	l.saveFromActors("british", true)
	if got := state(); got != before {
		t.Errorf("turning the switch on changed %s to %s", before, got)
	}
	l.write(vid)
	l.wantFile("/m/a.mkv", "british")
	if got := state(); got != before {
		t.Errorf("saving the tag changed %s to %s", before, got)
	}
}

// tagNamed is the video's tag called name in a detail read, or nil.
func tagNamed(detail map[string]any, name string) map[string]any {
	tags, _ := detail["video"].(map[string]any)["tags"].([]any)
	for _, t := range tags {
		if tag := t.(map[string]any); tag["name"] == name {
			return tag
		}
	}
	return nil
}

// P0-6: what the owner's video page and dialog get, through each state. british is on the
// video as its actors' tag (F102); european is only on the file, as british's parent.
func TestPersonFileTags_OwnerDetail(t *testing.T) {
	l := newPersonTagLib(t)
	vid := l.video("/m/a.mkv", "comedy")
	l.actor("Mara Ellison", vid, "british", "comedy")
	l.actor("Jon Reyes", vid, "british")
	l.exec(`INSERT INTO tags (name) VALUES ('european')`)
	l.exec(`UPDATE tags SET parent_tag_id = (SELECT id FROM tags WHERE name = 'european') WHERE name = 'british'`)
	l.saveFromActors("european", true)
	l.saveFromActors("comedy", true)

	list := func() []any { got, _ := l.detail(vid, ptToken)["person_file_tags"].([]any); return got }
	check := func(when string, saved, onFile, inSync bool, people int) {
		t.Helper()
		got := list()
		if len(got) != 1 {
			t.Fatalf("%s: person_file_tags = %v, want european alone (the others are the video's tags)", when, got)
		}
		tag := got[0].(map[string]any)
		if tag["name"] != "european" || tag["saved"] != saved || tag["on_file"] != onFile || len(tag["people"].([]any)) != people {
			t.Errorf("%s: %v, want saved=%v on_file=%v people=%d", when, tag, saved, onFile, people)
		}
		if row := genresRow(l.detail(vid, ptToken)); row["in_sync"] != inSync || row["write_target"] == nil {
			t.Errorf("%s: genres row = %v, want in_sync=%v and a write target", when, row, inSync)
		}
	}
	check("before the write", true, false, false, 2)
	d := l.detail(vid, ptToken)
	items := genresRow(d)["items"].([]any)
	if last := items[len(items)-1].(map[string]any); last["value"] != "european" || last["sources"].([]any)[0] != "person" {
		t.Errorf("the dialog's items = %v, want european marked as a person's", items)
	}
	if own := tagNamed(d, "comedy"); own["source"] != "file" || len(own["from_people"].([]any)) != 1 {
		t.Errorf("comedy = %v, want the file's, naming the actor who also has it", own)
	}
	if tag := tagNamed(d, "british"); tag["source"] != "person" || tag["written"] != false || tag["on_file"] != false || len(tag["from_people"].([]any)) != 2 {
		t.Errorf("british = %v, want two actors', not written with its switch off", tag)
	}

	l.write(vid)
	check("after the write", true, true, true, 2)
	l.saveFromActors("european", false)
	check("after the switch is off", false, true, false, 0)
	l.write(vid)
	if got := list(); len(got) != 0 {
		t.Errorf("after it came off: %v", got)
	}
	l.saveFromActors("british", true)
	l.write(vid)
	if tag := tagNamed(l.detail(vid, ptToken), "british"); tag["written"] != true || tag["on_file"] != true || len(list()) != 0 {
		t.Errorf("a saved tag of the video = %v, want written and on the file, and not listed again: %v", tag, list())
	}

	bare := l.video("/m/bare.mkv")
	l.actor("Mara Ellison", bare, "singer")
	l.saveFromActors("singer", true)
	if row := genresRow(l.detail(bare, ptToken)); row["winning_source"] != "tag:genres" {
		t.Errorf("with only an actor's tag: row = %v, want winning_source tag:genres", row)
	}
}

// P0-6: a visitor gets no trace of what is written for an actor, nor of whose a tag is. An
// Always tag's name is theirs to see (F102 P0-10): british is the video's, european is not.
func TestPersonFileTags_VisitorSeesNothing(t *testing.T) {
	l := newPersonTagLib(t)
	vid := l.video("/m/a.mkv", "comedy")
	l.actor("Actor One", vid, "british", "comedy")
	l.exec(`INSERT INTO tags (name) VALUES ('european')`)
	l.exec(`UPDATE tags SET parent_tag_id = (SELECT id FROM tags WHERE name = 'european') WHERE name = 'british'`)
	l.saveFromActors("comedy", true)
	l.saveFromActors("european", true)
	before, _ := json.Marshal(l.detail(vid, "")["resolved"])
	l.saveFromActors("british", true)
	for _, step := range []string{"pending", "on the file", "no longer saved"} {
		switch step {
		case "on the file":
			l.write(vid)
		case "no longer saved":
			l.saveFromActors("british", false)
			l.saveFromActors("european", false)
		}
		d := l.detail(vid, "")
		delete(d["video"].(map[string]any), "people")
		all, _ := json.Marshal(d)
		if strings.Contains(string(all), "european") || strings.Contains(string(all), "from_people") || strings.Contains(string(all), "person") {
			t.Errorf("%s: a visitor's read tells what comes from an actor: %s", step, all)
		}
		if tagNamed(d, "british") == nil {
			t.Errorf("%s: a visitor doesn't get the video's british", step)
		}
		if now, _ := json.Marshal(d["resolved"]); string(now) != string(before) {
			t.Errorf("%s: a visitor's fields changed from %s to %s", step, before, now)
		}
	}
}

// P0-7: which videos a sync writes, the counts shown first, and the clean-up after "off".
func TestPersonFileTags_Sync(t *testing.T) {
	l := newPersonTagLib(t)
	l.video("/m/own.mkv", "british")
	cast := l.video("/m/cast.mkv", "heist")
	both := l.video("/m/both.mkv", "british")
	l.video("/m/other.mkv", "heist")
	l.actor("Actor One", cast, "british")
	l.exec(`INSERT INTO video_people (video_id, person_id, role) SELECT ?, id, 'actor' FROM people`, both)

	counts := func(tag map[string]any, tagged, actors, leaving float64) {
		t.Helper()
		c := tag["writeback_counts"].(map[string]any)
		if c["tagged"] != tagged || c["from_actors"] != actors || c["leaving"] != leaving {
			t.Errorf("counts = %v, want %v/%v/%v", c, tagged, actors, leaving)
		}
	}
	sync := func(want float64) {
		t.Helper()
		got := l.req(http.MethodPost, "/tags/"+itoa(l.tagID("british"))+"/writeback/sync", ptToken, nil, http.StatusAccepted)
		if got["enqueued"] != want {
			t.Errorf("enqueued %v, want %v", got["enqueued"], want)
		}
		l.drain()
	}
	counts(l.setSwitches("british", map[string]any{"from_people": true}), 2, 1, 0)
	sync(3)
	l.wantFile("/m/cast.mkv", "heist", "british")
	l.wantOwn(cast, "heist")

	counts(l.setSwitches("british", map[string]any{"from_people": false}), 2, 0, 1)
	sync(3)
	l.wantFile("/m/cast.mkv", "heist")
	l.wantFile("/m/own.mkv", "british")
	l.wantFile("/m/both.mkv", "british")
	counts(l.setSwitches("british", map[string]any{"from_people": false}), 2, 0, 0)
}

// The scanner splits a Genre value on , ; and /, so such a tag comes back in parts. None is the
// video's own, except one it already had.
func TestPersonFileTags_SeparatorInName(t *testing.T) {
	l := newPersonTagLib(t)
	path := "/m/a.mkv"
	id := l.video(path, "daughter")
	before := l.detail(id, "")["resolved"]
	l.actor("Mara", id, "mother/daughter")
	l.saveFromActors("mother/daughter", true)
	l.write(id)
	l.wantFile(path, "daughter", "mother/daughter")
	l.mu.Lock()
	l.files[path] = []string{"daughter", "mother"} // as the scanner reads it
	l.mu.Unlock()
	l.rescan(path)
	l.wantOwn(id, "daughter")
	if after := l.detail(id, "")["resolved"]; !reflect.DeepEqual(before, after) {
		t.Errorf("visitor's fields changed: %v, want %v", after, before)
	}
	l.saveFromActors("mother/daughter", false)
	l.write(id)
	l.wantFile(path, "daughter")
	l.rescan(path)
	l.wantOwn(id, "daughter")
}
