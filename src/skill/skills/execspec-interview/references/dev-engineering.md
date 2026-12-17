# Variation: Engineering Development

Focus on architecture, explicit contracts, edge cases, invariants, and concrete implementation trade-offs.

## Branches to cover

Select the branches that apply to the task:
- **Contracts & interfaces**: public APIs, CLI flags, schemas, file formats, return types, backwards compatibility.
- **Data & state**: ownership, persistence, migrations, concurrency, idempotency, caching.
- **Failure modes**: invalid inputs, partial failures, timeouts, error propagation, recovery behavior.
- **Invariants & boundaries**: guarantees that hold across all callers and explicit scope boundaries.
- **Performance & dependencies**: resource budgets, latency/throughput constraints, dependency policy.
- **Verification**: automated unit/integration tests, regression cases, build/lint gates.

## Question framing

- Communicate in direct, technical prose with exact identifiers, types, and trade-offs.
- Propose concrete architectural options with clear pros and cons for each decision.

## Closing criteria checklist

Ensure `## Closing criteria` specifies checkable technical outcomes:
- Exact contract or behavioral guarantees verified by tests.
- Failure and edge cases covered by regression checks.
- Build, vet, lint, or test commands expected to pass.
