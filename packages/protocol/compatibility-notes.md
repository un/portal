# Protocol Compatibility Notes (v0alpha1)

## Version Negotiation Strategy

1. Client sends `VERSION_NEGOTIATION` with:
   - `supported_versions`
   - `preferred_version`
   - `minimum_compatible_version`
2. Server selects highest mutually supported version that is greater than or equal to client minimum.
3. If no compatible version exists, server responds with `ERROR`:
   - `scope=PROTOCOL`
   - `code=PROTOCOL_VERSION_UNSUPPORTED`
   - `retryable=false`

## Backward Compatibility Rules

- Additive fields are allowed when:
  - field is optional, and
  - receivers ignore unknown fields safely.
- Required field removals or semantic redefinition require major version increment.
- Message type removals require at least one deprecation cycle.

## Forward Compatibility Expectations

- Receivers should reject unknown required semantics with protocol errors.
- Senders should avoid depending on fields not declared in negotiated version schema.

## Initial Compatibility Scope

- `v0alpha1` does not guarantee wire stability across major upgrades.
- Changes within `v0alpha1` must preserve schema compatibility for declared required fields.
