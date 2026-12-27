---
key: HOLODEX-698
status: in-progress
profile: full
depends-on: []
release_note: Opening a person's page now refreshes their linked provider data in the background when it's more than 30 days old.
---

# HOLODEX-698 · Refresh a person's old provider data on open

Opening a person's page as the owner refreshes the providers already linked to them, if last fetched more
than 30 days ago. Done when every F22.6c rule has a test and the sweep and the manual Refresh actions
behave as before.

**Design package:** [metadata-plugins.md F22.6c](../specs/metadata-plugins.md#f226--on-demand-only) ·
[testing-strategy §60](../testing-strategy.md)

## Decisions (owner, 2026-12-26)

- A deliberate exception to F22's "nothing is fetched without a click", for a provider with a limited
  upstream API. It replaces bulk refreshes there.
- 30 days from the last successful fetch, as a named constant. No setting, and page opens aren't tracked.
- Linked providers only, owner only, people only. A failure is silent and waits for the next open.
- No visible indicator.

Settled while building, within the brief:

- A dismissed provider is skipped even when an older link remains. The manual Refresh still calls it.
- A clear or re-match made while the refresh runs wins, and that refresh saves nothing.
- A provider that answers with no values at all doesn't restart the 30 days, because the fetch time lives on
  the stored values.

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**` — F22.6c; the behaviour was approved in the owner's brief
- [x] architecture `architecture` → `docs/architecture/**` — no new fork; security-perimeter and observability-and-jobs state the exception
- [~] design `design-handoff` → `docs/design/**` — no visible surface: values update in place
- [x] backend → `{cmd,internal,providers}/**` — owner-gated refresh of a person's old links, reusing the shared per-provider step
- [x] frontend → `web/src/**` — the person page asks once per open; no visible UI
- [x] testing `testing-strategy` — §60, with mutation checks
- [x] security `security-review` — no findings; owner gate, provider allowlist and response contents traced

## Up next — ordered (position = priority)

1. [ ] [—] Owner merges the PR once CI is green — `docs/plans/HOLODEX-698.md`

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-26 · session
- skills: holodex-jira, holodex-ship, code-review, security-review, handoff
- handoff: Refresh on open is built, tested and reviewed, and every gate is settled. The owner's merge is next.
