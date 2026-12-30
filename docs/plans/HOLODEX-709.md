---
key: HOLODEX-709
status: in-progress
profile: full
depends-on: [HOLODEX-707]
release_note: One provider value can now add several tags to a person.
approved:
  design:
    on: 2026-12-30
    at: b2b5837d
---

# HOLODEX-709 · Map one provider value to several tags

A mapping gives one tag today (F100). Done when one value can give several, each tag can be added or removed without
disturbing the others, and mappings made before this change work as they did.

**Design package:** [provider-value-tags.md](../specs/provider-value-tags.md) ·
[provider-value-tags-handoff.md](../design/provider-value-tags-handoff.md) ·
[mockup](../design/provider-value-tags-mockup.svg) · [choices](../design/provider-value-tags-options.svg)

**Plan:** [attribute-values-and-filters.md](attribute-values-and-filters.md), slice 2. The coordinator session owns
this worklog.

## Decisions (owner, 2026-12-30)

Q1 to Q4 in the plan, and its "Later" section for what this slice must leave room for.

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**`
- [x] architecture `architecture` → `docs/architecture/**`
- [x] design `design-handoff` → `docs/design/**`
- [ ] backend → `{cmd,internal,providers}/**`
- [ ] frontend → `web/src/**`
- [ ] testing `testing-strategy`
- [ ] security `security-review`

## Up next — ordered (position = priority)

1. [ ] [testing] Add the new cases to section 66 of `docs/testing-strategy.md`
2. [ ] [backend] Build it, then the frontend

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-30 · session
- skills: coordinate, write-spec, architecture, design-handoff, implement
- handoff: Crossed into build. The owner approved the design with option A for both choices, at b2b5837d; the draft PR is open. The test-plan edit (item 1) needs the owner's OK, because auto mode blocked it. The build starts at item 2.
