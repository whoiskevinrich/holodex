---
name: holodex-qa
description: How Holodex QA checklists are written (numbering, [smoke]/[agent]/[human] tags, sections by who verifies, plain-language human steps, human QA after merge). Use when writing or editing any QA checklist, in docs/testing-strategy.md, a design handoff or a plan, or when asking the owner to run QA.
---

# Holodex QA checklists

Each item is checked by one of three verifiers, and each verifier runs only its own section.

| Tag | Who checks it | How |
|---|---|---|
| `[smoke]` | An automated test or build gate (`go test`, `svelte-check`, the token-guard `rg`) | A green build means it passes. Name the test, and pre-check `[x]` what is already green |
| `[agent]` | An agent driving the running app (DOM, ARIA, network, computed style, API calls) | Deterministic, no judgment |
| `[human]` | A person | Legibility, contrast, aesthetics, "feels right" |

## Shape

- **Number every checkbox** `section.item` (`1.1`, `1.2`; nested `1.7.1`; lettered sub-sections
  `5a.1`) and say at the top to cite the number when filing a miss. Explanatory sub-bullets stay
  unnumbered. Put the tag after the number: `- [ ] 2.4 **[agent]** …`.
- **Group the sections by tag**: Setup, Smoke, Agent, Human. Sub-group by area inside each. Don't
  interleave tags.
- Add a short **run log** line saying which agent items were driven, and when.
- Layout example: `docs/design/metadata-enrichment-qa-checklist.md`. It predates per-item tags and
  the after-merge rule below, so don't copy its "Run this before merge" line.

## Writing the human section

Write for someone new to the project with limited CSS knowledge.

- Say who does setup (a developer or agent, never the person running the checks).
- Start with how to get there: the exact URL, what to click, how to reach each state.
- For each item: which page, what to do, and what right and wrong look like in plain words. Name a
  token (`--accent`, `--warn`) only in a parenthesis.

## When it runs

`[smoke]` and `[agent]` items run before the merge. **`[human]` QA runs after the merge to `main`**
and never holds a PR, an `In Review` move or a merge. In a worklog's `Up next`, a handoff sentence
or a closing summary, list the merge first and the human QA after it.
