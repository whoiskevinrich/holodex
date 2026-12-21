# Plan: starts with and ends with in the query language (F87 extension)

Status: approved 2026-12-21, chips option A. Branch `HOLODEX-678-query-star-patterns`. Contract for the parallel pieces:
[query-wildcards-contract.md](query-wildcards-contract.md).

## Decided with owner (2026-12-21)

| Question | Decision |
|---|---|
| Syntax | A star: `star*` starts with, `*wars` ends with |
| Fields | The library's text and list fields, text and list fields inside `person:( … )`, and tag, person, studio and category names (aliases included). `playlist:` stays exact |
| Measured against | The whole value; in a list field, each item |
| Also | `*star*` contains, and `star*wars` starts with one and ends with the other |
| Bare words | Unchanged. A star in a word with no field is ignored, as today |

## Behaviour

| Query | Matches | Doesn't match |
|---|---|---|
| `title:star*` | Star Wars, Starship | A Star Is Born |
| `title:*wars` | Star Wars | Wars of the Roses |
| `title:"star wars"*` | Star Wars: A New Hope | Starship |
| `title:star*hope` | Star Wars: A New Hope | Star Wars |
| `title:"the "*` | The Matrix | Theory of Everything |
| `-title:the*` | Star Wars | The Matrix, Theory of Everything |
| `director:*nolan` | Christopher Nolan | Nolan Ryan |
| `tag:sci*` | videos with any Tag whose name or alias starts with "sci", or a descendant of one | |
| `person:har* studio:para*` | someone named Har…, and a studio named Para… | |
| `title:"m*a*s*h"` | titles containing the literal text m*a*s*h | Mash |
| `title:star` | anything containing "star" (unchanged) | |

- A star counts only **outside quotes**. Inside quotes it is a literal star.
- Case and runs of spaces don't matter, as today. Tag names also ignore spaces, as Tag lookup does.
- A name pattern that matches no Tag, person, studio or category returns **no videos, not an error**:
  a saved smart playlist must be able to pick up a name added later.
- A name pattern is saved as the pattern, not as ids. This is the one exception to "stored by
  identity": renaming a Tag can move it in or out of a pattern.
- Refused with a message: a star with no text (`title:*`), and more than 3 stars in one value.
- Dates, numbers, `resolution:`, `matched:`, `has:`, `watched:` and `playlist:` don't take a star and
  keep their current error messages.
- Visitor rules follow the field, as today. A pattern grants no new access.

## Pieces

Piece 0 lands first, then A, B and C run at the same time in their own worktrees, each branched from
piece 0. No file belongs to two pieces.

| Piece | Owns | Done when |
|---|---|---|
| **0. Contract and docs** (coordinator) | `internal/query/query.go`, spec, design handoff and mockup, testing strategy, worklog | Types compile; existing tests pass |
| **A. Grammar** | `internal/query/{parse,print,canon}.go` and their tests | Parse, print, name binding and display follow the contract; every example round-trips |
| **B. Matching** | `internal/repo/{query_compile,resolved_values}.go` and their tests | Each example matches as in the table, against a real SQLite fixture |
| **C. Web** | `web/src/lib/query.ts`, `queryAssist.svelte.ts`, `QueryHelp.svelte` and their tests | Chips, Edit as text, suggestions and help follow the contract |
| **D. Join and verify** (coordinator) | `internal/api` and `internal/mcp` tests, the MCP `expr` description | End-to-end tests, all checks green, tried in the running app |

Each of A, B and C runs its tests, runs `/code-review high --fix`, commits to its own branch, and
leaves a handoff note at `docs/plans/query-wildcards-handoff-<a|b|c>.md`. It doesn't push.

## Order

1. On approval: create the Jira story under HOLODEX-178, rename the branch to carry its key, land piece 0.
2. Start sessions A, B and C.
3. Merge the three branches into the feature branch, do piece D, review the combined diff.
4. Remove the handoff notes and this plan and contract (their content lives in the spec, handoff doc and worklog).
5. Push, open the PR, and squash-merge to `main` once CI is green (this repo refuses merge commits on `main`).

No migration, no new dependency, no new endpoint.

## Risks

- **An already saved smart playlist with an unquoted star** (`title:foo*`) means a literal star today
  and would become a pattern. Unlikely, since a star has never done anything useful.
- **Speed**: a pattern reads every value of the field, as "contains" does today. The 3-star cap, with
  the existing length and condition caps, bounds the work.

## Left out

- Suggesting `star*` as a row while typing. The help explains the syntax.
- Patterns in `playlist:`, and patterns in bare words.
