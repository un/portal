# M1 Step 4 - Web and CLI API Contract

Date locked: 2026-02-28
Contract version: `api-v1`

This document locks operation-level request/response contracts shared by web surfaces and CLI runtime/auth/enrollment flows.

## Transport and Envelope

- Protocol: HTTPS in non-local environments.
- Content type: `application/json; charset=utf-8`.
- Base path: `/v1`.
- Auth:
  - Web: secure httpOnly session cookie and CSRF protection for mutating calls.
  - CLI/relay service-to-service: `Authorization: Bearer <token>`.

### Standard error envelope

All non-2xx responses must return:

```json
{
  "error": {
    "code": "AUTH_INVALID_TOKEN",
    "message": "invalid token",
    "retry": "NEVER",
    "op": "auth.validate",
    "request_id": "req_01H...",
    "details": {}
  }
}
```

`code` and `retry` must match `packages/control-backend/errors.go` semantics.

## ID and Key Rules

- `org_id`, `network_id`, `server_node_id`, `node_id` normalize to lowercase trimmed form.
- `remote_port` must be integer `1..65535`.
- Canonical mapping key shape:
  - `{org_id}/{network_id}/{server_node_id}/{remote_port}`
  - Must align with `CanonicalRouteKey` in `packages/control-backend/route_key.go`.

## Endpoint Contracts

### Auth

#### `POST /v1/auth/login/start`

Used by CLI login start and web interactive login bootstrap.

Request:

```json
{
  "client": "agent-cli",
  "redirect_uri": "http://127.0.0.1:53682/callback"
}
```

Response `200`:

```json
{
  "login_url": "https://issuer.example/authorize?...",
  "state": "st_abc123",
  "expires_at": "2026-02-28T20:00:00Z"
}
```

#### `POST /v1/auth/login/exchange`

Used by CLI `ExchangeCode` equivalent.

Request:

```json
{
  "state": "st_abc123",
  "auth_code": "code_abc123"
}
```

Response `200`:

```json
{
  "access_token": "at_...",
  "refresh_token": "rt_...",
  "expires_in_seconds": 900
}
```

Typed failures: `AUTH_INVALID_TOKEN`, `TIMEOUT`, `UNAVAILABLE`.

#### `POST /v1/auth/session/refresh`

Request:

```json
{
  "refresh_token": "rt_..."
}
```

Response `200`: same token shape as exchange.

Typed failures: `AUTH_INVALID_TOKEN`, `AUTH_EXPIRED_TOKEN`, `UNAVAILABLE`.

#### `GET /v1/auth/session`

Validates active access token and returns identity.

Response `200`:

```json
{
  "identity": {
    "org_id": "org_01",
    "node_id": "node_client_01",
    "subject": "user_01"
  }
}
```

Typed failures: `AUTH_INVALID_TOKEN`, `AUTH_EXPIRED_TOKEN`.

### Enrollment

#### `POST /v1/enrollment/exchange`

Exchanges one-time bootstrap token for node identity.

Request:

```json
{
  "bootstrap_token": "boot_...",
  "node_metadata": {
    "hostname": "orders-api-sfo-1",
    "agent_version": "0.1.0"
  }
}
```

Response `200`:

```json
{
  "node_identity": {
    "node_id": "node_server_01",
    "org_id": "org_01",
    "network_id": "net_01"
  }
}
```

Typed failures: `AUTH_INVALID_TOKEN` (invalid/reused token), `CONFLICT` (already enrolled with conflicting metadata), `UNAVAILABLE`.

### Policy

#### `PUT /v1/policies/{network_id}/{server_node_id}/{remote_port}`

Upserts a policy action for mapping key.

Request:

```json
{
  "action": "allow"
}
```

Response `200`:

```json
{
  "policy": {
    "org_id": "org_01",
    "network_id": "net_01",
    "server_node_id": "node_server_01",
    "remote_port": 5432,
    "action": "allow",
    "updated_by": "user_01",
    "updated_at": "2026-02-28T20:00:00Z"
  }
}
```

Typed failures: `POLICY_DENIED`, `ROUTE_NOT_FOUND`, `CONFLICT`.

#### `GET /v1/policies?network_id=<id>`

Response `200`:

```json
{
  "items": [
    {
      "org_id": "org_01",
      "network_id": "net_01",
      "server_node_id": "node_server_01",
      "remote_port": 5432,
      "action": "allow",
      "updated_by": "user_01",
      "updated_at": "2026-02-28T20:00:00Z"
    }
  ]
}
```

### Active Port

#### `POST /v1/active-ports/upsert`

Request:

```json
{
  "key": {
    "org_id": "org_01",
    "network_id": "net_01",
    "server_node_id": "node_server_01",
    "remote_port": 5432
  },
  "advertiser": "node_server_01",
  "lease_id": "lease_01",
  "status": "active"
}
```

Response `204` (idempotent write).

#### `POST /v1/active-ports/delete`

Request:

```json
{
  "key": {
    "org_id": "org_01",
    "network_id": "net_01",
    "server_node_id": "node_server_01",
    "remote_port": 5432
  },
  "advertiser": "node_server_01"
}
```

Response `204` (idempotent delete).

#### `GET /v1/active-ports?network_id=<id>&node_id=<optional>`

Response `200`:

```json
{
  "items": [
    {
      "key": {
        "org_id": "org_01",
        "network_id": "net_01",
        "server_node_id": "node_server_01",
        "remote_port": 5432
      },
      "advertiser": "node_server_01",
      "lease_id": "lease_01",
      "status": "active"
    }
  ]
}
```

### Audit

#### `GET /v1/audit-events?network_id=<optional>&cursor=<optional>&limit=<1..200>`

Response `200`:

```json
{
  "items": [
    {
      "id": "audit_01",
      "org_id": "org_01",
      "actor": "user_01",
      "action": "policy.updated",
      "target": "net_01/node_server_01/5432",
      "detail": "Set action=allow",
      "created_at": "2026-02-28T20:00:00Z"
    }
  ],
  "next_cursor": "audit_02"
}
```

### Realtime Subscription

#### `GET /v1/events/subscribe?network_id=<id>&cursor=<optional>`

Server-sent events or websocket stream must emit payload equivalent to:

```json
{
  "topic": "active-port.upsert",
  "version": "42",
  "payload_base64": "eyJrZXkiOnsib3JnX2lkIjoib3JnXzAxIn19"
}
```

Topic vocabulary is frozen to: `active-port.upsert`, `active-port.delete`, `policy.change`, `token.revoke`, `lease.renew`.

## Versioning Contract

1. Major contract version is path-based (`/v1`).
2. Backward-compatible changes are additive only (new optional fields/endpoints).
3. Removing or changing field semantics requires `/v2` and migration notes.
4. CLI JSON consumers and web API client facade must pin to contract version `api-v1` in tests.

## Mapping to Existing Backend Operations

This API contract maps directly onto existing backend methods in `packages/control-backend/interfaces.go`:

- `ValidateSession`, `GetPolicy`, `UpsertActivePort`, `DeleteActivePort`, `ListActivePorts`, `Subscribe`.
- Error code/retry mappings are inherited from `packages/control-backend/errors.go`.
