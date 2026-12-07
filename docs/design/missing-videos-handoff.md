# Design Handoff: Missing Videos on the Trash Page (F95)

**Spec**: [Missing Videos Go to Trash on Their Own (F95)](../specs/missing-videos-to-trash.md) ·
**Architecture**: [media-ingest.md — Missing videos](../architecture/media-ingest.md#missing-videos-stamped-by-the-scanner-trashed-by-the-purge-pass)
**Builds on**: [delete-media-handoff.md](delete-media-handoff.md) (the Trash page, its rows and confirm dialog).
**Theming**: tokens only, QA Cinémathèque ([theming.md](theming.md)).

![F95 Trash page mockup](missing-videos-mockup.svg)

Approved by the owner on 2026-12-07, as shown.

---

## Overview

Everything happens on the existing owner Trash page (`/owner/trash`). It gets three additions,
in page order, and no new route or nav entry:

- **A. The rule panel.** The setting, and what the next check will do.
- **B. Held back.** Missing videos past the limit that carry the owner's work.
- **C. Missing Trash rows.** The existing rows, plus a `Missing` chip and a file note on videos that
  went to Trash because they were missing.

A confirm dialog (**D**) guards Send to Trash. The whole page is already owner-only. A visitor sees
"Owner only." as today.

## Reuse map

| Need | Reuse | Notes |
|---|---|---|
| Panel and row chrome | the Trash row's `rounded-theme border border-rule bg-surface p-3` | The rule panel is the same box, not a new card style |
| Kind chip | the existing `Media`/`Film` chip markup | The `Missing` chip is a sibling with `border-dashed`. It's a status encoding, not an add affordance (frontend-theming's dashed-status carve-out) |
| Confirm | `ConfirmDialog` | Same as Delete permanently |
| Paging | `LoadMoreButton` | Held back pages like the Trash list. 11 rows on prod today |
| Relative times | `formatAgo` / `formatUntil` | "missing 46 days" uses a day count, not `formatAgo`'s phrasing (below) |
| Number input | the owner settings inputs on `/owner/file-names` | Same input and Save pattern, against the same settings store |

No new shared component. B's rows are inline in the route like the Trash rows. If a third list
appears later, extract a row then, not now.

## Layout

All three sections sit inside the existing `mx-auto max-w-4xl space-y-4` section, below the header:

1. **A. Rule panel.** It shows only when the settings read succeeds; if the read fails, the panel
   isn't shown at all.
   - Line 1, `text-sm text-ink`: `Missing videos go to Trash after [n] days`, with the number input
     inline (`w-16 text-right`) and **Save** (`.btn-ghost`) pushed right. Save is enabled only when
     the value has changed.
   - Line 2, `text-xs text-muted`: `0 means never. Only videos Holodex is sure are gone count, and the files themselves are never touched.`
   - Below a `border-t border-rule` divider, line 3, `text-sm text-ink`: the next-check sentence
     (see "Copy").
2. **B. Held back.** It is omitted entirely when the count is 0 or the rule is off.
   - Heading `text-sm font-semibold text-ink`: `Held back · {n}`.
   - Line `text-xs text-muted`: `These are past {days} days, but they carry your work, so they wait for you.`
   - Each row is a Trash-row box. The title (`text-sm`, truncate, plain text). Beneath it,
     `text-xs text-muted`: `missing {d} days · {carries}` (carries: see "Copy"). On the right, one button, **Send to Trash**
     (`border-warn text-warn`, the same treatment as Delete permanently).
3. **C. Trash list.** Unchanged, except on rows where the video is missing:
   - A `Missing` chip after the `Media` chip: `rounded-theme border border-dashed border-rule px-1.5 text-xs text-muted`.
   - The meta line reads `missing {d} days · purges {formatUntil} · the file isn't touched`
     instead of `deleted {formatAgo} · purges …`.
   - The Delete permanently dialog's second line changes from the path to
     `Only the library entry is removed. The file isn't touched.`, and the body says
     `will be permanently removed from your library` (not "and its file … from disk").

The held-back title is not a link: a missing video's page 404s today. The title is plain text,
like the Trash rows.

## Copy

| Where | Text |
|---|---|
| Next check, some due now | `{n} missing videos go to Trash at the next check · within the hour` |
| Next check, all counting fall due the same day | `{n} missing videos go to Trash on {date} · {formatUntil}` (the mockup's line). Use one video, not videos, when n = 1 |
| Next check, counting fall due on different days | `{n} missing videos are counting down. The first {m} go to Trash on {date} · {formatUntil}` |
| Next check, none missing | `No missing videos.` |
| Rule off (0) | Line 3 reads `Missing videos stay until you remove them.` Section B is hidden |
| Carries summary | The duplicates page's "Your work" wording (`workSummary`), joined with `·`: `1 playlist · film link · 2 edits · 1 tag you added` (owner decision 2026-12-07: counts, not field names) |
| Confirm title | `Send to Trash?` |
| Confirm body | `**{title}** has been missing for {d} days. Your work on it goes when Trash empties: {carries, comma-joined}.` then muted `You can restore it from Trash for 7 days. No file is touched.` (the grace period is read from the API, never hardcoded) |
| Confirm button | `Send to Trash`, the dialog's danger action |
| Save success | No toast. The next-check line recomputes, and that is the feedback |
| Save error | `toMessage(err)` in the page's existing `rowError` warn banner |

"{d} days" is a whole-day count from the missing-since date: `missing 1 day`, `missing 46 days`. A
video under one day reads `missing today`.

## States and interactions

- **Loading.** The existing `AsyncState` covers the whole page. A, B and C appear together.
- **Save with a lower value** can make videos due at once. Save then refetches A and B, and C picks
  them up on the next purge tick, not instantly. The next-check line says `… go to Trash on the next
  check · within the hour` when the date is in the past.
- **Send to Trash** soft-deletes through the existing delete path. On success, the row leaves B,
  and C is refetched so the video appears there with its `Missing` chip. On failure, the row stays
  and the warn banner shows.
- **Restore** on a missing row works as today; the video goes back to being missing (spec P0-7).
  The row simply leaves the list.
- **Keyboard.** The number input and Save are in tab order before B's buttons. The dialog traps
  focus as `ConfirmDialog` already does.

## Responsive

The page keeps its `max-w-4xl`. Below `sm`, line 1 of the rule panel wraps and Save drops to its
own line, right-aligned (`flex-wrap`). B's rows wrap like the Trash rows (`flex-wrap`), and the
button drops under the text.

## Edge cases

- **The first run after upgrade.** About 3,500 videos land in C at once. C pages with Load more as
  today. The rule panel has said so for 30 days.
- **A held-back video whose work is all removed elsewhere.** It leaves B on the next load. B shows
  no live updates.
- **A long title.** Truncate with `title=` as the Trash rows do.
- **The settings read fails.** Hide A, and still show B and C. B needs the rule's day count for its
  intro line; if that is unavailable, the line reads `These carry your work, so they wait for you.`

## Accessibility

- The number input has a visible label: the sentence around it is wired with `aria-labelledby` to
  the "Missing videos go to Trash after" span and the "days" span.
- The `Missing` chip is text, not colour alone, and the dashed border is decoration.
- Send to Trash buttons carry `aria-label="Send {title} to Trash"`.
- The next-check line is `aria-live="polite"`, so a Save's effect is announced.

## Cinémathèque QA checklist

1. [smoke] `/owner/trash` loads as the owner, and A, B and C render with the seeded missing videos.
2. [agent] The rule panel's input, Save (enabled only when dirty), and the next-check line update after Save.
3. [agent] Set the rule to 0: line 3 reads "stay until you remove them", and B is hidden.
4. [agent] A held-back row's Send to Trash → confirm → the row leaves B and appears in C with a `Missing` chip.
5. [agent] A missing C row's Delete permanently dialog shows the "file isn't touched" copy and no path.
6. [human] The dashed `Missing` chip reads as a status next to `Media`, and the warn buttons read on `--surface`.
7. [agent] At 375px, the rule panel wraps with no overflow (geometry check, not a screenshot).
