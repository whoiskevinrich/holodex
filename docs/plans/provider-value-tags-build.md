# Build plan: tags from provider values (HOLODEX-707)

How the build is split between sessions, and the API both halves agree on. What to build is in the
[spec](../specs/provider-value-tags.md) (F100), the
[design](../design/provider-value-tags-handoff.md) and the
[architecture](../architecture/entity-relationships.md#mapped-tags-keep-their-reasons-in-a-ledger-beside-the-tag-links).
The cases to test are in [testing-strategy.md](../testing-strategy.md#66-tags-from-provider-values-f100-holodex-707), section 66.
Where this file and those disagree, they win: stop and ask.

## Slices

| # | Slice | Who | Depends on | Status |
|---|---|---|---|---|
| 0 | Cross into build, draft PR, test plan section, F97 spec edits | Coordinator | plan approved | done |
| 1 | Backend | Child session | 0 | done: `770db526` on `claude/holodex-707-backend-e43155` |
| 2 | Frontend | Child session, at the same time as 1 | 0 | done: `b76b509d` on `claude/holodex-707-frontend-c692b4` |
| 3 | Merge 1 and 2, full checks, security review | Coordinator | 1, 2, owner's yes to merge | done: `2d30a46a` |
| 4 | Browser check against the real backend, fixes | Slice 2's session | 3 | done, nothing to fix |

`HOLODEX-707-provider-value-tags` is the integration branch, and one PR carries everything.

### Slice 1: backend

**Owns** `internal/**`, `cmd/**`.

- Migration 0086: `tag_mappings`, `person_mapped_tags`, `person_tag_removals`, `person_tags.source`. With a down.
- One matcher and one settle function, used by every path below.
- Settling at once: enrich apply, provider clear, decision, curation, person merge, and every refresh. A
  refresh is a click (one provider or all), the person page opening (`refresh-stale`), or the background
  sweep (`internal/enrich/sweep.go`), and each one ends the person's waits.
- Settling in the completeness drain, which never ends a wait.
- Lifecycle: tag rename, merge, delete and deny; person merge; removal and adding back; orphan sweep.
- The person value index widened to every field that can be mapped.
- The API below.

**Done when** every P0 line of the spec that isn't purely visual has a Go test, including "map, then delete,
leaves every person's tags as they were"; `go vet` and `go test` pass on
`./... ./testdata/stressseed` (what `make` runs; it isn't installed here); `/code-review high --fix` is run.

### Slice 2: frontend

**Owns** `web/**`.

- `TagMappingPill`, `TagMappingEditor`, the person page rows, `AutoFieldRows`, the hover card on a person's
  mapped tags, the owner's Tag mappings tab, the extra line in the delete-tag dialog.
- Types and calls in `types.ts` and `api.ts` that follow the contract below.

**Done when** component tests cover every state in the handoff's tables against a mocked API;
`npm run check` and `npm run test` pass; `/code-review high --fix` is run. The browser check is slice 4.

### Slice 4: browser check

Nobody in the stress fixture has a value to map after a reseed. Run `enrich-stub` beside the stress backend and
enrich two people from `alpha`, which gives both the same Nationality. For endings, set Nationality by hand to
"London, England, United Kingdom" on one person and "Belfast, United Kingdom" on another. Then follow section
66.3 of the testing strategy.

Known edges: a merge of two people ends any wait, so the survivor is tagged from what they now show. Someone
with no watchable video keeps their mapped tags after a mapping-file reload, until a refresh or an edit.

## Contract

All `/admin` routes are owner-only. Errors use the usual `{"error": "…"}`. Refused tag names return what
adding a tag to a person returns today (`writeTagResolveError`).

**A match** is `{"field_key", "match_kind": "whole"|"ending", "value"}`. `value` is the text as shown.

**A mapping** is a match plus
`{"id", "label", "tag": {"id", "name"}, "blocked", "tagged"}`. `label` is the field's label, `blocked` means
the deny-list has the tag, `tagged` is how many people have the tag because of this mapping.

| Call | Body | Returns |
|---|---|---|
| `GET /admin/tag-mappings` | | `Mapping[]`, by label, then value |
| `POST /admin/tag-mappings/preview` | a match and `tag_name` | the counts below. Writes nothing, and creates no tag |
| `PUT /admin/tag-mappings` | a match, `tag_name`, `existing: "now"\|"refresh"` | `{"mapping", "tagged_now"}`. Makes the mapping, or changes the one with that match |
| `GET /admin/tag-mappings/{id}/delete-preview` | | `{"lose", "keep", "keep_reason": "manual"\|"other"\|""}` |
| `DELETE /admin/tag-mappings/{id}` | | `{"lost"}`. 404 when it's gone |

**Preview counts:** `{"matches", "already", "more_specific", "removed", "to_tag", "saved_to_files",
"near_miss"}`.

- `matches`: people this match applies to, after more specific mappings take theirs.
- `more_specific`: people whose value fits but who keep a closer mapping's tag. Not in `matches`.
- `already`: matches who have the tag. `removed`: matches the owner took it off.
- `to_tag` = `matches` − `already` − `removed`. When the match is already mapped to another tag, these are the
  people who would move.
- `saved_to_files`: the tag's actor switch is on.
- `near_miss`: an existing tag that a new name looks like, for the "Looks a lot like…" offer. The same
  `EntityRef` as `GET /tags/{id}/near-miss`, whose counts are left out when 0. `null` when the name is already
  a tag or an alias, or looks like none.

With nobody to tag, the page shows no choice and sends `existing: "now"`.

**`GET /people/{id}`**, for the owner only (absent for a visitor):

- `tag_mapping_fields`, beside `person` and `resolved`: one entry per row that can be mapped and has a value:
  `{"field_key", "values": [{"value", "in_force", "options": [{"match_kind", "value", "mapping"}]}]}`.
  `options` lists the whole value, then its endings from longest to shortest. A value that is exactly a mapped
  ending lists that ending too, so `in_force` is always in `options`. `mapping` is the mapping on
  exactly that match, or `null`. `in_force` is the id of the mapping that applies, or `0`. The server works
  out the endings, so the page has no matcher of its own.
- `person.tags[].mapped_from`: `[{"label", "value"}]`, one per mapping that gives the tag. Absent when none.
- `person.tags[].source`: `"manual"` on a tag that has `mapped_from` and that the owner also added. Absent
  otherwise.

**`GET /tags/{id}`**, for the owner only: `tag.tag_mapping_count`, how many mappings point at the tag. Absent
when none.

A save or a delete changes the person on screen, so the page reads `GET /people/{id}` again after it.
