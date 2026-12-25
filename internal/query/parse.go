package query

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"holodex/internal/metadata"
)

type tokKind int

const (
	tokEOF tokKind = iota
	tokLParen
	tokRParen
	tokMinus // a `-` glued to the term or group after it
	tokOr
	tokAnd
	tokNot
	tokTerm // a word, a quoted phrase, or field:value
)

type token struct {
	kind     tokKind
	text     string // the term's source text
	pos, end int
}

// Parse parses src into a Query. The caps are checked first and during the parse, so
// an input past one is refused before any lookup (security-perimeter.md). Errors are
// *Error with source offsets. Entity names are not resolved here — see Canonicalize.
//
// Parse knows the built-in fields only. ParseWith adds the mapped ones.
//
// Grammar, loosest first: or := and (OR and)* ; and := unary ([AND] unary)* ;
// unary := (- | NOT) unary | primary ; primary := ( or ) | term. Adjacency is AND.
// OR, AND and NOT are keywords only in upper case; a lowercase `or` is a word.
func Parse(src string) (*Query, error) { return parse(src, parser{}) }

// ParseWith is Parse with the owner's queryable mapped fields (F89 P0-6).
func ParseWith(src string, fields Fields) (*Query, error) { return parse(src, parser{fields: fields}) }

// ParseStored reads a definition already saved. A condition on a field the catalogue
// doesn't have is kept as KindGone rather than refused, so a field later removed from the
// mapping is a stale ref naming it, and a merge can rewrite the definition around it. Its
// length cap is MaxStoredBytes.
func ParseStored(src string, fields Fields) (*Query, error) {
	return parse(src, parser{fields: fields, stored: true})
}

// ParsePeople reads the People list's query (P0-16): the inside of a `person:( … )` bracket,
// `tag` conditions only. Every condition is the owner's (RD13), so CheckOwner refuses a
// visitor and each chip draws the key.
func ParsePeople(src string) (*Query, error) {
	return parse(src, parser{inPerson: true, peopleList: true})
}

// parse runs p, which carries the entry point's settings, over src.
func parse(src string, p parser) (*Query, error) {
	limit := MaxBytes
	if p.stored {
		limit = MaxStoredBytes
	}
	if len(src) > limit {
		return nil, newError(src, CodeTooLong, fmt.Sprintf("This query is too long to run (over %d characters). Try splitting it.", limit), limit, len(src))
	}
	if strings.TrimSpace(src) == "" {
		return nil, newError(src, CodeEmpty, "The query is empty.", 0, len(src))
	}
	toks, err := lex(src)
	if err != nil {
		return nil, err
	}
	p.src, p.toks = src, toks
	root, err := p.parseOr(0)
	if err != nil {
		return nil, err
	}
	if t := p.peek(); t.kind != tokEOF {
		if t.kind == tokRParen {
			return nil, newError(src, CodeSyntax, "This query has a bracket that was never opened.", t.pos, t.end)
		}
		return nil, newError(src, CodeSyntax, "Unexpected "+t.text+".", t.pos, t.end)
	}
	return &Query{Root: root, src: src}, nil
}

func lex(src string) ([]token, error) {
	var toks []token
	i := 0
	for i < len(src) {
		c := src[i]
		switch {
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			i++
		case c == '(':
			toks = append(toks, token{kind: tokLParen, text: "(", pos: i, end: i + 1})
			i++
		case c == ')':
			toks = append(toks, token{kind: tokRParen, text: ")", pos: i, end: i + 1})
			i++
		case c == '-' && i+1 < len(src) && !isSpace(src[i+1]) && src[i+1] != ')':
			toks = append(toks, token{kind: tokMinus, text: "-", pos: i, end: i + 1})
			i++
		default:
			start := i
			for i < len(src) && !isSpace(src[i]) && src[i] != '(' && src[i] != ')' {
				if src[i] == '"' {
					close := strings.IndexByte(src[i+1:], '"')
					if close < 0 {
						return nil, newError(src, CodeSyntax, "This quote is never closed.", i, len(src))
					}
					i += close + 2
					continue
				}
				i++
			}
			text := src[start:i]
			kind := tokTerm
			switch text {
			case "OR":
				kind = tokOr
			case "AND":
				kind = tokAnd
			case "NOT":
				kind = tokNot
			}
			toks = append(toks, token{kind: kind, text: text, pos: start, end: i})
		}
	}
	return append(toks, token{kind: tokEOF, pos: len(src), end: len(src)}), nil
}

func isSpace(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\r' }

type parser struct {
	src    string
	toks   []token
	i      int
	conds  int
	fields Fields
	stored bool
	// inPerson: inside `person:( … )`, where a term names a Person field.
	inPerson bool
	// peopleList: the whole query is about a listed person, and takes `tag` alone (P0-16).
	peopleList bool
}

func (p *parser) peek() token { return p.toks[p.i] }
func (p *parser) next() token { t := p.toks[p.i]; p.i++; return t }

func (p *parser) parseOr(depth int) (Node, error) {
	first, err := p.parseAnd(depth)
	if err != nil {
		return nil, err
	}
	items := []Node{first}
	for p.peek().kind == tokOr {
		p.next()
		n, err := p.parseAnd(depth)
		if err != nil {
			return nil, err
		}
		items = append(items, n)
	}
	return join(items, false), nil
}

func (p *parser) parseAnd(depth int) (Node, error) {
	var items []Node
	for {
		t := p.peek()
		switch t.kind {
		case tokEOF, tokRParen, tokOr:
			if len(items) == 0 {
				return nil, p.missingOperand(t)
			}
			return join(items, true), nil
		case tokAnd:
			if len(items) == 0 {
				return nil, newError(p.src, CodeSyntax, "AND needs something before it.", t.pos, t.end)
			}
			p.next()
			if k := p.peek().kind; k == tokEOF || k == tokRParen || k == tokOr {
				return nil, p.missingOperand(p.peek())
			}
			continue
		}
		n, err := p.parseUnary(depth)
		if err != nil {
			return nil, err
		}
		items = append(items, n)
	}
}

func (p *parser) missingOperand(t token) error {
	switch t.kind {
	case tokOr:
		return newError(p.src, CodeSyntax, "OR needs something on both sides.", t.pos, t.end)
	case tokRParen:
		return newError(p.src, CodeSyntax, "These parentheses are empty.", t.pos, t.end)
	}
	if p.i > 0 {
		prev := p.toks[p.i-1]
		return newError(p.src, CodeSyntax, prev.text+" needs something after it.", prev.pos, prev.end)
	}
	return newError(p.src, CodeEmpty, "The query is empty.", 0, len(p.src))
}

func (p *parser) parseUnary(depth int) (Node, error) {
	t := p.peek()
	switch t.kind {
	case tokMinus, tokNot:
		if depth+1 > MaxDepth {
			return nil, p.tooDeep(t)
		}
		p.next()
		if k := p.peek().kind; k == tokEOF || k == tokRParen || k == tokOr || k == tokAnd {
			return nil, newError(p.src, CodeSyntax, t.text+" needs something after it.", t.pos, t.end)
		}
		x, err := p.parseUnary(depth + 1)
		if err != nil {
			return nil, err
		}
		// watched and unwatched are each other's negation (handoff), so there's one spelling.
		if c, ok := x.(*Cond); ok && c.Field == FieldWatched {
			c.Value = map[string]string{WatchedYes: WatchedNo, WatchedNo: WatchedYes}[c.Value]
			return c, nil
		}
		return &Not{X: x}, nil
	case tokLParen:
		if depth+1 > MaxDepth {
			return nil, p.tooDeep(t)
		}
		p.next()
		n, err := p.parseOr(depth + 1)
		if err != nil {
			return nil, err
		}
		if p.peek().kind != tokRParen {
			return nil, newError(p.src, CodeSyntax, "This query has an unclosed bracket.", t.pos, t.end)
		}
		p.next()
		return n, nil
	case tokTerm:
		if open := p.toks[p.i+1]; !p.peopleList && open.kind == tokLParen && open.pos == t.end && strings.EqualFold(t.text, FieldPerson+":") {
			return p.personBracket(t, open, depth)
		}
		p.next()
		p.conds++
		if p.conds > MaxConditions {
			return nil, newError(p.src, CodeTooMany, fmt.Sprintf("This query is too long to run (over %d conditions). Try splitting it.", MaxConditions), t.pos, len(p.src))
		}
		return p.term(t)
	}
	return nil, p.missingOperand(t)
}

// personBracket parses `person:( … )` (P0-11), whose `person:` term t is glued to the
// open bracket. The bracket counts one level of nesting; its conditions count toward the
// condition cap, and it is not a condition itself.
func (p *parser) personBracket(t, open token, depth int) (Node, error) {
	if p.inPerson {
		return nil, newError(p.src, CodeSyntax, "A person:( … ) can't go inside another.", t.pos, open.end)
	}
	if depth+1 > MaxDepth {
		return nil, p.tooDeep(t)
	}
	p.i += 2
	if c := p.peek(); c.kind == tokRParen {
		return nil, newError(p.src, CodeSyntax, "person:( … ) needs a condition inside, like person:(age:<30).", t.pos, c.end)
	}
	p.inPerson = true
	x, err := p.parseOr(depth + 1)
	p.inPerson = false
	if err != nil {
		return nil, err
	}
	if p.peek().kind != tokRParen {
		return nil, newError(p.src, CodeSyntax, "This query has an unclosed bracket.", open.pos, open.end)
	}
	end := p.next().end
	return &Person{X: x, Pos: t.pos, End: end}, nil
}

func (p *parser) tooDeep(t token) error {
	return newError(p.src, CodeTooDeep, fmt.Sprintf("This query is too long to run (nested over %d levels). Try splitting it.", MaxDepth), t.pos, t.end)
}

// term turns one term token into a *Word or a *Cond.
func (p *parser) term(t token) (Node, error) {
	field, value, isCond := splitField(t.text)
	if p.peopleList && field != FieldTag {
		return nil, newError(p.src, CodeUnknownField, "The People list can only be filtered by tag:.", t.pos, t.end)
	}
	if !isCond && p.inPerson {
		return nil, newError(p.src, CodeSyntax, "Inside person:( … ), name a person's field, like age:<30.", t.pos, t.end)
	}
	if !isCond {
		text := t.text
		if len(text) >= 2 && text[0] == '"' && text[len(text)-1] == '"' {
			text = text[1 : len(text)-1]
		}
		text = strings.TrimSpace(strings.ReplaceAll(text, `"`, ""))
		if text == "" {
			return nil, newError(p.src, CodeSyntax, "This quote is empty.", t.pos, t.end)
		}
		return &Word{Text: text, Pos: t.pos, End: t.end}, nil
	}
	spec, mapped := p.fields[field]
	builtin := knownFields[field]
	if p.inPerson {
		spec, mapped = p.fields[PersonFieldPrefix+field]
		builtin = field == FieldTag // the person's own Tags (P0-15)
	}
	if !mapped && !p.stored && !builtin {
		msg := fmt.Sprintf("%q isn't something you can search by.", field)
		if _, videoField := p.fields[field]; p.inPerson && (knownFields[field] || videoField) {
			msg = fmt.Sprintf("%q isn't a person field. Use it outside the brackets.", field)
		}
		e := newError(p.src, CodeUnknownField, msg, t.pos, t.pos+len(field))
		e.Field = field
		return nil, e
	}
	valPos := t.pos + len(field) + 1
	c := &Cond{Field: field, Op: OpEq, Pos: t.pos, End: t.end, InPerson: p.inPerson, Owner: p.peopleList}
	switch {
	case !p.inPerson && field == FieldReleased:
		c.Owner = spec.OwnerOnly
	case builtin:
	case mapped:
		c.Kind, c.FieldLabel, c.Owner = spec.Kind, spec.Label, spec.OwnerOnly
	default:
		c.Kind = KindGone
	}
	bad := func(code, msg string) error {
		e := newError(p.src, code, msg, valPos, t.end)
		e.Field = field
		return e
	}
	if c.takesPattern() {
		if parts := starParts(value); parts != nil {
			if strings.TrimSpace(strings.Join(parts, "")) == "" {
				return nil, bad(CodeBadValue, field+": needs some text beside the star.")
			}
			if len(parts)-1 > MaxStars {
				return nil, bad(CodeBadValue, fmt.Sprintf("%s: takes up to %d stars.", field, MaxStars))
			}
			c.Op, c.Parts, c.Value = OpPattern, parts, strings.Join(parts, "*")
			return c, nil
		}
	}
	if len(value) >= 2 && value[0] == '"' && value[len(value)-1] == '"' {
		value, c.Quoted = value[1:len(value)-1], true
	}
	value = strings.TrimSpace(strings.ReplaceAll(value, `"`, ""))
	if value == "" {
		return nil, bad(CodeBadValue, field+": needs a value.")
	}
	switch {
	case c.Kind == KindText, c.Kind == KindList, c.Kind == KindGone:
		c.Value = value
	case field == FieldYear, field == FieldDuration, field == FieldPlays, field == FieldDecisions, c.Kind == KindNumber:
		if c.Quoted {
			return nil, bad(CodeBadValue, field+": takes a number, not a quoted name.")
		}
		num := parseYear
		if field == FieldDuration {
			num = parseDuration
		} else if c.Kind == KindNumber || field == FieldPlays || field == FieldDecisions {
			num = parseNumber
		}
		if err := parseComparison(c, value, num); err != "" {
			code := CodeBadValue
			if strings.Contains(value, "..") {
				code = CodeBadRange
			}
			return nil, bad(code, field+": "+err)
		}
	case dateFields[field], c.Kind == KindDate:
		if c.Quoted {
			return nil, bad(CodeBadValue, field+": takes a date, not a quoted name.")
		}
		if err := parseDateCond(c, value); err != "" {
			code := CodeBadValue
			if strings.Contains(value, "..") {
				code = CodeBadRange
			}
			return nil, bad(code, field+": "+err)
		}
	case field == FieldResolution:
		b, ok := metadata.ParseResolutionBucket(value)
		if !ok {
			return nil, bad(CodeBadValue, "resolution: is one of SD, HD, FHD or 4K.")
		}
		c.Value = string(b)
	case field == FieldWatched:
		c.Value = strings.ToLower(value)
		if c.Value != WatchedYes && c.Value != WatchedNo {
			return nil, bad(CodeBadValue, "watched: is yes or no.")
		}
	case field == FieldMatched:
		c.Value = value
		if strings.EqualFold(value, MatchedAny) {
			c.Value = MatchedAny
		}
	case field == FieldHas:
		if err := p.hasField(c, strings.ToLower(value)); err != "" {
			return nil, bad(CodeUnknownField, err)
		}
	default: // entity fields: an unquoted number is an id, anything else a name
		c.Value = value
		if !c.Quoted {
			if id, err := strconv.ParseInt(value, 10, 64); err == nil && id > 0 {
				c.ID = id
			}
		}
	}
	return c, nil
}

// takesPattern reports whether the condition's value may be a star pattern (P0-14): a text
// or list field, or an entity's name other than a playlist's.
func (c *Cond) takesPattern() bool {
	switch c.Kind {
	case KindText, KindList, KindGone:
		return true
	case "":
		return entityFields[c.Field] && c.Field != FieldPlaylist
	}
	return false
}

// starParts splits a value, quotes included, at the stars outside its quotes and returns
// the unquoted text between them, or nil when there is no such star. Stars with nothing
// between them count as one, so only the first and last parts can be empty. The value's
// outer whitespace is trimmed; a space beside a star is kept.
func starParts(value string) []string {
	var parts []string
	var part strings.Builder
	quoted := false
	for i := 0; i < len(value); i++ {
		switch c := value[i]; {
		case c == '"':
			quoted = !quoted
		case c != '*' || quoted:
			part.WriteByte(c)
		case parts == nil || part.Len() > 0:
			parts = append(parts, part.String())
			part.Reset()
		}
	}
	if parts == nil {
		return nil
	}
	parts[0] = strings.TrimLeftFunc(parts[0], unicode.IsSpace)
	return append(parts, strings.TrimRightFunc(part.String(), unicode.IsSpace))
}

// hasField binds `has:` to the field it names (F90 P0-2): a queryable mapped or
// promoted field, `released` or `poster`. Images other than the poster,
// computed fields and `_` keys are never in the catalogue, so they are refused. A stored
// definition keeps a field later removed from the mapping, or a promotion later removed, as
// KindGone, so its playlist reads as stale.
func (p *parser) hasField(c *Cond, key string) string {
	c.Value = key
	switch spec, ok := p.fields[key]; {
	case key == HasPoster:
		c.FieldLabel = "Poster"
	case key == FieldReleased:
		c.FieldLabel = "Released"
	case ok:
		c.FieldLabel = spec.Label
	case p.stored:
		c.Kind = KindGone
	default:
		return fmt.Sprintf("%q isn't something you can search by.", key)
	}
	return ""
}

// splitField splits `field:value` when the text before the first colon is a field-like
// identifier (letters and underscores); anything else is a bare word.
func splitField(s string) (field, value string, ok bool) {
	i := strings.IndexByte(s, ':')
	if i <= 0 {
		return "", "", false
	}
	for _, r := range s[:i] {
		if !(unicode.IsLetter(r) || r == '_') {
			return "", "", false
		}
	}
	return strings.ToLower(s[:i]), s[i+1:], true
}

// parseComparison fills c.Op / c.Lo / c.Hi from `<n`, `<=n`, `>n`, `>=n`, `a..b` or `n`,
// with num parsing one bound. It returns a message on failure.
func parseComparison(c *Cond, v string, num func(string) (int64, bool)) string {
	if lo, hi, ok := strings.Cut(v, ".."); ok {
		a, okA := num(lo)
		b, okB := num(hi)
		switch {
		case lo == "" || hi == "":
			return "use a range like duration:20m..1h."
		case !okA || !okB:
			return "can't read this range."
		case a > b:
			return "the range's start is after its end."
		}
		c.Op, c.Lo, c.Hi = OpRange, a, b
		return ""
	}
	for _, op := range []string{OpLe, OpGe, OpLt, OpGt} {
		if strings.HasPrefix(v, op) {
			c.Op, v = op, v[len(op):]
			break
		}
	}
	n, ok := num(v)
	if !ok {
		return "can't read " + strconv.Quote(v) + "."
	}
	c.Lo = n
	return ""
}

// parseYear reads a whole year.
func parseYear(s string) (int64, bool) {
	n, err := strconv.ParseInt(s, 10, 64)
	return n, err == nil && n >= 1 && n <= 9999
}

// parseNumber reads a mapped number field's whole number.
func parseNumber(s string) (int64, bool) {
	n, err := strconv.ParseInt(s, 10, 64)
	return n, err == nil && n >= 0 && n <= 1_000_000_000_000
}

// parseDuration reads a whole number of seconds (s), minutes (m, or no unit, as the
// browse duration keys count) or hours (h) as seconds. The cap is on the seconds, whatever
// the unit, because a duration prints in seconds and has to read back.
func parseDuration(s string) (int64, bool) {
	const maxSeconds = 1_000_000 * 3600
	mult := int64(60)
	switch {
	case strings.HasSuffix(s, "s"):
		mult, s = 1, s[:len(s)-1]
	case strings.HasSuffix(s, "m"):
		s = s[:len(s)-1]
	case strings.HasSuffix(s, "h"):
		mult, s = 3600, s[:len(s)-1]
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil || n < 0 || n > maxSeconds/mult {
		return 0, false
	}
	return n * mult, true
}

// join builds an And (and=true) or Or over items, flattening a nested node of the same
// kind and collapsing a single item to itself, so equal queries build equal trees.
func join(items []Node, and bool) Node {
	var flat []Node
	for _, it := range items {
		switch t := it.(type) {
		case *And:
			if and {
				flat = append(flat, t.Items...)
				continue
			}
		case *Or:
			if !and {
				flat = append(flat, t.Items...)
				continue
			}
		}
		flat = append(flat, it)
	}
	if len(flat) == 1 {
		return flat[0]
	}
	if and {
		return &And{Items: flat}
	}
	return &Or{Items: flat}
}
