# M1 Step 5 - Auth Session Lifecycle Contract

Date locked: 2026-02-28
Contract version: `session-v1`

This contract defines token issuance, refresh, expiry, revocation, and persistence semantics for CLI and web.

## Session Bundle Shape

Canonical session object (CLI persisted, web server-side session equivalent):

```json
{
  "access_token": "at_...",
  "refresh_token": "rt_...",
  "identity": {
    "org_id": "org_01",
    "node_id": "node_client_01",
    "subject": "user_01"
  },
  "issued_at": "2026-02-28T20:00:00Z",
  "access_expires_at": "2026-02-28T20:15:00Z",
  "refresh_expires_at": "2026-03-30T20:00:00Z"
}
```

`identity` fields align with `controlbackend.Identity`.

## Lifecycle State Machine

`EMPTY -> LOGIN_PENDING -> ACTIVE -> REFRESHING -> ACTIVE`

Terminal/error states:

- `ACTIVE -> EXPIRED` when refresh is not possible.
- `ACTIVE/REFRESHING -> REVOKED` on revocation signal or invalid-token response.
- `EXPIRED/REVOKED -> LOGIN_PENDING` only via explicit re-auth.

## Issuance Rules

1. `login/start` creates one-time `state` token with TTL `5m`.
2. `login/exchange` requires exact state match and unexpired auth code.
3. Session is usable only after `ValidateSession(access_token)` succeeds.
4. Successful issuance persists full bundle atomically.

## Refresh Rules

1. Proactive refresh threshold: refresh when access token has `<=120s` remaining.
2. Reactive refresh path: on `AUTH_EXPIRED_TOKEN`, one immediate refresh attempt is allowed.
3. Refresh rotation: backend may return a new refresh token; client must overwrite persisted token with latest value.
4. Concurrent refresh suppression: only one refresh operation per process at a time; concurrent callers reuse result.
5. Refresh failures:
   - `AUTH_INVALID_TOKEN` or `AUTH_EXPIRED_TOKEN` on refresh -> transition to `REVOKED`.
   - `TIMEOUT`/`UNAVAILABLE` -> retry with bounded backoff in runtime loops.

## Expiry and Revocation Semantics

### Expiry

- Access token expired + refresh valid: refresh and continue.
- Access token expired + refresh expired: clear persisted session and require login.

### Revocation

Revocation triggers (any one):

1. backend returns `AUTH_INVALID_TOKEN` for access or refresh token,
2. realtime `token.revoke` event for scoped identity,
3. explicit operator logout/revoke action.

On revocation:

- mark runtime state as draining,
- deny new stream opens,
- delete persisted session key,
- return deterministic auth-required exit/error for CLI commands.

## Persistence Contract

### CLI

- Primary key: `agent/session` (`apps/agent-cli/internal/auth/session.go`).
- Storage backend:
  - macOS: keychain (`security` command)
  - non-macOS in tests/scaffold: in-memory store
- Write requirements:
  - both access + refresh tokens required,
  - JSON payload must be valid,
  - failed write means session is not considered established.

### Web

- Session cookie name: `portal_session`.
- Refresh cookie name: `portal_refresh`.
- Cookie requirements in non-local env: `HttpOnly`, `Secure`, `SameSite=Lax` (or stricter for refresh).
- Browser code must never receive raw refresh token.

## Redaction and Rotation Policy

- Never log full access/refresh tokens.
- Allowed display format: prefix + suffix only (for example `at_abcd...wxyz`).
- Diagnostics bundles include token metadata only (`issued_at`, expiry timestamps, hash/fingerprint).
- Rotation SLO: high-risk token classes (`refresh`, `control backend`) rotate within 24h of suspected exposure.

## Failure Mapping Contract

| Condition | Error code | Caller action |
| --- | --- | --- |
| Invalid access token | `AUTH_INVALID_TOKEN` | Clear session and require login. |
| Expired access token | `AUTH_EXPIRED_TOKEN` | Attempt one refresh, then revalidate. |
| Invalid/expired refresh token | `AUTH_INVALID_TOKEN` or `AUTH_EXPIRED_TOKEN` | Clear session and require login. |
| Temporary auth backend failure | `TIMEOUT` or `UNAVAILABLE` | Backoff retry for runtime paths; CLI command exits non-zero with actionable message. |

## Ownership and Test Hooks

- `agent-cli-runtime` owns CLI lifecycle implementation and persistence.
- `web-surfaces` owns cookie/session middleware semantics.
- `security-ops` owns redaction and rotation guardrails.
- Required verification tracks: M3 (`login/refresh`), M4 (`revocation drain`), M7 (`redaction`).
