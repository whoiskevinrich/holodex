# Handoff: Owner area — side rail, Overview and Settings

**Specs**: [owner-tooling-hub.md](../specs/owner-tooling-hub.md) (F35),
[runtime-settings.md](../specs/runtime-settings.md) (F41) ·
**Mechanism**: [config-and-settings.md](../architecture/config-and-settings.md) ·
**Plan**: [owner-area-build.md](../plans/owner-area-build.md) ·
**Jira**: [HOLODEX-732](https://whoiskevinrich.atlassian.net/browse/HOLODEX-732) ·
**Date**: 2027-01-01

## Decision

The owner area moves from one flat row of 11 tabs to a **grouped side rail**. The owner chose it on
2027-01-01 over five grouped top tabs, which would put three rows of tabs on Duplicates. Overview
and Duplicates are the pages the owner uses most, so they sit first and outside any group.

What the pages do doesn't change, except Overview (reordered) and Settings (new).

## 1. Side rail and page header

![Three panels. 1: a side rail with Overview and Duplicates first, then Review, Library rules and System groups, beside the Duplicates page. 2: at 375 px the rail is one button naming the current page. 3: that button open, listing the same groups.](owner-area-rail-mockup.svg)

| Group | Rail label | Today's tab | Path |
|---|---|---|---|
| none | Overview | Status | `/owner/status` |
| none | Duplicates | Duplicates | `/owner/duplicates` |
| Review | Enrichment | Enrichment | `/owner/enrichment` |
| Review | File name values | Extraction | `/owner/extraction` |
| Review | Missing details | Completeness | `/owner/completeness` |
| Library rules | Fields | Metadata keys, Attached keys | `/owner/fields` (`/owner/keys` redirects) |
| Library rules | Tag rules | Tag mappings, Deny-list | `/owner/mappings` (`/owner/tags` redirects) |
| Library rules | File names | File names | `/owner/file-names` |
| System | Settings | new | `/owner/settings` |
| System | Trash | Trash | `/owner/trash` |

- **Paths stay**, so bookmarks and in-app links keep working. Until the field and tag pages merge
  (slice 4), their four pages are listed separately under Library rules. Settings is listed once it
  exists (slice 3).
- **Rows** are real links with `aria-current="page"`. The current row is `bg-surface-2 text-ink`,
  never an accent fill.
- **Counts** are things waiting for the owner: undismissed failures (Overview, in `text-warn`),
  pairs, queue rows, items in Trash. They load once on entering the area and again after a page
  resolves something, never on the activity poll. A zero, unread or failed count shows no number.
- **Header**: every page has one `skin-title` title equal to its rail label, one line of intro and
  an optional action on the right. The "Owner" title above it goes, as do the second titles on
  Status, Metadata keys and Trash.
- **Width**: one page width for all. Rows whose button would end up far from its name keep the
  `max-w-4xl` cap that Keys and Trash have today, aligned left instead of centred.
- **Below `lg`** the rail is one 44 px disclosure button with `aria-expanded`. Escape, a click
  outside and choosing a page all close it, and Escape returns focus to the button.
- **Signed out** (a token is needed): every owner page shows only the unlock form, with no rail or counts.

## 2. Overview

![Three panels. 1: the Needs you list with a failed scan, duplicates, file name values and a field not read back, each with its button; Background work rows with their actions; recent jobs. 2: nothing to do, with a scan running. 3: the counts failed to load, with Retry.](owner-area-overview-mockup.svg)

- **Needs you** replaces the failures callout and Mapping checks. A row shows only above zero, and
  each has the button that deals with it, except the two server problems below. Order: failures, duplicates, file name values, read-back
  gaps. Each failed job kind is its own row; past three, "Dismiss all" appears.
- **A read-back gap** has a "How to fix" button that opens today's instructions in the row: the tag it is
  written to, the key to add, the file to edit, and "Why this matters".
- **"Not ready" and "media path missing"** come first in Needs you, in `text-warn`, when they apply. Today
  they are on the System card. Neither has a button, because both are fixed on the server.
- **Scan errors** show on the Library scan row ("12 errors", in `text-warn`), with the other changes from
  the last scan.
- **Enrichment and Missing details have no row here.** They run to the hundreds and are never
  finished, so they would keep the list permanently full. Their counts are in the rail.
- **Duplicates** takes the accent button. It is the only accent in the list.
- **Background work** replaces the five cards. Each action sits on the row it starts. Scan now and
  the provider refreshes keep today's inline confirm, including "Refresh everything", in the row.
- **The warning about a missing owner token** stays above everything.
- **Recent jobs** is unchanged, without its failures callout.
- **Reload config** moves to Settings. **Sign out** moves to the right of the page title.
- Loading keeps today's text. A failed counts read shows panel 3, never an empty list.

## 3. Settings

![Two panels. 1: Trash and files, Images and previews, and a read-only Managed on the server group; each editable value shows Default, From server config, or Changed here with a Reset link. 2: an unsaved number with Save, a refused number with its error, and the confirm for a shorter delete window.](owner-area-settings-mockup.svg)

- **Every value names its source**: Default, From server config, or Changed here. Changed here has
  "Reset to {n}", naming the value it returns to.
- **Number rows** save on Enter or Save, which appears once the value differs. **Choice rows** save
  when picked. A refused value keeps the typed text, with the error in place of the source.
- **Confirm only when a change removes something sooner**, Reset included. It says how many items it
  would remove.
- **A server value that isn't whole days** shows as it is ("36 hours") until the owner changes it.
- **Images and previews** arrives with slice 5.
- **One editor per setting.** The missing-videos rule is edited here; Trash keeps its sentence and
  outlook, with a Change link. File renaming keeps its own page, and Settings links to it.
- **Managed on the server** is read-only. It says whether the media folder and owner token are set,
  never their values. Reload files names what it rereads: field mappings, file name patterns and
  providers. It doesn't reread `holodex.yaml`.
- **On a phone** the control drops below its label and the source stays under the control.

## Accessibility

- The rail is `<nav aria-label="Owner">` with group labels tied to their lists. Counts are read as
  part of the link: "Duplicates, 12".
- A warn count is never colour alone: the link reads "Overview, 1 failure".
- Each input is labelled by its row, and described by its help and source lines.
- Saves and resets are announced politely. Focus stays on the control, or moves to it after Reset.
- Buttons are at least 24 px high; the phone menu button is 44 px.

## Not designed yet

The merged Fields and Tag rules pages (slice 4). They need their own mockup and approval.
