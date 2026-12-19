package rename

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"testing"
)

// A token on only one side (added to the template after the file was named, or
// dropped since) must encode as [] — never null, which crashed the plan page
// (HOLODEX-635).
func TestChangesOneSidedTokenEncodesEmpty(t *testing.T) {
	got := changes(
		map[string][]string{"title": {"Old"}, "studio": {"Acme"}},
		map[string][]string{"title": {"Old"}, "edition": {"Upscaled"}},
	)
	b, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	want := `[{"token":"edition","recorded":[],"current":["Upscaled"]},{"token":"studio","recorded":["Acme"],"current":[]}]`
	if string(b) != want {
		t.Errorf("changes JSON =\n %s\nwant\n %s", b, want)
	}
}

func TestPlanReasons(t *testing.T) {
	list := mustList(t, "{title} - {studio}", "{title}")
	dir := filepath.Join("lib", "films")
	p := func(n string) string { return filepath.Join(dir, n) }
	inputs := []Input{
		{ID: 1, Path: p("junk1.mkv"), Values: Values{"title": {"Ada"}}},
		{ID: 2, Path: p("Bob.mkv"), Values: Values{"title": {"Bob"}}},
		{ID: 3, Path: p("x3.mkv"), Values: Values{"studio": {"Acme"}}},
		{ID: 4, Path: p("x4.mkv"), Values: Values{"title": {"Ada - Redux"}, "studio": {"Acme"}}},
		{ID: 5, Path: p("x5.mkv"), Values: Values{"title": {"Taken"}}},
		{ID: 6, Path: p("x6.mkv"), Values: Values{"title": {"CON"}}},
		{ID: 7, Path: p("x7.mkv"), Values: Values{"title": {"Lock"}}, Locked: true},
		{ID: 8, Path: p("x8.mkv"), Values: Values{"title": {"Held"}}, Held: true},
		{ID: 9, Path: p("Old.mkv"), Values: Values{"title": {"New"}}, Last: &Record{NewName: "Old.mkv", TokenValues: map[string][]string{"title": {"Old"}}}},
		{ID: 10, Path: p("q.mkv"), Values: Values{"title": {"Bob"}}},
	}
	disk := Disk{Paths: map[int64]string{}, ListDir: func(string) []string {
		return []string{"junk1.mkv", "Bob.mkv", "x3.mkv", "x4.mkv", "x5.mkv", "x6.mkv", "x7.mkv", "x8.mkv", "Old.mkv", "q.mkv", "Taken.mkv"}
	}}
	for _, in := range inputs {
		disk.Paths[in.ID] = in.Path
	}
	rows := Plan(list, "", nil, inputs, disk, nil)
	want := map[int64]string{1: ReasonWillRename, 2: ReasonAlreadyNamed, 3: ReasonNoTemplate, 4: ReasonWontReadBack,
		5: ReasonClash, 6: ReasonBadName, 7: ReasonLocked, 8: ReasonHeld, 9: ReasonOutOfDate, 10: ReasonWillRename}
	for _, r := range rows {
		if r.Reason != want[r.VideoID] {
			t.Errorf("video %d: reason %q, want %q", r.VideoID, r.Reason, want[r.VideoID])
		}
	}
	if rows[5].BadName != "reserved" {
		t.Errorf("bad name chip = %q", rows[5].BadName)
	}
	if rows[9].Name != "Bob {hx-10}.mkv" || rows[9].HolderID != 2 {
		t.Errorf("disambiguated row = %+v", rows[9])
	}
	if !reflect.DeepEqual(rows[8].Changes, []Change{{Token: "title", Recorded: []string{"Old"}, Current: []string{"New"}}}) {
		t.Errorf("changes = %+v", rows[8].Changes)
	}
}

// A lock or a held original doesn't hide whether the name matches (P0-13).
func TestUnmasked(t *testing.T) {
	list := mustList(t, "{title} - {studio}", "{title}")
	p := func(dir, n string) string { return filepath.Join("lib", dir, n) }
	inputs := []Input{
		{ID: 1, Path: p("a", "Bob.mkv"), Values: Values{"title": {"Bob"}}},
		{ID: 2, Path: p("a", "Bob {hx-2}.mkv"), Values: Values{"title": {"Bob"}}, Locked: true},
		{ID: 3, Path: p("a", "Ada.mkv"), Values: Values{"title": {"Ada"}}, Locked: true},
		{ID: 4, Path: p("a", "mine.mkv"), Values: Values{"title": {"Cy"}}, Locked: true},
		{ID: 5, Path: p("a", "x5.mkv"), Values: Values{"title": {"Taken"}}, Locked: true},
		{ID: 6, Path: p("a", "x6.mkv"), Values: Values{"title": {"D - E"}, "studio": {"Acme"}}, Held: true},
		{ID: 7, Path: p("a", "x7.mkv"), Values: Values{"studio": {"Acme"}}, Locked: true, Held: true},
		{ID: 8, Path: p("b", "Cy.mkv"), Values: Values{"title": {"Cy"}}},
	}
	disk := Disk{Paths: map[int64]string{}, ListDir: func(dir string) []string {
		if filepath.Base(dir) == "a" {
			return []string{"Bob.mkv", "Bob {hx-2}.mkv", "Ada.mkv", "mine.mkv", "x5.mkv", "x6.mkv", "x7.mkv", "Taken.mkv"}
		}
		return []string{"Cy.mkv"}
	}}
	for _, in := range inputs {
		disk.Paths[in.ID] = in.Path
	}
	for id, want := range map[int64]struct{ reason, name string }{
		2: {ReasonAlreadyNamed, "Bob {hx-2}.mkv"}, // the id settled its clash: still a match
		3: {ReasonAlreadyNamed, "Ada.mkv"},
		4: {ReasonWillRename, "Cy.mkv"}, // the other Cy.mkv is in another folder
		5: {ReasonClash, "Taken.mkv"},
		6: {ReasonWontReadBack, "D - E - Acme.mkv"},
		7: {ReasonNoTemplate, ""},
	} {
		got, ok := Unmasked(list, "", nil, inputs, disk, id)
		if !ok || got.VideoID != id || got.Reason != want.reason || got.Name != want.name {
			t.Errorf("video %d: %v %q %q, want %q %q", id, ok, got.Reason, got.Name, want.reason, want.name)
		}
	}
	if _, ok := Unmasked(list, "", nil, inputs, disk, 99); ok {
		t.Error("an unknown video has a row")
	}
	if !inputs[1].Locked {
		t.Error("Unmasked changed its inputs")
	}
}
