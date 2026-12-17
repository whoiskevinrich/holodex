# Design Handoff — People Images (F25)

**Status**: Proposed
**Date**: 2026-06-16
**Spec**: [People Images (F25)](../specs/people-images.md) · **ADR**: [ADR-038](../architecture/archive/ADR-038-person-images.md) · **System pattern**: [people-images-design-system.md](people-images-design-system.md)
**Theming contract**: [ADR-021](../architecture/archive/ADR-021-frontend-theming-and-skins.md) + [theming.md](theming.md) — **tokens only, QA Cinémathèque.**

> Stack: SvelteKit SPA + Tailwind v4 (CSS-first, `@theme inline`). All values below are **token
> references**, never literals. "Owner" = the ADR-030 capability flag; non-owners never see mutation UI.

---

## Overview

Give people faces. Four image **roles** per person — `headshot` (1:1), `banner` (16:9), `poster` (2:3),
and a free-form `extra` gallery — render across three surfaces (people list, person page, video page).
Empty roles fall back to a **themed + gendered placeholder** (never a broken-image box). The owner can
upload, replace, delete, reorder gallery extras, and **promote** a gallery extra into a core slot with a
zoom/crop step. Everything is built on the shared `.portrait-frame` hook class so the look lives in one place.

## Surfaces & layout

### A. People list (`/people`) — headshot

- Each person card gains a **`PersonAvatar` (1:1)** above the existing name + video count.
- Grid unchanged; the avatar sits in a `.portrait-frame--1x1` well at the card's full width; name/count
  below, existing spacing tokens.
- **Lazy**: only first-viewport avatars `eager`; the rest load on scroll. The frame reserves the square
  so the grid never reflows.

### B. Person page (`/people/[id]`) — banner hero + gallery + owner tools

> **QA revision (2026-06-16):** the hero is a **fixed 270px-tall band** (not a full 16:9 box, which
> over-dominated on wide viewports); the gallery is a **single horizontally-scrollable row** of
> **uniform-height, uncropped** thumbnails (height fixed, width natural — never cover-cropped); gallery
> item controls **reveal on hover/focus** (overlaid on the thumb), not stacked below it; the **Add tile
> accepts multiple files**; reorder is keyboard ←/→ (not drag).

Top-to-bottom:
1. **`PersonBanner`** hero spanning the content width as a fixed **270px-tall** band (cover-cropped), with
   the **`PersonAvatar` (1:1)** overlapping bottom-left (~`size-md`/2 overlap), name + alias panel to its
   right. On empty banner the hero shows the themed placeholder; the page never looks "missing."
2. Existing **Aliases** (F23) and **Enrichment** (F22) panels, unchanged.
3. **`PersonGallery`** — the `extra` images as a **single scrollable row** of uniform-height, uncropped
   thumbnails (see Responsive). Person-page only.
4. **Owner tools** (owner flag only): an upload control per core slot (over the banner/avatar on hover)
   + a gallery **multi-select** "Add image" tile; each gallery item's controls (set-as-headshot/banner/poster,
   delete, keyboard ←/→ reorder) **reveal on hover/focus** over the thumbnail.

### C. Video page (`/media/[id]`) — poster cards

- The existing text "People" chips become **`PersonPoster` (2:3)** cards in a horizontal wrap, each
  linking to `/people/{id}` with the name beneath. Missing poster ⇒ 2:3 placeholder.
- This is the spec'd video-page surface; do **not** also add avatars to credit chips elsewhere.

## Design tokens used

| Token (utility) | Usage |
|---|---|
| `--surface-2` (`bg-surface-2`) | Image well background / placeholder field |
| `--rule` (`border-rule`) | Frame border |
| `--radius` (`rounded-theme`) | Frame corners |
| `--ink` (`text-ink`) | Person name |
| `--muted` (`text-muted`) | Counts, placeholder glyph/label, role captions |
| `--accent` (`bg-accent`/`text-accent`/`text-accent-ink`) | Focus/hover ring, owner action buttons, drag-active |
| `--warn` (`text-warn`/`border-warn`) | Over-cap + upload-error messages (never the accent) |
| `--font-display` (`.skin-title`) | Person name heading |

No new tokens. Flourishes attach to `.portrait-frame` in `app.css`, mirroring `.video-frame`.

## Components

| Component | Variant/Role | Key props | Notes |
|---|---|---|---|
| `PersonAvatar` | headshot 1:1 | `personId, src, gender, name, size, eager` | List card + person header |
| `PersonBanner` | banner (stored 16:9; rendered as a **5:1 band ≤270px**) | `personId, src, gender, name` | Person hero |
| `PersonPoster` | poster 2:3 | `personId, src, gender, name` | Video credits |
| `PersonGallery` | extra | `personId, name, items[], owner` | **Single scroll row** + (owner) add/reorder/promote |
| `PlaceholderImage` | resolved | `role, gender, skin` | Rendered by the frame; programmatic SVG |
| `ImageUploader` (owner) | — | `personId, role` | Dropzone/file-pick; client-validates then POSTs multipart |
| `CropEditor` (owner, P1) | promote | `sourceImageId, targetRole` | Zoom/crop a **copy** to the target ratio |

## States & interactions

| Element | State | Behavior |
|---|---|---|
| Any frame | Loading | Placeholder shown immediately; subtle shimmer on the well; **no layout shift** (box reserved) |
| Any frame | Empty | Themed/gendered placeholder (resting state, not an error) |
| Any frame | Ready | Real image, `object-fit: cover`; URL is version-stamped (`?v=`) + `immutable` cached |
| Any frame | Error (img 404/decoded fail) | Silently falls back to placeholder; **never** a broken-image glyph |
| Core slot (owner) | Hover | Edit/replace + delete affordances fade in over the frame; `--accent` ring |
| Core slot (owner) | Locked (you set it: upload or promoted) | A lock icon joins the Edit control — see [Core-slot lock](#core-slot-lock-owner-view-holodex-43) |
| Upload | In progress | Control disabled + spinner; optimistic frame swap on success |
| Upload | Rejected (type/size/decode) | Inline `text-warn` words (not color-only); nothing written; control re-enabled |
| Gallery (owner) | At the cap (default 20, `PERSON_GALLERY_MAX`; advertised via `/capabilities`) | "Add" tile disabled; an **informational** (not error) note — neutral tokens `text-muted`/`border-rule`/`bg-surface-2`, **never `text-warn`** — reading "Gallery full — {max} of {max}." A full gallery is a *status*, not a failure of the action just taken (the F25.8 fix). The note carries an **"Add anyway"** button that issues an over-cap upload (`allow_over_cap`); the server enforces both the cap and the override. (ADR-043) |
| Gallery item (owner) | Reorder | Keyboard ←/→ buttons (in the hover/focus overlay) move an item one step; persists `sort_order` (no drag) |
| Promote (owner) | Crop | Modal crop editor on a **copy**: drag to pan, **slider or mouse-wheel** to zoom, **rule-of-thirds guide** (fixed to the frame). Save renders the framed crop to a canvas at the target ratio (WYSIWYG) and uploads it as the core role; gallery original untouched. The editor always fits the viewport (see "Crop editor sizing" below) |

### Crop editor sizing (owner view, HOLODEX-676)

![Crop editor fits the viewport](crop-editor-fit-viewport-mockup.svg)

The whole frame and Save are on screen at every viewport height, with no scrolling.

- **Pinned rows**: the title row (title + ✕) and the button row (Cancel, Save as {role}) never
  shrink. The hint, the frame and the Zoom slider sit in the middle region between them.
- **Frame from the height**: the frame takes the height the panel (max 80% of the viewport) has
  left after its pinned rows, hint and slider, and its width follows from the role's ratio. On a
  narrow screen it is the panel's width that binds instead. The frame is centred.
- **Width by role**: headshot and poster use the `sm` panel; banner uses `lg`, so the 8:3 band is
  about 720px wide on desktop rather than 416px.
- **Error**: a save error shows in the button row, left of Cancel (`text-sm text-warn`), so it
  never pushes Save down. A long error wraps beside the buttons; while it shows, the middle region
  may scroll.
- **Very short window** (under about 420px tall): the frame stops shrinking at 8rem tall; past
  that the middle region scrolls and the pinned buttons stay visible.
- Measured at 1366×650: headshot frame 306×306, poster 204×306, banner 720×270; at a 375px phone:
  headshot 303×303, poster 289×433, banner 303×114.

### Core-slot lock (owner view, HOLODEX-43)

![Core-slot lock mockup](core-image-lock-mockup.svg)

A core slot the owner set by hand is kept when the person is re-enriched. The lock makes that
visible, folded into the slot's existing owner Edit control — no separate corner badge, no hover
caption.

- **Locked slot** (headshot, banner or poster you uploaded or promoted): the text Edit pill shows a
  lock icon (`h-3 w-3`, `text-muted`) before "Edit". The headshot's compact 24px pencil button puts
  the same lock beside the pencil; it stays 24px tall.
- **Enrichment-sourced or empty slot**: today's control, unchanged. No provider icon.
- **Visitors**: no change — the Edit control is owner-only.
- **Gallery**: out of scope; gallery images are never locked.
- Icon style matches the page's pencil (outline, stroke 2, `currentColor`). Tokens only: `text-muted`,
  `bg-bg/80`, `rounded-theme`.

## Responsive behavior

| Breakpoint | Changes |
|---|---|
| Desktop (>1024px) | List: existing column count + avatar. Person: banner full-width 5:1 band (≤270px), avatar overlap, gallery is a single horizontally-scrollable row of uniform-height thumbs. Video: poster cards ~`size-lg` wide. |
| Tablet (768–1024px) | Gallery stays a single scroll row; banner is the 5:1 band; avatar overlap reduced. |
| Mobile (<768px) | Gallery stays a single scroll row; avatar drops below the banner (no overlap) or centers; poster cards scroll horizontally. (Owner controls reveal on hover/focus — limited on touch.) |

## Edge cases

- **No images at all** (new person): all three core surfaces show placeholders; gallery shows just the
  owner "Add image" tile (owner) or nothing (viewer). Page reads complete, not broken.
- **Very long name**: truncates to 2 lines with ellipsis under avatars/posters; full name in `title`/`alt`.
- **Non-Latin / accented names**: `alt` + placeholder initials must render real glyphs in the theme's
  display and UI fonts (CJK tofu check).
- **Slow connection**: placeholder-first guarantees immediate paint; real image fades in when ready.
- **Stale cache after replace**: the new `?v=` stamp guarantees the browser fetches the new image; verify
  no old image lingers.
- **Wrong-ratio upload**: stored normalized; `object-fit: cover` crops to the frame — uploader is
  responsible for a sane source crop (except promote, which offers the crop editor).

## Animation / motion

| Element | Trigger | Animation | Duration | Easing | Notes |
|---|---|---|---|---|---|
| Frame | Image ready | Cross-fade placeholder→image | 150–200ms | ease-out | Disabled under `prefers-reduced-motion` |
| Well | Loading | Shimmer sweep | ~1.2s loop | linear | Reduced-motion → static well |
| Owner affordances | Hover | Fade-in overlay | 120ms | ease | Touch → no hover; explicit Edit button |
| Gallery reorder | ←/→ button | Re-fetch + re-render in new order | — | — | No drag; keyed list preserves focus |

## Placeholder system (programmatic SVG)

A resolver maps `(role × gender-bucket)` → an SVG composed from the Cinémathèque palette: a
role-shaped silhouette on `--surface-2`, neutral by default. **Three buckets only**
(`male`/`female`/`neutral`); `nonbinary` and unknown → `neutral`. 9 generated cells; an owner override
dir may replace any cell (F25.14, not built yet). The placeholder URL carries no theme parameter (gender
resolved server-side; a `?skin=` left on an old cached URL is ignored). Placeholders carry `alt="No photo of {name}"` so they read as intentional, not broken.

## Accessibility notes

- **Focus order**: list avatar is part of the card link (single tab stop). On the person page: banner →
  avatar/name → aliases → enrichment → gallery (each gallery item focusable) → owner controls. Crop modal
  traps focus and returns it to the trigger on close.
- **ARIA/roles**: images are `<img>` with meaningful `alt` (person name; placeholders "No photo of …").
  Gallery is a list; owner action buttons are real `<button>`s with `aria-label` (e.g. "Set as headshot",
  "Delete image", "Reorder"). A locked core slot's Edit control names the lock in both `aria-label`
  and `title` — "Replace poster (yours — kept on re-enrich)"; an unlocked slot stays "Replace poster".
  The lock icon itself is `aria-hidden`. Reuse the `EnrichPicker` **roving-tabindex** pattern for any list-select.
- **Keyboard**: upload control is keyboard-openable; gallery reorder offers a keyboard alternative
  (move-up/move-down buttons, not drag-only); crop editor zoom/pan operable by keyboard.
- **Contrast**: placeholder glyph `--muted` on `--surface-2` must hit ≥3:1 (a11y review).
- **Motion**: all transitions respect `prefers-reduced-motion` (as `.video-grid` does today).
