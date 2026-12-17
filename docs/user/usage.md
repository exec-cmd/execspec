# Usage

Every command except `init`, `install`, and global `config` looks for `spec/` in the current directory and then in each parent directory. `xspec --version` prints the version.

## init

```sh
xspec init
```

Creates `spec/` at the git top-level (or in the current directory outside git) with:
- `SYSTEM.md` (only when neither `SYSTEM.md` nor `system/` exists)
- `ideas/`
- `archive/`

It also adds `/spec/` to `.gitignore` unless git already ignores `spec/`. Existing files and `system/` directories are preserved, so running `init` again is safe.

## new idea

```sh
xspec new idea "<title>" [--kind idea|bug|drift] [--status raw|ready]
```

Creates `spec/ideas/<slug>.md` from the idea template and prints the created path.
- `--kind`: `idea` (default), `bug`, or `drift`.
- `--status`: `raw` (default) or `ready`.

Rejects invalid kinds/statuses and refuses if an active or archived idea already uses the same slug.

## status

```sh
xspec status [--all]
```

Prints a compact summary for agents and humans:
- state of `SYSTEM.md` (`missing`, `stub`, `ready`), `system/` (`stub` or `ready (N files)`), or `conflict` when both exist
- effective config (`level`, `lang`, `spec_lang`)
- open ideas (`[kind, status]`, slug, title)

With `--all`, archived ideas (including `dropped` markers) are listed as well.

## done

```sh
xspec done <slug> [--drop]
```

Closes an active idea (matched by slug, `idea:<slug>`, or `spec/ideas/<slug>.md`) and moves it to `spec/archive/<slug>.md`.
- With `--drop`, prepends `dropped: YYYY-MM-DD` to the idea file before archiving.

## config

```sh
xspec config
xspec config set <key> <value> [--local]
xspec config unset <key> [--local]
```

Reads and updates execspec settings merged from:
1. Global config: `~/.config/execspec/config.yaml` (or `$XDG_CONFIG_HOME/execspec/config.yaml`; on Windows `%AppData%\execspec\config.yaml`)
2. Optional project override: `spec/config.yaml` (managed with `--local`)

Supported keys:
- `level`: `beginner`, `intermediate` (default), `expert`
- `lang`: chat response language, e.g. `auto` (default), `ru`, `en`
- `spec_lang`: language of files inside `spec/`, e.g. `en` (default), `ru`

## install

```sh
xspec install project|global [--agent claude,agents,antigravity|all] [--force]
```

Installs all three bundled agent skills (`execspec`, `execspec-interview`, `execspec-sync`) under the project's git top-level (`project`) or your home directory (`global`).

When `--agent` (`-a`) is omitted in an interactive terminal, `xspec` displays a numbered list of agents and asks which ones to install. In non-interactive runs, omitting `--agent` installs for all agents.

| Agent | `project` skills root | `global` skills root |
| --- | --- | --- |
| `claude` | `.claude/skills/` | `~/.claude/skills/` |
| `agents` | `.agents/skills/` | `~/.agents/skills/` |
| `antigravity` | `.agents/skills/` | `~/.gemini/config/skills/` |

Duplicate roots (such as `agents` and `antigravity` in `project` scope) are written once. `install` refuses before writing anything if any target skill directory already exists unless `--force` is passed.
