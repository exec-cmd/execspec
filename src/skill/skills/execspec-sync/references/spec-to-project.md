# Spec -> Project

Audit the codebase against the living system spec and resolve drift with explicit user choices.

## Steps

1. **Load spec and code**: read `spec/SYSTEM.md` (or `spec/system/INDEX.md` plus the subsystem files in scope) alongside the corresponding source code and tests.
2. **Compare for drift**: check runtime flows, interfaces, invariants, constraints, and boundaries against actual implementation. Separate **confirmed drift** (verified in code/tests) from **unverified leads** (requires runtime check or deeper inspection).
3. **Report findings in chat**: group findings by severity (`high`, `medium`, `low`), citing both the exact code location (`path:line`) and the spec section it diverges from.
4. **Ask the user how to resolve each finding** (or logical group):
   - **Fix code**: update implementation and tests to match the spec.
   - **Update spec**: update `spec/SYSTEM.md` or `spec/system/*.md` to document the intentional code behavior.
   - **Log drift idea**: record it for later via `xspec new idea "<title>" --kind drift --status raw`.
   - **Defer**: keep current code and spec as is for now.
5. **Apply approved resolutions**: execute every approved code fix and spec update, run the project's relevant verification commands (tests, build, vet/lint), and log any approved `drift` ideas.
6. **Report outcomes**: share the resolution status and fresh verification output in chat.

**Done when**: every confirmed drift item has an explicit resolution (fixed and verified, synced to spec, logged as a `drift` idea, or deferred by the user) and verification results are reported in chat.
