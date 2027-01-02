# Spec: Per-field source-of-truth decisions (F36)

**Status**: Draft
**Phase**: Post–Phase 3 (enrichment follow-up; standalone owner-facing feature)
**Owner**: Project owner
**Date**: 2026-06-29
**Feature block**: **F36** — Per-field source-of-truth. The product-level fix for the F31
refresh-masking bug: a standing, per-item, per-field decision that names which source is *true*
for a field, defaulting to the file baseline, driving both display and writeback.

**Depends on**: Only shipped surfaces —
- the unified field resolver with `file:`/`{provider}:` provenance ([F27](metadata-plugins.md), `internal/resolver`)
- value-level curation + the durable write queue ([F30](metadata-curation.md) / [writeback.md](../architecture/writeback.md), `metadata_curation`)
- per-item refresh / forced re-extract + re-enrich ([F31](metadata-refresh.md) / [media-ingest.md](../architecture/media-ingest.md))
- the enrichment shadow store + per-provider matches ([F22](metadata-plugins.md) / [metadata-providers.md](../architecture/metadata-providers.md), `entity_enrichment`)
- configurable field mapping / precedence ([field-resolution.md](../architecture/field-resolution.md), `internal/mapping`)
- metadata writeback ([F28](metadata-curation.md) / [writeback.md](../architecture/writeback.md))
- the owner gate ([security-perimeter.md](../architecture/security-perimeter.md), `requireOwner`)

**Architecture**: [field-resolution.md](../architecture/field-resolution.md) (per-field source decisions).
Touches **access + persisted owner input that feeds file writeback** → a `/security-review`
sign-off is required before merge.

> **Pickup status (2026-06-29):** design **complete** — the architecture ([field-resolution.md](../architecture/field-resolution.md)), this spec (RD1–RD5),
> [handoff](../design/field-source-of-truth-handoff.md) + [QA checklist](../design/field-source-of-truth-qa-checklist.md),
> and [testing-strategy §9](../testing-strategy.md) F36 block are all done. **Implementation not started.**
> Next: the `[P2·XL]` parent task in the main `TASKS.md` ("Entity-generic source-of-truth"
> section). Recommended first step — a short `/architecture` addendum pinning the `BaselineSource`
> contract so the resolver decision short-circuit (here) and the entity-agnostic-resolver fast-follow
> ① don't fight over `resolver.Resolve`'s signature. `/security-review` is the remaining gate and runs
> against the implementation diff, not these docs.

---

## Problem Statement

Holodex merges three metadata layers per canonical field — **file**, **provider** enrichment,
and **manual** curation — by global mapping precedence, taking the first non-empty source in
mapping order ([F27](metadata-plugins.md)). The shipped example mappings list providers before
`file:`, so a provider silently outranks the owner's own file tags. The reported bug followed
directly: editing an MKV externally and running per-item Refresh ([F31](metadata-refresh.md))
**correctly re-reads and persists the file layer**, but the displayed value never changes
because a higher-precedence source masks it — and it surfaced on an instance using a **custom,
non-film provider**, where "provider wins by default" is simply wrong. Worse, writeback embeds
the *winning* value into the file, so adopting a provider value and writing it back overwrites
the owner's file tags. There is no per-item, per-field way to say "for this field, the **file**
is the truth" or "adopt **this** provider" — the owner cannot decide what is true, only watch a
global rule decide for them.

## Goals

1. **Let the owner decide the source of truth per field, per item** — a standing choice of
   `keep file` / `adopt <provider>` / `custom`, defaulting to the file baseline.
2. **Make the file the default authority** — an undecided field shows the file value; a provider
   is a *candidate*, never an automatic winner. This is the direct fix for the F31 bug.
3. **One decision drives display and writeback** — what the owner sees is what gets written; no
   divergence between the resolved view and the write payload.
4. **Pin the source, not the value** — a `keep file` or `adopt provider` decision follows the
   live layer, so a later Refresh file-edit or re-enrich flows straight through; only `custom` is
   frozen.
5. **Surface conflict and sync state** — when matched providers disagree, say so; when a decided
   value differs from what's embedded in the file, show it, per field and in aggregate. Say nothing
   when the field's mapping declares no file source to read back through: the state is then unknown,
   not out of sync ([writeback.md](../architecture/writeback.md)).
6. **Keep it legible and safe** — owner-gated, themed in Cinémathèque, reusing the
   existing curation components and provenance vocabulary.

## Non-Goals

- **Bulk / library-wide decisions** — applying a decision across many items, and conflict-triage
  queues, are the F31.11 batch op. Single-item only here. *(Why: batch needs the `plan`/`apply`
  fan-out and a confidence model that don't exist yet.)*
- **People / Studio entity pages** — this spec is **video fields only**. Person/Studio decisions
  ride the entity-agnostic-resolver and Studio-promotion fast-follows. *(Why: the resolver is
  video-shaped today; generalizing it is separate work.)* The model must not foreclose them.
  *(Update 2026-07-01: the People slice is now specced — [F37](people-source-of-truth.md).)*
- **F23 alias/merge offer on person fields** — adopting a provider's *person name* is also an
  identity question; that flow is deferred to the People refactor. We note the seam, build no copy.
- **Synonym / fuzzy dedup** (`Sci-Fi` ≡ `Science Fiction`) — out of scope, as in [F30](metadata-curation.md).
- **Reinventing merge-field curation** — merge fields keep the F30 per-value chips unchanged; the
  new source control is **replace-field only**.

## Resolved Decisions

*(Locked with the owner 2026-06-29; the leaning options in [field-resolution.md](../architecture/field-resolution.md) were all confirmed.)*

- **RD1 — Replace-only source control.** The segmented `Keep file / Adopt <provider> / Custom`
  selector appears **only on scalar (replace) fields**. Merge fields keep the existing F30 chips
  (union of sources, per-value include/exclude, manual-add = "custom"); no field-level custom is
  added to merge fields. One system per field shape, no overlap.
- **RD2 — Sync surfaced per-field *and* in aggregate.** An out-of-sync field shows a per-field
  chip, **and** the Metadata section shows an "N fields out of sync" summary by the Write button.
- **RD3 — Person-field F23 offer deferred.** This spec covers video fields; adopting a provider
  value for a person field does **not** offer alias/merge here. The seam is noted; the flow lands
  with the People refactor.
- **RD4 — File-first global default + escape hatch.** Ship `default_source: file` (file beats
  providers when undecided), with `default_source: mapping` as a documented opt-out for a film
  instance that wants provider-first. Single-owner project; this fixes the bug as the default.
- **RD5 — Writes are atomic and batched per file (NON-NEGOTIABLE).** Setting or clearing a
  decision is a **DB-only** operation with **zero file I/O**. File tags are written **only** by the
  explicit "Write decisions to file" action, which collects **all** of an item's decided +
  out-of-sync fields and performs **one atomic `WriteBatch` per file** through the existing durable
  write queue — copy→write→rename ([writeback.md](../architecture/writeback.md)), one
  job per file ([writeback.md](../architecture/writeback.md)). **No
  per-field, per-toggle, or per-decision file writes.** Writing tags is I/O-intensive; collapsing
  to a single invocation per file is required, not optional.

## User Stories

**Owner — fix a masked file value (the bug)**
- As the owner, when I edit an MKV's tag externally and Refresh, I want the field to show my file
  value by default, so a provider never silently hides my own edit.
- As the owner, I want to see the provider's value as a *candidate* next to my file value, so I can
  choose to adopt it deliberately rather than have it imposed.

**Owner — decide the truth per field**
- As the owner, I want to pick `keep file` / `adopt <provider>` / `custom` per field, so each
  field reflects the source I trust for *this* item.
- As the owner, I want my choice to persist and keep following that source (a later file edit or
  re-enrich updates the field), so I decide once, not every time.
- As the owner, I want to type a custom value (e.g. fix a misspelled performer), so I can correct
  a field neither the file nor a provider gets right.

**Owner — multiple providers**
- As the owner with IMDB and TMDB both matched, I want one `Adopt` option per provider and a hint
  when they disagree, so I can resolve the conflict explicitly.

**Owner — write to file with confidence**
- As the owner, I want "Write decisions to file" to write exactly the values I decided, and to
  show me which fields are out of sync with the file, so writeback is predictable.

## Requirements

### Must-have (P0)

- **P0-1 — Standing per-field decision.** Persist `(video, canonical_field) → {file | provider:<name> | manual(+value)}`. Absence of a row = `file` (baseline). Owner-gated set/clear.
  - Given an undecided replace field with both a file and a provider value, When the page renders, Then the **file** value is shown and the provider appears as a candidate (RD4).
  - Given the owner selects `Adopt <provider>`, When the page reloads, Then the field shows that provider's value with provider provenance and the choice persists.
  - Given the owner selects `Custom` and enters a value, Then the field shows that literal with `manual` provenance.
  - Given the owner clears the decision, Then the field returns to the file baseline.
- **P0-2 — Source-pin, not value-pin.** A `file`/`provider` decision reflects the *current* layer.
  - Given a field decided `keep file`, When a later Refresh re-extracts a changed file value, Then the displayed value updates with no re-decision.
  - Given a field decided `adopt tmdb`, When a re-enrich changes TMDB's value, Then the field updates.
  - Given a field decided `custom`, When the file or provider changes, Then the custom value is unchanged.
- **P0-3 — Decision drives display.** The resolver consults the decision **before** mapping order, pre-loaded with the curation/enrichment maps (pure, no new I/O). A decided field ignores mapping precedence.
- **P0-4 — Decision drives writeback, atomically and batched per file (RD5, NON-NEGOTIABLE).** "Write decisions to file" writes the **decided** value per replace field and the curated set per merge field, as a **single atomic `WriteBatch` per file** via the durable queue (copy→write→rename, [writeback.md](../architecture/writeback.md) / one-job-per-file, [writeback.md](../architecture/writeback.md)). The write payload equals the displayed truth.
  - Given several fields are decided/edited, When the owner writes, Then exactly **one** queued job runs **one** `WriteBatch` invocation for that file — never one write per field.
  - Given the owner sets or clears a decision, Then **no file is touched** (DB only); the file changes only on the explicit write action.
  - Given a write fails part-way, Then the original file is byte-for-byte intact (temp discarded) and the job is replayable on restart.
- **P0-5 — File-first default + escape hatch (RD4).** Undecided replace fields resolve file-first; `default_source: file|mapping` config (default `file`); shipped `metadata-mappings.yaml.example` reordered file-first.
- **P0-6 — Replace-only control (RD1).** Segmented source selector renders only on scalar fields; merge fields render the existing F30 chips unchanged.
- **P0-7 — Owner-gated API.** `PUT /media/{id}/fields/{canonical}/decision {source, manual_value?}` and `DELETE …/decision`, behind `requireOwner`; untrusted `manual_value` sanitized like F30 manual add.
- **P0-8 — Themed + accessible.** Tokens only; QA Cinémathèque; the segmented control is keyboard-operable with clear selected state; candidates and provenance are screen-reader labeled.

### Should-have (P1)

- **P1-1 — Multi-provider control.** One `Adopt` option per **matched** provider (`Keep file / IMDB / TMDB / Custom`).
  - Given two providers supply different values for a replace field, Then a per-field "sources disagree" hint shows and each provider is selectable.
- **P1-2 — Inter-provider trust order.** ✅ **implemented** ([HOLODEX-118](https://whoiskevinrich.atlassian.net/browse/HOLODEX-118)): the `provider_trust_order` config orders providers for the *undecided* winner among providers (file still ahead of all under `default_source: file`; unlisted providers keep mapping order behind the listed ones). Per-field decision overrides it. Applied under the file-first default; `default_source: mapping` keeps literal `sources` order. Backend-only — the SourceSelect chips are already per-provider.
- **P1-3 — Sync indicator (RD2).** Per-field out-of-sync chip when the decided value ≠ the value embedded in the file, plus an "N fields out of sync" summary by the Write button. After a successful write, sync clears without flipping the decision (a provider's overview is the exception, P1-9) — provided the field declares a `file:` source matching the tag writeback writes. When it does not, there is no file value to compare against: the field shows **no chip and is excluded from the count**, because the state is unknown rather than in sync ([writeback.md](../architecture/writeback.md) D1).
- **P1-4 — Candidate visibility.** Under a replace field, show the available candidates (file value, each provider value) so the choice is informed, not blind.
- **P1-5 — Add a value no source has (owner-offered empty fields).** A replace field that no layer supplies a value for and that has no decision is still offered to the owner, so they can type a Custom value, **if the field has adopted offering** ([field-resolution.md](../architecture/field-resolution.md); registry `OfferWhenEmpty`). Fields adopt one at a time, each with its own designed empty state. First adopter: `overview` ([HOLODEX-471](https://whoiskevinrich.atlassian.net/browse/HOLODEX-471); [handoff](../design/overview-add-handoff.md)). The rest are HOLODEX-304.
  - Given a video whose file and providers have no `overview`, When the owner opens it, Then the Overview block shows its heading, the pencil and a **+ Add overview** pill.
  - Given the same video, When a visitor opens it, Then no Overview block renders and `resolved[]` has no `overview` row.
  - Given the owner activates the pill or the pencil, Then the Edit Overview dialog opens with **Custom** selected and its textarea focused; saving sets a `manual` decision (P0-1) and no file is touched (P0-4).
  - Given the owner opens Write metadata to file on that video, Then an Overview row is listed under "Other values on offer" with File "No value" and Custom, is not preselected or counted, and typing a Custom value confirms it for the one atomic write.
  - Given a field that has not adopted offering, Then it is dropped from `resolved[]` exactly as before.
- **P1-6 — Same-ish candidates are one choice.** Two candidates whose values differ only in letter case, in whitespace, or in punctuation are one choice, not two. The match ignores leading and trailing whitespace, treats any run of whitespace as one space, folds case, and drops punctuation and symbols, including quote and dash style. Folding changes which choices are offered. It never changes the value that is shown or written. A provider that matches the baseline joins the baseline's choice, and providers that match each other share one choice. That choice shows the baseline's value, or else the value of the first provider in trust order (P1-2), and picking it pins that source exactly as before. This rule holds on every entity that offers source choices ([F37](people-source-of-truth.md) people, studios) and for long prose (a person's bio, a video's overview) as much as for short fields. It covers HOLODEX-138.
  - Given a person whose record bio and provider-1 bio differ only in a doubled space and a trailing full stop, When the owner opens the bio's source choices, Then they see one choice for the record and provider-1, plus Custom.
  - Given a video whose file title is `The Long Night` and provider-1's is `the long night`, Then the title offers one file choice that names provider-1 too.
  - Given provider-1 and provider-2 send the same director with different apostrophes and neither matches the file, Then those two share one choice, which shows provider-1's spelling when provider-1 ranks ahead.
  - Given two bios that differ in any word, Then each keeps its own choice.
- **P1-7 — A missing release date, overview or studio opens already picked** ([HOLODEX-693](https://whoiskevinrich.atlassian.net/browse/HOLODEX-693); [handoff](../design/writeback-preselect-empty-handoff.md)). In the Write metadata to file dialog, an undecided release date, overview or studio opens with the provider's value picked when all of these hold: the file's value is known to be empty, a provider offers a value, no other source offers a different one (values that P1-6 treats as one choice agree), and this container has a tag for the field. Pressing Write saves that pick as the field's decision and writes it, as if the owner had clicked it. Opening the dialog or cancelling saves nothing.
  A value the owner removed is never picked. A filename guess is never picked, and never counts as disagreeing. A Film's value is never picked, but a different one does count as disagreeing. A field Holodex can't read back isn't known to be empty, so it isn't picked. Nothing is picked when the owner's saved choices can't be read. The poster has its own rule ([F85 P0-7](writeback-poster-sources.md)). *Why these three:* up to 2026-12-26, when the file had no value and a provider did, the owner took the provider's for 1,818 of 1,842 release dates, 1,302 of 1,337 overviews and 354 of 363 studios. For title it was 305 of 348, so title stays a choice.
  - Given a file with no studio and one provider offering one, When the owner opens the dialog and presses Write without clicking anything else, Then the studio is written and the field's decision is that provider.
  - Given the same video, When the owner clicks the empty file choice and presses Write, Then no studio is written, the decision is `file`, and the next time the dialog opens nothing is picked for that field.
  - Given a field kept as the file's empty value and a file known to be empty, When the dialog opens, Then the row names the file tag and reads as matching the file, And picking a provider's value there writes it (HOLODEX-694).
  - Given the same video, When the owner cancels, Then no decision is saved and no file is touched.
  - Given two providers offering different studios, Then neither is picked.
  - Given a filename guess and one provider offering different studios, Then the provider's is picked, even if the guess would otherwise win.
  - Given a filename guess and one provider offering the same studio, Then it is picked, the decision is that provider, and its spelling is what is written.
  - Given a studio the owner removed from the video without choosing a source, Then the provider's studio isn't picked.
  - Given a release date in the read-back gap set, Then it isn't picked.
  - Given a file with no title and a provider offering one, Then the title isn't picked.
- **P1-8 — One pick decides and selects** ([HOLODEX-699](https://whoiskevinrich.atlassian.net/browse/HOLODEX-699); [handoff](../design/writeback-one-pick-handoff.md)). In the Write metadata to file dialog, a filled choice always means the field is decided, was just picked, or was picked for the owner (P1-7). An undecided field opens with nothing chosen, whichever value Holodex is showing for it. One click both decides the field and selects it for writing. Nothing is saved until Write, which saves the choices and queues the file write together: all of it happens, or none of it does. Each field says in words what Write will do to it.
  - Given an undecided title whose file has a value, When the dialog opens, Then no title is chosen and the row says "Not decided".
  - Given that title, When the owner clicks the provider's value once, Then the row says "Will write", And pressing Write saves the decision and queues the value.
  - Given that title, When the owner clicks the file's value, Then the row says "Keeps file value", And pressing Write saves the decision and leaves the file alone.
  - Given two picks, one of which would make this video a duplicate of another, When the owner presses Write, Then neither is saved, nothing is queued, and the dialog names the other video.
  - Given any picks, When the owner cancels, Then nothing is saved or queued.
- **P1-9 — A written overview becomes the file's choice** ([HOLODEX-705](https://whoiskevinrich.atlassian.net/browse/HOLODEX-705)). When a Write puts a provider's overview in the file and it reads back as written, the overview's decision becomes `file`, as a written poster's does ([P0-5a](writeback-poster-sources.md)). A provider that later rewords its overview then doesn't mark the video out of sync, and its text stays on offer. This is the one text field where a write moves the decision. Every other field, a Custom overview and a film's overview keep theirs, so a provider's correction to a title or a date still shows.
  - Given a provider's overview is chosen, When the Write succeeds, Then the dialog shows the file's overview chosen and in sync, And a later change to the provider's text leaves it that way.
  - Given the write fails, or the file's overview reads back different from what was written, or the mapping can't read it back, Then the decision stays as it was.
  - Given a Write is waiting or running, When the owner makes another overview choice, Then that newer choice stands.
  - Given a Custom overview, When the Write succeeds, Then the decision stays Custom.

### Future considerations (P2)

- **P2-1 — Entity generalization.** People/Studio decisions reuse the same primitive once the resolver is entity-agnostic and Studio is an entity (fast-follows; design the table/UI so `entity_type` is the only difference). *People: specced as [F37](people-source-of-truth.md) (HOLODEX-10).*
- **P2-2 — Person-field F23 offer.** Adopting a provider person value offers alias/merge (deferred, RD3).
- **P2-3 — Bulk decisions / conflict triage.** Library-wide "prefer file / prefer provider X" via the F31.11 batch seam + `sources_disagree`.
- **P2-4 — Commit-and-detach affordance.** An explicit "bake provider value into the file and revert to file" shortcut (today: adopt → write → clear).

## Behavior detail

### Resolution (replace field)
1. If a decision row exists → return the decided source's **current** value (`file` baseline / `provider:<name>` shadow value / `manual` literal). Stop.
2. Else if `default_source: file` (default) → file value if present; else the inter-provider-trust-ordered first provider; else empty.
3. Else (`default_source: mapping`) → today's first-non-empty in mapping order.
4. If that is empty and there is no decision and no film candidate, the field is **dropped** from `resolved[]`, unless the request is the owner's and the field has adopted offering (P1-5, [field-resolution.md](../architecture/field-resolution.md)). In that case it is kept with no values, file candidate `""`, and a non-standing `file` decision.
Merge fields are unchanged: F30 union + per-value curation; decisions do not apply.

### Writeback
- **Decisions are DB-only; the file is touched only by the explicit write action (RD5).** Toggling a source, typing a custom value, clearing a decision → no file I/O.
- The write action collects **all** of the item's decided + out-of-sync fields — out-of-sync meaning `in_sync === false`, so a decided field whose sync state is *unknown* ([writeback.md](../architecture/writeback.md)) is neither counted nor pre-checked, though it still lists and stays checkable by hand — and issues **one** durable job → **one atomic `WriteBatch` per file** (copy→write→rename; all tags in a single tool invocation). Never per-field. This rides the existing `internal/writeback.WriteBatch` + the F30 queue unchanged — F36 adds *which values* to write, not a new write mechanism.
- **The dialog's default selection is exactly that set** (HOLODEX-213). Both the header's out-of-sync count and the dialog's initial `checked` derive from one exported predicate, `needsWriteback()` in `f36.ts`, so they cannot disagree. An **undecided** provider value — one winning by mapping precedence, `poster_url` included — stays listed and writable but is not pre-selected, except a missing release date, overview or studio (P1-7); those rows follow the decided ones, every row with its chooser open. The groups are **To write** (the decided rows, then the P1-7 rows), **To decide · N** (exactly the fields [F91](decisions-left.md) counts, so N equals the video's list count; P0-8) and **Other values on offer** (every other undecided row) — static captions, each shown only when it has rows (HOLODEX-675, [decide-vs-write handoff](../design/decide-vs-write-handoff.md); this replaced the single `Not yet decided` caption) (HOLODEX-434, [always-open handoff](../design/writeback-dialog-always-open-handoff.md) — retired the HOLODEX-213 disclosure and the per-row `change` toggle; the dialog is `max-w-3xl` on wide screens, phone width unchanged). See the [selection handoff](../design/writeback-selection-handoff.md) + [QA checklist](../design/writeback-selection-qa-checklist.md).
- The write payload per replace field = the decided value (P0-4). Merge fields = the curated write-enabled set (F30).
- After write, recompute per-field sync (decided value vs. the tag now in the file). The decision is **not** mutated (aligned with [field-resolution.md](../architecture/field-resolution.md)).

### Sync state
- A field is *out of sync* when its decided value differs from the value currently embedded in the file's tag (read via the existing extract path / last writeback audit). Surfaced per-field + aggregate (RD2).
- Sync state is **tri-state**, not boolean ([writeback.md](../architecture/writeback.md)): in sync, out of sync, or **unknown** when the field's `sources:` list declares no `file:` source — there is then no embedded value to compare against, and reporting "differs" would be a claim the resolver cannot support. Unknown is what person and studio entities already report (F37), having no file at all.
- **Image fields are witnessed by the write ledger, not by read-back** ([writeback.md](../architecture/writeback.md); HOLODEX-403). Nothing reads embedded cover art back, so for a `Display: image_url` field with a standing decision, *in sync* means the newest successful `file_writebacks` row for the field carries the decided URL; a row with another URL is *out of sync*; no row is *unknown*. Text fields keep the file read-back. Consequence in the cockpit: a poster written once reads `=` until its winner changes, instead of re-embedding on every Write.
- **A text field writeback cannot read back is witnessed by the write ledger too** ([writeback.md](../architecture/writeback.md); HOLODEX-489). "Cannot read back" means the field appears in `writeback.ReadbackGaps` for the live mapping: no `file:` source whose key matches the tag writeback writes, such as `title` → `Title` or `release_date` → `Year` mapped only to provider and filename sources. For such a field with a standing decision, *in sync* means the newest successful `file_writebacks` row holds the decided canonical value, a different value is *out of sync*, and no row is *unknown*. The gap set is the one definition: a declared `file:` source that reads a different tag still shows as the file candidate, but it no longer decides sync. Consequence: a written title or release date reads `=` instead of rewriting on every dialog open. Accepted limit: an edit made to the file outside Holodex goes unseen until the mapping gains the read-back source.
- **The read-back gap is visible to the owner** ([writeback.md](../architecture/writeback.md)). `GET /api/v1/owner/readback-gaps` lists each gap as `{canonical, write_tag, add_one_of[]}`, and `POST /api/v1/admin/reload-config` reports `readback_gaps` (the count). On the owner's detail read, a resolved field in the gap set carries `readback_gap: {write_tag, add_one_of[]}`. System Activity shows a *Mapping checks* block beside *Reload config*. In the writeback dialog, a decided gap row with no ledger row yet carries one `text-muted` hint naming the key to add. That line is setup guidance, never a warning, and it goes away after the first write.
- **The writeback dialog's Poster row is a chooser** (HOLODEX-403, [design handoff](../design/writeback-poster-chooser-handoff.md)): image tiles grouped by source — the file's cover art, the owner's picked frame and upload, the automatic frame, and each provider's poster ([F85](writeback-poster-sources.md), HOLODEX-599) — with the same staged pick, gutter and gates as every other cockpit row; no Custom tile (a pasted URL cannot pass the asset-host allowlist, [security-perimeter.md](../architecture/security-perimeter.md)). The page's poster follows the decided tile.

## API

```
PUT    /api/v1/media/{id}/fields/{canonical}/decision   { source, manual_value? }   (requireOwner)
DELETE /api/v1/media/{id}/fields/{canonical}/decision                                (requireOwner → file default)

200/204 on success · 400 bad source/canonical · 401/403 owner gate · 404 unknown id/field · 409 soft-deleted
```
`source ∈ { "file", "provider:<name>", "manual" }`; `manual_value` required (and sanitized) iff `source="manual"`; a `provider:<name>` must be a currently-matched provider. The media detail payload gains a per-field `decision` marker (chosen source + standing flag) and per-field `in_sync`. `in_sync` is **omitted** when the field's sync state is unknown ([writeback.md](../architecture/writeback.md)), so consumers must treat it as tri-state rather than defaulting an absent value to `false`.

## UI (grounded in real components)

- The **Metadata** section (`web/src/routes/media/[id]/+page.svelte`, `dl`/`dt`/`dd`) gains, on each **replace** field, a segmented source selector: `Keep file · Adopt <provider>…(one per matched provider) · Custom`, with the selected segment in the accent treatment. Candidate values render beneath, muted (P1-4).
- **Chips/provenance** reuse `CurationChip` (`·source` suffix; accent for provider, muted for file/manual) and `ProvenanceBadge`. Merge fields keep `CurationFieldRow` unchanged.
- **Custom** opens the existing inline input (reuses the F30 add/edit field pattern).
- **Write to file** → the page's one write button reads **"Write N to file"**, N being the decided fields the file doesn't have yet (RD2), or **"Write to file"** when there are none. It never says "changes": *write* means a value you picked that the file lacks, and *decide* means a choice you haven't made ([F91](decisions-left.md) P0-9, HOLODEX-675). A per-field out-of-sync chip (a quiet `text-warn` pill — distinct from accent) stays.
- Visible only to `effectiveOwner`. Tokens only; QA Cinémathèque (badge/counter collisions and accent-on-accent are the usual regressions).

## Success Metrics

This is a single-owner correctness/control feature, not a funnel. Success =
- **Leading:** the bug is gone — an external file edit + Refresh shows the file value by default; adopting a provider then editing the file behaves per the decision (manual QA + tests).
- **Leading:** a decided field's writeback writes the decided value (audited via `file_writebacks`).
- **Lagging:** the owner stops needing the `metadata-mappings.yaml` source-order workaround; provider drift no longer silently overrides curated fields.

## Open Questions

- **Q1 (engineering, non-blocking) — ✅ resolved.** Sync read source is the **stored baseline**: `baselineValue` walks the field's declared `file:` sources over `videos`/`extra_metadata`. Neither option in the original question was taken — not a fresh extract, and not the `file_writebacks` audit, which is also not a faithful record of the written bytes for multi-value fields ([HOLODEX-338](https://whoiskevinrich.atlassian.net/browse/HOLODEX-338)). Staleness is handled by the unconditional post-write re-extract ([writeback.md](../architecture/writeback.md) D1); the *absence* of a declared source is what makes the state unknown ([writeback.md](../architecture/writeback.md)).
- **Q2 (engineering, non-blocking):** Should `DELETE decision` on a field that was `custom` also clear any F30 manual-add row for that field, or are they independent stores? (Lean: independent; deleting a decision reverts source selection only.)
- **Q3 (design) — ✅ resolved in [handoff](../design/field-source-of-truth-handoff.md).** Only the out-of-sync pill is `text-warn` (value row); "providers differ" is a **muted** informational hint on the candidates line (different rows, different weights) — so the two never read as one alarm.

## Timeline / routing

No hard deadline. Remaining artifacts before/with implementation, per the project change-routing rules:
1. **`/design-handoff`** — ✅ done: [handoff](../design/field-source-of-truth-handoff.md) + [QA checklist](../design/field-source-of-truth-qa-checklist.md) (the new `SourceSelect` control, sync indicators, Cinémathèque QA).
2. **`/testing-strategy`** — ✅ done: F36 block added to [testing-strategy.md](../testing-strategy.md) §9 (decision short-circuit + merge-untouched regression, file-first default + escape hatch, source-pin, **one-`WriteBatch`-per-file** assertion, DB-only decisions, sync recompute, multi-provider, API auth, `SourceSelect` a11y/Cinémathèque) — mapped to the QA §2 smoke items.
3. **`/security-review`** — owner gate + untrusted `manual_value` feeding file writeback.

Implementation lands video-first (the parent task, migration 0016); People/Studio inherit via the tracked fast-follows.
