# Relay Data Plane Learnings

Track scope: relay auth/session, routing, stream lifecycle, limits, and observability.

Prepend new entries at the top.

## 2026-02-26 - Step 38 resilience failure-injection coverage

- Context: Step 38 required resilience checks for disconnects, reconnect storms, and stale-session cleanup determinism.
- Learning: Combining disconnect injection, concurrent reconnect churn, and bulk stale eviction tests catches cleanup and lifecycle races without requiring external infrastructure.
- Action taken: Added resilience tests for abrupt stream disconnect recovery, reconnect storm session churn, and deterministic stale cleanup while preserving active sessions.
- Needs cross-track share: yes
- Follow-up: Runtime chaos/e2e tests should mirror these scenarios against real transport sessions.

## 2026-02-26 - Step 37 integration coverage for tenant overlap

- Context: Step 37 required integration tests for tenant isolation and overlapping remote ports.
- Learning: Port overlap remains safe when routing key includes org dimension; integration tests should verify both tenant-specific success paths and explicit cross-tenant denial on identical port/node tuples.
- Action taken: Added relay integration tests combining open-stream resolution with duplex forwarding and multi-tenant overlap scenarios; removed transient coverage artifact from repo.
- Needs cross-track share: yes
- Follow-up: Keep future runtime e2e fixtures aligned with these overlap/isolation assertions.

## 2026-02-26 - Step 36 unit coverage hardening

- Context: Step 36 focused on expanding relay unit test depth across core paths.
- Learning: Explicit state-transition tests for stream lifecycle catch invalid post-abandon transitions and improve confidence in cleanup-driven state handling.
- Action taken: Added stream registry transition tests (valid + invalid + missing stream) and ran relay coverage (`go test ./... -coverprofile=coverage.out`, internal/relay: 77.5%).
- Needs cross-track share: no
- Follow-up: Keep new relay features above current coverage by adding focused failure-path tests before integration changes.

## 2026-02-26 - Step 35 tenant-safe observability baseline

- Context: Step 35 required metrics, structured logs, and traces for relay stream paths.
- Learning: Log/trace fields should hash tenant identifiers while preserving operational keys (network/node/port) so multi-tenant debugging remains possible without exposing raw tenant IDs.
- Action taken: Added in-memory observability collector with open/close/error counters, latency traces, and tenant-safe context tests.
- Needs cross-track share: yes
- Follow-up: Wire these metric/log names into runtime dashboards and alerting in later ops milestones.

## 2026-02-26 - Step 34 relay limit enforcement primitives

- Context: Step 34 required rate limits and concurrent stream safety guards.
- Learning: Enforcing limits in a single acquisition gate allows consistent global/tenant/session cap checks and identity open-rate checks while also producing structured violation records for observability.
- Action taken: Added `LimitGuard` with release tokens, rate window tracking, and tests for session/tenant/global/rate breach behavior.
- Needs cross-track share: yes
- Follow-up: OPEN_STREAM path should call `TryAcquire` before stream creation and release on close/drain completion.

## 2026-02-26 - Step 33 cleanup scheduler safety rules

- Context: Step 33 required periodic cleanup for idle mappings, stale sessions, and abandoned streams.
- Learning: A single sweep should reclaim warm-cache/session/abandoned-stream state together, but active stream records must never be evicted by idle cleanup.
- Action taken: Added `CleanupScheduler` + `StreamRegistry` and tests validating stale reclamation and active-stream preservation.
- Needs cross-track share: yes
- Follow-up: Runtime should mark streams closed/abandoned explicitly so scheduler can reclaim them after TTL.

## 2026-02-26 - Step 32 warm-idle cache reuse window

- Context: Step 32 required relay-side warm idle reuse for 15-minute inactivity windows.
- Learning: Reacquiring warm entries should atomically bump `last_used_at` and expiry to maintain a sliding idle window; expired entries must be dropped on read path as well as background eviction.
- Action taken: Added `WarmIdleCache` with put/acquire/delete/evict APIs and tests for reuse, expiry, and eviction behavior.
- Needs cross-track share: yes
- Follow-up: Runtime reconnect logic should target the same canonical route key to benefit from relay warm cache hits.

## 2026-02-26 - Step 31 close and drain enforcement

- Context: Step 31 required CLOSE handling with half-close behavior and drain deadlines.
- Learning: Closing write sides first (`CloseWrite` when available) preserves half-close semantics while a bounded drain timer prevents stuck streams from blocking resource cleanup.
- Action taken: Added `StreamTerminator` and `DrainUntil` helpers plus tests for half-close usage and deadline-enforced force close.
- Needs cross-track share: yes
- Follow-up: Runtime should enter drain mode with explicit timeout and treat relay drain-timeout close as expected forced shutdown.

## 2026-02-26 - Step 30 duplex forwarding loop behavior

- Context: Step 30 required DATA frame forwarding with deadlock-safe backpressure handling.
- Learning: Running directional copies in separate goroutines with explicit shutdown-on-context-cancel avoids pipe deadlocks while still supporting concurrent large payload transfer.
- Action taken: Added `DataForwarder` duplex copy loop and tests for bidirectional integrity and high-volume backpressure scenarios.
- Needs cross-track share: yes
- Follow-up: Runtime stream handlers should treat context cancellation as normal stream teardown and avoid surfacing it as user-visible error noise.

## 2026-02-26 - Step 29 OPEN_STREAM policy gate

- Context: Step 29 required on-demand open handling with route resolution and policy checks.
- Learning: OPEN_STREAM should fail in deterministic order (requester session -> route -> target session -> policy) so deny/error telemetry can distinguish auth/routing vs policy failures.
- Action taken: Added `OpenStreamHandler` with tenant-safe route resolution, policy evaluation, deterministic stream IDs, and open/deny/not-found tests.
- Needs cross-track share: yes
- Follow-up: Runtime should map relay `POLICY_DENIED` and `ROUTE_NOT_FOUND` open failures to user-facing diagnostics without retry loops.

## 2026-02-26 - Step 28 tenant route table guards

- Context: Step 28 required canonical-key route storage with strict tenant isolation.
- Learning: Route writes should normalize key fields first, then enforce `tenant_id == org_id` before insert/update so cross-tenant collisions or accidental mismatches are rejected consistently.
- Action taken: Added `RouteTable` with canonical-key upsert/get/delete, session-scoped atomic replace, and multi-tenant overlap isolation tests.
- Needs cross-track share: yes
- Follow-up: Runtime/control route publication must provide canonical org/network/node/port fields; relay rejects mismatched tenant metadata.

## 2026-02-26 - Step 27 session registry eviction rules

- Context: Step 27 required active session tracking with heartbeat and lease metadata.
- Learning: Eviction must evaluate lease expiry and heartbeat timeout independently, and heartbeat touch paths should be explicit so active sessions are not removed during cleanup windows.
- Action taken: Added `SessionRegistry` with add/touch/remove/list APIs, stale eviction logic, and unit tests for lease and heartbeat expiry.
- Needs cross-track share: yes
- Follow-up: Agent runtime heartbeat cadence should stay below relay `HeartbeatTimeout` to avoid false stale evictions.

## 2026-02-26 - Step 26 auth handshake tenant checks

- Context: Step 26 added relay-side authentication for incoming agent sessions.
- Learning: Session authentication should verify both token validity and optional claimed org/node scope to block tenant or node impersonation early.
- Action taken: Added `AuthHandshake` with session identity extraction, scoped-org/node checks, and failure-mode tests using mock backend identities.
- Needs cross-track share: yes
- Follow-up: Runtime handshake messages should always include claimed org/node when available for explicit mismatch rejection.

## 2026-02-26 - Step 25 relay lifecycle scaffold

- Context: Step 25 required a runnable relay entrypoint with lifecycle hooks and graceful shutdown.
- Learning: Keeping relay and metrics listeners explicit in the service object makes startup and shutdown deterministic for tests and later scheduler wiring.
- Action taken: Added validated config loading, service start/stop hooks, signal-aware main entrypoint, and lifecycle tests.
- Needs cross-track share: no
- Follow-up: Reuse this service shell for auth/session/stream managers in subsequent steps.

## YYYY-MM-DD - <short title>

- Context:
- Learning:
- Action taken:
- Needs cross-track share: yes/no
- Follow-up:
