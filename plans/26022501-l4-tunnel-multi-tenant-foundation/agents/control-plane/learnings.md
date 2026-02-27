# Control Plane Learnings

Track scope: Convex schema/functions, Go Convex client parity, adapter integration, and realtime sync behavior.

Prepend new entries at the top.

## 2026-02-26 - Realtime resilience coverage completed

- Context: Step 66 added resilience tests for dropped subscriptions, replay recovery, and reconnect ordering.
- Learning: Capturing and replaying with numeric version cursors is sufficient to recover missed updates and preserve event order through reconnects.
- Action taken: Added `realtime_resilience_test.go` in `packages/control-backend/convex` and validated recovery/order scenarios.
- Needs cross-track share: yes
- Follow-up: Runtime subscriber loops should persist the last seen version and use it on reconnect.

## 2026-02-26 - Convex e2e path validated on adapter stack

- Context: Step 65 executed end-to-end mapping sync and realtime update checks through adapter + external client + Convex function transport.
- Learning: Running e2e tests through the full adapter chain catches integration issues that unit/contract tests miss while still staying deterministic.
- Action taken: Added `TestConvexE2EMappingSyncAndRealtimeUpdates` in `packages/control-backend/convex/e2e_test.go`.
- Needs cross-track share: yes
- Follow-up: Runtime integration should reuse this e2e harness shape when relay/runtime tracks are wired.

## 2026-02-26 - Adapter contract parity validated against mock

- Context: Step 64 ran the shared ControlBackend contract suite on the Convex adapter and compared behavior with mock storage.
- Learning: Running both suites from shared fixture seeds is a quick drift detector before e2e/realtime resilience work.
- Action taken: Added adapter contract test and explicit behavior comparison test in `packages/control-backend/convex`.
- Needs cross-track share: yes
- Follow-up: Keep fixture conversion helpers in sync with new control-backend fields.

## 2026-02-26 - Convex adapter wired through external client transport

- Context: Step 63 integrated a Convex-backed `ControlBackend` adapter using the external Go client module.
- Learning: A transport shim (`FunctionsTransport`) cleanly decouples adapter contract code from underlying Convex function execution while preserving interface-driven runtime boundaries.
- Action taken: Added adapter, error-code translation, and unit tests in `packages/control-backend/convex` with module replace wiring.
- Needs cross-track share: yes
- Follow-up: Contract/e2e tests should run against this adapter path, not direct function calls.

## 2026-02-26 - Parity suite now covers success/failure/retry/reconnect

- Context: Step 62 executed parity validation for the external Go Convex client.
- Learning: A dedicated parity test file is enough to lock expected behavior without a full Rust harness by encoding the same scenario contracts.
- Action taken: Added `parity_test.go` and `PARITY_REPORT.md` under `external/convex-go-client`.
- Needs cross-track share: no
- Follow-up: Keep parity scenarios updated when adapter-facing method semantics change.

## 2026-02-26 - External Go Convex client module seeded

- Context: Step 61 required building a separate Go client with query/mutation/subscription parity surface.
- Learning: Keeping the external client as its own Go module (`external/convex-go-client`) allows parity testing independent from monorepo `go.work` constraints.
- Action taken: Added typed client API, transport abstraction, error model, subscription cursor support, and parity checklist/tests.
- Needs cross-track share: yes
- Follow-up: Adapter integration should consume this module via a local `replace` and preserve request/method names.

## 2026-02-26 - Realtime replay cursor semantics locked

- Context: Step 60 added Convex-style realtime subscriptions and reconnect replay behavior.
- Learning: Cursor semantics are now `replay events where version > cursor` with monotonic numeric versions and scope filtering by org/network/node.
- Action taken: Added scoped event log, subscribe-with-cursor, and ordering/reconnect tests in `packages/control-backend/convex`.
- Needs cross-track share: yes
- Follow-up: Runtime reconnect logic should persist last seen version and resubscribe using that cursor.

## 2026-02-26 - Convex function surface matches backend contracts

- Context: Step 59 added query/mutation functions for mappings, policies, active ports, and leases.
- Learning: Keeping function inputs/outputs on `controlbackend` types reduces adapter translation risk and makes idempotency behavior easy to assert.
- Action taken: Added `Functions` + `FunctionStore` in `packages/control-backend/convex` with idempotency/deny-path tests.
- Needs cross-track share: no
- Follow-up: Realtime subscriptions should reuse the same store keys and auth checks.

## 2026-02-26 - Centralized membership enforcement primitive

- Context: Step 58 introduced Convex-side auth and membership enforcement helpers.
- Learning: A single authorizer path that verifies both tenant match and membership avoids drift between query and mutation access checks.
- Action taken: Added `MembershipAuthorizer` and auth tests in `packages/control-backend/convex`.
- Needs cross-track share: yes
- Follow-up: Adapter/query paths should call this authorizer before all org-scoped operations.

## 2026-02-26 - Canonical Convex schema shape

- Context: Step 57 modeled control-plane entities and lookup indexes from scratch.
- Learning: A stable `by_mapping` index shape on policies, active ports, and leases keeps route lookups and replay logic aligned on `(org_id, network_id, server_node_id, remote_port)`.
- Action taken: Added schema model plus validation tests under `controlplane/convex/schema`.
- Needs cross-track share: yes
- Follow-up: Relay/runtime tracks should use the same mapping-key field order in lookups and event payloads.

## YYYY-MM-DD - <short title>

- Context:
- Learning:
- Action taken:
- Needs cross-track share: yes/no
- Follow-up:
