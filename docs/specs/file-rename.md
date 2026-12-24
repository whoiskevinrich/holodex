# Spec: Rename media files from a template (F86)

**Status**: Draft
**Phase**: Library management (owner-only)
**Owner**: Project owner
**Date**: 2026-10-27
**Epic**: [HOLODEX-602](https://whoiskevinrich.atlassian.net/browse/HOLODEX-602). The brainstorm of
2026-10-27 is recorded in the epic description.

**Builds on**:
- [Keep a video's identity when its file moves](video-identity-on-move.md) (F79). Its non-goal
  "renaming or moving files from inside Holodex" is this feature. F79's move recognition is also the
  safety net that keeps a video's identity if Holodex stops partway through a rename (P0-9).
- [Filename extraction](metadata-extraction.md) (F48). Every rename template is also read back as a
  filename pattern (P0-11), using F48's token grammar, its `{edition-…}` and `{part-N}` markers and
  its review routing.
- [File maintenance](video-file-maintenance.md). Its held originals block a rename (P0-8).

**Architecture**: [file-rename.md](../architecture/file-rename.md); the name bound is in
[security-perimeter.md](../architecture/security-perimeter.md).
**Design**: [file-rename-handoff.md](../design/file-rename-handoff.md).

**Touches the filesystem with values that come from metadata. A `/security-review` sign-off is
required before merge** (label `needs-security-review`).

---

## Problem Statement

Holodex keeps rich, curated metadata about every video, but the files on disk keep whatever names
they arrived with. Those names are often junk from a download or a rip. They are useless to a person
browsing the share and to another media server reading the same folders, and they say nothing about
which video a file is if Holodex's library were lost. Today the owner renames files by hand outside
Holodex. That is slow, and until F79 it also cost the video its curation.

## Goals

1. **The owner can give every file a name built from its metadata**, from one ordered list of
   templates, without leaving Holodex.
2. **A rename never costs a video anything.** It keeps its identity, its place in "Date added" and
   "Updated", its curation, links, playlist places, provider data, thumbnail and montage.
3. **Nothing is ever overwritten or lost.** A rename that would clash with a file Holodex doesn't
   track is refused. Every rename is recorded and the latest one can be undone.
4. **The same name works on Windows and Linux.** One name, valid on both, everywhere.
5. **Names stay true without churn.** When metadata changes after a file is named, the owner sees
   the stale names and decides when they change. A name the owner fixed by hand is never fought.

## Non-Goals

- **Moving files between folders.** A rename stays in the file's own folder. Folder templates are
  deferred (P2).
- **A link or shortcut "view" tree** beside the real files. Rejected on 2026-10-27: the owner wants
  the real files renamed.
- **Renaming files that travel with a video**, such as subtitle `.srt` files. They keep their old
  names for now (P2).
- **Telling another media server about a rename.** It finds the file on its own next scan (P2).
- **Numbered duplicates such as `(2)`.** A number depends on the order of a run and changes between
  runs. A collision uses the video's own id instead (P0-6).
- **Renaming people's or studios' images**, or any file Holodex created itself.

## Concepts

- **Template.** A filename pattern with tokens, such as `[{studio}] {title} ({year})`. The owner
  keeps an **ordered list** of templates. A template names the extension-less part of the file; the
  extension never changes.
- **Desired name.** The name the first fitting template (P0-2) gives a video from its resolved
  values today.
- **Holodex-written name.** A name that Holodex itself gave the file, as recorded in the rename
  record (P0-10).
- **Out of date (drift).** A video whose current name is Holodex-written but no longer equals its
  desired name, because its metadata has changed since.
- **Name lock.** A per-video switch. A locked video is never renamed by any trigger.

## User Stories

- As the **owner**, I want to preview what every file would be called before anything changes, so
  that I can tune my templates without touching the disk.
- As the **owner**, I want to rename one video, a selection, or everything in the plan, so that I
  can adopt the feature gradually.
- As the **owner**, I want a provider id in the name, so that another media server matches the file
  and the file identifies itself even without Holodex's library.
- As the **owner**, when I correct a title, I want to see which file names are now stale and apply
  them when I choose, or have them follow along when Holodex next writes into the file.
- As the **owner**, I want newly imported junk names cleaned up on their own once their metadata has
  settled, if I turn that on.
- As the **owner**, when I rename a file by hand, I want Holodex to leave that name alone.
- As the **owner**, I want to undo a rename I didn't like.
- As the **owner**, when two videos would get the same name, I want both to be named, predictably,
  without one overwriting the other.
- As a **visitor**, I never see renaming controls, plans, drift or locks.

## Requirements

### Must-Have (P0)

**P0-1. Template tokens.** A template is literal text plus tokens. Every token is one the filename
grammar (F48) can read back, so a name Holodex writes is also a name Holodex can parse:

| Token | Renders | Read back as |
|---|---|---|
| `{title}` | the resolved value | the same field |
| `{studio}` | the resolved studio, by its canonical name, never an alias or its display name | the same field |
| `{people}` | the cast, joined with the configured people delimiter; each person once, by their name, never an alias | the cast |
| `{year}` | the year of the release date, four digits | the release year |
| `{edition}`, `{part}` | the F48 markers `{edition-…}` and `{part-N}` | the same field |
| `{provider-1-id}` (one per provider) | an identity marker, `{provider-1-<id>}` | an identity hint (P0-11) |
| `{film}` | a film marker, `{film-<name>}`, naming the video's linked film by its canonical name, never its display name | the film's name, never a film link |

- A template with no `{title}` and no identity token is refused when saved, because it could name
  many unrelated videos the same.
- A template that repeats a token, or names a token that doesn't exist, is refused when saved. F48
  accepts an unknown token in a filename pattern; a rename template does not.
- A template's own text, outside its tokens, follows the character rules of P0-4: one that contains
  a character no file name may hold, such as `:` or `/`, is refused when saved, never cleaned
  silently. `!` and `;` are allowed in a template's own text: the owner typed them on purpose.
- An identity token renders only from an id the video's provider match has confirmed. A video
  without one doesn't fit that template.
- **The studio token** (HOLODEX-681) names the same studio writeback writes
  ([entity-identity P0-11](entity-identity.md)). A credit that carries a provider's id names the studio
  holding that id. A value that names no studio Holodex knows is used as spelled. A file Holodex already
  named with an alias becomes out of date.
  - Given studio `Warner Bros.` with alias `WB` and template `[{studio}] {title}`, a video titled
    `My Title` whose studio reads `WB` is named `[Warner Bros.] My Title`.
- **The film token** (decided 2026-11-10). `{film}` takes the video's linked film, the owner's
  assertion, never a resolved field, by the film's canonical name. A video linked to more
  than one film takes the first by name. A video with none, or every video while films are turned
  off, doesn't fit, unless the token is `{film?}`. Its value follows P0-4 like any
  other. A film link is never made or changed from a name: the marker is read back only so the name
  passes P0-3. `{film}` is not an identity token, because one film names many scenes, so it can't
  stand in for `{title}`.
  - Given template `{title} {film?}`, a video titled `My Title` linked to films `Zed` and
    `Ada Lovelace` is named `My Title {film-Ada Lovelace}`.
  - **Reversed 2026-12-23 (HOLODEX-682):** the token first used the film's display name. The owner
    wants the canonical name on the file, the one Write to file puts in its tags. A file Holodex
    already named with a display name becomes out of date. Given a film named `Star Wars` that
    displays as `A New Hope`, a video titled `My Title` linked to it is named
    `My Title {film-Star Wars}`.
- **Optional tokens** (decided 2026-11-01). A token written with `?`, such as `{studio?}`, is
  optional: a video without its value still fits the template. The token is dropped together with
  the literal text touching it, up to the nearest space or neighbouring token, so the brackets in
  `[{studio?}]` or `({people?})` go with it, and the space it leaves is closed up. `{title}`, or an
  identity token, must stay required: a template where every one of them is optional is refused
  when saved. A template may have at most six optional tokens.
  - Given template `[{studio?}] {title} ({people?}) {year?} {part?} {edition?}`, a video with every
    value is named `[My Studio] My Title (Person One, Person Two) 2026 {part-2} {edition-My Edition}`.
    With no studio, cast, part or edition it is named `My Title 2026`, and with a title alone
    `My Title`.
  - A template with optional tokens reads back (P0-3, P0-11) as the plain templates it stands for:
    every optional token kept first, then with one dropped, then two, and so on, in the order they
    are written.

**P0-2. The ordered template list.** For each video, the **first template whose every required token
has a value** gives its desired name (decided 2026-10-27; optional tokens P0-1). A video no template fits is not renamed, and
the plan says it has no fitting template.
- Given templates `[{studio}] {title} ({year})`, `{title} ({year})` and `{title}`, a video with
  studio Acme, title Ada Lovelace and year 2023 is named `[Acme] Ada Lovelace (2023)`. With no
  studio it is named `Ada Lovelace (2023)`. With no studio and no year it is named `Ada Lovelace`.
- **A name that is too long falls through** (decided 2026-12-06). When a template's name is longer
  than the length limit (P0-4), the next template in the list is tried, as if the first had no value
  for a required token. The owner chooses what a long name gives up first by ordering the list: a
  shorter template placed after a longer one is the long one's fallback. A video whose every fitting
  template gives a name that is too long is refused as too long, and keeps its current name.
  - Given templates `[{studio}] {title} ({people}) {year} {film?}`,
    `[{studio}] {title} ({people}) {year}` and `[{studio}] {title} {year}`, a video with a cast of
    twelve whose first name would be 241 bytes is named by the second template if that fits, and
    by the third if it doesn't.
  - Only length falls through. Optional tokens in a template are still dropped only when they have
    no value (P0-1), never to make a name shorter, and a value is never cut short: a cast is written
    whole or not at all.

**P0-3. A name must read back exactly.** Before a name is used, Holodex reads it back with the
template list (P0-11). If the read-back values differ from the values written, the video is
**refused**, keeps its current name, and the plan says why (decided 2026-10-27). This happens when a
value contains the literal text that follows its token, because a token's value ends at the first
occurrence of that text.
- Given template `{title} - {studio}`, a video titled `Ada - Redux` at studio Acme is refused: the
  name would read back as title `Ada` and studio `Redux - Acme`.
- Given template `[{studio}] {title}`, a studio whose name contains `] ` (a bracket then a space),
  such as `Acme] X`, is refused. A studio named `Acme]` reads back exactly and is used.
- An earlier template that would read a later template's name differently also refuses the name.
- A refused video does **not** fall through to the next template. The first fitting template is
  the video's template, so a quirk of spelling never silently changes which template names it.
  Length is the one exception (P0-2): a name that is too long is not a fitting template's name.
- Identity, edition and part markers never cause a refusal, because braces are removed from values
  (P0-4).

**P0-4. One name that is valid everywhere.** Holodex builds the strictest name that is valid on both
Windows and Linux, on every platform:
- Characters a file name can't hold, plus `!` and `;`, become a readable stand-in in each value,
  or are removed. This is the default character table:

  | Character | Becomes | Example |
  |---|---|---|
  | `:` `\|` `*` | `-` | `Star Wars: Episode IV` → `Star Wars- Episode IV` |
  | `"` | `'` | `The "Thing"` → `The 'Thing'` |
  | `/` `\` | `+` | `AC/DC` → `AC+DC` |
  | `;` | `,` | `Love; Death` → `Love, Death` |
  | `?` `<` `>` `!` | removed | `Who Goes There?` → `Who Goes There` |

  A `-` stand-in joins the word before it, so `Ada : Love` becomes `Ada- Love`. A substituted value
  therefore never forms ` - `, which is common template text and would otherwise fail the read-back
  check (P0-3). With no word before it, as in `*batteries`, the `-` is dropped, so a name never
  starts with `-`. A `-` the value already had is kept as it is. A stand-in can still match other
  template text. For example, a `;` in a cast member's name becomes `,`, which matches the default
  people delimiter. Such a name is refused under P0-3, like any value that contains its template's
  text.
- **The owner edits the character table:**
  - Each character a file name can't hold (`: " / \ | ? * < >`) always has a row. Its stand-in can
    change, or be empty to remove the character, but the character itself can never be kept.
  - The owner can add any other single visible character, such as `&` → `and`, and can delete a row
    they added, including the default `!` and `;` rows. A letter, a digit, a space, a brace or a
    character already in the table can't be added.
  - A stand-in is at most 8 characters. It may not contain a character a file name can't hold, a
    brace or a control character. It may contain spaces, which collapse with the spaces around them
    like any other whitespace, so `Fast & Furious` with `&` → ` and ` becomes `Fast and Furious`.
  - Substitution is one pass: a stand-in is never itself substituted.
  - The `-` joining rule above applies to any stand-in that is exactly `-`.
  - A changed table is previewed before it's saved, like a changed template list: the plan shows the
    names it would produce. Once it's saved, every video whose name changes shows as out of date
    (P0-12).
  - **Reset to defaults** restores the table above.
- Control characters (including DEL and the C1 range), invisible formatting characters (zero-width
  and text-direction marks) and braces `{ }` are removed from each value, and any run of whitespace
  this leaves becomes one space.
- A name never ends in a dot or a space, and is never a name Windows reserves (`CON`, `PRN`, `AUX`,
  `NUL`, `CONIN$`, `CONOUT$`, `COM1`–`COM9`, `LPT1`–`LPT9`, and `COM`/`LPT` followed by a
  superscript ¹ ² ³). The part before the first dot decides, in any case and ignoring trailing
  spaces, so `con.mkv`, `NUL.tar.mkv` and `CON .mkv` are all reserved. Such a name is refused.
- The name is valid Unicode text, in composed form (NFC). A value that isn't valid text is refused.
- **The length limit** (decided 2026-12-06). The whole file name, extension and any disambiguator
  included, is at most **230 bytes**. File systems allow 255 bytes per name, but while Holodex writes
  metadata into a file, or rebuilds it, it keeps a working copy beside it named after the file with
  a suffix, and a writing tool can add its own. The longest of those together is 25 bytes, so a name
  over 230 bytes could be created but never written back. If Holodex ever adds a longer suffix, the
  limit drops to match. A template's name over the limit falls through to the next template (P0-2);
  it is never cut short. A name the disambiguator (P0-6) pushes over the limit is refused as too
  long, because the template was already chosen by then.
  - A name an earlier version of rename gave, between 231 and 255 bytes, now breaks this rule, so
    the video shows as out of date (P0-12) and its next rename gives a name within the limit.
  - Bytes, not characters: an accented letter takes two bytes and a CJK character three, so a name
    of 100 CJK characters is 300 bytes and over the limit.
- A rename that only changes letter case takes effect, including on a filesystem that ignores case.
- The values written, and the read-back check of P0-3, use the sanitised values.

**P0-5. A name stays inside the file's folder.** No value can make a name that leaves the video's
own folder or names a folder at all. `..`, `.`, path separators and an empty name are impossible
after P0-4, and any name that would still resolve outside the folder, or outside the library root,
is refused. Only the owner can rename.

**P0-6. Collisions get the video's id, never a number.** When a desired name is already in use in
the folder:
- **By a file Holodex doesn't track**, the rename is **refused**. That file is never overwritten.
- **By another video in the library**, a disambiguator ` {hx-<video id>}` is added before the
  extension, but only to the video that needs it. The video that already has the name keeps it. When
  several videos want a name no one has yet, the oldest (lowest id) takes it plain and the others
  get the disambiguator.
- A name that another video gives up in the same run counts as free.
- The disambiguator is the same on every run, so applying the same plan twice changes nothing.
- Given two parts of one film with the same title and no `{part}` token, one becomes
  `Ada Lovelace.mkv` and the other `Ada Lovelace {hx-412}.mkv`.

**P0-7. Progressive triggers.** The owner chooses how far renaming goes. Each mode includes the ones
before it:

| Mode | What happens |
|---|---|
| **Off** | Nothing. The default. |
| **Plan** | The plan shows every video's current name, its desired name, or why it won't be renamed. No file is touched. |
| **Manual** | The owner applies the plan or the drift queue: one video, a selection, or all. |
| **On writeback** | When Holodex writes metadata into a file whose name is out of date (drift), the file also takes its desired name in the same step, unless it is locked or refused. A file Holodex has never named keeps its name; Manual or Job names it first. |
| **Job** | A sweep renames every unlocked video whose desired name has not changed for the **settle window** (default **7 days**, configurable). It covers new imports and drifted names. |

- Plan mode never changes anything on disk.
- A refused or locked video is never renamed by any mode.

**P0-8. A held original blocks a rename.** While a video has a held original from file maintenance,
it is not renamed by any trigger, and the plan says so (decided 2026-10-27). Once the hold ends it is
eligible again.

**P0-9. A rename keeps the video whole.** After a rename, the video is the same video under its new
name, with everything Goal 2 lists. A rename is **not an update**: its place in the "Updated" sorts
doesn't change.
- A rename never runs at the same time as a writeback or a maintenance job on the same file. A
  queued rename survives a restart.
- A scan that runs during a rename never adds the new name as a new video, and never hides the
  video as missing.
- If Holodex stops between renaming the file and recording it, the next scan recognises the file
  through F79's move recognition. The video keeps its identity, and the rename is then recorded.

**P0-10. Every rename is recorded.** For each rename, Holodex records the old name, the new name,
when it happened, which trigger did it, and the value written for each token. The record is kept for
the life of the video, because P0-11 and P0-12 depend on it.

**P0-11. Reading a Holodex-written name back.** For a video with a rename record, its name is read
back with the rename templates ahead of the owner's other filename patterns. For any other file, the
owner's filename patterns come first and the rename templates are tried only when none of them fits.
- **Echoes are ignored.** A parsed value equal to the value Holodex last wrote for that token is not
  a new filename value. The comparison is with the recorded value, **not** the current resolved
  value, so a drifted name is never mistaken for a human edit.
- A parsed value that differs from the recorded one is a new filename value and is routed exactly as
  F48 routes any filename value (auto-apply or review).
- **Identity tokens are always read**, echo or not, and are offered to providers as identity hints.
  Today Holodex reads one provider's id marker back from a path; this feature reads every identity
  token a template can write.
- The disambiguator ` {hx-<id>}` is removed before a name is parsed and never becomes a value.
- With no rename record (a new import, or a library rebuilt from scratch), a name is parsed with the
  owner's filename patterns, and one none of them fits is then tried against the rename templates, so
  a rebuilt library still reads its Holodex-written names.
- **With no rename record, the file's own tags are the echo baseline** (decided 2026-12-24). A parsed
  value is ignored when it equals what the file's own tag would have put in the name: the tag as
  spelled, after the character table (P0-4), or by the canonical name of the studio or person it
  names. Letter case doesn't count. Everything else is a filename value as before.
  - Given a file tagged with artist `P!nk` and named `Loud (Pnk).mp4`, no person `Pnk` is created. With
    `Star Wars: Episode IV` as its title tag and `Star Wars- Episode IV` in its name, the tag is never
    overwritten.
  - Given `Loud (Pnk, Ada Lovelace).mp4` with only `P!nk` tagged, the filename value is the whole cast,
    `P!nk` and `Ada Lovelace`, with the tag's own spelling for the echo.
  - A file whose whole name is what the templates give for its tags holds only echoes, however one of
    the owner's own patterns would read it. An edition or part marker no tag has is still a value.
  - In a file with no title tag whose other values are all echoes, the title read from the name is
    that name again. It stays available as a filename value for the title, but it isn't sent to review
    or written to the file.

**P0-12. The drift review queue.** The owner sees every out-of-date video with its current name and
its desired name, and can apply any of them (Manual mode and above). A drifted name is also fixed
for free on writeback (P0-7). Locked and refused videos don't appear as drift.

**P0-13. The name lock.** The owner can lock or unlock any video's name.
- **A hand edit locks automatically.** When a scan finds that a video's file name changed from a
  Holodex-written name to something else, the video is locked. Moving the file to another folder
  without changing its name is not a hand edit. Neither is a rename Holodex started and is completing
  after a stop (P0-9): a file that took the name Holodex was writing is not locked.
- A locked video keeps its name through every trigger until the owner unlocks it.
- **The lock never hides whether the name matches** (decided 2026-12-18). The video's page always says
  both whether its name matches the templates and whether it is locked. A locked video that doesn't
  match still shows the name it would get.

**P0-14. Undo.** The owner can undo a video's **latest** rename while the file still has the name
Holodex wrote (decided 2026-10-27). Undo restores the previous name, is itself recorded, and locks
the name so that drift doesn't redo it. If the previous name is now taken by any file, tracked or
not, undo is refused; it never adds a disambiguator.

**P0-15. The owner sees what a run did.** A manual apply and a job sweep each report in System
activity ([system-activity.md](system-activity.md)) how many videos were renamed, how many were
refused (by reason) and how many were skipped as locked or held.

**P0-16. Names for files outside the library.** The owner can ask what the templates would name files
that aren't imported yet, from their tags alone, so a tagged file can get its Holodex name first. Holodex
only answers: it doesn't record the files, rename them, or check whether a name is free.
- The tags are read, mapped and named by the same rules as an imported file's, aliases included. In a
  Matroska file, a tag on an audio track or the collection never stands in for the video's own.
- A file whose name is already the one the templates give keeps it, even if that name would not read
  back (P0-3).
- A title tag of `Unknown`, in any case, is refused as a placeholder.
- **An edition or part marker in the current name is kept** when the tags have no value for it
  (decided 2026-12-24). A tag wins over the marker. So `Commando - {edition-Director's Cut} rip.mkv`
  titled `Commando` becomes `Commando {edition-Director's Cut}.mkv`.
- **A file with no title tag** takes its current name, without those markers, as the title, and the
  answer says so. There are two exceptions:
  - If the current name is what the templates give for the file's tags and the title read back from
    that name, it keeps its name.
  - Otherwise, if there are other values to add and the current name already reads as more than a
    title, it is refused. Without this, correcting the studio on `[Acme] junk_rip_01` would give
    `[Acme Films] [Acme] junk_rip_01`. An edition or part marker doesn't count as more than a title.
- **The plan treats an imported file the same way** (decided 2026-12-24), so a file named from its tags
  before import has no rename proposed after it. The two rules above, for a marker and for a file with
  no title tag, apply in the plan too, with these differences:
  - A title the owner chose, or one from a provider, counts as a title. A title tag spelled exactly
    like the file's name can't be told apart from a missing one.
  - A name that already holds other values is planned as having no fitting template, because the video
    has no usable title.
  - The owner's choice for the edition or part wins over a marker, including choosing none.
  - In a file Holodex has renamed, only a marker the file came with is kept. One Holodex wrote from a
    value goes when the value does.
- A refusal names the token and the value that caused it. When no template fits there is no such
  value, and the answer says only that.

### Nice-to-Have (P1)

**P1-1. Plan filters.** Filter the plan by reason: will rename, already named, no fitting template,
would not read back, collision with an untracked file, locked, held.

**P1-2. The latest rename.** A video's page shows its latest rename: the date and the name it had
before. It doesn't list older names (decided 2026-12-18), though every rename stays recorded (P0-10).

### Future Considerations (P2)

- **Folder templates.** Moving files into folders by template. Moves are the riskier half (other
  media servers' libraries, empty folders left behind), so they wait.
- **Moving sidecar files with the video**, such as `.srt` subtitles that share its name.
- **Notifying a media server** after a rename.
- **Undoing a whole run** as one step.

## Edge Cases

- **A title such as `../etc` or `CON`.** Sanitised by P0-4 and checked by P0-5. It can never name a
  file outside its folder; a name that ends up reserved is refused.
- **Two videos swap names.** Each gives up the name the other wants, so under P0-6 both renames
  happen in one run and neither gets a disambiguator.
- **The owner changes the template list.** Every Holodex-written name whose desired name changes
  becomes drift. The job applies it only after the settle window; nothing renames immediately.
- **A name is already the desired name.** Nothing happens, and nothing is recorded.
- **A file was renamed outside Holodex to exactly its desired name.** Its read-back has no record to
  compare against, so it parses as today. It isn't locked, because its name was never
  Holodex-written.
- **A file is trashed.** A trashed video is never renamed.
- **The library is rebuilt from scratch.** Identity markers in the names still identify each file to
  providers (P0-11). Locks and records are gone; every name parses as a new import does.

## Success Metrics

- **Leading:** a plan over the whole production library refuses fewer than **2%** of videos for
  P0-3 (would not read back) with the owner's chosen templates. More than that means the template
  grammar needs a quoted token.
- **Leading:** applying a plan of N videos and rescanning produces **0** new arrivals in
  "Date added", **0** hidden-as-missing videos and **N** recorded renames.
- **Lagging:** no owner report of a lost file, an overwritten file, or a video that lost curation
  after a rename.

## Open Questions

- **[owner · blocks Job only; On writeback was built ahead of it at the owner's request]** How does the other media server treat a renamed
  file: does it keep its watch state, or see a new item? Test by renaming one file by hand and
  rescanning it there. Plan and Manual don't depend on the answer.

## Timeline Considerations

- Ship the modes in order. Plan alone is useful and touches no file, so it can land first; Manual
  next; On writeback at the owner's request; Job after the open question is answered.
- Architecture, design, testing strategy and security review each run as their own gate after this
  spec.
