---
# Flightplan worklog — one epic, one worklog, one definition of done.
key: HOLODEX-668
status: in-progress          # DERIVED from the Gates below; only `done` and `released` are read from here.
profile: full                # storage-format change (separator + migration) and a sanitizer-perimeter change, with a small UI touch
release_note: Summaries, film descriptions and person bios now keep their line breaks, on the page and when written back to the file.
---

# HOLODEX-668 · Keep line breaks in long-text fields

Done means a multi-line summary, description or bio keeps its line breaks from file, provider or
owner input through storage, display, writeback and undo, while every other field still turns a
line break into a space.

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**`. `metadata-curation.md` F30.6d (new) and the F30.6b exception.
- [x] architecture `architecture` → `docs/architecture/**`. `metadata-providers.md` "Unit separator between stored multi-values" (rejected: escaping `\n`, a JSON array column, a text marker in the file tag); `security-perimeter.md` notes the `long_text` exception.
- [~] design — no new screen or control; existing text blocks only gain `whitespace-pre-line`. Owner chose to skip on 2026-12-16.
- [ ] backend → `{cmd,internal,providers}/**`
- [ ] frontend → `web/src/**`
- [ ] testing `testing-strategy`
- [ ] security `security-review`

## Up next — ordered (position = priority)

1. [ ] [backend] Introduce the `U+001F` separator constant and switch every join and split to it — `internal/repo/enrichment.go`, `provider_aliases.go`, `video_pairs.go`, `internal/writeback/snapshot.go`, `internal/writequeue/writequeue.go`
2. [ ] [backend] Migration: `replace(value, char(10), char(31))` on `entity_enrichment` and the audit value; snapshot `prior_value` as a Go bootstrap backfill, multi-value fields only — `internal/db/migrations/`, `cmd/holodex`
3. [ ] [backend] `SanitizeValue` keeps `\n` (with `\r\n` turned into `\n`) for `long_text` fields only; keep the anti-spoofing removal elsewhere — `internal/enrich/service.go`
4. [ ] [frontend] `whitespace-pre-line` in `ExpandableText`, the source preview and the writeback-dialog long-text rows — `web/src/lib/components/`
5. [ ] [testing] Round-trip a multi-line overview: edit → store → writeback → rescan → undo; non-long-text fields still collapse — `docs/testing-strategy.md`
6. [ ] [security] `/security-review` on the sanitizer change before merge.
7. [ ] [—] Clear `needs-spec` / `needs-adr` on HOLODEX-668 once the docs reach `main`.

## Session log — newest first (cap: last 8 sessions; older → archive/)

### 2026-12-16 · design
- skills: architecture, holodex-jira, holodex-ship, handoff
- handoff: Spec and architecture are pushed and the owner skipped the design gate; run `/implement` to cross into build, then start at Up next 1 (the separator constant).

## Dropped — newest first (the reason is the point)
