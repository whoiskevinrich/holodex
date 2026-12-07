# Design handoff: why a tag shows 0, and deleting a tag by hand

**Story:** [HOLODEX-657](https://whoiskevinrich.atlassian.net/browse/HOLODEX-657)
**Spec:** [tag-governance-and-video-enrichment.md](../specs/tag-governance-and-video-enrichment.md) — "Why a
tag shows 0" and "Deleting a tag by hand"

On `/tags` a tag counts only videos you can watch. A tag whose videos are all missing from disk or in Trash
reads "0", and nothing says why or offers a way to get rid of it. This adds the reason, for the owner, and a
Delete tag action in the two places the owner manages a tag. Approved as option 1 ("say why") over a dashed
chip with the reason on hover. The reason has to be readable at a glance across a page of chips.

![Owner chips, posters and table saying why a tag shows 0; Delete tag in the Manage-mode menu and the tag page; the delete confirmation](unused-tag-visibility-and-delete-mockup.svg)

## 1. The reason after the count

Owner only (`activity.effectiveOwner`). Visitors render exactly what they do today.

| Where | Today | With a hidden video |
|---|---|---|
| Chip (`/tags`, both plain and Manage mode) | `name <span class="text-xs text-muted">N</span>` | the count, then ` · ` and the reason, inside the same `text-xs text-muted` span |
| Poster card | `videoCount(n)` | `videoCount(n)` + ` · ` + reason |
| Table | Videos column | a new owner-only **Hidden** column after Videos (`align: 'right'`), holding the reason alone; hidden below `sm` like Parent, where Chips and Posters still carry it |
| Tag page hero | `<p class="text-sm text-muted">{videoCount(total)}</p>` | the same line + ` · ` + reason |

**The reason** is built from two counts, each shown only when non-zero, joined with ` · `:
- `N missing`, in `text-warn`, because nothing clears it unless the owner acts.
- `N in trash`, staying `text-muted`, because Trash empties itself.

The reason shows **whenever either count is non-zero**, not only when the visible count is 0. On a tag with
12 watchable videos and 1 missing, "12 · 1 missing" is still true and useful. One shared formatter in
`web/src/lib/format.ts` builds the text, and every surface calls it.

A zero-count tag with no hidden videos still shows its bare `0` (or nothing, where `video_count` is omitted
today). That case is "unused" in the ordinary sense, and the 30-day rule covers it.

## 2. Delete tag

**Manage-mode ⋯ menu** (`tagMenuPanel` on `/tags`): after "Add to category…", a `border-t border-rule my-1`
divider, then **Delete tag…** as a menu item in `text-warn`. Same item classes as its siblings.

**Tag page:** a new last block in the rail, owner only, matching the film page's Manage block:
`<section class="space-y-2 border-t border-rule pt-4">`, an `h2` "Manage" in
`text-xs uppercase tracking-wide text-muted`, and one outlined danger button,
`rounded-theme border border-warn px-3 py-1.5 text-sm text-warn hover:bg-warn/10`, labelled **Delete tag**.
There's no split button, because tags have no Trash.

**Confirmation:** the shared `ConfirmDialog`, `variant="destructive"`, confirm label **Delete**.
- Title: `Delete “{name}”?`
- Body, line 1:
  - "It comes off {videoCount(links)}, along with its aliases, image and settings."
  - When it has none, the first clause becomes "It isn't on any videos."
- Body, line 2:
  - "Its {n} child tag(s) move to the top level." Omitted when it has none.
  - Then "This can't be undone."
- **Also deny "{name}" so a rescan doesn't bring it back**: a checkbox. It's ticked by default when any of
  those videos carry the tag in their file. Under it sits a muted line, "{n} of those videos have it in
  their files."
  - When none do, the box starts unticked and the muted line is omitted.
- While the dialog loads its counts, the body shows "Checking…" and Delete is disabled. A failure shows in
  the dialog's `error` slot ("Couldn't delete the tag. Try again.").

**After delete:**
- From `/tags`, the chip, card or row disappears and the list re-fetches.
- From the tag page, the page navigates to `/tags`.
- Either way, a denied term shows on the Owner hub's Deny-list tab as usual.

## 3. States

| State | What shows |
|---|---|
| Visitor | No reason, no Delete |
| Owner, no hidden videos | Today's count, Delete available |
| Owner, missing only | "0 · 3 missing" with "3 missing" in warn |
| Owner, Trash only | "0 · 2 in trash", all muted |
| Owner, both | "0 · 1 missing · 1 in trash" |
| Dialog, file-carried | Checkbox ticked, muted count line |
| Dialog, no file links | Checkbox unticked, no count line |
| Dialog, busy | ConfirmDialog's "Working…", both buttons disabled |

## 4. Out of scope

- People and studios get neither the reason nor a Delete. Their pages have no Manage-mode menu, and a
  person delete would need its own design for credits and images.
- Clearing missing videos themselves. HOLODEX-522's move detection removes most of them at the source.

Tokens only. QA in Cinémathèque.
