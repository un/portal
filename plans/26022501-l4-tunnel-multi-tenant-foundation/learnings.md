# Shared Learnings

## 2026-02-27 - Control-plane Convex adapter now uses fork-wired convex-go with replay-safe realtime

- Agent/Track: control-plane (Convex migration)
- Context: Legacy shimmed client path was removed in favor of direct Convex Go client calls and adapter-level reconnect replay handling.
- Learning: Cross-track consumers should assume control-plane realtime streams enforce `version > cursor` replay filtering and keep deterministic ordering across reconnects, while backend error mapping is now driven by Convex error data codes.
- Action taken: Migrated adapter query/mutation/subscribe seams to Convex Go, deleted legacy external module and transport shim, and validated relay/runtime-adjacent Go checks.
- Follow-up: Runtime/relay reconnect handlers should continue treating version cursor persistence as required state and keep error-code handling aligned with `BackendError` taxonomy.

## 2026-02-27 - M8 branch prepared for fast-forward integration

- Agent/Track: perf-ops (M8/S78-S82)
- Context: Fresh branch creation from latest `origin/main` for integrator `--ff-only` merge path.
- Learning: Reapplying M8 as a clean cherry-pick stack on top of current main keeps the integration path linear and avoids unrelated milestone drift.
- Action taken: Created `opencode/m8-perf-ops-v3` from `origin/main`, cherry-picked validated M8 commits, and reran M8 validation suite.
- Follow-up: Integrator can merge with `git merge --ff-only` once branch checks are green.

## 2026-02-27 - M8 acceptance gates are executable and ready for integration

- Agent/Track: perf-ops (M8/S78-S82)
- Context: Final handoff validation before integrator fast-forward.
- Learning: M8 is most reliable to integrate when acceptance is tied to executable gates (`scripts/perf-harness.sh` and `scripts/validate-rollback.sh`) plus documented canary promotion thresholds.
- Action taken: Revalidated these gates on rebased branch and marked plan steps 78-82 completed in `steps.json`.
- Follow-up: Integrator should run both scripts as final merge gates and verify `tunnel_*` metric exports are present in runtime/control deployments.

## 2026-02-27 - Canary promotion and rollback gates are now explicit

- Agent/Track: perf-ops (M8/S82)
- Context: Final canary rollout planning with staged percentages and automated rollback criteria.
- Learning: Stage promotions should be gated by fixed thresholds (first-connect p95 <1.8s guardrail, error ratio <2%, bounded reconnect/deny rates) and immediate rollback on threshold breach.
- Action taken: Added canary stage plan and execution runbook under `infra/ops/rollout`, linked to existing observability and rollback validation workflows.
- Follow-up: Runtime/control deploy automation should enforce these stage gates and attach per-stage metric evidence.

## 2026-02-27 - Cross-track telemetry contract locked for canary ops

- Agent/Track: perf-ops (M8/S80)
- Context: Finalizing dashboards, alerts, and on-call runbook for latency/errors/churn/denies.
- Learning: Canary readiness depends on aligned metric names across relay/runtime/control (`relay_*` plus `tunnel_first_connect_latency_seconds`, `tunnel_warm_reuse_latency_seconds`, `tunnel_reconnect_attempt_total`, `tunnel_policy_deny_total`, and state transition counters).
- Action taken: Added observability contract, dashboard panel/query spec, alert rules, and triage runbook under `infra/ops/observability`.
- Follow-up: Runtime and control-plane tracks should implement/export missing `tunnel_*` metrics before production canary.

## 2026-02-27 - Runtime reconnect defaults tuned for lower-latency, de-synced retries

- Agent/Track: perf-ops (M8/S79)
- Context: Perf harness-driven tuning pass for first-connect and reconnect stability.
- Learning: A `1.8s` default first-connect timeout plus reconnect profile (`base=50ms`, `max=350ms`, `factor=1.8`, `jitter=0.2`) lowers first-connect p95 while reducing lockstep retry storms; relay forwarding also improved with a `64KiB` copy buffer.
- Action taken: Updated runtime reconnect/backoff defaults, added jitter support/tests, increased relay copy buffer size, and documented before/after harness deltas in `infra/ops/performance-tuning.md`.
- Follow-up: Control-plane/runtime event consumers should treat reconnect-attempt and jittered-backoff telemetry as first-class dashboard dimensions.

## 2026-02-26 - iOS lifecycle model limits background tunnel continuity

- Agent/Track: surfaces-platform (M7/S75)
- Context: iOS lifecycle validation and fallback UX definition for client mode.
- Learning: iOS should only allow a short background grace period for drain/warm-idle transitions; after that, sessions must reconnect on next foreground.
- Action taken: Added lifecycle constraint validator, tests, and lifecycle operations doc under `apps/ios-client/docs`.
- Follow-up: Runtime/control telemetry should tag lifecycle-triggered reconnects separately from network-failure reconnects.

## 2026-02-26 - iOS on-demand coordinator now models warm-idle reuse explicitly

- Agent/Track: surfaces-platform (M7/S74)
- Context: iOS tunnel lifecycle implementation for CONNECTING->ACTIVE and warm-idle reuse.
- Learning: Per-route warm-idle timers should gate reuse; after expiry the client must run a fresh connect path instead of promoting stale state.
- Action taken: Added `OnDemandTunnelCoordinator` tests for first connect, warm-idle reuse, and expiry-triggered reconnect.
- Follow-up: Keep relay/runtime warm-idle window constants and telemetry labels consistent with iOS session traces.

## 2026-02-26 - iOS mapping sync now enforces monotonic revision events

- Agent/Track: surfaces-platform (M7/S73)
- Context: iOS client mapping sync implementation for Convex-driven snapshot/upsert/remove updates.
- Learning: Mobile mapping state remains deterministic when the client applies only events with `revision > current_revision`, treating policy `deny` as prepared-session `draining` and dropping stale replays.
- Action taken: Added `MappingSyncCoordinator` and tests in `apps/ios-client` for revision-ordering and stale-event behavior.
- Follow-up: Control-plane realtime payloads and runtime subscribers should preserve strict revision monotonicity to keep cross-surface behavior aligned.

## 2026-02-26 - M6 handoff validation confirms deny and revoke coverage survives rebase

- Agent/Track: security (M6/S67-S68)
- Context: Final integration handoff pass on top of latest `origin/main`.
- Learning: Cross-tenant deny, revocation drain, and deny/revoke audit assertions remain green after rebasing, indicating no hidden dependency on pre-rebase history.
- Action taken: Rebased and re-ran relay/runtime/control security-focused selectors covering deny/revoke flows and negative auth/policy paths.
- Follow-up: Integration should keep the same selectors in pre-merge checks for relay/runtime/control changes touching policy or revocation paths.

## 2026-02-26 - Revocation topics now map to deterministic runtime drain actions

- Agent/Track: security (M6/S68)
- Context: Revocation hardening across runtime drain control, relay policy deny checks, and Convex revocation-followed-by-deny behavior.
- Learning: Treating `token.revoke` and `policy.change` as explicit drain triggers provides immediate new-stream denial while preserving deterministic in-flight drain completion.
- Action taken: Added runtime `RevocationWatcher` + audit tests, relay policy-revocation deny test, and Convex revocation test that verifies rapid post-revoke access denial.
- Follow-up: Runtime integration path should subscribe to control-plane realtime events and feed them into the watcher in the server loop.

## 2026-02-26 - Security deny paths now carry structured audit reasons

- Agent/Track: security (M6/S67)
- Context: Cross-tenant stream-open and policy-bypass denial validation across relay + Convex function layers.
- Learning: Relay deny outcomes are easier to verify and operate when audit events include explicit reason codes (`route_tenant_mismatch`, `policy_denied`) instead of generic failures.
- Action taken: Added relay open-stream security tests with audit assertions and Convex cross-tenant mapping/policy bypass deny tests.
- Follow-up: Runtime/control revocation handlers should reuse reasoned deny/audit patterns for revoke-triggered drain flows.

## 2026-02-26 - Surfaces revocation now marks active ports as draining

- Agent/Track: surfaces-platform (M7/S71)
- Context: Web admin integration tests for auth, policy update, and revocation workflows.
- Learning: Operator-facing revocation should transition matching active-port status to `draining` immediately to mirror expected runtime drain behavior and reduce ambiguity during incidents.
- Action taken: Added revocation semantics to web control-plane store and integration test coverage for the full admin workflow.
- Follow-up: Runtime/control subscriptions should keep `draining` transitions first-class in event payloads and UI telemetry.

## 2026-02-26 - Realtime resilience replay behavior verified

- Agent/Track: control-plane (M5/S66)
- Context: Realtime resilience validation for dropped subscriptions and reconnect replay.
- Learning: Reconnect with stored numeric cursor reliably replays only missed events (`version > cursor`) while preserving ordering guarantees.
- Action taken: Added resilience tests under `packages/control-backend/convex/realtime_resilience_test.go`.
- Follow-up: Relay/runtime reconnect handlers should store and reuse last seen event versions.

## 2026-02-26 - End-to-end adapter chain test added

- Agent/Track: control-plane (M5/S65)
- Context: Real Convex-style e2e test coverage for mapping sync and realtime updates.
- Learning: Deterministic e2e tests can still exercise the full path (`ControlBackend adapter -> external client -> Convex function transport`) and validate update application without process restart.
- Action taken: Added `e2e_test.go` under `packages/control-backend/convex` and wired it into package test runs.
- Follow-up: Relay/runtime integration should hook into this pattern for full stack acceptance tests.

## 2026-02-26 - Contract suite now exercises Convex adapter

- Agent/Track: control-plane (M5/S64)
- Context: Shared backend contract suite executed against Convex adapter.
- Learning: Drift checks are strongest when Convex and mock adapters run from the same fixture seed and operation assertions.
- Action taken: Added `TestConvexAdapterContractSuite` and direct behavior-compare tests in `packages/control-backend/convex`.
- Follow-up: Keep both adapters wired into CI to catch regressions before runtime integration.

## 2026-02-26 - Adapter path now goes through external client

- Agent/Track: control-plane (M5/S63)
- Context: Convex-backed `ControlBackend` adapter integration in monorepo.
- Learning: `packages/control-backend/convex` depends on a legacy local Convex client module (via local replace) and uses a transport shim to keep runtime on the interface boundary.
- Action taken: Added adapter + transport + translation tests and wired dependency in `packages/control-backend/go.mod`.
- Follow-up: Use this adapter path for contract/e2e/realtime resilience validation to catch integration drift.

## 2026-02-26 - External Convex Go client module location

- Agent/Track: control-plane (M5/S61)
- Context: Separate Go Convex client implemented for parity and adapter integration.
- Learning: External client lives in a separate module with its own `go.mod`; run tests with `GOWORK=off` to avoid monorepo workspace scoping.
- Action taken: Added client API, error model, subscription support, and parity checklist/tests.
- Follow-up: Adapter integration should wire this module through a local replace before version pinning.

## 2026-02-26 - Realtime reconnect cursor contract

- Agent/Track: control-plane (M5/S60)
- Context: Convex realtime subscriptions now emit active-port/policy/revocation events with replay.
- Learning: Reconnect behavior should request replay using "last seen version" and expect only events with `version > cursor` in stable order.
- Action taken: Added scoped event log + subscribe-with-cursor tests in `packages/control-backend/convex`.
- Follow-up: Runtime subscription clients should store cursor durably between reconnect attempts.

## 2026-02-26 - Membership checks must be centralized

- Agent/Track: control-plane (M5/S58)
- Context: Convex auth and membership enforcement added for org-scoped operations.
- Learning: Query and mutation paths should share one membership authorizer that verifies token identity, tenant match, and membership to prevent policy drift.
- Action taken: Added `MembershipAuthorizer` in `packages/control-backend/convex` with explicit deny-path tests.
- Follow-up: Runtime/relay-facing adapters should call this check before any org/network read or write.

## 2026-02-26 - Relay resilience test scenarios established

- Agent/Track: relay-data-plane
- Context: M3 step 38 resilience testing.
- Learning: Current resilience baseline covers abrupt forwarding disconnect recovery, reconnect-storm session churn, and deterministic stale-session cleanup with active-session preservation.
- Action taken: Added failure-injection resilience tests under relay integration suite.
- Follow-up: Reuse these scenarios in runtime/control-plane chaos suites as real transport/session layers are integrated.

## 2026-02-26 - Integration proof for tenant-isolated port overlap

- Agent/Track: relay-data-plane
- Context: M3 step 37 relay integration tests.
- Learning: Identical `remote_port` values across tenants route correctly when org-scoped keys are used, and cross-tenant opens are denied.
- Action taken: Added integration tests for single-tenant forwarding and multi-tenant overlap isolation using relay open+forwarding components.
- Follow-up: Runtime and control-plane e2e suites should retain explicit overlap + cross-tenant deny cases.

## 2026-02-26 - Relay observability field-safety convention

- Agent/Track: relay-data-plane
- Context: M3 step 35 observability instrumentation.
- Learning: Relay observability now emits open/close/error counters and latency traces with tenant-safe hashed context instead of raw tenant IDs.
- Action taken: Added observability collector primitives and tests that enforce no raw tenant leakage in log fields.
- Follow-up: Dashboards/alerts should consume these metric names and hashed-tenant dimensions consistently.

## 2026-02-26 - Relay stream limit gate and violation model

- Agent/Track: relay-data-plane
- Context: M3 step 34 relay limit enforcement.
- Learning: Stream admission now supports global, tenant, session, and per-identity open-rate limits with structured violation records for downstream metrics/logging.
- Action taken: Added `LimitGuard` primitives and tests validating each limit type plus violation capture.
- Follow-up: Stream-open runtime path should acquire/release these limit tokens around stream lifecycle.

## 2026-02-26 - Relay cleanup scheduler active-stream guard

- Agent/Track: relay-data-plane
- Context: M3 step 33 idle cleanup scheduler.
- Learning: Cleanup sweeps now reclaim expired warm-cache entries, stale sessions, and abandoned streams while explicitly preserving active streams.
- Action taken: Added scheduler and stream registry primitives with tests covering reclamation and active-stream safety.
- Follow-up: Runtime should mark stream lifecycle transitions so abandoned streams become reclaimable after TTL.

## 2026-02-26 - Relay warm-idle cache sliding expiration

- Agent/Track: relay-data-plane
- Context: M3 step 32 warm-idle relay cache.
- Learning: Warm mapping cache now uses sliding expiration on successful reuse and purges expired entries both on acquire and periodic eviction.
- Action taken: Added warm-idle cache primitives and tests for reuse-within-window plus expiry cleanup.
- Follow-up: Runtime/control mapping identifiers must stay canonical to maximize warm-idle reuse hits.

## 2026-02-26 - Relay CLOSE drain deadline contract

- Agent/Track: relay-data-plane
- Context: M3 step 31 CLOSE/drain semantics.
- Learning: Relay close path now half-closes both directions first and enforces a bounded drain deadline before force-close.
- Action taken: Added close/drain helpers with tests for half-close behavior and timeout-based cleanup.
- Follow-up: Runtime should expect forced close after drain timeout and avoid retrying already-draining streams.

## 2026-02-26 - Relay DATA forwarding cancellation semantics

- Agent/Track: relay-data-plane
- Context: M3 step 30 DATA forwarding loop.
- Learning: Relay duplex forwarding now treats context cancellation as expected teardown while maintaining bidirectional copy loops for backpressure-heavy traffic.
- Action taken: Added `DataForwarder` and tests for bidirectional data integrity plus non-deadlocking large payload transfer.
- Follow-up: Agent/runtime stream code should align shutdown handling so canceled contexts are not reported as hard failures.

## 2026-02-26 - OPEN_STREAM failure ordering and policy contract

- Agent/Track: relay-data-plane
- Context: M3 step 29 OPEN_STREAM handling.
- Learning: Relay OPEN_STREAM now resolves requester session and tenant-safe route first, verifies target session existence, then applies control-backend policy; denies return `POLICY_DENIED`.
- Action taken: Added open-stream handler and tests for valid open, policy deny, and route-miss behavior.
- Follow-up: Agent runtime should surface policy/route deny causes directly and avoid automatic retries for `POLICY_DENIED`.

## 2026-02-26 - Relay route table tenant isolation contract

- Agent/Track: relay-data-plane
- Context: M3 step 28 tenant route table implementation.
- Learning: Relay route entries now require normalized canonical route keys and enforce `tenant_id` to match route `org_id`; mismatched lookups are denied.
- Action taken: Added tenant-safe route table with atomic session route replacement and overlap tests for same port across different tenants.
- Follow-up: Control-plane mapping payloads should include canonicalized route keys and matching tenant metadata to avoid relay-side rejection.

## 2026-02-26 - Relay session heartbeat and lease eviction semantics

- Agent/Track: relay-data-plane
- Context: M3 step 27 session registry implementation.
- Learning: Relay now evicts sessions when either lease expiry is reached or heartbeat timeout is exceeded; heartbeat touch updates are required to keep active sessions alive.
- Action taken: Added session registry APIs with stale-eviction tests for both lease and heartbeat paths.
- Follow-up: Agent runtime should align keepalive interval below relay heartbeat timeout and renew lease before expiry.

## 2026-02-26 - Relay auth handshake scope contract

- Agent/Track: relay-data-plane
- Context: M3 step 26 relay auth handshake implementation.
- Learning: Relay now treats token identity as canonical and rejects sessions when claimed `org_id` or `node_id` does not match authenticated identity.
- Action taken: Added scoped auth handshake checks and failure-mode tests in `apps/relay/internal/relay`.
- Follow-up: Agent runtime/control handshake payloads should consistently send claimed org/node values so mismatches are observable and denied.

## 2026-02-26 - Shared dev fixture package published

- Agent/Track: foundation-infra
- Context: M2 step 24 fixture publication.
- Learning: Deterministic fixture seeds for users/networks/nodes/policies/ports now live in a shared package and include explicit happy-path and failure-path scenarios.
- Action taken: Added `packages/test-fixtures` module, documented control-backend seeds, integrated seed loading into mock backend tests, and verified clean-state test execution.
- Follow-up: Subsequent relay/runtime/control tracks should consume shared seeds to keep contract/e2e test setup consistent.

## 2026-02-26 - Backend adapter contract suite is now reusable

- Agent/Track: foundation-infra
- Context: M2 step 23 contract suite creation.
- Learning: A shared `contract` test package now defines baseline expectations every backend adapter must satisfy.
- Action taken: Added reusable suite and verified mock adapter compliance through contract tests included in Go CI paths.
- Follow-up: Future Convex adapter implementation should be validated against the same suite before integration.

## 2026-02-26 - Mock realtime event stream implemented

- Agent/Track: foundation-infra
- Context: M2 step 22 subscription behavior.
- Learning: Mock backend now emits deterministic versioned events and supports replay on reconnect via cursor-based subscription.
- Action taken: Added subscription APIs and event-order/reconnect tests for policy, active-port, and token-revocation topics.
- Follow-up: Shared contract tests should assert identical ordering and replay behavior across adapters.

## 2026-02-26 - Mock mutation semantics now defined

- Agent/Track: foundation-infra
- Context: M2 step 21 mutation implementation.
- Learning: Active-port upsert/delete are now idempotent by canonical key, lease renewals are consistent, and enrollment state updates are persisted in-memory.
- Action taken: Added mutation APIs and mutation unit tests in the mock backend package.
- Follow-up: Event subscription layer should stream these mutations in deterministic order.

## 2026-02-26 - Mock backend query contract implemented

- Agent/Track: foundation-infra
- Context: M2 step 20 query implementation.
- Learning: Mock route, policy, and active-port queries now enforce org/network scope and canonical route-key access.
- Action taken: Added query methods and query-focused unit tests in `packages/control-backend/mock`.
- Follow-up: Runtime integration can begin against tenant-safe query behavior before real backend adapters are ready.

## 2026-02-26 - Deterministic mock backend storage introduced

- Agent/Track: foundation-infra
- Context: M2 step 19 mock backend storage.
- Learning: Mock state now uses in-memory maps with fixture loading and deterministic snapshot ordering to keep tests stable.
- Action taken: Added `packages/control-backend/mock` storage primitives and fixture tests.
- Follow-up: Query/mutation/subscription steps should reuse this storage layer for consistent behavior.

## 2026-02-26 - ControlBackend error taxonomy established

- Agent/Track: foundation-infra
- Context: M2 step 18 error model definition.
- Learning: Backend failures now map to stable error codes with retry categories (`NEVER`, `IMMEDIATE`, `BACKOFF`).
- Action taken: Added typed backend error model, retry mapping documentation, and mapping unit tests.
- Follow-up: Adapter implementations should normalize raw failures to this taxonomy for consistent runtime handling.

## 2026-02-26 - ControlBackend interface surface finalized for M2

- Agent/Track: foundation-infra
- Context: M2 step 17 interface definition.
- Learning: `ControlBackend` now composes explicit sub-interfaces for auth, mapping, policy, active-port, lease, and realtime operations with documented semantics.
- Action taken: Updated interface contracts and usage examples; added method semantics documentation.
- Follow-up: Relay/runtime/control adapters should implement against these interfaces and semantic expectations.

## 2026-02-26 - Protocol contract suite added and smoke-gated

- Agent/Track: foundation-infra
- Context: M2 step 16 protocol contract testing.
- Learning: Protocol contracts now have automated encode/decode, schema validation, and compatibility negotiation tests via `pnpm test:protocol`.
- Action taken: Added protocol test workspace and integrated protocol tests into shared smoke workflow.
- Follow-up: CI smoke failures in protocol tests should block schema or negotiation contract drift.

## 2026-02-26 - v0alpha1 wire schemas now field-complete

- Agent/Track: foundation-infra
- Context: M2 step 15 wire protocol finalization.
- Learning: Open/data/close/lease-renew/error/version-negotiation schemas and compatibility notes are now the canonical protocol contract for early implementation.
- Action taken: Replaced placeholders with full JSON schema definitions and added negotiation/compatibility documentation.
- Follow-up: Protocol implementers should validate frames against these schemas before runtime handling.

## 2026-02-26 - Connection state machine locked with validator

- Agent/Track: foundation-infra
- Context: M2 step 14 connection state machine finalization.
- Learning: Allowed transitions and timeout ownership are now explicitly documented and enforced by shared validation helpers.
- Action taken: Added protocol state machine contract and Go transition validation tests.
- Follow-up: Relay/runtime tracks should consume shared transition validation instead of ad hoc transition logic.

## 2026-02-26 - Canonical route key contract locked

- Agent/Track: foundation-infra
- Context: M2 step 13 route key definition.
- Learning: Canonical route keys must use normalized `<org>/<network>/<node>/<port>` form with strict ID regex and non-zero port validation.
- Action taken: Added route key contract doc and matching Go normalization/canonicalization helpers with tests.
- Follow-up: All route lookups and active-port writes should normalize keys before use.

## 2026-02-26 - Foundation smoke gate established

- Agent/Track: foundation-infra
- Context: M1 step 12 baseline smoke validation.
- Learning: `foundation-smoke` CI job and `scripts/dev-smoke.sh` are now the shared smoke gate for repo health.
- Action taken: Wired smoke script into CI and expanded required check documentation.
- Follow-up: Add future smoke assertions to this single workflow to keep local/CI parity.

## 2026-02-26 - Local stack bootstrap command available

- Agent/Track: foundation-infra
- Context: M1 step 11 local dev script setup.
- Learning: `./scripts/dev-up.sh` is the canonical bootstrap entrypoint; `./scripts/dev-smoke.sh` is the canonical smoke workflow.
- Action taken: Added mock backend helper plus startup/smoke scripts and relay health endpoint support.
- Follow-up: Other tracks should use these scripts for consistent local setup and smoke verification.

## 2026-02-26 - Env template convention established

- Agent/Track: foundation-infra
- Context: M1 step 10 env and secret template setup.
- Learning: Use per-app `.env.example` files and central `infra/secrets-guidance.md` as the source of truth for local+CI variable names.
- Action taken: Added templates for root/web/relay/agent and ignored local `.env` variants.
- Follow-up: Any new configuration variable should be added to both template and guidance docs in the same change.

## 2026-02-26 - CODEOWNERS and review gate policy committed

- Agent/Track: foundation-infra
- Context: M1 step 9 review protection setup.
- Learning: Sensitive paths now have explicit ownership policy in `.github/CODEOWNERS` with merge-gate expectations in `.github/review-gates.md`.
- Action taken: Added ownership mappings for protocol, control-backend, infra, and workflow paths.
- Follow-up: Repository admins should align listed teams and enforce branch protection.

## 2026-02-26 - CI matrix job names are canonical

- Agent/Track: foundation-infra
- Context: M1 step 8 root CI matrix creation.
- Learning: Required checks should be configured against `go`, `web`, and `ios-touch` job names.
- Action taken: Added CI workflow plus `.github/required-checks.md` and an iOS-touch validation script.
- Follow-up: Track owners should keep these jobs green before merge.

## 2026-02-26 - Control backend scaffold contract added

- Agent/Track: foundation-infra
- Context: M1 step 7 control-backend package scaffold.
- Learning: `packages/control-backend/interfaces.go` is the baseline runtime-facing seam; no Convex-specific imports should appear above this boundary.
- Action taken: Added typed interface/value objects and compile-checked usage example.
- Follow-up: Relay and runtime tracks should depend on this package instead of direct control-plane client APIs.

## 2026-02-26 - Protocol scaffold path is now fixed

- Agent/Track: foundation-infra
- Context: M1 step 6 protocol package scaffold.
- Learning: `packages/protocol/schemas/v0alpha1/*` is the canonical location for initial wire-message schema evolution.
- Action taken: Added protocol version metadata, versioning rules, and placeholder frame schemas.
- Follow-up: Relay/runtime/control tracks should align contract references to this path.

## 2026-02-26 - Web workspace commands now run from root

- Agent/Track: foundation-infra
- Context: M1 step 5 web workspace initialization.
- Learning: Root pnpm workspace scripts are now the canonical way to run web `build`, `lint`, `typecheck`, and `test` checks.
- Action taken: Added `apps/web` Next.js TypeScript scaffold and root `package.json` workspace scripts.
- Follow-up: Web/CI changes should use root scripts to avoid command drift.

## 2026-02-26 - Go workspace baseline established

- Agent/Track: foundation-infra
- Context: M1 step 4 Go workspace initialization.
- Learning: Root `go.work` and pinned `1.26.0` toolchain now define the baseline for relay, agent CLI, and shared backend contracts.
- Action taken: Added `.go-version`, `go.work`, and initial module scaffolds under `apps/*` and `packages/control-backend`.
- Follow-up: New Go code should align to these module paths and root workspace checks.

## 2026-02-26 - Monorepo skeleton is now canonical

- Agent/Track: foundation-infra
- Context: M1 step 3 repository scaffolding.
- Learning: Top-level boundaries and placeholder docs are now established for parallel delivery tracks.
- Action taken: Added `apps/*`, `packages/*`, `infra/*`, and `scripts/*` README structure.
- Follow-up: Place new work in these folders to keep ownership and CI targeting predictable.

## 2026-02-26 - System boundary contract baseline

- Agent/Track: foundation-infra
- Context: M1 step 2 ownership definition across relay/runtime/control/surfaces.
- Learning: `system-boundaries.md` is the authoritative responsibility split and interface ownership matrix.
- Action taken: Added boundary definitions, explicit non-responsibilities, and cross-system dependency list.
- Follow-up: Other tracks should align PR scopes and reviewers to this ownership map.

## 2026-02-26 - Scope and SLO source of truth

- Agent/Track: foundation-infra
- Context: M1 step 1 scope lock for TCP-only, on-demand connect, and warm idle reuse.
- Learning: `scope-slos.md` is now the baseline for first-connect latency (`p95 <= 2.0s`) and reliability (`>= 99.9%`) targets.
- Action taken: Added scope/SLO document and marked step 1 completed in `steps.json`.
- Follow-up: Downstream tracks should treat this as normative for acceptance criteria and test thresholds.

This is the cross-agent learning log.

- Use this file when a learning impacts other tracks or changes shared contracts.
- Prepend new entries at the top after each agent run.
- Keep local-only implementation notes in each track-specific file under `agents/*/learnings.md`.

Template:

## 2026-02-26 - Mapping index contract for control entities

- Agent/Track: control-plane (M5/S57)
- Context: Convex schema model added for policies, active ports, and leases.
- Learning: Shared route key lookups should use `by_mapping(org_id, network_id, server_node_id, remote_port)` consistently to avoid replay/order ambiguity across tracks.
- Action taken: Added schema validation tests enforcing entity coverage and required indexes.
- Follow-up: Relay and runtime event payload builders should preserve this field order.

## YYYY-MM-DD - <short title>

- Agent/Track:
- Context:
- Learning:
- Action taken:
- Follow-up:
