package api_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
)

// HOLODEX-723 / testing-strategy §72: the mapped-field filters and a video's title use the
// values the pages show, never the file values the owner replaced or removed (SEC-8, SEC-21).

const shownMappings = "fields:\n" +
	"  - canonical: title\n    label: Title\n    browse: true\n    sources: [file:title]\n" +
	"  - canonical: collection\n    label: Film\n    filterable: true\n    sources: [%sAlbum]\n" +
	"  - canonical: director\n    label: Director\n    filterable: true\n    sources: [%sDirector]\n" +
	"  - canonical: studio\n    label: Studio\n    filterable: true\n    sources: [%sPublisher]\n" +
	"  - canonical: container\n    label: Container\n    filterable: true\n    sources: [%sFormat]\n"

// newShownEnv is newRVEnv with filterable fields, whose file sources carry prefix.
func newShownEnv(t *testing.T, prefix string) *rvEnv {
	t.Helper()
	e := newRVEnv(t)
	yaml := fmt.Sprintf(shownMappings, prefix, prefix, prefix, prefix)
	if err := os.WriteFile(e.mpath, []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, body := postTok(t, e.srv.URL+"/api/v1/admin/reload-config", "s3cret", nil); code != http.StatusOK {
		t.Fatalf("reload = %d %v", code, body)
	}
	return e
}

func (e *rvEnv) replace(t *testing.T, id int64, field, value string) {
	t.Helper()
	if code := sendDecision(t, http.MethodPut, e.srv.URL+"/api/v1/media/"+itoa(id)+"/fields/"+field+"/decision", "s3cret",
		map[string]string{"source": "manual", "manual_value": value}); code != http.StatusNoContent {
		t.Fatalf("replace %s = %d", field, code)
	}
}

// facets reads GET /facets as "value=count" per field.
func (e *rvEnv) facets(t *testing.T, token string) map[string]string {
	t.Helper()
	code, body := getJSONTok(t, e.srv.URL+"/api/v1/facets", token)
	if code != http.StatusOK {
		t.Fatalf("facets = %d", code)
	}
	out := map[string]string{}
	for _, f := range body["facets"].([]any) {
		row := f.(map[string]any)
		var vals []string
		for _, v := range row["values"].([]any) {
			m := v.(map[string]any)
			vals = append(vals, fmt.Sprintf("%v=%v", m["value"], m["count"]))
		}
		out[row["canonical"].(string)] = strings.Join(vals, ",")
	}
	return out
}

func (e *rvEnv) filtered(t *testing.T, param, value, token string) int {
	t.Helper()
	code, body := getJSONTok(t, e.srv.URL+"/api/v1/media?"+param+"="+url.QueryEscape(value), token)
	if code != http.StatusOK {
		t.Fatalf("%s=%s: %d", param, value, code)
	}
	return int(body["total"].(float64))
}

// A source reads the same with and without its file: prefix, so both spellings are tested.
func TestMappedFilters_UseShownValues(t *testing.T) {
	for _, prefix := range []string{"", "file:"} {
		t.Run("prefix "+prefix, func(t *testing.T) {
			e := newShownEnv(t, prefix)
			ctx := context.Background()
			v1 := e.titled(t, "/m/1.mkv", "One", tag("Album", "Old Film"), tag("Director", "Removed One"), tag("Publisher", "Raw Studio"), tag("Format", "Matroska"))
			v2 := e.titled(t, "/m/2.mkv", "Two", tag("Album", "Kept Film"), tag("Director", "Kept One"))
			if err := e.repo.ReconcileVideoStudios(ctx, v1, []string{"Shown Studio"}, nil); err != nil {
				t.Fatal(err)
			}
			e.replace(t, v1, "collection", "New Film")
			if code, _ := postTok(t, e.srv.URL+"/api/v1/media/"+itoa(v1)+"/curation", "s3cret",
				map[string]string{"field": "director", "value": "Removed One", "action": "suppress"}); code != http.StatusNoContent {
				t.Fatalf("suppress = %d", code)
			}

			for _, token := range []string{"", "s3cret"} { // a visitor first: nothing else has drained
				got := e.facets(t, token)
				want := map[string]string{"collection": "Kept Film=1,New Film=1", "director": "Kept One=1", "studio": "Shown Studio=1"}
				for field, vals := range want {
					if got[field] != vals {
						t.Errorf("token %q: %s offers %q, want %q", token, field, got[field], vals)
					}
				}
				if _, ok := got["container"]; ok {
					t.Errorf("token %q: a technical file field is offered as a filter", token)
				}
				for _, tc := range []struct {
					param, value string
					want         int
				}{
					{"collection", "Old Film", 0}, {"collection", "New Film", 1}, {"collection", "new film", 1}, {"collection", "New", 0},
					{"director", "Removed One", 0}, {"director", "Kept One", 1},
					{"studio", "Raw Studio", 0}, {"studio", "Shown Studio", 1},
				} {
					if n := e.filtered(t, tc.param, tc.value, token); n != tc.want {
						t.Errorf("token %q: %s=%s found %d, want %d", token, tc.param, tc.value, n, tc.want)
					}
				}
			}

			// The filter itself drains: no facet read or owner page comes between.
			e.replace(t, v2, "collection", "Newer Film")
			if n := e.filtered(t, "collection", "Kept Film", ""); n != 0 {
				t.Errorf("a visitor's filter matched a value replaced just before: %d", n)
			}
			e.replace(t, v2, "collection", "Newest Film")
			code, body := postTok(t, e.srv.URL+"/api/v1/playlists", "s3cret", map[string]any{"name": "P", "from_query": "collection=Newest+Film"})
			if code >= 300 || !strings.Contains(fmt.Sprint(body), "Newest") && fmt.Sprint(body["item_count"]) == "0" {
				t.Errorf("snapshot of a new value = %d %v", code, body)
			}
		})
	}
}

// Browse hides a film's full-length file, so its values aren't offered either.
func TestMappedFilters_SkipFullFilmVideos(t *testing.T) {
	e := newShownEnv(t, "")
	ctx := context.Background()
	id := e.titled(t, "/m/full.mkv", "Full", tag("Director", "Hidden One"))
	fid, err := e.repo.CreateFilm(ctx, "Film One", 2024)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.repo.AttachFilmVideo(ctx, fid, id, nil, true); err != nil {
		t.Fatal(err)
	}
	if got := e.facets(t, "")["director"]; got != "" {
		t.Errorf("director offers %q, want nothing", got)
	}
}

func TestVisitorReads_NoReplacedTitle(t *testing.T) {
	e := newShownEnv(t, "")
	ctx := context.Background()
	v1 := e.titled(t, "/m/1.mkv", "Original alpha")
	v2 := e.titled(t, "/m/2.mkv", "Original beta")
	for _, id := range []int64{v1, v2} {
		linkPeople(t, e.repo, id, "Person One")
	}
	fid, err := e.repo.CreateFilm(ctx, "Film One", 2024)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.repo.AttachFilmVideo(ctx, fid, v1, nil, false); err != nil {
		t.Fatal(err)
	}
	e.replace(t, v1, "title", "Shown alpha")
	e.replace(t, v2, "title", "Shown beta")

	base := e.srv.URL + "/api/v1"
	for path, want := range map[string]string{
		"/media/" + itoa(v1):              "Shown alpha",
		"/media/" + itoa(v1) + "/related": "Shown beta",
		"/media":                          "Shown alpha",
		"/search?q=original":              "Shown alpha",
		"/films/" + itoa(fid):             "Shown alpha",
	} {
		code, body := getTok(t, base+path, "")
		b, _ := json.Marshal(body)
		if code != http.StatusOK || strings.Contains(string(b), "Original") || !strings.Contains(string(b), want) {
			t.Errorf("%s = %d, want %q and no original title: %s", path, code, want, b)
		}
	}
	// The owner's detail read still has the file's own title beside the shown one.
	_, body := getTok(t, base+"/media/"+itoa(v1), "s3cret")
	if v := body["video"].(map[string]any); v["title"] != "Original alpha" {
		t.Errorf("owner's video.title = %v", v["title"])
	}
}
