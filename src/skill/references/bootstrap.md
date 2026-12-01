# Bootstrap (`SPEC.md` and `SYSTEM.md`)

Run this when initializing `spec/` or when `SPEC.md` / `SYSTEM.md` are still stubs.

1. Run `xspec init` (creates `spec/` folders, stub files, and `/spec/` in `.gitignore`).
2. Inspect the repository (`README*`, `AGENTS.md`, manifest files, entry points, main packages) to understand purpose, stack, architecture, and constraints.
3. Draft `spec/SPEC.md` (aim for ~20–30 lines total):
   - `Goal`: 1–2 lines on what the project does and why.
   - `Always`: concrete rules every change should follow.
   - `Ask first`: keep sensible defaults plus project-specific risky areas.
   - `Never`: hard boundaries.
   - `Stack`: fill `Part` and `Choice`; mark `Owner knows` as `?` where unclear.
   - `Glossary`: leave empty or add key project terms already visible.
4. Draft `spec/SYSTEM.md` (1–2 screens):
   - `Overview`, `How it works`, `Invariants`, `Boundaries` grounded strictly in what the code currently does.
5. Present both drafts concisely in chat and ask **2–4 targeted questions** to confirm `Goal`, stack familiarity (`Owner knows`), and `Always`/`Ask first`/`Never` boundaries.
6. Write `SPEC.md` and `SYSTEM.md` only after the owner confirms.
