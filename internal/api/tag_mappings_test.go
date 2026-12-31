package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"holodex/internal/api"
	"holodex/internal/enrich"
	"holodex/internal/model"
	"holodex/internal/repo"
)

// F100 (HOLODEX-707): tags from provider values. testing-strategy §66.1. These run the real
// resolver, drain and routes, since the values a mapping matches are the resolver's.

const uk = "United Kingdom"

// tmEnv is an rvEnv with one person provider whose answers a test can change.
type tmEnv struct {
	*rvEnv
	fake *enrich.Fake
	svc  *enrich.Service
}

func newTMEnv(t *testing.T) *tmEnv {
	t.Helper()
	e := &tmEnv{rvEnv: newRVEnv(t), fake: enrich.NewFake("provider-1")}
	e.fake.People = map[string]enrich.FakePerson{}
	path := filepath.Join(t.TempDir(), "sources.yaml")
	yaml := "sources:\n  - name: provider-1\n    base_url: http://provider-1:9100\n    entity_types: [person]\n    enabled: true\n"
	if err := os.WriteFile(path, []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	store, err := enrich.NewStore(path, log)
	if err != nil {
		t.Fatal(err)
	}
	e.svc = enrich.NewServiceWithClient(store, e.repo, log, func(enrich.Source) enrich.ProviderClient { return e.fake })
	e.h.SetEnrichment(e.svc)
	return e
}

// from adds a person whose provider says they have a nationality; "" gives no data.
func (e *tmEnv) from(t *testing.T, name, nationality string) int64 {
	t.Helper()
	id := e.person(t, name)
	if nationality != "" {
		e.enrich(t, "person", id, "provider-1", map[string][]string{"nationality": {nationality}})
	}
	return id
}

// answer sets what the provider says of the person linked as "x", the id enrich stores.
func (e *tmEnv) answer(name string, fields map[string][]string) {
	e.fake.People["x"] = enrich.FakePerson{Label: name, Fields: fields}
}

func (e *tmEnv) call(t *testing.T, token, method, path string, body any) (int, string) {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	req, _ := http.NewRequest(method, e.srv.URL+"/api/v1"+path, &buf)
	if token != "" {
		req.Header.Set(api.AdminTokenHeader, token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, strings.TrimSpace(string(raw))
}

// ok is call as the owner, failing the test on any refusal, with the answer decoded.
func (e *tmEnv) ok(t *testing.T, method, path string, body any) map[string]any {
	t.Helper()
	code, raw := e.call(t, "s3cret", method, path, body)
	if code >= 300 {
		t.Fatalf("%s %s: %d %s", method, path, code, raw)
	}
	out := map[string]any{}
	if strings.HasPrefix(raw, "{") {
		if err := json.Unmarshal([]byte(raw), &out); err != nil {
			t.Fatal(err)
		}
	}
	return out
}

func matchBody(kind, value string, add ...string) map[string]any {
	return map[string]any{"field_key": "nationality", "match_kind": kind, "value": value, "add": add}
}

// put adds tags to the mapping of a match and takes tags off it, by name, making it if it's
// new. Returns its id and how many people changed.
func (e *tmEnv) put(t *testing.T, kind, value, existing string, add, remove []string) (id int64, changed int) {
	t.Helper()
	body := e.change(t, kind, value, add, remove)
	body["existing"] = existing
	out := e.ok(t, http.MethodPut, "/admin/tag-mappings", body)
	return int64(out["mapping"].(map[string]any)["id"].(float64)), int(out["changed"].(float64))
}

func (e *tmEnv) change(t *testing.T, kind, value string, add, remove []string) map[string]any {
	t.Helper()
	body := matchBody(kind, value, add...)
	ids := []int64{}
	for _, name := range remove {
		ids = append(ids, e.tagID(t, name))
	}
	body["remove"] = ids
	return body
}

// save makes tag the only tag of a match's mapping: a new mapping, or a swap in one save.
func (e *tmEnv) save(t *testing.T, kind, value, tag, existing string) (id int64, changed int) {
	t.Helper()
	all, err := e.repo.TagMappings(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var others []string
	for _, m := range all {
		if m.FieldKey == "nationality" && m.MatchKind == kind && strings.EqualFold(m.Value, value) {
			for _, had := range m.Tags {
				if !strings.EqualFold(had.Name, tag) {
					others = append(others, had.Name)
				}
			}
		}
	}
	return e.put(t, kind, value, existing, []string{tag}, others)
}

func (e *tmEnv) delete(t *testing.T, id int64) int {
	t.Helper()
	return int(e.ok(t, http.MethodDelete, "/admin/tag-mappings/"+itoa(id), nil)["lost"].(float64))
}

// wantTags checks a person's tags, in name order.
func (e *tmEnv) wantTags(t *testing.T, when string, id int64, want ...string) {
	t.Helper()
	p, err := e.repo.GetPerson(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	got := make([]string, len(p.Tags))
	for i, tag := range p.Tags {
		got[i] = tag.Name
	}
	if !slices.Equal(got, want) {
		t.Errorf("%s: %s has %v, want %v", when, p.Name, got, want)
	}
}

func (e *tmEnv) tag(t *testing.T, id int64, name string) int64 {
	t.Helper()
	tag, err := e.repo.AttachTagToPerson(context.Background(), id, name)
	if err != nil {
		t.Fatal(err)
	}
	return tag.ID
}

func (e *tmEnv) untag(t *testing.T, id, tagID int64) {
	t.Helper()
	e.ok(t, http.MethodDelete, "/people/"+itoa(id)+"/tags/"+itoa(tagID), nil)
}

func (e *tmEnv) tagID(t *testing.T, name string) int64 {
	t.Helper()
	id, ok, err := e.repo.LookupEntityIDByName(context.Background(), model.EntityTag, name)
	if err != nil || !ok {
		t.Fatalf("no tag %q (%v)", name, err)
	}
	return id
}

// personTags is every person's tags as rows, for before-and-after comparisons.
func (e *tmEnv) personTags(t *testing.T) []string {
	t.Helper()
	rows, err := e.db.Query(`SELECT p.name || ': ' || t.name || ' ' || pt.source FROM person_tags pt
		JOIN people p ON p.id = pt.person_id JOIN tags t ON t.id = pt.tag_id ORDER BY 1`)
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

func (e *tmEnv) count(t *testing.T, q string) (n int) {
	t.Helper()
	if err := e.db.QueryRow(q).Scan(&n); err != nil {
		t.Fatalf("%s: %v", q, err)
	}
	return n
}

// reload is a mapping-file reload, which flags the whole library, and the drain after it.
func (e *tmEnv) reload(t *testing.T) {
	t.Helper()
	e.ok(t, http.MethodPost, "/admin/reload-config", nil)
	e.drainPeople(t)
}

// M3: mapping a value and deleting the mapping leaves every person's tags as they were.
func TestTagMapping_MapThenDeleteRestoresEveryone(t *testing.T) {
	e := newTMEnv(t)
	ana := e.from(t, "Ana", "British")
	ben := e.from(t, "Ben", " british ")
	cat := e.from(t, "Cat", "British")
	dee := e.from(t, "Dee", "French")
	e.tag(t, ana, "comedian")
	e.tag(t, cat, "british") // the owner's own
	before := e.personTags(t)

	id, tagged := e.save(t, "whole", "British", "British", "now")
	if tagged != 2 {
		t.Errorf("changed = %d, want 2", tagged)
	}
	e.wantTags(t, "mapped", ana, "british", "comedian")
	e.wantTags(t, "mapped", ben, "british")
	e.wantTags(t, "mapped", cat, "british")
	e.wantTags(t, "mapped", dee)

	if lost := e.delete(t, id); lost != 2 {
		t.Errorf("lost = %d, want 2", lost)
	}
	if after := e.personTags(t); !slices.Equal(after, before) {
		t.Errorf("after map and delete: %v, want %v", after, before)
	}
}

// M3: a tag stays while any reason for it remains, and a less specific mapping takes over.
func TestTagMapping_OtherReasonsKeepTheTag(t *testing.T) {
	e := newTMEnv(t)
	ana := e.from(t, "Ana", "British")
	e.enrich(t, "person", ana, "provider-1", map[string][]string{"accent": {"Scottish"}})
	leo := e.from(t, "Leo", "London, England, United Kingdom")

	first, _ := e.save(t, "whole", "British", "british", "now")
	body := map[string]any{"field_key": "accent", "match_kind": "whole", "value": "Scottish", "add": []string{"british"}, "existing": "now"}
	e.ok(t, http.MethodPut, "/admin/tag-mappings", body)
	if lost := e.delete(t, first); lost != 0 {
		t.Errorf("lost = %d with a second mapping to the tag, want 0", lost)
	}
	e.wantTags(t, "one of two mappings deleted", ana, "british")

	e.save(t, "ending", uk, "british", "now")
	e.wantTags(t, "the country", leo, "british")
	england, _ := e.save(t, "ending", "England, "+uk, "english", "now")
	e.wantTags(t, "the closer ending", leo, "english")
	whole, _ := e.save(t, "whole", "London, England, "+uk, "londoner", "now")
	e.wantTags(t, "the whole value", leo, "londoner")
	e.delete(t, whole)
	e.wantTags(t, "the closer ending again", leo, "english")
	e.delete(t, england)
	e.wantTags(t, "the country again", leo, "british")
}

// M4: a mapped tag the owner took off stays off, until they add it back by hand.
func TestTagMapping_RemovalSticks(t *testing.T) {
	e := newTMEnv(t)
	ana := e.from(t, "Ana", "British")
	ben := e.from(t, "Ben", "British")
	id, _ := e.save(t, "whole", "British", "british", "now")
	british := e.tagID(t, "british")

	e.untag(t, ana, british)
	e.reload(t)
	e.save(t, "whole", "British", "british", "now")
	e.wantTags(t, "re-saved", ana)
	e.wantTags(t, "re-saved", ben, "british")
	e.save(t, "whole", "British", "uk", "now")
	e.wantTags(t, "repointed", ana, "uk")
	e.save(t, "whole", "British", "british", "now")
	e.wantTags(t, "pointed back", ana)

	e.tag(t, ana, "british")
	e.reload(t)
	e.delete(t, id)
	e.wantTags(t, "added by hand, mapping deleted", ana, "british")
	e.wantTags(t, "mapping deleted", ben)
	if n := e.count(t, `SELECT COUNT(*) FROM person_tag_removals`); n != 0 {
		t.Errorf("%d removals left after adding by hand", n)
	}

	// A tag only the owner put there leaves no removal behind.
	e.untag(t, ana, british)
	e.save(t, "whole", "British", "british", "now")
	e.wantTags(t, "mapped after removing a manual tag", ana, "british")
}

// M4: a hand-added tag taken off while its mapping waits for a refresh stays off after it.
func TestTagMapping_RemovalWhileWaitingSticks(t *testing.T) {
	e := newTMEnv(t)
	ana := e.from(t, "Ana", "British")
	e.tag(t, ana, "british")
	e.save(t, "whole", "British", "british", "refresh")
	e.untag(t, ana, e.tagID(t, "british"))
	e.answer("Ana", map[string][]string{"nationality": {"British"}})
	e.ok(t, http.MethodPost, "/people/"+itoa(ana)+"/enrich", map[string]any{"provider": "provider-1", "external_id": "x"})
	e.wantTags(t, "refreshed after the removal", ana)
}

// M4: removals survive merging tags and people, unless a hand-added tag overrules them.
func TestTagMapping_RemovalsThroughMerges(t *testing.T) {
	e := newTMEnv(t)
	ana := e.from(t, "Ana", "British")
	ben := e.from(t, "Ben", "British")
	cat := e.from(t, "Cat", "British")
	e.save(t, "whole", "British", "british", "now")
	british := e.tagID(t, "british")
	e.untag(t, ana, british)
	e.untag(t, cat, british)
	ukTag := e.tag(t, cat, "uk") // by hand, so it outlives the merge

	e.ok(t, http.MethodPost, "/tags/"+itoa(ukTag)+"/merge", map[string]any{"from_id": british})
	e.reload(t)
	e.wantTags(t, "tags merged, was removed", ana)
	e.wantTags(t, "tags merged", ben, "uk")
	e.wantTags(t, "tags merged, by hand", cat, "uk")

	// Ana's removal follows her into Ben, who had the mapped tag.
	e.ok(t, http.MethodPost, "/people/"+itoa(ben)+"/merge", map[string]any{"from_id": ana})
	e.wantTags(t, "people merged with a removal", ben)
	// Cat's own tag overrules it.
	e.ok(t, http.MethodPost, "/people/"+itoa(ben)+"/merge", map[string]any{"from_id": cat})
	e.wantTags(t, "people merged with a manual tag", ben, "uk")
	e.reload(t)
	e.wantTags(t, "after a drain", ben, "uk")
}

// M10: a person merge keeps the hand-added tags of both, and the mapped ones follow the
// values the survivor's page shows.
func TestTagMapping_PersonMergeFollowsTheSurvivor(t *testing.T) {
	e := newTMEnv(t)
	ana := e.from(t, "Ana", "British")
	bea := e.from(t, "Bea", "French")
	e.save(t, "whole", "British", "british", "now")
	e.save(t, "whole", "French", "french", "now")
	e.tag(t, ana, "comedian")
	e.tag(t, bea, "dancer")
	e.tag(t, bea, "british") // by hand on the loser, only mapped on the survivor
	e.tag(t, ana, "tall")
	e.ok(t, http.MethodPost, "/people/"+itoa(ana)+"/merge", map[string]any{"from_id": bea})
	e.wantTags(t, "merged", ana, "british", "comedian", "dancer", "tall")
	if n := e.count(t, `SELECT COUNT(*) FROM person_tags pt JOIN tags t ON t.id = pt.tag_id WHERE t.name = 'british' AND pt.source = 'manual'`); n != 1 {
		t.Error("the loser's hand-added tag did not take over the survivor's mapped one")
	}

	// A survivor with no value of their own shows the loser's.
	eve := e.from(t, "Eve", "")
	fay := e.from(t, "Fay", "French")
	e.reload(t)
	out := e.ok(t, http.MethodPost, "/people/"+itoa(eve)+"/merge", map[string]any{"from_id": fay})
	if raw, _ := json.Marshal(out["person"]); !strings.Contains(string(raw), `"french"`) {
		t.Errorf("the merge answered with the tags from before settling: %s", raw)
	}
}

// refreshes are the ways a provider's data is read again.
func (e *tmEnv) refreshes(t *testing.T, id int64) map[string]func() {
	base := "/people/" + itoa(id) + "/enrich"
	return map[string]func(){
		"apply": func() {
			e.ok(t, http.MethodPost, base, map[string]any{"provider": "provider-1", "external_id": "x"})
		},
		"refresh":     func() { e.ok(t, http.MethodPost, base+"/provider-1/refresh", nil) },
		"refresh all": func() { e.ok(t, http.MethodPost, base+"/refresh-all", nil) },
		"page opened": func() {
			if _, err := e.db.Exec(`UPDATE entity_enrichment SET fetched_at = '2020-01-01T00:00:00Z'`); err != nil {
				t.Fatal(err)
			}
			e.ok(t, http.MethodPost, base+"/refresh-stale", nil)
		},
		"sweep": func() {
			sr := enrich.NewSweepRunner(e.svc, e.repo, slog.New(slog.NewTextHandler(io.Discard, nil)))
			if started, err := sr.Trigger(model.EnrichEntityPerson, true); err != nil || !started {
				t.Fatalf("sweep: %v %v", started, err)
			}
			for deadline := time.Now().Add(10 * time.Second); sr.Status().LastRun == nil; time.Sleep(5 * time.Millisecond) {
				if time.Now().After(deadline) {
					t.Fatal("the sweep did not finish")
				}
			}
		},
	}
}

// M5, M7: every refresh puts mapped tags right at once, ends the person's waits, and
// changes nothing when the provider can't be reached.
func TestTagMapping_EveryRefreshSettles(t *testing.T) {
	for _, name := range []string{"apply", "refresh", "refresh all", "page opened", "sweep"} {
		t.Run(name, func(t *testing.T) {
			e := newTMEnv(t)
			ana := e.from(t, "Ana", "French")
			refresh := e.refreshes(t, ana)[name]
			e.save(t, "whole", "British", "british", "now")

			e.answer("Ana", map[string][]string{"nationality": {"British"}})
			refresh()
			e.wantTags(t, "the value arrived", ana, "british")

			e.save(t, "whole", "British", "uk", "refresh")
			e.wantTags(t, "repointed, waiting", ana, "british")
			if name != "apply" && name != "refresh" { // those two report the failure
				e.fake.EnrichErr = errors.New("unreachable")
				refresh()
				e.fake.EnrichErr = nil
				e.wantTags(t, "the provider was unreachable", ana, "british")
			}
			refresh()
			e.wantTags(t, "the refresh ended the wait", ana, "uk")

			e.answer("Ana", map[string][]string{"nationality": {"French"}})
			refresh()
			e.wantTags(t, "the value went", ana)
			if n := e.count(t, `SELECT COUNT(*) FROM person_mapped_tags`); n != 0 {
				t.Errorf("%d ledger rows left", n)
			}
		})
	}
}

// M5: a clear, a decision and a curation settle with the write, not at the next drain.
func TestTagMapping_OwnerEditsSettle(t *testing.T) {
	e := newTMEnv(t)
	ana := e.from(t, "Ana", "British")
	e.save(t, "whole", "British", "british", "now")
	base := "/people/" + itoa(ana)
	decide := func(value string) {
		e.ok(t, http.MethodPut, base+"/fields/nationality/decision", map[string]any{"source": "manual", "manual_value": value})
	}
	decide("Irish")
	e.wantTags(t, "corrected", ana)
	decide("British")
	e.wantTags(t, "corrected to a mapped value", ana, "british")
	decide("Irish")
	e.ok(t, http.MethodDelete, base+"/fields/nationality/decision", nil)
	e.wantTags(t, "correction withdrawn", ana, "british")
	e.ok(t, http.MethodDelete, base+"/enrich/provider-1", nil)
	e.wantTags(t, "provider cleared", ana)

	// Curation removes a value of a promoted list field.
	if err := e.repo.SetPromotion(context.Background(), "person", "skills", "Skills", "chips", "", 0); err != nil {
		t.Fatal(err)
	}
	e.enrich(t, "person", ana, "provider-1", map[string][]string{"skills": {"Juggling", "Fencing"}})
	for _, v := range []string{"Juggling", "Fencing"} {
		e.ok(t, http.MethodPut, "/admin/tag-mappings", map[string]any{
			"field_key": "skills", "match_kind": "whole", "value": v, "add": []string{v}, "existing": "now"})
	}
	e.wantTags(t, "each value of a list", ana, "fencing", "juggling")
	cur := map[string]any{"field": "skills", "value": "Juggling", "action": "suppress"}
	e.ok(t, http.MethodPost, base+"/curation", cur)
	e.wantTags(t, "one value removed", ana, "fencing")
	e.ok(t, http.MethodPost, base+"/curation/clear", cur)
	e.wantTags(t, "and put back", ana, "fencing", "juggling")
}

// M6: changes with no write to a person settle in the drain.
func TestTagMapping_DrainSettles(t *testing.T) {
	e := newTMEnv(t)
	ana := e.from(t, "Ana", "")
	e.enrich(t, "person", ana, "provider-1", map[string][]string{"citizenship": {"British"}})
	e.save(t, "whole", "British", "british", "now")
	e.wantTags(t, "under another key", ana)
	ctx := context.Background()

	if err := e.repo.SetClaim(ctx, "person", "provider-1", "citizenship", "nationality"); err != nil {
		t.Fatal(err)
	}
	e.drainPeople(t)
	e.wantTags(t, "key claimed", ana, "british")
	if _, err := e.repo.ClearClaim(ctx, "person", "provider-1", "citizenship"); err != nil {
		t.Fatal(err)
	}
	e.drainPeople(t)
	e.wantTags(t, "claim cleared", ana)

	// A promotion changes how a key is read: a web address isn't mapped, plain text is.
	e.ok(t, http.MethodPut, "/admin/tag-mappings", map[string]any{
		"field_key": "citizenship", "match_kind": "whole", "value": "British", "add": []string{"british"}, "existing": "now"})
	e.wantTags(t, "the key's own mapping", ana, "british")
	if err := e.repo.SetPromotion(ctx, "person", "citizenship", "Citizen of", "", "", 0); err != nil {
		t.Fatal(err)
	}
	e.reload(t)
	e.wantTags(t, "promoted", ana, "british")
	if _, err := e.db.Exec(`DELETE FROM entity_enrichment`); err != nil { // a write no path settles
		t.Fatal(err)
	}
	e.reload(t)
	e.wantTags(t, "value gone", ana)
}

// M7: matches that wait keep what they had through drains and unrelated edits, and get the
// tag when that field changes. Someone enriched later doesn't wait.
func TestTagMapping_WaitingMatches(t *testing.T) {
	e := newTMEnv(t)
	ana := e.from(t, "Ana", "British")
	if _, tagged := e.save(t, "whole", "British", "british", "refresh"); tagged != 0 {
		t.Errorf("changed = %d for matches that wait", tagged)
	}
	e.reload(t)
	<-e.h.DrainCompletenessInBackground(context.Background()) // what a boot runs
	base := "/people/" + itoa(ana)
	e.ok(t, http.MethodPut, base+"/fields/bio/decision", map[string]any{"source": "manual", "manual_value": "Born to act."})
	e.ok(t, http.MethodDelete, base+"/enrich/other-provider", nil)
	e.wantTags(t, "new mapping, waiting", ana)

	ben := e.from(t, "Ben", "")
	e.answer("Ben", map[string][]string{"nationality": {"British"}})
	e.ok(t, http.MethodPost, "/people/"+itoa(ben)+"/enrich", map[string]any{"provider": "provider-1", "external_id": "x"})
	e.wantTags(t, "enriched later", ben, "british")

	e.ok(t, http.MethodPut, base+"/fields/nationality/decision", map[string]any{"source": "manual", "manual_value": "British"})
	e.wantTags(t, "the field was edited", ana, "british")

	// A repointed mapping leaves the old tag until then, and a closer one that waits leaves
	// the less specific one's.
	e.save(t, "whole", "British", "uk", "refresh")
	e.reload(t)
	e.wantTags(t, "repointed, waiting", ana, "british")
	leo := e.from(t, "Leo", "Leeds, England, United Kingdom")
	e.save(t, "ending", uk, "briton", "now")
	england, _ := e.save(t, "ending", "England, "+uk, "english", "refresh")
	e.reload(t)
	e.wantTags(t, "outranked by one that waits", leo, "briton")
	// The less specific one still applies to him meanwhile, so repointing it moves him.
	_, raw := e.call(t, "s3cret", http.MethodPost, "/admin/tag-mappings/preview", e.change(t, "ending", uk, []string{"islander"}, []string{"briton"}))
	if !strings.Contains(raw, `"matches":1,"more_specific":0,"outranked":[],"people":1`) {
		t.Errorf("preview under one that waits = %s", raw)
	}
	if _, tagged := e.save(t, "ending", uk, "islander", "now"); tagged != 1 {
		t.Errorf("changed = %d, want the preview's 1", tagged)
	}
	e.wantTags(t, "repointed under one that waits", leo, "islander")
	// Deleting the waiting one changes nothing. Neither does saving a tag it already has: a
	// save settles only what it changes. Made again with "now", it takes him.
	e.delete(t, england)
	e.wantTags(t, "waiting mapping deleted", leo, "islander")
	england, _ = e.save(t, "ending", "England, "+uk, "english", "refresh")
	if _, changed := e.save(t, "ending", "England, "+uk, "english", "now"); changed != 0 {
		t.Errorf("a save that changes no tag changed %d people", changed)
	}
	e.wantTags(t, "saved unchanged", leo, "islander")
	e.delete(t, england)
	e.save(t, "ending", "England, "+uk, "english", "now")
	e.wantTags(t, "tagged after all", leo, "english")
}

// M8: the counts shown before a save or a delete are what it then does, with removals,
// closer mappings and people with no watchable video; and a preview writes nothing.
func TestTagMapping_PreviewsMatchTheOutcome(t *testing.T) {
	e := newTMEnv(t)
	e.from(t, "Ana", uk)
	ben := e.from(t, "Ben", "Leeds, England, "+uk)
	cat := e.from(t, "Cat", "Cardiff, Wales, "+uk)
	dee := e.from(t, "Dee", "Belfast, "+uk)
	e.from(t, "Eve", "Papua New Guinea")
	hid := e.from(t, "Hid", "Hull, "+uk)
	e.reload(t)
	if _, err := e.db.Exec(`UPDATE videos SET active = 0 WHERE file_path LIKE '%Hid%'`); err != nil {
		t.Fatal(err)
	}
	e.save(t, "ending", "Wales, "+uk, "welsh", "now")
	e.tag(t, ben, "british")
	e.save(t, "whole", "Belfast, "+uk, "british", "now")
	british := e.tagID(t, "british")
	e.untag(t, dee, british)
	e.delete(t, e.mappingID(t, "Belfast, "+uk))
	if _, err := e.repo.SetTagWritebackFromPeople(context.Background(), british, true); err != nil {
		t.Fatal(err)
	}

	state := func() string {
		var tables []string
		for _, q := range []string{`SELECT COUNT(*) FROM tags`, `SELECT COUNT(*) FROM tag_mappings`,
			`SELECT COUNT(*) FROM tag_mapping_tags`, `SELECT COUNT(*) FROM person_mapped_tags`} {
			tables = append(tables, fmt.Sprint(e.count(t, q)))
		}
		return strings.Join(append(tables, e.personTags(t)...), "|")
	}
	preview := func(kind, value string, add, remove []string) string {
		t.Helper()
		before := state()
		code, raw := e.call(t, "s3cret", http.MethodPost, "/admin/tag-mappings/preview", e.change(t, kind, value, add, remove))
		if code != http.StatusOK {
			t.Fatalf("preview: %d %s", code, raw)
		}
		if after := state(); after != before {
			t.Errorf("the preview wrote: %s, was %s", after, before)
		}
		return raw
	}
	want := fmt.Sprintf(`{"add":[{"sent":"British","id":%d,"name":"british","gain":2,"already":1,"removed":1,"near_miss":null}],`+
		`"matches":4,"more_specific":1,"outranked":[],"people":2,"remove":[]}`, british)
	if got := preview("ending", uk, []string{"British"}, nil); got != want {
		t.Errorf("preview = %s\nwant %s", got, want)
	}
	id, tagged := e.save(t, "ending", uk, "british", "now")
	if tagged != 2 {
		t.Errorf("changed = %d, want the preview's 2", tagged)
	}
	e.wantTags(t, "no watchable video", hid, "british")
	e.wantTags(t, "closer mapping", cat, "welsh")

	// Swapped, everyone gains the new tag, the removal's owner too, and the hand-added one
	// keeps the old.
	want = fmt.Sprintf(`{"add":[{"sent":"From the  Islands","id":null,"name":"from the islands","gain":4,"already":0,"removed":0,"near_miss":null}],`+
		`"matches":4,"more_specific":1,"outranked":[],"people":4,"remove":[{"id":%d,"name":"british","lose":2,"keep":1,"keep_reason":"manual"}]}`, british)
	if got := preview("ending", uk, []string{"From the  Islands"}, []string{"british"}); got != want {
		t.Errorf("repoint preview = %s\nwant %s", got, want)
	}
	if got := preview("whole", "Nobody", []string{"brit-ish"}, nil); !strings.Contains(got, fmt.Sprintf(`"near_miss":{"id":%d,"name":"british",`, british)) {
		t.Errorf("no near miss in %s", got)
	}

	losing := func(name string, lose, keep int, reason string) string {
		return fmt.Sprintf(`{"people":%d,"tags":[{"id":%d,"name":"%s","lose":%d,"keep":%d,"keep_reason":"%s"}]}`, lose, e.tagID(t, name), name, lose, keep, reason)
	}
	path := "/admin/tag-mappings/" + itoa(id)
	before := state()
	if _, raw := e.call(t, "s3cret", http.MethodGet, path+"/delete-preview", nil); raw != losing("british", 2, 1, "manual") {
		t.Errorf("delete preview = %s", raw)
	}
	if after := state(); after != before {
		t.Errorf("the delete preview wrote: %s, was %s", after, before)
	}
	e.save(t, "whole", uk, "british", "now")
	// Ana has it from the closer mapping now, so she is no longer this one's.
	if _, raw := e.call(t, "s3cret", http.MethodGet, path+"/delete-preview", nil); raw != losing("british", 1, 1, "manual") {
		t.Errorf("delete preview with a closer mapping = %s", raw)
	}
	if lost := e.delete(t, id); lost != 1 {
		t.Errorf("lost = %d, want the preview's 1", lost)
	}

	// Kept because a less specific mapping gives the same tag.
	closer, _ := e.save(t, "ending", "England, "+uk, "british", "now")
	e.save(t, "ending", uk, "british", "now")
	fay := e.from(t, "Fay", "York, England, "+uk)
	e.reload(t)
	e.wantTags(t, "new match", fay, "british")
	if _, raw := e.call(t, "s3cret", http.MethodGet, "/admin/tag-mappings/"+itoa(closer)+"/delete-preview", nil); raw != losing("british", 0, 2, "other") {
		t.Errorf("delete preview with another mapping = %s", raw)
	}
	none, _ := e.save(t, "whole", "Nobody", "nobody", "now")
	if _, raw := e.call(t, "s3cret", http.MethodGet, "/admin/tag-mappings/"+itoa(none)+"/delete-preview", nil); raw != losing("nobody", 0, 0, "") {
		t.Errorf("delete preview with no matches = %s", raw)
	}
}

func (e *tmEnv) mappingID(t *testing.T, value string) int64 {
	t.Helper()
	all, err := e.repo.TagMappings(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range all {
		if m.Value == value {
			return m.ID
		}
	}
	t.Fatalf("no mapping on %q", value)
	return 0
}

// M9: a tag's mappings live through its rename, merge and denial, and go with it.
func TestTagMapping_TagLifecycle(t *testing.T) {
	e := newTMEnv(t)
	ana := e.from(t, "Ana", "British")
	wes := e.from(t, "Wes", "Welsh")
	e.save(t, "whole", "British", "brit", "now")
	e.save(t, "whole", "Welsh", "brit", "refresh")
	brit := e.tagID(t, "brit")

	e.ok(t, http.MethodPost, "/tags/"+itoa(brit)+"/rename", map[string]any{"name": "british"})
	e.wantTags(t, "renamed", ana, "british")

	// Denied: nobody new, and nobody who has it loses it. A waiting match goes on waiting.
	deny := func() { e.ok(t, http.MethodPost, "/owner/tags/denylist", map[string]any{"term": "British"}) }
	lift := func() { e.ok(t, http.MethodDelete, "/owner/tags/denylist?term=British", nil) }
	deny()
	if _, raw := e.call(t, "s3cret", http.MethodGet, "/admin/tag-mappings", nil); strings.Count(raw, `"blocked":true`) != 2 {
		t.Errorf("the list doesn't mark both as blocked: %s", raw)
	}
	ben := e.from(t, "Ben", "British")
	e.answer("Wes", map[string][]string{"nationality": {"Welsh"}})
	e.ok(t, http.MethodPost, "/people/"+itoa(wes)+"/enrich", map[string]any{"provider": "provider-1", "external_id": "x"})
	e.reload(t)
	e.wantTags(t, "denied", ana, "british")
	e.wantTags(t, "denied, new match", ben)
	e.wantTags(t, "denied, waiting", wes)
	lift()
	e.wantTags(t, "denial lifted", ben, "british")
	e.wantTags(t, "denial lifted, waiting", wes)

	// Renamed away from a denied name: the same as lifting it.
	deny()
	cat := e.from(t, "Cat", "British")
	e.reload(t)
	e.wantTags(t, "denied again", cat)
	e.ok(t, http.MethodPost, "/tags/"+itoa(brit)+"/rename", map[string]any{"name": "from britain"})
	e.wantTags(t, "renamed to a free name", cat, "from britain")

	// Merged: the mappings point at the survivor, and applied matches move with the tag.
	ukTag := e.tag(t, e.person(t, "Una"), "uk")
	e.ok(t, http.MethodPost, "/tags/"+itoa(ukTag)+"/merge", map[string]any{"from_id": brit})
	e.wantTags(t, "merged", ana, "uk")
	e.wantTags(t, "merged, waiting", wes)
	if tag := e.ok(t, http.MethodGet, "/tags/"+itoa(ukTag), nil)["tag"].(map[string]any); tag["tag_mapping_count"] != 2.0 || tag["tag_mapping_only_count"] != 2.0 {
		t.Errorf("mapping counts = %v and %v, want 2 and 2", tag["tag_mapping_count"], tag["tag_mapping_only_count"])
	}

	// Deleted: its mappings go, and a less specific one takes over at once.
	leo := e.from(t, "Leo", "Leeds, "+uk)
	e.save(t, "ending", uk, "islander", "now")
	e.save(t, "whole", "Leeds, "+uk, "uk", "now")
	e.wantTags(t, "closer mapping", leo, "uk")
	e.save(t, "whole", "Welsh", "cymru", "refresh") // waits holding nothing; its tag stays
	e.ok(t, http.MethodDelete, "/tags/"+itoa(ukTag), nil)
	e.wantTags(t, "tag deleted", leo, "islander")
	e.wantTags(t, "tag deleted", ana)
	if n := e.count(t, `SELECT COUNT(*) FROM tag_mappings`); n != 2 {
		t.Errorf("%d mappings left, want the two to other tags", n)
	}
}

// M11: a mapped tag alone doesn't keep an unused person, one the owner added or removed
// does, and a mapping keeps its tag.
func TestTagMapping_Cleanup(t *testing.T) {
	e := newTMEnv(t)
	ctx := context.Background()
	mapped := e.from(t, "Ana", "British")
	manual := e.from(t, "Ben", "British")
	removed := e.from(t, "Cat", "British")
	id, _ := e.save(t, "whole", "British", "british", "now")
	british := e.tagID(t, "british")
	e.tag(t, manual, "british")
	e.untag(t, removed, british)
	if _, err := e.db.Exec(`DELETE FROM videos`); err != nil {
		t.Fatal(err)
	}
	old := func(table string) {
		if _, err := e.db.Exec(`UPDATE ` + table + ` SET orphaned_at = '2020-01-01T00:00:00Z'`); err != nil {
			t.Fatal(err)
		}
	}
	sweep := func() {
		if _, _, err := e.repo.SweepOrphans(ctx, 30); err != nil {
			t.Fatal(err)
		}
	}
	old("people")
	sweep()
	for id, want := range map[int64]bool{mapped: false, manual: true, removed: true} {
		if got := e.repo.PersonExists(ctx, id) == nil; got != want {
			t.Errorf("person %d kept = %v, want %v", id, got, want)
		}
	}

	e.untag(t, manual, british)
	old("tags")
	sweep()
	if _, err := e.repo.GetTag(ctx, british); err != nil {
		t.Errorf("a tag on nobody went while a mapping points at it: %v", err)
	}
	e.delete(t, id)
	old("tags")
	sweep()
	if _, err := e.repo.GetTag(ctx, british); !errors.Is(err, repo.ErrNotFound) {
		t.Errorf("a tag on nobody with no mapping: %v, want it gone", err)
	}
}

// M12: the routes' shapes and refusals, and nothing for a visitor.
func TestTagMapping_Routes(t *testing.T) {
	e := newTMEnv(t)
	ana := e.from(t, "Ana", "London, "+uk)
	e.enrich(t, "person", ana, "provider-1", map[string][]string{
		"bio": {"An actor."}, "birthdate": {"1980-02-03"}, "website": {"https://example.com"},
		"accent": {"Received"}, "homepage_2": {"https://example.com/2"}, "joined": {"2001-02-03"}, "debut": {"1999"}, "_secret": {"x"},
	})
	body := matchBody("ending", "united kingdom", "British")
	body["existing"] = "now"
	code, raw := e.call(t, "s3cret", http.MethodPut, "/admin/tag-mappings", body)
	id := e.mappingID(t, "united kingdom")
	british := e.tagID(t, "british")
	mapping := fmt.Sprintf(`{"field_key":"nationality","match_kind":"ending","value":"united kingdom","id":%d,"label":"Nationality",`+
		`"tags":[{"id":%d,"name":"british","blocked":false,"tagged":1}],"tagged":1}`, id, british)
	if want := `{"changed":1,"mapping":` + mapping + `}`; code != http.StatusOK || raw != want {
		t.Errorf("PUT = %d %s\nwant %s", code, raw, want)
	}
	// The same match changes the mapping rather than making another.
	if again, _ := e.save(t, "ending", uk, "british", "now"); again != id {
		t.Errorf("saving the same match made mapping %d beside %d", again, id)
	}
	e.save(t, "whole", "Nobody", "nobody", "now")
	e.save(t, "whole", "Danish", "danish", "now")
	var list []struct {
		Value  string
		Tagged int
	}
	_, raw = e.call(t, "s3cret", http.MethodGet, "/admin/tag-mappings", nil)
	if err := json.Unmarshal([]byte(raw), &list); err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(list); got != "[{Danish 0} {Nobody 0} {United Kingdom 1}]" {
		t.Errorf("list = %s", got)
	}

	page := e.ok(t, http.MethodGet, "/people/"+itoa(ana), nil)
	got := map[string]any{}
	for _, f := range page["tag_mapping_fields"].([]any) {
		f := f.(map[string]any)
		got[f["field_key"].(string)] = f["values"]
	}
	var keys []string
	for k := range got {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	if want := []string{"accent", "debut", "nationality"}; !slices.Equal(keys, want) {
		t.Errorf("fields offered = %v, want %v", keys, want)
	}
	raws, _ := json.Marshal(got["nationality"])
	mapping = strings.Replace(mapping, "united kingdom", uk, 1)
	var want, have any
	wantRaw := fmt.Sprintf(`[{"value":"London, United Kingdom","in_force":%d,"options":[
		{"match_kind":"whole","value":"London, United Kingdom","mapping":null},
		{"match_kind":"ending","value":"United Kingdom","mapping":%s}]}]`, id, mapping)
	if err := json.Unmarshal([]byte(wantRaw), &want); err != nil {
		t.Fatal(err)
	}
	_ = json.Unmarshal(raws, &have)
	if !reflect.DeepEqual(have, want) {
		t.Errorf("nationality = %s\nwant %s", raws, wantRaw)
	}
	tags, _ := json.Marshal(page["person"].(map[string]any)["tags"])
	if !strings.Contains(string(tags), `"mapped_from":[{"label":"Nationality","value":"United Kingdom"}]`) {
		t.Errorf("no mapped_from in %s", tags)
	}
	if strings.Contains(string(tags), `"source"`) {
		t.Errorf("a tag only a mapping gives has a source: %s", tags)
	}
	// Once the owner adds it too, both reasons show. A tag only the owner gave has neither.
	e.tag(t, ana, "british")
	e.tag(t, ana, "by hand")
	_, raw = e.call(t, "s3cret", http.MethodGet, "/people/"+itoa(ana), nil)
	if n := strings.Count(raw, `"source":"manual","always":false,"saved_from_people":false,"mapped_from":[`); n != 1 || strings.Count(raw, `"mapped_from"`) != 1 {
		t.Errorf("%d tags with both reasons, want british alone: %s", n, raw)
	}
	var tagList struct {
		Person struct{ Tags []map[string]any }
	}
	if err := json.Unmarshal([]byte(raw), &tagList); err != nil {
		t.Fatal(err)
	}
	for _, tag := range tagList.Person.Tags {
		if _, has := tag["source"]; has != (tag["name"] == "british") {
			t.Errorf("source on the wrong tag: %v", tag)
		}
	}
	// near_miss is what the tag page's own check returns, counts included.
	plain := e.tagID(t, "by hand")
	_, onPage := e.call(t, "s3cret", http.MethodGet, "/tags/"+itoa(plain)+"/near-miss?name=brit-ish", nil)
	_, inPreview := e.call(t, "s3cret", http.MethodPost, "/admin/tag-mappings/preview", matchBody("whole", "Danish", "brit-ish"))
	if ref := strings.Trim(onPage, "{}"); !strings.Contains(ref, `"people_count":1`) || !strings.Contains(inPreview, ref) {
		t.Errorf("near_miss in the preview = %s\nwant %s", inPreview, onPage)
	}

	put := func(change map[string]any) map[string]any {
		b := matchBody("whole", "British", "british")
		b["existing"] = "now"
		for k, v := range change {
			b[k] = v
		}
		return b
	}
	if _, err := e.repo.DenyTag(context.Background(), "gnome"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.repo.CreateCategory(context.Background(), "mood"); err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct {
		change map[string]any
		code   int
	}{
		"blank tag":       {map[string]any{"add": []string{"british", " "}}, http.StatusBadRequest},
		"no tag":          {map[string]any{"value": "Swiss", "add": nil}, http.StatusUnprocessableEntity},
		"no value":        {map[string]any{"value": " "}, http.StatusBadRequest},
		"empty ending":    {map[string]any{"match_kind": "ending", "value": " , "}, http.StatusBadRequest},
		"kind":            {map[string]any{"match_kind": "start"}, http.StatusBadRequest},
		"existing":        {map[string]any{"existing": ""}, http.StatusBadRequest},
		"long text":       {map[string]any{"field_key": "bio"}, http.StatusUnprocessableEntity},
		"date":            {map[string]any{"field_key": "birthdate"}, http.StatusUnprocessableEntity},
		"link":            {map[string]any{"field_key": "website"}, http.StatusUnprocessableEntity},
		"calculated":      {map[string]any{"field_key": "age"}, http.StatusUnprocessableEntity},
		"name":            {map[string]any{"field_key": "name"}, http.StatusUnprocessableEntity},
		"internal":        {map[string]any{"field_key": "_secret"}, http.StatusUnprocessableEntity},
		"names a studio":  {map[string]any{"field_key": "studio"}, http.StatusUnprocessableEntity},
		"no field at all": {map[string]any{"field_key": ""}, http.StatusBadRequest},
	} {
		if code, raw := e.call(t, "s3cret", http.MethodPut, "/admin/tag-mappings", put(c.change)); code != c.code || !strings.Contains(raw, `"error"`) {
			t.Errorf("%s: %d %s, want %d", name, code, raw, c.code)
		}
	}

	// A refused name is named, by a preview too, and nothing of the save is kept.
	tagsBefore := e.count(t, `SELECT COUNT(*) FROM tags`)
	for name, want := range map[string]int{"Gnome": http.StatusUnprocessableEntity, strings.Repeat("x", 500): http.StatusBadRequest, "mood": http.StatusConflict} {
		b := put(map[string]any{"value": "Swiss", "add": []string{"brand new", name}})
		for _, c := range []struct{ method, path string }{{http.MethodPut, "/admin/tag-mappings"}, {http.MethodPost, "/admin/tag-mappings/preview"}} {
			if code, raw := e.call(t, "s3cret", c.method, c.path, b); code != want || !strings.Contains(raw, `"error"`) || !strings.Contains(raw, `"tag_name":"`+name+`"`) {
				t.Errorf("%s %.10s: %d %s, want %d and the name", c.method, name, code, raw, want)
			}
		}
	}
	if n := e.count(t, `SELECT COUNT(*) FROM tags`); n != tagsBefore {
		t.Errorf("refused saves left %d tags behind", n-tagsBefore)
	}
	if n := e.count(t, `SELECT COUNT(*) FROM tag_mappings WHERE value = 'Swiss'`); n != 0 {
		t.Error("a refused save made a mapping")
	}

	path := "/admin/tag-mappings/" + itoa(id)
	for _, c := range []struct{ method, path string }{
		{http.MethodGet, "/admin/tag-mappings"}, {http.MethodPut, "/admin/tag-mappings"}, {http.MethodPost, "/admin/tag-mappings/preview"},
		{http.MethodGet, path + "/delete-preview"}, {http.MethodDelete, path},
	} {
		if code, _ := e.call(t, "", c.method, c.path, put(nil)); code != http.StatusUnauthorized {
			t.Errorf("visitor %s %s = %d, want 401", c.method, c.path, code)
		}
	}
	for _, p := range []string{"/people/" + itoa(ana), "/tags/" + itoa(british)} {
		code, raw := e.call(t, "", http.MethodGet, p, nil)
		if code != http.StatusOK || strings.Contains(raw, "mapp") {
			t.Errorf("visitor %s = %d %s", p, code, raw)
		}
		var person struct {
			Person struct{ Tags []map[string]any }
		}
		if err := json.Unmarshal([]byte(raw), &person); err != nil {
			t.Fatal(err)
		}
		for _, tag := range person.Person.Tags {
			if _, has := tag["source"]; has {
				t.Errorf("a visitor sees where a tag came from: %v", tag)
			}
		}
	}
	if raw, _ := json.Marshal(e.ok(t, http.MethodGet, "/tags/"+itoa(e.tag(t, ana, "plain")), nil)); strings.Contains(string(raw), "tag_mapping_count") {
		t.Errorf("a count of no mappings was sent: %s", raw)
	}

	e.delete(t, id)
	for _, c := range []struct{ method, path string }{{http.MethodGet, path + "/delete-preview"}, {http.MethodDelete, path}} {
		if code, _ := e.call(t, "s3cret", c.method, c.path, nil); code != http.StatusNotFound {
			t.Errorf("%s %s once gone = %d, want 404", c.method, c.path, code)
		}
	}
}

// M13: search, counts and what is saved to files treat a mapped tag as any other.
func TestTagMapping_ActsAsAnyTag(t *testing.T) {
	e := newTMEnv(t)
	ctx := context.Background()
	ana := e.from(t, "Ana", "British")
	ben := e.from(t, "Ben", "")
	e.tag(t, ben, "british")
	id, _ := e.save(t, "whole", "British", "british", "now")
	british := e.tagID(t, "british")
	if _, err := e.repo.SetTagWritebackFromPeople(ctx, british, true); err != nil {
		t.Fatal(err)
	}
	var video int64
	if err := e.db.QueryRow(`SELECT video_id FROM video_people WHERE person_id = ?`, ana).Scan(&video); err != nil {
		t.Fatal(err)
	}
	check := func(when string, people int, saved int) {
		t.Helper()
		out := e.ok(t, http.MethodGet, "/tags/"+itoa(british), nil)
		if n := len(out["people"].([]any)); n != people {
			t.Errorf("%s: the tag page lists %d people, want %d", when, n, people)
		}
		if n := len(e.ids(t, `person:(tag:british)`, "s3cret")); n != people {
			t.Errorf("%s: search finds %d videos, want %d", when, n, people)
		}
		tags, err := e.repo.SavedPersonTags(ctx, video)
		if err != nil || len(tags) != saved {
			t.Errorf("%s: %d tags to save to the file (%v), want %d", when, len(tags), err, saved)
		}
	}
	check("mapped, suggested", 2, 0)
	if _, err := e.repo.SetPersonTagAlways(ctx, ana, british, true); err != nil {
		t.Fatal(err)
	}
	check("mapped, always", 2, 1)
	e.delete(t, id)
	check("mapping deleted", 1, 0)
}

// M13: a mapped tag saved to a file for its actor comes out of the file with the mapping,
// and never becomes the video's own.
func TestTagMapping_LeavesTheFileWithTheMapping(t *testing.T) {
	l := newPersonTagLib(t)
	const path = "/m/a.mkv"
	vid := l.video(path, "drama")
	ana := l.actor("Ana", vid)
	if err := l.r.UpsertEnrichment(context.Background(), "person", ana, "provider-1", "x", map[string][]string{"nationality": {"British"}}); err != nil {
		t.Fatal(err)
	}
	body := matchBody("whole", "British", "british")
	body["existing"] = "now"
	id := l.req(http.MethodPut, "/admin/tag-mappings", ptToken, body, http.StatusOK)["mapping"].(map[string]any)["id"].(float64)
	l.saveFromActors("british", true)
	l.write(vid)
	l.wantFile(path, "drama") // a mapped tag starts as Suggested (F102 P0-1)
	l.setAlways(ana, "british", true)
	l.write(vid)
	l.wantFile(path, "drama", "british")
	l.wantOwn(vid, "drama")

	l.req(http.MethodDelete, "/admin/tag-mappings/"+itoa(int64(id)), ptToken, nil, http.StatusOK)
	l.write(vid)
	l.wantFile(path, "drama")
	l.wantOwn(vid, "drama")
}
