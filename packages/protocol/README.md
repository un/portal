# Protocol Package

Versioned protocol artifacts for tunnel framing and compatibility notes.

## Layout

- `version.json`: current protocol version and lifecycle channel.
- `versioning.md`: compatibility and bump rules.
- `compatibility-notes.md`: version negotiation and compatibility policy.
- `route-key-contract.md`: canonical routing key and normalization rules.
- `connection-state-machine.md`: lifecycle states, triggers, and invalid transition policy.
- `schemas/v0alpha1/`: field-complete message schemas for the initial envelope.

## Contract Tests

- Package tests live under `tests/` and validate:
  - frame encode/decode round trips,
  - schema validation for valid and invalid envelopes,
  - version negotiation compatibility behavior.
