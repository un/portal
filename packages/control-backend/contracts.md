# ControlBackend Method Semantics

This document defines expected behavior for `ControlBackend` operations.

## AuthValidator

- `ValidateSession(ctx, token)`
  - Validates bearer/session token.
  - Returns normalized identity scoped to one org.
  - Invalid or expired tokens must return a typed auth error.

## MappingReader

- `GetRoute(ctx, key)`
  - Returns one route mapping for canonical route key.
  - Missing mapping returns not-found error.
- `ListRoutesByNetwork(ctx, orgID, networkID)`
  - Returns all mappings in network scope for org.
  - Must not leak mappings from other orgs.

## PolicyReader

- `GetPolicy(ctx, identity, key)`
  - Returns effective access policy for identity against route key.
  - Deny-by-default when no explicit allow exists.

## ActivePortWriter

- `UpsertActivePort(ctx, activePort)`
  - Idempotent write keyed by canonical route key and advertiser.
- `DeleteActivePort(ctx, key, advertiser)`
  - Idempotent delete for one publisher entry.
- `ListActivePorts(ctx, scope)`
  - Returns visible active ports for org/network/node scope.

## LeaseManager

- `RenewLease(ctx, renewal)`
  - Extends active lease when caller is authorized.
  - Returns updated expiry.
- `RevokeLease(ctx, leaseID)`
  - Terminates lease and should trigger downstream cleanup.

## RealtimeSubscriber

- `Subscribe(ctx, scope)`
  - Returns ordered event stream for scope.
  - Closing context must close stream promptly.
  - Reconnect behavior and replay policy are adapter-defined but must be documented.

## Error Contract

- All interface methods should return `BackendError` (or wrapped equivalent) on failure.
- Retry behavior must follow `error-model.md` code-to-retry mapping.
