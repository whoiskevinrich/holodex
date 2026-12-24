---
key: HOLODEX-686
status: in-progress
profile: backend
depends-on: []
release_note: A very long search now says it is too long when you type or save it, and smart playlists already saved with one, or with a very long duration, open again.
---

# HOLODEX-686 · A query near the length limit can always be read back

Done means any query Holodex accepts is stored and put in the URL in a form it can read again, and
`FuzzParse` no longer fails at random on it.

**Design package:** [query-language.md P0-9](../specs/query-language.md) ·
[security-perimeter.md, "Query expressions"](../architecture/security-perimeter.md#query-expressions-are-untrusted-input-bounded-before-any-lookup) ·
[testing-strategy §38.1 Q3, Q4](../testing-strategy.md)

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**` — query-language P0-9
- [x] backend → `{cmd,internal,providers}/**` — canonical text capped at 1,000 bytes in `Canonicalize`; saved definitions read up to 4,000; durations capped in seconds
- [x] testing `testing-strategy` — §38.1 Q3, Q4; fuzzed for 400 s with no failure

## Up next — ordered (position = priority)

1. [ ] [—] Merge the PR once CI is green — `docs/plans/HOLODEX-686.md`

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-23 · session
- skills: code-review, handoff
- handoff: the length and duration fixes are built and tested, and a longer fuzz run is clean. The PR just needs CI and a merge.

## Dropped — newest first (the reason is the point)
