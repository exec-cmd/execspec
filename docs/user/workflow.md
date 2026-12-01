# Workflow

`execspec` separates public implementation from private intent:
- Your repository code and `docs/` hold the **as-built** tracked artifacts.
- `spec/` is private, git-ignored, and maintained by your AI agent while you steer from chat.

## Layout

```text
spec/
  SPEC.md        constitution: Goal, Always, Ask first, Never, Stack, Glossary
  SYSTEM.md      living spec (1-2 screens): how the program works, flows, invariants, boundaries
  HISTORY.md     completed updates, newest first
  ideas/         unnumbered open items: <slug>.md (kind: idea | bug | drift)
  updates/       numbered work batches: NNN-<slug>.md (linked to open ideas)
  archive/
    ideas/       closed or dropped ideas
    updates/     completed updates
```

## 1. The Constitution (`SPEC.md`)

`SPEC.md` stays short (~20–30 lines) and tells the agent how to behave:
- **Goal**: 1–2 lines on what the project is and why it exists.
- **Always**: rules every change follows.
- **Ask first**: boundaries where the agent must stop and ask before acting (dependencies, file formats/public interfaces, migrations/deletions, secrets/CI/release).
- **Never**: hard constraints and forbidden patterns.
- **Stack**: `Part | Choice | Owner knows` table; when touching an unfamiliar part, the agent explains options plainly and adds terms to **Glossary**.

On first run in a project, the agent drafts `SPEC.md` and `SYSTEM.md` from the repository, asks 2–4 focused questions in chat, and writes them once you say yes.

## 2. The Living Spec (`SYSTEM.md`)

`SYSTEM.md` is a concise (1–2 screens) description of how the program actually works right now:
- **Overview**, **How it works**, **Invariants**, **Boundaries**.

When code diverges from `SYSTEM.md` or `SPEC.md`, the agent flags the **drift** in chat and asks whether to fix the code, update `SYSTEM.md`, or log a `drift` idea. Before closing an update with `xspec done`, the agent updates `SYSTEM.md` so the spec never rots.

## 3. Ideas & Adaptive Interview (`spec/ideas/`)

Ideas capture future capabilities (`idea`), broken behavior (`bug`), or spec/code mismatches (`drift`) under unique slugs (`<slug>.md`).

```markdown
kind: bug
# Crash on empty config

## Context

## Details
```

When adding an idea, the agent uses an **adaptive interview**:
- Obvious, self-contained items are saved right away.
- Unclear, large, or risky ideas trigger 2–4 sharp questions in chat before saving.

## 4. Updates (`spec/updates/`)

Anything larger than a trivial one-sentence fix goes into a numbered update (`NNN-<slug>.md`), optionally linked to one or more open ideas:

```markdown
# 001 Config hardening

Ideas: crash-on-empty-config

## Goal
Handle missing or empty config files gracefully.

## Plan
- [ ] Fall back to default config on empty input
- [ ] Add regression test

Verify: go test ./...
```

### The Update Cycle

1. **Draft & chat gate.** The agent creates the update (`xspec new update ... --ideas ...`), reads the code, fills the plan, and posts a concise summary (≤10 lines) in chat. It waits for your "ok" before editing code.
2. **Build.** The agent implements the plan, ticking `- [x]` tasks and stopping on any `Ask first` boundary or spec drift.
3. **Close.** The agent updates `SYSTEM.md` if behavior changed, then runs `xspec done <ref> --summary "..."`. `xspec done` runs `Verify:` commands, archives the update and any linked open ideas, and prepends an entry to `spec/HISTORY.md`.

## 5. History & Archive

- `spec/HISTORY.md` keeps a reverse-chronological log of shipped updates (`- YYYY-MM-DD · NNN Title [sha] (ideas: ...) — summary`).
- `spec/archive/` holds completed updates and closed/dropped ideas (`--drop` marks an idea with `dropped: YYYY-MM-DD`).
- Standalone ideas can be closed or retired anytime with `xspec done <slug> [--drop]`.
