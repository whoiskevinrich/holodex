# Spec: Decisions left on a video (F91)

**Status**: Draft
**Phase**: F46 (queryable fields). Reads what the resolver already knows; changes nothing in
enrichment, curation, decisions or writeback.
**Owner**: Project owner
**Date**: 2026-12-03
**Feature block**: **F91**. The owner can see, sort and filter videos by how many field decisions are
still waiting on them, and every video card shows whether the video is linked to a provider and how
many decisions are left.

**Story**: [HOLODEX-646](https://whoiskevinrich.atlassian.net/browse/HOLODEX-646).

**Depends on**: [F90](provider-and-field-filters.md) (provider links and field values,
[HOLODEX-626](https://whoiskevinrich.atlassian.net/browse/HOLODEX-626),
[PR 589](https://github.com/whoiskevinrich/holodex/pull/589)). F90 defines *linked* and retires the
Completeness score and ring. This spec builds on both and lands after F90 merges.

**Changes other specs** (edited in place in the same PR):
- F90 [provider-and-field-filters.md](provider-and-field-filters.md): P0-6 and Goal 4 say nothing
  remains on cards. This spec adds an owner-only card chip that isn't a score (RD4).
- F87 [query-language.md](query-language.md): adds the `decisions` condition.
- F36 [field-source-of-truth.md](field-source-of-truth.md): the Write to file dialog's groups and
  the page's write button wording (P0-8, P0-9; HOLODEX-675).
- F82 [list-views.md](list-views.md): every Media column sorts both ways (RD12; HOLODEX-675).

**Architecture**: [field-resolution.md](../architecture/field-resolution.md), "Field presence and
provider contribution are cached", its undecided-conflicts part.
**Design handoff**: [decisions-left-handoff.md](../design/decisions-left-handoff.md). **Test plan**: [testing-strategy §45](../testing-strategy.md#45-decisions-left-on-a-video-f91-holodex-646).

---

## Problem Statement

After living with the Completeness score, the owner found that when they sort, filter or scan the
library they ask two questions, and neither is about how filled-in a video is:

1. Has this video been linked to a provider record?
2. How many decisions are still mine to make on it?

F90 answers the first with its provider link filter. Nothing answers the second. A video can be
linked, show a full set of fields, and still have a provider's title disagreeing with the file's
title that the owner never looked at. Today the only way to find that is to open each video and read
its field list.

## Goals

1. **The count is the work left.** A video's count is exactly the number of fields on its page where
   the owner still has a choice to make, and it drops to zero once each is decided.
2. **Find the work.** The owner can sort Media by the count and filter to videos with decisions left.
3. **See it at a glance.** Every video card and list row tells the owner, without opening the video,
   whether it's linked and how many decisions are left.
4. **Visitors see no difference.** Everything here is owner-only.

## Non-Goals

- **People and Studios.** The count is for videos only. *Why*: the owner's question is about videos,
  and person and studio decisions are a separate overhaul (HOLODEX-267).
- **Making decisions from the list or the card.** The chip and column show the count; deciding
  happens on the video's page as it does today. *Why*: same as F90, the feature ends at the list.
- **Missing fields.** A field empty everywhere isn't a decision. F90's `has` condition and the owner's
  queue cover gaps.
- **Fields the decision model doesn't cover**: tags, multi-value and merge fields, linked entities
  (actors, studio) and identity fields. *Why*: they have no standing source decision to make, so
  there is nothing to count ([field-resolution.md](../architecture/field-resolution.md)).
- **Images** (poster and other image fields). *Why*: a provider's image almost always differs from the
  file's cover art, so counting it would add one to nearly every linked video (RD9).
- **Which provider disagrees.** The count doesn't say which source differs; the video's page does.

## Concepts

- **Linked**: as F90 defines it. Link state is shown beside the count but never changes the count or
  the sort. To narrow by it, the owner adds F90's provider link condition (RD6).
- **Decision left**: a field on the video where both of these hold:
  - a value offered by a provider linked to the video, or by the video's Film, differs from the
    file's value (RD7), and
  - the owner has made no standing source decision for that field.

  A field where every offered value agrees with the file isn't a decision. Neither is a field where
  the file is empty and a provider fills it, because the page already shows the provider's value and
  nothing conflicts (RD1). Nor is a field whose file value the owner removed: removing it is their
  decision, even though they chose no source (RD10).
- **Differs** means the two values read differently on the video's page, side by side: compared
  after the field's own casing rule, and otherwise exactly (RD8).
- **To decide**: a video's count of decisions left. Every video has one; a video with nothing
  offered has 0.
- **Settled**: a video whose count is 0.

```
decisions:>0
decisions:>0 director:"Name"
-matched:any
```

## User Stories

- As the owner, I want to sort my videos by how many decisions are left so that I can work through
  the ones that need me most.
- As the owner, I want to filter to videos with decisions left so that a settled video never gets in
  my way.
- As the owner, I want each card to show whether a video is linked and what's left so that I can scan
  a shelf without opening anything.
- As the owner, I want the count to drop as soon as I decide a field so that I can trust it.
- As a visitor, I want none of this to appear.

## Requirements

### Must-Have (P0)

**P0-1 One count.** A video's count follows *Concepts* everywhere it appears: card, list column, sort
and filter.
- [ ] A linked video whose provider title differs from its file title, with no decision, counts 1.
- [ ] Choosing a source for that title, whichever source, brings the count to 0.
- [ ] Removing the file's title instead, without choosing a source, also brings the count to 0.
- [ ] A field where the provider agrees with the file doesn't count.
- [ ] A field where the file is empty and a provider has a value doesn't count.
- [ ] Two providers that both differ from the file on the same field count once.
- [ ] Tags, actors and studio never count, and neither does the poster.
- [ ] A Film value that differs from the file counts, on a video with no provider link of its own.
- [ ] A provider title that differs from the file's only in case counts when the title field has no
      casing rule, and doesn't count when its casing rule makes the two read the same.
- [ ] An unlinked video with no Film value differing from the file counts 0.

**P0-2 Answers are current.** After the owner decides a field, links or clears a provider, or a
provider refresh brings a new value, the next read of any list shows the new count.
- [ ] A refresh that brings a provider value differing from the file raises the count on the next read.

**P0-3 To decide sort.** Media offers the owner a **To decide** sort in both directions: **Most to
decide** and **Least to decide** (RD12). Ties keep the list's default order. Link state plays no part
in the order (RD6).
- [ ] Sorting puts every video with decisions left before every settled video.
- [ ] Least to decide puts every settled video first, then the rest from fewest decisions up.
- [ ] Clicking the To decide column header flips between the two.
- [ ] Two videos with the same count, one linked and one not, keep the list's default order.
- [ ] `-matched:any` under this sort lists only unlinked videos, still most decisions first.
- [ ] A visitor can't use the sort; the server refuses it as it refuses F90's owner-only sorts.
- [ ] Back to a sorted list restores its scroll position.

**P0-4 The `decisions` condition.** `decisions:<n>` with F87's number comparisons (`decisions:>0`,
`decisions:0`) on Media, owner-only. It composes with every F87 condition under AND, OR and NOT.
- [ ] `decisions:>0` lists exactly the videos whose count is above zero.
- [ ] `decisions:0` lists every settled video, linked or not; `decisions:0 matched:any` narrows it to
      linked ones.
- [ ] The condition shows as a chip that reads in words ("Decisions left").
- [ ] A visitor's query using it is refused like other owner-only conditions.

**P0-5 To decide column.** The Media list view gains an owner-only **To decide** column showing the
count for every video, and the video's provider link state beside it.

**P0-6 Card chip.** Every video card the owner sees carries a chip in its bottom-left corner. The chip
shows a link-state mark, then the count when it's above 0:
- linked: a link mark, then the count, or a check when settled
- unlinked: an unlinked mark, then the count when above 0 (never a check, so an unlinked video
  never reads as done)
- every provider dismissed: a dismissed mark, then the count when above 0

The chip is a fact, not a control: pressing it does nothing beyond what pressing the card does.
- [ ] Each state renders as described on a card, in Cinémathèque, including an unlinked video with
      a count from its Film.
- [ ] The chip carries a text label for assistive technology ("Linked, 3 decisions left").
- [ ] Visitors, and the owner previewing as a visitor, see no chip.

**P0-7 Owner-only.** All of this is owner-only and enforced by the server as well as hidden in the UI.

**P0-8 The video's page says the same number (RD11).** The Write to file dialog lists the fields
that make up the count as their own group, **To decide**, headed with the count. A video whose list
row reads 3 opens a dialog whose To decide group has exactly those 3 fields. Every other field you
haven't decided (the poster, a field that matches the file, a field the file has no value for) sits
in a separate group below it, **Other values on offer**, except a missing release date, overview or
studio that opens already picked, which sits in **To write** ([F36](field-source-of-truth.md) P1-7).
What the dialog does with a pick is unchanged ([F36](field-source-of-truth.md)).
- [ ] A video counting 1 (title differs, undecided) opens a dialog whose To decide group holds only
      the title.
- [ ] Its undecided poster, and a field that matches the file, sit under Other values on offer.
- [ ] A settled video's dialog has no To decide group.
- [ ] Picking a source in the To decide group, then writing, brings the list row's count down by one
      on the next read.

**P0-9 One word per question (RD11).** Across the list, the video's page and the dialog, *decide*
always means a choice you haven't made yet, and *write* always means a value you chose that the file
doesn't have yet. *Change* isn't used for either.
- [ ] The video page's write button reads "Write 2 to file" when two picked values are missing from
      the file, and "Write to file" when none are.
- [ ] The dialog's groups read To write, To decide and Other values on offer.

### Nice-to-Have (P1)

- **Filters panel control** for "Decisions left: any / some / none" on Media, alongside F90's provider
  link control.

### Future Considerations (P2)

- The same count for people and studios once HOLODEX-267 settles their decision model.
- Deciding a field from a list row.

## Success Metrics

- The owner works through decisions from the To decide sort, not by opening videos one by one.
- No video with a visible provider/file disagreement on its page reads as settled.

## Open Questions

None.

## Decisions

- **RD1 Only conflicts count** (2026-12-03). The owner chose "differs from the file, undecided" over
  also counting file-empty fills or every undecided provider field.
- **RD2 Dismissed reads as its own mark** (2026-12-03). A video whose every provider is dismissed
  shows the dismissed mark rather than the unlinked one. Since RD6 it sorts by its count like any
  other video.
- **RD3 Lists only** (2026-12-03). The count replaces the old score's role in lists. The video page
  and the owner's missing-field queue are unchanged. RD11 narrows this: the page's Write to file
  dialog now groups its fields by the count.
- **RD4 A card chip returns, as a fact** (2026-12-03). F90 removed the Completeness ring from cards.
  The owner chose a chip showing link state plus count (option A) over a word-only chip. It's not a
  score and not a button, so F90's reasons for removing the ring don't apply to it.
- **RD5 Follow-up, not an F90 amendment** (2026-12-03). F90's design is signed off and in build;
  this lands after it.
- **RD6 Link state never orders the list** (2026-12-03). The owner chose to have To decide sort on
  the count alone; narrowing by link state is an explicit filter (F90's provider link condition),
  not a built-in tier in the sort. So every video carries a count, and unlinked isn't "no count".
- **RD7 Film values count** (2026-12-03). A Film's value that differs from the file is a decision the
  owner can make on the video's page, so it counts, even though a Film doesn't make a video linked
  in F90's sense.
- **RD8 Differs as the page shows it** (2026-12-03). Compared after the field's casing rule and
  otherwise exactly, so the count matches what the owner sees side by side, over looser matching
  that would hide visible differences.
- **RD9 Images never count** (2026-12-03). The owner chose to exclude the poster and other images, as
  tags, actors and studio are excluded, so the count isn't inflated by cover art that always differs.
- **RD10 Removing the file's value is a decision** (2026-12-04). If the owner removes a field's file
  value, the page falls back to the next source, and the field stops counting even though no source
  was chosen. The alternative, counting it until a source is chosen, was stricter but would keep a
  badge on a field the owner had already dealt with.
- **RD11 The dialog groups by the list's rule, and decide and write are separate words** (2026-12-17,
  HOLODEX-675). The list said 1, the page button said "Write 2 changes", and the dialog listed every
  undecided field under "Not yet decided", so no two surfaces agreed. The owner chose to keep the
  list's count and make the dialog show the same fields as their own group (option A), rather than
  adding a second "to write" column to the list (B) or combining both numbers in one cell (C).
- **RD12 To decide sorts both ways** (2026-12-17, HOLODEX-675). Every Media Table view column sorts
  in both directions ([F82](list-views.md) P0-5), so To decide gains Least to decide.

## Timeline Considerations

Starts after F90 merges.
