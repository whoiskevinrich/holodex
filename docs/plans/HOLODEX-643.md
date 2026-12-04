---
key: HOLODEX-643
status: in-review
profile: ui
release_note: "The video page's File name row now shows the new name as soon as you change the title, a person or the studio, without refreshing the page."
---

# HOLODEX-643 · Video page File name row doesn't update after a metadata edit

Done when an edit saved on the video page (a decision, a curated value, a person or studio change)
reloads the Maintenance section's File name row, so "Would be" and the reason follow the edit.

## Gates — definition of done

- [~] design `design-handoff` → `docs/design/**` — no UX change: the row looks the same, it only reloads after an edit
- [x] frontend → `web/src/**` — `FileNameRow` reloads on its new `refresh` prop (latest load wins, an action drops an in-flight load); `media/[id]` bumps `detailVersion` in `applyMediaDetail`
- [x] testing `testing-strategy` — `FileNameRow.svelte.test.ts`: reloads on a refresh change; an older plan landing last doesn't win (fails with the guard removed)

## Up next — ordered (position = priority)

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-03 · File name row follows edits
- skills: code-review, handoff
- handoff: Fixed and tested, not yet checked in the running app; next move is review and merge of the PR.

## Dropped — newest first (the reason is the point)
