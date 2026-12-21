# Handoff: piece B, matching (HOLODEX-678)

Contract: [query-wildcards-contract.md](query-wildcards-contract.md), sections 1 and 3.

## What changed

- `internal/repo/resolved_values.go`: `resolvedTest` compiles a pattern on a text or list field, so
  video fields and `person:( … )` fields both get it. New helpers `likePattern` (escape and join the
  parts) and `collapseSpaces` (runs of spaces to one, edges kept).
- `internal/repo/query_compile.go`: `compileCond` sends a pattern to the new `namePatternClause`, for
  `tag`, `person`, `studio` and `category`. `wordClause`'s recursive Tag query moved unchanged into
  `seededTagClause`, which both now use.
- `internal/repo/query_pattern_internal_test.go`: rows L3, L4 and L5, plus a check that every value is
  bound. Each case also checks that the negation returns exactly the other videos.

## Choices the contract left open

- **No text left after normalising matches nothing.** `tag:" "*` has only a space, and a Tag key drops
  spaces, so the pattern would have been a bare `%` and matched every Tag. The same goes for `category`.
- **A pattern on any other field or kind matches nothing** (dates, numbers, `year:`, `playlist:`, a
  field that is gone). The parser refuses most of these; this is the fallback.
- **Tag parts are lower-cased in Go, accents included**, because Tag names and aliases are stored that
  way. Person, studio and category parts are not: their names keep their case, and SQLite's `LIKE`
  and `lower()` both ignore case for A to Z only.

## For the join step: two gaps against the spec

Both come from the name key the contract tells this piece to use, and exact names (`person:élise`) have
them too. Neither was changed here. P0-14 says "case and runs of spaces don't matter", so either accept
them, and say so in the spec, or fix the key's lookup for exact names and patterns together.

1. **Accented capitals in person, studio and category names.** `person:él*` misses "Élise";
   `person:Él*` finds it. Tags and all text and list fields are fine.
2. **A person or studio stored with two spaces inside the name.** `person:"harrison f"*` misses
   "Harrison  Ford"; `person:harrison*` finds it.

Nothing here needs a change to pieces A or C.

## Checks

- `go build ./...` and `go vet ./internal/repo`: pass.
- `go test ./internal/repo`: pass, 85 s.
- `gofmt -l internal/repo` lists **six files this branch doesn't touch** and none that it does:
  `content_fp_test.go`, `decisions_test.go`, `person_links.go`, `repo_test.go`,
  `shared_external_id_test.go`, `tag_completeness_marks_test.go`. Seen with Go 1.27.5. Left alone.

## Review (`/code-review high --fix`)

| Finding | Outcome |
|---|---|
| An accented capital typed in a Tag pattern (`tag:ÉC*`) matched nothing | Fixed, with a test |
| Lower-case accents miss accented person, studio and category names | Not changed: gap 1 above |
| Person and studio names stored with double spaces are missed | Not changed: gap 2 above |

The session hook added a line to `docs/plans/HOLODEX-678.md` in this worktree. It is not in the commit.
