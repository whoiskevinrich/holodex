---
key: HOLODEX-39
status: in-progress
profile: full
depends-on: []
release_note: You can now add tags to a person, and see everyone who has a tag on that tag's page.
approved:
  design:
    on: 2026-12-23
    at: 6a2552a1
---

# HOLODEX-39 · Person tags

A person carries tags of their own, from the same tag vocabulary as videos. Done when the owner can add
and remove a person's tags on the person page, a tag's page shows its people, and no existing video
count, search result or file write has changed.

Finding people and videos by a person's tag is slice 2, HOLODEX-684, with its own PR.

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
- Two slices, one PR each. Slice 2 starts after slice 1 merges.
- The built pages match, with the banner's dark fade restored rather than dark boxes behind the labels.
  The fade is left off phones, where it would hide the banner (coordinator, after the live check).

## Slices

Phases: one child session at a time. The coordinator owns this worklog, the spec, architecture and
design docs, `/implement`, `/handoff`, Jira and merging.

### Slice 1 · Tags on a person (this epic, branch `HOLODEX-39-person-tags`)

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

### Slice 2 · Find by a person's tag (HOLODEX-684, own branch and PR)

**Goal:** a tag filter on the People list, and `person:(tag:comedian)` in video search and smart playlists.

**Depends on:** slice 1 merged. **Owns:** `internal/query`, `internal/repo/query_compile.go`, the list
filter code, `web/src/lib/components/sort`, the generated search help, and their tests.

- A parent tag also finds its child tags, as `tag:` does today.
- `person:(tag:comedian age:<40)` tests one person for both conditions.
- Needs a `query-language.md` edit, a filter mockup, and the security check that spec asks for on new
  person conditions.

**Done when:** each spec example matches as written; `tag:comedian` returns what it did before.

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**`
- [x] architecture `architecture` → `docs/architecture/**`
- [x] design `design-handoff` → `docs/design/**`
- [x] backend → `{cmd,internal,providers}/**`
- [x] frontend → `web/src/**`
- [x] testing `testing-strategy`
- [x] security `security-review`

## Up next — ordered (position = priority)

1. [ ] [—] Owner approves merging PR 657 into `main`
2. [ ] [—] After the merge: pin the "Decided in" line in `docs/architecture/entity-relationships.md`
3. [ ] [—] Start slice 2 → HOLODEX-684. The epic is Done only when both have merged

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-23 · session
- skills: write-spec, architecture, handoff, implement, code-review
- handoff: Slice 1 is built, reviewed and compared with the mockup, and every gate is settled. PR 657 waits for green CI and the owner's yes to merge; after that, start slice 2 (HOLODEX-684).
