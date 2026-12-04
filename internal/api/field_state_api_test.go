package api_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"holodex/internal/enrich"
	"holodex/internal/extract"
	"holodex/internal/model"
	"holodex/internal/query"
	"holodex/internal/repo"
)

// F90 (testing-strategy §43.5 A2, A4, A5, A7): the API's entry points for matched:, has:, the
// People and Studios filters and the enriched sorts.

// withTwoProviders wires an enrichment service declaring provider-1 and provider-2, as the
// owner's metadata-sources.yaml would, and makes them the providers linked counts.
func withTwoProviders(t *testing.T, e *rvEnv) {
	t.Helper()
	sp := filepath.Join(filepath.Dir(e.mpath), "metadata-sources.yaml")
	if err := os.WriteFile(sp, []byte("sources:\n"+
		"  - name: provider-1\n    base_url: http://provider-1:9100\n    entity_types: [video, film]\n    enabled: true\n"+
		"  - name: provider-2\n    base_url: http://provider-2:9100\n    entity_types: [video]\n    enabled: true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	store, err := enrich.NewStore(sp, log)
	if err != nil {
		t.Fatal(err)
	}
	e.h.SetEnrichment(enrich.NewServiceWithClient(store, e.repo, log, func(src enrich.Source) enrich.ProviderClient { return enrich.NewFake(src.Name) }))
	e.repo.SetDeclaredProviders(store.Current().Names())
}

// idsOrNone reads a response's ids, which a stale read leaves out.
func idsOrNone(v any) []int64 {
	if v == nil {
		return nil
	}
	return numIDs(v)
}

// §43 A2, P0-1, SEC-14: linked is a declared provider's data on the video itself. A Film's
// enrichment (RD3), filename parsing and an undeclared provider never link a video, and the
// value suggestions after matched: never offer filename. (A video whose only provider was
// cleared is not linked: TestFieldStateFreshAfterEachWrite, "clear the video's provider".)
func TestMatchedCountsOnlyTheVideosOwnDeclaredProviders(t *testing.T) {
	e := newFSEnv(t)
	withTwoProviders(t, e)
	ctx := context.Background()
	upsert := func(entityType string, id int64, provider string) {
		t.Helper()
		if err := e.repo.UpsertEnrichment(ctx, entityType, id, provider, "x", map[string][]string{"director": {"Ann Lee"}}); err != nil {
			t.Fatal(err)
		}
	}
	fileOnly := e.video(t, "/m/v1.mkv", tag("Director", "Ann Lee"))
	prov := e.video(t, "/m/v2.mkv")
	upsert(model.EnrichEntityVideo, prov, "provider-1")
	fromName := e.video(t, "/m/v5.mkv")
	upsert(model.EnrichEntityVideo, fromName, extract.Provider)
	viaFilm := e.video(t, "/m/v6.mkv")
	film, err := e.repo.CreateFilm(ctx, "Film Six", 2020)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.repo.AttachFilmVideo(ctx, film, viaFilm, nil, false); err != nil {
		t.Fatal(err)
	}
	upsert(model.EnrichEntityFilm, film, "provider-2")
	undeclared := e.video(t, "/m/gone.mkv")
	upsert(model.EnrichEntityVideo, undeclared, "gone")

	e.want(t, `matched:provider-1`, prov)
	e.want(t, `matched:any`, prov)
	e.want(t, `-matched:any`, fileOnly, fromName, viaFilm, undeclared)

	// A name no video is linked through is refused, suggesting only the declared providers a
	// video is linked to: never filename, an undeclared name or a Film's provider alone.
	for _, name := range []string{"filename", "gone", "provider-2"} {
		code, body := getJSONTok(t, e.srv.URL+"/api/v1/media/ids?expr="+url.QueryEscape("matched:"+name), "s3cret")
		qe, _ := body["query_error"].(map[string]any)
		if sugg, _ := qe["suggestions"].([]any); code != http.StatusBadRequest || qe["code"] != query.CodeUnknownName ||
			len(sugg) != 1 || sugg[0] != "provider-1" {
			t.Errorf("matched:%s = %d %v, want 400 suggesting [provider-1]", name, code, body)
		}
	}

	// The suggestions typed after `matched:` are any plus the public provider directory.
	code, body := getJSONTok(t, e.srv.URL+"/api/v1/providers", "s3cret")
	if code != http.StatusOK {
		t.Fatalf("providers: %d %v", code, body)
	}
	var names []string
	for _, p := range body["providers"].([]any) {
		names = append(names, p.(map[string]any)["name"].(string))
	}
	if !slices.Equal(names, []string{"provider-1", "provider-2"}) {
		t.Errorf("providers offered after matched: = %v, want [provider-1 provider-2]", names)
	}
	code, body = getJSONTok(t, e.srv.URL+"/api/v1/query/values?field=matched", "s3cret")
	if vals, _ := body["values"].([]any); code != http.StatusOK || len(vals) != 0 {
		t.Errorf("query/values?field=matched = %d %v, want no values", code, body)
	}
}

// §43 A4, P0-3: a filtered People or Studios URL read again, and read a page at a time, gives
// the same ids in the same order and the same total.
func TestNamedFilterURLsRoundTrip(t *testing.T) {
	e := newNamedEnv(t)
	read := func(path string) ([]int64, int) {
		t.Helper()
		code, body := getJSONTok(t, e.srv.URL+"/api/v1/"+path, "s3cret")
		if code != http.StatusOK {
			t.Fatalf("%s: %d %v", path, code, body)
		}
		var ids []int64
		for _, it := range body["items"].([]any) {
			ids = append(ids, int64(it.(map[string]any)["id"].(float64)))
		}
		return ids, int(body["total"].(float64))
	}
	for _, path := range []string{
		"people?missing=birthdate",
		"people?link=linked&missing=birthdate",
		"people?has=bio&sort=enriched_desc",
		"people?link=unlinked&sort=enriched_asc",
		"studios?link=unlinked",
		"studios?has=country&sort=enriched_desc",
	} {
		first, total := read(path)
		if len(first) == 0 || total != len(first) {
			t.Errorf("%s = %v (total %d): the fixture doesn't exercise it", path, first, total)
			continue
		}
		if again, t2 := read(path); !slices.Equal(again, first) || t2 != total {
			t.Errorf("%s re-read = %v (%d), first %v (%d)", path, again, t2, first, total)
		}
		var paged []int64
		for off := 0; off < total; off++ {
			ids, pt := read(path + "&limit=1&offset=" + itoa(int64(off)))
			if pt != total {
				t.Errorf("%s offset %d total = %d, want %d", path, off, pt, total)
			}
			paged = append(paged, ids...)
		}
		if !slices.Equal(paged, first) {
			t.Errorf("%s paged = %v, whole %v", path, paged, first)
		}
	}
}

// §43 A4: the Films list takes none of the new parameters: each reads byte for byte as the
// plain list, for the owner and for a visitor.
func TestFilmsListIgnoresTheNewParameters(t *testing.T) {
	e := newFSEnv(t)
	ctx := context.Background()
	for _, name := range []string{"Alpha Film", "Beta Film"} {
		id, err := e.repo.CreateFilm(ctx, name, 2020)
		if err != nil {
			t.Fatal(err)
		}
		if name == "Beta Film" {
			if err := e.repo.UpsertEnrichment(ctx, model.EnrichEntityFilm, id, "fake", "x", map[string][]string{"director": {"Ann Lee"}}); err != nil {
				t.Fatal(err)
			}
		}
	}
	base := e.srv.URL + "/api/v1/films"
	for _, token := range []string{"s3cret", ""} {
		code, plain := rawGet(t, base, token)
		if code != http.StatusOK || len(rawItems(t, plain)) != 2 {
			t.Fatalf("films (%q): %d %s", token, code, plain)
		}
		for _, qs := range []string{"link=linked", "link=unlinked", "has=director", "missing=director", "sort=enriched_desc", "sort=enriched_asc"} {
			if code, got := rawGet(t, base+"?"+qs, token); code != http.StatusOK || string(got) != string(plain) {
				t.Errorf("films?%s (%q) = %d %s, want %s", qs, token, code, got, plain)
			}
		}
	}
}

// §43 A5, P0-8, SEC-12, SEC-15: a visitor's has: is refused as matched: is, at /media,
// /query/parse and on a public smart playlist; a visitor's list items carry no count and no
// link state. (/media/ids is TestHasRefusesFieldsItCannotCheck; the People and Studios
// parameters and the enriched sorts are TestNamedListFiltersAreOwnerOnly.)
func TestVisitorHasRefusedAtEveryEntryPoint(t *testing.T) {
	e := newNamedEnv(t)
	base := e.srv.URL + "/api/v1"
	has := url.QueryEscape("has:director")
	// /media answers as it does a visitor's matched: or missing_facet; /query/parse names the code.
	code, body := getJSONTok(t, base+"/media?expr="+has, "")
	_, facet := getJSONTok(t, base+"/media?missing_facet=title", "")
	if code != http.StatusUnauthorized || body["error"] != facet["error"] {
		t.Errorf("visitor /media has: = %d %v, want 401 like missing_facet (%v)", code, body, facet)
	}
	code, body = getJSONTok(t, base+"/query/parse?expr="+has, "")
	if qe, _ := body["query_error"].(map[string]any); code != http.StatusUnauthorized || qe["code"] != query.CodeOwnerOnly {
		t.Errorf("visitor /query/parse has: = %d %v, want 401 %s", code, body, query.CodeOwnerOnly)
	}
	for _, path := range []string{"/media?expr=" + has, "/query/parse?expr=" + has} {
		if code, body := getJSONTok(t, base+path, "s3cret"); code != http.StatusOK {
			t.Errorf("owner %s = %d %v", path, code, body)
		}
	}

	// Made public past the API's refusal, the playlist reads as owner_only and evaluates nothing.
	pl := namedSmart(t, base, "Directed", "has:director", nil)
	public := model.PlaylistPublic
	if err := e.repo.UpdatePlaylist(context.Background(), pl, repo.PlaylistPatch{Visibility: &public}); err != nil {
		t.Fatal(err)
	}
	for _, token := range []string{"", "s3cret"} {
		code, body := getJSONTok(t, base+"/playlists/"+itoa(pl), token)
		if kinds := staleKinds(body); code != http.StatusOK || len(kinds) != 1 || kinds[0] != "owner_only" ||
			len(body["items"].([]any)) != 0 || len(idsOrNone(body["ids"])) != 0 {
			t.Errorf("public has: playlist (%q): %d stale %v items %v ids %v", token, code, body["stale_refs"], body["items"], body["ids"])
		}
	}

	// Ann Lee is linked, enriched and has a birthdate: her visitor item says none of it.
	for _, path := range []string{"people", "studios", "media"} {
		code, raw := rawGet(t, base+"/"+path, "")
		if code != http.StatusOK {
			t.Fatalf("visitor %s: %d", path, code)
		}
		for _, it := range rawItems(t, raw) {
			var item map[string]any
			if err := json.Unmarshal(it, &item); err != nil {
				t.Fatal(err)
			}
			for _, key := range []string{"enriched", "linked", "link", "matched", "has", "missing", "field_state"} {
				if _, ok := item[key]; ok {
					t.Errorf("visitor %s item carries %q: %s", path, key, it)
				}
			}
		}
	}
}

// §43 A7, P0-6, P0-9: a playlist saved with the retired Completeness sort opens in the default
// sort with no error, for the owner and on a public read; has: runs live in a smart playlist.
func TestSavedPlaylistsAfterTheScoreRetired(t *testing.T) {
	e := newFSEnv(t)
	base := e.srv.URL + "/api/v1"
	with := e.titled(t, "/m/a.mkv", "Plain Alpha", tag("Director", "Ann Lee"))
	e.titled(t, "/m/b.mkv", "Plain Bravo")
	also := e.titled(t, "/m/c.mkv", "Plain Charlie", tag("Director", "Bo Diaz"))
	e.titled(t, "/m/d.mkv", "Plain Delta")

	plain := namedSmart(t, base, "Plain", "plain", nil)
	retired, public := "completeness_asc", model.PlaylistPublic
	if err := e.repo.UpdatePlaylist(context.Background(), plain, repo.PlaylistPatch{Sort: &retired, Visibility: &public}); err != nil {
		t.Fatal(err)
	}
	_, media := getJSONTok(t, base+"/media/ids?expr=plain", "")
	want := numIDs(media["ids"])
	if len(want) != 4 || want[0] <= want[3] {
		t.Fatalf("default order /media/ids = %v, want 4 ids newest first", want)
	}
	for _, token := range []string{"s3cret", ""} {
		code, body := getJSONTok(t, base+"/playlists/"+itoa(plain), token)
		if code != http.StatusOK || len(staleKinds(body)) != 0 || !slices.Equal(idsOrNone(body["ids"]), want) {
			t.Errorf("completeness_asc playlist (%q): %d stale %v ids %v, want %v", token, code, body["stale_refs"], body["ids"], want)
		}
	}

	directed := namedSmart(t, base, "Directed", "has:director", nil)
	got, body := plIDs(t, base, directed, "s3cret")
	slices.Sort(got)
	if len(staleKinds(body)) != 0 || !slices.Equal(got, []int64{with, also}) || !slices.Equal(got, e.ids(t, "has:director", "s3cret")) {
		t.Errorf("has:director playlist = %v stale %v, want [%d %d]", got, body["stale_refs"], with, also)
	}
}
