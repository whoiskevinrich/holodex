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
- [x] backend → `{cmd,internal,providers}/**`
- [/] frontend → `web/src/**`
- [/] testing `testing-strategy`
- [x] security `security-review`

## Up next — ordered (position = priority)

1. [ ] [frontend] Browser check against the real backend, beside the mockup — `docs/plans/provider-value-tags-build.md`
2. [ ] [—] Mark the PR ready and merge it, as the owner asked  ⛔ blocked on #1

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-29 · session
- skills: handoff, code-review, design-handoff, architecture, implement, security-review
- handoff: Crossed into build: design signed off at 3dda068d, the owner approved the build plan, and a draft PR is open. Both slices are merged here, every Go, web and script check passes, and the security review found nothing. The browser check is running in the frontend session; next is closing the gates and merging the PR.
