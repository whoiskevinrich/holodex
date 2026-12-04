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

**Architecture**: to be decided.
**Design handoff**: to be written. **Test plan**: to be written.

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
- **Which provider disagrees.** The count doesn't say which source differs; the video's page does.

## Concepts

- **Linked**: as F90 defines it. A video where every provider has been dismissed reads as not linked
  in F90's filter, but here it counts as **settled** (RD2).
- **Decision left**: a field on the video where both of these hold:
  - a provider linked to the video offers a value that differs from the file's value, and
  - the owner has made no standing source decision for that field.

  A field where every provider agrees with the file isn't a decision. Neither is a field where the
  file is empty and a provider fills it, because the page already shows the provider's value and
  nothing conflicts (RD1).
- **To decide**: a video's count of decisions left. An unlinked video has no count rather than zero,
  because nothing has been offered yet.
- **Settled**: a linked video with nothing to decide, or a video whose every provider the owner has
  dismissed.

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
- [ ] A field where the provider agrees with the file doesn't count.
- [ ] A field where the file is empty and a provider has a value doesn't count.
- [ ] Two providers that both differ from the file on the same field count once.
- [ ] Tags, actors and studio never count.
- [ ] An unlinked video has no count, and a video whose every provider is dismissed reads as settled.

**P0-2 Answers are current.** After the owner decides a field, links or clears a provider, or a
provider refresh brings a new value, the next read of any list shows the new count.
- [ ] A refresh that brings a provider value differing from the file raises the count on the next read.

**P0-3 To decide sort.** Media offers a **To decide** sort to the owner, most decisions first. Ties
keep the list's default order.
- [ ] Sorting puts every video with decisions left before every settled video.
- [ ] A visitor can't use the sort; the server refuses it as it refuses F90's owner-only sorts.
- [ ] Back to a sorted list restores its scroll position.

**P0-4 The `decisions` condition.** `decisions:<n>` with F87's number comparisons (`decisions:>0`,
`decisions:0`) on Media, owner-only. It composes with every F87 condition under AND, OR and NOT.
- [ ] `decisions:>0` lists exactly the videos whose count is above zero.
- [ ] `decisions:0` lists linked, settled videos and no unlinked ones.
- [ ] The condition shows as a chip that reads in words ("Decisions left").
- [ ] A visitor's query using it is refused like other owner-only conditions.

**P0-5 To decide column.** The Media list view gains an owner-only **To decide** column showing the
count, a dash for unlinked videos, and the video's provider link state.

**P0-6 Card chip.** Every video card the owner sees carries a chip in its bottom-left corner. The chip
shows:
- linked with decisions left: a link mark and the count
- linked and settled: a link mark and a check
- unlinked: an unlinked mark
- every provider dismissed: a dismissed mark

The chip is a fact, not a control: pressing it does nothing beyond what pressing the card does.
- [ ] Each of the four states renders as described on a card, in Cinémathèque.
- [ ] The chip carries a text label for assistive technology ("Linked, 3 decisions left").
- [ ] Visitors, and the owner previewing as a visitor, see no chip.

**P0-7 Owner-only.** All of this is owner-only and enforced by the server as well as hidden in the UI.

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

1. **Where unlinked videos sort** under To decide: after settled videos (they have nothing to decide)
   or before them (they need a match first)? Drafted as after.
2. **What "differs" means** for text: exact, or ignoring case and surrounding whitespace? The
   video page's per-field sync marker already makes this call, and the count should agree with it.

## Decisions

- **RD1 Only conflicts count** (2026-12-03). The owner chose "differs from the file, undecided" over
  also counting file-empty fills or every undecided provider field.
- **RD2 Dismissed is settled** (2026-12-03). A video whose every provider is dismissed sorts with done
  videos and shows the dismissed mark, not a count.
- **RD3 Lists only** (2026-12-03). The count replaces the old score's role in lists. The video page
  and the owner's missing-field queue are unchanged.
- **RD4 A card chip returns, as a fact** (2026-12-03). F90 removed the Completeness ring from cards.
  The owner chose a chip showing link state plus count (option A) over a word-only chip. It's not a
  score and not a button, so F90's reasons for removing the ring don't apply to it.
- **RD5 Follow-up, not an F90 amendment** (2026-12-03). F90's design is signed off and in build;
  this lands after it.

## Timeline Considerations

Starts after F90 merges.
