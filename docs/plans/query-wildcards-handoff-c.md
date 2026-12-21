# Handoff: piece C, web (HOLODEX-678)

Built against [query-wildcards-contract.md](query-wildcards-contract.md) sections 1 and 4. Nothing in
the contract was wrong or needs a change in A or B.

## What changed

- `web/src/lib/query.ts`
  - `condLabel`: a Tag or person pattern names its field (`Tag: sci*`, `not Person: *ford`). The other
    fields already printed `Field: label`, so they needed no change.
  - `printNames`: returns the server's `expr` for a pattern.
  - `quoteValue`: also quotes a value containing `*`.
  - `caretContext`: returns `none` when the value has a star outside quotes.
- `web/src/lib/components/entity/QueryHelp.svelte`: the star line under the operators sentence, and
  `title:"star wars"* -tag:sci*` as the last example.
- `web/src/lib/queryAssist.svelte.ts` needed no change: it follows `caretContext` and `quoteValue`.

## Choices the contract left open

- The star check reads the whole value, not only the text before the caret, because accepting a
  suggestion replaces the whole value. So `tag:s|ci*` (caret at the bar) suggests nothing too.
- An unclosed quote runs to the end, as in the lexer: `tag:"m*a` still suggests names.
- In the help line, `*`, `star*` and `*wars` use `font-mono`, like the operators in the line above. The
  mockup draws both lines in one font; the copy and order are the mockup's.

## Tests

- W1: `query.test.ts` ("star patterns (P0-14)") and one case in `queryAssist.svelte.test.ts`.
- W2: new `QueryHelp.test.ts`, checking the copy and order of the last five lines.
- `npm test`: 115 files, 1242 tests, all pass. `npm run check`: 0 errors, 11 warnings, none in a file
  this piece touched.
- `web/package.json` defines no lint or format script, so neither was run.
- Not tried in the running app, and the fixtures are the contract's JSON, not real server output.

## Review

`/code-review high --fix` found no important issues.

## For the join step

- The chips and Edit as text rely on the server sending `op: "*"`, `label` without quotes, and `expr`
  with them. A pattern whose `expr` lost its quotes would come back from Edit as text as another query.
- Inside `person:( … )`, Edit as text returns the server's `expr` for the whole bracket, as it did before.
- Worth trying with the real backend: `title:"star wars"*` through Edit as text and back, a Tag whose
  name has a real star picked from the suggestions, and the help at 375px.
