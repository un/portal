# Protocol Versioning Rules

## Current Baseline

- Current protocol version: `v0alpha1`
- Scope: tunnel control and stream framing for Phase 1 delivery.

## Compatibility Policy

- Patch updates: clarifications and non-breaking schema constraints.
- Minor updates: additive fields or messages that old readers can ignore safely.
- Major updates: wire-level or semantic changes requiring negotiation and explicit fallback.

## Update Requirements

- Any message shape change must update `version.json` and affected schemas in the same change.
- Runtime support must declare accepted version set before rollout.
- Compatibility notes must state upgrade and downgrade behavior.
