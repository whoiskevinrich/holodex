---
key: HOLODEX-707
status: in-progress
profile: full
depends-on: []
release_note: You can now map a provider's value to a tag, and every person with that value gets it.
approved:
  design:
    on: 2026-12-29
    at: 3dda068d
---

# HOLODEX-707 · Map a provider's value to a tag

The owner says which tag a value stands for, and every person showing that value gets the tag. Done when
every P0 line of the spec has a test, and making a mapping then deleting it leaves all tags as they were.

**Design package:** [provider-value-tags.md](../specs/provider-value-tags.md) ·
[provider-value-tags-handoff.md](../design/provider-value-tags-handoff.md)

**Build plan:** [provider-value-tags-build.md](provider-value-tags-build.md). This branch is the integration
branch, and its coordinator session owns this worklog.

## Decisions (owner, 2026-12-29)

The product rules are in the spec, RD1 to RD6. For the design handoff:

- **Editor A**: map one value from the row where it shows on the person's page, in an inline editor
  like the existing "Use as source for…" one. A table of all of an attribute's values stays P1-1.
- **People only.** Videos were dropped the same day: an alias or a merge already does the job there.

## Architecture

- [entity-relationships.md](../architecture/entity-relationships.md#mapped-tags-keep-their-reasons-in-a-ledger-beside-the-tag-links):
  where a tag's reasons, waits and removals are stored, and when mappings are checked again.

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**`
- [x] architecture `architecture` → `docs/architecture/**`
- [x] design `design-handoff` → `docs/design/**`
- [ ] backend → `{cmd,internal,providers}/**`
- [ ] frontend → `web/src/**`
- [/] testing `testing-strategy`
- [ ] security `security-review`

## Up next — ordered (position = priority)

1. [ ] [backend] Slice 1 in its own session, at the same time as 2 — `docs/plans/provider-value-tags-build.md`
2. [ ] [frontend] Slice 2 in its own session — `docs/plans/provider-value-tags-build.md`
3. [ ] [testing] Merge both on the owner's yes, then run every check  ⛔ blocked on #1 and #2
4. [ ] [security] Run `/security-review` on the combined branch  ⛔ blocked on #3
5. [ ] [frontend] Browser check against the real backend, beside the mockup  ⛔ blocked on #3

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-29 · session
- skills: handoff, code-review, design-handoff, architecture, implement
- handoff: Crossed into build: design signed off at 3dda068d, the owner approved the build plan, and a draft PR is open. Slices 1 and 2 run in parallel sessions; next is merging them, on the owner's yes.
