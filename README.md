<div align="center">

<img src="assets/logo.svg" alt="execspec logo" width="96" />

# execspec

**Lightweight spec-driven development for AI coding agents.**

[![Go 1.27+](https://img.shields.io/badge/go-1.27%2B-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![License: MIT](https://img.shields.io/badge/license-MIT-green)](LICENSE)
[![Local first](https://img.shields.io/badge/local--first-no%20LLM%20calls%2C%20no%20network-informational)](docs/user/workflow.md)

English · [Русский](README_RU.md)

</div>

> [!WARNING]
> Early development. Formats and commands may change between minor versions without backward compatibility.

`execspec` pairs a local Go CLI (`xspec`) with an agent skill that manages a private, git-ignored `spec/` directory next to your code. The binary makes no LLM or network calls; your coding agent reads and maintains the Markdown files while you steer decisions in chat.

AI coding sessions break down once a repo grows: agents lose constraints after context resets, edit code before checking boundaries, or leave scattered plans across chat threads. Heavy spec frameworks respond with multi-page templates people stop opening. `execspec` keeps the core spec short enough to read on every session start and moves control into chat.

## Install

Linux / macOS:

```sh
curl -fsSL https://raw.githubusercontent.com/exec-cmd/execspec/main/install.sh | sh
```

Windows (PowerShell):

```powershell
irm https://raw.githubusercontent.com/exec-cmd/execspec/main/install.ps1 | iex
```

The installer downloads `xspec` for your platform and asks whether to install the bundled skill globally. You can also run `xspec install global` or `xspec install project` anytime to pick agents (`claude`, `antigravity`, `agents`, or `all`).

## What lives in `spec/`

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

## How you work with an agent

You rarely touch `spec/` or `xspec` directly. Once the skill is installed, talk to your agent in chat:

1. **Bootstrap.** On first run in a repo, the agent inspects the codebase, asks a few targeted questions, and drafts `SPEC.md` and `SYSTEM.md` for your confirmation.
2. **Capture ideas.** Drop bugs, drift notes, or rough feature ideas in chat. Small, clear items are saved immediately; vague or risky ones go through a short interview first.
3. **Approve before code.** Trivial one-sentence edits happen directly. Larger tasks become a numbered update linked to relevant ideas, and the agent posts a short plan (up to 10 lines) in chat before editing code.
4. **Stay aligned.** When code contradicts `SYSTEM.md` or `SPEC.md`, the agent flags the drift in chat. Before closing an update, it updates `SYSTEM.md`, runs verification commands, archives the update and its linked ideas, and appends `HISTORY.md`.

## Documentation

- [Usage](docs/user/usage.md): CLI commands, flags, and agent install paths
- [Workflow](docs/user/workflow.md): file formats, constitution rules, interviews, drift, and updates
- [Architecture](docs/dev/architecture.md): internals and package layout (see also [AGENTS.md](AGENTS.md))
