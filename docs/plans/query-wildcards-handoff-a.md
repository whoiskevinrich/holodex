# Handoff: piece A, grammar (HOLODEX-678)

Built to sections 1 and 2 of [query-wildcards-contract.md](query-wildcards-contract.md). Nothing in the
contract had to change.

## What changed

- `internal/query/parse.go`: `term()` looks for stars before it strips quotes. New helpers:
  `takesPattern` (which conditions accept a star) and `starParts` (splits the value).
- `internal/query/print.go`: `condValue` prints a pattern from `Parts`; `quoteIfNeeded` also quotes a
  string containing `*`.
- `internal/query/canon.go`: `Canonicalize` skips patterns. `Display` needed no code: the node comes out
  as section 2 says from `condValue`, `Value` and an `ID` of 0.
- Tests: new `internal/query/pattern_test.go` (rows L1 and L2), and star seeds in `FuzzParse`.

## Choices the contract left open

- **Empty quotes between stars** (`a*""*b`) count as one run of stars, since a middle part may not be empty.
- **Only spaces between stars** (`title:*" "*`) is refused as having no text. `a*" "*b` is allowed and
  keeps the space as a middle part, `["a", " ", "b"]`. Piece B needs to handle that part.
- `Quoted` is always false on a pattern, even for `"a b"*"c d"`.
- Runs are collapsed before the cap is checked, so `a****b` is one star.

## For the join step

- **Decide: smart playlists already saved with an unquoted star.** The plan accepts that `title:foo*` turns
  into a pattern. Beyond that, a saved `title:*`, or one with more than 3 stars, no longer parses in
  `ParseStored`. The playlist then shows as stale, and a later merge doesn't rewrite the ids in that query.
  I followed the contract, which gives stored queries no exception. The alternative is for `ParseStored`
  to read a refused pattern as a literal.
- **Canonical text of a literal star is now quoted**: the bare word `foo*` prints as `"foo*"`, and
  `playlist:fav*` as `playlist:"fav*"`. The meaning is the same.
- **Until piece B is merged, a pattern parses but doesn't match properly**: `internal/repo` doesn't know
  `OpPattern` yet. Don't ship A without B.
- `FuzzParse` can stop on `duration:020000`: it prints as `1200000s`, over the limit for a number of
  seconds. That code is untouched here and has nothing to do with stars. The normal test run isn't affected.

## Results

- `go test ./internal/query`, `go vet ./internal/query` and `go build ./...` pass; `gofmt -l internal/query`
  prints nothing.
- A temporary fuzz target for star values (not committed) ran 60 seconds, 14.5 million inputs, with no
  round-trip failure.
- `/code-review high --fix`: one finding, the saved-query one above. Not fixed, because the fix would change
  the contract.
