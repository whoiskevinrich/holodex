# Person components

Person-detail UI: identity (aliases/merge), the headshot/banner/poster image system, and the
gallery/viewer stack. `AliasPanel` is shared by the person, studio, film and tag detail pages; the
image pieces are reused by studio.

| File | Purpose |
|---|---|
| `AliasPanel.svelte` | Owner-curated alternate names (drives search + scan routing); hosts the merge picker and the homonym-collision card. Entity-generic over `EntityKind` (person/studio/film/tag); rename lives on `entity/NameEditControl`. |
| `CoreImageEditButton.svelte` | The owner's Edit overlay on a person's core image slot (banner/poster pill, compact headshot pencil). A `locked` slot (owner-set, so enrichment keeps it — the server's `roles[role].locked`) adds a muted lock and names it in `aria-label`/`title` via `coreEditLabel` (HOLODEX-43). `onremove`, passed only for a filled slot, adds a Remove control beside Edit in the same chrome (icon-only when compact; HOLODEX-610). Renders nothing for visitors. Pinned by `coreImageEditButton.test.ts` (SSR render). Studio's `entity/EntityImageSlot` is a separate control and is not covered. |
| `NationalityFlags.svelte` | Renders a person's nationality flag(s) beside the hero name; renders nothing when none resolve. |
| `PersonAvatar.svelte` | 1:1 headshot — thin wrapper over `PersonImageFrame` fixing the `headshot` role. |
| `PersonBanner.svelte` | Wide 8:3 hero banner over `PersonImageFrame`, with a scroll-driven parallax shift. |
| `PersonGallery.svelte` | Horizontally-scrollable extra-image row; owner can add/promote (via `CropEditor`)/delete/reorder. |
| `PersonGalleryModal.svelte` | Full-page read-only gallery grid, opened from `PersonGallery`'s "Gallery (N)" trigger. |
| `PersonHoverCard.svelte` | The hover card body (F68, HOLODEX-431, design handoff): header block = the profile `<a>` (48 px headshot, display name + `NationalityFlags`, meta line `age · N videos · N films` with absent segments dropped, up to three aliases), then Videos (`#videos`) · Films (`#films`, only when > 0) · `ProviderLinkBadge`s. `card` null = loading (name line + empty frame). Resets `normal-case tracking-normal font-normal` because a trigger can sit inside RelatedShelf's uppercase heading. Mounted only by `PersonLinkChip`. |
| `PersonImageFrame.svelte` | Shared frame backing Avatar/Banner/Poster — builds the cache-busted image URL; server always returns a themed placeholder so there's never a broken-image glyph. A caller that passes `sizes` (the frame's rendered width) gets a `srcset` over the `?w=` tiers (HOLODEX-332); a filled slot only, since the placeholder has no tiers. Full-resolution surfaces (`PersonBanner`) pass none. |
| `personImageSrcset.ts` | `personImageSrcset(url, originalWidth?)`: the 160/320/640 `w` candidates plus the original as the largest (its real width when known, else the 2000px storage cap). Shared by `PersonImageFrame` and the gallery strip/grid thumbs; the viewer and `CropEditor` stay on the original. Pinned by `personImageSrcset.test.ts`. |
| `PersonImageViewer.svelte` | Full-page single-image viewer modal with prev/next, opened from a gallery thumbnail. |
| `PersonLinkChip.svelte` | The one person-link component (F68) and the card's only mount: a thin shell over `entity/EntityHoverChip` (F94), passing `key=person:{id}`, `loadPersonCard` and `PersonHoverCard`. Public API and behaviour unchanged: a **transparent wrapper** — the consumer renders its own `<a>` as children (classes, title, handlers, roving tabindex all untouched) and the chip finds it in the DOM; hover-intent 250 ms, focus opens at once, 150 ms leave grace, Escape/outside click, one card open app-wide (shared with studio cards), `placeCard` placement, nothing under `pointer: coarse` — all in `EntityHoverChip`. `wrapClass` is `relative inline-block` by default, `relative block` for block consumers (PosterTile, search rows). Consumers: film billed chips, `/search` page rows (`SearchResultsPanel` page variant), `RelatedShelf` person title, `PosterTile` via `PeopleGrid`. |
| `PersonPoster.svelte` | 2:3 poster card for the video-credits surface — thin wrapper over `PersonImageFrame`. |
| `PersonPosterCard.svelte` | Poster-grid card for the People index (F93) — `PersonPoster`'s frame + a name/count block below, mirroring `VideoCard`'s title-below-thumbnail layout; conditional border/hover-lift/focus-ring chrome. The caption's count line is the video count alone (the ring was removed, F90 P0-6). |
| `personImages.ts` | `/people/{id}/images` cached per session — the same contract as `personCard.svelte.ts` (one request per person, a rejected promise evicted so a Retry re-requests), added because `api.getPersonImages` had none of its own and the F70 compare panel re-fetched the set on every reopen. Also `stripGallery`, the compare strip's slice rule: gallery minus the headshot, capped at 4, **no `+N`**. Pinned by `personImages.test.ts`. |
| `personCard.svelte.ts` | The person card's loader (F68): `loadPersonCard` (key `person:{id}`, one request per person; failures not cached) and `invalidatePersonCard` after a ring refresh, over the shared cache in `entity/hoverCard.svelte.ts` — where the open latch, `cannotHover`, timing constants and `placeCard` moved in F94 (pinned by `entity/hoverCard.test.ts`). Also read by the duplicates compare panel. |

## Rules

- **The hover card never owns the link (F68).** `PersonLinkChip` wraps the consumer's own `<a>`;
  it does not render one. If a surface's link carries semantics (the film page's dashed pill, the
  search row's `role="option"` + roving tabindex), those survive the wrapper untouched. A new
  surface adopts the card by wrapping its existing link, never by swapping it for a chip-owned one.
- **Card facts come from `GET /people/{id}/card` only** (`api.personCard`), which runs the same
  `personResolve` the profile does — never assemble age/nationality client-side, and never feed
  the card the detail read. Absent keys are absent segments: no "—", no "unknown".
- **The ring inside the card is a sibling of the header link** (F65.8: a button may not nest in
  an anchor); `onrefreshed` invalidates the cache and the chip re-fetches so the card redraws.
