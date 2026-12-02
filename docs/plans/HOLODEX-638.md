---
key: HOLODEX-638
status: in-progress          # DERIVED from the Gates below; only `done` and `released` are read from here.
profile: full                # searching resolved/calculated Person values is an open technology question, and a new query condition widens a security-reviewed input
depends-on: []
release_note: Search videos by what their people are like with person:( … ), e.g. person:(age:<30), and see which fields can be searched right in the search box.
approved:
  design:
    on: 2026-12-01
    at: f3c4be50
---

# HOLODEX-638 · person:( … ) search and syntax help built from the field list

Done means `person:( … )` finds videos by a credited person's resolved or calculated fields, and the
search box shows which fields can be searched, built from the same list the server accepts, with how
often each Person field is known.

**Design package:** [spec F87 P0-11, P0-12, RD3–RD7](../specs/query-language.md)

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**`. `query-language.md` P0-11 (person conditions), P0-12 (generated help, coverage shown to everyone), RD3–RD7. Owner decisions 2026-12-01: nested brackets, any credit, resolved value, calculated fields included, coverage shown.
- [x] architecture `architecture` → `docs/architecture/**`. `field-resolution.md` "A person's winning values get a sibling index; computed fields are rewritten to SQL over their inputs". Owner picked both on 2026-12-01: a sibling `person_resolved_values` index on the person completeness drain (over one generalized table, or resolving in Go), and `age` compiled to SQL over stored birthdate/deathdate with the clock as a parameter (over storing age and re-draining daily).
- [x] design `design-handoff` → `docs/design/**`. `query-language-handoff.md` "the search help" + `query-language-help-mockup.svg`: field hint footer under recent searches with `What can I search?` (owner picked A over a placeholder hint), the help panel with Video / Person (with coverage) / library fields, and the unknown-field refusal linking to it. Owner approved all three states on 2026-12-01; `/implement` pins the sign-off.
- [ ] backend → `{cmd,internal,providers}/**`
- [ ] frontend → `web/src/**`
- [x] testing `testing-strategy` → `docs/testing-strategy.md` §42. The must-have is G1: the compiled `age` SQL against `deriveAge` / `deriveAgeAtDeath` over birthday edges, Feb 29, and the date forms `parseDate` refuses. Plus one-`EXISTS`-per-bracket, the person index against the resolver, visitor parity with the person page, and the help built from `/query/fields`. The tests themselves land in build.
- [ ] security `security-review`. A new condition inside the security-reviewed query input (P0-9 limits, visitor-hidden Person fields).

## Up next — ordered (position = priority)

1. [ ] [—] `/implement HOLODEX-638` to cross into build: pins the design sign-off and opens the Draft PR. Write §42's G1 parity table first.
2. [ ] [—] Decide at build whether `age_at_death` gets its own SQL rewrite or stays unqueryable (`age` already covers the dead, §42 G4).
3. [ ] [—] Map eye colour as a Person field in the live config, so the owner's motivating query `person:(eye_color:grey)` can run.

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-01 · testing strategy
- skills: testing-strategy, code-review, implement
- handoff: §42 plans the tests for person brackets and the generated help, with the SQL-vs-Go age parity table as the must-have; every design-phase gate is settled, so next is `/implement HOLODEX-638`.

### 2026-12-01 · design
- skills: none (handoff edited in place against the existing F87 handoff's format)
- handoff: The search help design is approved and committed (hint under recent searches, help panel with person-field coverage, unknown-field link to the help); next is the testing strategy, then `/implement`.

### 2026-12-01 · architecture
- skills: architecture
- handoff: Person conditions read a sibling `person_resolved_values` index filled by the person completeness drain, and `age` compiles to SQL over birthdate/deathdate with an injected clock; next is the help-panel design handoff.

### 2026-12-01 · brainstorm → spec
- skills: product-management:brainstorm, code-review
- handoff: The spec is written; the syntax help was never removed, only hidden in query mode and 6 fields out of date. Next is the architecture call on searching resolved Person values, then the help-panel design.
