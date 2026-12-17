# Ideas (`raw` and `ready`)

Each file in `spec/ideas/<slug>.md` uses this structure:

```markdown
kind: idea|bug|drift
status: raw|ready
# <Title>

## Context

## Details

## Closing criteria
```

- `kind`: `idea` (new capability or improvement), `bug` (broken behavior), `drift` (spec and code diverged).
- `status`: `raw` (open choices remain; requires interview) or `ready` (concrete enough to execute immediately).

## Capture an idea

1. Run:
   ```sh
   xspec new idea "<title>" --kind <idea|bug|drift> --status <raw|ready>
   ```
   Choose `--status ready` when scope, expected behavior, and closing criteria are already concrete; choose `--status raw` when open design choices remain.
2. Fill `## Context`, `## Details`, and (when known) `## Closing criteria` in `spec_lang`.

**Done when**: the file exists under `spec/ideas/` and its path, kind, and status are confirmed in chat.

## Work on an attached or named `raw` idea

1. Read the idea file and relevant sections of the living spec.
2. Invoke `execspec-interview` targeting this idea file so it resolves every open decision, confirms the summary with the user, and updates the file to `status: ready`.
3. After `execspec-interview` completes:
   - Proceed directly into the `ready` workflow below when the user asked to build or fix the idea.
   - Confirm the `ready` file path in chat when the user asked only to refine the idea.

**Done when**: the idea file is confirmed at `status: ready` with settled `## Details` and `## Closing criteria` (plus full completion of the `ready` workflow below when implementation was requested).

## Work on an attached or named `ready` idea

1. Read the idea file, relevant system spec, and target code.
2. Implement directly according to `kind`:
   - `bug`: reproduce, fix the root cause, and add or update regression tests.
   - `idea`: implement the capability or refactor cleanly within project conventions.
   - `drift`: reconcile code and spec as described in the idea.
3. Verify every item listed under `## Closing criteria` with concrete checks.
4. Keep the living spec accurate per `SKILL.md` whenever behavior, invariants, or boundaries changed.
5. Run `xspec done <slug>` to archive the idea to `spec/archive/<slug>.md`.

**Done when**: every closing criterion is verified, the living spec reflects the change, `xspec done <slug>` succeeds, and the verification summary is reported in chat.

## Retire an idea

Run `xspec done <slug> --drop` to stamp `dropped: YYYY-MM-DD` and move the file to `spec/archive/<slug>.md`.

**Done when**: `xspec done <slug> --drop` succeeds and the archived path is confirmed in chat.
