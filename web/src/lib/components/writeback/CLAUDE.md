# Writeback components

Committing resolved values back to source: metadata file tags (F28) and person image crops
(F25.15).

| File | Purpose |
|---|---|
| `CropEditor.svelte` | Promote-with-crop editor: previews a gallery image inside the target core-role aspect frame with zoom/drag, then renders a WYSIWYG canvas crop as the uploaded image. |
| `WritebackFormDialog.svelte` | The one-video "Write metadata to file" dialog: the owner picks a source for each field, and Write saves the choices and queues the file write in one request. Read the rules below before changing it. |
| `WritebackBatchDialog.svelte` | Confirm and progress for a batch over many videos (tag sync, the film page's studio cascade). A sibling of `WritebackFormDialog`, not a mode of it: it shows counts, never a field list. Pass `initialBatch` when the server has already started the batch. |

## Rules for `WritebackFormDialog`

What a row is, what it would write and what its status says are pure functions in
`#lib/writebackCockpit.ts`. Change them there, not in the component. Design:
[one pick](../../../../../docs/design/writeback-one-pick-handoff.md), on
[the cockpit](../../../../../docs/design/writeback-cockpit-handoff.md).

- **One pick decides a field and selects it for writing.** No checkbox, no Select all. A field nobody
  picked is never written; a standing decision the file lags always is.
- **A few fields open already picked**, labelled "picked for you": a release date, overview or studio
  the file is missing, or an automatic poster that is the only image (`pickedForOwner`). No other
  undecided field opens picked.
- **Every chooser stays open**, and no group folds. A value too long for a chip makes the row stack
  (`stacksCandidates`), because a clipped value can't be compared.
- **A field with no file tag still gets its chooser.** The pick is saved in Holodex only.
- **The read-back hint is setup guidance, never a warning.** Don't add a warning line for a field that
  can't be read back: that is a fact about the mapping, not the row.
- **Tags and cast are edited on the page, not here.** Their rows show what will be added and dropped,
  and write whenever the file lags.
- **The Poster row is the one place the owner chooses a video's poster.**
- **Edition, Part and Collection offer × Remove; Studio doesn't**, because its remove is the picker's
  `×`. Collection offers none while the video's film supplies the value.
