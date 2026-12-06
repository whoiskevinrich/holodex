# Completeness components

Entity Completeness Score UI (F55, ADR-081/082): the facet-first remediation queue and the
per-entity breakdown panel — both consumed across video/person/studio, so they live here rather
than in any single entity-type folder (see the parent `components/CLAUDE.md` classification rule).

| File | Purpose |
|---|---|
| `CompletenessQueueRow.svelte` | One (entity, missing facet) row on `owner/completeness`. Candidate-ready rows show a `ProvenanceBadge` + Apply button that pins the field to the cached candidate's provider; needs-research rows show a Search link (and, for image facets, an Upload link) that navigates to the entity page anchored at that facet's control. A studio row draws `entity/StudioLogoBox size="sm" decorative` (F94: logo first, then icon, then monogram). |
| `CompletenessPanel.svelte` | Per-entity field list on video/person/studio detail pages (F55.13-15): no score, bar or readiness line since F90 P0-6, only a Show fields / Hide fields toggle over the facets, grouped Critical/Nice to have with a status pill per tier (Curated/Provider via `ProvenanceBadge`/Missing/Not applicable), and the video-only not-applicable toggle on the `external_provider_id` row. |

## Rules

- **`facets[].curatable` and `criticality: 'optional'` (F60, HOLODEX-377).** `curatable` is true
  for a plain-text replace field — the shape the media page can hand to an empty `SourceBadge` row
  when a `#field-<canonical>` deep link targets a facet the resolver dropped for being empty and
  undecided; image, long-text and merge fields are never `curatable`. An `optional` facet is
  listed for exactly that reason but is **not** a completeness concern: `CompletenessPanel` groups
  only `critical` / `nice_to_have`, so it never renders one, and the queue API skips it — don't add
  an "Optional" group or count it in "missing".
- **No ring (F90 P0-6).** The list-item ring and its refresh button were removed; a list shows the
  owner's enriched count instead (Table view), and refreshing an entity happens on its own page.
