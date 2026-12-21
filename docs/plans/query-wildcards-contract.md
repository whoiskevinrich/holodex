# Contract: star patterns in the query language

Shared by pieces A, B and C of [query-wildcards-plan.md](query-wildcards-plan.md). Behaviour is the
plan's table. If this contract is wrong or silent, stop and message the coordinating session; don't
change it alone.

## 1. The tree (piece 0 writes this in `internal/query/query.go`)

```go
OpPattern = "*" // a star pattern: Cond.Parts

// MaxStars caps the stars in one value.
MaxStars = 3

// Cond gains:
Parts []string // OpPattern only: the literal text between the stars, in order
```

`Parts` is non-nil exactly when `Op == OpPattern`. It has one more item than there are stars. Only the
first and last items may be empty.

| Typed value | `Parts` |
|---|---|
| `star*` | `["star", ""]` |
| `*wars` | `["", "wars"]` |
| `*star*` | `["", "star", ""]` |
| `star*wars` | `["star", "wars"]` |
| `"star wars"*` | `["star wars", ""]` |
| `"the "*` | `["the ", ""]` (the space beside a star is kept) |
| `"m*a"*` | `["m*a", ""]` (the quoted star is literal) |
| `"star*"` | not a pattern: `Op` is `=`, `Value` is `star*` |

On a pattern, `Value` is the parts joined with `*` (display text only; never parsed or compiled), `ID`
is 0, and `Kind`, `FieldLabel` and `Owner` are set as for any condition on that field.

## 2. Grammar (piece A)

- Applies to `KindText`, `KindList` and `KindGone` conditions, in and out of `person:( … )`, and to
  `tag`, `person`, `studio` and `category`. Not `playlist`, nor any other field.
- Find stars before quotes are stripped. A run of stars counts as one.
- Trim whitespace from the outer edge of the first and last part only.
- Errors, both `CodeBadValue` over the value's span:
  - no text: `<field>: needs some text beside the star.`
  - over the cap: `<field>: takes up to 3 stars.`
- **Print**: each non-empty part through `quoteIfNeeded(part, false)`, joined with `*`.
  `quoteIfNeeded` also quotes any string containing `*`, so a literal star stays literal.
  Parse → print → parse gives the same tree and the same bytes.
- **Canonicalize** skips patterns: no lookup, no unknown or ambiguous name.
- **Display**: `kind: "cond"`, `op: "*"`, `value` = the printed value (quotes included), `label` =
  `Value`, no `id`, never `missing` for an entity field.

## 3. Matching (piece B)

- LIKE pattern = each part normalised, escaped with `likeEscaper`, joined with `%`, with
  `ESCAPE '\'`. Always bound as an argument, never put in the SQL text.
- **Text and list fields** (`resolvedTest`, so videos and people both get it): lower-case the part and
  collapse whitespace runs to one space, keeping edge spaces, then `rv.norm_value LIKE ?`.
- **Names**: any entity whose `nameKeyExpr` name, or any `alias_key` of its type, matches the pattern.
  Normalise each part the way that key is built (Tag and category keys drop spaces; person and studio
  keys keep them). Categories have no aliases.
- `tag:` includes descendants of every matching Tag; `category:` expands to its member Tags; `person:`
  is any credit. Reuse the shape of `wordClause`'s recursive query.
- Tests build `query.Cond{Op: query.OpPattern, Parts: …}` by hand, so they don't wait for piece A.

## 4. Web (piece C)

A display node for a pattern, as the server sends it:

```json
{"kind":"cond","expr":"title:\"star wars\"*","field":"title","op":"*","value":"\"star wars\"*","label":"star wars*","field_label":"Title"}
{"kind":"cond","expr":"tag:sci*","field":"tag","op":"*","value":"sci*","label":"sci*"}
```

- **Chips**: the pattern as typed, from `label`: `Title: star*`, `Studio: para*`, `Category: sci*` (owner picked A; see the design handoff, "star patterns"). Tag and person
  chips, which normally show only a name, must name their field on a pattern: `Tag: sci*`, `Person: har*`, `not Person: *ford`.
- **`printNames`** returns `n.expr` for `op === '*'`. Rebuilding it from `label` would turn
  `"star wars"*` into a literal.
- **`quoteValue`** also quotes a value containing `*`, so a suggested name with a real star stays literal.
- **`caretContext`** returns `{ kind: 'none' }` when the value has a star outside quotes, so no exact-name
  suggestions show for a pattern.
- **`QueryHelp`**: adds the star line and example approved in the mockup.
- Tests use the JSON above as fixtures, so they don't wait for piece A.
