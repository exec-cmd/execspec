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

`execspec` pairs a local Go CLI (`xspec`) with an agent skill that manages a private, git-ignored `spec/` directory next to your code. The binary makes no LLM or network calls; your coding agent reads and maintains the Markdown files while you steer decisions in chat.

AI coding sessions break down once a repo grows: agents lose constraints after context resets, edit code before checking boundaries, or leave scattered plans across chat threads. Heavy spec frameworks respond with multi-page templates people stop opening. `execspec` keeps the core spec short enough to read on every session start and moves control into chat.

- **Local-first single binary** — zero LLM calls, zero network access, instant Markdown management.
- **Private `spec/` workspace** — git-ignored by default so your working specs stay out of repository noise.
- **Bundled agent skill** — install globally or per-project for `claude`, `antigravity`, `agents`, or `all`.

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

The installer downloads `xspec` for your platform and asks whether to install the bundled skill globally. You can also run `xspec install global` or `xspec install project` anytime to pick agents (`claude`, `antigravity`, `agents`, or `all`).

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

You rarely touch `spec/` or `xspec` directly. Once the skill is installed, talk to your agent in chat:

1. **Bootstrap.** On first run in a repo, the agent inspects the codebase, asks a few targeted questions, and drafts `SPEC.md` and `SYSTEM.md` for your confirmation.
2. **Capture ideas.** Drop bugs, drift notes, or rough feature ideas in chat. Small, clear items are saved immediately; vague or risky ones go through a short interview first.
3. **Approve before code.** Trivial one-sentence edits happen directly. Larger tasks become a numbered update linked to relevant ideas, and the agent posts a short plan (up to 10 lines) in chat before editing code.
4. **Stay aligned.** When code contradicts `SYSTEM.md` or `SPEC.md`, the agent flags the drift in chat. Before closing an update, it updates `SYSTEM.md`, runs verification commands, archives the update and its linked ideas, and appends `HISTORY.md`.

### What lives in `spec/`

`xspec init` sets up a private `spec/` folder and adds `/spec/` to `.gitignore`:

```text
spec/
  SPEC.md       # short constitution: Goal, Always, Ask first, Never, Stack, Glossary
  SYSTEM.md     # living spec (1 to 2 screens): how the program works, invariants, boundaries
  HISTORY.md    # completed updates, newest first
  ideas/        # unnumbered open items: idea, bug, or drift
  updates/      # numbered work batches (001-...) linked to open ideas
  archive/      # closed updates and closed or dropped ideas
```

## Documentation

- [Usage](docs/user/usage.md): CLI commands, flags, and agent install paths
- [Workflow](docs/user/workflow.md): file formats, constitution rules, interviews, drift, and updates
- [Architecture](docs/dev/architecture.md): internals and package layout (see also [AGENTS.md](AGENTS.md))
