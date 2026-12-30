---
key: HOLODEX-709
status: in-progress
profile: full
depends-on: [HOLODEX-707]
release_note: One provider value can now add several tags to a person.
---

# HOLODEX-709 · Map one provider value to several tags

A mapping gives one tag today (F100). Done when one value can give several, each tag can be added or removed without
disturbing the others, and mappings made before this change work as they did.

**Plan:** [attribute-values-and-filters.md](attribute-values-and-filters.md), slice 2. The coordinator session owns
this worklog.

## Decisions (owner, 2026-12-30)

Q1 to Q4 in the plan, and its "Later" section for what this slice must leave room for.

## Gates — definition of done

- [ ] spec `write-spec` → `docs/specs/**`
- [ ] architecture `architecture` → `docs/architecture/**`
- [ ] design `design-handoff` → `docs/design/**`
- [ ] backend → `{cmd,internal,providers}/**`
- [ ] frontend → `web/src/**`
- [ ] testing `testing-strategy`
- [ ] security `security-review`

## Up next — ordered (position = priority)

1. [ ] [spec] Update the F100 spec, architecture and design for several tags per mapping
2. [ ] [design] Owner's sign-off on the mockup
3. [ ] [backend] Build it

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-30 · session
- skills: coordinate
- handoff: Slice 1 is merged. A child session writes this slice's spec, architecture and mockups, then stops for the owner's sign-off.
