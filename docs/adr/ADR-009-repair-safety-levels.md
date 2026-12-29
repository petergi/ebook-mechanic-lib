# ADR-009: Repair Safety Levels

## Status
Accepted

The current [public API](../pkg/ebmlib/README.md) exposes a preview and an aggressive EPUB preview option. The caller decides which actions to authorize. The bundled command does not expose an aggressive flag.

## Context
Automatic repairs can alter content or structure. Users need predictable behavior and explicit control over higher-risk fixes.

## Decision
Classify repair actions by safety level (Very High, High, Medium, Low) and require explicit approval for higher-risk actions.
Expose an opt-in aggressive mode for repairs that may drop content or reorder structure.

## Consequences
### Positive
- Clear user expectations about repair risk
- Enables policy-based automation for safe repairs
- Reduces accidental destructive changes

### Negative
- Additional configuration and UI surface for approvals
- Aggressive mode requires clear warnings to avoid accidental data loss
