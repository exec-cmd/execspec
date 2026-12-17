---
name: execspec-interview
description: Run a design-tree interview in rounds to resolve ambiguous requirements or turn a raw idea into a ready spec, adapting focus to user level and project type.
metadata:
  version: "0.7.0"
---

# Execspec Interview

Resolve ambiguity by walking a **design tree** in structured rounds until every branch is settled and shared understanding is confirmed.

## 1. Prepare and select a variation

1. Check active settings (`xspec config` or `xspec status`) and inspect relevant codebase or `spec/` files directly to gather all observable facts upfront.
2. Select **one** variation from `references/` (honor an explicit user choice; otherwise match `level` and task type) and load only that file:

| Focus | Load |
| --- | --- |
| Technical architecture, contracts, bugs, `level: expert`, or `level: intermediate` engineering tasks | [references/dev-engineering.md](references/dev-engineering.md) |
| Outcome-first feature building ("vibecoding"), `level: beginner`, or `level: intermediate` UX-focused coding | [references/dev-vibecoding.md](references/dev-vibecoding.md) |
| Product design, UX flows, UI copy, or content design | [references/product-design.md](references/product-design.md) |
| Research, data pipelines, automation, or operations workflows | [references/research-ops.md](references/research-ops.md) |

## 2. Walk the design tree in rounds

1. Identify the **frontier**: every decision whose prerequisites are already settled. Hold downstream questions for later rounds once their prerequisites settle.
2. Resolve codebase and environment facts by inspecting files directly, reserving questions strictly for user decisions.
3. Ask the full frontier in one concise round (using interactive multiple-choice prompts when supported, or numbered markdown questions otherwise):
   - Present concrete choices with your **recommended answer first**, labeled `(Recommended)`.
   - Phrase each question so accepting the recommendation resolves the branch cleanly.
4. Wait for the user's answers, update the design tree, recompute the frontier, and repeat until the frontier is empty.

## 3. Confirm and promote

1. Present a concise summary of all settled decisions plus concrete, checkable **Closing criteria**, and ask the user to confirm.
2. After the user confirms, when targeting a `spec/ideas/<slug>.md` file, write the settled decisions into `## Details`, populate `## Closing criteria` (in `spec_lang`), and set `status: ready`.

**Done when**: the design-tree frontier is empty, the user confirms the summary, and any target idea file is updated to `status: ready` with `## Details` and `## Closing criteria`.
