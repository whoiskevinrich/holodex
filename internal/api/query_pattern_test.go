package api_test

import (
	"net/http"
	"net/url"
	"slices"
	"testing"

	"holodex/internal/query"
)

// Star patterns end to end (F87 P0-14, testing-strategy §53 L6).

// The spec's table, from the typed text to the videos returned.
func TestQueryPatternFields(t *testing.T) {
	e := newRVEnv(t)
	hope := e.titled(t, "/p/1.mkv", "Star Wars: A New Hope", tag("Director", "George Lucas"))
	wars := e.titled(t, "/p/2.mkv", "Star Wars", tag("Director", "Christopher Nolan"))
	ship := e.titled(t, "/p/3.mkv", "Starship", tag("Director", "Nolan Ryan"))
	born := e.titled(t, "/p/4.mkv", "A Star Is Born")
	roses := e.titled(t, "/p/5.mkv", "Wars of the Roses")
	matrix := e.titled(t, "/p/6.mkv", "The Matrix")
	theory := e.titled(t, "/p/7.mkv", "Theory of Everything")
	mash := e.titled(t, "/p/8.mkv", "M*A*S*H")

	e.want(t, `title:star*`, hope, wars, ship)
	e.want(t, `title:*WARS`, wars)
	e.want(t, `title:"star wars"*`, hope, wars)
	e.want(t, `title:star*hope`, hope)
	e.want(t, `title:"the "*`, matrix)
	e.want(t, `-title:the*`, hope, wars, ship, born, roses, mash)
	e.want(t, `title:*star*`, hope, wars, ship, born)
	e.want(t, `title:"m*a*s*h"`, mash)
	e.want(t, `title:the* -title:"the "*`, theory)
	e.want(t, `director:*nolan`, wars)
	e.want(t, `director:nolan*`, ship)
}

// A pattern gives a visitor no way into a field hidden from them.
func TestQueryPatternHiddenField(t *testing.T) {
	e := newRVEnv(t)
	v := e.video(t, "/m/v.mkv", tag("Format", "matroska"))
	e.want(t, `container:mat*`, v)
	for _, path := range []string{"/media/ids?expr=", "/query/parse?expr="} {
		if code, _ := getJSONTok(t, e.srv.URL+"/api/v1"+path+url.QueryEscape(`-container:mat*`), ""); code != http.StatusUnauthorized {
			t.Errorf("visitor %s: %d", path, code)
		}
	}
}

// Names and aliases, and the display node the chips draw from.
func TestQueryPatternNames(t *testing.T) {
	fx := newQueryFixture(t)
	for _, tc := range []struct {
		expr string
		want []int64
	}{
		{`tag:sci-f*`, fx.want("Blade Ward", "Cold Space", "Wizard Moon")}, // the alias sci-fi
		{`tag:fan*`, fx.want("Blade Ward", "Wizard Moon")},                 // the child dark-fantasy
		{`person:*ford tag:act*`, fx.want("Rush Hour", "Funny Action")},
		{`studio:para*`, fx.want("Para Unmatched", "Para Matched")},
		{`tag:zzz*`, fx.want()},
		{`-tag:zzz*`, fx.all()},
	} {
		if got := fx.expr(t, tc.expr, ""); !slices.Equal(got, tc.want) {
			t.Errorf("%s: got %v, want %v", tc.expr, got, tc.want)
		}
	}

	code, body := getJSONTok(t, fx.base+"/query/parse?expr="+url.QueryEscape(`tag:"sci fi"*`), "")
	node, _ := body["tree"].(map[string]any)
	if code != http.StatusOK || body["canonical"] != `tag:"sci fi"*` || node["op"] != "*" ||
		node["label"] != "sci fi*" || node["expr"] != `tag:"sci fi"*` || node["id"] != nil {
		t.Errorf("parse: %d %v", code, body)
	}

	for expr, msg := range map[string]string{
		`studio:*`:      "studio: needs some text beside the star.",
		`tag:a*b*c*d*e`: "tag: takes up to 3 stars.",
	} {
		code, body := getJSONTok(t, fx.base+"/media?expr="+url.QueryEscape(expr), "")
		if qe, _ := body["query_error"].(map[string]any); code != http.StatusBadRequest || qe["code"] != query.CodeBadValue || qe["message"] != msg {
			t.Errorf("%s: %d %v", expr, code, body)
		}
	}
}

// A saved smart playlist keeps the pattern, so it picks up a Tag added later.
func TestQueryPatternSmartPlaylist(t *testing.T) {
	fx := newQueryFixture(t)
	plURL, stored := fx.smart(t, "expr="+url.QueryEscape("tag:dra*"), nil)
	if stored != "expr="+url.QueryEscape("tag:dra*") {
		t.Errorf("stored %q", stored)
	}
	res, err := fx.db.Exec(`INSERT INTO tags (name) VALUES ('dragons')`)
	if err != nil {
		t.Fatal(err)
	}
	id, _ := res.LastInsertId()
	if _, err := fx.db.Exec(`INSERT INTO video_tags (video_id, tag_id) VALUES (?, ?)`, fx.v["Other Hero"], id); err != nil {
		t.Fatal(err)
	}
	_, body := getJSONTok(t, plURL, filmTok)
	got := numIDs(body["ids"])
	slices.Sort(got)
	if !slices.Equal(got, fx.want("Neither", "Other Hero")) || len(staleKinds(body)) != 0 {
		t.Errorf("playlist ids %v stale %v", got, body["stale_refs"])
	}
}
