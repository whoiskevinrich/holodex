package api_test

import (
	"context"
	"encoding/binary"
	"math/bits"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"holodex/internal/model"
	"holodex/internal/rename"
	"holodex/internal/repo"
)

const exampleTemplate = `[{studio?}] {title} ({people?}) {year?} {part?} {edition?}`

func namesServer(t *testing.T) *renameFixture {
	t.Helper()
	return withExampleTemplate(t, renameServer(t, "secret"))
}

func withExampleTemplate(t *testing.T, f *renameFixture) *renameFixture {
	t.Helper()
	if code, body := f.put(t, rename.KeyTemplates, `["`+exampleTemplate+`"]`); code != http.StatusOK {
		t.Fatalf("templates = %d %v", code, body)
	}
	return f
}

type nameFile struct {
	Filename string         `json:"filename"`
	Tags     map[string]any `json:"tags"`
	Matroska []byte         `json:"matroska,omitempty"`
}

func (f *renameFixture) names(t *testing.T, files ...nameFile) []map[string]any {
	t.Helper()
	code, body := doJSON(t, http.MethodPost, f.srv.URL+"/api/v1/rename/names", "secret", map[string]any{"files": files})
	if code != http.StatusOK {
		t.Fatalf("names = %d %v", code, body)
	}
	rows := body["files"].([]any)
	if len(rows) != len(files) {
		t.Fatalf("%d answers for %d files", len(rows), len(files))
	}
	out := make([]map[string]any, len(rows))
	for i, r := range rows {
		out[i] = r.(map[string]any)
		if out[i]["filename"] != files[i].Filename {
			t.Errorf("answer %d is for %v, want %s", i, out[i]["filename"], files[i].Filename)
		}
	}
	return out
}

func strs(vals ...string) []any {
	out := make([]any, len(vals))
	for i, v := range vals {
		out[i] = v
	}
	return out
}

func bigCast() string {
	var names []string
	for _, a := range []string{"Alexandrina", "Bartholomew", "Constantine", "Evangeline"} {
		for _, b := range []string{"Featherstonehaugh", "Worthington-Smythe", "Cholmondeley"} {
			names = append(names, a+" "+b)
		}
	}
	return strings.Join(names, ", ")
}

// The MP4 cases of the holo title test bench that the server decides, plus the rules they stand
// for. want holds the keys that must match; name is checked only on a name the file may take.
func TestRenameNamesMP4(t *testing.T) {
	f := namesServer(t)
	type tags = map[string]any
	for _, tc := range []struct {
		file string
		tags tags
		want map[string]any
	}{
		{"a81f_final.mp4", tags{"Title": "Star Wars: Episode IV", "Artist": "Ada Lovelace", "Publisher": "Acme", "Year": 2023},
			tags{"reason": "will-rename", "name": "[Acme] Star Wars- Episode IV (Ada Lovelace) 2023.mp4", "title_from_filename": nil}},
		{"VID_20231104_2210.mp4", tags{"Title": "Harbour Lights"}, tags{"reason": "will-rename", "name": "Harbour Lights.mp4"}},
		{"disc2_export.mp4", tags{"Title": "Long Voyage", "Year": "2019:05:01", "DiskNumber": "2 of 3", "Edition": "Final Cut"},
			tags{"reason": "will-rename", "name": "Long Voyage 2019 {part-2} {edition-Final Cut}.mp4"}},
		{"loud_master.mp4", tags{"Title": "Loud", "Artist": "P!nk, Ada Lovelace", "Publisher": "Acme"},
			tags{"reason": "will-rename", "name": "[Acme] Loud (Pnk, Ada Lovelace).mp4"}},
		{"ロッソ.mp4", tags{"Title": "ロッソもみじ", "Publisher": "Acme"}, tags{"reason": "will-rename", "name": "[Acme] ロッソもみじ.mp4"}},
		{"[acme] quiet river 2020.mp4", tags{"Title": "Quiet River", "Publisher": "Acme", "Year": 2020},
			tags{"reason": "will-rename", "name": "[Acme] Quiet River 2020.mp4"}},
		{"junk_rip_01.mp4", tags{"Publisher": "Acme"},
			tags{"reason": "will-rename", "name": "[Acme] junk_rip_01.mp4", "title_from_filename": true}},
		{"[Acme] junk_rip_02.mp4", tags{"Publisher": "Acme"}, tags{"reason": "already-named", "title_from_filename": true}},
		{"[Acme] Winter Garden (Ada Lovelace) 2021.mp4", tags{"Title": "Winter Garden", "Artist": "Ada Lovelace", "Publisher": "Acme", "Year": 2021},
			tags{"reason": "already-named"}},
		{"[Acme] Night Ferry.mp4", tags{}, tags{"reason": "already-named", "title_from_filename": true}},
		// Whether the name is free is the caller's to check.
		{"ferry_v3.mp4", tags{"Title": "Night Ferry", "Publisher": "Acme"}, tags{"reason": "will-rename", "name": "[Acme] Night Ferry.mp4"}},
		{"[Acme] junk_rip_03.mp4", tags{"Publisher": "Acme Films"},
			tags{"reason": "has-other-values", "token": "studio", "values": strs("Acme"), "name": nil}},
		{"storm_live.mp4", tags{"Title": "Storm (Live at Sea)", "Publisher": "Acme"},
			tags{"reason": "wont-read-back", "token": "title", "values": strs("Storm (Live at Sea)"),
				"parsed": tags{"studio": strs("Acme"), "title": strs("Storm"), "people": strs("Live at Sea")}}},
		{"big_cast.mp4", tags{"Title": "Ensemble", "Artist": bigCast(), "Publisher": "Acme"},
			tags{"reason": "bad-name", "bad_name": "too-long", "token": "people"}},

		{"clip9.mp4", tags{"Title": "UNKNOWN", "Publisher": "Acme"},
			tags{"reason": "placeholder-title", "token": "title", "values": strs("UNKNOWN"), "name": nil}},
		// A name that is already right stays, though it wouldn't read back.
		{"Storm (Live at Sea).mp4", tags{"Title": "Storm (Live at Sea)"}, tags{"reason": "already-named"}},
		{"x.mp4", tags{"Title": "CON"}, tags{"reason": "bad-name", "bad_name": "reserved", "token": "title", "values": strs("CON")}},
		{"blank.MP4", tags{"Title": "  ", "Publisher": "Acme"}, tags{"reason": "will-rename", "name": "[Acme] blank.MP4", "title_from_filename": true}},

		// An edition or part only the name carries is kept; a tag wins over it.
		{"Commando (1985) - {edition-Director's Cut} [Bluray-1080p].mp4", tags{"Title": "Commando"},
			tags{"reason": "will-rename", "name": "Commando {edition-Director's Cut}.mp4"}},
		{"voyage {part-02}.mp4", tags{"Title": "Long Voyage"}, tags{"reason": "will-rename", "name": "Long Voyage {part-2}.mp4"}},
		{"v {part-2} {edition-Old}.mp4", tags{"Title": "Long Voyage", "Edition": "Final Cut", "DiskNumber": 3},
			tags{"reason": "will-rename", "name": "Long Voyage {part-3} {edition-Final Cut}.mp4"}},
		{"junk {edition-Final Cut}.mp4", tags{}, tags{"reason": "already-named"}},
		{"junk {edition-Final Cut}.mp4", tags{"Publisher": "Acme"},
			tags{"reason": "will-rename", "name": "[Acme] junk {edition-Final Cut}.mp4", "title_from_filename": true}},
	} {
		got := f.names(t, nameFile{Filename: tc.file, Tags: tc.tags})[0]
		for k, want := range tc.want {
			if !reflect.DeepEqual(got[k], want) {
				t.Errorf("%s %v: %s = %v, want %v (%v)", tc.file, tc.tags, k, got[k], want, got)
			}
		}
	}
}

// ---- Matroska elements, as holo sends them ----

func mkvEl(id uint64, body ...[]byte) []byte {
	data := slices.Concat(body...)
	idb := binary.BigEndian.AppendUint64(nil, id)[8-(bits.Len64(id)+7)/8:]
	return slices.Concat(idb, binary.BigEndian.AppendUint64(nil, 1<<56|uint64(len(data))), data)
}

// mkvTag is one Tag element. track binds it to a track; otherwise level is its target level.
func mkvTag(level byte, track bool, pairs ...string) []byte {
	target := mkvEl(0x68CA, []byte{level})
	if track {
		target = mkvEl(0x63C5, []byte{7})
	}
	body := mkvEl(0x63C0, target)
	for i := 0; i < len(pairs); i += 2 {
		body = append(body, mkvEl(0x67C8, mkvEl(0x45A3, []byte(pairs[i])), mkvEl(0x4487, []byte(pairs[i+1])))...)
	}
	return mkvEl(0x7373, body)
}

func mkvElements(tags ...[]byte) []byte {
	info := mkvEl(0x1549A966, mkvEl(0x2AD7B1, []byte{0x0F, 0x42, 0x40}))
	return append(info, mkvEl(0x1254C367, tags...)...)
}

// The MKV cases of the test bench. Tags holds what exiftool makes of each file: flattened across
// target levels, so wrong wherever the elements matter.
func TestRenameNamesMKV(t *testing.T) {
	f := namesServer(t)
	type tags = map[string]any
	const video, collection = 50, 70
	for _, tc := range []struct {
		file string
		tags tags
		raw  []byte
		want tags
	}{
		{"m01_final.mkv", tags{"Title": "Star Wars: Episode IV", "Artist": "Ada Lovelace", "Publisher": "Acme", "Year": 2023},
			mkvElements(mkvTag(video, false, "TITLE", "Star Wars: Episode IV", "ARTIST", "Ada Lovelace", "PUBLISHER", "Acme", "YEAR", "2023")),
			tags{"reason": "will-rename", "name": "[Acme] Star Wars- Episode IV (Ada Lovelace) 2023.mkv"}},
		{"m02_audio_title.mkv", tags{"Title": "Commentary", "Artist": "Sound Person", "Publisher": "Acme"},
			mkvElements(mkvTag(0, true, "TITLE", "Commentary", "ARTIST", "Sound Person"), mkvTag(video, false, "TITLE", "Harbour Lights", "PUBLISHER", "Acme")),
			tags{"reason": "will-rename", "name": "[Acme] Harbour Lights.mkv"}},
		{"m03_audio_title_only.mkv", tags{"Title": "Stereo", "Publisher": "Acme"},
			mkvElements(mkvTag(0, true, "TITLE", "Stereo"), mkvTag(video, false, "PUBLISHER", "Acme")),
			tags{"reason": "will-rename", "name": "[Acme] m03_audio_title_only.mkv", "title_from_filename": true}},
		{"m04_two_artists.mkv", tags{"Title": "Quiet River", "Artist": "Ada Lovelace", "Publisher": "Acme"},
			mkvElements(mkvTag(video, false, "TITLE", "Quiet River", "ARTIST", "Ada Lovelace", "ARTIST", "Grace Hopper", "PUBLISHER", "Acme")),
			tags{"reason": "will-rename", "name": "[Acme] Quiet River (Ada Lovelace, Grace Hopper).mkv"}},
		{"m05_collection_title.mkv", tags{"Title": "Voyage Collection", "Artist": "Box Set Person", "PartNumber": 2, "Edition": "Final Cut", "Year": "2019-05-01"},
			mkvElements(mkvTag(collection, false, "TITLE", "Voyage Collection", "ARTIST", "Box Set Person"),
				mkvTag(video, false, "TITLE", "Long Voyage", "PART_NUMBER", "2", "EDITION", "Final Cut", "YEAR", "2019-05-01")),
			tags{"reason": "will-rename", "name": "Long Voyage 2019 {part-2} {edition-Final Cut}.mkv"}},
		{"m06_collection_studio.mkv", tags{"Title": "Night Ferry", "Publisher": "Acme"},
			mkvElements(mkvTag(collection, false, "PUBLISHER", "Acme"), mkvTag(video, false, "TITLE", "Night Ferry")),
			tags{"reason": "will-rename", "name": "[Acme] Night Ferry.mkv"}},
		{"[Acme] m07_already_named.mkv", tags{"Publisher": "Acme"}, mkvElements(mkvTag(video, false, "PUBLISHER", "Acme")),
			tags{"reason": "already-named"}},
		{"[Acme] m08_studio_changed.mkv", tags{"Publisher": "Acme Films"}, mkvElements(mkvTag(video, false, "PUBLISHER", "Acme Films")),
			tags{"reason": "has-other-values"}},
		{"m11_ロッソ.mkv", tags{"Title": "ロッソもみじ", "Publisher": "Acme"},
			mkvElements(mkvTag(video, false, "TITLE", "ロッソもみじ", "PUBLISHER", "Acme")),
			tags{"reason": "will-rename", "name": "[Acme] ロッソもみじ.mkv"}},
		{"m12_big_cast.mkv", tags{"Title": "Ensemble", "Artist": bigCast(), "Publisher": "Acme"},
			mkvElements(mkvTag(video, false, "TITLE", "Ensemble", "ARTIST", bigCast(), "PUBLISHER", "Acme")),
			tags{"reason": "bad-name", "bad_name": "too-long", "token": "people"}},

		// The bench films whose edition is only in the name.
		{"Commando (1985) - {edition-Director's Cut} [Bluray-1080p][AC3 5.1][x264]-ArMor.mkv", tags{"Title": "Commando", "Year": "1985-10-03"},
			mkvElements(mkvTag(video, false, "TITLE", "Commando", "YEAR", "1985-10-03")),
			tags{"reason": "will-rename", "name": "Commando 1985 {edition-Director's Cut}.mkv"}},
		{"300 (2007) Bluray-1080p {edition-Open Matte}.mkv", tags{"Title": 300, "Year": "2007-03-07"},
			mkvElements(mkvTag(video, false, "TITLE", "300", "YEAR", "2007-03-07")),
			tags{"reason": "will-rename", "name": "300 2007 {edition-Open Matte}.mkv"}},

		// Without elements, or with some that can't be walked, exiftool's values stand.
		{"none.mkv", tags{"Title": "Commentary"}, nil, tags{"name": "Commentary.mkv"}},
		{"bad.mkv", tags{"Title": "Commentary"}, []byte("\x12\x54\xC3\x67\x10\xFF\xFF\xFFshort"), tags{"name": "Commentary.mkv"}},
		// Elements too large to decode are refused, never guessed at.
		{"huge.mkv", tags{"Title": "Commentary"}, make([]byte, 1<<20+1), tags{"reason": "tags-too-large", "name": nil}},
	} {
		got := f.names(t, nameFile{tc.file, tc.tags, tc.raw})[0]
		for k, want := range tc.want {
			if !reflect.DeepEqual(got[k], want) {
				t.Errorf("%s: %s = %v, want %v (%v)", tc.file, k, got[k], want, got)
			}
		}
	}
}

// A studio or person tagged by an alias is named as the plan names it once imported.
func TestRenameNamesUseCanonicalNames(t *testing.T) {
	f := namesServer(t)
	ctx := context.Background()
	aliasedStudio(t, f.r)
	if err := f.r.ReconcileVideoPeople(ctx, f.ids["junk1.mkv"], []repo.PersonRoleName{{Name: "Jane Doe", Role: "actor"}}, nil); err != nil {
		t.Fatal(err)
	}
	id, ok, err := f.r.PersonIDByName(ctx, "Jane Doe")
	if err != nil || !ok {
		t.Fatalf("person = %v %v", ok, err)
	}
	if _, err := f.r.AddEntityAlias(ctx, model.EnrichEntityPerson, id, "J. Doe"); err != nil {
		t.Fatal(err)
	}
	got := f.names(t, nameFile{Filename: "a.mp4", Tags: map[string]any{"Title": "Gala", "Publisher": "wb", "Artist": "J. Doe, New Person, Jane Doe"}})[0]
	if got["name"] != "[Warner Bros.] Gala (Jane Doe, New Person).mp4" {
		t.Errorf("got %v", got)
	}
}

func TestRenameNamesRefusesBadRequests(t *testing.T) {
	f := renameServer(t, "secret")
	post := func(body any) int {
		code, _ := doJSON(t, http.MethodPost, f.srv.URL+"/api/v1/rename/names", "secret", body)
		return code
	}
	ok := nameFile{Filename: "a.mp4"}
	if code := post(map[string]any{"files": []nameFile{ok}}); code != http.StatusConflict {
		t.Errorf("no templates = %d, want 409", code)
	}
	f.put(t, rename.KeyTemplates, `["{title}"]`)
	if code := post(map[string]any{"files": slices.Repeat([]nameFile{ok}, 200)}); code != http.StatusOK {
		t.Errorf("200 files = %d, want 200", code)
	}
	for name, tc := range map[string]struct {
		body any
		want int
	}{
		"no files":   {map[string]any{}, 400},
		"201 files":  {map[string]any{"files": slices.Repeat([]nameFile{ok}, 201)}, 400},
		"a path":     {map[string]any{"files": []nameFile{{Filename: "../a.mp4"}}}, 400},
		"a win path": {map[string]any{"files": []nameFile{{Filename: `D:\a.mp4`}}}, 400},
		"no name":    {map[string]any{"files": []nameFile{{}}}, 400},
		"not base64": {map[string]any{"files": []any{map[string]any{"filename": "a.mkv", "matroska": "%%"}}}, 400},
		"too large":  {map[string]any{"files": []nameFile{{Filename: "a.mp4", Tags: map[string]any{"Title": strings.Repeat("x", 17<<20)}}}}, 413},
	} {
		if code := post(tc.body); code != tc.want {
			t.Errorf("%s = %d, want %d", name, code, tc.want)
		}
	}
}

// Asking for names creates no studio, person or video, and leaves the library folder alone.
func TestRenameNamesChangesNothing(t *testing.T) {
	f := namesServer(t)
	changes := func() (n int) {
		t.Helper()
		if err := f.sqldb.QueryRow(`SELECT (SELECT COUNT(*) FROM people) + (SELECT COUNT(*) FROM studios) +
			(SELECT COUNT(*) FROM videos) + (SELECT COUNT(*) FROM file_renames) + (SELECT COUNT(*) FROM writeback_queue)`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	rows, tree := changes(), treeOf(t, f.lib)
	f.names(t, nameFile{Filename: "junk1.mkv", Tags: map[string]any{"Title": "New", "Artist": "Nobody Yet", "Publisher": "New Studio"}})
	if changes() != rows {
		t.Error("the database changed")
	}
	if !slices.Equal(treeOf(t, f.lib), tree) {
		t.Error("the library folder changed")
	}
	if _, err := os.Stat(filepath.Join(f.lib, "junk1.mkv")); err != nil {
		t.Error(err)
	}
}
