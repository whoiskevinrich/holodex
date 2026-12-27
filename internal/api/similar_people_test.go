package api_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"holodex/internal/api"
)

// F99 (HOLODEX-696): similar people over HTTP. testing-strategy §61.

// deleteTok is sendTok for a DELETE that answers with a body.
func deleteTok(t *testing.T, url, token string) (int, map[string]any) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodDelete, url, nil)
	req.Header.Set(api.AdminTokenHeader, token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("DELETE %s: %v", url, err)
	}
	defer resp.Body.Close()
	var body map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&body)
	return resp.StatusCode, body
}

// listedNames reads the similar_people names of a response body.
func listedNames(t *testing.T, body map[string]any) []string {
	t.Helper()
	people, ok := body["similar_people"].([]any)
	if !ok {
		t.Fatalf("similar_people = %v, want an array", body["similar_people"])
	}
	out := []string{}
	for _, p := range people {
		out = append(out, p.(map[string]any)["name"].(string))
	}
	return out
}

// TestSimilarPeopleEndpoints covers the routes: a visitor can't change the links but
// reads them without hidden people, and each refusal has its status.
func TestSimilarPeopleEndpoints(t *testing.T) {
	srv, r := identityServer(t, "s3cret")
	seedPeople(t, r, "Zoe", "Ana", "Bo")
	gone := seedVideo(t, r, "/m/gone.mkv", "Gone")
	linkPeople(t, r, gone, "Hidden")
	trashOne(t, r, "/m/gone.mkv")
	ana, zoe, bo := personByName(t, r, "Ana"), personByName(t, r, "Zoe"), personByName(t, r, "Bo")
	hidden := personByName(t, r, "Hidden")
	person := func(id int64) string { return srv.URL + "/api/v1/people/" + itoa(id) }
	add := person(ana) + "/similar"

	_, body := getTok(t, person(ana), "")
	if got := listedNames(t, body); len(got) != 0 {
		t.Errorf("before linking = %v, want empty", got)
	}

	if code, _ := postTok(t, add, "", map[string]any{"person_id": zoe}); code != http.StatusUnauthorized {
		t.Errorf("visitor add = %d, want 401", code)
	}
	for _, c := range []struct {
		url  string
		body map[string]any
		want int
	}{
		{add, map[string]any{}, http.StatusBadRequest},
		{add, map[string]any{"person_id": ana}, http.StatusBadRequest},
		{add, map[string]any{"person_id": 999999}, http.StatusNotFound},
		{person(999999) + "/similar", map[string]any{"person_id": ana}, http.StatusNotFound},
		{add, map[string]any{"person_id": zoe}, http.StatusOK},
		{add, map[string]any{"person_id": zoe}, http.StatusOK},
		{add, map[string]any{"person_id": hidden}, http.StatusOK},
	} {
		if code, _ := postTok(t, c.url, "s3cret", c.body); code != c.want {
			t.Errorf("add %v to %s = %d, want %d", c.body, c.url, code, c.want)
		}
	}
	code, body := postTok(t, add, "s3cret", map[string]any{"person_id": bo})
	if got := listedNames(t, body); code != http.StatusOK || len(got) != 2 || got[0] != "Bo" || got[1] != "Zoe" {
		t.Errorf("add = %d %v, want Bo then Zoe without the hidden person", code, got)
	}

	// Hidden for everyone; visitors read the row, and it shows on the other page.
	for _, token := range []string{"", "s3cret"} {
		_, body := getTok(t, person(ana), token)
		if got := listedNames(t, body); len(got) != 2 {
			t.Errorf("token %q: Ana's = %v, want Bo and Zoe", token, got)
		}
		first := body["similar_people"].([]any)[0].(map[string]any)
		if first["id"] != float64(bo) || first["video_count"] != float64(1) {
			t.Errorf("token %q: entry = %v, want Bo with one video", token, first)
		}
	}
	_, body = getTok(t, person(zoe), "")
	if got := listedNames(t, body); len(got) != 1 || got[0] != "Ana" {
		t.Errorf("Zoe's = %v, want Ana", got)
	}

	del := add + "/" + itoa(zoe)
	if code := sendTok(t, http.MethodDelete, del, ""); code != http.StatusUnauthorized {
		t.Errorf("visitor remove = %d, want 401", code)
	}
	code, body = deleteTok(t, del, "s3cret")
	if got := listedNames(t, body); code != http.StatusOK || len(got) != 1 || got[0] != "Bo" {
		t.Errorf("remove = %d %v, want 200 and Bo", code, got)
	}
	if code := sendTok(t, http.MethodDelete, del, "s3cret"); code != http.StatusNotFound {
		t.Errorf("second remove = %d, want 404", code)
	}
}

// TestSimilarPeopleChangeNothingElse (P0-7): searches, lists, counts and completeness
// answer the same before linking, while linked and after unlinking.
func TestSimilarPeopleChangeNothingElse(t *testing.T) {
	srv, r := identityServer(t, "s3cret")
	ctx := context.Background()
	seedPeople(t, r, "Ana", "Bo")
	ana, bo := personByName(t, r, "Ana"), personByName(t, r, "Bo")
	base := srv.URL + "/api/v1"

	snapshot := func() string {
		t.Helper()
		out := []any{}
		for _, path := range []string{
			"/search?q=Ana",
			"/media?person=" + itoa(ana),
			"/people?sort=count",
			"/people?sort=completeness",
		} {
			code, body := getTok(t, base+path, "s3cret")
			if code != http.StatusOK {
				t.Fatalf("GET %s = %d", path, code)
			}
			out = append(out, body)
		}
		for _, id := range []int64{ana, bo} {
			_, body := getTok(t, base+"/people/"+itoa(id), "s3cret")
			delete(body, "similar_people")
			out = append(out, body)
		}
		b, _ := json.Marshal(out)
		return string(b)
	}

	// The first person reads heal their stored completeness; compare from then on.
	snapshot()
	before := snapshot()
	if err := r.LinkSimilarPeople(ctx, ana, bo); err != nil {
		t.Fatal(err)
	}
	if after := snapshot(); after != before {
		t.Errorf("linking changed other reads:\nbefore %s\nafter  %s", before, after)
	}
	if err := r.UnlinkSimilarPeople(ctx, ana, bo); err != nil {
		t.Fatal(err)
	}
	if after := snapshot(); after != before {
		t.Errorf("unlinking changed other reads:\nbefore %s\nafter  %s", before, after)
	}
}
