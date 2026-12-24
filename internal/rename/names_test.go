package rename

import (
	"reflect"
	"testing"
)

// A refusal names the value to fix, not one that only reads back wrong because of it.
func TestNameFileNamesTheCause(t *testing.T) {
	for _, tc := range []struct {
		template string
		values   Values
		reason   string
		token    string
		cause    []string
	}{
		{"{title} - {studio}", Values{TokTitle: {"Ada - Redux"}, TokStudio: {"Acme"}}, ReasonWontReadBack, TokTitle, []string{"Ada - Redux"}},
		{"[{studio}] {title}", Values{TokTitle: {"Cy"}, TokStudio: {"Acme] X"}}, ReasonWontReadBack, TokStudio, []string{"Acme] X"}},
		{"{title} ({people})", Values{TokTitle: {"Cy"}, TokPeople: {"Bob", "Ada; Jr"}}, ReasonWontReadBack, TokPeople, []string{"Ada, Jr"}},
		{"{studio}.{title}", Values{TokTitle: {"Cy"}, TokStudio: {"CON"}}, ReasonBadName, TokStudio, []string{"CON"}},
		{"[{studio}] {title}", Values{TokTitle: {"Cy"}}, ReasonNoTemplate, "", nil},
	} {
		list, errs := ParseList([]string{tc.template}, nil)
		if list == nil {
			t.Fatal(errs)
		}
		got, err := NameFile(list, "", nil, "junk.mkv", func(string) (Values, error) { return tc.values, nil })
		if err != nil {
			t.Fatal(err)
		}
		if got.Reason != tc.reason || got.Token != tc.token || !reflect.DeepEqual(got.Cause, tc.cause) {
			t.Errorf("%s %v = %s %s %q, want %s %s %q", tc.template, tc.values, got.Reason, got.Token, got.Cause, tc.reason, tc.token, tc.cause)
		}
	}
}
