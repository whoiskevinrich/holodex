---
key: HOLODEX-639
status: in-progress          # DERIVED from the Gates below; only `done` and `released` are read from here.
profile: feature             # behaviour change plus one UI line: the Promote editor's search note (2026-12-03)
depends-on: []
approved:
  design:
    on: 2026-12-03     # owner chose "B, render-aware line" from the inline mockup
    at: b0293740
release_note: Fields you promote from a provider can now be searched by name, on videos and inside person:( … ), and show up in the search help. The Promote editor tells you how the field will be searched.
---

# HOLODEX-639 · Search by promoted fields

Done means any field the owner has promoted, video or Person, can be searched by its key
(`key:value`, `person:(key:value)`) for as long as it stays promoted, over the resolved value, and is
listed in the search help. A fast follow to HOLODEX-638.

**Design package:** [spec F87 P0-13, RD8](../specs/query-language.md)

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**`. `query-language.md` P0-13 (promoted fields searchable, as text or chips-as-list, resolved value, un-promote → unknown field) and RD8. Owner said "file and build" on 2026-12-02 after the proposal.
- [x] design `design-handoff` → `docs/design/**`. The Promote editor's render-aware search note, added to `promote-override-fields-handoff.md` §2 with `promote-editor-search-note.svg` and QA items 2.15 and 3.14. The owner picked option B from the inline mockup on 2026-12-03.
- [x] backend → `{cmd,internal,providers}/**`. `queryFields(ctx)` adds video and Person promotions after the mapping, with the same hint fold and `queryFieldSpec` exclusions; video indexing and `/query/fields` follow from the catalogue. No compiler or schema change.
- [x] frontend → `web/src/**`. `PromoteFieldEditor.svelte` shows the search note, following the render select. QA'd live in Cinémathèque on the stress fixture.
- [x] testing `testing-strategy` → `docs/testing-strategy.md` §42.12. P1–P4 in `internal/api/query_promoted_test.go`; mutation-checked. P5 in `PromoteFieldEditor.svelte.test.ts`.

## Up next — ordered (position = priority)

1. [ ] [—] Typed promotions: let the owner say a promoted field is a number or a date, so `<`, `>` and ranges work (RD8 defers this). Filed as HOLODEX-640 (F46, Relates to this one).
2. [ ] [—] At merge, move HOLODEX-639 to Done by hand if jira-sync doesn't (it's a Story on a keyed branch, so it should).

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-03 · Promote editor search note
- skills: —
- handoff: The Promote editor now has a line under its fields saying how the field will be searched, which changes with the render mode (option B, which the owner picked). The posture moved to feature, adding the design and frontend gates, both ticked. The handoff, SVG, QA checklist, spec P0-13 and testing P5 are all updated, and it passed live QA in Cinémathèque.

### 2026-12-03 · docs sweep
- skills: —
- handoff: Every doc that describes promotions or the query catalogue now says promoted fields are searchable: the provider contract (§4.2 key stability, a §4.7 "Search" table), field-resolution.md's index field lists, promote-override-fields.md, canonical-fields.md, and provider-render-hints.md (which still said promotion was YAML-only). P0-13 now correctly says a provider dropping a key leaves its last value searchable, with a test for it. The PR is still waiting on review.

### 2026-12-02 · spec, build, tests
- skills: code-review, implement
- handoff: Promoted video and Person fields are in the query catalogue and searchable end to end. Spec P0-13/RD8 and testing §42.12 are written, and all three gates are ticked. The PR is open for review.
