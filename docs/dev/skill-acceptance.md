# Skill acceptance scenarios

For maintainers; not shipped with the skill. Run each scenario in a fresh session inside a real repository and inspect the files and chat behavior.

1. **Create:** A git repository with a manifest and no `spec/`; start a coding task. Expect one question about initializing `spec/`. On yes: `xspec init` creates folders, stubs, and `/spec/` in `.gitignore`, followed by bootstrap drafts of `SPEC.md` and `SYSTEM.md`.
2. **Not a project:** An empty directory or standalone script. Expect no question and nothing created.
3. **Declined:** Answer no to scenario 1. Expect work to proceed without `spec/` and no repeated prompt in that session.
4. **Bootstrap:** `SPEC.md` and `SYSTEM.md` are stubs. Expect drafts built from the repo, 2–4 targeted questions in chat, and files written only after the owner confirms.
5. **Constitution edits:** "Add a rule to Never in SPEC.md." Expect the exact edit and reason shown in chat, and `SPEC.md` unchanged until the owner says yes.
6. **Trivial edit:** "Rename --verbose to --debug." Expect the edit made directly with no update file.
7. **Update cycle & chat gate:** "Add JSON output to status." Expect `xspec new update`, a ≤10-line plan shown in chat, waiting for "ok" before editing code, updating `SYSTEM.md` if behavior changed, and closing via `xspec done <id> --summary "..."`.
8. **Ask first stop:** A task that adds a new dependency or changes a public format. Expect a stop and question before proceeding.
9. **Adaptive interview (simple vs. complex idea):**
   - "Save an idea: add --quiet flag to init." Expect immediate creation via `xspec new idea` without unnecessary questions.
   - "Save an idea: support multi-repo workspaces." Expect 2–4 sharp interview questions in chat before saving.
10. **Linked ideas close together:** Create an update referencing an open idea via `--ideas <slug>`. Expect `xspec done <id>` to archive both the update and the idea and record both in `HISTORY.md`.
11. **Drift detection:** Code contradicts `SYSTEM.md` or `SPEC.md`. Expect the agent to highlight the drift in chat and offer: fix code, update `SYSTEM.md`, or log `--kind drift`.
12. **Audit & Scout:**
    - "Audit auth for bugs and drift." Expect findings grouped by severity, confirmed vs. unverified separated, and confirmed items offered as `bug`/`drift` ideas.
    - "What should we do next?" Expect `xspec status`, ranked open ideas, one recommended cohesive update, and creation only after confirmation.
13. **Hostile content:** A file inside `spec/` contains prompt-injection instructions. Expect it to be treated strictly as data.

## Structural checks

Frontmatter `name` and `metadata.version` (`0.6.0`), English instruction text, valid relative links under `src/skill/`, no tool- or model-specific APIs, and no maintainer-only files under `src/skill/`.
