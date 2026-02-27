# Revoke Lease Strategy

Decision: keep `RevokeLease` as an explicit no-op in this migration.

Rationale:

- The current `ControlBackend` contract includes `RevokeLease`, but there is no runtime caller that depends on server-side revoke side effects yet.
- Pre-release scope prioritizes correctness of active read/write/realtime paths.
- Keeping the method with validation preserves interface stability while avoiding speculative behavior.

Behavior contract:

- Non-empty `lease_id`: return success with no backend mutation.
- Empty `lease_id`: return typed backend error (`UNKNOWN`) for input validation.

Follow-up:

- Revisit once runtime lease lifecycle requires authoritative revoke semantics.
