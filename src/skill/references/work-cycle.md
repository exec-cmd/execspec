# Update Cycle

Use an update for any feature, bug fix, or multi-step work larger than a one-sentence edit.

## 1. Create and draft the update

- Check `xspec status` for related open `ideas/`.
- Create the update:
  ```sh
  xspec new update "<title>" --ideas <slug1,slug2>
  ```
  (Omit `--ideas` if no open ideas apply.)
- Read the relevant code, `SPEC.md`, and `SYSTEM.md`, then fill the update file (`## Goal`, `## Plan` with concise `- [ ]` steps, and `Verify:` commands).
- If several small tasks arrive together, combine them into one cohesive update rather than creating separate updates.

## 2. Chat gate before coding

Show a **concise plan (~10 lines max)** in chat:
- Goal and linked ideas (if any)
- Numbered steps / files to touch
- Verify commands
- Any open questions or `Ask first` triggers

Wait for the owner's **"ok"** (or adjustments) before editing application code.

## 3. Implement

- Execute the plan, ticking `- [x]` items in the update file as you progress.
- Stop and ask in chat if you hit an `Ask first` boundary, an ambiguity, or a spec drift.

## 4. Close the update

1. Update `spec/SYSTEM.md` if behavior, flows, invariants, or boundaries changed. Keep it concise (1–2 screens).
2. Run:
   ```sh
   xspec done <num|slug> --summary "concise one-line summary of what shipped"
   ```
   `xspec done` runs `Verify:` commands, moves the update and its linked open ideas to `spec/archive/`, and prepends an entry to `spec/HISTORY.md`.
3. Report the result and verification outcome in chat.
