# HOLODEX-638 · session log archive

Entries past the worklog's session cap, newest first, moved verbatim by /handoff.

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
