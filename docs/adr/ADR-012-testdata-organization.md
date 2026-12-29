# ADR-012: Test Data Organization

## Status
Accepted

Use the [fixture guide](../testdata/README.md) for the generated inputs and their actual location.

## Context
Test fixtures need to cover each validation error category while remaining easy to locate and extend.

## Decision
Organize fixtures under `testdata/` by format and validity/error category.

## Consequences
### Positive
- Predictable fixture discovery
- Easier coverage tracking per error category
- Encourages deterministic fixture generation

### Negative
- More directories to maintain as categories grow
