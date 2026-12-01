# Audit and Scout

## Audit (find bugs and spec drift)

When asked to review the codebase for bugs, inconsistencies, or spec drift:

1. Read `spec/SPEC.md` and `spec/SYSTEM.md` alongside the target code and tests.
2. Check for:
   - **Bugs**: edge cases, error paths, violated invariants, missing validations.
   - **Drift**: code behavior that silently disagrees with `SYSTEM.md` or `SPEC.md` rules.
3. Present findings grouped by severity in chat, distinguishing confirmed issues from unverified leads.
4. For confirmed issues the owner wants tracked (or fixed next), record them via `xspec new idea "<title>" --kind bug` or `--kind drift`, or group urgent fixes into one update.

## Scout (pick the next update)

When asked "what should we do next?" or to plan the next update from `ideas/`:

1. Run `xspec status` and read open files in `spec/ideas/` plus `SYSTEM.md`.
2. Rank candidates by user value, risk, and dependency order; highlight bugs and drift first when they threaten invariants.
3. Recommend **one cohesive update** (1–4 related ideas) in chat and explain why the remaining ideas should wait.
4. Once the owner confirms, create the update with:
   ```sh
   xspec new update "<title>" --ideas <slug1,slug2>
   ```
   and continue into [references/work-cycle.md](work-cycle.md).
