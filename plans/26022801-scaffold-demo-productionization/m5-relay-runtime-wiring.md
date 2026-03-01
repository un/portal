# M5 Relay Runtime Wiring

Date: 2026-02-28
Milestone: `M5` (steps 47-56)

## Production service path

- Relay now builds one production runtime path from `Config` in `apps/relay/internal/relay/config.go` and `Service` in `apps/relay/internal/relay/service.go`.
- Control backend wiring is config-driven through `backendruntime.NewBackend`, with mock/live selected by `CONTROL_BACKEND_MODE`.
- Existing relay primitives are reused instead of duplicated:
  - `AuthHandshake`
  - `OpenStreamHandler`
  - `DataForwarder`
  - `SessionRegistry`
  - `WarmIdleCache`
  - `CleanupScheduler`
  - `LimitGuard`

## Network endpoints wired

- Relay API server:
  - `POST /v1/relay/session/open`
  - `POST /v1/relay/session/heartbeat`
  - `GET /v1/relay/session/list`
  - `POST /v1/relay/open-stream`
  - `POST /v1/relay/stream/data`
  - `POST /v1/relay/stream/close`
  - `GET /healthz`
- Metrics server:
  - `GET /metrics`
  - `GET /healthz`

## Runtime loops and lifecycle

- Startup launches relay listener, metrics listener, then background loops.
- Background loops now include:
  - Session/cleanup sweep loop (`CleanupScheduler`) with stale session stream drain.
  - Revocation subscription loop per tenant (`token.revoke`, `policy.change`) blocking new opens after revoke.
  - TLS reload loop when TLS is configured.
- Shutdown sequence stops HTTP servers and background loops deterministically.

## Contract compatibility kept

- Route key semantics are unchanged (`org_id`, `network_id`, `server_node_id`, `remote_port`).
- Policy deny behavior remains typed and surfaced through existing backend error envelope.
- Replay/reconnect behavior remains deterministic via tenant revocation subscriptions and session reconnect accounting.
- Cross-tenant isolation remains enforced in route/session checks and tenant-safe audit context.

## Observability wiring

- Contract metrics emitted:
  - `relay_open_total`
  - `relay_close_total`
  - `relay_error_total`
  - `relay_open_latency_seconds`
  - `tunnel_policy_deny_total{reason=...}`
- Additional runtime counters emitted for forwarding, cleanup evictions, reconnects, and TLS reload errors.
