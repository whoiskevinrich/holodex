package api_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"
)

// F100 with several tags per mapping (HOLODEX-709), spec P0-11.

func list(s ...string) []string { return s }

// refresh reads a person's provider data again, which ends their waits.
func (e *tmEnv) refresh(t *testing.T, id int64, nationality string) {
	t.Helper()
	e.answer("x", map[string][]string{"nationality": {nationality}})
	e.ok(t, http.MethodPost, "/people/"+itoa(id)+"/enrich", map[string]any{"provider": "provider-1", "external_id": "x"})
}

type gainJSON struct {
	Sent, Name             string
	ID                     *int64
	Gain, Already, Removed int
}

type lossJSON struct {
	Name       string
	Lose, Keep int
	KeepReason string `json:"keep_reason"`
}

type previewJSON struct {
	Matches, People int
	MoreSpecific    int `json:"more_specific"`
	Add             []gainJSON
	Remove          []lossJSON
	Outranked       []lossJSON
}

func (e *tmEnv) preview(t *testing.T, kind, value string, add, remove []string) (out previewJSON) {
	t.Helper()
	code, raw := e.call(t, "s3cret", http.MethodPost, "/admin/tag-mappings/preview", e.change(t, kind, value, add, remove))
	if code != http.StatusOK {
		t.Fatalf("preview: %d %s", code, raw)
	}
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// ledgerState is every ledger row, to prove a save left some of them alone.
func (e *tmEnv) ledgerState(t *testing.T) []string {
	t.Helper()
	rows, err := e.db.Query(`SELECT p.name || ': ' || t.name || ' ' || pm.given FROM person_mapped_tags pm
		JOIN people p ON p.id = pm.person_id JOIN tags t ON t.id = pm.tag_id ORDER BY 1`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			t.Fatal(err)
		}
		out = append(out, s)
	}
	return out
}

// P0-1, P0-3, P0-7: one value gives several tags, they leave together with the value or the
// mapping, and each page and list shows them by name.
func TestSeveralTags_ComeAndGoWithTheValue(t *testing.T) {
	e := newTMEnv(t)
	ana := e.from(t, "Ana", "British")
	ben := e.from(t, "Ben", "British")
	e.tag(t, ben, "european")
	before := e.personTags(t)
	id, changed := e.put(t, "whole", "British", "now", list("european", "British", "british "), nil)
	if changed != 2 {
		t.Errorf("changed = %d, want 2", changed)
	}
	e.wantTags(t, "mapped", ana, "british", "european")
	e.wantTags(t, "mapped", ben, "british", "european")

	_, raw := e.call(t, "s3cret", http.MethodGet, "/admin/tag-mappings", nil)
	var got []struct {
		Tagged int
		Tags   []struct {
			Name   string
			Tagged int
		}
	}
	if err := json.Unmarshal([]byte(raw), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Tagged != 2 || len(got[0].Tags) != 2 || got[0].Tags[0].Name != "british" || got[0].Tags[1].Name != "european" || got[0].Tags[1].Tagged != 2 {
		t.Errorf("list = %s", raw)
	}
	page, _ := json.Marshal(e.ok(t, http.MethodGet, "/people/"+itoa(ana), nil))
	if n := strings.Count(string(page), `"mapped_from":[{"label":"Nationality","value":"British"}]`); n != 2 {
		t.Errorf("%d tags say where they came from, want 2: %s", n, page)
	}

	e.refresh(t, ana, "French")
	e.wantTags(t, "the value went", ana)
	e.refresh(t, ana, "British")
	e.wantTags(t, "and came back", ana, "british", "european")

	// P0-5: one tag off one person, and the other stays.
	e.untag(t, ana, e.tagID(t, "european"))
	e.reload(t)
	e.wantTags(t, "one taken off", ana, "british")
	e.put(t, "whole", "British", "now", nil, list("european"))
	e.put(t, "whole", "British", "now", list("european"), nil)
	e.wantTags(t, "off the mapping and on again", ana, "british")
	e.wantTags(t, "off the mapping and on again", ben, "british", "european")

	e.delete(t, id)
	if after := e.personTags(t); !slices.Equal(after, before) {
		t.Errorf("after map and delete: %v, want %v", after, before)
	}
}

// P0-11: adding a tag and taking it off again, with now both times, leaves everyone's tags
// and waits as they were.
func TestSeveralTags_AddThenTakeOffRestoresEveryone(t *testing.T) {
	e := newTMEnv(t)
	e.from(t, "Has", "British")
	ben := e.from(t, "Own", "British")
	cat := e.from(t, "Off", "British")
	e.from(t, "Not", "French")
	e.from(t, "Town", "Leeds, "+uk)
	e.put(t, "whole", "British", "now", list("british"), nil)
	e.tag(t, ben, "european")
	e.untag(t, cat, e.tagID(t, "british"))
	e.from(t, "Waits", "Welsh")
	e.put(t, "whole", "Welsh", "refresh", list("welsh"), nil)
	e.put(t, "ending", uk, "now", list("islander"), nil)
	e.put(t, "whole", "Leeds, "+uk, "refresh", list("loiner"), nil) // outranks islander, waiting
	e.reload(t)

	for _, m := range [][2]string{{"whole", "British"}, {"whole", "Welsh"}, {"ending", uk}, {"whole", "Leeds, " + uk}} {
		tags, ledger := e.personTags(t), e.ledgerState(t)
		up := e.preview(t, m[0], m[1], list("european"), nil)
		if _, changed := e.put(t, m[0], m[1], "now", list("european"), nil); changed != up.People {
			t.Errorf("%s: adding changed %d, the preview said %d", m[1], changed, up.People)
		}
		if slices.Equal(e.personTags(t), tags) {
			t.Errorf("%s: adding a tag changed nobody", m[1])
		}
		down := e.preview(t, m[0], m[1], nil, list("european"))
		if _, changed := e.put(t, m[0], m[1], "now", nil, list("european")); changed != down.People {
			t.Errorf("%s: taking off changed %d, the preview said %d", m[1], changed, down.People)
		}
		if got := e.personTags(t); !slices.Equal(got, tags) {
			t.Errorf("%s: tags = %v\nwant %v", m[1], got, tags)
		}
		if got := e.ledgerState(t); !slices.Equal(got, ledger) {
			t.Errorf("%s: ledger = %v\nwant %v", m[1], got, ledger)
		}
	}
}

// P0-2, P0-11: the choice covers the tags of its own save and no other, one refresh settles
// everything a match waits for, and undoing a waiting change cancels it.
func TestSeveralTags_TheChoiceIsPerSave(t *testing.T) {
	e := newTMEnv(t)
	ana := e.from(t, "Ana", "British")
	ben := e.from(t, "Ben", "British")
	e.put(t, "whole", "British", "refresh", list("british"), nil)
	e.put(t, "whole", "British", "now", list("islander"), nil)
	e.wantTags(t, "still waits for british", ana, "islander")
	e.put(t, "whole", "British", "now", list("european"), nil)
	if _, changed := e.put(t, "whole", "British", "refresh", list("uk"), list("european")); changed != 0 {
		t.Errorf("a waiting swap changed %d people", changed)
	}
	e.reload(t)
	e.wantTags(t, "keeps the one coming off", ana, "european", "islander")
	eve := e.from(t, "Eve", "British")
	e.reload(t)
	e.wantTags(t, "matched later", eve, "british", "islander", "uk")

	e.refresh(t, ana, "British")
	e.wantTags(t, "refreshed", ana, "british", "islander", "uk")
	e.wantTags(t, "only Ana was refreshed", ben, "european", "islander")

	// Put back while it waits to come off: whoever has it keeps it.
	e.put(t, "whole", "British", "refresh", list("european"), nil)
	e.refresh(t, ben, "British")
	e.wantTags(t, "put back", ben, "british", "european", "islander", "uk")
	e.wantTags(t, "had lost it, so waits", ana, "british", "islander", "uk")
	// Taken off while some wait for it: their wait is cancelled.
	e.put(t, "whole", "British", "refresh", nil, list("european"))
	e.refresh(t, ana, "British")
	e.wantTags(t, "wait cancelled", ana, "british", "islander", "uk")
	e.wantTags(t, "waits to come off", ben, "british", "european", "islander", "uk")

	// Deleting takes the ones waiting to come off too, and says so.
	id := e.mappingID(t, "British")
	_, raw := e.call(t, "s3cret", http.MethodGet, "/admin/tag-mappings/"+itoa(id)+"/delete-preview", nil)
	if !strings.Contains(raw, `"people":3`) || !strings.Contains(raw, `"name":"european","lose":1,"keep":0`) {
		t.Errorf("delete preview = %s", raw)
	}
	if lost := e.delete(t, id); lost != 3 {
		t.Errorf("lost = %d, want 3", lost)
	}
	if left := e.personTags(t); len(left) != 0 {
		t.Errorf("left after the delete: %v", left)
	}
}

// P0-2, P0-4, P0-11: a preview counts each tag by itself, and people once.
func TestSeveralTags_PreviewCounts(t *testing.T) {
	e := newTMEnv(t)
	e.from(t, "Ana", "British")
	ben := e.from(t, "Ben", "British")
	cat := e.from(t, "Cat", "British")
	e.put(t, "whole", "British", "now", list("british", "european"), nil)
	e.tag(t, ben, "european")
	e.tag(t, cat, "islander")

	p := e.preview(t, "whole", "British", list("Islander", "islander", "british", "new one"), list("european"))
	if p.Matches != 3 || p.People != 3 || len(p.Add) != 4 || len(p.Remove) != 1 {
		t.Fatalf("preview = %+v", p)
	}
	for i, want := range []gainJSON{{Sent: "Islander", Name: "islander", Gain: 2, Already: 1}, {Sent: "islander", Name: "islander", Already: 1},
		{Sent: "british", Name: "british", Already: 3}, {Sent: "new one", Name: "new one", Gain: 3}} {
		got := p.Add[i]
		if (got.ID == nil) != (want.Sent == "new one") {
			t.Errorf("%s: id = %v", got.Sent, got.ID)
		}
		got.ID = nil
		if got != want {
			t.Errorf("add %d = %+v, want %+v", i, got, want)
		}
	}
	if want := (lossJSON{Name: "european", Lose: 2, Keep: 1, KeepReason: "manual"}); p.Remove[0] != want {
		t.Errorf("remove = %+v, want %+v", p.Remove[0], want)
	}

	// Another mapping to the tag keeps it. A tag in both lists is no change, and neither is
	// taking off one the mapping hasn't got.
	e.enrich(t, "person", ben, "provider-1", map[string][]string{"accent": {"Scottish"}, "nationality": {"British"}})
	e.ok(t, http.MethodPut, "/admin/tag-mappings", map[string]any{
		"field_key": "accent", "match_kind": "whole", "value": "Scottish", "add": []string{"british"}, "existing": "now"})
	p = e.preview(t, "whole", "British", nil, list("british"))
	if want := (lossJSON{Name: "british", Lose: 2, Keep: 1, KeepReason: "other"}); p.People != 2 || p.Remove[0] != want {
		t.Errorf("remove with another mapping = %+v", p)
	}
	p = e.preview(t, "whole", "British", list("european"), list("european", "islander"))
	if p.People != 0 || len(p.Remove) != 0 || p.Add[0].Gain != 0 {
		t.Errorf("a save with no change = %+v", p)
	}

	// The last tag stays, and the refusal changes nothing.
	body := e.change(t, "whole", "British", nil, list("british", "european"))
	body["existing"] = "now"
	before := e.personTags(t)
	if code, raw := e.call(t, "s3cret", http.MethodPut, "/admin/tag-mappings", body); code != http.StatusUnprocessableEntity {
		t.Errorf("taking off every tag = %d %s, want 422", code, raw)
	}
	if after := e.personTags(t); !slices.Equal(after, before) {
		t.Errorf("a refused save changed tags: %v", after)
	}
}

// P0-10, P0-11: who has which tags while a closer mapping waits, and when that ends.
func TestSeveralTags_OutrankedMappings(t *testing.T) {
	const leeds = "Leeds, England, " + uk
	england := "England, " + uk
	setup := func(t *testing.T) (*tmEnv, int64) {
		e := newTMEnv(t)
		leo := e.from(t, "Leo", leeds)
		e.put(t, "ending", uk, "now", list("british", "european"), nil)
		return e, leo
	}
	t.Run("now", func(t *testing.T) {
		e, leo := setup(t)
		p := e.preview(t, "ending", england, list("english", "british"), nil)
		if want := []lossJSON{{Name: "european", Lose: 1}}; p.People != 1 || !slices.Equal(p.Outranked, want) || p.Add[1].Already != 1 {
			t.Errorf("preview = %+v", p)
		}
		id, _ := e.put(t, "ending", england, "now", list("english", "british"), nil)
		e.wantTags(t, "taken over", leo, "british", "english")
		if p := e.preview(t, "ending", uk, list("islander"), nil); p.MoreSpecific != 1 || p.People != 0 {
			t.Errorf("preview of the outranked one = %+v", p)
		}
		e.delete(t, id)
		e.wantTags(t, "closer one deleted", leo, "british", "european")
	})
	t.Run("refresh", func(t *testing.T) {
		e, leo := setup(t)
		e.put(t, "ending", england, "refresh", list("english"), nil)
		e.put(t, "ending", england, "now", list("northern"), nil)
		e.wantTags(t, "one now, one waiting", leo, "british", "european", "northern")
		e.reload(t)
		e.wantTags(t, "after a drain", leo, "british", "european", "northern")
		e.refresh(t, leo, leeds)
		e.wantTags(t, "refreshed", leo, "english", "northern")
	})
	for _, existing := range []string{"now", "refresh"} {
		t.Run("the waited-for tag taken off, "+existing, func(t *testing.T) {
			e, leo := setup(t)
			e.put(t, "ending", england, "now", list("northern"), nil)
			e.delete(t, e.mappingID(t, england))
			e.put(t, "ending", england, "refresh", list("english"), nil)
			e.put(t, "ending", england, "now", list("northern"), nil)
			p := e.preview(t, "ending", england, nil, list("english"))
			if p.People != 1 || !slices.Equal(p.Outranked, []lossJSON{{Name: "british", Lose: 1}, {Name: "european", Lose: 1}}) {
				t.Errorf("preview = %+v", p)
			}
			if _, changed := e.put(t, "ending", england, existing, nil, list("english")); changed != 1 {
				t.Errorf("changed = %d, want 1", changed)
			}
			e.wantTags(t, "in force", leo, "northern")
		})
	}
	for _, how := range []string{"mapping", "tag"} {
		t.Run("skipped as denied, then the closer "+how+" deleted", func(t *testing.T) {
			e, _ := setup(t)
			id, _ := e.put(t, "ending", england, "now", list("english"), nil)
			e.ok(t, http.MethodPost, "/owner/tags/denylist", map[string]any{"term": "english"})
			eve := e.from(t, "Eve", leeds)
			e.reload(t)
			e.wantTags(t, "skipped", eve)
			if how == "mapping" {
				e.delete(t, id)
			} else {
				e.ok(t, http.MethodDelete, "/tags/"+itoa(e.tagID(t, "english")), nil)
			}
			e.wantTags(t, "the less specific one took over", eve, "british", "european")
		})
	}
	t.Run("a new less specific one stays out", func(t *testing.T) {
		e := newTMEnv(t)
		leo := e.from(t, "Leo", leeds)
		e.put(t, "whole", leeds, "refresh", list("loiner"), nil)
		if p := e.preview(t, "ending", uk, list("british"), nil); p.MoreSpecific != 1 || p.Matches != 0 {
			t.Errorf("preview = %+v", p)
		}
		e.put(t, "ending", uk, "now", list("british"), nil)
		e.reload(t)
		e.wantTags(t, "outranked with no rows", leo)
	})
}

// P0-8: denying, merging and deleting one tag of several leaves the others alone.
func TestSeveralTags_TagLifecycle(t *testing.T) {
	e := newTMEnv(t)
	ana := e.from(t, "Ana", "British")
	deny := func(term string) { e.ok(t, http.MethodPost, "/owner/tags/denylist", map[string]any{"term": term}) }
	lift := func(term string) { e.ok(t, http.MethodDelete, "/owner/tags/denylist?term="+term, nil) }

	e.put(t, "whole", "British", "now", list("british", "european"), nil)
	deny("european")
	ben := e.from(t, "Ben", "British")
	e.reload(t)
	e.wantTags(t, "one denied, had both", ana, "british", "european")
	e.wantTags(t, "one denied, new match", ben, "british")
	_, raw := e.call(t, "s3cret", http.MethodGet, "/admin/tag-mappings", nil)
	if strings.Count(raw, `"blocked":true`) != 1 || strings.Count(raw, `"blocked":false`) != 1 {
		t.Errorf("which tag is blocked isn't clear: %s", raw)
	}
	// It can still be edited, and the blocked tag isn't sent back.
	e.put(t, "whole", "British", "now", list("islander"), nil)
	e.wantTags(t, "edited while one is denied", ben, "british", "islander")
	lift("european")
	e.wantTags(t, "denial lifted", ben, "british", "european", "islander")
	deny("european")
	e.put(t, "whole", "British", "now", nil, list("european"))
	e.wantTags(t, "the blocked one taken off", ana, "british", "islander")
	lift("european")

	// Waiting for a tag that is then denied: a refresh settles the rest, and that one waits on.
	e.put(t, "whole", "British", "refresh", list("uk", "western"), list("islander"))
	deny("uk")
	e.refresh(t, ana, "British")
	e.wantTags(t, "refreshed with one denied", ana, "british", "western")
	lift("uk")
	e.wantTags(t, "lifting ends no wait", ana, "british", "western")
	e.refresh(t, ana, "British")
	e.wantTags(t, "refreshed again", ana, "british", "uk", "western")

	// A swap to a tag that is then denied never leaves them with neither.
	cat := e.from(t, "Cat", "Welsh")
	e.put(t, "whole", "Welsh", "now", list("welsh"), nil)
	e.put(t, "whole", "Welsh", "refresh", list("cymru"), list("welsh"))
	deny("cymru")
	e.refresh(t, cat, "Welsh")
	e.wantTags(t, "swap to a denied tag", cat, "welsh")
	lift("cymru")

	// Two tags of one mapping merged: given once, at once, even to one waiting for it.
	dee := e.from(t, "Dee", "Danish")
	off := e.from(t, "Off", "Danish")
	e.put(t, "whole", "Danish", "now", list("dane"), nil)
	e.put(t, "whole", "Danish", "refresh", list("danish"), nil)
	e.untag(t, off, e.tag(t, off, "danish")) // while waiting for it
	e.ok(t, http.MethodPost, "/tags/"+itoa(e.tagID(t, "danish"))+"/merge", map[string]any{"from_id": e.tagID(t, "dane")})
	e.wantTags(t, "merged", dee, "danish")
	e.wantTags(t, "merged, removed by the owner", off)
	e.reload(t)
	e.wantTags(t, "merged, drained", dee, "danish")
	if n := e.count(t, `SELECT COUNT(*) FROM tag_mapping_tags mt JOIN tag_mappings m ON m.id = mt.mapping_id WHERE m.value = 'Danish'`); n != 1 {
		t.Errorf("the mapping gives %d tags after the merge, want 1", n)
	}

	// Deleted: out of its mappings, and only one left empty goes.
	british := e.tagID(t, "british")
	e.put(t, "whole", "Scottish", "now", list("british"), nil)
	tag := e.ok(t, http.MethodGet, "/tags/"+itoa(british), nil)["tag"].(map[string]any)
	if tag["tag_mapping_count"] != 2.0 || tag["tag_mapping_only_count"] != 1.0 {
		t.Errorf("mapping counts = %v and %v, want 2 and 1", tag["tag_mapping_count"], tag["tag_mapping_only_count"])
	}
	e.ok(t, http.MethodDelete, "/tags/"+itoa(british), nil)
	e.wantTags(t, "one of several deleted", ana, "uk", "western")
	if n := e.count(t, `SELECT COUNT(*) FROM tag_mappings WHERE value = 'Scottish'`); n != 0 {
		t.Error("a mapping with no tag left stayed")
	}
	if n := e.count(t, `SELECT COUNT(*) FROM tag_mappings WHERE value = 'British'`); n != 1 {
		t.Error("a mapping with other tags went")
	}
}

// P0-5, P0-8: merging one of a mapping's tags into another keeps the owner's removal of it, even
// from someone the mapping had already given the surviving one, and leaves its third tag alone.
// P0-1: the merged name is then an alias, and picking both counts once.
func TestSeveralTags_MergeAndAliases(t *testing.T) {
	e := newTMEnv(t)
	ana := e.from(t, "Ana", "British")
	ben := e.from(t, "Ben", "British")
	e.put(t, "whole", "British", "now", list("british", "uk", "european"), nil)
	british := e.tagID(t, "british")
	e.untag(t, ana, british)
	e.wantTags(t, "one removed", ana, "european", "uk")

	e.ok(t, http.MethodPost, "/tags/"+itoa(e.tagID(t, "uk"))+"/merge", map[string]any{"from_id": british})
	e.wantTags(t, "merged, was removed", ana, "european")
	e.wantTags(t, "merged", ben, "european", "uk")
	e.reload(t)
	e.wantTags(t, "merged, drained", ana, "european")

	dee := e.from(t, "Dee", "Danish")
	e.put(t, "whole", "Danish", "now", list("uk", "british"), nil)
	e.wantTags(t, "picked by name and alias", dee, "uk")
	if n := e.count(t, `SELECT COUNT(*) FROM tag_mapping_tags mt JOIN tag_mappings m ON m.id = mt.mapping_id WHERE m.value = 'Danish'`); n != 1 {
		t.Errorf("the mapping gives %d tags, want 1", n)
	}
}
