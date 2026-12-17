package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"sort"
	"strings"
	"sync"
	"testing"
)

// ---- handler tests (no real TMDB) ----

func TestHealthz(t *testing.T) {
	h := newHandler(nil, newDiscardLogger())
	w := httptest.NewRecorder()
	h.healthz(w, httptest.NewRequest("GET", "/healthz", nil))
	if w.Code != 200 {
		t.Fatalf("code = %d, want 200", w.Code)
	}
	var body map[string]string
	json.NewDecoder(w.Body).Decode(&body) //nolint:errcheck
	if body["provider"] != "tmdb" {
		t.Errorf("provider = %q, want tmdb", body["provider"])
	}
	if body["status"] != "ok" {
		t.Errorf("status = %q, want ok", body["status"])
	}
}

func TestDescribe(t *testing.T) {
	h := newHandler(nil, newDiscardLogger())
	w := httptest.NewRecorder()
	h.describe(w, httptest.NewRequest("GET", "/describe", nil))
	if w.Code != 200 {
		t.Fatalf("code = %d, want 200", w.Code)
	}
	var body describeResponse
	json.NewDecoder(w.Body).Decode(&body) //nolint:errcheck
	if body.ProtocolVersion != 1 {
		t.Errorf("protocol_version = %d, want 1", body.ProtocolVersion)
	}
	hasType := func(want string) bool {
		for _, et := range body.EntityTypes {
			if et == want {
				return true
			}
		}
		return false
	}
	if !hasType("person") {
		t.Errorf("entity_types = %v, want to contain person", body.EntityTypes)
	}
	if !hasType("video") {
		t.Errorf("entity_types = %v, want to contain video", body.EntityTypes)
	}
	if len(body.AssetKinds) == 0 || body.AssetKinds[0] != "photo" {
		t.Errorf("asset_kinds = %v, want [photo]", body.AssetKinds)
	}
	// photo must NOT appear in fields (ADR-039 §2).
	for _, f := range body.Fields {
		if f == "photo" {
			t.Error("photo must not be in fields[] — it belongs in asset_kinds[]")
		}
	}
	if !body.Credits {
		t.Error("credits = false, want true (video enrich emits structured people[], §4.5)")
	}
}

func TestResolveUnknownEntityType(t *testing.T) {
	h := newHandler(nil, newDiscardLogger())
	w := httptest.NewRecorder()
	body := `{"entity_type":"series","hint":{"query":"test"}}`
	h.resolve(w, httptest.NewRequest("POST", "/resolve", strings.NewReader(body)))
	if w.Code != 200 {
		t.Fatalf("code = %d, want 200", w.Code)
	}
	var resp map[string]any
	json.NewDecoder(w.Body).Decode(&resp) //nolint:errcheck
	cands, _ := resp["candidates"].([]any)
	if len(cands) != 0 {
		t.Errorf("candidates = %v, want []", cands)
	}
}

func TestEnrichUnknownEntityType(t *testing.T) {
	h := newHandler(nil, newDiscardLogger())
	w := httptest.NewRecorder()
	body := `{"entity_type":"series","external_id":"tmdb:608"}`
	h.enrich(w, httptest.NewRequest("POST", "/enrich", strings.NewReader(body)))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("code = %d, want 400", w.Code)
	}
}

// ---- TMDB client tests (mocked TMDB API) ----

func TestTMDBResolveNameSearch(t *testing.T) {
	srv := fakeTMDB(t)
	c := clientWith(srv)

	cands, err := c.resolve(context.Background(), hintBody{Query: "Hayao Miyazaki"}, "person")
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if len(cands) == 0 {
		t.Fatal("no candidates")
	}
	if cands[0].ExternalID != "tmdb:608" {
		t.Errorf("external_id = %q, want tmdb:608", cands[0].ExternalID)
	}
	if cands[0].Namespace != "tmdb" {
		t.Errorf("namespace = %q, want tmdb", cands[0].Namespace)
	}
	if cands[0].Confidence <= 0 || cands[0].Confidence > 1 {
		t.Errorf("confidence %v not in (0,1]", cands[0].Confidence)
	}
}

func TestTMDBResolveNoMatch(t *testing.T) {
	srv := fakeTMDB(t)
	c := clientWith(srv)

	cands, err := c.resolve(context.Background(), hintBody{Query: "xyzzy_no_match_9999"}, "person")
	if err != nil {
		t.Fatalf("resolve no-match: %v", err)
	}
	if len(cands) != 0 {
		t.Errorf("candidates = %v, want []", cands)
	}
}

func TestTMDBResolveByTMDBID(t *testing.T) {
	srv := fakeTMDB(t)
	c := clientWith(srv)

	cands, err := c.resolve(context.Background(), hintBody{ExternalIDs: []string{"tmdb:608"}}, "person")
	if err != nil {
		t.Fatalf("resolve by tmdb id: %v", err)
	}
	if len(cands) != 1 || cands[0].ExternalID != "tmdb:608" {
		t.Errorf("candidates = %v", cands)
	}
	if cands[0].Confidence != 1.0 {
		t.Errorf("confidence = %v, want 1.0 for direct-id path", cands[0].Confidence)
	}
}

func TestTMDBResolveByIMDBID(t *testing.T) {
	srv := fakeTMDB(t)
	c := clientWith(srv)

	cands, err := c.resolve(context.Background(), hintBody{ExternalIDs: []string{"imdb:nm0594503"}}, "person")
	if err != nil {
		t.Fatalf("resolve by imdb id: %v", err)
	}
	if len(cands) == 0 {
		t.Fatal("no candidates for imdb id")
	}
	if cands[0].Namespace != "tmdb" {
		t.Errorf("namespace = %q, want tmdb", cands[0].Namespace)
	}
}

// profile_url (F47, RD6/P1-1) is the real themoviedb.org page for a match — Holodex
// scheme-validates it server-side, so this sidecar just needs to emit the real URL
// for each entity kind it resolves.
func TestTMDBResolveProfileURL(t *testing.T) {
	srv := fakeTMDB(t)
	c := clientWith(srv)
	ctx := context.Background()

	person, err := c.resolve(ctx, hintBody{Query: "Hayao Miyazaki"}, "person")
	if err != nil || len(person) == 0 {
		t.Fatalf("resolve person: cands=%v err=%v", person, err)
	}
	if want := "https://www.themoviedb.org/person/608-hayao-miyazaki"; person[0].ProfileURL != want {
		t.Errorf("person profile_url = %q, want %q", person[0].ProfileURL, want)
	}

	movie, err := c.resolve(ctx, hintBody{Query: "Fight Club"}, "video")
	if err != nil || len(movie) == 0 {
		t.Fatalf("resolve movie: cands=%v err=%v", movie, err)
	}
	if want := "https://www.themoviedb.org/movie/550-fight-club"; movie[0].ProfileURL != want {
		t.Errorf("movie profile_url = %q, want %q", movie[0].ProfileURL, want)
	}

	studio, err := c.resolve(ctx, hintBody{Query: "Studio Ghibli"}, "studio")
	if err != nil || len(studio) == 0 {
		t.Fatalf("resolve studio: cands=%v err=%v", studio, err)
	}
	if want := "https://www.themoviedb.org/company/10342-studio-ghibli"; studio[0].ProfileURL != want {
		t.Errorf("studio profile_url = %q, want %q", studio[0].ProfileURL, want)
	}
}

// F64 (HOLODEX-406): every candidate builder emits image_url at the w185 rendition
// of the match's own image path — person profile_path, movie poster_path, company
// logo_path — and omits the key when the path is empty. Never `original`: Holodex
// does not download this one, the owner's browser does.
func TestTMDBResolveImageURL(t *testing.T) {
	srv := fakeTMDB(t)
	c := clientWith(srv)
	ctx := context.Background()

	person, err := c.resolve(ctx, hintBody{Query: "Hayao Miyazaki"}, "person")
	if err != nil || len(person) == 0 {
		t.Fatalf("resolve person: cands=%v err=%v", person, err)
	}
	if want := "https://image.tmdb.org/t/p/w185/akhpeJSfFKMValElDDjsKi2jryl.jpg"; person[0].ImageURL != want {
		t.Errorf("person search image_url = %q, want %q", person[0].ImageURL, want)
	}
	byID, err := c.resolve(ctx, hintBody{ExternalIDs: []string{"tmdb:608"}}, "person")
	if err != nil || len(byID) == 0 {
		t.Fatalf("resolve person by id: cands=%v err=%v", byID, err)
	}
	if want := "https://image.tmdb.org/t/p/w185/akhpeJSfFKMValElDDjsKi2jryl.jpg"; byID[0].ImageURL != want {
		t.Errorf("person by-id image_url = %q, want %q", byID[0].ImageURL, want)
	}

	// Movie hits serve two entities (HOLODEX-414): a video row gets the w300
	// backdrop (poster when the title has none), a film row always the w185 poster.
	const backdrop = "https://image.tmdb.org/t/p/w300/hZkgoQYus5vegHoetLkCJzb17zJ.jpg"
	const poster = "https://image.tmdb.org/t/p/w185/pB8BM7pdSp6B6Ih7QZ4DrQ3PmJK.jpg"
	movie, err := c.resolve(ctx, hintBody{Query: "Fight Club"}, "video")
	if err != nil || len(movie) < 3 {
		t.Fatalf("resolve movie: cands=%v err=%v", movie, err)
	}
	if movie[0].ImageURL != backdrop {
		t.Errorf("video search image_url = %q, want the backdrop %q", movie[0].ImageURL, backdrop)
	}
	if movie[1].ImageURL != "" {
		t.Errorf("movie with neither path must omit image_url, got %q", movie[1].ImageURL)
	}
	if want := "https://image.tmdb.org/t/p/w185/remaster_poster.jpg"; movie[2].ImageURL != want {
		t.Errorf("video hit without a backdrop falls back to the poster: got %q, want %q", movie[2].ImageURL, want)
	}
	film, err := c.resolve(ctx, hintBody{Query: "Fight Club"}, "film")
	if err != nil || len(film) < 1 {
		t.Fatalf("resolve film: cands=%v err=%v", film, err)
	}
	if film[0].ImageURL != poster {
		t.Errorf("film search image_url = %q, want the poster %q", film[0].ImageURL, poster)
	}
	for _, tc := range []struct{ entity, want string }{{"video", backdrop}, {"film", poster}} {
		byTMDB, err := c.resolve(ctx, hintBody{ExternalIDs: []string{"tmdb:550"}}, tc.entity)
		if err != nil || len(byTMDB) != 1 {
			t.Fatalf("resolve %s by tmdb id: cands=%v err=%v", tc.entity, byTMDB, err)
		}
		if byTMDB[0].ImageURL != tc.want {
			t.Errorf("%s by-id image_url = %q, want %q", tc.entity, byTMDB[0].ImageURL, tc.want)
		}
		byIMDB, err := c.resolve(ctx, hintBody{ExternalIDs: []string{"imdb:tt0137523"}}, tc.entity)
		if err != nil || len(byIMDB) != 1 {
			t.Fatalf("resolve %s by imdb id: cands=%v err=%v", tc.entity, byIMDB, err)
		}
		if byIMDB[0].ImageURL != tc.want {
			t.Errorf("%s by-imdb image_url = %q, want %q", tc.entity, byIMDB[0].ImageURL, tc.want)
		}
	}

	studio, err := c.resolve(ctx, hintBody{Query: "Studio Ghibli"}, "studio")
	if err != nil || len(studio) == 0 {
		t.Fatalf("resolve studio: cands=%v err=%v", studio, err)
	}
	if want := "https://image.tmdb.org/t/p/w185/eS79pslnoLbjIeoBIkjfgDkD2LN.png"; studio[0].ImageURL != want {
		t.Errorf("studio search image_url = %q, want %q", studio[0].ImageURL, want)
	}

	// The wire shape: present as `image_url`, absent (not "") when there is none.
	raw, _ := json.Marshal(movie)
	if !strings.Contains(string(raw), `"image_url":"https://image.tmdb.org/t/p/w300/`) {
		t.Errorf("image_url missing from the JSON candidate: %s", raw)
	}
	if strings.Contains(string(raw), `"image_url":""`) {
		t.Errorf("an empty image_url must be omitted, not sent as \"\": %s", raw)
	}
}

func TestTMDBEnrich(t *testing.T) {
	srv := fakeTMDB(t)
	c := clientWith(srv)

	res, err := c.enrich(context.Background(), "tmdb:608", "person")
	if err != nil {
		t.Fatalf("enrich: %v", err)
	}
	if len(res.Fields["bio"]) == 0 {
		t.Error("bio field missing")
	}
	if len(res.Fields["birthdate"]) == 0 {
		t.Error("birthdate field missing")
	}
	if len(res.Fields["aliases"]) == 0 {
		t.Error("aliases field missing")
	}
	// website is the person's own site, never the TMDB page — that link is the
	// badge's, via link_templates (F63, HOLODEX-391).
	if got := res.Fields["website"]; len(got) != 1 || got[0] != "https://www.ghibli.jp/" {
		t.Errorf("website = %v, want [https://www.ghibli.jp/]", got)
	}
	// Expect: headshot (first profile) + gallery (second profile) + banner (first backdrop).
	if len(res.Assets) < 3 {
		t.Errorf("want ≥3 assets (headshot+gallery+banner), got %d: %v", len(res.Assets), res.Assets)
	}
	if res.Assets[0].Kind != "headshot" {
		t.Errorf("assets[0].kind = %q, want headshot", res.Assets[0].Kind)
	}
	if !strings.HasPrefix(res.Assets[0].URL, "https://image.tmdb.org/") {
		t.Errorf("asset URL = %q, want https://image.tmdb.org/...", res.Assets[0].URL)
	}
	if res.Assets[1].Kind != "gallery" {
		t.Errorf("assets[1].kind = %q, want gallery", res.Assets[1].Kind)
	}
	// Banner should be present (backdrop1.jpg, aspect_ratio 1.778 from tagged_images).
	hasBanner := false
	for _, a := range res.Assets {
		if a.Kind == "banner" {
			hasBanner = true
		}
	}
	if !hasBanner {
		t.Errorf("no banner asset found in %v", res.Assets)
	}
}

func TestTMDBEnrichUnknownID(t *testing.T) {
	srv := fakeTMDB(t)
	c := clientWith(srv)

	_, err := c.enrich(context.Background(), "tmdb:999999999", "person")
	if err == nil {
		t.Fatal("expected error for unknown id")
	}
}

func TestTMDBEnrichBadIDFormat(t *testing.T) {
	c := newTMDBClient("tok", "", "en-US")
	if _, err := c.enrich(context.Background(), "notanid", "person"); err == nil {
		t.Error("expected error for missing namespace prefix")
	}
	if _, err := c.enrich(context.Background(), "imdb:nm0594503", "person"); err == nil {
		t.Error("expected error for non-tmdb namespace")
	}
}

func TestTMDBResolveMovieByName(t *testing.T) {
	srv := fakeTMDB(t)
	c := clientWith(srv)

	cands, err := c.resolve(context.Background(), hintBody{Query: "Fight Club"}, "video")
	if err != nil {
		t.Fatalf("resolve movie: %v", err)
	}
	if len(cands) == 0 {
		t.Fatal("no movie candidates")
	}
	if cands[0].ExternalID != "tmdb:550" {
		t.Errorf("external_id = %q, want tmdb:550", cands[0].ExternalID)
	}
	if cands[0].Disambiguation == "" {
		t.Error("movie candidate should have a year in disambiguation")
	}
}

func TestTMDBResolveMovieByTMDBID(t *testing.T) {
	srv := fakeTMDB(t)
	c := clientWith(srv)

	cands, err := c.resolve(context.Background(), hintBody{ExternalIDs: []string{"tmdb:550"}}, "video")
	if err != nil {
		t.Fatalf("resolve movie by id: %v", err)
	}
	if len(cands) != 1 || cands[0].ExternalID != "tmdb:550" {
		t.Errorf("candidates = %v", cands)
	}
	if cands[0].Confidence != 1.0 {
		t.Errorf("confidence = %v, want 1.0 for direct-id path", cands[0].Confidence)
	}
}

// F96 P0-4 (testing-strategy §51 I4): an unknown TMDB id is no candidates, not an error.
func TestTMDBResolveMovieUnknownTMDBID(t *testing.T) {
	srv := fakeTMDB(t)
	c := clientWith(srv)

	cands, err := c.resolve(context.Background(), hintBody{Query: "tmdb:99999999", ExternalIDs: []string{"tmdb:99999999"}}, "video")
	if err != nil {
		t.Fatalf("resolve unknown id: %v", err)
	}
	if len(cands) != 0 {
		t.Errorf("candidates = %v, want none", cands)
	}
}

// F96 P0-4, HOLODEX-667 (testing-strategy §51 I6): an unknown TMDB person or company
// id is no candidates, not an error.
func TestTMDBResolve_UnknownPersonAndCompanyID(t *testing.T) {
	srv := fakeTMDB(t)
	c := clientWith(srv)
	for _, entity := range []string{"person", "studio"} {
		cands, err := c.resolve(context.Background(), hintBody{Query: "tmdb:99999999", ExternalIDs: []string{"tmdb:99999999"}}, entity)
		if err != nil {
			t.Fatalf("%s: resolve unknown id: %v", entity, err)
		}
		if len(cands) != 0 {
			t.Errorf("%s: candidates = %v, want none", entity, cands)
		}
	}
}

// HOLODEX-672: Holodex sends a typed ID as the query too. An unknown one must stay no
// candidates, never fall through to a word search for "tmdb:…" that answers with noise.
func TestTMDBResolve_TypedIDNeverSearched(t *testing.T) {
	searches := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/search/") {
			searches++
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"results":[{"id":1,"title":"Noise","name":"Noise"}]}`))
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()
	c := clientWith(srv)
	for _, entity := range []string{"video", "person", "studio"} {
		h := hintBody{Query: "TMDB:99999999", ExternalIDs: []string{"tmdb:99999999"}}
		cands, err := c.resolve(context.Background(), h, entity)
		if err != nil {
			t.Fatalf("%s: resolve: %v", entity, err)
		}
		if len(cands) != 0 || searches != 0 {
			t.Errorf("%s: candidates = %v after %d searches, want none and no search", entity, cands, searches)
		}
	}
}

func TestTMDBResolveMovieByIMDBID(t *testing.T) {
	srv := fakeTMDB(t)
	c := clientWith(srv)

	cands, err := c.resolve(context.Background(), hintBody{ExternalIDs: []string{"imdb:tt0137523"}}, "video")
	if err != nil {
		t.Fatalf("resolve movie by imdb id: %v", err)
	}
	if len(cands) == 0 {
		t.Fatal("no movie candidates for imdb id")
	}
	if cands[0].Namespace != "tmdb" {
		t.Errorf("namespace = %q, want tmdb", cands[0].Namespace)
	}
}

func TestTMDBEnrichMovie(t *testing.T) {
	srv := fakeTMDB(t)
	c := clientWith(srv)

	res, err := c.enrich(context.Background(), "tmdb:550", "video")
	if err != nil {
		t.Fatalf("enrich movie: %v", err)
	}
	if len(res.Fields["overview"]) == 0 {
		t.Error("overview field missing")
	}
	if len(res.Fields["release_date"]) == 0 {
		t.Error("release_date field missing")
	}
	if len(res.Fields["genres"]) == 0 {
		t.Error("genres field missing")
	}
	if len(res.Fields["poster_url"]) == 0 {
		t.Error("poster_url field missing")
	}
	if !strings.HasPrefix(res.Fields["poster_url"][0], "https://image.tmdb.org/") {
		t.Errorf("poster_url = %q, want https://image.tmdb.org/...", res.Fields["poster_url"][0])
	}
	// Credits-sourced fields.
	if len(res.Fields["actors"]) == 0 {
		t.Error("actors field missing")
	}
	if res.Fields["actors"][0] != "Brad Pitt" {
		t.Errorf("actors[0] = %q, want Brad Pitt", res.Fields["actors"][0])
	}
	if len(res.Fields["director"]) == 0 || res.Fields["director"][0] != "David Fincher" {
		t.Errorf("director = %v, want [David Fincher]", res.Fields["director"])
	}
	if len(res.Fields["studio"]) == 0 {
		t.Error("studio field missing")
	}
	// The _studio_external_ids sidecar (ADR-054) carries each company's TMDB id,
	// self-describing as "tmdb:<id> <name>" and aligned with the studio names.
	sidecar := res.Fields[studioExternalIDsField]
	if len(sidecar) != 2 {
		t.Fatalf("_studio_external_ids = %v, want 2 entries", sidecar)
	}
	if sidecar[0] != "tmdb:508 Regency Enterprises" {
		t.Errorf("sidecar[0] = %q, want %q", sidecar[0], "tmdb:508 Regency Enterprises")
	}
	if sidecar[1] != "tmdb:711 Fox 2000 Pictures" {
		t.Errorf("sidecar[1] = %q, want %q", sidecar[1], "tmdb:711 Fox 2000 Pictures")
	}
	// homepage is the film's own site, never the TMDB page — that link is the
	// badge's, via link_templates (F63, HOLODEX-391).
	if got := res.Fields["homepage"]; len(got) != 1 || got[0] != "http://www.foxmovies.com/movies/fight-club" {
		t.Errorf("homepage = %v, want [http://www.foxmovies.com/movies/fight-club]", got)
	}
	// Movie fields go into Fields, not Assets.
	if len(res.Assets) != 0 {
		t.Errorf("movie enrich should have no assets, got %v", res.Assets)
	}

	// Structured people[] credits (contract §4.5, F32): Helena Bonham Carter has no
	// TMDB id in the fixture and must be skipped (ADR-055 — id-less is refused, not
	// name-matched) even though she's still present in the flat actors field above.
	// Brad Pitt + David Fincher carry a headshot; Edward Norton has an id but no
	// profile_path, so his headshot is omitted.
	if len(res.People) != 3 {
		t.Fatalf("people = %+v, want 3 (Brad Pitt, Edward Norton, David Fincher; Helena Bonham Carter skipped)", res.People)
	}
	pitt := res.People[0]
	if pitt.Name != "Brad Pitt" || pitt.Role != "actor" || pitt.ExternalID != "tmdb:287" || pitt.Order != 0 {
		t.Errorf("people[0] = %+v, want Brad Pitt/actor/tmdb:287/order 0", pitt)
	}
	if pitt.Headshot == nil || pitt.Headshot.Kind != "photo" ||
		!strings.HasPrefix(pitt.Headshot.URL, "https://image.tmdb.org/") {
		t.Errorf("people[0].headshot = %+v, want a photo asset", pitt.Headshot)
	}
	norton := res.People[1]
	if norton.Name != "Edward Norton" || norton.ExternalID != "tmdb:819" || norton.Headshot != nil {
		t.Errorf("people[1] = %+v, want Edward Norton/tmdb:819/no headshot", norton)
	}
	fincher := res.People[2]
	if fincher.Name != "David Fincher" || fincher.Role != "director" || fincher.ExternalID != "tmdb:7467" {
		t.Errorf("people[2] = %+v, want David Fincher/director/tmdb:7467", fincher)
	}
	if fincher.Headshot == nil {
		t.Error("people[2] (David Fincher) should carry a headshot")
	}
}

func TestTMDBEnrichMovieNoPoster(t *testing.T) {
	det := movieDetails{
		ID:          1,
		Title:       "Silent Film",
		Overview:    "A film with no poster.",
		ReleaseDate: "1920-01-01",
		PosterPath:  "",
	}
	res := buildMovieEnrichResponse(det, movieCredits{}, "video")
	if _, ok := res.Fields["poster_url"]; ok {
		t.Error("poster_url should not be set when PosterPath is empty")
	}
	// No homepage on TMDB → the field is omitted, not filled with the TMDB page
	// (F63 P0-3: the TMDB link belongs to the badge, and an empty row is worse than
	// no row).
	if got, ok := res.Fields["homepage"]; ok {
		t.Errorf("homepage = %v, want omitted when TMDB has none", got)
	}
}

func TestDescribeAdvertisesStudio(t *testing.T) {
	h := newHandler(nil, newDiscardLogger())
	w := httptest.NewRecorder()
	h.describe(w, httptest.NewRequest("GET", "/describe", nil))
	var body describeResponse
	json.NewDecoder(w.Body).Decode(&body) //nolint:errcheck
	hasType := false
	for _, et := range body.EntityTypes {
		if et == "studio" {
			hasType = true
		}
	}
	if !hasType {
		t.Errorf("entity_types = %v, want to contain studio", body.EntityTypes)
	}
	for _, want := range []string{"description", "country"} {
		found := false
		for _, f := range body.Fields {
			if f == want {
				found = true
			}
		}
		if !found {
			t.Errorf("fields missing %q; got %v", want, body.Fields)
		}
	}
	// logo is an asset kind (F51, ADR-079), NOT a plain field.
	for _, f := range body.Fields {
		if f == "logo" {
			t.Error("logo must be an asset kind, not a field (F51, ADR-079)")
		}
	}
	hasLogoKind := false
	for _, k := range body.AssetKinds {
		if k == "logo" {
			hasLogoKind = true
		}
	}
	if !hasLogoKind {
		t.Errorf("asset_kinds missing \"logo\"; got %v", body.AssetKinds)
	}
}

func TestTMDBResolveStudioByName(t *testing.T) {
	c := clientWith(fakeTMDB(t))
	cands, err := c.resolve(context.Background(), hintBody{Query: "Ghibli"}, "studio")
	if err != nil {
		t.Fatalf("resolve studio: %v", err)
	}
	if len(cands) != 1 || cands[0].ExternalID != "tmdb:10342" {
		t.Fatalf("candidates = %+v", cands)
	}
	if cands[0].Label != "Studio Ghibli" {
		t.Errorf("label = %q, want Studio Ghibli", cands[0].Label)
	}
	// Origin country is the disambiguation hint shown in the picker.
	if cands[0].Disambiguation != "JP" {
		t.Errorf("disambiguation = %q, want JP", cands[0].Disambiguation)
	}
}

func TestTMDBResolveStudioByID(t *testing.T) {
	c := clientWith(fakeTMDB(t))
	cands, err := c.resolve(context.Background(), hintBody{ExternalIDs: []string{"tmdb:10342"}}, "studio")
	if err != nil {
		t.Fatalf("resolve studio by id: %v", err)
	}
	if len(cands) != 1 || cands[0].ExternalID != "tmdb:10342" || cands[0].Confidence != 1.0 {
		t.Fatalf("candidates = %+v, want one tmdb:10342 at confidence 1.0", cands)
	}
}

func TestTMDBEnrichStudio(t *testing.T) {
	c := clientWith(fakeTMDB(t))
	res, err := c.enrich(context.Background(), "tmdb:10342", "studio")
	if err != nil {
		t.Fatalf("enrich studio: %v", err)
	}
	if len(res.Fields["description"]) == 0 {
		t.Error("description field missing")
	}
	if got := res.Fields["country"]; len(got) == 0 || got[0] != "JP" {
		t.Errorf("country = %v, want [JP]", got)
	}
	// homepage present → website is the official site.
	if got := res.Fields["website"]; len(got) == 0 || got[0] != "https://www.ghibli.jp" {
		t.Errorf("website = %v, want [https://www.ghibli.jp]", got)
	}
	// logo is an image asset on image.tmdb.org (F51, ADR-079), never a field.
	if _, ok := res.Fields["logo"]; ok {
		t.Errorf("logo should not be a field: %v", res.Fields["logo"])
	}
	if len(res.Assets) != 1 || res.Assets[0].Kind != "logo" || !strings.HasPrefix(res.Assets[0].URL, "https://image.tmdb.org/") {
		t.Errorf("assets = %+v, want one logo asset on image.tmdb.org", res.Assets)
	}
}

func TestTMDBEnrichStudioNoWebsite(t *testing.T) {
	c := clientWith(fakeTMDB(t))
	res, err := c.enrich(context.Background(), "tmdb:9999", "studio")
	if err != nil {
		t.Fatalf("enrich studio: %v", err)
	}
	// No homepage → website omitted; the TMDB company page is the badge's link via
	// link_templates, no longer a field fallback (F63 P0-3).
	if got, ok := res.Fields["website"]; ok {
		t.Errorf("website = %v, want omitted when TMDB has no homepage", got)
	}
	// No logo_path → no logo field (nothing to render).
	if _, ok := res.Fields["logo"]; ok {
		t.Error("logo should be absent when logo_path is empty")
	}
}

func TestNoSecretsInResponses(t *testing.T) {
	const secret = "super-secret-token-never-log-this"
	h := newHandler(newTMDBClient(secret, "", "en-US"), newDiscardLogger())

	for _, tt := range []struct {
		name string
		fn   func(http.ResponseWriter, *http.Request)
		req  *http.Request
	}{
		{"healthz", h.healthz, httptest.NewRequest("GET", "/healthz", nil)},
		{"describe", h.describe, httptest.NewRequest("GET", "/describe", nil)},
	} {
		w := httptest.NewRecorder()
		tt.fn(w, tt.req)
		if strings.Contains(w.Body.String(), secret) {
			t.Errorf("%s response leaks the token", tt.name)
		}
	}
}

func TestBioTrimAtSentence(t *testing.T) {
	long := strings.Repeat("sentence. ", 500) // 5000 chars
	result := trimAtSentence(long, 4000)
	if len(result) > 4000 {
		t.Errorf("trimAtSentence result too long: %d", len(result))
	}
	if !strings.HasSuffix(result, ".") {
		t.Errorf("expected sentence boundary trim, got: ...%q", result[len(result)-10:])
	}
}

func TestRankConfidence(t *testing.T) {
	first := rankConfidence(0, 0)
	second := rankConfidence(1, 0)
	if first <= second {
		t.Errorf("rank 0 confidence %v should be > rank 1 confidence %v", first, second)
	}
	if first > 1.0 {
		t.Errorf("confidence %v exceeds 1.0", first)
	}
	withPop := rankConfidence(0, 50)
	if withPop < first {
		t.Errorf("popularity bonus not applied: %v < %v", withPop, first)
	}
	floor := rankConfidence(100, 0)
	if floor < 0.1 {
		t.Errorf("confidence floor < 0.1: %v", floor)
	}
}

func TestEnrichNilAssetWhenNoProfilePath(t *testing.T) {
	det := personDetails{
		ID:          1,
		Name:        "No Photo",
		Biography:   "A person without a profile photo.",
		Birthday:    "1990-01-01",
		ProfilePath: "", // no photo
	}
	res := buildEnrichResponse(det, personImagesResult{}, taggedImagesResult{})
	if len(res.Assets) != 0 {
		t.Errorf("expected no assets when ProfilePath is empty, got %v", res.Assets)
	}
}

func TestBuildEnrichResponseMultiplePhotos(t *testing.T) {
	det := personDetails{ID: 1, Name: "Test Person", ProfilePath: "/fallback.jpg"}
	imgs := personImagesResult{
		Profiles: []personProfile{
			{FilePath: "/photo1.jpg", AspectRatio: 0.667},
			{FilePath: "/photo2.jpg", AspectRatio: 0.667},
			{FilePath: "/photo3.jpg", AspectRatio: 0.667},
		},
	}
	tags := taggedImagesResult{
		Results: []taggedImageEntry{
			{FilePath: "/portrait_tagged.jpg", AspectRatio: 0.667}, // skipped: portrait
			{FilePath: "/backdrop.jpg", AspectRatio: 1.778},        // banner
		},
	}
	res := buildEnrichResponse(det, imgs, tags)

	if len(res.Assets) != 4 { // 1 headshot + 2 gallery + 1 banner
		t.Fatalf("want 4 assets, got %d: %v", len(res.Assets), res.Assets)
	}
	if res.Assets[0].Kind != "headshot" || res.Assets[0].URL != "https://image.tmdb.org/t/p/original/photo1.jpg" {
		t.Errorf("assets[0] = %+v, want headshot /photo1.jpg", res.Assets[0])
	}
	if res.Assets[1].Kind != "gallery" {
		t.Errorf("assets[1].kind = %q, want gallery", res.Assets[1].Kind)
	}
	if res.Assets[2].Kind != "gallery" {
		t.Errorf("assets[2].kind = %q, want gallery", res.Assets[2].Kind)
	}
	if res.Assets[3].Kind != "banner" || res.Assets[3].URL != "https://image.tmdb.org/t/p/original/backdrop.jpg" {
		t.Errorf("assets[3] = %+v, want banner /backdrop.jpg", res.Assets[3])
	}
}

func TestBuildEnrichResponseFallsBackToProfilePath(t *testing.T) {
	det := personDetails{ID: 1, Name: "Fallback Person", ProfilePath: "/main.jpg"}
	// Empty images result (e.g. the /images call failed)
	res := buildEnrichResponse(det, personImagesResult{}, taggedImagesResult{})
	if len(res.Assets) != 1 {
		t.Fatalf("want 1 asset (fallback), got %d: %v", len(res.Assets), res.Assets)
	}
	if res.Assets[0].Kind != "headshot" {
		t.Errorf("assets[0].kind = %q, want headshot", res.Assets[0].Kind)
	}
	// No homepage on TMDB → website omitted, not filled with the TMDB person page
	// (F63 P0-3: that link belongs to the badge).
	if got, ok := res.Fields["website"]; ok {
		t.Errorf("website = %v, want omitted when TMDB has none", got)
	}
}

func TestBuildEnrichResponseSkipsEmptyFilePath(t *testing.T) {
	// A profile with an empty file_path must be skipped (continue), not terminate
	// the loop (break) — later valid profiles still produce assets, and the headshot
	// goes to the first kept entry, not the first array index.
	det := personDetails{ID: 1, Name: "Sparse Photos"}
	imgs := personImagesResult{
		Profiles: []personProfile{
			{FilePath: ""},           // malformed — skipped
			{FilePath: "/good1.jpg"}, // becomes the headshot
			{FilePath: ""},           // malformed — skipped
			{FilePath: "/good2.jpg"}, // gallery
		},
	}
	res := buildEnrichResponse(det, imgs, taggedImagesResult{})
	if len(res.Assets) != 2 {
		t.Fatalf("want 2 assets (empties skipped), got %d: %v", len(res.Assets), res.Assets)
	}
	if res.Assets[0].Kind != "headshot" || res.Assets[0].URL != "https://image.tmdb.org/t/p/original/good1.jpg" {
		t.Errorf("assets[0] = %+v, want headshot /good1.jpg", res.Assets[0])
	}
	if res.Assets[1].Kind != "gallery" || res.Assets[1].URL != "https://image.tmdb.org/t/p/original/good2.jpg" {
		t.Errorf("assets[1] = %+v, want gallery /good2.jpg", res.Assets[1])
	}
}

func TestBuildEnrichResponseCapsAt20(t *testing.T) {
	det := personDetails{ID: 1, Name: "Many Photos"}
	var profiles []personProfile
	for i := range 25 {
		profiles = append(profiles, personProfile{FilePath: fmt.Sprintf("/photo%d.jpg", i), AspectRatio: 0.667})
	}
	res := buildEnrichResponse(det, personImagesResult{Profiles: profiles}, taggedImagesResult{})
	if len(res.Assets) != maxPersonPhotos {
		t.Errorf("want %d assets (cap), got %d", maxPersonPhotos, len(res.Assets))
	}
}

func TestBuildPeopleCreditsCapsAt20(t *testing.T) {
	var cast []movieCastEntry
	for i := range 30 {
		cast = append(cast, movieCastEntry{ID: i + 1, Name: fmt.Sprintf("Actor %d", i), Order: i})
	}
	people := buildPeopleCredits(movieCredits{Cast: cast})
	if len(people) != maxCastCredits {
		t.Errorf("want %d people (cap), got %d", maxCastCredits, len(people))
	}
}

// TestBuildPeopleCreditsCapsCrew is the crew-side counterpart to
// TestBuildPeopleCreditsCapsAt20: an anthology film crediting more directors than
// maxCrewCredits must still stop at the cap (nothing in the TMDB API guarantees a
// short director list).
func TestBuildPeopleCreditsCapsCrew(t *testing.T) {
	var crew []movieCrewEntry
	for i := range 15 {
		crew = append(crew, movieCrewEntry{ID: i + 1, Name: fmt.Sprintf("Director %d", i), Job: "Director"})
	}
	people := buildPeopleCredits(movieCredits{Crew: crew})
	if len(people) != maxCrewCredits {
		t.Errorf("want %d people (crew cap), got %d", maxCrewCredits, len(people))
	}
}

func TestDisambiguate(t *testing.T) {
	p := tmdbPerson{
		KnownForDepartment: "Directing",
		KnownFor: []knownFor{
			{Title: "Spirited Away", ReleaseDate: "2001-07-20"},
		},
	}
	d := disambiguate(p)
	if !strings.Contains(d, "Directing") {
		t.Errorf("disambiguate = %q, want Directing", d)
	}
	if !strings.Contains(d, "Spirited Away") {
		t.Errorf("disambiguate = %q, want Spirited Away", d)
	}
	if !strings.Contains(d, "2001") {
		t.Errorf("disambiguate = %q, want year 2001", d)
	}
}

// ---- helpers ----

// fakeTMDB returns an httptest.Server that serves the TMDB paths used by the client.
func fakeTMDB(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/3/search/person":
			q := r.URL.Query().Get("query")
			if strings.Contains(strings.ToLower(q), "miyazaki") {
				io.WriteString(w, `{"results":[{"id":608,"name":"Hayao Miyazaki","popularity":25.3,"profile_path":"/akhpeJSfFKMValElDDjsKi2jryl.jpg","known_for_department":"Directing","known_for":[{"title":"Spirited Away","release_date":"2001-07-20"}]}]}`) //nolint:errcheck
			} else {
				io.WriteString(w, `{"results":[]}`) //nolint:errcheck
			}
		case r.URL.Path == "/3/person/608":
			io.WriteString(w, `{"id":608,"name":"Hayao Miyazaki","biography":"Japanese filmmaker and co-founder of Studio Ghibli.","birthday":"1941-01-05","place_of_birth":"Bunkyō, Tokyo, Japan","profile_path":"/akhpeJSfFKMValElDDjsKi2jryl.jpg","homepage":"https://www.ghibli.jp/","also_known_as":["宮崎駿","Miyazaki Hayao"]}`) //nolint:errcheck
		case r.URL.Path == "/3/person/608/images":
			io.WriteString(w, `{"profiles":[{"file_path":"/akhpeJSfFKMValElDDjsKi2jryl.jpg","aspect_ratio":0.667,"vote_average":5.4},{"file_path":"/secondprofile.jpg","aspect_ratio":0.667,"vote_average":4.8}]}`) //nolint:errcheck
		case r.URL.Path == "/3/person/608/tagged_images":
			io.WriteString(w, `{"results":[{"file_path":"/backdrop1.jpg","aspect_ratio":1.778},{"file_path":"/portrait_tagged.jpg","aspect_ratio":0.667}]}`) //nolint:errcheck
		case strings.HasPrefix(r.URL.Path, "/3/person/"):
			http.NotFound(w, r)
		case r.URL.Path == "/3/search/movie":
			q := r.URL.Query().Get("query")
			if strings.Contains(strings.ToLower(q), "fight club") {
				io.WriteString(w, `{"results":[{"id":550,"title":"Fight Club","release_date":"1999-10-15","popularity":42.1,"poster_path":"/pB8BM7pdSp6B6Ih7QZ4DrQ3PmJK.jpg","backdrop_path":"/hZkgoQYus5vegHoetLkCJzb17zJ.jpg"},{"id":551,"title":"Fight Club (fan cut)","release_date":"2004-01-01","popularity":1.2},{"id":552,"title":"Fight Club (remaster)","release_date":"2019-10-15","popularity":0.9,"poster_path":"/remaster_poster.jpg"}]}`) //nolint:errcheck
			} else {
				io.WriteString(w, `{"results":[]}`) //nolint:errcheck
			}
		case r.URL.Path == "/3/movie/550/credits":
			// Edward Norton deliberately carries no profile_path (exercises the
			// omitted-headshot path); Helena Bonham Carter carries no TMDB id
			// (exercises the id-less-credit-is-skipped-from-people[]-but-still-in-
			// flat-actors path, ADR-055).
			io.WriteString(w, `{"cast":[{"id":287,"name":"Brad Pitt","order":0,"profile_path":"/cckcYc2v0yh1tc9QjRelptcOBko.jpg"},{"id":819,"name":"Edward Norton","order":1},{"name":"Helena Bonham Carter","order":2}],"crew":[{"id":7467,"name":"David Fincher","job":"Director","profile_path":"/dcBHejOcOdghH0itOws5dc4tXvw.jpg"},{"id":11284,"name":"Art Linson","job":"Producer"}]}`) //nolint:errcheck
		case r.URL.Path == "/3/movie/550":
			io.WriteString(w, `{"id":550,"title":"Fight Club","original_title":"Fight Club","overview":"An insomniac office worker forms an underground fight club.","release_date":"1999-10-15","runtime":139,"genres":[{"name":"Drama"},{"name":"Thriller"}],"tagline":"Mischief. Mayhem. Soap.","original_language":"en","status":"Released","homepage":"http://www.foxmovies.com/movies/fight-club","imdb_id":"tt0137523","poster_path":"/pB8BM7pdSp6B6Ih7QZ4DrQ3PmJK.jpg","backdrop_path":"/hZkgoQYus5vegHoetLkCJzb17zJ.jpg","production_companies":[{"id":508,"name":"Regency Enterprises"},{"id":711,"name":"Fox 2000 Pictures"}]}`) //nolint:errcheck
		case strings.HasPrefix(r.URL.Path, "/3/movie/"):
			http.NotFound(w, r)
		case r.URL.Path == "/3/search/company":
			q := r.URL.Query().Get("query")
			if strings.Contains(strings.ToLower(q), "ghibli") {
				io.WriteString(w, `{"results":[{"id":10342,"name":"Studio Ghibli","logo_path":"/eS79pslnoLbjIeoBIkjfgDkD2LN.png","origin_country":"JP"}]}`) //nolint:errcheck
			} else {
				io.WriteString(w, `{"results":[]}`) //nolint:errcheck
			}
		case r.URL.Path == "/3/company/10342":
			io.WriteString(w, `{"id":10342,"name":"Studio Ghibli","description":"Studio Ghibli is a Japanese animation film studio.","homepage":"https://www.ghibli.jp","logo_path":"/eS79pslnoLbjIeoBIkjfgDkD2LN.png","origin_country":"JP"}`) //nolint:errcheck
		case r.URL.Path == "/3/company/9999":
			// A company with no homepage or logo — website is omitted (F63).
			io.WriteString(w, `{"id":9999,"name":"Bare Films","description":"A studio with no homepage.","origin_country":"US"}`) //nolint:errcheck
		case strings.HasPrefix(r.URL.Path, "/3/company/"):
			http.NotFound(w, r)
		case strings.HasPrefix(r.URL.Path, "/3/find/"):
			if strings.Contains(r.URL.Path, "nm0594503") {
				io.WriteString(w, `{"person_results":[{"id":608,"name":"Hayao Miyazaki","popularity":25.3,"known_for_department":"Directing","known_for":[]}],"movie_results":[]}`) //nolint:errcheck
			} else if strings.Contains(r.URL.Path, "tt0137523") {
				io.WriteString(w, `{"person_results":[],"movie_results":[{"id":550,"title":"Fight Club","release_date":"1999-10-15","popularity":42.1,"poster_path":"/pB8BM7pdSp6B6Ih7QZ4DrQ3PmJK.jpg","backdrop_path":"/hZkgoQYus5vegHoetLkCJzb17zJ.jpg"}]}`) //nolint:errcheck
			} else {
				io.WriteString(w, `{"person_results":[],"movie_results":[]}`) //nolint:errcheck
			}
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

// clientWith returns a tmdbClient wired to hit srv instead of api.themoviedb.org.
func clientWith(srv *httptest.Server) *tmdbClient {
	c := newTMDBClient("test-token", "", "en-US")
	c.hc.Transport = rebaseTransport{base: srv.URL}
	return c
}

// rebaseTransport rewrites request URLs to hit the fake server instead of TMDB.
type rebaseTransport struct{ base string }

func (t rebaseTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	clone.URL.Scheme = "http"
	clone.URL.Host = strings.TrimPrefix(t.base, "http://")
	return http.DefaultTransport.RoundTrip(clone)
}

func TestParseReleaseFilename(t *testing.T) {
	cases := []struct {
		in    string
		title string
		year  string
	}{
		// Standard release-group patterns
		{"Dune.2021.2160p.HMAX.WEB-DL.DDP5.1.Atmos.HDR.HEVC-CMRG", "Dune", "2021"},
		{"Dune.Part.Two.2024.2160p.HMAX.WEB-DL", "Dune Part Two", "2024"},
		{"Fight.Club.1999.1080p.BluRay.x264", "Fight Club", "1999"},
		{"2001.A.Space.Odyssey.1968.1080p.BluRay", "2001 A Space Odyssey", "1968"},
		// Fewer than 3 dots — not a recognisable filename, pass through unchanged
		{"Rio.2011", "Rio.2011", ""},
		// Plain search queries — must pass through unchanged
		{"Dune", "Dune", ""},
		{"Fight Club", "Fight Club", ""},
		{"Dune 2021", "Dune 2021", ""}, // spaces not dots, < 3 dots
		{"Dune.2021", "Dune.2021", ""}, // only 1 dot — too few
	}
	for _, tc := range cases {
		t.Run(tc.in, func(t *testing.T) {
			title, year := parseReleaseFilename(tc.in)
			if title != tc.title || year != tc.year {
				t.Errorf("parseReleaseFilename(%q) = (%q, %q), want (%q, %q)",
					tc.in, title, year, tc.title, tc.year)
			}
		})
	}
}

func TestTMDBMovieURL(t *testing.T) {
	cases := []struct {
		id    int
		title string
		want  string
	}{
		{438631, "Dune", "https://www.themoviedb.org/movie/438631-dune"},
		{693134, "Dune: Part Two", "https://www.themoviedb.org/movie/693134-dune-part-two"},
		{62, "2001: A Space Odyssey", "https://www.themoviedb.org/movie/62-2001-a-space-odyssey"},
		// Latin diacritics fold to ASCII (é→e), matching TMDB's slug form.
		{194, "Amélie", "https://www.themoviedb.org/movie/194-amelie"},
		// Non-Latin title slugifies to empty → bare-id URL (TMDB redirects to the slug).
		{129, "千と千尋の神隠し", "https://www.themoviedb.org/movie/129"},
	}
	for _, tc := range cases {
		if got := tmdbMovieURL(tc.id, tc.title); got != tc.want {
			t.Errorf("tmdbMovieURL(%d, %q) = %q, want %q", tc.id, tc.title, got, tc.want)
		}
	}
}

// TestSlugifyConcurrent exercises slugify from many goroutines. slugify builds its
// transform.Chain per call precisely because the transformer is stateful; this guards
// against a regression to a shared one — `go test -race` (CI) would flag the race.
func TestSlugifyConcurrent(t *testing.T) {
	const want = "https://www.themoviedb.org/movie/194-amelie-le-fabuleux-destin"
	var wg sync.WaitGroup
	for range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if got := tmdbMovieURL(194, "Amélie: Le Fabuleux Destin"); got != want {
				t.Errorf("tmdbMovieURL = %q, want %q", got, want)
			}
		}()
	}
	wg.Wait()
}

func newDiscardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

// TestDescribeAssetKindsCoverEveryEmittedKind is the drift guard HOLODEX-315 asked for:
// /describe advertises `asset_kinds` as "the binary asset kinds you can supply", so every
// kind the enrich builders actually produce must appear in it.
//
// Nothing breaks today when it does not — internal/enrich's assetRoleFor dispatches on the
// kind string in the response, not on the declared manifest, so an undeclared kind still
// lands. That is what let `banner` go undeclared from F25 until HOLODEX-315, and `headshot`
// until this test. It stops being latent the moment core filters incoming assets by the
// declared set, a reasonable hardening of the ADR-039 perimeter, at which point those assets
// would vanish with no error anywhere. It is also actively misleading to a provider author
// reading TMDB as the reference implementation.
//
// The fixtures below deliberately populate EVERY asset-producing field on every builder, so
// the collected set is the full set a builder can emit rather than whatever a happy-path
// fixture happens to trigger. The `want` assertion is the other half of the guard: a new kind
// that these fixtures do reach, or a retired one, fails here even if someone remembered to
// update the manifest — which keeps this test honest about what it has actually seen.
func TestDescribeAssetKindsCoverEveryEmittedKind(t *testing.T) {
	emitted := map[string]bool{}
	note := map[string]string{} // kind -> which builder produced it, for the failure message
	add := func(builder string, assets []assetEntry) {
		for _, a := range assets {
			if a.Kind == "" {
				continue // an omitted kind is a documented default, not a declarable kind
			}
			emitted[a.Kind] = true
			if note[a.Kind] == "" {
				note[a.Kind] = builder
			}
		}
	}

	// Person: first profile -> headshot, subsequent -> gallery, landscape tagged image -> banner.
	add("buildEnrichResponse", buildEnrichResponse(
		personDetails{ID: 608, Name: "Hayao Miyazaki", ProfilePath: "/fallback.jpg"},
		personImagesResult{Profiles: []personProfile{
			{FilePath: "/primary.jpg", VoteAverage: 9},
			{FilePath: "/second.jpg", VoteAverage: 8},
		}},
		taggedImagesResult{Results: []taggedImageEntry{{FilePath: "/wide.jpg", AspectRatio: 1.78}}},
	).Assets)

	// Movie/film: poster for both entity types; banner is film-only (ADR-089 D4), so both
	// arms are exercised rather than assuming the film arm is a superset.
	credits := movieCredits{
		Cast: []movieCastEntry{{ID: 1190668, Name: "Timothée Chalamet", ProfilePath: "/cast.jpg"}},
		Crew: []movieCrewEntry{{ID: 137427, Name: "Denis Villeneuve", Job: "Director", ProfilePath: "/crew.jpg"}},
	}
	det := movieDetails{
		ID: 438631, Title: "Dune", PosterPath: "/poster.jpg", BackdropPath: "/backdrop.jpg",
		ProductionCompanies: []productionCompany{{ID: 923, Name: "Legendary Pictures"}},
	}
	for _, entityType := range []string{"video", "film"} {
		res := buildMovieEnrichResponse(det, credits, entityType)
		add("buildMovieEnrichResponse("+entityType+")", res.Assets)
		// people[] headshots are assets on the same wire, subject to the same rules (§4.5).
		for _, p := range res.People {
			if p.Headshot != nil {
				add("buildPeopleCredits", []assetEntry{*p.Headshot})
			}
		}
	}

	// Studio: logo.
	add("buildCompanyEnrichResponse", buildCompanyEnrichResponse(
		companyDetails{ID: 923, Name: "Legendary Pictures", LogoPath: "/logo.png"},
	).Assets)

	want := []string{"banner", "gallery", "headshot", "logo", "photo", "poster"}
	got := make([]string, 0, len(emitted))
	for k := range emitted {
		got = append(got, k)
	}
	sort.Strings(got)
	if !slices.Equal(got, want) {
		t.Errorf("builders emit %v, expected %v — a builder gained or lost an asset kind; "+
			"update this list AND the declared asset_kinds together", got, want)
	}

	h := newHandler(nil, newDiscardLogger())
	w := httptest.NewRecorder()
	h.describe(w, httptest.NewRequest("GET", "/describe", nil))
	var body describeResponse
	json.NewDecoder(w.Body).Decode(&body) //nolint:errcheck

	declared := map[string]bool{}
	for _, k := range body.AssetKinds {
		declared[k] = true
	}
	for _, k := range got {
		if !declared[k] {
			t.Errorf("%s emits asset kind %q but /describe.asset_kinds = %v does not declare it",
				note[k], k, body.AssetKinds)
		}
	}
}

// Film aliases (HOLODEX-376, ADR-096 D3): original_title + alternative_titles ride the
// `aliases` key a person's also_known_as already uses — film only, de-duplicated
// case-insensitively, never the primary title itself. A video has no alias spine.
func TestBuildMovieEnrichResponse_FilmAliases(t *testing.T) {
	det := movieDetails{ID: 1, Title: "Superman II", OriginalTitle: "Superman II: The Adventure Continues"}
	det.AlternativeTitles.Titles = []struct {
		Title string `json:"title"`
	}{{"Superman 2"}, {" superman ii "}, {"SUPERMAN 2"}, {""}, {"Superman II: The Adventure Continues"}}

	film := buildMovieEnrichResponse(det, movieCredits{}, "film")
	want := []string{"Superman II: The Adventure Continues", "Superman 2"}
	if got := film.Fields["aliases"]; !slices.Equal(got, want) {
		t.Errorf("film aliases = %v, want %v", got, want)
	}
	if got := buildMovieEnrichResponse(det, movieCredits{}, "video").Fields["aliases"]; got != nil {
		t.Errorf("video must not emit aliases, got %v", got)
	}
	if got := buildMovieEnrichResponse(movieDetails{Title: "Dune"}, movieCredits{}, "film").Fields["aliases"]; got != nil {
		t.Errorf("no other titles must mean no aliases key, got %v", got)
	}
}

// TestDescribeLinkTemplates holds the /describe.link_templates manifest (F63,
// HOLODEX-391) to the shape Holodex enforces at ingest (enrich.ValidateLinkTemplate:
// http(s) scheme + exactly one "{id}" token), and to the exact namespace/kind set
// the spec promises — so a person, studio, film or video pill for a tmdb or imdb id
// is never degraded for want of a template.
func TestDescribeLinkTemplates(t *testing.T) {
	h := newHandler(nil, newDiscardLogger())
	w := httptest.NewRecorder()
	h.describe(w, httptest.NewRequest("GET", "/describe", nil))
	var body describeResponse
	json.NewDecoder(w.Body).Decode(&body) //nolint:errcheck

	want := map[string]map[string]string{
		"tmdb": {
			"person": "https://www.themoviedb.org/person/{id}",
			"studio": "https://www.themoviedb.org/company/{id}",
			"film":   "https://www.themoviedb.org/movie/{id}",
			"video":  "https://www.themoviedb.org/movie/{id}",
		},
		"imdb": {
			"person": "https://www.imdb.com/name/{id}/",
			"film":   "https://www.imdb.com/title/{id}/",
			"video":  "https://www.imdb.com/title/{id}/",
		},
	}
	if len(body.LinkTemplates) != len(want) {
		t.Fatalf("link_templates namespaces = %v, want %v", body.LinkTemplates, want)
	}
	for ns, kinds := range want {
		got := body.LinkTemplates[ns]
		if len(got) != len(kinds) {
			t.Errorf("link_templates[%q] = %v, want %v", ns, got, kinds)
			continue
		}
		for kind, tmpl := range kinds {
			if got[kind] != tmpl {
				t.Errorf("link_templates[%q][%q] = %q, want %q", ns, kind, got[kind], tmpl)
			}
		}
	}
	// Ingest rules mirrored from Holodex's ValidateLinkTemplate (the sidecar cannot
	// import internal/enrich): http(s) only, exactly one {id}, no other brace token.
	for ns, kinds := range body.LinkTemplates {
		for kind, tmpl := range kinds {
			if !strings.HasPrefix(tmpl, "https://") && !strings.HasPrefix(tmpl, "http://") {
				t.Errorf("link_templates[%q][%q] = %q: not http(s)", ns, kind, tmpl)
			}
			if strings.Count(tmpl, "{id}") != 1 || strings.Count(tmpl, "{") != 1 || strings.Count(tmpl, "}") != 1 {
				t.Errorf("link_templates[%q][%q] = %q: want exactly one {id} token", ns, kind, tmpl)
			}
		}
	}
}

// An upstream 429 is passed through as the contract's back-pressure signal (§2.0,
// ADR-103 D10): 429 + Retry-After on both endpoints, TMDB's header verbatim when
// it is delta-seconds and Holodex's 30 s default when absent or unparseable.
func TestRateLimitedPassThrough(t *testing.T) {
	retryAfter := "17"
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if retryAfter != "" {
			w.Header().Set("Retry-After", retryAfter)
		}
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer upstream.Close()
	h := newHandler(clientWith(upstream), newDiscardLogger())

	call := func(path, body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		req := httptest.NewRequest("POST", path, strings.NewReader(body))
		if path == "/resolve" {
			h.resolve(w, req)
		} else {
			h.enrich(w, req)
		}
		return w
	}

	w := call("/resolve", `{"entity_type":"person","hint":{"query":"miyazaki"}}`)
	if w.Code != http.StatusTooManyRequests || w.Header().Get("Retry-After") != "17" {
		t.Fatalf("resolve = %d Retry-After=%q, want 429 / 17", w.Code, w.Header().Get("Retry-After"))
	}
	w = call("/enrich", `{"entity_type":"person","external_id":"tmdb:608"}`)
	if w.Code != http.StatusTooManyRequests || w.Header().Get("Retry-After") != "17" {
		t.Fatalf("enrich = %d Retry-After=%q, want 429 / 17", w.Code, w.Header().Get("Retry-After"))
	}

	retryAfter = ""
	if w = call("/resolve", `{"entity_type":"person","hint":{"query":"miyazaki"}}`); w.Header().Get("Retry-After") != rateLimitedDefaultRetry {
		t.Fatalf("absent upstream Retry-After should default to %s, got %q", rateLimitedDefaultRetry, w.Header().Get("Retry-After"))
	}
	retryAfter = "Sat, 19 Sep 2026 12:00:00 GMT"
	if w = call("/resolve", `{"entity_type":"person","hint":{"query":"miyazaki"}}`); w.Header().Get("Retry-After") != rateLimitedDefaultRetry {
		t.Fatalf("HTTP-date Retry-After should default to %s, got %q", rateLimitedDefaultRetry, w.Header().Get("Retry-After"))
	}
}
