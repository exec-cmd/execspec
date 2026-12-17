package spec

const systemStub = `# System: %s

<!-- Living spec: concise description of how the system works. When this file grows beyond ~2 screens, replace it with spec/system/INDEX.md plus modular topic files. -->

## Goal
<!-- What this project does and why it exists (1-2 lines). -->

## Overview
<!-- High-level architecture and entry points. -->

## How it works
<!-- Core runtime flows and state transitions. -->

## Invariants & Constraints
<!-- Behavioral guarantees and hard rules every change respects. -->

## Boundaries
<!-- Explicit limits, external interfaces, and scope boundaries. -->
`

const ideaTemplate = `kind: {{kind}}
status: {{status}}
# {{title}}

## Context

## Details

## Closing criteria
`
