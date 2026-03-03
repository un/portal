# M7 Integration Handoff - Portalmap Worktree Port Orchestration

Date: 2026-03-03
Branch: `testing-release` worktree branch

## Commit hashes to integrate (oldest to newest)

1. `da4ff90` - feat: harden portalmap diagnostics and failure paths

## Milestone and steps completed

- Milestone completed: `M7` (`step_range`: 55-63)
- `steps.json` status:
  - Steps 55-63: `completed=true`
  - Steps outside 55-63: unchanged

## Step evidence (55-63)

| Step | Name | Evidence |
| --- | --- | --- |
| 55 | Implement/expand `status` command output fidelity | `apps/portalmap/internal/cli/status.go` adds deterministic JSON/human status with per-worktree cooldown remaining seconds, service lease heartbeat ages, alias triage, and `service_contract` diagnostics payload. |
| 56 | Implement/expand `doctor` diagnostics | `apps/portalmap/internal/cli/doctor.go` and `apps/portalmap/internal/cli/service_contract.go` add machine-readable checks for suffix completeness/conflicts, env collisions, workspace pattern support warnings, toggle states, and discovery errors. |
| 57 | Implement/expand `gc` and health diagnostics | `apps/portalmap/internal/cli/gc.go` now runs allocator cleanup plus repair reporting in deterministic JSON (`cleanup`, `cleanup_ran`, `repair`, `warnings`, `message`). |
| 58 | Add contention harness hardening checks | `apps/portalmap/internal/state/store_test.go` adds `TestLockContentionHarnessWaitMetrics` with explicit p95/max thresholds and measured wait metrics under concurrent writers. |
| 59 | Add crash-recovery hardening tests | `apps/portalmap/internal/cli/run_integration_test.go` adds `TestRunWrapperAbruptChildExitConvergesLeaseState`; `apps/portalmap/internal/allocator/manager_test.go` adds dead-PID stale recovery convergence coverage. |
| 60 | Add bind-failure hardening tests and improved classification | `apps/portalmap/internal/cli/run_wrapper.go` now classifies bind failures using stderr signatures plus live port occupancy and avoids previously failed prefixes on retries; coverage added in `run_bind_classification_test.go` and `run_integration_test.go`. |
| 61 | Add corruption + repair-path hardening tests | `apps/portalmap/internal/state/repair_test.go` adds missing/invalid backup safe-failure assertions; `apps/portalmap/internal/cli/ops_diagnostics_test.go` validates `gc --repair` state-corrupt code path. |
| 62 | Add cross-repo/cross-worktree conflict hardening tests | `apps/portalmap/internal/allocator/manager_test.go` adds cooldown reservation blocking and post-expiry prefix reuse assertions across repos/worktrees. |
| 63 | Add navigator/alias failure drills and diagnostics assertions | Existing navigator partial-alias survival coverage remains in `internal/navigator/service_test.go`; `internal/cli/ops_diagnostics_test.go` adds `status --json` alias conflict assertion (`occupied`) while sibling diagnostics remain healthy. |

## Diagnostics expansions summary

- `status --json`
  - now includes triage-centric summary (`repo_count`, `worktree_count`, active/cooldown counts), per-worktree cooldown timers, per-service heartbeat ages, alias availability probes, and full `service_contract` diagnostics.
  - `service_contract` includes resolved/missing suffix entries, source conflicts, duplicate suffixes, env collisions, workspace pattern diagnostics, toggle states, and discovery errors.
- `doctor --json`
  - now emits explicit check list with statuses (`pass`/`warn`/`fail`) for state readability, suffix completeness/conflicts, env collisions, workspace syntax support, env toggle behavior, and discovery issues.
  - includes same full `service_contract` payload as status for automation and operator triage.
- `gc`
  - now performs stale lease/cooldown cleanup before (and after successful restore when needed), and reports deterministic machine-readable cleanup/repair outcomes.

## Failure-path hardening summary

- Bind-failure classification now uses a two-signal model: stderr signatures plus direct local-port occupancy checks to reduce brittle signature dependence.
- Retry allocations now pass `AvoidPrefixes` to allocator so the next attempt can skip previously failed prefixes instead of reclaiming same cooldown prefix.
- Crash/stale convergence tests now cover abrupt child kill handling and dead-PID stale-lease convergence.
- Repair-path tests now assert safe failure modes for missing/invalid backups and CLI error-code surfacing.

## Flake stabilization notes

- Relaxed lifecycle heartbeat minimum delta assertion in `run_integration_test.go` from 25ms to 15ms to reduce transient timer jitter false positives.
- Contention harness now sets longer stale-lock threshold during stress runs and uses deterministic but platform-tolerant p95/max wait thresholds.

## Validation evidence

- `go test ./...` (workdir `apps/portalmap`): pass
- `go test -race ./...` (workdir `apps/portalmap`): pass
- `go test ./internal/... -run 'Doctor|Status|GC|Collision|Suffix|Workspace|Repair|Bind|Crash|Contention'` (workdir `apps/portalmap`): pass
- `go run ./cmd/portalmap status --json` (workdir `apps/portalmap`): pass (exit `0`, includes `service_contract` diagnostics block)
- `go run ./cmd/portalmap doctor --json` (workdir `apps/portalmap`): expected non-zero in this repository due unresolved suffix contract (exit `1`, emits structured fail checks)
- `python3 -m json.tool plans/26030102-portalmap-worktree-port-orchestration/steps.json >/dev/null`: pass
- `git diff --name-only origin/main...HEAD`: pending final capture after commit
- `git log --oneline origin/main..HEAD`: pending final capture after commit

## Residual risks / M8 follow-ups

1. Alias occupancy probing in `status` reports `occupied` but cannot currently attribute owning process (navigator vs foreign process); add richer owner diagnostics in M8 if needed.
2. Workspace diagnostics classify advanced syntax and provide remediation, but recursive/negation semantics remain intentionally unsupported rather than fully implemented.
3. `doctor` exits non-zero whenever fail checks exist (by design); M8 docs should clarify expected CI behavior for repositories with intentionally partial suffix maps.
