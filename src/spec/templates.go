package spec

const specStub = `# %s

<!-- Constitution: keep it under ~30 lines. The agent drafts it from the repo, asks 2-3 questions, and writes only on your yes. -->

## Goal
<!-- What this project does and why it exists (1-2 lines). -->

## Always
<!-- Rules every change must follow. -->

## Ask first
- add a dependency
- change a file format or public interface
- migrate or delete data
- touch secrets, CI, or release configuration

## Never
<!-- Hard boundaries and forbidden patterns. -->

## Stack
| Part | Choice | Owner knows |
| --- | --- | --- |

## Glossary
<!-- Project terms and slang: **term** - meaning -->
`

const systemStub = `# System: %s

<!-- Living spec (1-2 screens): how the program works, key flows, invariants. Updated by the agent when closing updates. -->

## Overview
<!-- High-level purpose and entry points. -->

## How it works
<!-- Core runtime flows and state transitions. -->

## Invariants
<!-- Behavioral guarantees that must always hold. -->

## Boundaries
<!-- Explicit limits, non-goals, external interfaces. -->
`

const historyStub = `# History

Completed updates, newest first.
`

const ideaTemplate = `kind: {{kind}}
# {{title}}

## Context

## Details
`

const updateTemplate = `# {{num}} {{title}}
{{ideas}}
## Goal

## Plan
- [ ] 

Verify: 
`
