package api_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"holodex/internal/model"
	"holodex/internal/repo"
)

// HOLODEX-653: the studio hover card's payload, the sibling of the F68 person card.
// Rides newExternalLinksEnv (films enabled, a tmdb/studio link template) so the
// counts, aliases, links and image URLs all come off the same reads the studio page
// uses.
func TestStudioCard(t *testing.T) {
	env := newExternalLinksEnv(t, map[string]map[string]string{
		"tmdb": {"studio": "https://tmdb.example/company/{id}"},
	})
	ctx := context.Background()
	v1 := seedVideo(t, env.repo, "/m/card-1.mkv", "Card One")
	v2 := seedVideo(t, env.repo, "/m/card-2.mkv", "Card Two")
	for _, v := range []int64{v1, v2} {
		if err := env.repo.ReconcileVideoStudios(ctx, v, []string{"Acme"}, map[string]string{"Acme": "tmdb:7"}); err != nil {
			t.Fatalf("link studio: %v", err)
		}
	}
	studios, err := env.repo.ListStudios(ctx, false)
	if err != nil || len(studios) != 1 {
		t.Fatalf("list studios: %v (%d)", err, len(studios))
	}
	sid := studios[0].ID
	film, err := env.repo.CreateFilm(ctx, "Card Film", 2001)
	if err != nil {
		t.Fatalf("create film: %v", err)
	}
	for _, v := range []int64{v1, v2} {
		if _, err := env.repo.AttachFilmVideo(ctx, film, v, nil, false); err != nil {
			t.Fatalf("attach film video: %v", err)
		}
	}
	if _, err := env.repo.AddEntityAlias(ctx, model.EnrichEntityStudio, sid, "Acme Pictures"); err != nil {
		t.Fatalf("add alias: %v", err)
	}
	logoID, err := env.repo.ReplaceStudioImage(ctx, repo.StudioImageInsert{
		StudioID: sid, Role: model.StudioImageLogo, Source: model.StudioImageSourceUpload,
		Width: 64, Height: 64, ByteSize: 111,
	})
	if err != nil {
		t.Fatalf("replace logo: %v", err)
	}
	if err := env.repo.SetStudioImageHalo(ctx, sid, model.StudioImageLogo, "dark", true); err != nil {
		t.Fatalf("set halo: %v", err)
	}

	url := env.srv.URL + "/api/v1/studios/" + itoa(sid) + "/card"
	resp, err := http.Get(url)
	if err != nil {
		t.Fatalf("get card: %v", err)
	}
	resp.Body.Close()
	if cc := resp.Header.Get("Cache-Control"); !strings.HasPrefix(cc, "private") {
		t.Errorf("Cache-Control = %q, want private", cc)
	}

	code, card := getJSONTok(t, url, "")
	if code != http.StatusOK {
		t.Fatalf("card = %d", code)
	}
	if card["name"] != "Acme" || card["ref"] != "studio:"+itoa(sid) {
		t.Errorf("identity = %v / %v, want Acme / studio:%d", card["name"], card["ref"], sid)
	}
	if vc, _ := card["video_count"].(float64); vc != 2 {
		t.Errorf("video_count = %v, want 2", card["video_count"])
	}
	if fc, _ := card["film_count"].(float64); fc != 1 {
		t.Errorf("film_count = %v, want 1", card["film_count"])
	}
	if al, _ := card["aliases"].([]any); len(al) != 1 || al[0] != "Acme Pictures" {
		t.Errorf("aliases = %v, want [Acme Pictures]", card["aliases"])
	}
	links, _ := card["external_links"].([]any)
	if lm := linksByProvider(t, links)["tmdb"]; lm == nil || lm["url"] != "https://tmdb.example/company/7" {
		t.Errorf("external_links = %v, want the tmdb company link", card["external_links"])
	}
	wantLogo := "/api/v1/studios/" + itoa(sid) + "/images/logo?v=" + itoa(logoID)
	if card["logo_url"] != wantLogo {
		t.Errorf("logo_url = %v, want %s", card["logo_url"], wantLogo)
	}
	if halo, _ := card["image_halo"].(map[string]any); halo == nil || len(halo["logo"].([]any)) != 1 {
		t.Errorf("image_halo = %v, want logo: [dark]", card["image_halo"])
	}
	for _, k := range []string{"icon_url", "display_name", "completeness", "poster_url"} {
		if v, has := card[k]; has {
			t.Errorf("card carries %s = %v, want the key absent", k, v)
		}
	}

	if code, _ := getJSONTok(t, env.srv.URL+"/api/v1/studios/999999/card", ""); code != http.StatusNotFound {
		t.Errorf("unknown studio card = %d, want 404", code)
	}
	if code, _ := getJSONTok(t, env.srv.URL+"/api/v1/studios/abc/card", ""); code != http.StatusBadRequest {
		t.Errorf("bad id card = %d, want 400", code)
	}
}

// GET /search's studio hits carry logo_url and image_halo (F94), batched onto the
// hits, so a search result's studio hover card renders its logo box without a fetch.
func TestSearchStudioCarriesImages(t *testing.T) {
	env := newExternalLinksEnv(t, nil)
	ctx := context.Background()
	v := seedVideo(t, env.repo, "/m/search-studio.mkv", "Search Studio")
	if err := env.repo.ReconcileVideoStudios(ctx, v, []string{"Zephyr"}, nil); err != nil {
		t.Fatalf("link studio: %v", err)
	}
	studios, err := env.repo.ListStudios(ctx, false)
	if err != nil || len(studios) != 1 {
		t.Fatalf("list studios: %v (%d)", err, len(studios))
	}
	sid := studios[0].ID
	logoID, err := env.repo.ReplaceStudioImage(ctx, repo.StudioImageInsert{
		StudioID: sid, Role: model.StudioImageLogo, Source: model.StudioImageSourceUpload,
		Width: 64, Height: 64, ByteSize: 111,
	})
	if err != nil {
		t.Fatalf("replace logo: %v", err)
	}
	if err := env.repo.SetStudioImageHalo(ctx, sid, model.StudioImageLogo, "dark", true); err != nil {
		t.Fatalf("set halo: %v", err)
	}

	code, res := getJSONTok(t, env.srv.URL+"/api/v1/search?q=Zephyr", "")
	if code != http.StatusOK {
		t.Fatalf("search = %d", code)
	}
	hits, _ := res["studios"].([]any)
	if len(hits) != 1 {
		t.Fatalf("studios = %v, want one hit", res["studios"])
	}
	s := hits[0].(map[string]any)
	if want := "/api/v1/studios/" + itoa(sid) + "/images/logo?v=" + itoa(logoID); s["logo_url"] != want {
		t.Errorf("logo_url = %v, want %s", s["logo_url"], want)
	}
	if halo, _ := s["image_halo"].(map[string]any); halo == nil || len(halo["logo"].([]any)) != 1 {
		t.Errorf("image_halo = %v, want logo: [dark]", s["image_halo"])
	}
	if _, has := s["icon_url"]; has {
		t.Errorf("icon_url = %v, want absent with no icon image", s["icon_url"])
	}
}

// A bare studio: no aliases, links, images or films — the card omits those keys.
func TestStudioCard_SparseOmitsKeys(t *testing.T) {
	env := newExternalLinksEnv(t, nil)
	ctx := context.Background()
	v := seedVideo(t, env.repo, "/m/bare.mkv", "Bare")
	if err := env.repo.ReconcileVideoStudios(ctx, v, []string{"Bare Studio"}, nil); err != nil {
		t.Fatalf("link studio: %v", err)
	}
	studios, err := env.repo.ListStudios(ctx, false)
	if err != nil || len(studios) != 1 {
		t.Fatalf("list studios: %v (%d)", err, len(studios))
	}
	code, card := getJSONTok(t, env.srv.URL+"/api/v1/studios/"+itoa(studios[0].ID)+"/card", "")
	if code != http.StatusOK {
		t.Fatalf("card = %d", code)
	}
	for _, k := range []string{"display_name", "aliases", "external_links", "logo_url", "icon_url", "image_halo"} {
		if v, has := card[k]; has {
			t.Errorf("sparse card carries %s = %v, want the key absent", k, v)
		}
	}
	if fc, has := card["film_count"]; !has || fc.(float64) != 0 {
		t.Errorf("film_count = %v, want 0 (always present)", fc)
	}
}
