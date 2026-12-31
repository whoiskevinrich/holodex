package repo_test

import (
	"context"
	"database/sql"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"holodex/internal/model"
	"holodex/internal/repo"
)

// F102 (HOLODEX-685): Always and Suggested person tags. testing-strategy §71.

// castVideo makes a video with tags of its own, as read from its file, and these actors.
func castVideo(t *testing.T, r *repo.Repo, path string, own []string, actors ...string) int64 {
	t.Helper()
	id, err := r.UpsertVideo(context.Background(), sampleVideo(path, path, nil, own), nil)
	if err != nil {
		t.Fatal(err)
	}
	setCast(t, r, id, actors...)
	return id
}

func setCast(t *testing.T, r *repo.Repo, videoID int64, actors ...string) {
	t.Helper()
	cast := make([]repo.PersonRoleName, len(actors))
	for i, a := range actors {
		cast[i] = repo.PersonRoleName{Name: a, Role: "actor"}
	}
	if err := r.ReconcileVideoPeople(context.Background(), videoID, cast, nil); err != nil {
		t.Fatal(err)
	}
}

// alwaysTag gives a person a tag as Always and returns its id.
func alwaysTag(t *testing.T, r *repo.Repo, personID int64, name string) int64 {
	t.Helper()
	id := tagPerson(t, r, personID, name)
	setAlways(t, r, personID, id, true)
	return id
}

func setAlways(t *testing.T, r *repo.Repo, personID, tagID int64, always bool) {
	t.Helper()
	tag, err := r.SetPersonTagAlways(context.Background(), personID, tagID, always)
	if err != nil {
		t.Fatal(err)
	}
	if tag.Always == nil || *tag.Always != always {
		t.Fatalf("set always=%v answered %+v", always, tag)
	}
}

// wantTags checks every tag a video has, each as name:source.
func wantTags(t *testing.T, r *repo.Repo, when string, videoID int64, want ...string) {
	t.Helper()
	v, _, err := r.GetVideo(context.Background(), videoID)
	if err != nil {
		t.Fatal(err)
	}
	got := []string{}
	for _, tag := range v.Tags {
		got = append(got, tag.Name+":"+tag.Source)
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("%s: tags = %v, want %v", when, got, want)
	}
}

func wantRemoved(t *testing.T, r *repo.Repo, when string, videoID int64, want ...int64) {
	t.Helper()
	removed, err := r.RemovedVideoTags(context.Background(), videoID)
	if err != nil {
		t.Fatal(err)
	}
	got := slices.Sorted(maps.Keys(removed))
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("%s: taken off = %v, want %v", when, got, want)
	}
}

func detach(t *testing.T, r *repo.Repo, videoID, tagID int64) {
	t.Helper()
	if err := r.DetachTagFromVideo(context.Background(), videoID, tagID); err != nil {
		t.Fatal(err)
	}
}

// actorTags is VideoActorTags as text: "tag: actor, actor" per tag.
func actorTags(t *testing.T, r *repo.Repo, videoID int64) (suggested, off []string) {
	t.Helper()
	tags, err := r.VideoActorTags(context.Background(), videoID)
	if err != nil {
		t.Fatal(err)
	}
	text := func(list []repo.ActorTag) (out []string) {
		for _, a := range list {
			var names []string
			for _, p := range a.People {
				names = append(names, p.Name)
			}
			out = append(out, a.Name+": "+strings.Join(names, ", "))
		}
		return out
	}
	return text(tags.Suggested), text(tags.Off)
}

func wantActorTags(t *testing.T, r *repo.Repo, when string, videoID int64, suggested, off []string) {
	t.Helper()
	gotS, gotO := actorTags(t, r, videoID)
	if !slices.Equal(gotS, suggested) || !slices.Equal(gotO, off) {
		t.Errorf("%s: suggested %v, off %v; want %v, %v", when, gotS, gotO, suggested, off)
	}
}

// videoTagReaders classes every function in internal/ whose SQL reads or writes a video's
// tags (entity-relationships.md, "A video's full tag set is a view"). all: every tag the video
// has, through video_all_tags. own: the video's own links only.
var videoTagReaders = map[string]string{
	"repo/query_compile.go taggedClause": "all",
	"repo/repo.go tagsBaseQuery":         "all",
	"repo/repo.go tagVideoCounts":        "all",
	"repo/repo.go tagHiddenCounts":       "all",
	"repo/repo.go Related":               "all",
	"repo/repo.go Search":                "all",
	"repo/films.go ListFilmsForEntity":   "all",
	"repo/films.go FilmTags":             "all",
	"repo/jobruns.go LibraryCounts":      "all",
	"repo/repo.go attachAssociations":    "all, own", // the own part is each tag's source

	"repo/repo.go GetTag":                          "own", // the file-tagged count; its videos come from tagVideoCounts
	"repo/repo.go replaceAssociations":             "own",
	"repo/video_tags.go linkTagTx":                 "own",
	"repo/video_tags.go DetachTagFromVideo":        "own",
	"repo/video_tags.go PromoteIgnoredFileTags":    "own",
	"repo/video_tags.go VideoActorTags":            "own", // whether a tag on an actor is also the video's own
	"repo/tag_hierarchy.go videoTagAncestorsQuery": "own", // what a write saves as the video's own
	"repo/person_file_tags.go MarkPersonFileTags":  "own",
	"repo/person_file_tags.go tagSyncScopes":       "own", // reason 0; reason 1 reads the actors' tags
	"repo/resolved_values.go videoChangeSigs":      "own",
	"repo/missing.go videoOwnerWorkSQL":            "own",
	"repo/identity_ops.go entityIdentityByType":    "own",
	"repo/video_clone.go CloneTables":              "own",
	"repo/video_clone.go CloneVideoAsEdition":      "own",
	"repo/video_fold.go FoldMovedVideo":            "own",
	"repo/video_pairs.go VideoWorkFor":             "own",
	"repo/video_pairs.go carryPlaylistWhere":       "own", // carryTagWhere and carryRemovalWhere
	"repo/video_pairs.go planCarry":                "own",
	"repo/video_pairs.go applyCarry":               "own",
	"repo/video_pairs.go dropOwnTagRemovals":       "own",
}

// (a) every reader is classed, and reads the table or the view its class says.
func TestVideoTagReaders_Classified(t *testing.T) {
	uses := regexp.MustCompile(`\b(video_tags|video_all_tags)\b`)
	sqlComment := regexp.MustCompile(`--[^\n]*`)
	found := map[string]string{}
	root := filepath.Join("..")
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		for _, decl := range file.Decls {
			name := ""
			classes := map[string]bool{}
			switch d := decl.(type) {
			case *ast.FuncDecl:
				name = d.Name.Name
			case *ast.GenDecl:
				for _, s := range d.Specs {
					if v, ok := s.(*ast.ValueSpec); ok && name == "" {
						name = v.Names[0].Name // a group goes by its first name
					}
				}
			}
			ast.Inspect(decl, func(n ast.Node) bool {
				if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.STRING {
					for _, m := range uses.FindAllString(sqlComment.ReplaceAllString(lit.Value, ""), -1) {
						classes[map[string]string{"video_tags": "own", "video_all_tags": "all"}[m]] = true
					}
				}
				return true
			})
			if len(classes) > 0 {
				found[filepath.ToSlash(rel)+" "+name] = strings.Join(slices.Sorted(maps.Keys(classes)), ", ")
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for fn, class := range found {
		if want, ok := videoTagReaders[fn]; !ok {
			t.Errorf("%s reads a video's tags (%s) but isn't classed in videoTagReaders", fn, class)
		} else if class != want {
			t.Errorf("%s reads %s, classed as %s", fn, class, want)
		}
	}
	for fn := range videoTagReaders {
		if _, ok := found[fn]; !ok {
			t.Errorf("%s is classed but no longer reads a video's tags", fn)
		}
	}
}

// tagLib is a library with each way a video can and can't have a tag.
type tagLib struct {
	r                 *repo.Repo
	db                *sql.DB
	v                 map[string]int64
	ana, bo, director int64
}

func seedTagLib(t *testing.T) *tagLib {
	t.Helper()
	ctx := context.Background()
	r, db := newRepoDB(t)
	l := &tagLib{r: r, db: db, v: map[string]int64{}}
	add := func(name string, own []string, actors ...string) {
		l.v[name] = castVideo(t, r, "/m/"+name+".mkv", own, actors...)
	}
	add("ana", nil, "Ana")
	add("both", []string{"drama"}, "Ana", "Bo") // two actors share british, and comic is also its own
	add("bo", []string{"comic"}, "Bo")
	add("removed", []string{"drama"}, "Ana", "Bo")
	add("directed", []string{"drama"})
	add("missing", []string{"drama"}, "Ana")
	add("trashed", []string{"comic"}, "Bo")
	add("plain", []string{"heist"})
	if err := r.ReconcileVideoPeople(ctx, l.v["directed"], []repo.PersonRoleName{{Name: "Dee", Role: "director"}}, nil); err != nil {
		t.Fatal(err)
	}
	l.ana, l.bo, l.director = personID(t, r, "Ana"), personID(t, r, "Bo"), personID(t, r, "Dee")
	british := alwaysTag(t, r, l.ana, "british")
	alwaysTag(t, r, l.bo, "british")
	alwaysTag(t, r, l.bo, "comic")
	tagPerson(t, r, l.ana, "singer") // Suggested: on no video
	alwaysTag(t, r, l.director, "meticulous")
	detach(t, r, l.v["removed"], british)
	mustExec(t, db, `UPDATE videos SET active = 0 WHERE id = ?`, l.v["missing"])
	if err := r.SoftDelete(ctx, l.v["trashed"]); err != nil {
		t.Fatal(err)
	}
	for i, name := range []string{"both", "directed"} {
		film, err := r.CreateFilm(ctx, "Film "+name, 2000+i)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := r.AttachFilmVideo(ctx, film, l.v[name], nil, false); err != nil {
			t.Fatal(err)
		}
	}
	return l
}

// (b) every count of a tag's videos is the number of videos listed with that tag.
func TestAlwaysTags_CountsEqualLists(t *testing.T) {
	l := seedTagLib(t)
	ctx := context.Background()
	// The videos with each tag, worked out by hand: shown, then missing, then trashed.
	want := map[string][3]int{
		"british": {3, 1, 1}, "comic": {3, 0, 1}, "drama": {3, 1, 0},
		"heist": {1, 0, 0}, "singer": {}, "meticulous": {},
	}
	tags, err := l.r.ListTags(ctx, true)
	if err != nil {
		t.Fatal(err)
	}
	if n, err := l.r.CountTags(ctx, repo.NamedListFilter{}); err != nil || n != len(want) || len(tags) != len(want) {
		t.Fatalf("CountTags = %d (%v) and %d listed, want %d", n, err, len(tags), len(want))
	}
	last := 1 << 30
	for _, tag := range tags {
		w, shown := want[tag.Name], 0
		videos, total, err := l.r.ListVideos(ctx, repo.VideoFilter{TagIDs: []int64{tag.ID}, Limit: 50})
		if err != nil {
			t.Fatal(err)
		}
		for _, v := range videos {
			if slices.ContainsFunc(v.Tags, func(x model.Tag) bool { return x.ID == tag.ID }) {
				shown++
			}
		}
		if shown != w[0] || total != w[0] {
			t.Errorf("%s: %d videos listed, %d of them showing it, want %d", tag.Name, total, shown, w[0])
		}
		if tag.VideoCount != w[0] {
			t.Errorf("%s: the Tags page counts %d, want %d", tag.Name, tag.VideoCount, w[0])
		}
		if tag.VideoCount > last {
			t.Errorf("%s: out of order when sorted by count", tag.Name)
		}
		last = tag.VideoCount
		one, err := l.r.GetTag(ctx, tag.ID)
		if err != nil {
			t.Fatal(err)
		}
		if got := [3]int{one.VideoCount, one.MissingCount, one.TrashedCount}; got != w {
			t.Errorf("%s: the tag page counts %v, want %v", tag.Name, got, w)
		}
		res, err := l.r.Search(ctx, tag.Name, 20, false)
		if err != nil || len(res.Tags) != 1 {
			t.Fatalf("search %s: %v %v", tag.Name, res.Tags, err)
		}
		if res.Tags[0].VideoCount != w[0] {
			t.Errorf("%s: search counts %d, want %d", tag.Name, res.Tags[0].VideoCount, w[0])
		}
		if len(res.Videos) != w[0] {
			t.Errorf("%s: search finds %d of its videos, want %d", tag.Name, len(res.Videos), w[0])
		}
		// The merge prompt.
		twin := tagPerson(t, l.r, l.director, tag.Name+"!")
		near, err := l.r.NearMiss(ctx, model.EntityTag, twin, tag.Name+"!")
		if err != nil || near == nil || near.ID != tag.ID {
			t.Fatalf("%s: near miss = %+v, %v", tag.Name, near, err)
		}
		if near.VideoCount != w[0] {
			t.Errorf("%s: the merge prompt counts %d, want %d", tag.Name, near.VideoCount, w[0])
		}
		pairs, err := l.r.ListReviewPairsPage(ctx, model.EntityTag, 50, 0)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, p := range pairs {
			for _, side := range []model.EntityRef{p.A, p.B} {
				if side.ID == tag.ID {
					found = true
					if side.VideoCount != w[0] {
						t.Errorf("%s: Duplicates counts %d, want %d", tag.Name, side.VideoCount, w[0])
					}
				}
			}
		}
		if !found {
			t.Errorf("%s: no Duplicates pair to count", tag.Name)
		}
	}
	counts, err := l.r.LibraryCounts(ctx)
	if err != nil || counts.Tags != 4 {
		t.Errorf("the library counts %d tags in use (%v), want 4", counts.Tags, err)
	}
}

// P0-3: a film has its videos' tags, and is found by them.
func TestAlwaysTags_Films(t *testing.T) {
	l := seedTagLib(t)
	ctx := context.Background()
	want := map[string][]string{"Film both": {"british", "comic", "drama"}, "Film directed": {"drama"}}
	for _, name := range []string{"british", "comic", "drama", "meticulous"} {
		films, err := l.r.ListFilmsForEntity(ctx, 0, 0, tagIDByName(t, l.r, name))
		if err != nil {
			t.Fatal(err)
		}
		got := []string{}
		for _, f := range films {
			got = append(got, f.Name)
			tags, err := l.r.FilmTags(ctx, f.ID)
			if err != nil {
				t.Fatal(err)
			}
			names := []string{}
			for _, tag := range tags {
				names = append(names, tag.Name)
			}
			slices.Sort(names)
			if !slices.Equal(names, want[f.Name]) {
				t.Errorf("%s has %v, want %v", f.Name, names, want[f.Name])
			}
		}
		for film, tags := range want {
			if slices.Contains(tags, name) != slices.Contains(got, film) {
				t.Errorf("films with %s = %v", name, got)
			}
		}
	}
}

// P0-3: "More with" can pick an actor's tag, and lists the videos that have it.
func TestAlwaysTags_Related(t *testing.T) {
	l := seedTagLib(t)
	rel, err := l.r.Related(context.Background(), l.v["ana"], 10, false)
	if err != nil {
		t.Fatal(err)
	}
	if rel.Tag == nil || rel.Tag.Name != "british" {
		t.Fatalf("tag shelf = %+v, want british", rel.Tag)
	}
	got := []int64{}
	for _, v := range rel.Tag.Items {
		got = append(got, v.ID)
	}
	slices.Sort(got)
	if want := []int64{l.v["both"], l.v["bo"]}; !slices.Equal(got, want) {
		t.Errorf("more with british = %v, want %v", got, want)
	}
}

// P0-1, P0-2: the setting, who it reaches, and that only the setting decides.
func TestAlwaysTags_SettingAndCredits(t *testing.T) {
	r, db := newRepoDB(t)
	ctx := context.Background()
	vid := castVideo(t, r, "/m/a.mkv", []string{"heist"}, "Ana", "Bo")
	ana, bo := personID(t, r, "Ana"), personID(t, r, "Bo")
	british := tagPerson(t, r, ana, "british")
	setting := func(want bool) {
		t.Helper()
		p, err := r.GetPerson(ctx, ana)
		if err != nil {
			t.Fatal(err)
		}
		if len(p.Tags) != 1 || *p.Tags[0].Always != want {
			t.Errorf("Ana's tags = %+v, want british with always=%v", p.Tags, want)
		}
	}
	setting(false)
	wantTags(t, r, "suggested", vid, "heist:file")

	setAlways(t, r, ana, british, true)
	wantTags(t, r, "always", vid, "heist:file", "british:person")
	tagPerson(t, r, ana, "British") // added again: the setting stays
	setting(true)

	// Always from one actor wins over Suggested from another, and is there once.
	tagPerson(t, r, bo, "british")
	wantTags(t, r, "suggested on the other actor", vid, "heist:file", "british:person")
	wantActorTags(t, r, "always wins", vid, nil, nil)
	setAlways(t, r, bo, british, true)
	wantTags(t, r, "always on both", vid, "heist:file", "british:person")

	setCast(t, r, vid, "Bo")
	wantTags(t, r, "one actor left", vid, "heist:file", "british:person")
	setCast(t, r, vid)
	wantTags(t, r, "no actors left", vid, "heist:file")
	for _, role := range []string{"director", "writer"} {
		if err := r.ReconcileVideoPeople(ctx, vid, []repo.PersonRoleName{{Name: "Ana", Role: role}}, nil); err != nil {
			t.Fatal(err)
		}
		wantTags(t, r, "credited as "+role, vid, "heist:file")
		wantActorTags(t, r, role, vid, nil, nil)
	}
	// Also credited as an actor.
	mustExec(t, db, `INSERT INTO video_people (video_id, person_id, role) VALUES (?, ?, 'actor')`, vid, ana)
	wantTags(t, r, "and as an actor", vid, "heist:file", "british:person")

	// Taken off the person and added again, it starts over.
	if err := r.DetachTagFromPerson(ctx, ana, british); err != nil {
		t.Fatal(err)
	}
	wantTags(t, r, "off the person", vid, "heist:file")
	tagPerson(t, r, ana, "british")
	setting(false)

	for _, ids := range [][2]int64{{999999, british}, {ana, 999999}, {ana, tagIDByName(t, r, "heist")}} {
		if _, err := r.SetPersonTagAlways(ctx, ids[0], ids[1], true); !errors.Is(err, repo.ErrNotFound) {
			t.Errorf("set %v = %v, want ErrNotFound", ids, err)
		}
	}
}

// P0-4: a suggestion changes nothing until it's added, and a dismissed one stays away.
func TestAlwaysTags_Suggestions(t *testing.T) {
	r, _ := newRepoDB(t)
	ctx := context.Background()
	vid := castVideo(t, r, "/m/a.mkv", []string{"heist"}, "Bo", "Ana")
	other := castVideo(t, r, "/m/b.mkv", nil, "Ana")
	ana, bo := personID(t, r, "Ana"), personID(t, r, "Bo")
	for _, name := range []string{"singer", "british", "heist", "gnome"} {
		tagPerson(t, r, ana, name)
	}
	singer := tagPerson(t, r, bo, "singer")
	british := tagIDByName(t, r, "british")
	if _, err := r.DenyTag(ctx, "gnome"); err != nil {
		t.Fatal(err)
	}
	wantTags(t, r, "suggested only", vid, "heist:file")
	// Not heist, which the video has, nor gnome, which is on the deny-list.
	wantActorTags(t, r, "suggested", vid, []string{"british: Ana", "singer: Ana, Bo"}, nil)

	// Added: the video's own, whoever is in it.
	if _, err := r.AttachTagToVideo(ctx, vid, "British"); err != nil {
		t.Fatal(err)
	}
	wantActorTags(t, r, "one added", vid, []string{"singer: Ana, Bo"}, nil)
	// Dismissed: gone for every actor, now and later, on this video alone.
	detach(t, r, vid, singer)
	wantActorTags(t, r, "one dismissed", vid, nil, nil)
	wantActorTags(t, r, "another video", other, []string{"british: Ana", "heist: Ana", "singer: Ana"}, nil)
	castVideo(t, r, "/m/c.mkv", nil, "Cy")
	tagPerson(t, r, personID(t, r, "Cy"), "singer")
	setCast(t, r, vid, "Cy")
	wantActorTags(t, r, "a new actor", vid, nil, nil)
	wantTags(t, r, "a new cast", vid, "heist:file", "british:manual")
	// Always later on: still off, and now listed to put back.
	setCast(t, r, vid, "Ana", "Bo")
	setAlways(t, r, bo, singer, true)
	wantTags(t, r, "dismissed, then always", vid, "heist:file", "british:manual")
	wantActorTags(t, r, "dismissed, then always", vid, nil, []string{"singer: Bo"})
	// The owner's own tag from a suggestion can come off like any other.
	detach(t, r, vid, british)
	wantTags(t, r, "taken off again", vid, "heist:file")
	wantActorTags(t, r, "taken off again", vid, nil, []string{"singer: Bo"})
}

// P0-5: a tag taken off a video stays off, whatever would bring it back.
func TestAlwaysTags_TakenOffStaysOff(t *testing.T) {
	for _, why := range []string{"own", "always", "both"} {
		t.Run(why, func(t *testing.T) {
			r, _ := newRepoDB(t)
			ctx := context.Background()
			own := []string{"heist"}
			if why != "always" {
				own = append(own, "british")
			}
			vid := castVideo(t, r, "/m/a.mkv", own, "Ana")
			castVideo(t, r, "/m/b.mkv", nil, "Bo")
			ana, bo := personID(t, r, "Ana"), personID(t, r, "Bo")
			var british int64
			if why == "own" {
				british = tagIDByName(t, r, "british")
			} else {
				british = alwaysTag(t, r, ana, "british")
			}
			welsh := alwaysTag(t, r, bo, "welsh")
			if _, err := r.SetTagParent(ctx, welsh, &british); err != nil {
				t.Fatal(err)
			}
			detach(t, r, vid, british)
			off := func(when string, want ...string) {
				t.Helper()
				wantTags(t, r, when, vid, append(want, "heist:file")...)
				wantRemoved(t, r, when, vid, british)
			}
			off("taken off")
			if _, err := r.UpsertVideo(ctx, sampleVideo("/m/a.mkv", "A", nil, []string{"heist", "british"}), nil); err != nil {
				t.Fatal(err)
			}
			off("rescanned")
			if _, err := r.AddEntityAlias(ctx, model.EntityTag, british, "uk"); err != nil {
				t.Fatal(err)
			}
			if err := r.AttachMaterializedTags(ctx, vid, []repo.MaterializedTag{{Name: "UK", Source: "provider:provider-1"}, {Name: "british", Source: "provider:provider-1"}}); err != nil {
				t.Fatal(err)
			}
			off("enriched, by its name and a later alias")
			alwaysTag(t, r, bo, "british")
			setCast(t, r, vid, "Ana", "Bo")
			off("a new actor who has it", "welsh:person") // the exact tag only: its child stays
			setAlways(t, r, bo, british, false)
			setAlways(t, r, bo, british, true)
			off("the setting changed", "welsh:person")
			if err := r.DetachTagFromVideo(ctx, vid, 999999); !errors.Is(err, repo.ErrNotFound) {
				t.Errorf("take off a tag nobody has = %v, want ErrNotFound", err)
			}
		})
	}
}

// P0-5: a tag taken off before this feature says nothing about an actor's tag.
func TestAlwaysTags_OldSuppressDoesNotHold(t *testing.T) {
	r, _ := newRepoDB(t)
	vid := castVideo(t, r, "/m/a.mkv", nil, "Ana")
	if err := r.SetCuration(context.Background(), model.EnrichEntityVideo, vid, "genres", "british", "suppress"); err != nil {
		t.Fatal(err)
	}
	alwaysTag(t, r, personID(t, r, "Ana"), "british")
	wantTags(t, r, "an old suppress", vid, "british:person")
}

// P0-6: put back gives the actor's tag; adding it by hand makes it the video's own.
func TestAlwaysTags_PutBack(t *testing.T) {
	r, _ := newRepoDB(t)
	ctx := context.Background()
	vid := castVideo(t, r, "/m/a.mkv", []string{"british"}, "Ana", "Bo")
	ana, bo := personID(t, r, "Ana"), personID(t, r, "Bo")
	british := alwaysTag(t, r, ana, "british")
	alwaysTag(t, r, bo, "british")
	detach(t, r, vid, british)
	wantActorTags(t, r, "taken off", vid, nil, []string{"british: Ana, Bo"})
	if err := r.RestoreTagToVideo(ctx, vid, british); err != nil {
		t.Fatal(err)
	}
	wantTags(t, r, "put back", vid, "british:person")
	wantActorTags(t, r, "put back", vid, nil, nil)
	if err := r.RestoreTagToVideo(ctx, vid, british); !errors.Is(err, repo.ErrNotFound) {
		t.Errorf("put back twice = %v, want ErrNotFound", err)
	}

	detach(t, r, vid, british)
	if _, err := r.AttachTagToVideo(ctx, vid, "british"); err != nil {
		t.Fatal(err)
	}
	wantTags(t, r, "added by hand", vid, "british:manual")
	wantRemoved(t, r, "added by hand", vid)
	setCast(t, r, vid)
	wantTags(t, r, "added by hand, no actors", vid, "british:manual")

	// Nobody has it as Always: nothing to put back.
	setCast(t, r, vid, "Ana")
	detach(t, r, vid, british)
	setAlways(t, r, ana, british, false)
	wantActorTags(t, r, "only suggested now", vid, nil, nil)
}

// P0-8: merging people keeps Always from either.
func TestAlwaysTags_MergePeople(t *testing.T) {
	r, _ := newRepoDB(t)
	vid := castVideo(t, r, "/m/a.mkv", nil, "Ana")
	loserVid := castVideo(t, r, "/m/b.mkv", nil, "Anna")
	ana, anna := personID(t, r, "Ana"), personID(t, r, "Anna")
	kept := alwaysTag(t, r, ana, "kept")
	tagPerson(t, r, ana, "raised")
	alwaysTag(t, r, anna, "raised")
	alwaysTag(t, r, anna, "moved")
	tagPerson(t, r, anna, "kept")
	tagPerson(t, r, anna, "suggested")
	detach(t, r, loserVid, kept) // dismissed there
	if err := r.MergeEntities(context.Background(), model.EnrichEntityPerson, ana, anna); err != nil {
		t.Fatal(err)
	}
	wantTags(t, r, "survivor's video", vid, "kept:person", "raised:person", "moved:person")
	wantTags(t, r, "loser's video", loserVid, "raised:person", "moved:person")
	wantActorTags(t, r, "survivor's video", vid, []string{"suggested: Ana"}, nil)
}

// P0-8: merging tags keeps Always from either, and either taken off keeps the remaining one
// off, unless it is the video's own. A rename changes neither.
func TestAlwaysTags_MergeAndRenameTags(t *testing.T) {
	r, _ := newRepoDB(t)
	ctx := context.Background()
	loserOff := castVideo(t, r, "/m/loser-off.mkv", nil, "Ana")
	keptOff := castVideo(t, r, "/m/kept-off.mkv", nil, "Ana", "Bo")
	ownKept := castVideo(t, r, "/m/own-kept.mkv", []string{"british"}, "Ana")
	ownLoser := castVideo(t, r, "/m/own-loser.mkv", []string{"uk"}, "Bo")
	ana, bo := personID(t, r, "Ana"), personID(t, r, "Bo")
	uk := alwaysTag(t, r, ana, "uk")
	british := tagPerson(t, r, ana, "british")
	tagPerson(t, r, bo, "british")
	detach(t, r, loserOff, uk)
	detach(t, r, keptOff, british)
	detach(t, r, ownKept, uk)
	detach(t, r, ownLoser, british)
	if err := r.MergeEntities(ctx, model.EntityTag, british, uk); err != nil {
		t.Fatal(err)
	}
	check := func(when, name string) {
		t.Helper()
		wantTags(t, r, when+", loser taken off", loserOff)
		wantTags(t, r, when+", kept taken off", keptOff)
		wantRemoved(t, r, when+", loser taken off", loserOff, british)
		wantRemoved(t, r, when+", kept taken off", keptOff, british)
		wantTags(t, r, when+", own kept", ownKept, name+":file")
		wantTags(t, r, when+", own loser", ownLoser, name+":file")
		wantRemoved(t, r, when+", own kept", ownKept)
		wantRemoved(t, r, when+", own loser", ownLoser)
	}
	check("merged", "british")
	fresh := castVideo(t, r, "/m/fresh.mkv", nil, "Ana")
	wantTags(t, r, "always from the loser", fresh, "british:person")
	if _, err := r.RenameEntity(ctx, model.EntityTag, british, "from britain"); err != nil {
		t.Fatal(err)
	}
	check("renamed", "from britain")
	wantTags(t, r, "renamed", fresh, "from britain:person")
}

// P0-8: a trimmed copy starts with the source's tags taken off, and then goes its own way.
func TestAlwaysTags_TrimmedCopy(t *testing.T) {
	r, _ := newRepoDB(t)
	ctx := context.Background()
	src := castVideo(t, r, "/m/a.mkv", nil, "Ana")
	ana := personID(t, r, "Ana")
	british, singer := alwaysTag(t, r, ana, "british"), alwaysTag(t, r, ana, "singer")
	detach(t, r, src, british)
	id, err := r.CloneVideoAsEdition(ctx, src, "/m/a {edition-Trimmed}.mkv", "Trimmed")
	if err != nil {
		t.Fatal(err)
	}
	setCast(t, r, id, "Ana")
	wantTags(t, r, "the copy", id, "singer:person")
	wantRemoved(t, r, "the copy", id, british)
	detach(t, r, id, singer)
	wantTags(t, r, "the source", src, "singer:person")
}

// P0-8: keeping one of two copies takes the trashed one's removals too, except for a tag of
// the kept copy's own.
func TestAlwaysTags_KeepOneCopy(t *testing.T) {
	r, _ := newRepoDB(t)
	ctx := context.Background()
	keep := castVideo(t, r, "/m/k.mkv", []string{"own"}, "Ana")
	trash := castVideo(t, r, "/m/t.mkv", nil, "Ana")
	matchVideo(t, r, keep, "provider-1", "provider-1:1")
	matchVideo(t, r, trash, "provider-1", "provider-1:1")
	ana := personID(t, r, "Ana")
	british, own := alwaysTag(t, r, ana, "british"), alwaysTag(t, r, ana, "own")
	keptOff, added := alwaysTag(t, r, ana, "kept off"), alwaysTag(t, r, ana, "added")
	detach(t, r, trash, british)
	detach(t, r, trash, own)
	detach(t, r, keep, keptOff)
	detach(t, r, keep, added)
	if _, err := r.AttachTagToVideo(ctx, trash, "added"); err != nil { // the trashed copy's own carries
		t.Fatal(err)
	}
	preview, err := r.PreviewCarry(ctx, keep, trash)
	if err != nil {
		t.Fatal(err)
	}
	if preview.TagsOff != 1 {
		t.Errorf("preview = %d tags off, want 1", preview.TagsOff)
	}
	if _, err := r.KeepOneVideo(ctx, keep, trash); err != nil {
		t.Fatal(err)
	}
	wantTags(t, r, "kept", keep, "own:file", "added:manual")
	wantRemoved(t, r, "kept", keep, british, keptOff)
}

// P0-8: a moved or renamed file keeps its removals.
func TestAlwaysTags_MovedFile(t *testing.T) {
	r, db := newRepoDB(t)
	ctx := context.Background()
	older, newer := seedMovePair(t, r, db, "/m/a.mp4", "/m/b.mp4", "fp")
	setCast(t, r, older, "Ana")
	setCast(t, r, newer, "Ana")
	ana := personID(t, r, "Ana")
	before, after := alwaysTag(t, r, ana, "before"), alwaysTag(t, r, ana, "after")
	again := alwaysTag(t, r, ana, "again")
	detach(t, r, older, before)
	detach(t, r, older, again)
	// Since the move: the owner took one off and added one back, and the file still names one.
	detach(t, r, newer, after)
	if _, err := r.AttachTagToVideo(ctx, newer, "again"); err != nil {
		t.Fatal(err)
	}
	mustExec(t, db, `INSERT INTO video_tags (video_id, tag_id, source) VALUES (?, ?, 'file')`, newer, before)
	mustExec(t, db, `INSERT INTO video_tags (video_id, tag_id, source) VALUES (?, ?, 'manual')`, older, after)
	if err := r.FoldMovedVideo(ctx, older, newer); err != nil {
		t.Fatal(err)
	}
	wantTags(t, r, "moved", older, "again:manual", "beach:file") // beach is the file's
	wantRemoved(t, r, "moved", older, before, after)
}

// P0-8: a removal goes with its video or its tag.
func TestAlwaysTags_DeletesCascade(t *testing.T) {
	r, db := newRepoDB(t)
	a, b := castVideo(t, r, "/m/a.mkv", nil, "Ana"), castVideo(t, r, "/m/b.mkv", nil, "Ana")
	ana := personID(t, r, "Ana")
	one, two := alwaysTag(t, r, ana, "one"), alwaysTag(t, r, ana, "two")
	for _, v := range []int64{a, b} {
		detach(t, r, v, one)
		detach(t, r, v, two)
	}
	if err := r.DeleteTag(context.Background(), one, false); err != nil {
		t.Fatal(err)
	}
	mustExec(t, db, `DELETE FROM videos WHERE id = ?`, a)
	if n := countT(t, db, `SELECT count(*) FROM video_tag_removals WHERE video_id = ? AND tag_id = ?`, b, two); n != 1 {
		t.Error("the removal that should stay is gone")
	}
	if n := countT(t, db, `SELECT count(*) FROM video_tag_removals`); n != 1 {
		t.Errorf("%d removals left, want 1", n)
	}
	// The person goes: so does the tag, from every video.
	mustExec(t, db, `DELETE FROM people WHERE id = ?`, ana)
	wantTags(t, r, "actor deleted", b)
}

// P0-11: a person's tag and its setting queue no video for a re-score or an Updated stamp;
// taking a tag off a video, and putting it back, do. A tag's people count never moves.
func TestAlwaysTags_WhatCountsAsAChange(t *testing.T) {
	r, db := newRepoDB(t)
	ctx := context.Background()
	vid := castVideo(t, r, "/m/a.mkv", nil, "Ana")
	ana := personID(t, r, "Ana")
	queued := func(when string, want bool, change func()) {
		t.Helper()
		mustExec(t, db, `DELETE FROM completeness_dirty`)
		change()
		dirty, err := r.DirtyCompleteness(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if got := slices.Contains(dirty[model.EnrichEntityVideo], vid); got != want {
			t.Errorf("%s: video queued = %v, want %v", when, got, want)
		}
	}
	var british int64
	queued("tag added to the person", false, func() { british = tagPerson(t, r, ana, "british") })
	queued("set to Always", false, func() { setAlways(t, r, ana, british, true) })
	queued("taken off the video", true, func() { detach(t, r, vid, british) })
	queued("put back", true, func() {
		if err := r.RestoreTagToVideo(ctx, vid, british); err != nil {
			t.Fatal(err)
		}
	})
	queued("set to Suggested", false, func() { setAlways(t, r, ana, british, false) })
	tag, err := r.GetTag(ctx, british)
	if err != nil || tag.PeopleCount != 1 || tag.VideoCount != 0 {
		t.Errorf("british = %+v (%v), want 1 person and no videos", tag, err)
	}
}
