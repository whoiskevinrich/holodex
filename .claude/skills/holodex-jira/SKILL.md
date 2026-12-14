---
name: holodex-jira
description: Working with Holodex's Jira project (HOLODEX) - creating, linking and labelling issues, what each status means, which transitions CI fires, and sweeping an epic's child issues. Use before creating or editing a HOLODEX issue, capturing a deferred item, transitioning an issue, or marking an epic's PR ready or merged.
---

# Holodex Jira

Project **HOLODEX** (`whoiskevinrich.atlassian.net`, team-managed). Scope every interaction to it.
Full reference: `docs/reference/jira-pipeline.md`.

## Issues

- **Hierarchy:** Epic (an F## feature or phase), then Story (`feat`), Bug (`fix`) or Task
  (`refactor`/`perf`/`docs`/`test`/`ci`/`build`/`chore`), then Sub-task. Link a child to its parent
  with the **`parent`** field; there is no "Epic Link".
- **Priority and labels:** map `[P·effort]` to Priority (P1 is High, P2 Medium, P3 Low) plus area
  labels.
- **Artifact labels:** `needs-spec`, `needs-adr`, `needs-design`, `needs-security-review` mirror the
  change-routing table in `.claude/CLAUDE.md`. Apply one when the change enters that row; clear it
  when the artifact lands.

## Capturing a deferred item

Creating the issue is half the job: **link it in the same step**. The GitHub-for-Jira panel
associates work only through a branch name carrying the key, and a spun-out issue has no branch, so
the link is its only trace.

- A **child** of an epic takes the `parent` field.
- A **sibling** spun out of work in flight takes a `Relates` link to the issue it came from.

Then name it in that epic's worklog so the epic records what it shed.

## Statuses and transitions

To Do, In Progress, In Review, Done, Released. *In Progress* covers the whole build, **including
while a Draft PR is open**. *In Review* means the PR was marked ready for review. *Done* means
merged to `main`. *Released* means shipped in a tagged GHCR image.

Transitions run through direct Jira REST calls, not Jira Automation, which meters a shared
Free-plan quota. Flightplan's SessionStart hook fires **In Progress**; CI fires **In Review**,
**Done** and **Released** (`.github/workflows/jira-sync.yml` and `release.yml`, scripts in
`scripts/`). Not Smart Commits: commits stay clean.

CI skips two cases (`scripts/lib/jira-sync.mjs`), so check them yourself:

- **An Epic is never auto-transitioned**, even on a branch carrying its key. Move it by hand, once its
  gates and children support the status.
- **A merged PR touching only `docs/**` doesn't fire `Done`**, unless the worklog's posture has no
  design-phase gate (such as `chore`).

## Child issues never move on their own

`scripts/jira-branch-sync.mjs` passes only the keys in the branch name, and nothing walks to
children. A child of an epic stays `In Progress` when its work lands, so sweep it **by hand, with
the epic**: to `In Review` when the PR is marked ready, to `Done` on merge. Committed code is not
`Done`; a branch can still be abandoned. Put both sweeps in the worklog's `Up next` so they survive
a context reset.
