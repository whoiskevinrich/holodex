---
key: HOLODEX-685
status: in-progress
profile: full
depends-on: []
release_note: You can now choose whether a person's tag always applies to their videos or is only suggested for them, and remove it from a single video.
---

# HOLODEX-685 · Always and Suggested person tags

Each tag on a person is **Always** or **Suggested** for the videos that person acts in. Always tags count as the
video's tags everywhere in Holodex. Suggested tags are offered on the video page and do nothing until the owner adds
them. The owner can take an Always tag off one video. Done when every P0 line of the spec has a test, and upgrading
changes no file and no pending write.

**Why:** a trait such as "brown hair" is mostly true of a person but not in every video.

## Decisions (owner, 2026-12-30)

- An Always tag counts everywhere: search, filters, tag counts and smart playlists. Taking it off a video takes that
  video out of all of them.
- Existing and new person tags are Suggested, those from provider value mappings included. Exception: tags already
  saved to files from actors (the F98 actor switch) become Always, so no file loses one on its next writeback.
- The person page shows two labelled groups, "Always on their videos" and "Suggested for their videos". A menu on
  the chip moves a tag between them. Rejected: one row with dashed chips, because the dash has to be learned.

## Shown in the mockup, to confirm at the design sign-off

- Video page: an Always tag sits with the video's own chips, with a person mark. Its × takes it off this video only.
- "Suggested from <actor>": + adds the tag to the video, × dismisses it for this video.
- "Not on this video": each Always tag taken off, the actor it comes from, and **Put back**.

## Proposed defaults, for the spec to confirm

- Actors only, as F98.
- If one actor has the tag as Always and another as Suggested, Always wins.
- A removal belongs to the video and the tag. It survives rescans, refreshes and a new actor with the same tag.
- Adding a suggested tag makes it the video's own, so it stays if the person later loses the tag.
- A suggestion isn't shown when the video already has the tag.
- Visitors see Always tags, because search finds them. They never see suggestions or removals.
- Only Always tags are saved to files, and only when the tag's actor switch is on. A removed one comes off the file
  on the next writeback.
- Completeness still scores only the video's own tags.

## Known risks

- **Many readers.** About 20 places in `internal/repo` read `video_tags` directly: `query_compile.go`, `repo.go`
  (filters, counts, related videos, search counts), `films.go`, `resolved_values.go`, `tag_hierarchy.go`,
  `video_pairs.go`, `video_clone.go`. Each must be classed as "own tags" or "all tags". One missed makes a count
  disagree with its list.
- **Never copy into `video_tags`.** `entity-relationships.md` ("Person tags are their own join") rejected it and
  names a read-time join through `video_people` instead. The architecture doc decides its form.
- **Speed.** Tag counts and search gain a join. Measure on the stress fixture before and after.
- **Upgrade exception and parents.** An actor's child tag can save a parent whose switch is on
  (`SavedPersonTags`). The migration must cover that case, or files lose the parent.
- **Merges and copies.** Removals and the Always setting must survive tag merges, person merges, renames, trims and
  duplicate resolution.
- **Specs this reverses.** F97 (Non-Goals, RD2, P0-6) and F98 (RD3, P0-5, P0-6) say person tags don't affect videos.

## Slices

In order, one child session at a time. All build on this branch and land as one PR, so `main` never holds half of it.

| # | Slice | Owns | Done when |
|---|---|---|---|
| 1 | Design package | `docs/specs/`, `docs/architecture/`, `docs/design/` | Spec, architecture section and handoff with mockup written, F97 and F98 updated, and the owner has signed off |
| 2 | Backend | `internal/`, `cmd/` | Migration, reads, file saving and API built. Every backend P0 has a test, and tag counts match their lists. Timings recorded |
| 3 | Web | `web/src/` | Both pages match the approved mockup at phone and desktop width, with component tests. Security review done |

If slice 2 is too large for one session, it splits at file saving.

The coordinator keeps the worklog, Jira, `/implement`, `/handoff`, and pushing and the PR.

## Out of scope

- Choosing Always or Suggested on a provider value mapping.
- Changing many people's tags at once.
- Credits other than actors.

## Gates — definition of done

- [ ] spec `write-spec` → `docs/specs/**`
- [ ] architecture `architecture` → `docs/architecture/**`
- [ ] design `design-handoff` → `docs/design/**`
- [ ] backend → `{cmd,internal,providers}/**`
- [ ] frontend → `web/src/**`
- [ ] testing `testing-strategy`
- [ ] security `security-review`

## Up next — ordered (position = priority)

1. [ ] [—] Slice 1: design package

## Session log — append-only (cap: last 8 sessions; older → archive/)
