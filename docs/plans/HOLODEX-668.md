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
- [x] backend → `{cmd,internal,providers}/**`. `model.MultiValueSep` (U+001F) for every stored join and split (`repo/enrichment.go`, audit rows in `api/writeback.go` and `writequeue`, `writeback/snapshot.go`); `SanitizeFieldValue(s)` keeps `\n` for the registry's long-text fields at every decision, writeback, queue and provider site; migration `0082` (plain SQL, snapshots of long-text fields keep their line break); the change fingerprint hashes the separator as a newline, so the upgrade moves no video's changed_at. Provider contract updated.
- [x] frontend → `web/src/**`. `whitespace-pre-line` on `ExpandableText`, `SourceValueClamp`, and the long-text rows of `EntityDetails` and `AutoFieldRows`. Browser QA on `backend-stress-open-9600` + `web-9600` (video 9146): three lines with a blank one show on the page and in the Edit Overview modal.
- [x] testing `testing-strategy`. `docs/testing-strategy.md` §52: L1–L6 Go (incl. MKV/MP4 integration round trip), W1 vitest; mutation checks caught. `go test` for the touched packages, `npx vitest run` (1217) and `npm run check` (0 errors) pass.
- [x] security `security-review`. No findings (2026-12-16): values stay escaped Svelte text, tools get the value as one argv element or escaped XML, only display-only long-text fields keep `\n`, and U+001F can't be smuggled in because the sanitizer strips control characters. Owner gate unchanged.

## Up next — ordered (position = priority)

1. [ ] [—] On merge: check HOLODEX-668 moved to Done, and clear its `needs-spec` / `needs-adr` labels.
2. [ ] [—] Pin this epic's `Decided in: pending squash` line (`metadata-providers.md`) to the squash commit → follow-up.
3. [ ] [backend] Long-text line breaks for an operator-mapped `display: long_text` field → HOLODEX-670

## Session log — newest first (cap: last 8 sessions; older → archive/)

### 2026-12-16 · build
- skills: code-review high --fix (4 fixed: migration would have moved changed_at for every multi-value video; UTF-8 cut at the length cap; a doc comment; the deferred mapping gap filed as HOLODEX-670), security-review (no findings)
- handoff: Every gate is settled and the PR is marked ready; next is merge, then the Up next 1 sweep.

### 2026-12-16 · design
- skills: architecture, holodex-jira, holodex-ship, handoff, implement, code-review, security-review
- handoff: Crossed into build — design skipped by the owner, no sign-off needed; draft PR open. Start at Up next 1 (the separator constant).

## Dropped — newest first (the reason is the point)
