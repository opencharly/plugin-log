# AGENTS.md — plugin-log

Standalone plugin repo owning the `charly log` command (`subcommand:log`). The plugin is the
Go module `github.com/opencharly/plugin-log` at the repository root, and the root `charly.yml` is
its plugin candy (DESIGN §4.1).

Canonical files:

- `charly.yml` — the `plugin-log:` plugin candy (`module:`, `provide:`) and the
  `log` skill node.
- `plugin.go` — `NewMeta()` / `NewServer()` and the `run` row.
- `command.go` — the call of core's `log` method.
- `schema/log.cue` — `#LogSubcommand` (D-CLI-8).
- `params/cue_types_gen.go` — generated from the schema; never edited by hand.
- `.agents/skills/log/SKILL.md` — the `charly log` reference.
- `README.md` — user overview only.

## Load these skills first (C0)

- `/charly-automation:log` — the command.
- `/charly-internals:plugin` — the plugin authoring reference. Load before touching the server or the
  manifest.
- `/charly-internals:git-workflow` — before any git or PR action.

## Build / validate / test

- `charly candy params plugin-log` regenerates `params/` from `schema/log.cue`; run it after
  any change of the schema, and commit the result.
- `go build ./...` and `go test ./...` at the repo root.
- `charly box validate` at the repo root.
- The merge gate is the org-wide `charly/pr-validator` (`validate / validate`); this repo has no
  per-repo gate.

## Adding an argument

Add the field with its comment to `#LogArg`, regenerate `params/`, pass it on in `command.go`, and say
what it does in the skill and the README. What the driver is told is `#LogRequest` of `spec`: a word
that must reach the driver starts with a change of `DESIGN.cue` and `spec`, not here.

## Landing

PR-only. The rulebook is `AGENTS.md` in `opencharly/opencharly`; this file only adds what is this
repo's.
