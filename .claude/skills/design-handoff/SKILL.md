---
name: design-handoff
description: Write or revise a Holodex design handoff (docs/design) and its mockups. Use for any new or changed screen, flow, component or interaction, when asking the owner to approve a design, or when a build can't follow an approved one. Holodex's own version of design-handoff; use it in this repo instead of design:design-handoff.
---

# Holodex design handoff

A design doc says **what the owner sees and touches**: components, flows, states, interactions.
It never states rules the backend enforces or schema; link the spec for behaviour and the
architecture topic doc for mechanism. It is living: edit it in place
(`docs/reference/doc-types.md`).

The file is `docs/design/<feature>-handoff.md`, with its mockups beside it.

## Ground it first

- Read the components the design touches. `web/src/lib/components/CLAUDE.md` says which folder has
  what; reuse before drawing something new.
- **List every mode and state** of a surface being changed or replaced: select and manage modes,
  temporary banners, empty, loading, error. Draw each one or waive it in writing.
- Design for **Cinémathèque only**. Never offer a skin, palette or theme choice as an option.
- Use the UX terms in `docs/reference/ui-vocabulary.md`.
- Illustrate with fields every library has (title, actors, director, studio, Tags, a person's or
  studio's name). Name providers generically (`provider-1`).

## Cover

Overview, layout, components and props reused, design tokens (no literal values), states,
responsive behaviour, edge cases, motion, accessibility. Skip a section that has nothing to say.

## Mockups

- **Commit every rendered mockup** as an SVG in `docs/design/` and embed it in the handoff with an
  image link. A mockup that only exists in the chat is lost at the next context summary.
- **Draw at the real type sizes** (`text-sm` is 14px, `text-xs` 12px) and the real wrapping
  behaviour. Never draw a state the component can't produce.
- **Measure the SVG in a browser**: check every `<text>` with `getBoundingClientRect()` for overlap,
  for running past the canvas, and for escaping its own group. If the drawing won't fit, that is a
  finding to raise, not something to draw around.
- **Every group needs a mechanism.** For each grouping or count, answer "what does the owner click
  here?" Add the action inline, or cut the group.
- When the question is how it looks with many items, draw the crowded state.

## Asking for approval

Show a rendered mockup of the options side by side **in the same turn as the question**
(`show_widget`), even if one option is "no change". A link to the SVG or an earlier render is not
enough. Offer only options that have a mechanism.

## When the approved design can't be built

If it is wrong about a component or silent on a state, **stop before building an alternative**.
Show the approved region next to one to three alternatives grounded in the real components, ask one
question per divergence, and build only what the owner picks. Never edit the approved artifact to
record a divergence (that changes what was approved); log it in the worklog.

## QA checklist

If the handoff comes with a QA checklist, number items `section.item`, tag each `[smoke]` (an
automated test or build gate covers it), `[agent]` (checkable by driving the app) or `[human]`
(needs judgment), and group the sections by tag. Write `[human]` steps for someone new to the
project: which page, what to do, what right and wrong look like. `[human]` QA runs after the merge
to `main` and never holds a merge.
