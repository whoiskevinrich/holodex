package api

import (
	"encoding/json"
	"maps"
	"reflect"
	"slices"
	"testing"

	"holodex/internal/resolver"
)

// SEC-21: with every key set, a visitor keeps exactly the listed ones. A key added to a
// resolved field fails here until someone decides who may read it.
func TestRedactResolvedForVisitor_KeepsOnlyListedKeys(t *testing.T) {
	yes, at := true, 1.5
	full := func() []resolver.ResolvedField {
		return []resolver.ResolvedField{{
			Canonical: "title", Label: "Title", Display: "url", Values: []string{"a"},
			Items: []resolver.ResolvedValue{{Value: "a", Sources: []string{"file"}, Manual: true, NoWrite: true, OnFile: &yes}},
			Multi: true, WinningSource: "file:title", AutoRegistered: true, EntityKind: "person", Promoted: true,
			Computed: true, DerivedFrom: []string{"Born"}, Decision: &resolver.FieldDecision{Source: "manual"}, InSync: &yes,
			Candidates: []resolver.FieldCandidate{{Source: "file", Value: "b", FrameAt: &at}}, ReadbackGap: &resolver.ReadbackGapHint{},
			ToDecide: true, WriteTarget: "TITLE", FileOnly: []string{"c"}, Removed: []resolver.RemovedValue{{Value: "d"}},
			Filterable: []string{"a"},
		}}
	}
	for _, v := range []any{full()[0], full()[0].Items[0]} {
		for i, rv := 0, reflect.ValueOf(v); i < rv.NumField(); i++ {
			if rv.Field(i).IsZero() {
				t.Errorf("%s.%s is new: set it above, and list it below only if a visitor's page draws it", rv.Type().Name(), rv.Type().Field(i).Name)
			}
		}
	}
	keys := func(f resolver.ResolvedField) (field, item []string) {
		b, _ := json.Marshal(f)
		var m map[string]any
		_ = json.Unmarshal(b, &m)
		return slices.Sorted(maps.Keys(m)), slices.Sorted(maps.Keys(m["items"].([]any)[0].(map[string]any)))
	}

	visitor := full()
	redactResolvedForVisitor(visitor, false)
	field, item := keys(visitor[0])
	if want := []string{"auto_registered", "canonical", "computed", "derived_from", "display", "entity_kind", "filterable", "items", "label", "multi", "values", "winning_source"}; !slices.Equal(field, want) {
		t.Errorf("a visitor's field has %v, want %v", field, want)
	}
	if want := []string{"manual", "no_write", "sources", "value"}; !slices.Equal(item, want) {
		t.Errorf("a visitor's value has %v, want %v", item, want)
	}

	owner := full()
	redactResolvedForVisitor(owner, true)
	if !reflect.DeepEqual(owner, full()) {
		t.Errorf("the owner's field changed: %+v", owner[0])
	}
}
