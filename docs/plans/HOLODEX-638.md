---
key: HOLODEX-638
status: in-progress          # DERIVED from the Gates below; only `done` and `released` are read from here.
profile: full                # searching resolved/calculated Person values is an open technology question, and a new query condition widens a security-reviewed input
depends-on: []
release_note: Search videos by what their people are like with person:( … ), e.g. person:(age:<30), and see which fields can be searched right in the search box.
---

# HOLODEX-638 · person:( … ) search and syntax help built from the field list

Done means `person:( … )` finds videos by a credited person's resolved or calculated fields, and the
search box shows which fields can be searched, built from the same list the server accepts, with how
often each Person field is known.

**Design package:** [spec F87 P0-11, P0-12, RD3–RD7](../specs/query-language.md)

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**`. `query-language.md` P0-11 (person conditions), P0-12 (generated help, coverage shown to everyone), RD3–RD7. Owner decisions 2026-12-01: nested brackets, any credit, resolved value, calculated fields included, coverage shown.
- [ ] architecture `architecture` → `docs/architecture/**`. How resolved and calculated Person values are searched when they aren't stored. Decide whether it's a real fork before writing.
- [ ] design `design-handoff` → `docs/design/**`. Empty-box hint, help panel in plain and query mode, coverage line, unknown-field message. Commit the SVG mockup.
- [ ] backend → `{cmd,internal,providers}/**`
- [ ] frontend → `web/src/**`
- [ ] testing `testing-strategy`
- [ ] security `security-review`. A new condition inside the security-reviewed query input (P0-9 limits, visitor-hidden Person fields).

## Up next — ordered (position = priority)

1. [ ] [—] Architecture: how a person's resolved and calculated values are searched (or record `[~] no technology fork`).
2. [ ] [—] `/design-handoff` for the help panel, with the SVG mockup.
3. [ ] [—] Map eye colour as a Person field in the live config, so the owner's motivating query `person:(eye_color:grey)` can run.
4. [ ] [—] Link HOLODEX-638 `Relates` HOLODEX-180 (role-aware conditions stay there).

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-01 · brainstorm → spec
- skills: product-management:brainstorm, code-review
- handoff: The spec is written; the syntax help was never removed, only hidden in query mode and 6 fields out of date. Next is the architecture call on searching resolved Person values, then the help-panel design.
