# Spec: Missing Videos Go to Trash on Their Own (F95)

**Status**: Draft
**Phase**: Library hygiene (owner-facing, on the Trash page)
**Jira**: [HOLODEX-522](https://whoiskevinrich.atlassian.net/browse/HOLODEX-522)
**Related**: [Keep a Video's Identity When Its File Moves](video-identity-on-move.md) (F79) already
recognises moved and renamed files and heals past moves, so a video that stays missing is one F79
could not match. [Delete a Media Item](delete-media.md) (F24) owns the Trash, restore and purge. Tags,
people and studios left with no videos are cleaned up by the existing orphan sweep (HOLODEX-535);
HOLODEX-657 labels the tags still held by missing videos.
**Architecture**: [media-ingest.md — Missing videos stamped by the scanner, trashed by the purge pass](../architecture/media-ingest.md#missing-videos-stamped-by-the-scanner-trashed-by-the-purge-pass).
**Design handoff**: [missing-videos-handoff.md](../design/missing-videos-handoff.md).

---

## Problem Statement

When a scan can't find a video's file, Holodex hides the video as **missing** and keeps it forever,
in case the file comes back. Nothing ever clears a missing video out. On production (2026-12-07,
counts only) there are **3,532 missing videos beside 4,095 visible ones**:

- 3,529 of them were already missing before move recognition shipped (F79, 2026-10-12). Only 3 have
  gone missing since.
- 3,200 sit in 69 folders where nothing is left on disk. They are whole folders that were deleted or
  are on a drive that is no longer attached.
- 11 carry the owner's own work (field edits, source choices, playlist places, film links). 81 carry
  provider data only. The rest carry nothing but what their files once said.

Those leftovers aren't harmless. Their tags, people and studios still count as "in use", so a tag
whose every video is gone can never become an orphan and be cleaned up. HOLODEX-657 found that 34
of 43 tags showing 0 videos were held only by missing videos.

## Goals

1. **Missing videos clear themselves.** A video that has been missing for a set time (default 30
   days) goes to Trash with no owner action, then follows the normal Trash rules.
2. **The owner's work is never thrown away unasked.** A missing video that carries the owner's work
   is held back and listed for the owner to decide.
3. **Never on doubt.** A video goes to Trash only when Holodex is sure its file is gone, not when a
   folder or drive couldn't be read.
4. **Nothing on disk is touched.** Purging a video that went to Trash because it was missing removes
   it from the library only. It never deletes a file, even if one has since appeared at its path.

## Non-Goals

- **Recognising more moves.** Matching a missing video to a new file is F79's job. This spec only
  decides what happens to the ones F79 couldn't match.
- **A list of every missing video.** The owner sees missing videos in Trash once they get there, and
  sees the held-back ones on the Trash page. A browsable "all missing" list was considered and set
  aside (decided 2026-12-07): the automatic rule replaces it.
- **Linking a missing video to a live one by hand** ("this missing video is that one"). It would be a
  manual version of F79's heal. It is a possible follow-up if the held-back list shows it is needed.
- **Bulk restore from Trash.** Trash restores one video at a time, as today.
- **Auto-delete by any other rule** (unwatched, old). F24 still leaves those out.

## User Stories

- As the **owner**, I want videos whose files I deleted outside Holodex to clear themselves out, so
  that their tags, people and studios stop counting as in use.
- As the **owner**, I want a drive I unplugged for a weekend to come back with nothing lost, so that
  the cleanup never punishes a short absence.
- As the **owner**, I want any missing video I put work into to wait for me, so that I decide whether
  that work is worth keeping.
- As the **owner**, I want to set how long Holodex waits, or turn the cleanup off, so that the rule
  fits how I manage my drives.

## Requirements

### Must-Have (P0)

**P0-1. When a video counts as missing, and since when.** A video is missing from the first scan
that does not find its file. Holodex remembers when that was: that is the start of its clock. A
scan that finds the file again shows the video again and clears its clock. A move F79 recognises is
a found file, not a missing one.
- Given a video whose file was deleted on 1 March, when the next scan runs, then the video is
  missing since 1 March.
- Given that video's file reappears on 10 March at the same path, or at a new path F79 matches, then
  it is shown again, and if it goes missing later its clock starts over.

**P0-2. A missing video goes to Trash after the set time.** When a video has been missing for
longer than the owner's setting, it goes to Trash on its own. From then on it is an ordinary Trash
item: it can be restored, and it is purged when the Trash grace period ends (F24).
- The setting is in days. The default is **30**, and it is on out of the box (decided 2026-12-07).
- **0 means never.** With 0, missing videos stay missing indefinitely, as before this feature.
- Changing the setting applies from the next check. Lowering it can send videos to Trash at once.
  Raising it never brings anything back out of Trash.
- Given the setting is 30, when a video has been missing for 31 days, then it is in Trash, marked
  as missing rather than deleted by the owner (P0-7).

**P0-3. Never on doubt.** A video goes to Trash only when Holodex has positively confirmed that its
file isn't there.
- If a scan couldn't read a folder (a permission error, a flaky mount), the videos in that folder are
  **not** counted as missing because of that scan, and their clocks don't start.
- If a scan finds no files at all, nothing is counted as missing (existing rule).
- Just before a video goes to Trash, Holodex checks its path once more. If anything other than "no
  such file" comes back, the video stays where it is and is checked again later.
- **A drive that is unplugged for longer than the setting** is the case this rule cannot save. Its
  videos look deleted, so they go to Trash, and they are purged after Trash's grace period. The ones
  carrying the owner's work are held back (P0-4). When the drive returns after the purge, its files
  arrive as new videos. The defaults give 30 + 7 days before anything is purged.

**P0-4. Videos carrying the owner's work are held back.** A missing video that carries any of the
owner's own work **never** goes to Trash on its own, however long it has been missing.
- "The owner's work" means: an owner edit or source choice on any field (including tags, people and
  studio), a playlist place, or a film link. Provider data alone is not the owner's work (decided
  2026-12-07).
- Once past the set time, a held-back video is listed on the Trash page (P0-6). It stays there until
  the owner sends it to Trash, its file comes back, or the owner removes the work.
- Given a missing video with a manual title, when it has been missing for 60 days with the setting
  at 30, then it is not in Trash, and it is listed as held back.

**P0-5. Videos that were already missing.** A video that was already missing when this feature
ships starts its clock **on the day of the upgrade** (decided 2026-12-07). Holodex never recorded
when it went missing. So the first automatic Trash run happens one full setting period after the
upgrade, which gives the owner time to see what is coming (P0-6).

**P0-6. The Trash page shows what the cleanup does.** The Trash page, for the owner only:
- states the current rule ("Missing videos go to Trash after 30 days") and lets the owner change the
  number or turn it off;
- says how many missing videos will go to Trash at the next check and when, so the first run after
  the upgrade is never a surprise;
- lists the **held-back** videos (P0-4). For each one it shows what the video carries and how long it
  has been missing, and offers **Send to Trash**, with a confirmation.

**P0-7. A video in Trash says why it is there.** A video that went to Trash because it was missing
reads as missing, not as deleted by the owner, and shows how long it had been missing. Restore and
Delete permanently work as for any Trash item.
- **Restoring a still-missing video** makes it a missing video again, with its clock starting on the
  restore day. It is not exempt: if nothing changes, it returns to Trash after the set time. To keep
  it for good, the owner can give it some work (P0-4) or set the rule to 0.

**P0-8. Purging a missing video never touches disk.** When a video that went to Trash because its
file was missing is purged, automatically or with Delete permanently, only the library entry is
removed. No file is deleted, even if a file has since appeared at its old path. This overrides
F24's "purge removes the file" for these videos only.

**P0-9. The activity record says what happened.** Each automatic run appears in System activity
with the number of videos sent to Trash and the number held back. It reports no count when both
are zero.

### Nice-to-Have (P1)

- **P1-1. A missing video's file comes back while it is in Trash.** Today such a video stays in
  Trash until the owner restores it (F24). It could instead come out of Trash on its own. Left out
  for now: Trash already has a restore button, and F79 deliberately never matches a trashed video.

### Future Considerations (P2)

- **Link a missing video to a live one by hand** (see Non-Goals).
- **A per-folder or per-drive exception** ("never trash videos from this drive"), if unplugged drives
  turn out to be common.

## Edge Cases

- **A held-back video whose work is removed.** Once the owner clears its last edit, playlist place or
  film link, it is no longer held back. It goes to Trash at the next check if it is past the set time.
- **A missing video the owner had already trashed.** It is in Trash already. The cleanup leaves it
  alone, and its purge follows F24. Its file is already gone, so F24 treats the missing file as
  success.
- **The setting set to 0 with videos already past 30 days.** Nothing goes to Trash. Held-back videos
  are not listed, because there is no time limit to be past.
- **3,500 videos reach Trash on the same day** (the first run after the upgrade). Trash pages through
  them as it does today. The held-back and next-check counts on the Trash page (P0-6) give 30 days'
  warning.
- **A tag, person or studio held only by missing videos.** Once those videos are purged, it becomes
  an orphan and is cleaned up by the existing orphan rules, unless it carries authored data of its own.
- **Scanning turned off.** Nothing new goes missing, but clocks already running keep counting, and
  the cleanup still runs.

## Success Metrics

- **Leading:** 30 days after the upgrade, production's missing videos drop from 3,532 to roughly the
  number held back (about 11) plus whatever went missing in that month.
- **Leading:** after those videos are purged and the orphan grace period has passed, the tags showing
  "0 videos" held only by missing videos (34 on 2026-12-06) drop to 0.
- **Lagging:** no owner report of a video lost to the cleanup while its file was still present.

## Open Questions

None blocking. Decided 2026-12-07: automatic after N days; default 30, on; held back if it carries
owner work (provider data alone doesn't count); clock starts at upgrade for existing missing videos;
setting and held-back list on the Trash page.

## Timeline Considerations

- F79 must have healed production's past moves before the first automatic run. It has: the
  same-size-and-duration twins fell from 247 to 84, and the remaining 84 fail F79's strict content
  rule.
- File renaming from inside Holodex ([file-rename.md](file-rename.md)) keeps a video's identity. A
  rename never makes a video missing.
