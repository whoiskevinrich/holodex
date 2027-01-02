# Entity components

Entity-generic (person | studio | tag) building blocks: searching for an entity, merging one
into another, and the shared video-list body for an entity's detail page.

Each row says what a file is for and what to know before you edit or reuse it. Props and mechanics
are documented in the component itself. Keep new rows that short.

| File | Purpose |
|---|---|
| `AddPersonButton.svelte` | Opens a people picker from a `PeopleGrid`: a dashed "Add person" tile beside real tiles, a text CTA when the grid is empty. Shared by `PersonPicker` and the person page's similar people. |
| `AttachedChip.svelte` | One already-attached entity at the top of a relationship picker; its `×` is the detach. Renders an `<li>`; the caller owns the `<ul>`, its label and the rule-off. Every relationship picker mounts it: see "Relationship pickers" below. |
| `AlphaIndex.svelte` | The A–Z jump index for the People and Studios lists: a sticky bar from `sm` up, a right-edge rail below. The page mounts it only on the name sort with no search, and pads its rows on the right below `sm` so the rail never covers them. |
| `CategoryPicker.svelte` | Assigns or removes a category for the selected tags, in one step with no confirm because both are reversible. Omit `categories` to search the server as the owner types; pass it only for a short known list (remove mode). |
| `CollisionOfferCard.svelte` | The verdict card when a video edit collides with another video: "View existing video" / "Save anyway, keep both". No merge, because two files can't become one record; for entities use `MergeOfferCard`. Presentational: the caller owns busy, error and the calls. |
| `EntityPicker.svelte` | The merge picker: find another entity, then confirm with both video counts. Never merge silently, and never read a whole entity list here; it searches the server. |
| `EntityPickerDialog.svelte` | Searches the app's own people or studios and hands back a name. It never writes; the caller stages or saves the name. Used by the Extraction tab and `curation/CurationFieldRow`. |
| `EntityVideoMeta.svelte` | The muted video count plus provider-link badges under the title on the person and studio pages. **Don't add a `kind:id` ref chip here** (owner ruling, HOLODEX-374): the handle lives in the API and MCP payloads only. |
| `EntityDetails.svelte` | The Details section of the film and studio pages; it decides which rows a visitor and the owner see. The page leaves out fields it mounts elsewhere (`name`, the film's `description`). Its `SourceBadge` rows are the recorded exception for short values in `routes/CLAUDE.md`. Person Details doesn't use it, because its fold and bio header differ. |
| `EntityHoverChip.svelte` | The one hover-card trigger, under `person/PersonLinkChip`, `StudioLinkChip`, `TagLinkChip`, `TagSuggestions` and `rename/FileNameRow`. A transparent wrapper: the consumer keeps its own `<a>` as children, or names another trigger with `trigger`. It opens nothing under a coarse pointer, so the link alone must be enough. Set `describe={false}` when the trigger's own text already says what the card does. |
| `hoverCard.svelte.ts` | Shared hover-card plumbing: the per-session card cache, the one-card-open latch, the timings and `placeCard`. Cache keys carry the kind (`person:7`, `studio:7`). A new kind adds its own loader over `loadCard`, as `studioCard.ts` does. |
| `EntityImageSlot.svelte` | Upload, replace or remove one single-image role (film, studio, tag). Use `fit="cover"` only as "Frame follows source aspect" below allows. Only the monogram has a plate; don't put one under an image. Pass `halo` where the owner chooses the halo; without it a contained image always wears one. Person images keep their own components (`person/PersonGallery.svelte`), which have a gallery, dedup and promote. |
| `EntityVideos.svelte` | The body of the person, studio and tag pages: the page's `hero`, then a sortable, searchable whole-list grid read from `GET /media` with the caller's `facet`. Mount it only once the entity has loaded, and keep it mounted across reloads. Bump `refreshKey` after a change to the set. **It owns sort, the title search, scroll restore and the `#videos` / `#films` landing, so pages don't add their own.** Don't put a video list back on the entity detail endpoints. |
| `FilmsRow.svelte` | The Films shelf under the video grid, passed as `EntityVideos`' `footer`. The caller gates on `films_enabled` and a non-empty list. A tile is a video card's sibling, not a chip: its size comes from `.films-shelf` (app.css) and the grid's own density, so the two rows line up. The monogram is only the empty state; draw `poster_url` when there is one. |
| `MergeCanonicalDialog.svelte` | Step two of a multi-select merge, "Keep which name?"; the rest fold into the survivor. Shared by `/people` and `/tags`. |
| `DisplayNameLine.svelte` | The owner-only line under a person, studio or film heading: "In files as …" with the name's `SourceBadge` when the shown name differs from the record, else a quiet "Display as…" link. Visitors see only the heading (owner ruling). This line is "Display as", a decision in the database; the pencil beside the heading is "Rename in files". **This is the name field's one mount: never put it in a page's field list too.** |
| `MergeOfferCard.svelte` | The verdict card when a name matches another entity exactly: merge it in, or keep separate. Presentational: the caller owns busy, error and the calls. For videos use `CollisionOfferCard`. |
| `NameEditControl.svelte` | The docked-pencil inline edit for a heading or a single-line value (names, the video title, the film's year). **Mount this instead of copying its `name-edit-row` / `name-edit-pencil` classes.** Pass `as` and `editLabel` when the value isn't the page heading, and `editValue` when the heading shows something other than the record. With `multiline`, give it a full row while editing (`has-[form]:basis-full` on the wrapper) or the field is clipped. `trailing` has its own rule below. |
| `PeopleGrid.svelte` | The People / Cast section, including its own visibility. Editing appears only when the owner's page passes `attach` and `detach`, or its own `add` control. Tiles are a fixed width so they line up with the Films tiles beside them; for another size add a prop, don't fork. |
| `PersonPicker.svelte` | Adds and removes a video's people. Mounted by `PeopleGrid`, not by pages. Each result has an Actor / Director toggle, and the dialog stays open after each change. It has no `verdict` prop: on a conflict it closes and the page shows `CollisionOfferCard`, because the grid's remove button shares the same calls. |
| `SimilarPeoplePicker.svelte` | The add dialog of a person's "Similar to" section. A sibling of `PersonPicker`, not a mode: a link has no role, and nothing here creates a person. Mount it **outside** `PeopleGrid`, or the first add drops the search. |
| `PickerShell.svelte` | The shared header and close button for picker dialogs here and in `film/`, on `shared/Modal.svelte`. Pick a width with `size`; don't pass width or padding classes. |
| `StudioLogoBox.svelte` + `studioLogo.ts` | The one studio image box: logo, else icon, else monogram. **Don't inline the box or its caption rule; mount it and bind `wordmark`.** A wide logo already says the name, so the caller hides the text beside it and the box's `alt` carries the name: announced once, never twice. Pass `decorative` when the name is always written beside it. Images sit bare, with a halo only where the owner turned it on; only the monogram has a plate. `size="card"` is for the hover card only. |
| `StudioHoverCard.svelte` | The studio hover card's body. Mounted only by `StudioLinkChip`. Its layout matches `person/PersonHoverCard` on purpose. |
| `StudioLinkChip.svelte` | Wrap a studio link in this to give it the hover card. Never on the nav search dropdown or the studio's own page. |
| `studioCard.ts` | The studio card's cached loader, over `hoverCard.svelte.ts`. Card facts come from `GET /studios/{id}/card` only. |
| `StudioLinkCard.svelte` | Read-only studio display for the media and film pages: logo box, name, video count. A wide logo drops the name and count (the `StudioLogoBox` caption rule). The page wraps it in `StudioLinkChip` and mounts the edit control beside it. |
| `StudioListRow.svelte` | One `/studios` list row, with the same caption rule as the card. The hover chip wraps the **whole row**, never the `<a>` alone, or the row stops navigating from its padding. |
| `StudioPicker.svelte` | Changes, adds or clears a video's studio on the media page. Pass `linked` and `clear` to get the Linked now section. A conflict shows in the caller's `verdict` snippet. The film page uses `film/FilmStudioCascadeDialog` instead. |
| `TagLinkChip.svelte` | One tag chip. Passing `onremove` makes it the owner's chip, so there is no `isOwner` prop; `marked` is the owner's chip without a `×`. Adding a tag is `TagAddInput`'s job. |
| `TagSourceCard.svelte` | The hover card saying where a tag came from and whether the file has it. Mounted by `TagLinkChip` and `TagSuggestions`. `aria-hidden`, so the mount must say the same in hidden text. The words come from `#lib/tagSource.ts`; don't spell them elsewhere. |
| `ActorTagList.svelte` | "Saved to the file from actors" on the media page, owner only and read-only. Lists only tags shown nowhere else on the page, so each tag appears once. The page draws the divider above it. |
| `TagEditor.svelte` | The tags on one video or person, with the owner's add form. The caller keeps the heading and chip order, and mounts it in `{#key id}` so moving to another entity closes the form. With `onmove` the tags split into Always and Suggested. A control beside it that changes the same tags goes through `run()`, to share its busy state and error line. |
| `TagFileGlyph.svelte` | The glyph for whether a tag is, or will be, on the file. `aria-hidden`: whatever mounts it says so in words. |
| `TagSuggestions.svelte` | "Suggested from *actor*" on the media page, owner only: one row per actor, add or dismiss each tag. |
| `TagsTakenOff.svelte` | "Not on this video" on the media page, owner only: the actors' Always tags the owner took off, each with **Put back**. |
| `TagHiddenReason.svelte` | Why a tag's count leaves videos out (" · 3 missing · 2 in trash"). Owner only, and the caller gates it. Don't re-spell the reason elsewhere. |
| `TagDeleteDialog.svelte` | The delete-tag confirmation, shared by `/tags` and the tag page. "Also deny" starts ticked exactly when a file carries the tag, because a rescan would bring it back. The caller decides what happens next. |
| `TagAddInput.svelte` | The add-tag text input with suggestions, mounted by `TagEditor` and `curation/TagMappingEditor` (`onpick` takes a name without adding it). Enter takes the typed text or the highlighted row; Tab takes a suggestion. It searches the server, never the whole tag list. The caller owns the add, its errors and the buttons. A text combobox: see "Keyboard lists" below. |
| `PosterTile.svelte` | The 2:3 poster tile shared by the media page's Films row and `PeopleGrid`. The two rows sit side by side, so change size or hover here, once. Pass `onRemove` for the owner; the badge stays a sibling of the `<a>`, never inside it. `personId` adds the person hover card; film tiles never set it. |
| `QueryHelp.svelte` | The search help. Built from `GET /query/fields`; **never hard-code a field list here.** Mounted by `QuerySuggestPanel` and the nav box's recent-searches dropdown, which own the open state and the toggle. |
| `QuerySuggestPanel.svelte` | The panel under a query-language search box: suggestions, or the refused query with its error and fixes. Mounted by the nav box and `sort/QueryField`. Show the query as text, never `{@html}`. A text combobox: see "Keyboard lists" below. |
| `SearchResultsPanel.svelte` | Grouped, tabbed search results, shared by the nav dropdown and `/search` through `variant`; don't fork it. Only the `page` variant puts hover cards on its rows, never the dropdown. `showResults={false}` keeps just the tabs while a page filters its own grid. |

## Rules

### Relationship pickers: attached chips on top, the chip's × is the detach

`PersonPicker` and `StudioPicker` are siblings on the same media page, and
`film/FilmStudioCascadeDialog` mirrors `StudioPicker` on the film page, so all three must stay one
idiom (HOLODEX-493, [studio-detach-handoff.md](../../../../../docs/design/studio-detach-handoff.md)):

- What's attached renders **at the top** of the picker as **attached chips**: mount
  `AttachedChip.svelte` (`rounded-full border-rule bg-surface-2 px-2 py-0.5 text-xs text-ink`, name
  `max-w-[10rem] truncate`, a muted `×` button that turns accent on hover and shows `…` while
  busy). Never hand-copy its markup.
- **Removing a chip is the detach.** Don't add a separate Remove button, a footer action, a
  "None"/"No studio" candidate chip or a confirm step. The candidate chips are *sources*, and
  "none" isn't one.
- A studio picker (`StudioPicker`, `FilmStudioCascadeDialog`) labels the section **Linked now** and
  rules it off (`border-rule`) from the source chips below, because the two chip rows look alike.
  `PersonPicker` and `SimilarPeoplePicker` need neither.
- What a `×` *commits* may differ (one video vs. the film cascade); what it *looks like* may not.
- A change to the chip's size, target or glyph is a change to `AttachedChip`, and so lands in
  every picker at once.

- **`NameEditControl`'s `trailing` slot is for content that never needs to wrap** (a flag row, a
  short badge). Its at-rest heading row is deliberately `flex` *without* `flex-wrap` — HOLODEX-356:
  the name breaks words and the pencil stays docked — so anything in that slot can only take width
  *from* the heading; a wrapping pill there squeezed a four-letter title to one letter per line at
  375px (HOLODEX-377). Content that should drop beneath the title when it doesn't fit goes in a
  flex-wrap row the *page* owns around the control (media page's edition pill is the model: the
  control in a `min-w-0 max-w-full` item, the pill `shrink-0 max-w-full wrap-anywhere`).

### Keyboard lists: roving tabindex in pickers, aria-activedescendant in a text combobox

A picker *dialog*'s result list (`EnrichPicker`, `CategoryPicker`, `SearchResultsPanel`) uses roving
tabindex, so Tab reaches the results. A *text input* whose list only suggests — `TagAddInput` — uses
`aria-activedescendant` instead, because focus has to stay in the input while the owner types
(owner-approved exception, HOLODEX-519 D3). Its options are not focusable, and the keyboard lives on
the input, which is why the option `<li>`s carry `svelte-ignore a11y_click_events_have_key_events`.
Don't "fix" either one into the other.

In both kinds, and in any list whose highlight the keyboard acts on, a row takes the highlight on
`onmousemove`, never `onmouseenter`. The browser also fires `mouseenter` when a row appears under a
resting pointer, and Enter or Tab would then take that row (HOLODEX-712, HOLODEX-713). Add a new list
to `components/restingPointer.svelte.test.ts`.

### Frame follows source aspect, never config or role name

Never cover-crop an image into a frame its source can't fill. An image's aspect ratio is a
property of the *bytes*, not of the role it was stored under or a config flag the viewer set.
This has been decided twice, both times after shipping the defect (HOLODEX-385/386, 2026-09-15):

- `card_layout: poster` forced *video* cards (scene thumbnails — frame grabs, inherently
  wide) into a 2:3 frame. Only ever looked right when the thumbnail was secretly the film's
  cover art. Removed by HOLODEX-385; the films index owns poster-shaped cards.
- A provider sidecar emitted the film *poster* under the `banner` kind; `EntityImageSlot`
  `fit="cover"` in an 8:3 band then showed a cropped slice of portrait art. HOLODEX-386 refuses
  a portrait image for the landscape role at ingest rather than removing the band.

So: `fit="cover"` is for a slot whose ratio *deliberately* differs from art of a *known*
aspect (a ~16:9 backdrop in an 8:3 band). If the source aspect is not guaranteed by a check
upstream — ingest refusal, upload validation, or a `naturalWidth`/`naturalHeight` gate —
use `contain`, or don't render the frame at all. Don't add a layout flag to paper over a
mismatch; fix the source or the gate. When a frame has nothing that fits it, render nothing
(F25.30's "no band when empty") rather than a plate or a crop.
