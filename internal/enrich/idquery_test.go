package enrich

import "testing"

// F96 P0-1 (testing-strategy §51 I1): what owner-typed picker text counts as one ID.
func TestParseIDQuery(t *testing.T) {
	ns := []string{"tmdb", "imdb"}
	tmpl := map[string]string{
		"tmdb": "https://www.themoviedb.org/movie/{id}",
		"imdb": "https://www.imdb.com/title/{id}/",
	}
	cases := []struct {
		name, q string
		ns      []string
		want    string
		ok      bool
	}{
		{"bare number is the first namespace", "603", ns, "tmdb:603", true},
		{"bare number, padded", "  603 ", ns, "tmdb:603", true},
		{"first namespace decides", "603", []string{"imdb", "tmdb"}, "imdb:603", true},
		{"no namespaces: never an id", "603", nil, "", false},
		{"declared namespace", "tmdb:603", ns, "tmdb:603", true},
		{"namespace in any case", "TMDB:603", ns, "tmdb:603", true},
		{"undeclared namespace is words", "wikidata:Q1", ns, "", false},
		{"empty value is words", "tmdb:", ns, "", false},
		{"tt id to imdb", "tt0133093", ns, "imdb:tt0133093", true},
		{"tt id, upper case", "TT0133093", ns, "imdb:tt0133093", true},
		{"imdb namespace, upper-case tt", "IMDB:TT0133093", ns, "imdb:tt0133093", true},
		{"nm id to imdb", "nm0000206", ns, "imdb:nm0000206", true},
		{"a person link is words to a film's templates", "https://www.imdb.com/name/nm0000206/", ns, "", false},
		{"tt id without imdb declared", "tt0133093", []string{"tmdb"}, "", false},
		{"tmdb link with slug", "https://www.themoviedb.org/movie/603-the-matrix", ns, "tmdb:603", true},
		{"tmdb link, http and no www", "http://themoviedb.org/movie/603?language=en", ns, "tmdb:603", true},
		{"imdb link with query", "https://imdb.com/title/tt0133093/?ref_=nv", ns, "imdb:tt0133093", true},
		{"another site's link is words", "https://example.com/movie/603", ns, "", false},
		{"link to a template's root is words", "https://www.themoviedb.org/movie/", ns, "", false},
		{"plain title is words", "Film title", ns, "", false},
		{"title with a number is words", "Film 2", ns, "", false},
		{"one word is words", "film", ns, "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, ok := ParseIDQuery(c.q, c.ns, tmpl)
			if got != c.want || ok != c.ok {
				t.Errorf("ParseIDQuery(%q) = %q, %v; want %q, %v", c.q, got, ok, c.want, c.ok)
			}
		})
	}

	// HOLODEX-667: the person kind's own templates read a person link.
	person := map[string]string{
		"tmdb": "https://www.themoviedb.org/person/{id}",
		"imdb": "https://www.imdb.com/name/{id}/",
	}
	for q, want := range map[string]string{
		"https://www.imdb.com/name/nm0000206/":                "imdb:nm0000206",
		"https://www.themoviedb.org/person/6384-keanu-reeves": "tmdb:6384",
	} {
		if got, ok := ParseIDQuery(q, ns, person); !ok || got != want {
			t.Errorf("person ParseIDQuery(%q) = %q, %v; want %q", q, got, ok, want)
		}
	}
}
