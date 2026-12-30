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
- [x] backend → `{cmd,internal,providers}/**`
- [x] frontend → `web/src/**`
- [x] testing `testing-strategy`
- [x] security `security-review`

## Up next — ordered (position = priority)

1. [ ] [—] Merge the PR, as the owner asked, once CI passes
2. [ ] [—] Say in the handoff's status line that several tags per mapping is built (left alone here, because the owner's sign-off is pinned to that file)
3. [ ] [—] Start slice 3 (HOLODEX-710) from the merged `main`, on the owner's go-ahead

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-30 · session
- skills: coordinate, write-spec, architecture, design-handoff, implement, code-review, security-review, testing-strategy, handoff
- handoff: Built, reviewed and tested, with migration 0087. The owner approved the design with option A for both choices, and the test-plan edit that auto mode had blocked. The slice's session did the security review itself, without separate reviewers, and found nothing; the coordinator read the whole change. Before merging, `main` came in with the resting-pointer fixes (HOLODEX-712 and HOLODEX-713); both changed `TagAddInput.svelte`, and the changes combine without conflict. Next is merging the PR once CI passes.
