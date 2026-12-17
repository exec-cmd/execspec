# Architecture

## Packages

| Package | Role |
| --- | --- |
| `src/xspec` | `main`: calls `cli.Execute`. |
| `src/cli` | Cobra commands (`init`, `new`, `status`, `done`, `config`, `install`), flags, and terminal output. No file logic. |
| `src/spec` | Layout & `Init` (`spec.go`), templates (`templates.go`), global/local config (`config.go`), idea scanning, creation & `Done` (`item.go`), status inspection & formatting (`status.go`). No Cobra, no printing. |
| `src/skill` | Embedded agent skills (`skills/{execspec,execspec-interview,execspec-sync}`) via `go:embed`, plus `Install`. |

## Spec Model & Scanning

`spec/` contains three top-level concepts (plus optional `config.yaml`):
- **System spec**: either `spec/SYSTEM.md` (single file) or `spec/system/` (`INDEX.md` + modular `.md` files). `Init` creates `SYSTEM.md` only when neither exists.
- **Ideas** (`ScanIdeas`): reads `spec/ideas/*.md` (active) and `spec/archive/*.md` (archived), sorted by `Slug`. Parses optional `kind: idea|bug|drift` (defaults to `idea`), optional `status: raw|ready` (defaults to `raw`), optional `dropped:` line, and first `# ` heading as `Title` (falling back to `Slug`), ignoring fenced code blocks.
- **Archive**: flat `spec/archive/<slug>.md`. Idea slugs must be unique across both `spec/ideas/` and `spec/archive/`.

## Config

`src/spec/config.go` implements a zero-dependency `key: value` config loader and writer:
- Global path: `$XDG_CONFIG_HOME/execspec/config.yaml` -> `~/.config/execspec/config.yaml` (or `os.UserConfigDir()` on Windows).
- Project override: `spec/config.yaml`.
- Supported keys: `level` (`beginner`, `intermediate`, `expert`), `lang` (default `auto`), `spec_lang` (default `en`).
- `UnsetConfigValue` deletes the config file when no keys remain.

## Done

`Done(root, ref, opt)` resolves `ref` (slug, `idea:<slug>`, or `spec/ideas/<slug>.md`) against active ideas in `spec/ideas/`:
- Optionally prepends `dropped: YYYY-MM-DD` when `opt.Drop` is true.
- Moves the idea file to `spec/archive/<slug>.md`.
- Does not execute shell commands; closing criteria in `## Closing criteria` are verified by the agent.

## Status

`Status(root, includeArchived)` loads effective config, inspects the system spec (`file`, `dir`, `missing`, or `conflict` when both `SYSTEM.md` and `system/` exist), and lists open (and optionally archived) ideas with their `kind` and `status`.

## Git

`src/spec` invokes `git` only for read-only metadata: `rev-parse --show-toplevel` (project root) and `check-ignore -q spec/` (ignore check). Outside git, `Init` falls back to `.gitignore` line checks.

## Skills

`src/skill/skills/` holds three bundled skills (`execspec`, `execspec-interview`, `execspec-sync`) embedded via `go:embed skills` and installed together by `xspec install` under each agent's skills root. Keep `src/spec/templates.go`, `src/skill/skills/`, and `docs/user/workflow.md` aligned whenever the `spec/` format changes. Maintainer-only docs live in `docs/dev/` so they are never bundled into skills.

## Tests

- `src/spec/spec_test.go`: tests `Init`, `Slugify`, `NewIdea` (`kind` and `status`), `Done`, `Config` (global + local override + unset + validation), and `Status` (`SYSTEM.md`, `system/`, conflict, ideas) in isolated `t.TempDir()` directories.
- `src/skill/embed_test.go`: tests installing all three embedded skills, deduplication across agent roots, atomic refusal without `--force`, and `--force` overwrite.
