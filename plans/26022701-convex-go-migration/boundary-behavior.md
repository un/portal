# ControlBackend Boundary Behavior (Migration Freeze)

This file locks behavior expected at the `ControlBackend` boundary while migrating to the new Convex Go client.

## Methods and expected behavior

- `ValidateSession(token)`
  - Success returns normalized identity (`org_id`, `node_id`, `subject`).
  - Invalid or missing token maps to `AUTH_INVALID_TOKEN` (`Retry=NEVER`).
- `GetRoute(key)`
  - Canonical route key normalization is required.
  - Missing/invalid route maps to `ROUTE_NOT_FOUND` (`Retry=NEVER`).
  - Cross-tenant access maps to `POLICY_DENIED` (`Retry=NEVER`).
- `ListRoutesByNetwork(org_id, network_id)`
  - Requires tenant membership scoped to `org_id`.
  - Empty network id is typed validation failure (`UNKNOWN` currently, `Retry=BACKOFF`).
- `GetPolicy(identity, key)`
  - Cross-tenant lookup must fail with `POLICY_DENIED` (`Retry=NEVER`).
  - Missing policy is deny-by-default (`Allow=false`, deterministic scope marker).
- `UpsertActivePort(active_port)`
  - Idempotent by canonical route key + normalized advertiser.
  - Validation failures map to typed backend error (stable code mapping).
- `DeleteActivePort(key, advertiser)`
  - Idempotent delete by canonical route key + advertiser.
  - Empty advertiser is typed backend validation failure.
- `ListActivePorts(scope)`
  - Strict org/network scoping; optional node filter is deterministic.
  - Cross-tenant read denied as `POLICY_DENIED`.
- `RenewLease(renewal)`
  - TTL must be positive.
  - Lease expiry increases monotonically for repeated renewals.
  - Expired/invalid lease input maps to `LEASE_EXPIRED` (`Retry=BACKOFF`).
- `RevokeLease(lease_id)`
  - Chosen migration behavior: keep as explicit no-op with validation of non-empty `lease_id`.
- `Subscribe(scope)`
  - Emits deterministic `Event{Topic,Version,Payload}`.
  - Replay semantics on reconnect must preserve `version > cursor` ordering.

## Error translation invariants

- Adapter returns `*controlbackend.BackendError` for known backend failures.
- Retry categories remain driven by `controlbackend.RetryCategoryForCode`.
- Unknown transport/runtime errors are wrapped deterministically (`ErrorUnknown` or `WrapError` fallback).
