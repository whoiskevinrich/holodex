---
# Flightplan worklog — one epic, one worklog, one definition of done.
key: HOLODEX-696
status: in-progress
profile: full
depends-on: []
approved:
  design:
    on: 2026-12-26
    at: b962e51a
release_note: You can now link similar people, and each person's page shows a row of the people similar to them.
---

# HOLODEX-696 · Similar people

The owner links people who are alike. Done when a link made on one person's page shows in the
"Similar to" row on both, and survives rescans, refreshes, merges and cleanup.

**Design package:** [similar-people.md](../specs/similar-people.md) ·
[entity-relationships.md](../architecture/entity-relationships.md) ·
[similar-people-handoff.md](../design/similar-people-handoff.md) + SVG

## Decisions (owner, 2026-12-26)

- Links only: no suggestions, nothing automatic. The other defaults are RD2 and RD4 to RD6 in the spec.
- The section sits above the videos (D1, RD3).
- One row of people shows, and a chevron opens the rest (D3).
- Suggestions were spun out to HOLODEX-697.

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/similar-people.md` (F99)
- [x] architecture `architecture` → `docs/architecture/entity-relationships.md`, "A link between similar people is stored as two mirrored rows"
- [x] design `design-handoff` → `docs/design/similar-people-handoff.md` + SVG, approved by the owner 2026-12-26
- [x] backend, slice 1: migration 0085, link and unlink, merge, cleanup, tests
- [/] frontend, slice 2: built and reviewed, waiting on the owner's comparison with the mockup
- [x] testing `testing-strategy` → `docs/testing-strategy.md` §60; server and web suites pass on the combined branch
- [x] security `security-review`: no problems found (owner-only writes, no hidden people shown)

## Build plan — two slices, one after the other, one PR

This session coordinates. Each slice is a child session on its own branch, cut from this branch and merged
back into it. The coordinator alone edits this worklog, pushes, and owns the PR and Jira.

**Contract between the slices**

- `GET /people/{id}` gains a top-level `similar_people`: an array, never null, in the order shown (by
  displayed name, ignoring case). Each entry has the fields of an entry in `GET /tags/{id}`'s `people`. People
  the People list hides are left out for everyone.
- `POST /people/{id}/similar` with `{"person_id": n}` → 200 `{"similar_people": [...]}`, the updated list.
  Linking twice is a 200 that changes nothing. 400 for a missing id or the person themselves; 404 if either
  person doesn't exist.
- `DELETE /people/{id}/similar/{similarID}` → 200 `{"similar_people": [...]}`; 404 if they aren't linked.
- Both writes are owner-only, like the person tag routes.

**Slice 1: storage and server.** Status: done and merged here (0ff0294f), build, vet and tests pass

- Read: the spec's P0-1 to P0-7, `entity-relationships.md` "A link between similar people…", the contract.
- Owns: `internal/**` (next free migration, `internal/repo/similar_people.go`, `internal/api/similar_people.go`,
  the person `idMoves`, `orphanAuthoredSQL`, the person detail response), and a new section in `docs/testing-strategy.md`.
- Done when: `go build ./...`, `go vet ./...` and `go test ./...` pass. Tests cover both directions, linking
  twice, self-link, a missing person, visitor refusal, hidden people, merge (shared links, and the two linked to
  each other), the 30-day cleanup, delete, migration up and down, and P0-7.

**Slice 2: the person page.** Status: done and merged here (32f6996c), web checks, tests and build pass

- Read: `similar-people-handoff.md` and its SVG, the spec's P0-1 to P0-5, the contract.
- Hidden people: `GET /search` still returns them, and linking one would show nothing. The dialog leaves out
  results with no `video_count`, as the row and the chips do.
- Owns: `web/src/**` (`PeopleGrid`, the new `SimilarPeoplePicker`, the person page, `api.ts`, `types.ts`,
  the entity folder's `CLAUDE.md`), and the web part of slice 1's testing section.
- Done when: the web checks and tests pass. The page is checked in the browser as owner and visitor, at desktop
  and phone widths, in every state in the handoff. Video, film and tag pages draw their people as before.

**Then, here:** the full checks on the combined branch, a code review and `/security-review` in subagents, and the
built page beside the approved mockup for the owner. Merging to `main` stays the owner's decision.

## Up next — ordered (position = priority)

1. [ ] [frontend] Owner compares the built page with the approved mockup, then PR 669 can be marked ready — `docs/design/similar-people-mockup.svg`

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-26 · ticket and spec
- skills: write-spec, handoff, design-handoff, architecture, coordinate, implement, security-review
- handoff: Both slices are merged, all checks pass, and the reviews are done (one late-answer bug fixed). Held short of in-review on the owner comparing the built page with the mockup; on a yes, tick frontend and mark PR 669 ready.
