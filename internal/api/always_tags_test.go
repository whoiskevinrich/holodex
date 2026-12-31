package api_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"holodex/internal/model"
	"holodex/internal/repo"
)

// F102 (HOLODEX-685): Always and Suggested person tags over HTTP. testing-strategy §71.

func (l *personTagLib) ids(expr, token string) []int64 {
	l.t.Helper()
	got := numIDs(l.req(http.MethodGet, "/media/ids?expr="+url.QueryEscape(expr), token, nil, http.StatusOK)["ids"])
	slices.Sort(got)
	return got
}

// noFileWrites fails if anything is waiting to be written to a file.
func (l *personTagLib) noFileWrites(when string) {
	l.t.Helper()
	var n int
	if err := l.db.QueryRow(`SELECT COUNT(*) FROM writeback_queue`).Scan(&n); err != nil {
		l.t.Fatal(err)
	}
	if n != 0 {
		l.t.Errorf("%s: %d file writes queued, want none", when, n)
	}
}

// tagList is one of the owner's lists as "name: actor, actor (on_file)".
func tagList(t *testing.T, detail map[string]any, key string) []string {
	t.Helper()
	list, ok := detail[key].([]any)
	if !ok {
		t.Fatalf("%s = %v, want a list for the owner even when empty", key, detail[key])
	}
	out := []string{}
	for _, x := range list {
		tag := x.(map[string]any)
		var names []string
		for _, p := range tag["people"].([]any) {
			names = append(names, p.(map[string]any)["name"].(string))
		}
		if tag["id"] == nil {
			t.Errorf("%s: %v has no id", key, tag)
		}
		out = append(out, fmt.Sprintf("%s: %s (%v)", tag["name"], strings.Join(names, ", "), tag["on_file"]))
	}
	return out
}

// P0-1, P0-4 to P0-6: the calls the pages make, with their refusals.
func TestAlwaysTags_Endpoints(t *testing.T) {
	l := newPersonTagLib(t)
	vid := l.video("/m/a.mkv", "heist")
	ana := l.actor("Ana", vid)
	media, person := "/media/"+itoa(vid), "/people/"+itoa(ana)
	added := l.req(http.MethodPost, person+"/tags", ptToken, map[string]any{"name": "British"}, http.StatusOK)["tag"].(map[string]any)
	if added["always"] != false || added["saved_from_people"] != false {
		t.Errorf("a tag added to a person = %v, want Suggested and its actor switch off", added)
	}
	british := itoa(l.tagID("british"))
	on := map[string]any{"always": true}

	for _, c := range []struct {
		method, path, token string
		body                any
		want                int
	}{
		{http.MethodPatch, person + "/tags/" + british, "", on, http.StatusUnauthorized},
		{http.MethodPost, media + "/tags/" + british + "/restore", "", nil, http.StatusUnauthorized},
		{http.MethodDelete, media + "/tags/" + british, "", nil, http.StatusUnauthorized},
		{http.MethodPatch, person + "/tags/" + british, ptToken, map[string]any{}, http.StatusBadRequest},
		{http.MethodPatch, person + "/tags/999999", ptToken, on, http.StatusNotFound},
		{http.MethodPatch, "/people/999999/tags/" + british, ptToken, on, http.StatusNotFound},
		{http.MethodPost, media + "/tags/" + british + "/restore", ptToken, nil, http.StatusNotFound},
		{http.MethodDelete, media + "/tags/999999", ptToken, nil, http.StatusNotFound},
	} {
		l.req(c.method, c.path, c.token, c.body, c.want)
	}

	lists := func(when string, suggested, off []string) {
		t.Helper()
		d := l.detail(vid, ptToken)
		if got := tagList(t, d, "tag_suggestions"); !slices.Equal(got, suggested) {
			t.Errorf("%s: suggestions = %v, want %v", when, got, suggested)
		}
		if got := tagList(t, d, "tags_off"); !slices.Equal(got, off) {
			t.Errorf("%s: off = %v, want %v", when, got, off)
		}
	}
	lists("suggested", []string{"british: Ana (false)"}, []string{})

	set := l.req(http.MethodPatch, person+"/tags/"+british, ptToken, on, http.StatusOK)["tag"].(map[string]any)
	if set["always"] != true || set["name"] != "british" {
		t.Errorf("set = %v", set)
	}
	lists("always", []string{}, []string{})
	if tag := tagNamed(l.detail(vid, ptToken), "british"); tag["source"] != "person" || len(tag["from_people"].([]any)) != 1 {
		t.Errorf("british = %v, want a person's tag naming Ana", tag)
	}

	l.req(http.MethodDelete, media+"/tags/"+british, ptToken, nil, http.StatusNoContent)
	if tag := tagNamed(l.detail(vid, ptToken), "british"); tag != nil {
		t.Errorf("taken off, but still there: %v", tag)
	}
	lists("taken off", []string{}, []string{"british: Ana (false)"})
	l.req(http.MethodPost, media+"/tags/"+british+"/restore", ptToken, nil, http.StatusNoContent)
	if tag := tagNamed(l.detail(vid, ptToken), "british"); tag["source"] != "person" {
		t.Errorf("put back = %v, want the actor's tag", tag)
	}
	l.req(http.MethodDelete, media+"/tags/"+british, ptToken, nil, http.StatusNoContent)
	l.req(http.MethodPost, media+"/tags", ptToken, map[string]any{"name": "british"}, http.StatusOK)
	if tag := tagNamed(l.detail(vid, ptToken), "british"); tag["source"] != "manual" || len(tag["from_people"].([]any)) != 1 {
		t.Errorf("added by hand = %v, want the video's own, still naming Ana", tag)
	}
	lists("added by hand", []string{}, []string{})
	l.noFileWrites("after all of it")
}

// P0-1: a mapped tag starts as Suggested, keeps its setting while the value stays, and
// starts over when it leaves and comes back.
func TestAlwaysTags_MappedTag(t *testing.T) {
	e := newTMEnv(t)
	ctx := context.Background()
	ana := e.from(t, "Ana", "British")
	e.save(t, "whole", "British", "british", "now")
	british := e.tagID(t, "british")
	always := func(when string, want bool) {
		t.Helper()
		p, err := e.repo.GetPerson(ctx, ana)
		if err != nil {
			t.Fatal(err)
		}
		if len(p.Tags) != 1 || *p.Tags[0].Always != want {
			t.Errorf("%s: %+v, want british with always=%v", when, p.Tags, want)
		}
	}
	always("mapped", false)
	if _, err := e.repo.SetPersonTagAlways(ctx, ana, british, true); err != nil {
		t.Fatal(err)
	}
	if n := e.count(t, `SELECT COUNT(*) FROM person_tags WHERE source = 'mapping'`); n != 1 {
		t.Error("the setting made a mapped tag the owner's")
	}
	e.enrich(t, "person", ana, "provider-1", map[string][]string{"nationality": {"British"}})
	e.reload(t)
	always("the same value again", true)
	if n := len(e.ids(t, "tag:british", "s3cret")); n != 1 {
		t.Errorf("%d videos have the mapped tag, want 1", n)
	}
	e.enrich(t, "person", ana, "provider-1", map[string][]string{"nationality": {"French"}})
	e.reload(t)
	e.wantTags(t, "the value left", ana)
	if n := len(e.ids(t, "tag:british", "s3cret")); n != 0 {
		t.Errorf("%d videos still have it, want 0", n)
	}
	e.enrich(t, "person", ana, "provider-1", map[string][]string{"nationality": {"British"}})
	e.reload(t)
	always("the value came back", false)
}

// P0-8: merging people keeps a mapped tag's Always while the survivor shows the value.
func TestAlwaysTags_MergeMappedPeople(t *testing.T) {
	e := newTMEnv(t)
	ctx := context.Background()
	ana, ben := e.from(t, "Ana", ""), e.from(t, "Ben", "British")
	cat, dee := e.from(t, "Cat", "French"), e.from(t, "Dee", "British")
	e.save(t, "whole", "British", "british", "now")
	british := e.tagID(t, "british")
	for _, id := range []int64{ben, dee} {
		if _, err := e.repo.SetPersonTagAlways(ctx, id, british, true); err != nil {
			t.Fatal(err)
		}
	}
	e.ok(t, http.MethodPost, "/people/"+itoa(ana)+"/merge", map[string]any{"from_id": ben})
	e.reload(t)
	p, err := e.repo.GetPerson(ctx, ana)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Tags) != 1 || !*p.Tags[0].Always {
		t.Errorf("Ana, who now shows Ben's value = %+v, want british as Always", p.Tags)
	}
	// Cat shows French, so nothing gives them british.
	e.ok(t, http.MethodPost, "/people/"+itoa(cat)+"/merge", map[string]any{"from_id": dee})
	e.reload(t)
	e.wantTags(t, "the survivor shows another value", cat)
}

// P0-3: every way to find a video by tag counts its actors' Always tags, and no other.
func TestAlwaysTags_Search(t *testing.T) {
	l := newPersonTagLib(t)
	own := l.video("/m/own.mkv", "british")
	cast := l.video("/m/cast.mkv", "heist")
	off := l.video("/m/off.mkv")
	suggested := l.video("/m/suggested.mkv")
	l.video("/m/none.mkv", "heist")
	ana := l.actor("Ana", cast, "british")
	l.exec(`INSERT INTO video_people (video_id, person_id, role) VALUES (?, ?, 'actor')`, off, ana)
	bo := l.actor("Bo", suggested, "british")
	l.setAlways(bo, "british", false)
	l.exec(`INSERT INTO tags (name) VALUES ('european')`)
	l.exec(`UPDATE tags SET parent_tag_id = (SELECT id FROM tags WHERE name = 'european') WHERE name = 'british'`)
	british, european := l.tagID("british"), l.tagID("european")
	if err := l.r.DetachTagFromVideo(context.Background(), off, british); err != nil {
		t.Fatal(err)
	}
	cat, err := l.r.CreateCategory(context.Background(), "region")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := l.r.AssignTagsToCategory(context.Background(), cat.ID, []int64{british}); err != nil {
		t.Fatal(err)
	}

	with := []int64{own, cast}
	for _, expr := range []string{"tag:british", "british", "tag:brit*", "tag:european", "category:region", "category:reg*",
		"tag:british OR tag:european"} {
		if got := l.ids(expr, ptToken); !slices.Equal(got, with) {
			t.Errorf("%s = %v, want %v", expr, got, with)
		}
	}
	if got := l.ids("tag:heist -tag:british", ""); len(got) != 1 || got[0] == cast {
		t.Errorf("heist without british = %v, want only the video no actor gives it to", got)
	}
	if got := l.ids("person:(tag:british)", ptToken); !slices.Equal(got, []int64{cast, off, suggested}) {
		t.Errorf("person:(tag:british) = %v: neither the setting nor a removal changes whose tag it is", got)
	}
	for _, q := range []string{"?tag=" + itoa(british), "?tag=" + itoa(european), "?category_id=" + itoa(cat.ID)} {
		if n := l.req(http.MethodGet, "/media"+q, "", nil, http.StatusOK)["total"]; n != 2.0 {
			t.Errorf("/media%s = %v videos, want 2", q, n)
		}
	}

	pl := l.req(http.MethodPost, "/playlists", ptToken, map[string]any{"name": "Britain", "kind": "smart", "query": "expr=" + url.QueryEscape("tag:british")}, http.StatusCreated)
	id, _ := pl["id"].(float64)
	if id == 0 {
		id = pl["playlist"].(map[string]any)["id"].(float64)
	}
	got := numIDs(l.req(http.MethodGet, "/playlists/"+itoa(int64(id)), ptToken, nil, http.StatusOK)["ids"])
	slices.Sort(got)
	if !slices.Equal(got, with) {
		t.Errorf("a smart playlist on the tag = %v, want %v", got, with)
	}
}

// P0-7: only an Always tag with its switch on is saved, with its parents; the setting and a
// removal change what the next write does, and write nothing themselves.
func TestAlwaysTags_SavedToTheFile(t *testing.T) {
	l := newPersonTagLib(t)
	const path = "/m/a.mkv"
	vid := l.video(path, "heist")
	ana := l.actor("Ana", vid, "british", "singer")
	l.exec(`INSERT INTO tags (name) VALUES ('european')`)
	l.exec(`UPDATE tags SET parent_tag_id = (SELECT id FROM tags WHERE name = 'european') WHERE name = 'british'`)
	british := l.tagID("british")
	l.setAlways(ana, "singer", false)
	for _, name := range []string{"british", "european", "singer"} {
		l.saveFromActors(name, true)
	}
	synced := func(when string, want bool) {
		t.Helper()
		if row := genresRow(l.detail(vid, ptToken)); row["in_sync"] != want {
			t.Errorf("%s: in_sync = %v, want %v", when, row["in_sync"], want)
		}
	}
	step := func(when string, change func(), want ...string) {
		t.Helper()
		l.mu.Lock()
		before := slices.Clone(l.files[path])
		l.mu.Unlock()
		change()
		l.drain()
		l.wantFile(path, before...) // nothing is written until the owner does it
		synced(when, false)
		l.write(vid)
		l.wantFile(path, want...)
		synced(when+", written", true)
		l.rescan(path)
		l.wantOwn(vid, "heist")
	}
	base := "/media/" + itoa(vid) + "/tags/" + itoa(british)
	step("always", func() {}, "heist", "british", "european") // not singer, which is Suggested
	step("taken off", func() { l.req(http.MethodDelete, base, ptToken, nil, http.StatusNoContent) }, "heist")
	step("put back", func() { l.req(http.MethodPost, base+"/restore", ptToken, nil, http.StatusNoContent) }, "heist", "british", "european")
	step("moved to Suggested", func() { l.setAlways(ana, "british", false) }, "heist")
	step("moved to Always", func() { l.setAlways(ana, "british", true) }, "heist", "british", "european")

	// The sync's counts follow the same rule.
	counts := func() any {
		return l.setSwitches("european", map[string]any{"from_people": true})["writeback_counts"].(map[string]any)["from_actors"]
	}
	if n := counts(); n != 1.0 {
		t.Errorf("a sync reaches %v videos through actors, want 1", n)
	}
	l.req(http.MethodDelete, base, ptToken, nil, http.StatusNoContent)
	if n := counts(); n != 0.0 {
		t.Errorf("taken off, a sync reaches %v videos through actors, want 0", n)
	}
	// An own child tag still brings its parent.
	l.req(http.MethodPost, "/media/"+itoa(vid)+"/tags", ptToken, map[string]any{"name": "british"}, http.StatusOK)
	l.write(vid)
	l.wantFile(path, "heist", "british", "european")
}

// P0-5, P0-7: a tag taken off leaves the file under any of its names, also one it got later,
// and the file still holding it doesn't bring it back.
func TestAlwaysTags_TakenOffLeavesTheFile(t *testing.T) {
	l := newPersonTagLib(t)
	const path = "/m/a.mkv"
	vid := l.video(path, "british", "heist")
	british := l.tagID("british")
	l.req(http.MethodDelete, "/media/"+itoa(vid)+"/tags/"+itoa(british), ptToken, nil, http.StatusNoContent)
	if _, err := l.r.AddEntityAlias(context.Background(), model.EntityTag, british, "uk"); err != nil {
		t.Fatal(err)
	}
	if err := l.r.UpsertEnrichment(context.Background(), "video", vid, "provider-1", "x", map[string][]string{"genres": {"UK", "drama"}}); err != nil {
		t.Fatal(err)
	}
	l.rescan(path)
	l.wantOwn(vid, "heist")
	l.write(vid)
	l.wantFile(path, "heist", "drama")
}

// P0-11: an actor's tag never fills Tags in completeness; the video's own does.
func TestAlwaysTags_CompletenessIsOwnOnly(t *testing.T) {
	l := newPersonTagLib(t)
	vid := l.video("/m/a.mkv")
	score := func() string {
		buf, _ := json.Marshal(l.detail(vid, ptToken)["completeness"])
		return string(buf)
	}
	before := score()
	if !strings.Contains(before, "genres") {
		t.Fatalf("completeness doesn't score genres: %s", before)
	}
	l.actor("Ana", vid, "british")
	l.saveFromActors("british", true)
	if got := score(); got != before {
		t.Errorf("an actor's tag changed completeness from %s to %s", before, got)
	}
	l.write(vid)
	if got := score(); got != before {
		t.Errorf("saving it changed completeness from %s to %s", before, got)
	}
	l.req(http.MethodPost, "/media/"+itoa(vid)+"/tags", ptToken, map[string]any{"name": "british"}, http.StatusOK)
	if got := score(); got == before {
		t.Error("a tag of its own didn't change completeness")
	}
}

// P0-11: Updated moves when the owner takes a tag off a video, puts it back or adds it, and
// not when a person's tag or its setting changes.
func TestAlwaysTags_Updated(t *testing.T) {
	e := newRVEnv(t)
	ctx := context.Background()
	v := e.video(t, "/m/v.mkv", tag("Cast", "Hal Roy"))
	if err := e.repo.ReconcileVideoPeople(ctx, v, []repo.PersonRoleName{{Name: "Hal Roy", Role: "actor"}}, nil); err != nil {
		t.Fatal(err)
	}
	e.ids(t, `updated:<1d`, "s3cret") // the first fingerprint
	hal, ok, err := e.repo.PersonIDByName(ctx, "Hal Roy")
	if err != nil || !ok {
		t.Fatalf("Hal Roy: %v %v", ok, err)
	}
	const long = "2020-01-01T00:00:00Z"
	var british int64
	for _, step := range []struct {
		name  string
		moves bool
		do    func() error
	}{
		{"a person's tag", false, func() error {
			tag, err := e.repo.AttachTagToPerson(ctx, hal, "british")
			british = tag.ID
			return err
		}},
		{"set to Always", false, func() error { _, err := e.repo.SetPersonTagAlways(ctx, hal, british, true); return err }},
		{"taken off the video", true, func() error { return e.repo.DetachTagFromVideo(ctx, v, british) }},
		{"put back", true, func() error { return e.repo.RestoreTagToVideo(ctx, v, british) }},
		{"added", true, func() error { _, err := e.repo.AttachTagToVideo(ctx, v, "british"); return err }},
	} {
		if _, err := e.db.Exec(`UPDATE videos SET changed_at = ?`, long); err != nil {
			t.Fatal(err)
		}
		if err := step.do(); err != nil {
			t.Fatalf("%s: %v", step.name, err)
		}
		e.ids(t, `updated:<1d`, "s3cret") // drains
		var at string
		if err := e.db.QueryRow(`SELECT changed_at FROM videos WHERE id = ?`, v).Scan(&at); err != nil {
			t.Fatal(err)
		}
		if moved := at != long; moved != step.moves {
			t.Errorf("%s: Updated moved = %v, want %v", step.name, moved, step.moves)
		}
	}
}

// P0-10: no response gives a visitor a tag's source, setting, suggestion or removal, while
// the tag itself is theirs to see and find. Every endpoint that carries videos is walked.
func TestAlwaysTags_VisitorSeesOnlyTheTag(t *testing.T) {
	srv, r, v1, v2 := filmServer(t, "s3cret")
	ctx := context.Background()
	if _, err := r.UpsertVideo(ctx, &model.Video{FilePath: "/m/scene1.mkv", FileSize: 1, Title: "Scene 1",
		FileMtime: time.Now().UTC().Truncate(time.Second), Tags: []model.Tag{{Name: "heist"}, {Name: "dropped"}}}, nil); err != nil {
		t.Fatal(err)
	}
	for _, v := range []int64{v1, v2} {
		if err := r.ReconcileVideoPeople(ctx, v, []repo.PersonRoleName{{Name: "Ana", Role: "actor"}}, nil); err != nil {
			t.Fatal(err)
		}
		if err := r.ReconcileVideoStudios(ctx, v, []string{"Studio One"}, nil); err != nil {
			t.Fatal(err)
		}
	}
	ana := personByName(t, r, "Ana")
	ids := map[string]int64{}
	for name, always := range map[string]bool{"british": true, "heist": true, "dropped": true, "hinted": false} {
		tag, err := r.AttachTagToPerson(ctx, ana, name)
		if err != nil {
			t.Fatal(err)
		}
		ids[name] = tag.ID
		if _, err := r.SetPersonTagAlways(ctx, ana, tag.ID, always); err != nil {
			t.Fatal(err)
		}
	}
	for _, v := range []int64{v1, v2} {
		if err := r.DetachTagFromVideo(ctx, v, ids["dropped"]); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := r.SetTagWritebackFromPeople(ctx, ids["british"], true); err != nil {
		t.Fatal(err)
	}
	film, err := r.CreateFilm(ctx, "Film One", 2001)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.AttachFilmVideo(ctx, film, v1, nil, false); err != nil {
		t.Fatal(err)
	}
	full, err := r.CreateFilm(ctx, "Film Two", 2002)
	if err != nil {
		t.Fatal(err)
	}
	manual, err := r.CreatePlaylist(ctx, "Manual", "manual", "public", nil, []int64{v1, v2})
	if err != nil {
		t.Fatal(err)
	}
	query := "expr=" + url.QueryEscape("tag:british")
	smart, _ := smartPlaylist(t, srv.URL+"/api/v1", query, map[string]any{"visibility": "public"})
	studios, err := r.ListStudios(ctx, false)
	if err != nil {
		t.Fatal(err)
	}

	secret := []string{"source", "from_people", "always", "saved_from_people", "written", "on_file",
		"tag_suggestions", "tags_off", "person_file_tags"}
	keys := map[string]bool{}
	for _, k := range secret {
		keys[k] = true
	}
	check := func(path string, carriesVideoTags bool) {
		t.Helper()
		code, body := getJSONTok(t, srv.URL+"/api/v1"+path, "")
		if code != http.StatusOK {
			t.Fatalf("%s = %d", path, code)
		}
		found := map[string][]any{}
		findKeysAnywhere(body, keys, found)
		if len(found) > 0 {
			t.Errorf("%s tells a visitor %v", path, found)
		}
		if carriesVideoTags {
			raw, _ := json.Marshal(body)
			if !strings.Contains(string(raw), `"name":"british"`) {
				t.Errorf("%s doesn't show a visitor the video's british: the check proves nothing", path)
			}
			if strings.Contains(string(raw), "hinted") || strings.Contains(string(raw), "dropped") {
				t.Errorf("%s names a suggestion or a removal: %s", path, raw)
			}
			_, owner := getJSONTok(t, srv.URL+"/api/v1"+path, "s3cret")
			ownerFound := map[string][]any{}
			findKeysAnywhere(owner, keys, ownerFound)
			if !slices.Contains(ownerFound["source"], any("person")) {
				t.Errorf("%s doesn't tell the owner whose british is: %v", path, ownerFound["source"])
			}
		}
	}
	for _, p := range []string{
		"/media", "/media?tag=" + itoa(ids["british"]), "/media?person=" + itoa(ana), "/media?studio_id=" + itoa(studios[0].ID),
		"/media?" + query, "/media/" + itoa(v1), "/media/" + itoa(v2), "/media/" + itoa(v2) + "/related",
		"/search?q=scene", "/search?q=british",
		"/playlists/" + itoa(manual.ID), strings.TrimPrefix(smart, srv.URL+"/api/v1"),
	} {
		check(p, true)
	}
	if _, err := r.AttachFilmVideo(ctx, full, v2, nil, true); err != nil {
		t.Fatal(err)
	}
	// A film's page lists its videos without their tags, and its own tags without a source.
	for _, id := range []int64{film, full} {
		_, body := getJSONTok(t, srv.URL+"/api/v1/films/"+itoa(id), "s3cret")
		if raw, _ := json.Marshal(body["tags"]); !strings.Contains(string(raw), "british") || strings.Contains(string(raw), "dropped") {
			t.Errorf("film %d has tags %s, want its videos' own and actors' ones", id, raw)
		}
	}
	for _, p := range []string{"/films/" + itoa(film), "/films/" + itoa(full), "/people", "/people/" + itoa(ana), "/people/" + itoa(ana) + "/card", "/tags", "/tags/" + itoa(ids["british"]),
		"/tags/" + itoa(ids["hinted"]), "/playlists", "/films", "/studios/" + itoa(studios[0].ID)} {
		check(p, false)
	}
	// The person's page still names every tag of theirs, without a setting.
	_, page := getJSONTok(t, srv.URL+"/api/v1/people/"+itoa(ana), "")
	if n := len(page["person"].(map[string]any)["tags"].([]any)); n != 4 {
		t.Errorf("a visitor sees %d of Ana's tags, want 4", n)
	}
}
