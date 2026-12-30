---
key: HOLODEX-707
status: in-progress
profile: full
depends-on: []
release_note: You can now map a provider's value to a tag, and every person or video with that value gets it.
---

# HOLODEX-707 · Map a provider's value to a tag

The owner says which tag a value stands for, and every person or video showing that value gets the tag. Done
when every P0 line of the spec has a test, and making a mapping then deleting it leaves all tags as they were.

**Design package:** [provider-value-tags.md](../specs/provider-value-tags.md) ·
[provider-value-tags-handoff.md](../design/provider-value-tags-handoff.md)

## Decisions (owner, 2026-12-29)

The product rules are in the spec, RD1 to RD6. For the design handoff:

- **Editor A**: map one value from the row where it shows on the person's or video's page, in an inline editor
  like the existing "Use as source for…" one. A table of all of an attribute's values stays P1-1.

## Architecture

For the architecture gate:

- `video_tags` has one `source` per tag and video, and `person_tags` has none. P0-4 needs every reason a tag is
  there, so that deleting a mapping removes only the mapping's own.
- P0-5 needs a remembered removal. Videos have one through genres (F50 P0-8b); people have none.
- [entity-relationships.md](../architecture/entity-relationships.md) says every `person_tags` row is the
  owner's, and counts any of them as authored data in the orphan sweep. P0-9 changes both.
- P0-3 follows the shown value, so every path that can move a resolved value has to re-check mappings.

## Gates — definition of done

- [x] spec `write-spec` → `docs/specs/**`
- [ ] architecture `architecture` → `docs/architecture/**`
- [x] design `design-handoff` → `docs/design/**` — written; the owner has not signed it off yet
- [ ] backend → `{cmd,internal,providers}/**`
- [ ] frontend → `web/src/**`
- [ ] testing `testing-strategy`
- [ ] security `security-review`

## Up next — ordered (position = priority)

1. [ ] [—] Owner's sign-off on the design handoff and its mockup
2. [ ] [—] Architecture: reasons for a tag, and remembered removals — `docs/architecture/entity-relationships.md`
3. [ ] [—] Edit the F97 and F50 specs as "Changes to Other Specs" lists, with the build

## Session log — append-only (cap: last 8 sessions; older → archive/)

### 2026-12-29 · session
- skills: handoff, code-review, design-handoff
- handoff: The spec and the design handoff are written, and the design waits for the owner's sign-off. Next is architecture.
