package api_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"holodex/internal/extract"
	"holodex/internal/metadata"
	"holodex/internal/model"
	"holodex/internal/repo"
	"holodex/internal/scanner"
	"holodex/internal/writequeue"
)

// filenameMapping also reads the filename for every field, as metadata-mappings.yaml.example does.
var filenameMapping = strings.NewReplacer(
	"[file:title]", "[file:title, filename:title]",
	"[Publisher, tmdb:studio]", "[Publisher, filename:studio, tmdb:studio]",
	"[Artist, Performer]", "[Artist, Performer, filename:people]",
	"[Year]", "[Year, filename:release_date]",
	"[Edition]", "[Edition, filename:edition]",
	"[PartNumber, DiskNumber]", "[PartNumber, DiskNumber, filename:part]",
).Replace(renameMapping)

// importFixture scans real files with the real scanner, extraction and relink, wired as main does.
// Only reading tags is faked: tags holds what exiftool would say of each file.
type importFixture struct {
	*renameFixture
	scan   *scanner.Scanner
	tags   map[string]nameFile
	writes []writequeue.JobField // what auto-apply wrote
	orch   *extract.Orchestrator
}

func (f *importFixture) Extract(_ context.Context, path string) (metadata.Extracted, error) {
	tf := f.tags[filepath.Base(path)]
	return metadata.FromTags(filepath.Base(path), tf.Tags, tf.Matroska), nil
}

func (f *importFixture) Enqueue(_ context.Context, _ int64, fields []writequeue.JobField) (int64, error) {
	f.writes = append(f.writes, fields...)
	return 1, nil
}

func importServer(t *testing.T, yaml string, autoApply bool, patterns ...string) *importFixture {
	t.Helper()
	f := &importFixture{renameFixture: withExampleTemplate(t, renameServerMapped(t, "secret", yaml)), tags: map[string]nameFile{}}
	for _, name := range listNames(t, f.lib) { // the seeded files would be scanned too
		if err := os.Remove(filepath.Join(f.lib, name)); err != nil {
			t.Fatal(err)
		}
	}
	ppath := filepath.Join(t.TempDir(), "patterns.yaml")
	text := "patterns:\n"
	for _, p := range patterns {
		text += "  - \"" + p + "\"\n"
	}
	if err := os.WriteFile(ppath, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	ps, err := extract.NewPatternStore(ppath)
	if err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	f.orch = &extract.Orchestrator{Videos: f.r, Mappings: f.maps, Patterns: ps, Names: f.h.NameReader(), Store: f.r,
		Deps: extract.Deps{Resolver: f.r, ManualSource: f.r, Reviews: f.r, Queue: f, AutoApplyEnabled: autoApply, Log: log}}
	f.scan = scanner.New(scanner.Config{MediaPath: f.lib, MaxDepth: 8, Workers: 1}, log, f.r, f)
	f.scan.SetExtractionRunner(func(ctx context.Context, id int64) error {
		_, err := f.orch.ExtractVideo(ctx, id)
		return err
	})
	f.scan.SetRelinker(f.h.RelinkVideoEntity)
	return f
}

func listNames(t *testing.T, dir string) (out []string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		out = append(out, e.Name())
	}
	return out
}

// add puts a tagged file in the library folder, scans it and returns its video id.
func (f *importFixture) add(t *testing.T, name string, tf nameFile) int64 {
	t.Helper()
	f.tags[name] = tf
	path := filepath.Join(f.lib, name)
	if err := os.WriteFile(path, []byte(strings.Repeat(name, len(f.tags)+1)), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := f.scan.ScanOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	st, ok, err := f.r.StatByPath(context.Background(), path)
	if err != nil || !ok {
		t.Fatalf("%s was not indexed: %v", name, err)
	}
	return st.ID
}

func (f *importFixture) planRow(t *testing.T, id int64) map[string]any {
	t.Helper()
	code, body := doJSON(t, http.MethodGet, f.srv.URL+"/api/v1/rename/plan?video_id="+itoa(id), "secret", nil)
	if code != http.StatusOK || len(body["rows"].([]any)) != 1 {
		t.Fatalf("plan = %d %v", code, body)
	}
	return body["rows"].([]any)[0].(map[string]any)
}

func (f *importFixture) people(t *testing.T) []string {
	t.Helper()
	names, err := f.r.EntityNames(context.Background(), model.EnrichEntityPerson)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, n := range names {
		out = append(out, n)
	}
	slices.Sort(out)
	return out
}

// reviews lists a video's queued filename values as field=value.
func (f *importFixture) reviews(t *testing.T, id int64) []string {
	t.Helper()
	rows, err := f.r.ListExtractionReviews(context.Background(), "pending")
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, r := range rows {
		if r.VideoID == id {
			out = append(out, r.FieldKey+"="+r.FilenameValue)
		}
	}
	return out
}

func eqStrings(a, b []string) bool { return len(a) == 0 && len(b) == 0 || slices.Equal(a, b) }

// The holo title round trip: a file named by POST /rename/names, renamed to that name and then
// scanned adds only the people its tags name, sends nothing to review, writes nothing, and the plan
// proposes no rename.
func TestNamedFilesImportCleanly(t *testing.T) {
	type tags = map[string]any
	const video, collection = 50, 70
	cases := []struct {
		nameFile
		people []string // people the import adds
	}{
		{nameFile{Filename: "a81f_final.mp4", Tags: tags{"Title": "Star Wars: Episode IV", "Artist": "Ada Lovelace", "Publisher": "Acme", "Year": 2023}}, []string{"Ada Lovelace"}},
		{nameFile{Filename: "VID_20231104_2210.mp4", Tags: tags{"Title": "Harbour Lights"}}, nil},
		{nameFile{Filename: "disc2_export.mp4", Tags: tags{"Title": "Long Voyage", "Year": "2019:05:01", "DiskNumber": "2 of 3", "Edition": "Final Cut"}}, nil},
		{nameFile{Filename: "loud_master.mp4", Tags: tags{"Title": "Loud", "Artist": "P!nk, Ada Lovelace", "Publisher": "Acme"}}, []string{"Ada Lovelace", "P!nk"}},
		{nameFile{Filename: "ロッソ.mp4", Tags: tags{"Title": "ロッソもみじ", "Publisher": "Acme"}}, nil},
		{nameFile{Filename: "[acme] quiet river 2020.mp4", Tags: tags{"Title": "Quiet River", "Publisher": "Acme", "Year": 2020}}, nil},
		{nameFile{Filename: "junk_rip_01.mp4", Tags: tags{"Publisher": "Acme"}}, nil},
		{nameFile{Filename: "[Acme] junk_rip_02.mp4", Tags: tags{"Publisher": "Acme"}}, nil},
		{nameFile{Filename: "[Acme] Winter Garden (Ada Lovelace) 2021.mp4", Tags: tags{"Title": "Winter Garden", "Artist": "Ada Lovelace", "Publisher": "Acme", "Year": 2021}}, []string{"Ada Lovelace"}},
		// Untitled, with every kind of other value.
		{nameFile{Filename: "rip.mp4", Tags: tags{"Publisher": "P/Q", "Artist": "P!nk", "Year": 2020}}, []string{"P!nk"}},
		// Tagged by an alias: the name carries the canonical spelling, which the table changes too.
		{nameFile{Filename: "alias.mp4", Tags: tags{"Title": "Gala", "Publisher": "WB", "Artist": "Stage Name, New Person"}}, []string{"New Person"}},
		// Markers only the name carries, with a title tag and without.
		{nameFile{Filename: "Commando (1985) - {edition-Director's Cut} [Bluray-1080p].mp4", Tags: tags{"Title": "Commando"}}, nil},
		{nameFile{Filename: "voyage {part-02}.mp4", Tags: tags{"Title": "Short Voyage"}}, nil},
		{nameFile{Filename: "junk {part-2} {edition-Final Cut}.mp4", Tags: tags{"Publisher": "Acme"}}, nil},
		{nameFile{Filename: "v {part-2} {edition-Old}.mp4", Tags: tags{"Title": "Tag Wins", "Edition": "New: Cut", "DiskNumber": 3}}, nil},

		{nameFile{"m01_final.mkv", tags{"Title": "Star Wars: Episode IV", "Artist": "P!nk", "Publisher": "Acme", "Year": 2023},
			mkvElements(mkvTag(video, false, "TITLE", "Star Wars: Episode IV", "ARTIST", "P!nk", "ARTIST", "Grace Hopper", "PUBLISHER", "Acme", "YEAR", "2023"))}, []string{"Grace Hopper", "P!nk"}},
		{nameFile{"m02_audio_title.mkv", tags{"Title": "Commentary", "Artist": "Sound Person", "Publisher": "Acme"},
			mkvElements(mkvTag(0, true, "TITLE", "Commentary", "ARTIST", "Sound Person"), mkvTag(video, false, "TITLE", "Harbour Lights", "PUBLISHER", "Acme"))}, nil},
		{nameFile{"m03_audio_title_only.mkv", tags{"Title": "Stereo", "Publisher": "Acme"},
			mkvElements(mkvTag(0, true, "TITLE", "Stereo"), mkvTag(video, false, "PUBLISHER", "Acme"))}, nil},
		{nameFile{"m05_collection_title.mkv", tags{"Title": "Voyage Collection", "Artist": "Box Set Person", "PartNumber": 2, "Edition": "Final Cut", "Year": "2019-05-01"},
			mkvElements(mkvTag(collection, false, "TITLE", "Voyage Collection", "ARTIST", "Box Set Person"),
				mkvTag(video, false, "TITLE", "Long Voyage", "PART_NUMBER", "2", "EDITION", "Final Cut", "YEAR", "2019-05-01"))}, nil},
		{nameFile{"300 (2007) Bluray-1080p {edition-Open Matte}.mkv", tags{"Title": 300, "Year": "2007-03-07"},
			mkvElements(mkvTag(video, false, "TITLE", "300", "YEAR", "2007-03-07"))}, nil},
	}
	for mname, yaml := range map[string]string{"tags only": renameMapping, "tags and filename": filenameMapping} {
		for _, tc := range cases {
			t.Run(mname+"/"+tc.Filename, func(t *testing.T) {
				t.Parallel()
				f := importServer(t, yaml, false)
				f.aliases(t)
				before := f.people(t)
				ans := f.names(t, tc.nameFile)[0]
				name, _ := ans["name"].(string)
				if r := ans["reason"]; r != "will-rename" && r != "already-named" {
					t.Fatalf("names = %v", ans)
				}
				id := f.add(t, name, tc.nameFile)

				want := append(slices.Clone(before), tc.people...)
				slices.Sort(want)
				if got := f.people(t); !slices.Equal(got, want) {
					t.Errorf("%s: people = %v, want %v", name, got, want)
				}
				if row := f.planRow(t, id); row["reason"] != "already-named" {
					t.Errorf("%s: plan = %v", name, row)
				}
				if got := f.reviews(t, id); len(got) > 0 {
					t.Errorf("%s: sent to review: %v", name, got)
				}
			})
		}
	}
}

// aliases seeds studio Warner Bros. (alias WB) and person S!tage (alias Stage Name).
func (f *importFixture) aliases(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	aliasedStudio(t, f.r)
	if err := f.r.ReconcileVideoPeople(ctx, f.ids["junk1.mkv"], []repo.PersonRoleName{{Name: "S!tage", Role: "actor"}}, nil); err != nil {
		t.Fatal(err)
	}
	id, _, err := f.r.PersonIDByName(ctx, "S!tage")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.r.AddEntityAlias(ctx, model.EnrichEntityPerson, id, "Stage Name"); err != nil {
		t.Fatal(err)
	}
}

// With auto-apply on, a title or name cleaned up for the filename never overwrites the tag. The
// owner's own pattern reads the name differently from the template that built it, and still can't.
func TestImportNeverWritesCleanedValues(t *testing.T) {
	for _, patterns := range [][]string{nil, {"[{studio}] {title}"}, {"[{studio}] {title} ({people}) {year}"}} {
		// {hx-12} is a disambiguator from before the library was rebuilt.
		for _, name := range []string{"[Acme] Star Wars- Episode IV (Pnk) 2023.mp4", "[Acme] Star Wars- Episode IV (Pnk) 2023 {hx-12}.mp4"} {
			f := importServer(t, filenameMapping, true, patterns...)
			id := f.add(t, name, nameFile{Tags: map[string]any{
				"Title": "Star Wars: Episode IV", "Artist": "P!nk", "Publisher": "Acme", "Year": 2023}})
			if len(f.writes) > 0 {
				t.Errorf("patterns %q: %s: wrote %+v", patterns, name, f.writes)
			}
			if got := f.people(t); !slices.Equal(got, []string{"P!nk"}) {
				t.Errorf("patterns %q: %s: people = %v", patterns, name, got)
			}
			if got := f.reviews(t, id); len(got) > 0 {
				t.Errorf("patterns %q: %s: sent to review: %v", patterns, name, got)
			}
		}
	}
}

// A filename value that differs from the tag, or that no tag has, is routed as before.
func TestImportKeepsRealFilenameValues(t *testing.T) {
	type tags = map[string]any
	for _, tc := range []struct {
		name    string
		tags    tags
		reviews []string
		people  []string
	}{
		{"[Acme] Loud (Ada Lovelace).mp4", tags{"Title": "Quiet", "Publisher": "Acme", "Artist": "Grace Hopper"},
			[]string{"people=Ada Lovelace", "title=Loud"}, []string{"Ada Lovelace", "Grace Hopper"}},
		// One echo, one new person: the echo takes its tag's spelling.
		{"[Acme] Loud (Pnk, Ada Lovelace).mp4", tags{"Title": "Loud", "Publisher": "Acme", "Artist": "P!nk"},
			[]string{"people=Ada Lovelace, P!nk"}, []string{"Ada Lovelace", "P!nk"}},
		// An added ! is a real difference: the tag would never have put it there.
		{"[Acme] Loud (Pink!).mp4", tags{"Title": "Loud", "Publisher": "Acme", "Artist": "Pink"},
			[]string{"people=Pink!"}, []string{"Pink", "Pink!"}},
		// No tags at all: everything in the name is new.
		{"[New Studio] Loud (Ada Lovelace).mp4", tags{}, []string{"people=Ada Lovelace", "studio=New Studio"}, []string{"Ada Lovelace"}},
	} {
		f := importServer(t, filenameMapping, false)
		id := f.add(t, tc.name, nameFile{Tags: tc.tags})
		var got []string
		for _, r := range f.reviews(t, id) {
			if !strings.HasPrefix(r, "title=") || tc.tags["Title"] != nil {
				got = append(got, r)
			}
		}
		slices.Sort(got)
		if !eqStrings(got, tc.reviews) {
			t.Errorf("%s: reviews = %q, want %q", tc.name, got, tc.reviews)
		}
		if got := f.people(t); !slices.Equal(got, tc.people) {
			t.Errorf("%s: people = %v, want %v", tc.name, got, tc.people)
		}
	}
}

// The plan names an untitled file as the names endpoint does: a studio that changed is no reason to
// repeat the old one. A title the owner set is a title.
func TestPlanUntitledFile(t *testing.T) {
	f := importServer(t, renameMapping, false)
	id := f.add(t, "[Acme] junk_rip_03.mp4", nameFile{Tags: map[string]any{"Publisher": "Acme Films"}})
	if row := f.planRow(t, id); row["reason"] != "no-template" || row["name"] != nil {
		t.Errorf("studio changed: %v", row)
	}
	if err := f.r.SetDecision(context.Background(), model.EnrichEntityVideo, id, "title", "manual", "Real Title"); err != nil {
		t.Fatal(err)
	}
	if row := f.planRow(t, id); row["name"] != "[Acme Films] Real Title.mp4" {
		t.Errorf("title set by the owner: %v", row)
	}
	id = f.add(t, "junk_rip_04.mp4", nameFile{Tags: map[string]any{"Publisher": "Acme"}})
	if row := f.planRow(t, id); row["name"] != "[Acme] junk_rip_04.mp4" {
		t.Errorf("nothing else in the name: %v", row)
	}
}

// An edition only the filename carries survives Holodex's own rename, and the owner can still remove
// it. One Holodex wrote from a tag goes when the tag goes.
func TestPlanFilenameMarker(t *testing.T) {
	ctx := context.Background()
	f := importServer(t, renameMapping, false)
	record := func(id int64, old, name string, edition string) {
		t.Helper()
		fr := repo.FileRename{VideoID: id, OldName: old, NewName: name, Template: exampleTemplate,
			TokenValues: map[string][]string{"title": {"Gala"}, "edition": {edition}}, Trigger: repo.RenameTriggerManual}
		var err error
		if fr.ID, err = f.r.InsertPendingRename(ctx, fr); err != nil {
			t.Fatal(err)
		}
		if err := f.r.CompleteRename(ctx, fr, f.lib); err != nil {
			t.Fatal(err)
		}
	}
	kept := f.add(t, "rip {edition-Uncut}.mp4", nameFile{Tags: map[string]any{"Title": "Gala"}})
	if row := f.planRow(t, kept); row["name"] != "Gala {edition-Uncut}.mp4" {
		t.Errorf("before: %v", row)
	}
	record(kept, "rip {edition-Uncut}.mp4", "Gala {edition-Uncut}.mp4", "Uncut")
	if row := f.planRow(t, kept); row["reason"] != "already-named" {
		t.Errorf("after Holodex's rename: %v", row)
	}
	if err := f.r.SetDecision(ctx, model.EnrichEntityVideo, kept, "edition", "file", ""); err != nil {
		t.Fatal(err)
	}
	if row := f.planRow(t, kept); row["name"] != "Gala.mp4" {
		t.Errorf("the owner chose the file's empty edition: %v", row)
	}

	tagged := f.add(t, "rip2.mp4", nameFile{Tags: map[string]any{"Title": "Gala"}}) // its edition tag is gone
	record(tagged, "rip2.mp4", "Gala {edition-Final}.mp4", "Final")
	if row := f.planRow(t, tagged); row["reason"] != "out-of-date" {
		t.Errorf("the edition's tag is gone: %v", row)
	}
}

// A file Holodex renamed keeps its own echo rule (P0-11): the recorded value, not the tag.
func TestRecordedNameKeepsItsEchoRule(t *testing.T) {
	ctx := context.Background()
	f := importServer(t, filenameMapping, false)
	id := f.add(t, "junk.mp4", nameFile{Tags: map[string]any{"Title": "Loud", "Artist": "P!nk"}})
	fr := repo.FileRename{VideoID: id, OldName: "junk.mp4", NewName: "Loud (Other).mp4", Template: exampleTemplate,
		TokenValues: map[string][]string{"title": {"Loud"}, "people": {"Other"}}, Trigger: repo.RenameTriggerManual, CreatedAt: time.Now()}
	var err error
	if fr.ID, err = f.r.InsertPendingRename(ctx, fr); err != nil {
		t.Fatal(err)
	}
	if err := f.r.CompleteRename(ctx, fr, f.lib); err != nil {
		t.Fatal(err)
	}
	fields, err := f.h.NameReader().DropTagEchoes(ctx, &model.Video{ID: id, FilePath: filepath.Join(f.lib, "Loud (Pnk).mp4"), Title: "Loud"},
		[]model.ExtraMetadata{{SourceKey: "Artist", Value: "P!nk"}}, map[string][]string{"people": {"Pnk"}})
	if err != nil || !slices.Equal(fields.Values["people"], []string{"Pnk"}) {
		t.Errorf("fields = %+v %v", fields, err)
	}
}
