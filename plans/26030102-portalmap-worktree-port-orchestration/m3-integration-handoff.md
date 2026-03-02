# M3 Integration Handoff - Portalmap Worktree Port Orchestration

Date: 2026-03-02
Branch: `opencode/jolly-wolf`

## Commit hashes to integrate

1. `21a39c9` - feat: lock allocator prefix pool contract
2. `5203dae` - feat: add lease cleanup and cooldown expiry pass
3. `a09826d` - feat: reuse active worktree prefix on lease start
4. `a8c5434` - feat: reclaim cooldown prefix for same worktree
5. `a3e6450` - feat: allocate smallest free prefix with typed exhaustion
6. `a57037a` - feat: upsert lease identity and startup metadata
7. `53d3ed5` - feat: add lease heartbeat updates and stale pid checks
8. `e43ea90` - feat: transition worktree to cooldown on lease stop
9. `189191a` - test: add deterministic allocator lease invariants

## Milestone and steps completed

- Milestone completed: `M3` (`step_range`: 19-27)
- `steps.json` status updated:
  - Steps 19-27: `completed=true`
  - Steps 1-18 and 28-72: unchanged from prior state

Completed steps:

| Step | Name | Evidence |
| --- | --- | --- |
| 19 | Define prefix pool contract | Prefix/cooldown/heartbeat constants and reserved alias band are locked in `apps/portalmap/internal/allocator/contracts.go`. |
| 20 | Implement cleanup transitions | Cleanup pass expires stale leases, expires cooldowns, and preserves active leases in `apps/portalmap/internal/allocator/manager.go` (`cleanupSnapshot`, `leaseIsStale`). |
| 21 | Implement active-prefix reuse | `StartLease` reuses existing active worktree prefix via `choosePrefixForStart` active branch in `apps/portalmap/internal/allocator/manager.go`. |
| 22 | Implement cooldown reclaim | `choosePrefixForStart` returns `cooldown_reclaim` when same worktree hold window is still active in `apps/portalmap/internal/allocator/manager.go`. |
| 23 | Implement next-available allocator | Smallest free prefix selection, global active/cooldown blocking, stable `PREFIX_POOL_EXHAUSTED`, and typed invariant errors are implemented in `apps/portalmap/internal/allocator/manager.go` + `apps/portalmap/internal/allocator/errors.go`. |
| 24 | Implement lease creation | `StartLease` upserts service lease identity/metadata (repo/worktree/service, suffix, port, pid hints, heartbeat fields) in `apps/portalmap/internal/allocator/manager.go`. |
| 25 | Implement heartbeat updates | `Heartbeat` updates lease timestamps and stale detection includes heartbeat expiry + PID liveness checks in `apps/portalmap/internal/allocator/manager.go`. |
| 26 | Implement cooldown transition | `StopLease` transitions worktree to cooldown with `hold_until = now + 5m` when last active service ends in `apps/portalmap/internal/allocator/manager.go`. |
| 27 | Add allocator invariant tests | Deterministic coverage for uniqueness, reuse/reclaim/expiry, exhaustion, stale cleanup, and heartbeat behavior added in `apps/portalmap/internal/allocator/manager_test.go`. |

## Allocator algorithm summary

1. Acquire state lock via existing `state.Store.Mutate` API.
2. Run cleanup transition pass:
   - expire stale active leases (`lease_expires_at`/heartbeat/PID liveness)
   - transition empty active worktrees to cooldown (`now + 5m`)
   - expire cooldown worktrees to free (`prefix=0`)
3. Prefix selection for `StartLease`:
   - reuse active prefix for same worktree
   - else reclaim cooldown prefix for same worktree if hold still valid
   - else allocate smallest free prefix in `31..99` not blocked by global active/cooldown holders
4. If no candidate exists, return typed `PREFIX_POOL_EXHAUSTED`.
5. Upsert lease with deterministic `service_key`, suffix, derived port (`prefix*100 + suffix`), pid metadata, and heartbeat expiry fields.

## Allocator lifecycle summary

- Prefix pool contract: `apps/portalmap/internal/allocator/contracts.go` fixes alias reserve at `30xx` and allocatable range to `31..99` with `5m` cooldown and `10s/30s` heartbeat-expiry contract values.
- Cleanup transitions: `apps/portalmap/internal/allocator/manager.go` runs `cleanupSnapshot` before allocation/heartbeat/stop mutations, expiring stale leases and expired cooldown reservations while keeping active leases untouched.
- Active-prefix reuse: `choosePrefixForStart` reuses an active worktree prefix for additional services in same worktree.
- Cooldown reclaim and expiry: same worktree reclaims held prefix when `hold_until > now`; expired cooldown transitions to `free` and releases prefix (`prefix=0`).
- Next-available allocation: allocator selects smallest globally free prefix in `31..99` not blocked by active or valid cooldown holders.
- Exhaustion handling: typed `PREFIX_POOL_EXHAUSTED` is returned from allocator when no candidate remains.

## Lease lifecycle summary

- Creation/upsert: `StartLease` writes or updates lease entries with repo/worktree/service identity, suffix, derived port, pid, and timestamps.
- Heartbeat: `Heartbeat` refreshes `last_heartbeat_at` and `lease_expires_at` and keeps worktree status active.
- Stale detection: stale when `lease_expires_at <= now`, heartbeat age exceeds `30s`, or PID liveness check fails.
- Cooldown transition on last-service stop: `StopLease` marks lease inactive and sets worktree `hold_until = now + 5m` when no active leases remain for that worktree.

## Invariant tests and outcomes

- Coverage file: `apps/portalmap/internal/allocator/manager_test.go`.
- Covered invariants:
  - global uniqueness across repos/worktrees (`TestGlobalPrefixUniquenessAcrossRepos`)
  - active-prefix reuse (`TestActiveWorktreeReusesPrefixForAdditionalServices`)
  - cooldown reclaim and post-expiry reuse (`TestCooldownReclaimAndExpiry`)
  - deterministic exhaustion code (`TestPrefixPoolExhaustionReturnsStableCode`)
  - stale cleanup correctness with cooldown transition (`TestStaleLeaseCleanupTransitionsToCooldown`)
  - heartbeat extension before expiry (`TestHeartbeatExtendsLeaseBeforeExpiry`)
- Outcomes: all pass under `go test ./...`, `go test -race ./...`, and targeted `go test ./internal/... -run 'Alloc|Lease|Cooldown|Exhaust'`.

## Path-scope compliance

- Compliance status: PASS.
- `git diff --name-only origin/main...HEAD` includes only allowed paths:
  - `apps/portalmap/internal/allocator/*`
  - `plans/26030102-portalmap-worktree-port-orchestration/*`

## Integrator residual risks addressed

1. Allocator/lease lifecycle pending
   - Addressed by concrete allocator manager (`StartLease`, `Heartbeat`, `StopLease`) with active reuse, cooldown reclaim/expiry, global next-available selection, and stable exhaustion error.
2. Repair remains snapshot-level
   - Preserved; no changes were made to repair strategy (`apps/portalmap/internal/state/repair.go`) and M2 behavior is unchanged.
3. status/gc scaffold-level
   - State is now populated with allocator-managed worktree/service lease transitions, making status snapshots and tests observably reflect allocator behavior even before M4 UX expansion.

## Remaining risks for M4

- Run wrapper is not yet wired to call allocator lifecycle APIs end-to-end (startup mutation, periodic heartbeat loop, shutdown stop mutation).
- CLI error mapping for allocator invariant failures is not surfaced yet in `internal/cli/run.go`.
- GC/status command UX still lacks dedicated allocator-focused summaries; state is present but presentation remains scaffold-level.
