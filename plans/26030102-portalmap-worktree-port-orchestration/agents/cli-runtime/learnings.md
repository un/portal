# Local Learnings: cli-runtime

Track scope: command parsing, process launch model, retries, and child lifecycle handling.
Code-write scope: only `apps/portalmap/**`, optional `packages/portalmap-npm/**`, and this plan folder.

Prepend new entries at the top.

## 2026-03-02 - Wrapper lifecycle tests need controllable signal and heartbeat hooks

- Context: M4 required proving StartLease/Heartbeat/StopLease ordering, retry behavior, and signal shutdown without depending on 10-second production heartbeat delays.
- Learning: expose internal run dependencies (`heartbeatInterval`, signal notifier, command factory, lifecycle hooks) and call `executeRun` in tests so lifecycle invariants can be asserted deterministically while production defaults stay unchanged.
- Action taken: added `runDeps` + `executeRun` runtime orchestration in `apps/portalmap/internal/cli/run_wrapper.go` and integration coverage in `apps/portalmap/internal/cli/run_integration_test.go` plus error-code coverage in `apps/portalmap/internal/cli/run_error_mapping_test.go`.
- Needs cross-track share: yes
- Follow-up: M5 navigator/runtime observability can reuse the same dependency-injection pattern for deterministic listener lifecycle tests.

## YYYY-MM-DD - <short title>

- Context:
- Learning:
- Action taken:
- Needs cross-track share: yes/no
- Follow-up:
