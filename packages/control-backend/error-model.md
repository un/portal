# ControlBackend Error Model

## Typed Error Shape

Every backend-facing failure should be represented as `BackendError`:

- `Code`: stable machine-readable category.
- `Op`: operation identifier (for example `auth.validate`, `mapping.getRoute`).
- `Message`: concise human-readable description.
- `Retry`: retry behavior category.
- `Cause`: wrapped source error when available.

## Retry Categories

- `NEVER`: fail fast, no retry.
- `IMMEDIATE`: safe immediate retry (for example optimistic conflict).
- `BACKOFF`: retry with bounded exponential backoff.

## Code-to-Retry Mapping

- `AUTH_INVALID_TOKEN` -> `NEVER`
- `AUTH_EXPIRED_TOKEN` -> `NEVER`
- `POLICY_DENIED` -> `NEVER`
- `ROUTE_NOT_FOUND` -> `NEVER`
- `CONFLICT` -> `IMMEDIATE`
- `LEASE_EXPIRED` -> `BACKOFF`
- `RATE_LIMITED` -> `BACKOFF`
- `TIMEOUT` -> `BACKOFF`
- `UNAVAILABLE` -> `BACKOFF`
- `INTERNAL` -> `BACKOFF`
- `UNKNOWN` -> `BACKOFF`

## Mapping Guidance

- Use `WrapError(op, err)` at adapter boundaries.
- Preserve existing `BackendError` values when wrapping.
- Normalize untyped transient failures to `TIMEOUT` or `UNAVAILABLE` where possible.
