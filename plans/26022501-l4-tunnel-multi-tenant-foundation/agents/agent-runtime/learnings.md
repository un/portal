# Agent Runtime Learnings

Track scope: CLI commands, client/server runtime, bind manager, on-demand connect, warm idle, and reconnect behavior.

Prepend new entries at the top.

## 2026-02-26 - Mock-backend e2e tests can validate real localhost bind lifecycle without full relay wiring

- Context: Step 56 required runtime e2e coverage using the mock control backend.
- Learning: A thin adapter from mock active-port snapshots/events to runtime mapping updates is enough to validate fixed-port binding and dynamic rebinding behavior end-to-end through the client runtime loop.
- Action taken: Added `e2e_mock_backend_test.go` with static-port and dynamic-update tests that run client runtime against `packages/control-backend/mock` and assert localhost listener open/close behavior.
- Needs cross-track share: no
- Follow-up: Extend these tests to include actual stream forwarding once client accept-loop and relay stream plumbing are wired.

## 2026-02-26 - Runtime unit suite now explicitly covers timer loops and state-heavy edge cases

- Context: Step 55 required deeper unit coverage for state transitions, sync/reconnect paths, and timer behavior.
- Learning: Focused deterministic tests around lifecycle counters, reconnect cancellation, and polling loops catch edge regressions without introducing flaky sleeps.
- Action taken: Added `runtime_suite_test.go` covering warm-idle multi-stream transitions, drain immediate shutdown, reconnect cancel behavior, revision preservation after snapshot replacement, and discovery run-loop polling.
- Needs cross-track share: no
- Follow-up: Keep new runtime features gated by deterministic clock/sleep injection to preserve this test stability.

## 2026-02-26 - Bind manager conflict policy supports fail, skip, and stable remap behavior

- Context: Step 54 required deterministic local port collision handling with clear diagnostics.
- Learning: Tracking mapping->requested and mapping->assigned bindings lets remapped ports remain stable across sync loops while exposing conflict diagnostics regardless of policy.
- Action taken: Extended `LocalBindManager` with conflict policies (`fail`, `skip`, `remap`), configurable remap range, and `LastConflicts` diagnostics; added unit coverage for each policy path.
- Needs cross-track share: no
- Follow-up: Surface `LastConflicts` in future `agent diagnostics` output.

## 2026-02-26 - Allowlist publisher wrapper keeps policy enforcement near discovery output

- Context: Step 53 required network/node allowlists to gate discovered ports before activation.
- Learning: Wrapping the discovery publisher with a policy filter gives a simple seam that guarantees denied ports never propagate while preserving normalized snapshots.
- Action taken: Added `PortAllowlist` filtering logic and `AllowlistFilteringPublisher` with tests for deny, allow, and empty-policy pass-through cases.
- Needs cross-track share: no
- Follow-up: Feed node/network allowlist values from control-plane policy reads instead of static config.

## 2026-02-26 - Port discovery emits normalized snapshots and debounces noisy churn

- Context: Step 52 required detecting open/closed server ports and publishing candidates for policy evaluation.
- Learning: Publishing sorted unique full snapshots (not per-port deltas) makes close detection explicit, and a short debounce window coalesces flapping ports without losing final state.
- Action taken: Added `ServerPortDiscovery` with polling + debounce logic and tests for open/closed detection and churn coalescing.
- Needs cross-track share: no
- Follow-up: Connect discovery publisher to active-port upsert/delete adapters after allowlist filtering is in place.

## 2026-02-26 - Drain controller cleanly gates new streams while in-flight handlers finish

- Context: Step 51 required DRAINING behavior on disable/revoke/shutdown paths.
- Learning: Tracking in-flight stream count in a small drain controller is enough to deny new stream admission and provide deterministic wait-for-drain shutdown behavior.
- Action taken: Added `DrainController`, wired server runtime drain-signal handling, and added tests for admission denial plus graceful in-flight completion.
- Needs cross-track share: no
- Follow-up: Hook policy/token-revocation events to `DrainSignals` once control-plane event wiring is implemented.

## 2026-02-26 - Reconnect helper centralizes retry class handling and capped backoff

- Context: Step 50 required reconnect recovery for dropped sessions and transient failures.
- Learning: Using control-backend retry categories (`NEVER`, `IMMEDIATE`, `BACKOFF`) in one reconnector keeps retry behavior consistent while still capping exponential delays.
- Action taken: Added `Reconnector` retry classification and backoff cap tests; wired client subscription re-establishment and on-demand dial retries through it.
- Needs cross-track share: no
- Follow-up: Reuse the same reconnector in future server runtime session re-registration paths.

## 2026-02-26 - Warm-idle lifecycle needs explicit state clock to test 15m expiry deterministically

- Context: Step 49 added ACTIVE/WARM_IDLE reuse and idle teardown behavior.
- Learning: Injecting lifecycle time source avoids sleep-based tests and makes 15-minute expiry logic deterministic.
- Action taken: Added `WarmIdleLifecycle`, integrated it with on-demand connector reuse, and added expiry/reuse unit tests.
- Needs cross-track share: no
- Follow-up: Emit warm-idle state transitions into diagnostics/status output.

## 2026-02-26 - Full-duplex bridge should close write/read halves after copy completion

- Context: Step 48 added local<->tunnel stream forwarding behavior.
- Learning: Calling optional `CloseWrite`/`CloseRead` on each direction after `io.Copy` gives predictable half-close semantics without requiring transport-specific types.
- Action taken: Added `BridgeStreams` helper with bidirectional copy loops, error propagation, and half-close coverage tests.
- Needs cross-track share: no
- Follow-up: Wire bridge helper into real accept/connect runtime path once stream endpoints are connected.

## 2026-02-26 - On-demand connector memoizes warm paths and enforces connect timeout

- Context: Step 47 required lazy remote connect only on first local demand with bounded connect latency.
- Learning: A small warm-path cache around the dialer keeps burst traffic from repeatedly redialing while still allowing explicit cold reset.
- Action taken: Added `OnDemandConnector` with timeout-bound connect path, warm reuse behavior, and timeout tests.
- Needs cross-track share: no
- Follow-up: Hook local accept loop to call `OnLocalConnection` before stream piping.

## 2026-02-26 - Revision-aware sync applier prevents stale mapping regressions

- Context: Step 46 required idempotent mapping application and out-of-order event safety.
- Learning: Keeping per-mapping revision state in a dedicated applier lets runtime ignore duplicate/stale updates before touching listeners.
- Action taken: Added `MappingSyncApplier`, wired client runtime event handling through it, and added duplicate/out-of-order unit coverage.
- Needs cross-track share: no
- Follow-up: Reuse the same revision gate for realtime control-backend adapters.

## 2026-02-26 - Bind manager keeps loopback as fixed security default

- Context: Step 45 required dynamic localhost bind/unbind behavior.
- Learning: Centralizing bind host in one manager (`127.0.0.1` only) prevents accidental non-local exposure when mappings churn.
- Action taken: Added `LocalBindManager` with idempotent bind/unbind apply logic and listener lifecycle tests.
- Needs cross-track share: no
- Follow-up: Integrate mapping sync applier to drive bind manager with deterministic ordering.

## 2026-02-26 - Client runtime loops around transient control failures

- Context: Step 44 introduced always-on client runtime and control sync loop.
- Learning: Treating sync failures as non-fatal inside a ticker/event loop keeps client mode alive while control plane recovers.
- Action taken: Added `run-client` flow, client runtime skeleton with subscription+ticker sync loop, and resilience tests for transient errors.
- Needs cross-track share: no
- Follow-up: Swap no-op bind manager with real localhost bind manager and mapping applier.

## 2026-02-26 - Server runtime split into session, heartbeat, and accept loop seams

- Context: Step 43 introduced remote server runtime lifecycle and stream accept plumbing.
- Learning: A `ServerRunner` abstraction with explicit registry/source/handler dependencies keeps runtime loop testable without relay internals.
- Action taken: Added `run-server` command flow, server runtime skeleton with heartbeat/session registration, and runtime unit tests.
- Needs cross-track share: no
- Follow-up: Plug real stream source/handler when relay protocol wiring lands.

## 2026-02-26 - Enrollment stores node identity and enforces one-time bootstrap

- Context: Step 42 required secure one-time enrollment for server runtime bootstrap.
- Learning: Keeping bootstrap exchange and identity persistence separate makes one-time token semantics easy to test while reusing secure storage.
- Action taken: Added `agent enroll --bootstrap-token` flow, persisted node identity in credential storage, and covered single-use token behavior in tests.
- Needs cross-track share: no
- Follow-up: Consume stored node identity from server runtime startup path.

## 2026-02-26 - Login flow persists refresh-capable session bundle

- Context: Step 41 implemented `agent login` web-flow exchange and token persistence.
- Learning: Storing a JSON session bundle (access, refresh, identity) under one secure key keeps refresh and status reads simple.
- Action taken: Added login command handler with start/exchange/validate flow, expired-token refresh retry, and session persistence tests.
- Needs cross-track share: no
- Follow-up: Reuse the same stored session bundle for runtime auth and diagnostics commands.

## 2026-02-26 - Credential store uses keychain plus memory fallback

- Context: Step 40 required secure storage abstraction with macOS support and a test-friendly backend.
- Learning: Wrapping the `security` CLI behind a small runner interface gives macOS keychain coverage while keeping deterministic unit tests.
- Action taken: Added `credentials.Store` with `KeychainStore` default on macOS and in-memory fallback for non-macOS/testing, including behavior tests.
- Needs cross-track share: no
- Follow-up: Reuse this abstraction for login and enroll token/node identity persistence.

## 2026-02-26 - CLI skeleton stays dependency-light

- Context: Step 39 required command parsing/help scaffolding before runtime logic exists.
- Learning: A small internal command router keeps command shape stable without early third-party CLI dependencies.
- Action taken: Added `agent` root command with `login`, `enroll`, `run-client`, `run-server`, `status`, and `diagnostics` stubs plus parse/help tests.
- Needs cross-track share: no
- Follow-up: Replace stubs incrementally while preserving command usage strings.

## YYYY-MM-DD - <short title>

- Context:
- Learning:
- Action taken:
- Needs cross-track share: yes/no
- Follow-up:
