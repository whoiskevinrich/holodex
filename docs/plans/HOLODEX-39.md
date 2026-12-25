---
key: HOLODEX-39
status: in-progress
profile: full
depends-on: []
release_note: You can now add tags to a person, and see everyone who has a tag on that tag's page.
approved:
  design:
    on: 2026-12-23
    at: 63a4d698
---

# HOLODEX-39 · Person tags

A person carries tags of their own, from the same tag vocabulary as videos. Done when the owner can add
and remove a person's tags on the person page, a tag's page shows its people, and no existing video
count, search result or file write has changed.

Finding videos (slice 2, HOLODEX-684) and people (slice 3, HOLODEX-689) by a person's tag have their own PRs.

**Design package:** [person-tags.md](../specs/person-tags.md) ·
[entity-relationships.md, "Person tags are their own join"](../architecture/entity-relationships.md) ·
[person-tags-handoff.md](../design/person-tags-handoff.md) + SVG

## Decisions (owner, 2026-12-23)

- Tags sit in the person header's right-hand column, above the bio.
- For now, a person's tag doesn't make their videos match: `tag:x`, video counts, smart playlists and
  genre writeback ignore it. The owner expects to change this later, so the spec states it as current
  scope, not a permanent rule. Person tags stay in their own table and are never copied into
  `video_tags`, so a later change can read them through a video's credits with no data to undo. Nothing
  else is built for it now; it is HOLODEX-685.
- One PR per slice, each starting after the one before it merges. Finding by tag became two slices on
  2026-12-24, when the owner chose a typed query on the People page over a dropdown in its Filters panel.
- The built pages match, with the banner's dark fade restored rather than dark boxes behind the labels.
  The fade is left off phones, where it would hide the banner (coordinator, after the live check).

## Slices

Phases: one child session at a time. The coordinator owns this worklog, the spec, architecture and
design docs, `/implement`, `/handoff`, Jira and merging.

### Slice 1 · Tags on a person (merged 2026-12-23, PR 657, `63a4d698`)

**Goal:** add, remove and show a person's tags; show a tag's people.

**Owns:** `internal/db/migrations/0083_*`, `internal/repo`, `internal/api`, `internal/model`,
`web/src/routes/people/[id]`, `web/src/routes/media/[id]` (moving the tag form out only),
`web/src/routes/tags`, `web/src/lib/components/entity`, `web/src/lib/api.ts`,
`web/src/lib/types.ts`, and their tests.

- `person_tags (person_id, tag_id)`, both cascading on delete. No `source` column: every row is the owner's.
- `POST /people/{id}/tags` and `DELETE /people/{id}/tags/{tagID}`, owner only, through the shared tag
  resolver, so aliases, the deny-list and spelling rules apply unchanged. Visitors see tags read-only.
- Extract the video page's add-tag form (input, near-miss offer, errors) into one component both pages use.
- Tag page: a People row and a people count. `/tags`: a tag used only by people says so, not a bare 0.

**Existing behaviour that must account for person tags:**

| Where | What must hold |
|---|---|
| Unused-tag cleanup (`orphans.go`) | A tag on a person is never swept. Removing its last use restarts the 30 days |
| Person cleanup (`orphans.go`) | A person with tags holds owner data, so is never swept |
| Merging people or tags (`identity_ops.go`) | The survivor keeps both sides' tags, without duplicates |
| Deleting a tag (`TagDeleteDialog`) | The dialog says how many people lose it |
| Completeness triggers | Tagging a person never queues videos for a re-score |

**Done when:** each row above has a test; Go and web suites pass; the owner confirms the built page
matches the mockup.

### Slice 2 · Videos by a person's tag (HOLODEX-684, merged 2026-12-24, PR 662, `eeb339a3`)

**Goal:** `person:(tag:comedian)` in video search and smart playlists
([F87 P0-15](../specs/query-language.md)).

**Depends on:** slice 1 merged. **Branch:** `HOLODEX-684-person-tag-search`, which holds the design docs
for slices 2 and 3.

**Owns:** `internal/query`, `internal/repo/query_compile.go`, the parse, field-list and suggestion
endpoints in `internal/api`, the smart-playlist ref rewrite, `web/src/lib/query.ts`,
`web/src/lib/queryAssist.svelte.ts`, `web/src/lib/components/entity/Query*`,
`docs/testing-strategy.md`, and their tests.

**Done when:** every P0-15 line has a test; `tag:comedian` returns what it did before; Go and web suites
pass; the security review of the new condition is done; handoff QA item 15 passes.

### Slice 3 · People by tag on the People page (HOLODEX-689, own branch and PR, in build)

**Goal:** a Tag query typed on the People page filters that list ([F87 P0-16](../specs/query-language.md)).

**Depends on:** slice 2 merged, because it reuses the bracket's parser and compiler.

**Owns:** `GET /people` and `NamedListFilter`, `web/src/routes/people/+page.svelte`,
`web/src/routes/+layout.svelte`, `web/src/lib/navSearch.svelte.ts`, `web/src/lib/entityFilters.svelte.ts`,
the People schema in `web/src/lib/listState.ts`, `docs/testing-strategy.md`, and their tests.

**From slice 2:**

- The parser has no way to start inside a bracket; `parser.inPerson` must begin true. It also accepts
  other Person fields there, so P0-16 needs its own `tag`-only check.
- A bracket of Tags alone isn't owner-only (`OwnerOnly` is false), so the visitor refusal on
  `GET /people?expr=` is a separate check before parsing.
- `personTagClause`, `personCond` and `person()` in `query_compile.go` hard-code `vp.person_id`. Make it
  a parameter. `NamedListFilter.TagID` builds the same SQL for one Tag and could share it.
- `GET /query/person-tags` already gives suggestions with people counts, but `queryAssist` calls it only
  inside a bracket. `newPersonTagFixture` in `query_person_tag_test.go` is a ready test library.

**Done when:** every P0-16 line has a test, including the visitor refusal; People results equal
`person:( … )` for the same conditions; handoff QA items 16 to 18 pass; the owner confirms the built page.

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**`
- [x] architecture `architecture` → `docs/architecture/**`
- [x] design `design-handoff` → `docs/design/**`
- [x] backend → `{cmd,internal,providers}/**`
- [x] frontend → `web/src/**`
- [x] testing `testing-strategy`
- [x] security `security-review`

## Up next — ordered (position = priority)

1. [ ] [—] Integrate slice 3: check the build, owner's look at the page, merge → HOLODEX-689
2. [ ] [—] After that merge, move HOLODEX-39 to Done by hand, with any child CI left behind

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-24 · session
- handoff: Slice 2 merged as eeb339a3 (PR 662). Slice 3 (HOLODEX-689) is being built in a child session. Next: check its report and integrate it, then close the epic.

### 2026-12-23 · session
- skills: write-spec, architecture, handoff, implement, code-review
- handoff: Slice 1 merged as 63a4d698 (PR 657). Next is slice 2 (HOLODEX-684), on its own branch: write the spec edit and show the owner a filter mockup before any build.
