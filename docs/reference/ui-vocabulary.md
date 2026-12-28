# UI Vocabulary

Shared words for talking about owner/visitor rendering, field controls, and the ways they
drift apart. Use these when asking for a change so the request names the mechanism, not just
the symptom — "owner and visitor should have parity on the bio" says what to check; "make the
bio look the same" does not.

Each term links to where it is load-bearing. If a term here and the rule it points at ever
disagree, the rule wins — fix the entry.

## Audiences and branches

**Owner / visitor.** The two audiences every detail page serves. A *visitor* sees a data point
whenever a value exists; the *owner* additionally gets the controls to change it. The gate is
`{#if isOwner || hasValue}`, never a bare `{#if isOwner}` around content.
→ [`web/src/routes/CLAUDE.md`](../../web/src/routes/CLAUDE.md) § "Visitor vs. owner is a
control gate, not a content gate"

**Owner branch / visitor branch.** The two arms of an `{#if isOwner}`. The rule: the *value's
rendering sits outside the owner branch*; only chrome goes inside one.
→ same section

**Parity.** Same field, same computed rendering — font, line-height, colour, clamp — for both
audiences. A testable claim, not a vibe: the harness assertion is
[HOLODEX-366](https://whoiskevinrich.atlassian.net/browse/HOLODEX-366).

**Drift.** Two renderings of one thing that were once the same and quietly stopped being.
Co-location does **not** prevent it — the media Overview had owner and visitor five lines apart
in one file and still diverged (HOLODEX-365). What prevents it is one rendering of the value,
unconditional.

**Deliberate split vs. drift.** Before "fixing" a divergence, look for the written decision. The
film page's description was a deliberate split (visitor in the header, owner in Details, reasoned
in a comment) that *became* drift the moment the sibling media page decided the opposite
(HOLODEX-363), and was converged in HOLODEX-364.

## Content and chrome

**Value vs. affordance** (industry: *content vs. chrome*). The value is what the field says; the
affordance is the control that lets the owner change it — pencil, badge, chip row, picker.
"Chrome" is the furniture around the content, as in "browser chrome". *Gate the affordance,
never the value.*
→ [`web/src/routes/CLAUDE.md`](../../web/src/routes/CLAUDE.md)

**Value-owning control.** A control that renders the value itself at rest — `SourceBadge` does
(value span + `ProvenanceBadge`, then the chip row on click). By construction it gives the owner
a private typography, so it cannot be the owner branch of anything a visitor also sees. Fine on
the Metadata list, where both audiences see the same rows.
→ [`web/src/lib/components/curation/CLAUDE.md`](../../web/src/lib/components/curation/CLAUDE.md)
`SourceBadge` row

**Decision / display separation.** The opposite shape: the value renders once, unconditionally,
and the decision control is a separate thing a pencil opens — `SourceEditModal`. Use it on any
visitor-visible block.
→ `curation/CLAUDE.md` `SourceEditModal` row;
[person-detail-bio-header-handoff.md](../design/person-detail-bio-header-handoff.md)

**Knob.** A styling prop that makes a rule opt-in per call site. `ExpandableText` had a `tone`
knob defaulting to ink; one of three call sites set it, so "muted prose" was true on one page.
*Enforcement by subtraction*: a component with no knob **is** the rule; one with a knob is a
suggestion. Layout-fit props (`lines` 4/5) are not knobs — they answer "how much space is
there", not "what does this look like".
→ [`web/src/lib/components/shared/CLAUDE.md`](../../web/src/lib/components/shared/CLAUDE.md)
`ExpandableText` row

**Long prose** / `long_text`. `long_text` is the field type in the mapping registry
([canonical-fields.md](canonical-fields.md)); *long prose* is the UX word for what it looks
like — bio, overview, description, comments. One look, everywhere, for everyone: muted
`text-sm leading-relaxed`, clamped, with the expand chevron. It is `ExpandableText`, no
exceptions.
→ `shared/CLAUDE.md`

## Control patterns (by name)

**Chip row.** `SourceBadge`'s inline expansion: a roving-tabindex radio row of `CurationChip`s
with staged selection + Confirm/Cancel. The Tier-2 default for scalar fields.
→ [two-tier-field-editing-handoff.md](../design/two-tier-field-editing-handoff.md)

**Hover card.** A transient, non-modal preview anchored to an entity link: opens on
hover-intent or keyboard focus, closes on leave / Escape / outside click, never on touch, one open
at a time; the link inside stays the navigation and the card adds facts plus a few links beside
it. It is *chrome around a link*, not a control — nothing in it edits. First instance: the person
hover card (F68, `person/PersonLinkChip` + `PersonHoverCard`); the studio hover card (F94,
`entity/StudioLinkChip` + `StudioHoverCard`) rides the same trigger, `entity/EntityHoverChip`.
The video page's File name row (F86) opens the same card from an action or a state instead of an
entity link. Its card explains that action and is the one hover card that may hold an action of its
own (Undo rename).
→ [person-hover-card-handoff.md](../design/person-hover-card-handoff.md) ·
[studio-hover-card-handoff.md](../design/studio-hover-card-handoff.md)

**Pencil + modal.** A pencil in the field's heading opens `SourceEditModal` — one full-width
radio row per candidate source plus a Custom textarea. The pattern for `long_text` (Person bio,
media Overview).
→ [person-detail-bio-header-handoff.md](../design/person-detail-bio-header-handoff.md)

**Docked pencil.** `NameEditControl`: at rest identical to the visitor's view; on owner
hover/focus a low-opacity pencil brightens and opens an inline edit. Page headings, the Video
title, the Film year.
→ [`web/src/lib/components/entity/CLAUDE.md`](../../web/src/lib/components/entity/CLAUDE.md)
`NameEditControl` row; [unified-name-edit-handoff.md](../design/unified-name-edit-handoff.md)

**Display as / Rename in files.** The two verbs on a Person/Studio/Film heading (F60 RD10).
*Display as* is the name field's chip row on `DisplayNameLine` — the "In files as `<canonical>`"
line under the heading, shown only when the resolved spelling differs (a quiet **Display as…**
link stands in for it when no decision is standing). *Rename in files* is the docked pencil,
unchanged, prefilled with the canonical value — and, once a decision stands, the record spelling
on the "In files as" line opens that same form. Two existing affordances, no new buttons; the
canonical column is never written by a display decision.
→ [entity-identity-card-handoff.md §4](../design/entity-identity-card-handoff.md);
[ADR-096](../architecture/archive/ADR-096-entity-identity-card.md) D5

**List toolbar.** The one row every list page (Media, People, Studios, Films, Tags) puts above its
data: `[Sort] [Reroll?] [Filters?] ··· [View?] [⋯?]`. It never wraps, and an empty slot renders
nothing. Active filters sit under it as a one-line chips row, then the `aria-live` count line.
- It holds sort, filters and view state for the list. Page-level actions (Merge people, Manage
  tags, Save as playlist) go in `⋯`, never as extra buttons.
- A select or manage mode replaces the row in place: the **mode bar**, via its `mode` slot. The
  mode bar never stacks above the row.
- Below `sm` the controls go icon-only, Filters becomes a bottom sheet, and the A–Z index becomes
  a right-edge rail.

→ `sort/ListToolbar.svelte`; [list-toolbar-handoff.md](../design/list-toolbar-handoff.md);
state model [ADR-114](../architecture/archive/ADR-114-list-state-model.md)

**Scope chip.** A chip in the list toolbar's chips row that narrows a list to one entity, e.g.
"Studio: Foo" or "Tag: bar". It's reached from that entity's own page, not picked from a filter
field.
- It shares the chips row with filter chips but is a separate `kind` on `FilterChip`. It carries
  the entity's name and a ✕, and removing it widens the list back.
- It is how Media narrows by person, tag, studio or category (the `person`, `tag`, `studio_id`
  and `category` params, spec R5). No entity picker is added to the Filters panel.
- It lives in the URL like every filter (ADR-114), so it survives Back and is never saved.

→ `sort/FilterChip.svelte`; [list-toolbar.md](../specs/list-toolbar.md)

**Text CTA.** The owner's affordance for a value that isn't there yet. It's `btn-quiet px-3 py-1.5
text-sm`, labelled `+ Add <noun>` (or `+ Set <noun>` for a single scalar), muted, and never accent.
It's the same on every surface whatever shape the value takes once filled. On the media page that
covers Overview, Part, Tags, Playlists, Films, People and Studio.
→ `.claude/rules/frontend-theming.md`; HOLODEX-490

**Ghost slot.** The one exception to the text CTA: an empty *image* slot drawn dashed at the
image's own footprint, such as a poster tile among real poster tiles, the Person banner band or
`EntityImageSlot`. An image reserves layout, but text and pills don't, so a dashed pill standing in
for a missing value is drift, not a ghost slot.
→ `.claude/rules/frontend-theming.md`; HOLODEX-490

**Attached chip.** What a relationship picker shows at its top for each entity already attached:
a `rounded-full` chip with the name and a muted `×`, and the `×` *is* the detach. It's shared by
`PersonPicker` (People), `StudioPicker` (Studio) and the film page's `FilmStudioCascadeDialog` (the
last two under a **Linked now** label ruled off from the source chips). It's not a candidate chip: candidates are sources, and "none" is never one, so
there's no "No studio" chip, remove button or footer action.
→ `web/src/lib/components/entity/CLAUDE.md` "Relationship pickers";
[studio-detach-handoff.md](../design/studio-detach-handoff.md); HOLODEX-493

**Removed disclosure.** The owner's way back to values they removed from a multi-value field: a
quiet **Removed (N)** toggle after + Add, which opens a second line of dashed, muted chips, each with
an always-visible Restore. It's absent when nothing is removed, and visitors never see it.
→ [source-choices-restore-handoff.md](../design/source-choices-restore-handoff.md); HOLODEX-69

**Folded choice.** One source choice standing for several sources whose values match once case,
spacing and punctuation are ignored. It reads `·file + provider-1` on a chip and
`RECORD + PROVIDER-1` on a modal row, and shows the baseline's spelling.
→ [source-choices-restore-handoff.md §2](../design/source-choices-restore-handoff.md); HOLODEX-138

**Deep-link anchor.** `id="field-<canonical>"` on the block that renders a field, so the
completeness queue can jump to it. Must be unique on the page and must exist whenever the queue
could point at it — a viewport-keyed second render is a bug, not a layout choice.
→ `media/[id]/+page.svelte` `hasPageAnchor`; HOLODEX-363 worklog

## Field model

**Tier-1 / Tier-2 field.** Tier-1 = identity fields with their own flow and collision handling
(name/title via `NameEditControl`, studio via `StudioPicker`, people via `PersonPicker`).
Tier-2 = every other replace field, handled by the standard decision control (chip row, or
pencil + modal for `long_text`).
→ [two-tier-field-editing-handoff.md](../design/two-tier-field-editing-handoff.md);
[ADR-051](../architecture/archive/ADR-051-per-field-source-of-truth-decisions.md)

**Adoption vs. precedence.** ADR-090's two layers. *Adoption*: should this candidate enter the
shadow store at all (transient, review queues). *Precedence*: which stored source wins this
field (standing, the decision controls above). Every control in this document is a precedence
control. Never put a competing provider value in an adoption row. On any entity page, adoption is
reachable inline (the same resolve path as its `/owner` queue), and an adopted value visibly lands
in the field list with its provenance badge, with no further owner action.
→ [field-resolution.md](../architecture/field-resolution.md)

**Applied vs. on file.** The two columns a writeback surface shows for a video field: *applied*
is the resolver's winner (decided or not); *on file* is the `·file` candidate — the tag value the
file itself carries. A row is interesting exactly when the two differ; provenance is a label, never
a reason to open a row. Sources are the *candidates* the owner picks from to change what is
applied, so the writeback dialog's chooser is the field's chip row (or stacked rows for
`long_text` — and for any field whose candidate a chip would truncate, HOLODEX-434) and the
Write button is its Confirm.
→ [writeback-cockpit-handoff.md](../design/writeback-cockpit-handoff.md); HOLODEX-400

**Golden record.** Holodex's own source of truth for an entity — baseline + enrichment shadow +
standing decisions, as the resolver resolves them. Only the *mapped* subset of it (a
`write_target` for the video's container) can reach the file; the rest lives in Holodex alone.
A decision on an unmapped field is still a golden-record edit. The writeback dialog is the
cockpit for the whole record and names, per row, which destination Write will touch: the file
(`↧`), Holodex only (cylinder), or nothing.
→ [writeback-cockpit-handoff.md](../design/writeback-cockpit-handoff.md) §"The golden record has
two destinations"; HOLODEX-400

**Cleared field.** A replace field the owner decided has *no value*. The source is still the owner
(`manual`) and the value is empty. It's never a source of its own, and never a placeholder written
to the file. It's recorded only by an explicit `clear` request, never inferred from an empty Custom
submit. Writeback turns it into a tag *deletion*. In the UI it's the empty state of the field's
control (for Studio, an empty Linked-now section), never a "None" chip.
→ [ADR-120](../architecture/archive/ADR-120-owner-cleared-field-decision.md); HOLODEX-493

**Baseline.** The entity's own record — the file layer for videos (`baselineKey='file'`), the
row for persons/studios (`'record'`). Enrichment is an additive shadow over it; the resolver is
the only merge point.
→ [ADR-033](../architecture/archive/ADR-033-metadata-source-plugins.md), ADR-051

## Translations

Plain phrasings the owner has used, and the term each landed on. Append here whenever a request
is translated into a term (`.claude/rules/ui-vocabulary.md`, translate / link / record);
the phrasing is kept as said so the next reading of it is consistent.

| Owner said | Term | What that changes about the work |
|---|---|---|
| "explore the language for potential disconnects between 'changes' and 'decisions'" (2026-12-17) | **decide** (a choice not yet made) vs **write** (a picked value the file lacks) | *Change* leaves the writeback surface; the page button reads "Write N to file" and the dialog groups read To write / To decide · N / Other values on offer — HOLODEX-675, [decide-vs-write-handoff](../design/decide-vs-write-handoff.md) |
| "recording a choice and selecting for writeback should be done at the same time … there is confusion around what's decided and written to disk" (2026-12-28) | **decide** and **write**, one pick | an undecided row in the writeback dialog opens with nothing chosen; one click decides and selects it, each row says what Write will do in words, and Write saves and queues together — HOLODEX-699 |
| "provide a way to manually delete the tag in the tag maintenance list and tag details page" (2026-12-06) | **mode bar** (`/tags` Manage mode), the tag's ⋯ menu | "tag maintenance list" is `/tags` in Manage mode, not the Owner hub's Deny-list tab (that lists blocked terms, not tags); Delete tag… joins the per-tag ⋯ menu — HOLODEX-657 |
| "the only time I care about a disagreement is when the file doesn't match the selected choice" (2026-09-16) | **applied vs. on file** | the writeback dialog opens a chooser only on rows where the winner ≠ the file's tag; sources that disagree while the file already matches the winner stay collapsed — no "3 sources disagree" signal |
| "I don't care where the tags came from. I care about what tags are applied … and if they exist on the media file" (2026-09-16) | **applied vs. on file**, for a merge field | no per-tag provenance affordance (ADR-090: tags have no layer 2); the owner-only signal is set membership on the file — HOLODEX-401 |
| "the writeback should be atomic for all values … there is no reason to write back to the file with an undecided entry; deciding should be the 'check' action" (2026-09-18) | **applied vs. on file**, write side | no per-row skip and no Select all in the writeback dialog: every standing decision that lags the file writes, an undecided row writes only once a chip is picked (the pick *is* the confirm), an untouched one never — HOLODEX-400 |
| "the system source of truth, with a subset of data that CAN be written back to the file's metadata and some data that CANNOT because it isn't mapped … make it clear which data is available, which can and cannot be written to a file, and what the current decision is" (2026-09-19) | **golden record**, two destinations | the writeback dialog gives every replace field a chooser (unmapped included), states reachability on the header line (`→ tag` / `no file tag for this container`), and the gutter names the destination (`↧` file / cylinder Holodex-only / nothing) — HOLODEX-400 |
| "if the record isn't being written to file, the icon shouldn't be a down arrow; it should be an icon that represents writing to the system" (2026-09-19) | **golden record**, system destination | the cylinder gutter glyph: a decision saved in Holodex with nothing written; replaces the red "Can't verify" line, whose real information (no read-back) moved onto the file chip as `not read back` |
| "on the media page, updates to the linked Film entity should decide the collection/film entity link" (2026-10-02) | **precedence** (ADR-090 layer 2), a default winner | not an adoption row and not a new control: the sole linked film becomes the undecided default source for the Film/Title rows, so its chip shows selected without a click; a standing decision still overrides — ADR-122, HOLODEX-513 |
| "what I really care about when sorting/filtering/listing is: has the video been matched to an enrichment provider record? how many decisions are left on the file?" (2026-12-03) | **linked** (F90) + **decisions left** (F91), at **precedence** (layer 2) | not a score and not an adoption row: a decision left is a replace field where a provider or Film value differs from the file's with no standing decision; it shows as a card chip, a To decide column, a sort and `decisions:` — HOLODEX-646 |
| "add a way for the component to be configured so the text can be more of a grey than white" | **a knob for tone** | it is a styling prop, so the question is whether the look should be the component's rule instead — `ExpandableText` had exactly this knob and lost it |
| "the owner view and the visitor view should look the same" | **parity** | check computed typography of the value, not which component is named; the harness assertion is HOLODEX-366 |
| "include the collapsible chevron" | **long prose** (`ExpandableText`) | the chevron is not a feature to add, it is part of the one rendering long prose gets |
| "are the owner and visitor view using the same component now?" | **decision / display separation** | the answer is about *where the value renders*, not which control the owner has |
| "co-locate owner and visitor views in the same file to reduce divergence" | **drift**, and the *owner branch* rule | co-location does not prevent drift; one unconditional rendering of the value does |
| "a reuse mechanism for long prose — biographies, comments, descriptions" | **long prose** + **enforcement by subtraction** | the mechanism existed; it had a knob — the fix is removing the knob, not adding a component |
| "where should the display name render — headers + search, or every surface?" (2026-09-15) | **display name** = *headers + search* | the heading and the search row read the resolved `name`; cards, tiles, link cards and pickers keep the canonical column — a `display_name` on cards is its own story, not a widening of this one |
| "I need a mechanism to denote parts of a canonical media" (2026-09-16) | **a value, not an affordance** — a new canonical field rendered as a read-only badge/pill; the *affordance* is the existing chip row | the ask names a *mechanism* but the work is a field plus a rendering; no control is added on any surface — the media page Metadata row already is the control (HOLODEX-389, [media-parts-handoff.md](../design/media-parts-handoff.md)) |
| "Don't truncate strings in the writeback dialogue; for items that would be truncated stack the options — when the strings are truncated I can't verify the correctness between options" (2026-09-19) | **chip row → stacked rows**, keyed on the candidate, not the field | `stacksCandidates` in `writebackCockpit.ts`: the stacked list (`SourceRadioList`) is no longer reserved for `long_text` — any cockpit row with a candidate a chip would clip (`chipFits` — its measured Archivo width against the 14rem span, HOLODEX-483, and the whole chip against the chooser column on a phone, HOLODEX-584) stacks, so every candidate is readable whole; a chip never carries a value the owner has to compare — HOLODEX-434 |
| "a hover event for entities that has an overlay with an image, if it's available and some quick details with clickable links" (2026-09-16) | **hover card** | a preview beside the link, not a tooltip and not a dialog: the link keeps navigating, the card is `role="group"` with real links inside, and it is hidden under `pointer: coarse` because a hover affordance is never the only path |
| "I'm not seeing the hover card" — said on a Cast tile that the spec had excluded (2026-09-20) | **hover card** on a surface that already shows the face | the exclusion argued the image is redundant; the tile still lacks age, counts, aliases and the ring, so the tiles became a v1 surface via one more mount, not a second pattern |
| "the people list page sorting and filtering controls differ from the media list page … the mobile sort experience has a wall of toggles before any data" (2026-09-27) | **list toolbar** | one shared row on all five list pages instead of per-page control stacks: sort is a single dropdown value (so two sorts can never both be on — HOLODEX-473), and filters collapse behind a Filters button. On a phone the only thing above the data is one row and one chip row (F73) |
| "Tags, collection, and studio can all be filtered by using the entity-level search" — then "chip from entity page" (2026-09-27) | **scope chip** | Media gets no entity picker. Narrowing by person, tag, studio or category arrives as a chip from that entity's page. The Filters panel keeps the value filters (resolution, duration, year) plus the mapped facets such as Collection (spec R5) |
| "Add a toggle on the Studio page the owner can turn on or off … for each image type … independently saved between light and dark settings" (2026-09-26) | **a knob**, owner-set and per value (studio + image role + palette mode) | a display choice, not a field: no provenance, no `SourceBadge`, no decision row. One switch per slot saves for the palette being viewed (ADR-109 D6); "light" is a custom palette with a bright `--bg`, since Holodex has no light mode |
| "the '+ Add overview' chip is inconsistent with the other '+ Add …' chips on the page" (2026-09-29) | **text CTA** (vs. **ghost slot**) | every missing-value affordance is `btn-quiet text-sm`, so "+ Add overview" and "+ Set part" stop being dashed accent pills. A dashed placeholder is only for an empty image slot. The rule sits in `frontend-theming.md` so it loads at edit time — HOLODEX-490 |
| "add the edition chip to the Media Details page. It should sit near the '+ Set part' chip" (2026-09-29) | **text CTA** in the edition pill's slot (`+ Set edition`) | the chip itself already rendered when set, so what was missing was the *affordance* for an empty one. It uses Part's inline editor (one slot open at a time) and appears only where `edition` is a curatable facet. Changing a set edition stays in the Metadata row — HOLODEX-491 |
| "the owner should be able to detach the studio … in the 'Change studio' modal" (2026-09-29) | **attached chip** | the studio picker gets PersonPicker's attached-chip idiom (a Linked now chip whose × detaches) rather than a Remove button of its own. Needs a new "resolve to no studio" decision, which is ADR territory — HOLODEX-493 |
| "None feels less like a decision source and more like a value … the decision source should be user with a value of none. I would never want to write 'none' back to the file, I'd just want to clear an existing value as a decision" (2026-09-29) | **cleared field** | no new decision source: a `manual` decision with an empty value, written only by an explicit `clear`. Writeback deletes the tag rather than writing anything in its place. The use case is a studio mis-parsed from the file — ADR-120 |
| "It seems odd in the middle of the file/manual pills and I'm not sure 'None' is the correct word" (2026-12-08) | **cleared field** | the writeback dialog's choice that clears a field is a verb, `× Remove`, matching the media header pill's `×`; it sits last in the chip row after a divider, never between value chips — HOLODEX-659 |
| "the Details section should be collapsible and collapsed by default" (2026-10-04) | **fold** (the field list clips behind a disclosure; the header and its controls stay) | the media Metadata fold's mechanism, with two differences the owner chose: the label is the toggle, and visitors start closed too. It is chrome over content, not a content gate, because the values are one click away for everyone. A `#field-*` landing must open it first — HOLODEX-539 |
| "Add a chevron if similar people goes beyond one row" (2026-12-26) | **fold** (one row of posters, the rest behind the chevron) | `ExpandableText`'s chevron and its rule that content that fits gets none, applied to posters; it opens and closes the list, and doesn't scroll it sideways. It replaces the 24-then-Show all limit on this section only — HOLODEX-696, [similar-people-handoff](../design/similar-people-handoff.md) |

## Saying it

| You say | It means |
|---|---|
| "Owner and visitor should have parity on X" | check computed typography of the value, not just which component is named |
| "That's a value-owning control on a visitor-visible block" | the fix is decision/display separation, not restyling the control |
| "Don't add a knob for that" | bake the rule into the component; no prop |
| "Gate the chrome, not the content" | only the affordance goes inside `{#if isOwner}` |
| "Is this drift or a deliberate split?" | find the written decision before fixing it |
| "Long prose" | `ExpandableText`, muted, clamped, chevron — end of discussion |
