# M2 Control-Backend Live Mode Setup and Ops Notes

Date: 2026-02-28
Milestone: `M2` (steps `10-21`)

This document describes the production-ready dual-mode control-backend runtime path added in M2.

## Runtime config loader

Control-backend runtime config is loaded from environment by:

- package: `packages/control-backend/runtime`
- entrypoint: `LoadConfigFromEnv` / `LoadConfig`
- constructor wiring: `NewBackend`

### Required/common vars

- `CONTROL_BACKEND_MODE` (`mock` or `live`, default `mock`)
- `CONTROL_BACKEND_ENDPOINT` (default `http://localhost:3210`)
- `CONTROL_BACKEND_TOKEN` (required when `CONTROL_BACKEND_MODE=live`)

### Optional tuning vars

- `CONTROL_BACKEND_CLIENT_ID` (default `control-backend`)
- `CONTROL_BACKEND_QUERY_TIMEOUT` (default `2s`)
- `CONTROL_BACKEND_MUTATION_TIMEOUT` (default `2s`)
- `CONTROL_BACKEND_SUBSCRIPTION_OPEN_TIMEOUT` (default `3s`)
- `CONTROL_BACKEND_HEALTH_TIMEOUT` (default `2s`)
- `CONTROL_BACKEND_RECONNECT_INITIAL_BACKOFF` (default `50ms`)
- `CONTROL_BACKEND_RECONNECT_MAX_BACKOFF` (default `2s`)
- `CONTROL_BACKEND_RECONNECT_MAX_ATTEMPTS` (default `10`)
- `CONTROL_BACKEND_RECONNECT_JITTER` (default `0.2`, range `0..1`)

Validation fails fast with typed `ConfigError` messages on invalid combinations or malformed values.

## Dual-mode wiring behavior

- `mode=mock`: `runtime.NewBackend` returns deterministic in-memory mock backend storage.
- `mode=live`: `runtime.NewBackend` constructs a Convex client via `convex.ClientFactory` and wraps it in `convex.Adapter` with:
  - timeout policy,
  - reconnect backoff/jitter/max-attempt ceiling,
  - optional telemetry hooks.

## Health operation

- reusable operation: `controlbackend.ProbeHealth`
- adapter method: `(*convex.Adapter).Health`

Health checks distinguish:

- auth failures (`AUTH_INVALID_TOKEN` / `AUTH_EXPIRED_TOKEN`) from
- transport/runtime failures (`TIMEOUT`, `UNAVAILABLE`, etc).

## Live harness environment contract

Live tests are env-gated. If not configured they skip with:

- `SKIP (live env not configured)`

### Gate vars

- `LIVE_BACKEND_E2E=1`
- `LIVE_CONTROL_BACKEND_ENDPOINT`
- `LIVE_CONTROL_BACKEND_TOKEN`

### Extra vars for live route/subscription contract tests

- `LIVE_CONTROL_BACKEND_NETWORK_ID`
- `LIVE_CONTROL_BACKEND_SERVER_NODE_ID`
- `LIVE_CONTROL_BACKEND_REMOTE_PORT`

### Optional live fixture vars

- `LIVE_CONTROL_BACKEND_ORG_ID`
- `LIVE_CONTROL_BACKEND_ADVERTISER`
- `LIVE_CONTROL_BACKEND_INVALID_TOKEN`
- `LIVE_CONTROL_BACKEND_EXPECT_POLICY_ALLOW` (`true` by default)

## Commands

Mock + contract baseline:

```bash
go test ./packages/control-backend/...
```

Live-gated suite:

```bash
LIVE_BACKEND_E2E=1 \
LIVE_CONTROL_BACKEND_ENDPOINT="https://<deployment>" \
LIVE_CONTROL_BACKEND_TOKEN="<token>" \
LIVE_CONTROL_BACKEND_NETWORK_ID="<network>" \
LIVE_CONTROL_BACKEND_SERVER_NODE_ID="<server-node>" \
LIVE_CONTROL_BACKEND_REMOTE_PORT="<port>" \
go test ./packages/control-backend/convex -run 'TestConvexAdapterContractSuite|TestConvexE2E|Test.*Live' -v
```

## Troubleshooting

- `SKIP (live env not configured)`: set required `LIVE_*` vars for the target test slice.
- `control backend config ...`: check malformed duration, jitter range, reconnect bounds, or missing live token.
- repeated `TIMEOUT` in live mode: raise timeout vars and verify endpoint/token reachability.
- reconnect replay tests failing in shared environments: ensure the provided route key maps to the same org/network scope as the token and is not being mutated concurrently by other jobs.

## Operational notes

- Mock mode remains deterministic and fast for default CI and local development.
- Live mode now has bounded subscription reconnect attempts and no unbounded retry loop.
- Telemetry hooks emit operation/retry/subscription signals without token payload leakage.
