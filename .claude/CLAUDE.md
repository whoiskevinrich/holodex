# Holodex — Project Working Agreements

These rules govern how changes are made in this repo. They keep **specs, architecture,
design, tests, and security in lockstep**. Follow them for every change.

## Context discipline (token budget)

The 5-hour usage window is spent on context that is **re-sent every turn**, so one wide read
early taxes every later step. Keep per-turn context flat:

- **Delegate exploration to subagents.** "Find / trace / where-is / list all callers" sweeps go
  to a Task or Explore subagent so file dumps stay out of the main session — only the conclusion
  returns. Don't grep or fan-read the tree inline when a subagent can.
- **Read narrowly.** Prefer a targeted `rg` with a head limit and `Read` with offset/limit over
  whole files "to be safe." **Never read `TASKS.md`** (80K, archived and frozen) — use Jira.
- **Point at indexes, pull one doc.** Start from `docs/architecture/README.md` and open a single
  architecture doc deliberately; don't read the ADR/spec tree. Same for `docs/specs/`.
- **Clear between unrelated asks.** Prefer `/clear` or a fresh session when switching tasks so one
  ask isn't billed for the previous one's accumulated context.

## Preview configurations

Start servers with `preview_start <name>`, never Bash. `.claude/launch.json` is gitignored and per
worktree, so **copy `.claude/launch.json.example` into a fresh worktree first**, or a preview can
silently serve another worktree's code. Profile table and port rules: the `holodex-preview` skill.
**Drive playback only through a `web*` dev server**, never a backend port (see Gotchas: no audio).

## Build and test

`make` isn't installed on the owner's Windows machine, so run what its targets run:

```powershell
# from the repo root
go vet ./... ./testdata/stressseed
go test ./... ./testdata/stressseed    # about 5 min; use ./internal/<pkg> while iterating
node --test "scripts/**/*.test.mjs" "testdata/enrich-stub/**/*.test.mjs"
# from web/
npm run check
npx vitest run --project=server        # unit
npx vitest run --project=client        # components, headless Chromium
```

- `./...` skips `testdata/`, so name `./testdata/stressseed` too.
- Run `npm ci` in `web/` in each worktree, and again when the lockfile changes. A missing-package
  error means `node_modules` is stale.
- PowerShell drops the `--` in `npm run test -- --project=x`. Call `npx vitest` directly.

## Codebase map

Go backend + SvelteKit SPA. Where things live, and the one model that ties them together:

| Path | Responsibility |
|---|---|
| `cmd/holodex` | Entrypoint + bootstrap — runs migrations, one-time backfills, wires services |
| `internal/api` | HTTP handlers (chi); owner-gated mutations via `requireOwner` |
| `internal/repo` | SQLite data access; a single writer serialized under `writeMu` (WAL reads lock-free). Tag names/aliases are spelled by `tagNorm` (lowercase, whitespace runs → one space) at each write and conflict check — never normalize a tag elsewhere |
| `internal/resolver` | **Pure** unified field resolution over `BaselineSource` + enrichment + curation + decisions; entity-generic (video/person/studio) |
| `internal/enrich` | Provider HTTP client + `entity_enrichment` shadow store; the SSRF/asset perimeter. Providers are declared (not compiled in) in `metadata-sources.yaml` — `base_url` **is** the SSRF allowlist, `asset_hosts` the image-download allowlist |
| `internal/scanner` | Walks `MEDIA_PATH`, extracts metadata, reconciles the index |
| `internal/writeback`, `internal/writequeue` | Writes values into media files; the durable queue that runs batches |
| `internal/query`, `internal/mcp` | The search query language; the library over MCP |
| `internal/mapping`, `internal/registry` | Canonical field mapping (`metadata-mappings.yaml`, see `field-resolution.md`) + per-field metadata (labels/display) |
| `internal/db/migrations` | golang-migrate, numbered `NNNN_name.{up,down}.sql` (see `.claude/rules/migrations.md`) |
| `providers/tmdb` | Standalone metadata-provider **sidecar** (see `.claude/rules/provider-sidecar.md`) |
| `web/` | SvelteKit SPA (see `.claude/rules/frontend-theming.md`; UX terms and the translate / link / record rule in `.claude/rules/ui-vocabulary.md` → `docs/reference/ui-vocabulary.md`) |

**The core model** ([field-resolution.md](../docs/architecture/field-resolution.md),
[metadata-providers.md](../docs/architecture/metadata-providers.md)): the file layer is the
**baseline/default truth**; provider enrichment is an **additive shadow** (never flattened into the
file layer); the **pure resolver** is the sole merge point; standing **per-field source decisions** +
**curation** override precedence at resolve time. Person and Studio are **entities** riding that same
decision model over a `BaselineSource`. Read the relevant topic doc (index:
`docs/architecture/README.md`) before changing any of these seams.

**Metadata UX rides two layers** (field-resolution.md, "Adoption gates the shadow store; precedence
decides over it"): *adoption* (should this candidate enter the shadow store? transient, judged
against the entity's own baseline — review queues) and *precedence* (which stored namespace wins for
this field? standing — the `SourceBadge` chip row). Building metadata UI? Pick one layer. **Never put
a competing provider value in an adoption row** — that comparison is layer 2's and already has a UI.
A new source is a namespace, never a new subsystem, and an adoption must visibly land in the field
list carrying its `ProvenanceBadge`. The model deliberately does **not** cover tags, merge/multi
fields, entity-link fields, or identity fields.

**Examples use fields every library has.** Which fields exist is set by the owner's
`metadata-mappings.yaml`, and no worktree has that file. `internal/registry`'s `KnownFields` and
`metadata-mappings.yaml.example` are provider-flavoured catalogues: tagline, genres, status,
homepage and original_language map from a provider alone there, and the live config has no
tagline at all. In a mockup, handoff, spec, plan or QA list, illustrate with fields backed by a
file tag (title, actors, director, studio), Tags, or a person's or studio's name; name
providers generically (`provider-1`); and never invent a field. Full rule:
[doc-types.md, "Examples"](../docs/reference/doc-types.md#examples).

## Change-routing rules

While making a change, route it through the right skill based on what it touches:

| If the change touches… | Run… | Artifact produced/updated |
|---|---|---|
| **Functionality / behavior** (new feature, changed requirement, scope) | `/write-spec` (new) or edit the relevant `docs/specs/phase-*.md` | a spec |
| **A technology fork** (stack, data model, storage, service boundary, security perimeter, deployment, cross-cutting pattern — a credible alternative rejected) | `/architecture` | the topic doc in `docs/architecture/`, edited in place — never a new numbered ADR, whatever the skill's template says |
| **UX / user-facing surface** (screens, flows, components, interactions) | `/design-handoff` | a design handoff spec |
| **Anything significant** (any of the above, or a multi-file behavior change) | `/testing-strategy` | updated `docs/testing-strategy.md` + tests aligned to the spec/architecture/design |
| **Authentication, access, or infrastructure** | `/security-review` | a security sign-off before merge |

**This table is the skill-producing subset, not the gate list.** The authoritative set of gates is
`.claude/flightplan.yaml`, and it has **seven**: the five above plus **`backend`** and **`frontend`**,
which have no producing skill but are still gates with artifact globs (`{cmd,internal,providers}/**`
and `web/src/**`). That file also declares which gates belong to the design phase and which to build,
and the `approve: true` flag on `design`. It also names **postures** — `full`, `feature`, `backend`,
`ui`, `infra`, `chore` — the subsets of the seven an epic is actually held to. Each worklog records
its posture as `profile:`, its `Gates — definition of done` checklist carries only that posture's
rows, and `gates n/M` in the session banner counts against them; a new worklog starts on the full
roster and the banner asks for a posture until `/handoff` sets one. If this table and the YAML ever
disagree the YAML wins. Don't add or rename a gate here alone.

**`/design-handoff` is this repo's own skill** (`.claude/skills/design-handoff`). Every rendered
mockup is committed to `docs/design/`; one that exists only in chat is lost.

**Specs, architecture docs and design docs never comingle** — each answers one question and states
current truth, edited in place; git is the history. Rules and the "never contains" list:
[`docs/reference/doc-types.md`](../docs/reference/doc-types.md). A changed product rule is a **spec
edit**, never a new ADR. A feature with no technology fork writes no architecture doc: its worklog
records `[~] architecture — no technology fork`.

A functional change with no spec update — or a technology fork with no architecture-doc update — is
**incomplete**.
On the Jira side, the same gates surface as the `needs-spec` / `needs-adr` / `needs-design` /
`needs-security-review` labels (the `holodex-jira` skill) — apply one when the change enters the
matching row, clear it when the artifact lands.

**The design phase pushes; it does not open a PR.** Push each spec, architecture and design
artifact as it lands, so a parked epic is on `origin`. While any design gate is open, open no PR
(a `PreToolUse` guard refuses it); **`/implement`** is the crossing. Don't split a gate artifact
into its own PR merged ahead of the implementation. Full process:
[`docs/reference/workflow-idea-to-merge.md`](../docs/reference/workflow-idea-to-merge.md) (Stage 4).

## Commit, push and PR

**Invoke `holodex-ship` before any `git commit`, `git push`, `gh pr create`, `gh pr ready` or
`gh pr merge`.** It holds the gate list. It does not replace these:

- Run `/code-review high --fix` before every commit.
- Update the worklog with `/handoff` in the same push.
- **Never cut a release.** An agent never merges the release-please PR, tags a version or
  publishes a release, even when a request says "release". Releasing is the owner's act alone.
  Merge the fix to `main` and stop there.
- No PR while a design gate is open; Draft until every gate is green.

## Frontend theming

Tokens-only components + **QA Cinémathèque**. **Cinémathèque is the only look**
([theming.md](../docs/design/theming.md), HOLODEX-476). Broadcast,
Brutalist, the custom palette and the Appearance tab are retired. Never QA, mock up, propose or
extend another skin, palette or theme switch, and never offer a theme choice as a design option.
Tokens stay, because one source per colour keeps a look change to a one-file edit.
The full, load-bearing rules live in `.claude/rules/frontend-theming.md` and load
automatically when you open a `web/**/*.svelte` file (the token mechanism is in
`docs/architecture/stack.md`; the look in `docs/design/theming.md`).

## Task tracking (Jira)

Tasks live in **Jira project HOLODEX**. `TASKS.md` is frozen: **do not read or write it**.
**Invoke `holodex-jira` before creating, editing or transitioning an issue**, including an epic's
children when its PR is marked ready or merged.

- **Capture every deferred item** (a stub, a "later", a "Phase 2", a known gap) as a linked
  HOLODEX issue, not just a code comment.

### Branch ↔ Jira linkage (load-bearing)

Branches, PRs, builds and the `ghcr` deployment link to an issue **only when the key is present**.

- **Name every branch and worktree with its key:** `HOLODEX-123-short-slug`.
- **Auto-rename on start (don't wait to be asked).** When work begins on a HOLODEX issue in a
  worktree whose branch lacks the key (such as `claude/<slug>`), run
  `git branch -m HOLODEX-123-short-slug` **as the first action**, before any commit. The directory
  name can stay.
- **`In Progress` fires on the next session start.** Transition by hand only when the banner reports
  it didn't land, and never on an issue already `Done` or later.

## Secrets & publishing

- Never commit secrets, tokens, private keys, or PII. Configuration comes from environment
  variables or three parallel gitignored YAML files — `holodex.yaml` (main config),
  `metadata-mappings.yaml` (field mapping, `field-resolution.md`), `metadata-sources.yaml` (provider
  registry / SSRF allowlist, `security-perimeter.md`); only their `*.example` placeholders are committed.
- Generated/runtime data (`/data`, `*.db`, thumbnails, `web/node_modules`, build output, media fixtures)
  is gitignored — never commit it.
- Before pushing to a public remote, scan the working tree for sensitive values.

## Graphify

- **`graphify-out/` is a committed snapshot and may lag `main`.** Check its age with
  `git log -1 -- graphify-out/graph.json`. When the graph and a source file disagree, **the
  source file wins**. Read it before acting on the graph.
- **The code layer refreshes itself.** `.github/workflows/graphify-refresh.yml` runs the no-LLM
  `graphify update .` on every push to `main` and opens or updates one `chore(graphify): ...` bot
  PR (`bot/graphify-refresh`). Merge it when convenient.
- **Feature PRs never carry graph refreshes.** If a local hook or run touched `graphify-out/`,
  restore it before committing.
- **The doc/semantic layer is refreshed deliberately.** `/graphify . --update` costs LLM tokens
  (about 3M last time), so run it only on purpose, in its own `chore(graphify): ...` PR.

## Gotchas

- **Migrations** are append-only with a manual down — details in `.claude/rules/migrations.md`
  (loads when you touch `internal/db/migrations/`).
- **Provider sidecars** (`providers/tmdb`) talk to core over HTTP only and must not import
  `internal/*`; `_`-prefixed enrichment keys are internal contracts — details in
  `.claude/rules/provider-sidecar.md` (loads when you touch `providers/`).
- **Production providers find a record by ID.** The owner's providers (in downstream repos) look a
  record up from `<provider>:<id>` or a bare `<id>` typed into the picker. The local
  `testdata/enrich-stub` ignores `hint.external_ids` and only searches on text, so an ID that finds
  nothing against the stub proves nothing about production. Never conclude a provider "can't search
  by ID".
- **The dev environment never emits audio.** `web/src/lib/devSilence.ts` pins every media
  element to volume 0 under the Vite dev server — never remove or bypass it. It does **not**
  cover the SPA the Go backend serves (a production build), so drive playback only through the
  dev server (`web` / `web-9300`), never a backend port. Volume 0, not `muted`, keeps the
  autoplay policy honest.
- **Show the Browser pane before any scroll or timing QA.** A hidden pane doesn't run
  `requestAnimationFrame`, so whole-list scroll, Back's scroll restore and nav scenarios stall
  or flake. Bring the preview pane to the front first.
- **Nav harness: run one scenario with `--only <key>`, and get a baseline before blaming your
  change.** Some scenarios fail on the small stress fixture; one needs the `-big` reseed.
- **List pages pass the owner to `listController(schema, path, () => activity.effectiveOwner)`;
  never set it in a later `$effect`.** An owner-only `?sort=` (completeness) has to resolve
  before the first parse. Otherwise the list key changes after mount, Back's saved position
  gets used up and the list goes back to the top. Repro Back bugs under an owner-only sort too.

## Conventions

- Architecture docs are **living topic docs**, edited in place; each decision section links its
  deciding squash commit ("Decided in `<sha>`"). Index: `docs/architecture/README.md`. Full rules:
  `docs/reference/doc-types.md`. **There are no numbered ADRs any more** — the old `ADR-NNN` files
  are in `docs/architecture/archive/`, each stamped with where its content went; they are history,
  never current truth, so don't cite or edit them (an `ADR-NNN` mention in code or a spec resolves
  there). **Enforced by a hook** (`scripts/hooks/doc-type-guard.mjs`): invoking `/architecture`,
  `/write-spec` or `/design-handoff` injects that doc type's boundary, and creating a new
  `ADR-NNN-*.md` is blocked.
- **Never pick a feature number (`F##`) by eye**; a number can be claimed on another branch. Run
  `node scripts/feature-claims.mjs`, and `--reserve <slug>` if the spec won't be pushed at once. A
  hook injects the next free number at `/write-spec` and blocks a duplicate.
- Specs live in `docs/specs/`; the testing strategy in `docs/testing-strategy.md`.
- Keep the architecture index and spec cross-references up to date when adding either.
- **Explain jargon.** When you use an internal term (fold, repoint, echo, held…) in anything the
  owner reads, say what it means in plain words on first use. The glossary is
  [`docs/reference/jargon.md`](../docs/reference/jargon.md); add an entry when a term proves
  load-bearing.