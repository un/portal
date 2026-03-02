# Local Learnings: allocator-leases

Track scope: prefix allocation, active lease lifecycle, stale cleanup, and cooldown behavior.
Code-write scope: only `apps/portalmap/**`, optional `packages/portalmap-npm/**`, and this plan folder.

Prepend new entries at the top.

## 2026-03-02 - Deterministic allocator tests need injected liveness and clock

- Context: M3 lease lifecycle tests must cover stale-expiry and cooldown reclaim without sleep-based flakes.
- Learning: wire allocator time and PID liveness through injected functions; keep stale cleanup trigger on regular writer mutations (`StartLease`, `Heartbeat`, `StopLease`) so tests advance clock deterministically.
- Action taken: implemented `Manager.Now` and `Manager.PIDAlive` injection in `apps/portalmap/internal/allocator/manager.go`, and built fixed-clock invariant coverage in `apps/portalmap/internal/allocator/manager_test.go`.
- Needs cross-track share: yes
- Follow-up: M4 run wrapper should call `Heartbeat` on `HeartbeatInterval` and `StopLease` on child exit to preserve cooldown semantics.

## YYYY-MM-DD - <short title>

- Context:
- Learning:
- Action taken:
- Needs cross-track share: yes/no
- Follow-up:
