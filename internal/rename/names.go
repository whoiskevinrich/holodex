package rename

import (
	"errors"
	"path/filepath"
	"slices"
	"strings"

	"holodex/internal/extract"
)

// Reasons NameFile gives beside the plan's own.
const (
	ReasonPlaceholderTitle = "placeholder-title"
	ReasonOtherValues      = "has-other-values"
)

// placeholderTitle is a title tag a tagging tool writes when it knows none.
const placeholderTitle = "unknown"

// FileName is the answer for one file outside the library (P0-16).
type FileName struct {
	Reason  string
	Name    string // the built name, also on a refusal that built one
	BadName string // the bad-name chip, when Reason is bad-name
	// Token and Cause are the token and the values that caused a refusal.
	Token  string
	Cause  []string
	Parsed map[string][]string // what a name reads as, on a refusal about reading it
	// TitleFromName reports that the file has no title tag, so its name was the title.
	TitleFromName bool
}

// NameFile names a file that has no video row, from its tags alone (P0-16). values resolves the
// file's token values; its argument is the title a file with no title tag takes, "" for none. An
// edition or part the tags lack is taken from the marker in the current name, so a rename never
// loses it.
// Clashes with other files are the caller's: this never looks at a folder.
func NameFile(list []*Template, delimiter string, chars Characters, current string, values func(untitled string) (Values, error)) (FileName, error) {
	untagged, markers := extract.LiftMarkers(stem(current))
	tagged := values
	values = func(untitled string) (Values, error) {
		v, err := tagged(untitled)
		for _, t := range []string{TokEdition, TokPart} {
			if m := markers[t]; err == nil && m != "" && firstValue(v[t]) == "" {
				v[t] = []string{m}
			}
		}
		return v, err
	}

	v, err := values("")
	if err != nil {
		return FileName{}, err
	}
	var out FileName
	if t := firstValue(v[TokTitle]); t == "" {
		if v, err = values(untagged); err != nil {
			return FileName{}, err
		}
		out.TitleFromName = firstValue(v[TokTitle]) != ""
	} else if strings.EqualFold(t, placeholderTitle) {
		out.Reason, out.Token, out.Cause = ReasonPlaceholderTitle, TokTitle, []string{t}
		return out, nil
	}

	ext := filepath.Ext(current)
	n, buildErr := Build(list, v, delimiter, chars, ext)
	out.Name = n.Name
	if n.Name == current {
		out.Reason = ReasonAlreadyNamed
		return out, nil
	}
	if out.TitleFromName {
		parsed, _, ok := ReadBack(list, untagged, delimiter)
		if title := firstValue(parsed[TokTitle]); ok && title != "" {
			pv, err := values(title)
			if err != nil {
				return FileName{}, err
			}
			if pn, err := Build(list, pv, delimiter, chars, ext); err == nil && pn.Name == current {
				out.Reason, out.Name = ReasonAlreadyNamed, current
				return out, nil
			}
		}
		// Adding values to a name that already holds some would repeat or contradict them. A marker
		// doesn't count: it is already lifted out of the title.
		if tok := firstOtherToken(parsed); ok && tok != "" && firstOtherToken(n.Written) != "" {
			out.Reason, out.Name = ReasonOtherValues, ""
			out.Token, out.Cause, out.Parsed = tok, parsed[tok], parsed
			return out, nil
		}
	}

	var rb *ReadBackError
	switch {
	case buildErr == nil:
		out.Reason = ReasonWillRename
	case errors.Is(buildErr, ErrNoTemplate):
		out.Reason = ReasonNoTemplate
	case errors.As(buildErr, &rb):
		out.Reason, out.Parsed = ReasonWontReadBack, rb.Parsed
		out.Token, out.Cause = readBackCause(n.Written, rb.Parsed)
	default:
		out.Reason, out.BadName = ReasonBadName, BadNameCode(buildErr)
		out.Token, out.Cause = badNameCause(n, buildErr)
	}
	return out, nil
}

func firstValue(vals []string) string {
	if len(vals) == 0 {
		return ""
	}
	return strings.TrimSpace(vals[0])
}

// tokenOrder lists a name's tokens, the title first and identity tokens last, so that the token a
// refusal names never depends on map order.
func tokenOrder(values map[string][]string) []string {
	var out, rest []string
	for _, t := range []string{TokTitle, TokStudio, TokPeople, TokYear, TokPart, TokEdition, TokFilm} {
		if len(values[t]) > 0 {
			out = append(out, t)
		}
	}
	for t, vals := range values {
		if len(vals) > 0 && !slices.Contains(out, t) {
			rest = append(rest, t)
		}
	}
	slices.Sort(rest)
	return append(out, rest...)
}

func firstOtherToken(values map[string][]string) string {
	for _, t := range tokenOrder(values) {
		if t != TokTitle {
			return t
		}
	}
	return ""
}

// readBackCause picks the written value that broke the read-back. The one that reads back cut short
// holds the template's own text; the others only differ because of it.
func readBackCause(written, parsed map[string][]string) (string, []string) {
	token, cause := "", []string(nil)
	for _, t := range tokenOrder(written) {
		var lost []string
		for _, w := range written[t] {
			if !slices.Contains(parsed[t], w) {
				lost = append(lost, w)
			}
		}
		if len(lost) == 0 {
			continue
		}
		for _, p := range parsed[t] {
			for _, w := range lost {
				if p != "" && strings.Contains(w, p) {
					return t, []string{w}
				}
			}
		}
		if token == "" {
			token, cause = t, lost
		}
	}
	return token, cause
}

// badNameCause picks the value behind a name no file may have: the longest for a name that is too
// long, else the one the name starts with, which decides whether Windows reserves it.
func badNameCause(n Name, err error) (string, []string) {
	token, size := "", -1
	for _, t := range tokenOrder(n.Written) {
		if errors.Is(err, ErrTooLong) {
			if l := len(strings.Join(n.Written[t], "")); l > size {
				token, size = t, l
			}
		} else if token == "" || strings.HasPrefix(n.Name, n.Written[t][0]) {
			token = t
		}
	}
	return token, n.Written[token]
}
