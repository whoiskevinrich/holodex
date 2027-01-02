# Build plan: the owner area as one app (HOLODEX-732)

What to build is in the [design](../design/owner-area-handoff.md). Rules for settings are in
[config-and-settings.md](../architecture/config-and-settings.md#promoting-a-config-value-to-an-owner-editable-runtime-setting).
Where this file and those disagree, they win: stop and ask.

**The owner asked for:** the server and owner config aligned, more changes possible in-app, and owner
pages that feel like one app. Duplicates and Overview are the pages used most.

## Slices

One at a time, each its own Jira child, branch, worklog and PR. They share the owner layout, so they
don't run in parallel. The owner checks each one before the next starts.

**Slice 1 branches from `HOLODEX-732-owner-area`**, so its PR brings this plan and the design to main. Later
slices branch from main.

| # | Slice | Depends on | Status |
|---|---|---|---|
| 1 | Side rail, page header, counts | plan approved | not started |
| 2 | Overview | 1 merged | not started |
| 3 | Settings page and the first values | 1 merged | not started |
| 4 | Merge the field pages and the tag rule pages | 1 merged, own mockup approved | not started |
| 5 | More settings | 3 merged | not started |

### Slice 1: side rail, page header, counts

- Rail, phone menu and shared page header in `web/src/routes/owner/`, used by all 11 pages.
- One owner-only endpoint that returns every rail count. The enrichment and completeness queues are
  built in full today to count them, so **measure the endpoint on the large stress fixture first**.
  If it is slow, those two counts load separately and later than the rest.
- Signed out, every owner page shows the unlock form. Today only Status has it, so it moves into the
  layout.
- Log the counts endpoint's time and any failure.
- Text elsewhere that names a renamed page changes too: the video page says "Status → Recent jobs → Log".
- Edit F35 in place: it specifies a tab row.

**Done when** every old and current owner path lands on the right page; a visitor gets no rail and a 401
from the counts; the unlock form works from every owner path; on a 375 px screen the first Duplicates row
starts higher than today's 471 px.

### Slice 2: Overview

- Needs you, Background work and the moved actions, in `owner/status/`. Recent jobs is untouched.
- Reload config stays here until slice 3 gives it a home.

**Done when** each row's button resolves or opens what it names; every warning on today's cards still shows
somewhere; a failed counts read never looks like
"nothing to do"; the `?batch=` links from People, Studios and File names still open the right log.

### Slice 3: Settings page and the first values

- Extend `internal/settings`: a config seed under the stored row, reset, and a description of each key
  (type, bounds, default, source). Today there is none of these, and `GET /admin/settings` returns
  bare values to two callers that must keep working (File names, and the file name row on a video page).
- First values: delete grace period and video-edit hold days. The missing-videos rule moves here from
  Trash.
- **The delete grace period is held in two places** (the purge sweep and the API). Both must change
  together, or the date shown in Trash would be wrong. The browser keeps a third copy from page load, used by
  the delete confirmations on video, film and duplicate rows, so a save or reset refreshes it.
- **Confirm any change that deletes sooner**, not just a smaller number: 0 means never, so 0 to 7 is
  sooner, and Reset can be too. The server value is in seconds; one that isn't whole days is shown and
  kept exactly until the owner changes it, never rounded to 0.
- **If the stored settings can't be read at start, automatic purging stops** until they can. Today a
  failed read logs a warning and uses the defaults, which would purge a library whose owner had chosen a
  longer window.
- Log each setting's value and source at start and on every change.
- Delivers the mechanism in HOLODEX-140; its gallery limit follows in slice 5. Correct F41 and the "not yet built" note in config-and-settings.md, which are
  out of date. Needs `/security-review`.

**Done when** each value has a write, restart, read-back test and a reset test; the three "sooner" cases and
the failed read at start are tested; an install with no stored
rows behaves as it does today; no response contains a path, token or provider address.

### Slice 4: Fields and Tag rules

- Mockup first. Then one page each, with redirects from the two retired paths.
- `ClaimFieldEditor` tells the owner to "use Attached keys"; that text changes with the page.

### Slice 5: more settings

- Hover montage mode, scan interval and options, image sizes. The first two need a worker or timer
  restarted.
- Gallery images per person. It limits only uploads and photos carried over in a merge, because provider
  photos the owner asks for ignore it, so its help text says that. It is read without a lock today.
- Then, each with a confirm: default source, provider order, Films on or off, automatic file writes,
  deleting files from disk. Each is checked with the owner before it is built.

## Docs each slice updates

Part of each slice's *done when*: the docs say what the app now does, in the same PR.

| Slice | Docs |
|---|---|
| 1 | `specs/owner-tooling-hub.md`; fold what still holds from `design/owner-tooling-hub-handoff.md` into the new handoff |
| 2 | `specs/system-activity.md`, `specs/job-history-digest-and-search.md`, `specs/entity-refresh-sweep.md`; the `system-activity`, `status-dismiss-failures` and `readback-gap` handoffs |
| 3 | `specs/runtime-settings.md`, `specs/delete-media.md`, `specs/missing-videos-to-trash.md`, `architecture/config-and-settings.md`, `architecture/file-maintenance.md`, `architecture/media-ingest.md`, `reference/configuration.md`, `holodex.yaml.example` (which values can be changed in-app), `design/missing-videos-handoff.md` |
| 4 | `specs/claimed-provider-keys.md`, `specs/tag-governance-and-video-enrichment.md`, `design/provider-value-tags-handoff.md`, `reference/canonical-fields.md`, `metadata-mappings.yaml.example` |
| 5 | `architecture/config-and-settings.md`, `reference/configuration.md`, `holodex.yaml.example` |
| Every slice | `testing-strategy.md`, the `CLAUDE.md` of each component folder touched, `reference/ui-vocabulary.md` for new terms |

About 40 handoffs, checklists and specs mention an owner page in passing. A slice corrects the page name or
location where it changed, and doesn't redraw old mockups.

**After the last slice**, one check of the whole repo for old page names, instructions to edit a YAML file
for something now in-app, and outdated screenshots. It includes `README.md`, `.showcase.md` and
`site/index.html`, which call the Status page "System Activity".

## Staying on the server

- **Folders, ports, tokens, provider addresses and allowlists**: security perimeter. Never in-app.
- **Provider on/off, search patterns and field mappings**: config-and-settings.md gives these to the
  deployment. Moving them is a separate decision, not part of this plan.
- **Card layout**: HOLODEX-385 removes it.

## Undoing it

Slices 1, 2 and 4 are display only: revert the PR. For 3 and 5, a revert leaves the stored rows unused
and the server config applies again.

**Before reverting slice 3, set the server's delete grace period to the in-app value, or to 0.** Otherwise, if
the owner had chosen a longer window, the next cleanup permanently deletes everything older than the server's
shorter one, files included. This goes in the PR description.

## Knowing it works after release

- **Slice 1:** the log shows the counts time. Healthy is no failures and no slower first load of Duplicates.
- **Slice 3:** the log shows each setting and its source at start. The removal date shown in Trash matches the
  next purge in Recent jobs.

## Found along the way

File names offers **Job** mode, but nothing sweeps, so it acts like On writeback. Job is waiting on the
owner's watch-state test (HOLODEX-602, Up next). Until then the page promises something it doesn't do.
