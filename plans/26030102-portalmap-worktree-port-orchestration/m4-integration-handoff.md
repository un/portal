# M4 Integration Handoff - Portalmap Worktree Port Orchestration

Date: 2026-03-02
Branch: `opencode/quiet-eagle`

## Commit hashes to integrate

1. `abee691` - feat: implement portalmap run wrapper lifecycle
2. `271cc19` - docs: add M4 integration handoff report

## Milestone and steps completed

- Milestone completed: `M4` (`step_range`: 28-36)
- `steps.json` status updated:
  - Steps 28-36: `completed=true`
  - Steps outside 28-36: unchanged

Completed steps:

| Step | Name | Evidence |
| --- | --- | --- |
| 28 | Implement arg parser | `apps/portalmap/internal/cli/parse.go` now parses `run` alias, `--repo-root`, `--no-retry`, `--verbose`, strict `--` child split, and conflicting suffix flags; covered by `apps/portalmap/internal/cli/parse_test.go`. |
| 29 | Implement repo discovery | Git-backed repo discovery (`repo_root`, `git_common_dir`, branch) implemented in `apps/portalmap/internal/config/discovery.go` via `DiscoverRepo`; actionable non-repo failures are covered in `apps/portalmap/internal/config/resolve_test.go`. |
| 30 | Implement package discovery | Service/root package discovery and validation added in `apps/portalmap/internal/config/discovery.go` (`DiscoverPackages`) with missing service-name failure coverage in `apps/portalmap/internal/config/resolve_test.go`. |
| 31 | Implement suffix resolver | Precedence resolver (`CLI > app > root > error`) moved to `ResolveSuffixWithRepoOverride` in `apps/portalmap/internal/config/resolve.go` with deterministic `ErrSuffixCollision` and `ErrSuffixUnresolved` behavior in tests. |
| 32 | Implement run startup mutation | `executeRun` now calls allocator `StartLease` before child launch in `apps/portalmap/internal/cli/run_wrapper.go`; lifecycle verified in `TestRunWrapperHappyPathLifecycle`. |
| 33 | Implement child launch and signals | Child spawn + SIGINT/SIGTERM forwarding + mirrored exit code implemented in `runChildAttempt` (`apps/portalmap/internal/cli/run_wrapper.go`); validated by `TestRunWrapperSignalShutdownStopsLease`. |
| 34 | Implement bind-failure retry | Startup bind-failure detection (`EADDRINUSE` signatures), bounded retry attempts, and terminal `CHILD_BIND_FAILED` mapping added in `apps/portalmap/internal/cli/run_wrapper.go`; validated by `TestRunWrapperBindFailureRetry` and `TestRunMapsChildBindFailed`. |
| 35 | Implement run shutdown mutation | `StopLease` is invoked on all child termination paths (normal, error, signal, start-failure) in `runChildAttempt`; no active lease leakage asserted in integration tests. |
| 36 | Add CLI run integration tests | End-to-end lifecycle, retry, signal shutdown, cooldown reclaim, and run-path error-code integration tests added in `apps/portalmap/internal/cli/run_integration_test.go` and `apps/portalmap/internal/cli/run_error_mapping_test.go`. |

## Lifecycle invariant proof summary

- `StartLease` occurs before child launch: `assert-lease-and-sleep` helper reads state immediately on process start; test fails if active lease is absent (`TestRunWrapperHappyPathLifecycle`).
- Heartbeat starts only after successful launch: first `heartbeat_tick` timestamp is asserted after `child_started` event in `TestRunWrapperHappyPathLifecycle`.
- Heartbeat interval: test validates multi-tick cadence against configured interval (`40ms` test override) in `TestRunWrapperHappyPathLifecycle`.
- Heartbeat clean stop: `heartbeat_stopped` is emitted and no subsequent heartbeat ticks are observed after child exit.
- `StopLease` on all paths: normal run, bind-retry failure path, and signal path all assert zero active leases post-run.
- Stop idempotence / no invalid transitions: per-attempt lease stop emits once and allocator `StopLease` tolerates missing/inactive lease state, preventing duplicate-transition failures during retries.

## Error mapping summary

Run path now surfaces stable automation codes from `apps/portalmap/internal/cli/run_wrapper.go`:

- `SUFFIX_UNRESOLVED`
- `SUFFIX_COLLISION`
- `STATE_LOCK_TIMEOUT`
- `STATE_CORRUPT`
- `PREFIX_POOL_EXHAUSTED`
- `CHILD_BIND_FAILED`

Coverage is in `apps/portalmap/internal/cli/run_error_mapping_test.go`.

## Validation summary

- `go test ./...` (workdir `apps/portalmap`): pass
- `go test -race ./...` (workdir `apps/portalmap`): pass
- `go run ./cmd/portalmap --help` (workdir `apps/portalmap`): pass
- wrapper smoke with fixture child command: pass (`PORT` injected, lease released, cooldown retained)

## Residual risks / follow-ups for M5

1. Runtime currently injects only `PORT`, `PORTALMAP_PREFIX`, and `PORTALMAP_SUFFIX`; sibling/env-map contract remains for M6.
2. `status`/`gc` UX remains scaffold-level (correct state semantics are present, richer summaries deferred).
3. Bind-failure detection is stderr-signature based; M7 can expand framework-specific bind-failure classifiers.
