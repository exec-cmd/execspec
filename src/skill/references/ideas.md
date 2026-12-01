# Ideas and Adaptive Interview

`spec/ideas/` holds unnumbered open items with unique slugs and three kinds:
- `idea` (default): new capability or improvement
- `bug`: broken behavior against expectation or `SYSTEM.md`
- `drift`: code and `SYSTEM.md`/`SPEC.md` have diverged

## When to interview

Use an **adaptive interview**:
- **Obvious, small, self-contained item** (clear scope, clear outcome): create the idea file immediately without extra questions and confirm in chat.
- **Unclear, broad, risky, or owner-requested interview**: ask **2–4 sharp questions** in chat before saving (e.g., expected behavior, edge cases, constraints, priority vs. existing `SYSTEM.md`). Incorporate the answers into the file.

## Creating an idea

```sh
xspec new idea "<title>" --kind idea|bug|drift
```

Fill `## Context` (why it matters / where observed) and `## Details` (scope, expected vs. actual behavior for bugs/drift, acceptance criteria). Keep it short.

## Closing or dropping an idea

- Usually an idea closes automatically when an update referencing it in `Ideas:` finishes via `xspec done`.
- To close a standalone idea completed without an update:
  ```sh
  xspec done <slug>
  ```
- To reject or retire an obsolete idea:
  ```sh
  xspec done <slug> --drop
  ```
