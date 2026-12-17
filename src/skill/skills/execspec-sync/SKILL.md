---
name: execspec-sync
description: Synchronize a project and its living system spec in either direction — build or refresh SYSTEM.md/system/ from code, split SYSTEM.md into system/, or audit code against the spec to resolve drift.
metadata:
  version: "0.7.0"
---

# Execspec Sync

Keep the codebase and the living system spec (`spec/SYSTEM.md` or `spec/system/`) aligned in both directions.

## 1. Inspect current state

1. When `spec/` is absent, run `xspec init` (or create the `spec/` layout directly).
2. Run `xspec status` (or inspect `spec/` directly) to read active settings and check whether the system spec is `SYSTEM.md`, `system/`, `missing`, or `conflict`.

## 2. Select direction and load its reference

| Situation | Action |
| --- | --- |
| Build, refresh, or split `SYSTEM.md` / `system/` from current code (`Project -> Spec`) | Read [references/project-to-spec.md](references/project-to-spec.md). |
| Audit code against `SYSTEM.md` / `system/` and reconcile drift (`Spec -> Project`) | Read [references/spec-to-project.md](references/spec-to-project.md). |
| Both `spec/SYSTEM.md` and `spec/system/` exist (`conflict`) | Follow **Resolve a layout conflict** below, then run the requested sync direction if any. |

## Resolve a layout conflict

1. Inspect both `spec/SYSTEM.md` and `spec/system/`, and recommend the single layout matching project size.
2. On user confirmation, merge unique content into the chosen layout and remove the redundant artifact.
3. Run `xspec status` to confirm a single active `ready` layout.

**Done when**: `xspec status` reports either `SYSTEM.md` or `system/` as the sole active layout and the consolidated path is confirmed in chat.

## Spec writing standards

- Describe *how the system works* — goal, architecture, runtime flows, invariants, constraints, and boundaries — at a conceptual, system-level abstraction.
- Ground every claim in verified code or explicit user decisions; label any unverified assumption explicitly.
