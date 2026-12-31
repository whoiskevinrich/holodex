---
key: HOLODEX-685
status: in-progress
profile: full
depends-on: []
approved:
  design:
    on: 2026-12-30
    at: e08c3515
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

**Design package:** [always-suggested-tags.md](../specs/always-suggested-tags.md) (F102) ·
[always-suggested-tags-handoff.md](../design/always-suggested-tags-handoff.md) ·
[entity-relationships.md](../architecture/entity-relationships.md#a-videos-full-tag-set-is-a-view-over-its-own-tags-and-its-actors-always-tags) ·
[writeback.md](../architecture/writeback.md#tags-written-because-of-an-actor-are-recorded-per-video-and-never-linked-from-the-file)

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

- [x] spec `write-spec` → `docs/specs/**`
- [x] architecture `architecture` → `docs/architecture/**`
- [x] design `design-handoff` → `docs/design/**`
- [ ] backend → `{cmd,internal,providers}/**`
- [ ] frontend → `web/src/**`
- [ ] testing `testing-strategy`
- [ ] security `security-review`

## Up next — ordered (position = priority)

1. [ ] [backend] Slice 2: migration, reads, file saving and API — `internal/`, `cmd/`
2. [ ] [testing] Speed on the stress library against spec P0-12, recorded in `docs/testing-strategy.md`
3. [ ] [frontend] Slice 3: person, video and tag pages — `web/src/`  ⛔ blocked on #1
4. [ ] [security] Review what a visitor is sent (spec P0-10)  ⛔ blocked on #1

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-30 · session
- skills: implement, handoff
- handoff: Crossed into build: design signed off at e08c3515, draft PR #684 open. Start slice 2, the backend.
