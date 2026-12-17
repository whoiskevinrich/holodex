# Spec: Enrichment picker — search by ID, and search on Enter (F96)

**Status**: Approved
**Phase**: Stories (Jira [HOLODEX-666](https://whoiskevinrich.atlassian.net/browse/HOLODEX-666) video picker, [HOLODEX-667](https://whoiskevinrich.atlassian.net/browse/HOLODEX-667) person, studio and film pickers; [HOLODEX-672](https://whoiskevinrich.atlassian.net/browse/HOLODEX-672) the ID as search text, and no search on open)
**Owner**: Project owner
**Date**: 2026-12-16

**Depends on** (shipped): the enrichment picker and its "None of these match" state
([enrichment-review-workflow.md](enrichment-review-workflow.md)); the owner-typed versus seeded
search distinction ([configurable-provider-search-patterns.md](configurable-provider-search-patterns.md));
the provider's lookup by ID and its declared ID kinds and page links
([metadata-provider-contract.md](metadata-provider-contract.md) §2.3, "Lookup by ID").

**Design handoff**: [enrich-picker-id-search-handoff.md](../design/enrich-picker-id-search-handoff.md)
· **Architecture**: none, since there's no technology fork and the provider contract already has a by-ID path
· **Test plan**: [testing-strategy.md](../testing-strategy.md) §51

---

## Problem Statement

Matching a video to a provider costs one upstream request per search, and the picker searched after
every pause in typing. Typing a title with two pauses spent three requests before the owner picked
anything, and that ran the owner into a provider's request limit. Often the owner already knows the
provider's ID for the film, but the picker had no way to take it. An ID typed into the box was
searched as words.

## Goals

1. A known provider ID, or a pasted provider page link, finds its record in **one** request. The
   owner still confirms it before it is applied.
2. Opening or typing in any enrichment picker sends **no** request until the owner asks for one.

## Non-Goals

- **Applying a typed ID without confirming it.** A typo would silently attach the wrong record.
- **Remembering search results between searches.** Separate, lower-yield work.

## Resolved Decisions

| # | Decision | Why |
|---|---|---|
| RD1 | Only text the owner typed is read as an ID. The text the picker opens with, and the searches the review queue and refresh sweeps run, are always searched as words. For a person, studio or film, text that is exactly its own name counts as the opening text, and so does a video's own title, which the review queue opens its picker on. | A film whose title is a number ("1917") still finds itself by name when the owner presses Enter on the text the picker opens with. |
| RD2 | A bare number is an ID of the provider's **own** kind, the first kind it declares. To a provider declaring `tmdb` then `imdb`, `603` means `tmdb:603`. | The owner's ask: `603` is the same as `tmdb:603`. |
| RD3 | A recognised ID is looked up instead of searched, never as well as searched. | A word search for "tmdb:603" spends a request on noise. |
| RD4 | Enter in the search box searches when the box's text hasn't been searched yet. Once results show for that text, Enter applies the highlighted match, as it always has. | One key decides. The owner can't press Enter to apply a list that belongs to different text. |
| RD5 | A typed number is always an ID, even when it is also a film's title, unless it is exactly the record's own name (RD1). | The owner's call. To find "1917" by name, press Enter on the text the picker opens with (RD1), or add a word ("1917 film"). |
| RD6 | The provider gets a recognised ID as its search text too, written `kind:value`, besides the ID itself. | The owner's providers find a record from that typed text. Sending only the ID left them with nothing to search, so a typed ID found nothing (HOLODEX-672). |
| RD7 | Opening a picker searches nothing, anywhere: the text it opens with waits for Enter, and no match is ever applied without the owner's click. | Each opening search, with a video's details and file name, could become several provider requests the owner never asked for (HOLODEX-672). The cost is one click on a clear match. |
| RD8 | A **Search** button beside the box does what Enter does when Enter searches, in every picker (HOLODEX-673). Where Enter would apply the highlighted match instead, the button is disabled. | The owner asked for a visible way to search. A button labelled Search that applied a match would surprise. |

## Requirements

### Must-have (P0)

- **P0-1 — What counts as an ID (every enrichment picker: video, person, studio and film; owner-typed
  text only).** After trimming spaces, the text is one provider ID when it is any of:
  - `kind:value`, where the kind is one the provider declares (any letter case) and the value has no
    spaces;
  - all digits, which is the provider's own kind (RD2);
  - `tt` or `nm` followed by digits (an IMDb title or name), when the provider declares `imdb`;
  - a link to the provider's own page for that kind of record (a film for a video or film, a person,
    a company for a studio). Holodex matches it against the page links the
    provider declares, ignoring `http`/`https`, a leading `www.` and letter case. The ID is the part
    of the link where the record's ID sits, up to the next `/`, `?` or `#`. When that part is digits,
    a dash and a title ("603-the-matrix"), only the digits count.

  Anything else is searched as words, exactly as before.
- **P0-2 — One lookup, nothing else.** A recognised ID is looked up by itself (RD3). It replaces any
  ID Holodex read from the file's name for that search. None of the video's details, such as its
  title, actors or file name, go with it. The provider gets the ID twice: as its search text,
  written `kind:value` (so `603` reaches it as `tmdb:603`), and as the ID to look up (RD6). When the provider
  still returns other records beside the one with that exact ID, the picker lists only the exact one.
  When no record carries that exact ID, for example when an IMDb ID comes back as the provider's own
  record, every record it returned is listed.
- **P0-3 — "Searched" names the ID.** After a lookup, the picker's "Searched" line shows the ID that
  was looked up, such as `tmdb:603`.
- **P0-4 — An unknown ID is "No matches", not an error.** A lookup that finds no record shows the
  usual "No matches" line. The bundled TMDB provider answers this way for an unknown TMDB ID of a
  film, person or company.
- **P0-5 — Search on Enter, in every enrichment picker.** Typing never sends a request. Enter searches
  the box's text when no results for that text are showing (RD4).
  - Opening the picker sends no request either (RD7). The box holds the record's name, or Holodex's
    search text for a video, and the status line asks for Enter. Pressing Enter on that text searches
    exactly as the opening search used to, the video's details included. No match applies itself.
  - A provider the owner marked "None of these match" shows that notice once Enter is pressed. That
    costs no provider request.
  - The two-character minimum stays, except that any all-digit text can be searched.
  - Results from the previous search stay listed while the owner edits, and a click still applies
    one.
  - "None of these match" keeps its own "Search {provider} again" button. Enter there is that button,
    as before.
  - The **Search** button beside the box (RD8) searches whenever Enter would search, including
    "Search {provider} again" for a dismissed provider. It is disabled while a search runs, under two
    characters (unless all digits), and while results show for the box's text. A click puts focus
    back in the box.
- **P0-6 — The prompt says what Enter does.** While the box holds text that hasn't been searched, the
  status line reads "Press Enter to search {provider}." Every picker's placeholder reads
  "Search {provider} by name or ID…".
