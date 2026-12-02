---
key: HOLODEX-638
status: in-progress          # DERIVED from the Gates below; only `done` and `released` are read from here.
profile: full                # searching resolved/calculated Person values is an open technology question, and a new query condition widens a security-reviewed input
depends-on: []
release_note: Search videos by what their people are like with person:( … ), e.g. person:(age:<30), and see which fields can be searched right in the search box.
approved:
  design:
    on: 2026-12-01
    at: 3c6a0113
---

# HOLODEX-638 · person:( … ) search and syntax help built from the field list

Done means `person:( … )` finds videos by a credited person's resolved or calculated fields, and the
search box shows which fields can be searched, built from the same list the server accepts, with how
often each Person field is known.

**Design package:** [spec F87 P0-11, P0-12, RD3–RD7](../specs/query-language.md)

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**`. `query-language.md` P0-11 (person conditions), P0-12 (generated help, coverage shown to everyone), RD3–RD7. Owner decisions 2026-12-01: nested brackets, any credit, resolved value, calculated fields included, coverage shown.
- [x] architecture `architecture` → `docs/architecture/**`. `field-resolution.md` "A person's winning values get a sibling index; computed fields are rewritten to SQL over their inputs". Owner picked both on 2026-12-01: a sibling `person_resolved_values` index on the person completeness drain (over one generalized table, or resolving in Go), and `age` compiled to SQL over stored birthdate/deathdate with the clock as a parameter (over storing age and re-draining daily).
- [x] design `design-handoff` → `docs/design/**`. `query-language-handoff.md` "the search help" + `query-language-help-mockup.svg`: field hint footer under recent searches with `What can I search?` (owner picked A over a placeholder hint), the help panel with Video / Person (with coverage) / library fields, and the unknown-field refusal linking to it. Owner approved all three states on 2026-12-01; the sign-off is pinned at f3c4be50.
- [ ] backend → `{cmd,internal,providers}/**`
- [ ] frontend → `web/src/**`
- [x] testing `testing-strategy` → `docs/testing-strategy.md` §42. The must-have is G1: the compiled `age` SQL against `deriveAge` / `deriveAgeAtDeath` over birthday edges, Feb 29, and the date forms `parseDate` refuses. Plus one-`EXISTS`-per-bracket, the person index against the resolver, visitor parity with the person page, and the help built from `/query/fields`. The tests themselves land in build.
- [/] security `security-review`. A new condition inside the security-reviewed query input (P0-9 limits, visitor-hidden Person fields).

## Up next — ordered (position = priority)

1. [ ] [—] Migration 0075 skips 0073/0074, which HOLODEX-626 holds in flight; renumber at merge, whichever lands second.
2. [ ] [—] Decide at build whether `age_at_death` gets its own SQL rewrite or stays unqueryable (`age` already covers the dead, §42 G4).
3. [ ] [—] Map eye colour as a Person field in the live config, so the owner's motivating query `person:(eye_color:grey)` can run.
4. [ ] [—] If a Person field is ever made visitor-hidden, hide `age` with birthdate (it reads birthdate from the index) and check `queryFieldSpec` carries `OwnerOnly` for Person fields.

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-02 · security review
- skills: security-review
- handoff: Security review found nothing exploitable: every bracket value and field key is bound, owner-only Person fields are refused to visitors through `Walk`, `/query/fields` drops owner-only entries before counting, and the frontend adds no raw HTML; `/handoff` can now judge the backend, frontend and security gates.

### 2026-12-01 · build: bracket suggestions
- skills: code-review
- handoff: Inside `person:( … )` the suggestions are the Person fields with their coverage (§42 W2), and a video field there shows the parse's "isn't a person field"; the backend and frontend work in §42 is now all built, so `/handoff` can judge those two gates, then the security review is next.

### 2026-12-01 · build: person bracket chip
- skills: code-review
- handoff: Owner picked option A for the `person:( … )` chip (QueryChipGroup's box led by `one person:` / `no one:`); built, QA 14 passes, and the design sign-off is re-pinned at 3c6a0113 on that explicit pick. Next is Person-field suggestions inside a bracket (§42 W2), then the security review.

### 2026-12-01 · build: search help
- skills: code-review
- handoff: The search help (`entity/QueryHelp.svelte`) is built from `/query/fields` and opens from the recent-searches footer, `Syntax`, and an unknown field's `See what you can search`; QA 9–13 pass at desktop and 375px. Next is the `person:( … )` chip and Person-field suggestions inside a bracket.

### 2026-12-01 · build: person field list
- skills: code-review
- handoff: `/query/fields` now lists every field the parser takes in `video` / `person` / `library` groups, with `known`/`of` coverage on Person fields (age counted by `ageExpr`); suggestions read only `library` entries. Backend is feature-complete; next is the frontend help and chip, then the security review.

### 2026-12-01 · build: person brackets
- skills: code-review
- handoff: `person:( … )` parses (Person fields keyed `person.<field>` in the catalogue), compiles to one `EXISTS` per bracket with `age` via `ageExpr` at the handler's clock, and runs end to end on the §42 fixture (Q1–Q6, R2 query half, R4–R7, G3–G4); next is the P0-12 field list with coverage.

### 2026-12-01 · build: person index
- skills: code-review
- handoff: `person_resolved_values` (migration 0075) is filled by the person drain from the same resolve the page uses, keeps birthdate/deathdate raw for `ageExpr`, and re-drains a person when their video is restored (R1–R3 tested); next is parsing and compiling `person:( … )`.

### 2026-12-01 · build: G1 age parity
- skills: code-review
- handoff: `ageExpr` (internal/repo/query_age.go) compiles `age` to clock-free SQL and G1 holds it to `resolver.Derive` over 40 rows (mutation-checked); next is the person index and the bracket compile that calls it.

### 2026-12-01 · testing strategy
- skills: testing-strategy, code-review, implement
- handoff: Crossed into build — design signed off at f3c4be50; draft PR #601 open. Start at §42's G1 parity table (compiled `age` SQL vs `deriveAge`), then the backend.

### 2026-12-01 · design
- skills: none (handoff edited in place against the existing F87 handoff's format)
- handoff: The search help design is approved and committed (hint under recent searches, help panel with person-field coverage, unknown-field link to the help); next is the testing strategy, then `/implement`.

### 2026-12-01 · architecture
- skills: architecture
- handoff: Person conditions read a sibling `person_resolved_values` index filled by the person completeness drain, and `age` compiles to SQL over birthdate/deathdate with an injected clock; next is the help-panel design handoff.

### 2026-12-01 · brainstorm → spec
- skills: product-management:brainstorm, code-review
- handoff: The spec is written; the syntax help was never removed, only hidden in query mode and 6 fields out of date. Next is the architecture call on searching resolved Person values, then the help-panel design.
