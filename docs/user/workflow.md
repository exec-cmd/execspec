# Workflow

`execspec` separates public implementation from private working specs:
- Your repository code and `docs/` hold the **as-built** tracked artifacts.
- `spec/` is private, git-ignored, and maintained by your AI agent while you steer from chat.

## Layout

Small project:

```text
spec/
  SYSTEM.md        living spec (~1-2 screens): Goal, Overview, How it works, Invariants & Constraints, Boundaries
  ideas/           unnumbered open items: <slug>.md (kind: idea|bug|drift, status: raw|ready)
  archive/         closed or dropped ideas (<slug>.md)
  config.yaml      optional project-level override of global settings
```

Large project (once `SYSTEM.md` outgrows ~2 screens or covers 4+ subsystems):

```text
spec/
  system/
    INDEX.md       Goal, Overview, Global Invariants & Constraints, and Subsystems routing table
    <area>.md      focused spec per subsystem
  ideas/
  archive/
```

## 1. Settings (`xspec config`)

Instead of repeating onboarding surveys in every repository, configure your defaults once:

```sh
xspec config set level expert
xspec config set lang ru
xspec config set spec_lang en
```

- **`level`** (`beginner`, `intermediate`, `expert`) controls explanation depth and selects the default interview focus.
- **`lang`** (`auto`, `ru`, `en`, ...) sets the chat reply language.
- **`spec_lang`** (`en`, `ru`, ...) sets the language used when writing files in `spec/`.

Add `--local` to override any key for a single repository in `spec/config.yaml`.

## 2. The Living Spec (`SYSTEM.md` / `system/`)

When you invoke `execspec` in a repository without `spec/`, the agent runs `xspec init` and `execspec-sync` (`Project -> Spec`) directly from the codebase — no onboarding questionnaire required.

- Small projects use a single `spec/SYSTEM.md`.
- Large projects transition cleanly to `spec/system/INDEX.md` plus modular `spec/system/<subsystem>.md` files so the agent loads only the index at session start and opens subsystem files on demand.

Use `execspec-sync` in either direction at any time:
- **Project -> Spec**: build, refresh, or split the system spec from verified code.
- **Spec -> Project**: audit code against the system spec, inspect drift grouped by severity, and choose per item whether to fix code, update the spec, or log a `drift` idea.

## 3. Ideas (`raw` and `ready`)

Every open item lives in `spec/ideas/<slug>.md`:

```markdown
kind: bug
status: ready
# Crash on empty config

## Context
Running `xspec status` with a 0-byte `spec/config.yaml` fails.

## Details
Treat an empty config file as empty overrides and fall back to defaults.

## Closing criteria
- Empty config file loads defaults without error
- Regression test passes under `go test ./...`
```

- **`raw` idea**: open design choices remain. Attach or name it in chat and the agent invokes `execspec-interview` (design-tree rounds adapted to `level` and project type), fills `## Details` and `## Closing criteria`, promotes it to `status: ready`, and moves to implementation after you confirm.
- **`ready` idea**: concrete enough to act on immediately. Attach or name it in chat and the agent implements the fix/feature/refactor directly, verifies `## Closing criteria`, updates `SYSTEM.md`/`system/` if behavior changed, and closes the item with `xspec done <slug>`.
- **Retiring an idea**: `xspec done <slug> --drop` stamps `dropped: YYYY-MM-DD` and archives it to `spec/archive/<slug>.md`.

## 4. Bundled Skills

`xspec install` installs three focused skills together:
- **`execspec`**: core router, session start, and `raw`/`ready` idea execution.
- **`execspec-interview`**: design-tree interviews in rounds (`dev-engineering`, `dev-vibecoding`, `product-design`, `research-ops` variations in `references/`).
- **`execspec-sync`**: bidirectional `Project -> Spec` and `Spec -> Project` synchronization and `SYSTEM.md` -> `system/` splitting.
