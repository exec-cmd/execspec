<div align="center">
  <img src="assets/logo.png" alt="execspec logo" width="128" />
  <h1>execspec</h1>
  <p>Lightweight spec-driven development for AI coding agents.</p>

  <p>
    <a href="https://github.com/exec-cmd/execspec/actions/workflows/ci.yml"><img src="https://github.com/exec-cmd/execspec/actions/workflows/ci.yml/badge.svg" alt="CI" /></a>
    <a href="https://github.com/exec-cmd/execspec/releases"><img src="https://img.shields.io/github/v/release/exec-cmd/execspec" alt="Release" /></a>
    <a href="https://go.dev/"><img src="https://img.shields.io/badge/Go-1.27%2B-00ADD8?logo=go&logoColor=white" alt="Go 1.27+" /></a>
    <a href="docs/user/workflow.md"><img src="https://img.shields.io/badge/local--first-no%20LLM%20calls%2C%20no%20network-informational" alt="Local first" /></a>
    <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-blue.svg" alt="License: MIT" /></a>
  </p>

  <p>
    <strong>English</strong> · <a href="README.RU.md">Русский</a>
    &nbsp;|&nbsp;
    <a href="#install">Install</a> · <a href="#usage">Usage</a> · <a href="#documentation">Docs</a>
  </p>
</div>

## About

> [!WARNING]
> Early development. Formats and commands may change between minor versions without backward compatibility.

`execspec` pairs a local Go CLI (`xspec`) with three focused agent skills (`execspec`, `execspec-interview`, `execspec-sync`) that manage a private, git-ignored `spec/` directory next to your code. The binary makes no LLM or network calls; your coding agent maintains the living spec and ideas while you steer decisions in chat.

AI coding sessions break down once a repo grows: agents lose constraints after context resets, drift from system invariants, or jump into code before open questions are settled. `execspec` keeps a lean living system spec (`SYSTEM.md` for small repos, `system/` for large ones), splits open work into `raw` and `ready` ideas, and adapts communication to your configured knowledge level and language.

- **Local-first single binary** — zero LLM calls, zero network access, instant Markdown management.
- **Private `spec/` workspace** — git-ignored by default so working specs stay out of repository noise.
- **Three bundled skills** — `execspec`, `execspec-interview`, and `execspec-sync`, installed together for `claude`, `antigravity`, `agents`, or `all`.
- **User settings, no onboarding survey** — set `level`, `lang`, and `spec_lang` once via `xspec config`.

## Screenshots

<p align="center">
  <img src="assets/screenshots/workflow.png" alt="xspec workflow" width="820" />
</p>

<p align="center">
  <img src="assets/screenshots/help.png" alt="xspec help" width="820" />
</p>

## Install

### Linux / macOS

```sh
curl -fsSL https://raw.githubusercontent.com/exec-cmd/execspec/main/install.sh | sh
```

### Windows (PowerShell)

```powershell
irm https://raw.githubusercontent.com/exec-cmd/execspec/main/install.ps1 | iex
```

The installer downloads `xspec` for your platform and asks whether to install the bundled skills globally. You can also run `xspec install global` or `xspec install project` anytime to pick agents (`claude`, `antigravity`, `agents`, or `all`).

### Other methods

**GitHub Releases:** download a prebuilt binary from [Releases](https://github.com/exec-cmd/execspec/releases).

**Go install:**

```sh
go install github.com/exec-cmd/execspec/src/xspec@latest
```

**Build from source:**

```sh
git clone https://github.com/exec-cmd/execspec.git
cd execspec
make build        # -> build/bin/xspec
```

## Usage

### How you work with an agent

1. **Configure once.** Set your knowledge level and language with `xspec config set level expert` and `xspec config set lang en` (optional per-project override via `--local`).
2. **Initialize & sync directly.** Invoke `execspec` in a repo to create `spec/` and generate `SYSTEM.md` (or `system/` on larger projects) directly from the code with no onboarding survey. Use `execspec-sync` anytime to align spec to code or audit code against spec.
3. **Capture `raw` and `ready` ideas.** Save bugs, drift items, or feature ideas under `spec/ideas/`. Attach a `raw` idea to a prompt to run a structured `execspec-interview` (adapted to engineering, vibecoding, product/design, or research/ops) and promote it to `ready`.
4. **Execute `ready` ideas.** Attach a `ready` idea to a prompt and the agent implements it directly, verifies `## Closing criteria`, updates `SYSTEM.md`/`system/`, and archives the idea via `xspec done <slug>`.

### What lives in `spec/`

`xspec init` sets up a private `spec/` folder and adds `/spec/` to `.gitignore`:

```text
spec/
  SYSTEM.md      # living spec (~1-2 screens) — grows into spec/system/ (INDEX.md + modules)
  ideas/         # open items: <slug>.md (kind: idea|bug|drift, status: raw|ready)
  archive/       # closed or dropped ideas
  config.yaml    # optional project override for level, lang, spec_lang
```

## Documentation

- [Usage](docs/user/usage.md): CLI commands, flags, config keys, and agent install paths
- [Workflow](docs/user/workflow.md): file formats, `SYSTEM.md` -> `system/`, `raw`/`ready` ideas, interviews, and sync
- [Architecture](docs/dev/architecture.md): internals and package layout (see also [AGENTS.md](AGENTS.md))
