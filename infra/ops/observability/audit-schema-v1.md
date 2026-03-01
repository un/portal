# Audit Event Schema v1

Schema ID: `audit.event.v1`

This contract aligns runtime, relay, control-backend topics, and web audit consumers on one operator-facing envelope.

## Canonical envelope

```json
{
  "schema_version": "audit.event.v1",
  "component": "relay",
  "topic": "token.revoke",
  "action": "open",
  "outcome": "deny",
  "reason": "policy_denied",
  "at": "2026-03-01T12:00:00Z"
}
```

## Required fields

| Field | Type | Description |
| --- | --- | --- |
| `schema_version` | string | Must be `audit.event.v1`. |
| `component` | string | Producer component (`runtime`, `relay`, control-backend service, or web surface proxy). |
| `topic` | string | Canonical event topic when available (`token.revoke`, `policy.change`, etc.). |
| `action` | string | Operation label (`open`, `close`, `session_open`, `start_drain`, ...). |
| `outcome` | string | `allow`, `deny`, or `info`. |
| `reason` | string | Lowercase reason code for triage. |
| `at` | timestamp | UTC timestamp from producer clock. |

## Optional context fields

- `request_id`
- `session_id`
- `stream_id`
- `tenant_hash`
- `network_id`
- `node_id`
- `remote_port`
- `version` (subscription/event revision)

Optional fields are additive-only and must not contain plaintext secrets.

## Reason and topic normalization

- Normalize to lowercase.
- Replace spaces with underscores.
- Preserve dotted revocation topics (`token.revoke`, `policy.change`) exactly.
- Keep compatibility with existing deny vocabulary (`policy_denied`, `route_tenant_mismatch`, `auth_invalid_token`).

## Cross-surface mapping

- Runtime revocation audit emits `component=runtime` with `topic` from subscription events.
- Relay audit emitter emits `component=relay` and preserves current action/outcome semantics.
- Control-backend realtime topics remain source-of-truth for revoke/policy-change topics.
- Web `AuditEvent` type includes optional schema envelope fields so additive rollout does not break existing UI rendering.
