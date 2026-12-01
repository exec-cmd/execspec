# Usage

Every command except `init` and `install` looks for `spec/` in the current directory and then in each parent directory. `xspec --version` prints the version.

## init

```sh
xspec init
```

Creates `spec/` at the git top-level (or in the current directory outside git) with:
- `ideas/`
- `updates/`
- `archive/ideas/`
- `archive/updates/`
- stub files `SPEC.md`, `SYSTEM.md`, and `HISTORY.md`

It also adds `/spec/` to `.gitignore` unless git already ignores `spec/`. Existing files are preserved, so running `init` again is safe.

## new

```sh
xspec new idea "<title>" [--kind idea|bug|drift]
xspec new update "<title>" [--ideas slug1,slug2]
```

Creates an item from its template and prints the path created.

- `new idea`: creates `spec/ideas/<slug>.md` with `kind: <kind>` (default `idea`). Rejects invalid kinds and refuses if an active or archived idea already uses the same slug.
- `new update`: creates `spec/updates/NNN-<slug>.md` using the next sequential number across active and archived updates. `--ideas` accepts comma-separated or repeated open idea slugs and validates that each exists in `spec/ideas/`.

## status

```sh
xspec status [--all]
```

Prints a compact summary for agents and humans:
- state of `SPEC.md` and `SYSTEM.md` (`missing`, `stub`, or `ready`) and total count of `HISTORY.md` entries
- active updates (`NNN`, slug, `[done/total]` tasks, linked ideas, title)
- open ideas (`[kind]`, slug, title)

With `--all`, archived updates and archived ideas (including `dropped` markers) are listed as well.

## done

```sh
xspec done <ref> [--summary "..."] [--no-verify] [--drop]
```

Closes an active update or an active idea and moves it to `spec/archive/`.

- **For an update** (matched by number such as `1` or `001`, stem `001-slug`, slug, or `update:<ref>`):
  1. Runs each distinct non-empty `Verify: <command>` line in the project root, aborting on failure unless `--no-verify` is set.
  2. Moves the update file to `spec/archive/updates/`.
  3. Moves any open ideas listed under `Ideas:` to `spec/archive/ideas/` (gracefully skipping ideas already archived or missing).
  4. Prepends a newest-first entry to `spec/HISTORY.md` with date, update number/title, optional short git HEAD, linked ideas, and `--summary`.
- **For an idea** (matched by slug or `idea:<slug>`):
  1. With `--drop`, prepends `dropped: YYYY-MM-DD` to the idea file.
  2. Moves the file to `spec/archive/ideas/`. Does not write to `spec/HISTORY.md`.

If a slug matches both an active update and an active idea, `done` asks you to use the update number or `idea:<slug>`.

## install

```sh
xspec install project|global [--agent claude,agents,antigravity|all] [--force]
```

Installs the embedded `execspec` skill under the project's git top-level (`project`) or your home directory (`global`).

When `--agent` (`-a`) is omitted in an interactive terminal, `xspec` displays a numbered list of agents and asks which ones to install. In non-interactive runs, omitting `--agent` installs for all agents.

| Agent | `project` target | `global` target |
| --- | --- | --- |
| `claude` | `.claude/skills/execspec` | `~/.claude/skills/execspec` |
| `agents` | `.agents/skills/execspec` | `~/.agents/skills/execspec` |
| `antigravity` | `.agents/skills/execspec` | `~/.gemini/config/skills/execspec` |

Duplicate paths (such as `agents` and `antigravity` in `project` scope) are written once. `install` refuses if any target directory already exists unless `--force` is passed.
