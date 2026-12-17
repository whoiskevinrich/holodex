package enrich

import (
	"regexp"
	"strings"
)

var (
	digitsRe    = regexp.MustCompile(`^\d+$`)
	imdbTitleRe = regexp.MustCompile(`^(?i:tt|nm)\d+$`) // an IMDb title or name id
	digitSlugRe = regexp.MustCompile(`^(\d+)-`)
)

// ParseIDQuery reads owner-typed picker text as one provider ID (F96 P0-1), returning
// the namespace-qualified id. namespaces is the provider's /describe.id_namespaces in
// its order — a bare number is the FIRST one's (RD2); templates is namespace → URL
// template (one "{id}") for the entity kind being matched. ok is false for anything
// else, which the caller searches as words.
func ParseIDQuery(q string, namespaces []string, templates map[string]string) (string, bool) {
	q = strings.TrimSpace(q)
	if q == "" || strings.ContainsAny(q, " \t\r\n") || len(namespaces) == 0 {
		return "", false
	}
	declared := make(map[string]bool, len(namespaces))
	for _, ns := range namespaces {
		declared[strings.ToLower(strings.TrimSpace(ns))] = true
	}
	switch {
	case digitsRe.MatchString(q):
		return strings.ToLower(strings.TrimSpace(namespaces[0])) + ":" + q, true
	case imdbTitleRe.MatchString(q):
		if declared["imdb"] {
			return "imdb:" + strings.ToLower(q), true
		}
		return "", false
	}
	if id, ok := idFromLink(q, templates); ok {
		return id, true
	}
	if i := strings.IndexByte(q, ':'); i > 0 && i < len(q)-1 {
		if ns, val := strings.ToLower(q[:i]), q[i+1:]; declared[ns] {
			if ns == "imdb" && imdbTitleRe.MatchString(val) {
				val = strings.ToLower(val) // same form as a bare tt id
			}
			return ns + ":" + val, true
		}
	}
	return "", false
}

// idFromLink matches an http(s) link against each namespace's page template, ignoring
// scheme, a leading "www." and letter case before the {id}. The id is the segment at
// {id}, cut at the next '/', '?' or '#'; "603-the-matrix" keeps only "603".
func idFromLink(q string, templates map[string]string) (string, bool) {
	link, ok := linkBody(q)
	if !ok {
		return "", false
	}
	for ns, tmpl := range templates {
		body, ok := linkBody(tmpl)
		if !ok {
			continue
		}
		prefix, _, found := strings.Cut(body, "{id}")
		if !found || prefix == "" || len(link) < len(prefix) || !strings.EqualFold(link[:len(prefix)], prefix) {
			continue
		}
		seg := link[len(prefix):]
		if i := strings.IndexAny(seg, "/?#"); i >= 0 {
			seg = seg[:i]
		}
		if m := digitSlugRe.FindStringSubmatch(seg); m != nil {
			seg = m[1]
		}
		if seg == "" {
			continue
		}
		return strings.ToLower(ns) + ":" + seg, true
	}
	return "", false
}

// linkBody strips an http(s) scheme and a leading "www.", reporting whether s was a link.
func linkBody(s string) (string, bool) {
	lower := strings.ToLower(s)
	var rest string
	switch {
	case strings.HasPrefix(lower, "https://"):
		rest = s[len("https://"):]
	case strings.HasPrefix(lower, "http://"):
		rest = s[len("http://"):]
	default:
		return "", false
	}
	if strings.HasPrefix(strings.ToLower(rest), "www.") {
		rest = rest[len("www."):]
	}
	return rest, true
}
