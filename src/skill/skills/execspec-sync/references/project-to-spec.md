# Project -> Spec

Generate, refresh, or split the living system spec directly from verified repository artifacts.

## Steps

1. **Inspect the repository**: read manifests (`go.mod`, `package.json`, `pyproject.toml`, `Cargo.toml`, etc.), `README*`, `AGENTS.md`, entry points, core modules, configuration, and tests.
2. **Choose layout by project size**:
   - **Small project** (fits within ~2 screens / ~150 lines): write `spec/SYSTEM.md` with these sections:
     - `## Goal`: 1–2 lines on what the project does and why it exists.
     - `## Overview`: high-level architecture, packages/modules, and entry points.
     - `## How it works`: core runtime flows and state transitions.
     - `## Invariants & Constraints`: behavioral guarantees and hard rules every change respects.
     - `## Boundaries`: explicit limits, external interfaces, and scope boundaries.
   - **Large project** (exceeds ~150 lines or spans 4+ distinct subsystems):
     - Create `spec/system/INDEX.md` containing `## Goal`, `## Overview`, `## Global Invariants & Constraints`, and a `## Subsystems` table mapping each `spec/system/<name>.md` file to what it covers and when to read it.
     - Create one focused `spec/system/<name>.md` per subsystem covering its responsibility, flows, invariants, and interfaces.
     - Remove `spec/SYSTEM.md` after migrating its content so a single active layout remains.
3. **Preserve verified human notes**: when refreshing an existing spec, carry forward still-valid goals, constraints, and boundary decisions while updating stale behavior to match verified code.
4. **Verify status**: run `xspec status` and confirm it reports `SYSTEM.md: ready` or `system/: ready (<N> files)` as a single active layout.
5. **Report in chat**: summarize the created or updated spec files and highlight any notable gaps or ambiguities discovered in the code.

**Done when**: the spec reflects verified repository behavior in `spec_lang`, `xspec status` reports a single active `ready` layout, and the summary is posted in chat.
