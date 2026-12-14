---
name: holodex-ship
description: Holodex's checklist for committing, pushing, opening a PR and marking it ready (code review, artifacts, secrets, Jira sync, worklog, Draft versus ready, merging main, squash). Use before any git commit, git push, gh pr create, gh pr ready or gh pr merge in this repo.
---

# Commit, push and PR

This is the repo's gate list for publishing work. `/handoff` updates the worklog and `/implement`
opens the first PR; run them where named below instead of doing their work by hand.

## Commit subjects and PR titles

- Clean Conventional Commits: `release-please` and `git-cliff` parse them into the changelog.
- **No Jira key** in the subject or PR title; the branch name carries it.
- Agent-tooling work (`.claude/`, agent plumbing in `scripts/`) is `chore(flightplan): …`, never
  `feat` or `fix`. Both changelog tools hide `chore`, and neither can filter by scope.

## Before every commit

1. Run **`/code-review high --fix`** on the changed code, always. It supersedes `/simplify` here:
   same reuse, simplification and efficiency pass, plus correctness bugs, so running both is
   redundant.
2. If the change touched **auth, access or infrastructure**, run **`/security-review`**.
3. Confirm the matching **spec, architecture, design and testing** artifacts were created or
   updated (`.claude/CLAUDE.md`, "Change-routing rules").
4. Confirm there are **no secrets, credentials or PII** in the diff (`.claude/CLAUDE.md`, "Secrets
   & publishing").
5. If the change touched the **frontend**, honor `.claude/rules/frontend-theming.md`: no hardcoded
   styling, and QA Cinémathèque.
6. Leave `graphify-out/` out of feature commits.

## Before every push or PR

1. Sync task tracking in **Jira (project `HOLODEX`)**: triage and refresh the affected issues
   (status, links).
2. **Update the flightplan worklog in the same push, not after**, by running **`/handoff`**. It
   ticks the gates this push closed, records deliberate skips, reorders `Up next`, authors
   `release_note`, writes the handoff sentence and manages the `fp:ready-to-build` label, and it
   keeps the session log append-only. Commit `docs/plans/HOLODEX-<key>.md` with the changes it
   describes.
3. Re-confirm the pre-commit list above for everything in the push.
4. Scan the working tree for secrets and PII.

## Draft, ready and merge

- **No PR during design.** While any design-phase gate (spec, architecture, design) is open, push
  only; `/implement` is what opens the PR.
- Once it may exist, open with `gh pr create --draft` whenever work remains. Drop `--draft`, or
  mark a Draft ready, only when every gate in `.claude/flightplan.yaml` is satisfied. Marking ready
  moves the ticket to `In Review`. An epic and its children are moved by hand, then and again on
  merge (the `holodex-jira` skill).
- **Before marking ready, make sure `main` is in, but check whether it needs to be.**
  `gh pr ready` on a **conflicting** PR silently drops the `jira-sync` event, so the ticket never
  reaches `In Review`. That is the only reason for this step:
  - `git fetch origin`. If `origin/main` is already an ancestor of the branch there is nothing to
    merge. Say so and move on; don't make an empty merge commit.
  - Otherwise `git merge origin/main`. Never rebase: the branch is already on `origin` and a rebase
    would need a force-push. **Stop and report on conflict** rather than resolving silently.
  - **Compare against `origin/main`, never the local `main` ref.** A worktree's local `main` goes
    stale fast. During HOLODEX-452 it was 52 commits behind, and `git diff main...HEAD` reported
    117 changed files under `web/` for a branch whose real scope was 24. For a branch's true extent
    use `git diff origin/main...HEAD` after a fetch.
- **This repo is squash-only.** `gh pr merge --merge` is refused. Squash and pass a clean
  Conventional `--subject`, because `release-please` and `git-cliff` parse it into the changelog.
  Keep the Jira key out of it.
