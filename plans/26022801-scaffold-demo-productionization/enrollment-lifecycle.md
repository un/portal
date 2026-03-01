# M1 Step 6 - Enrollment Lifecycle Contract

Date locked: 2026-02-28
Contract version: `enroll-v1`

This contract defines bootstrap issuance, one-time exchange semantics, identity persistence, and deterministic failure behavior.

## Enrollment Artifacts

### Bootstrap token

- Issued by web/control API when operator enrolls a node.
- Scope: exactly one `{org_id, network_id, intended_node_display_name}` tuple.
- TTL: `15m` from issuance.
- Single-use: token transitions to consumed immediately after successful exchange.

### Node identity

On successful exchange, backend returns:

```json
{
  "node_id": "node_server_01",
  "org_id": "org_01",
  "network_id": "net_01"
}
```

This shape is canonical and matches `enroll.NodeIdentity`.

## Lifecycle

`TOKEN_ISSUED -> TOKEN_REDEEMED -> IDENTITY_PERSISTED -> NODE_ACTIVE`

Failure/terminal transitions:

- `TOKEN_ISSUED -> TOKEN_EXPIRED`
- `TOKEN_ISSUED -> TOKEN_REVOKED`
- `TOKEN_REDEEMED -> PERSIST_FAILED` (must not silently continue)

## Exchange Rules

1. CLI command requires explicit `--bootstrap-token` argument.
2. Exchange endpoint validates token state (`issued`, not expired, not revoked, not consumed).
3. Successful exchange atomically marks token consumed before response is returned.
4. Exchange response must not include reusable bootstrap credentials.

## One-Time and Idempotency Semantics

### Token one-time behavior

- First valid redemption: success.
- Second redemption of same token: fail with `AUTH_INVALID_TOKEN` and detail `reason=token_consumed`.

### Re-run `agent enroll` behavior

- If local identity store (`agent/node-identity`) is empty: perform normal exchange + persist.
- If local identity exists and matches backend identity for same node/org/network: command exits success with `already enrolled` message (idempotent success).
- If local identity exists but conflicts with returned identity tuple: fail with `CONFLICT`; do not overwrite existing identity automatically.

## Persistence Contract

- Storage key: `agent/node-identity` (`apps/agent-cli/internal/enroll/store.go`).
- Persisted payload: JSON `NodeIdentity` with non-empty `node_id`.
- Persistence failure handling:
  - command exits non-zero,
  - clear warning emitted that local node identity is not durable,
  - operator must rerun enrollment (token may already be consumed; operational recovery required).

## Error Contract

| Condition | Code | Message requirement | Retry guidance |
| --- | --- | --- | --- |
| Missing bootstrap token | `AUTH_INVALID_TOKEN` | "bootstrap token is required" | `NEVER` |
| Invalid token | `AUTH_INVALID_TOKEN` | "bootstrap token invalid" | `NEVER` |
| Consumed token | `AUTH_INVALID_TOKEN` | "bootstrap token already consumed" | `NEVER` |
| Expired token | `AUTH_EXPIRED_TOKEN` | "bootstrap token expired" | `NEVER` |
| Conflicting local identity | `CONFLICT` | include local and incoming node IDs | `IMMEDIATE` after operator action |
| Backend transient outage | `UNAVAILABLE` or `TIMEOUT` | include operation id | `BACKOFF` |

## Security and Redaction Rules

- Bootstrap tokens are high-sensitivity and never shown in full after initial operator issuance view.
- CLI logs/status/diagnostics redact bootstrap token values.
- Audit event for exchange records token fingerprint only (hash prefix), not raw token.

## Observability Contract

Enrollment events must emit structured audit records:

- `node.enroll.issued`
- `node.enroll.redeemed`
- `node.enroll.failed`

Each event includes `org_id`, `network_id`, `node_id` (when known), `reason_code`, and timestamp.

## Ownership and Dependencies

- `web-surfaces`: issuance flow and operator display behavior.
- `agent-cli-runtime`: exchange + persistence + rerun semantics.
- `control-plane-integration`: backend token state machine + API response codes.
- `security-ops`: redaction and audit requirements.
