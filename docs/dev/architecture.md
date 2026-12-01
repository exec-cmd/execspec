# Architecture

## Packages

| Package | Role |
| --- | --- |
| `src/xspec` | `main`: calls `cli.Execute`. |
| `src/cli` | Cobra commands (`init`, `new`, `status`, `done`, `install`), flags, and terminal output. No file logic. |
| `src/spec` | Layout & `Init` (`spec.go`), templates (`templates.go`), idea/update scanning, creation & `Done` (`item.go`), status inspection & formatting (`status.go`). No Cobra, no printing. |
| `src/skill` | The embedded agent skill (`SKILL.md` and `references/`) via `go:embed`, plus `Install`. |

## Spec Model & Scanning

`spec/` contains six top-level concepts: `SPEC.md`, `SYSTEM.md`, `HISTORY.md`, `ideas/`, `updates/`, and `archive/`.

- **Ideas** (`ScanIdeas`): reads `spec/ideas/*.md` and `spec/archive/ideas/*.md`, sorted by `Slug`. Parses optional `kind: idea|bug|drift` (defaults to `idea`), optional `dropped:` line, and first `# ` heading as `Title` (falling back to `Slug`).
- **Updates** (`ScanUpdates`): reads `spec/updates/NNN-<slug>.md` and `spec/archive/updates/NNN-<slug>.md`, sorted by `Num`. Parsing is intentionally lenient and ignores fenced code blocks:
  - First `# ` heading (stripping optional `NNN` prefix) -> `Title`
  - Case-insensitive `Ideas:` lines -> deduplicated `Ideas` slice (normalizes optional `ideas/` prefix and `.md` suffix)
  - `- [ ]` / `- [x]` lines -> `Done` and `Total` task counts
  - Non-empty `Verify: <cmd>` lines -> `Verify` commands

## Numbering & Uniqueness

- **Ideas** are unnumbered (`<slug>.md`) and must be unique across both `spec/ideas/` and `spec/archive/ideas/`.
- **Updates** are numbered sequentially (`001`, `002`, ...) from `max(Num)` across active and archived updates + 1.

## Done & History

`Done(root, ref, opt)` resolves `ref` against active updates (number, `NNN-slug`, slug, or `update:<ref>`) and active ideas (slug or `idea:<slug>`).

- **Closing an update**:
  - Does not block on unchecked task checkboxes.
  - Runs each distinct non-empty `Verify:` command through `opt.Run` (defaults to `Shell(root)`) unless `opt.NoVerify` is true.
  - Moves the update to `spec/archive/updates/`.
  - Moves every active idea referenced in `Ideas:` to `spec/archive/ideas/` (gracefully skipping missing or already archived ideas).
  - Prepends a reverse-chronological entry to `spec/HISTORY.md` (with date, ID, title, optional short git HEAD, closed idea slugs, and `--summary`).
- **Closing an idea**:
  - Optionally prepends `dropped: YYYY-MM-DD` when `opt.Drop` is true.
  - Moves the idea file to `spec/archive/ideas/`. Does not append to `spec/HISTORY.md`.

## Status

`Status(root, includeArchived)` determines `SPEC.md` readiness (non-comment content under `## Goal`), `SYSTEM.md` readiness (non-comment content under `## Overview` or `## How it works`), counts entries in `HISTORY.md`, and lists active (and optionally archived) updates and ideas.

## Git

`src/spec` invokes `git` only for read-only metadata: `rev-parse --show-toplevel` (project root), `check-ignore -q spec/` (ignore check), and `rev-parse --short HEAD` (history entry). Outside git, `Init` falls back to `.gitignore` line checks.

## Skill

`src/skill/SKILL.md` and `src/skill/references/` are embedded via `go:embed` and installed by `xspec install`. Keep `src/spec/templates.go`, `src/skill/`, and `docs/user/workflow.md` aligned whenever the `spec/` format changes. Maintainer-only docs live in `docs/dev/` so they are never bundled into the skill.

## Tests

`src/spec/spec_test.go` exercises `Init`, `Slugify`, `NewIdea`, `NewUpdate`, `Done` (updates, ideas, `Verify`, `--no-verify`, `--drop`, ambiguity, `HISTORY.md`), and `Status` in isolated `t.TempDir()` directories.
