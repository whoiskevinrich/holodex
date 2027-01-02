---
key: HOLODEX-732
status: in-progress
profile: full
depends-on: []
release_note:
---

# HOLODEX-732 · Owner area as one integrated app

Coordinating epic. Each slice is built under its own Jira child, branch and worklog; this file records
the shared decisions.

**Plan:** [owner-area-build.md](owner-area-build.md) ·
**Design package:** [owner-area-handoff.md](../design/owner-area-handoff.md) ·
[rail](../design/owner-area-rail-mockup.svg) · [overview](../design/owner-area-overview-mockup.svg) ·
[settings](../design/owner-area-settings-mockup.svg)

## Gates — definition of done

- [ ] spec `write-spec` → `docs/specs/**` — edit F35 (slice 1) and F41 (slice 3) in place
- [ ] architecture `architecture` → `docs/architecture/**` — config-and-settings.md, slice 3
- [/] design `design-handoff` → `docs/design/**` — slices 1 to 3 drafted, waiting for the owner; slice 4 not drawn
- [ ] backend → `{cmd,internal,providers}/**`
- [ ] frontend → `web/src/**`
- [ ] testing `testing-strategy`
- [ ] security `security-review` — counts endpoint (slice 1), settings (slices 3 and 5)

## Up next — ordered (position = priority)

1. [ ] [design] Owner approves the plan and the mockups for slices 1 to 3
2. [ ] [design] Owner decides whether the inside of the Duplicates page gets its own slice; today only its frame changes
3. [ ] [—] Create one Jira child per slice; link HOLODEX-140 to slice 3
4. [ ] [—] Start slice 1  ⛔ blocked on #1

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2027-01-01 · session
- skills: coordinate, design-critique, holodex-jira, design-handoff, manager-check, handoff, code-review
- Owner chose the side rail over grouped top tabs, and asked for docs to be updated with each slice.
- Plan review found that reverting slice 3 could purge files early; the plan now covers it.
- Doc review against the source: Overview keeps every warning on today's cards; slice 1 branches from this branch.
- handoff: The plan and the mockups for slices 1 to 3 are drafted; nothing is built. Next, the owner approves them, then slice 1 starts as its own session.
