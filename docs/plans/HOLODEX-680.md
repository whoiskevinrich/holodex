---
key: HOLODEX-680
status: in-progress
profile: backend
depends-on: []
release_note: Write to file now always writes a film's or studio's own name, never its display name or an alias.
---

# HOLODEX-680 · Writeback writes films and studios by canonical name

Done means the Write to file dialog shows and writes the canonical name of a video's film and studio,
whatever spelling a display-name choice, a provider or a Custom value uses, and the row reads in sync
once the file holds that name.

**Design package:** [spec P0-11](../specs/entity-identity.md) and [films P0-7](../specs/films-entity.md) · no architecture (no technology fork) · no design (no UI change) · [testing-strategy, HOLODEX-680 row](../testing-strategy.md)

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**`
- [x] backend → `{cmd,internal,providers}/**`
- [x] testing `testing-strategy`

## Up next — ordered (position = priority)

1. [ ] [—] Merge the PR once CI is green — `docs/plans/HOLODEX-680.md`
2. [ ] [backend] File rename's `{studio}` token still uses an alias → HOLODEX-681

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-23 · films and studios are written by canonical name
- skills: code-review, handoff
- handoff: A film's Film and Title values now carry its canonical name (`FilmAttachment.CanonicalName`), and studio values go through `studioNamer` on the detail read, the write request and the film studio cascade. The PR just needs CI and a merge. A full-film video's page heading and playlist tile now show the film's canonical name too, because that value is what gets written.

## Dropped — newest first (the reason is the point)
