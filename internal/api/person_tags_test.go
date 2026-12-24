package api_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"holodex/internal/repo"
)

// F97 (HOLODEX-39): a person's own tags over HTTP. testing-strategy §55.

func personByName(t *testing.T, r *repo.Repo, name string) int64 {
	t.Helper()
	id, ok, err := r.PersonIDByName(context.Background(), name)
	if err != nil || !ok {
		t.Fatalf("person %q: ok=%v err=%v", name, ok, err)
	}
	return id
}

// TestPersonTagEndpoints covers the routes: a visitor can't change a person's tags but
// reads them, and each refusal has its status.
func TestPersonTagEndpoints(t *testing.T) {
	srv, r := identityServer(t, "s3cret")
	seedPeople(t, r, "Ana")
	ana := personByName(t, r, "Ana")
	person := srv.URL + "/api/v1/people/" + itoa(ana)
	ctx := context.Background()
	if _, err := r.DenyTag(ctx, "gnome"); err != nil {
		t.Fatal(err)
	}
	if _, err := r.CreateCategory(ctx, "genre"); err != nil {
		t.Fatal(err)
	}

	if code, _ := postTok(t, person+"/tags", "", map[string]string{"name": "comedian"}); code != http.StatusUnauthorized {
		t.Errorf("visitor add = %d, want 401", code)
	}
	if _, ok, _ := r.TagIDByName(ctx, "comedian"); ok {
		t.Error("a refused visitor add created the tag")
	}
	for _, c := range []struct {
		url, name string
		want      int
	}{
		{person, "Gnome", http.StatusUnprocessableEntity},
		{person, "genre", http.StatusConflict},
		{person, strings.Repeat("a", 201), http.StatusBadRequest},
		{person, "  ", http.StatusBadRequest},
		{srv.URL + "/api/v1/people/999999", "comedian", http.StatusNotFound},
		{person, "Comedian", http.StatusOK},
	} {
		if code, _ := postTok(t, c.url+"/tags", "s3cret", map[string]string{"name": c.name}); code != c.want {
			t.Errorf("add %.12q = %d, want %d", c.name, code, c.want)
		}
	}
	comedian := tagID(t, r, "comedian")

	// The visitor reads the tags.
	_, body := getTok(t, person, "")
	tags, _ := body["person"].(map[string]any)["tags"].([]any)
	if len(tags) != 1 || tags[0].(map[string]any)["name"] != "comedian" {
		t.Fatalf("visitor sees tags = %v, want comedian", tags)
	}

	del := person + "/tags/" + itoa(comedian)
	if code := sendTok(t, http.MethodDelete, del, ""); code != http.StatusUnauthorized {
		t.Errorf("visitor remove = %d, want 401", code)
	}
	if code := sendTok(t, http.MethodDelete, del, "s3cret"); code != http.StatusNoContent {
		t.Errorf("remove = %d, want 204", code)
	}
	if code := sendTok(t, http.MethodDelete, del, "s3cret"); code != http.StatusNotFound {
		t.Errorf("second remove = %d, want 404", code)
	}
}

// TestTagPeople: GET /tags/{id} lists the people for everyone; the count that includes
// people the People list hides is the owner's alone.
func TestTagPeople(t *testing.T) {
	srv, r := identityServer(t, "s3cret")
	seedPeople(t, r, "Zoe", "Ana")
	hidden := seedVideo(t, r, "/m/gone.mkv", "Gone")
	linkPeople(t, r, hidden, "Hidden")
	for _, name := range []string{"Zoe", "Ana", "Hidden"} {
		if _, err := r.AttachTagToPerson(context.Background(), personByName(t, r, name), "comedian"); err != nil {
			t.Fatal(err)
		}
	}
	trashOne(t, r, "/m/gone.mkv")
	detail := srv.URL + "/api/v1/tags/" + itoa(tagID(t, r, "comedian"))

	for _, c := range []struct {
		token  string
		tagged any
	}{{"", nil}, {"s3cret", float64(3)}} {
		_, body := getTok(t, detail, c.token)
		people, _ := body["people"].([]any)
		if len(people) != 2 || people[0].(map[string]any)["name"] != "Ana" || people[1].(map[string]any)["name"] != "Zoe" {
			t.Errorf("token %q: people = %v, want Ana then Zoe", c.token, people)
		}
		tag, _ := body["tag"].(map[string]any)
		if tag["people_count"] != float64(2) || tag["tagged_people_count"] != c.tagged {
			t.Errorf("token %q: counts = %v / %v, want 2 / %v", c.token, tag["people_count"], tag["tagged_people_count"], c.tagged)
		}
	}
	_, body := getTok(t, srv.URL+"/api/v1/tags", "")
	items, _ := body["items"].([]any)
	if len(items) != 2 || items[0].(map[string]any)["people_count"] != float64(2) {
		t.Errorf("visitor /tags = %v, want comedian first, with 2 people", items)
	}
}

// TestPersonTagsLeaveVideoReadsAlone (P0-6): tag search, the tag filter, a smart playlist
// and the count sort answer the same before and after tagging the person in the video.
func TestPersonTagsLeaveVideoReadsAlone(t *testing.T) {
	srv, r := identityServer(t, "s3cret")
	ctx := context.Background()
	seedPeople(t, r, "Ana")
	seedTagVideo(t, r, "/m/a.mkv", "drama")
	seedTagVideo(t, r, "/m/b.mkv", "drama", "noir")
	ana := personByName(t, r, "Ana")
	base := srv.URL + "/api/v1"
	drama, noir := tagID(t, r, "drama"), tagID(t, r, "noir")
	query := "tag:" + itoa(noir)
	pl, err := r.CreatePlaylist(ctx, "Noir", "", "public", &query, nil)
	if err != nil {
		t.Fatal(err)
	}

	reads := []string{
		"/media?tag=" + itoa(noir),
		"/media?expr=" + url.QueryEscape("tag:noir"),
		"/media?expr=" + url.QueryEscape("-tag:drama"),
		"/playlists/" + itoa(pl.ID),
	}
	snapshot := func() string {
		t.Helper()
		out := []any{}
		for _, path := range reads {
			code, body := getTok(t, base+path, "s3cret")
			if code != http.StatusOK {
				t.Fatalf("GET %s = %d", path, code)
			}
			out = append(out, body)
		}
		_, body := getTok(t, base+"/tags?sort=count", "s3cret")
		items, _ := body["items"].([]any)
		for _, it := range items {
			m := it.(map[string]any)
			out = append(out, m["name"], m["video_count"])
		}
		b, _ := json.Marshal(out)
		return string(b)
	}

	before := snapshot()
	for _, name := range []string{"noir", "drama"} {
		if _, err := r.AttachTagToPerson(ctx, ana, name); err != nil {
			t.Fatal(err)
		}
	}
	if after := snapshot(); after != before {
		t.Errorf("tagging a person changed the video reads:\nbefore %s\nafter  %s", before, after)
	}
	for _, id := range []int64{noir, drama} {
		if err := r.DetachTagFromPerson(ctx, ana, id); err != nil {
			t.Fatal(err)
		}
	}
	if after := snapshot(); after != before {
		t.Errorf("untagging a person changed the video reads:\nbefore %s\nafter  %s", before, after)
	}
}
