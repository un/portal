# Allocation, Lease, and Cooldown Algorithms

## Prefix Allocation Goals

- Deterministic for same worktree restarts during cooldown window.
- Globally unique across all repos while active or cooling down.
- Fair next-available selection when no reclaim candidate exists.

## Prefix Candidate Set

- Prefix range: `31..99` (configurable later).
- Prefix is unavailable if any worktree in any repo has status:
  - `active`
  - `cooldown` and `hold_until > now`

## Allocation Algorithm (v1)

1. Cleanup stale leases and expired cooldowns.
2. If current worktree already active, reuse existing prefix.
3. Else if current worktree has cooldown prefix not expired, reclaim same prefix.
4. Else choose smallest available prefix from candidate set.
5. If no prefixes available, return `PREFIX_POOL_EXHAUSTED`.

## Service Port Derivation

- `port = prefix * 100 + suffix`
- suffix is always two digits for display (`00..99`), integer for calculations.

## Lease Contract

- Lease is active while child process is alive and heartbeating.
- Heartbeat interval: `10s`.
- Lease expiry threshold: `30s` after last heartbeat.
- Required lease fields:
  - repo/worktree/service identity
  - suffix and derived port
  - pid and startup hint
  - heartbeat timestamps

## Cooldown Contract

- Trigger: last active service in a worktree exits or expires.
- Transition:
  - set worktree status to `cooldown`
  - set `hold_until = now + 5m`
- Reclaim rule:
  - only same worktree id may reclaim while cooling down
- Expiry:
  - after `hold_until`, worktree status becomes `free` and prefix released

## Stale Lease Cleanup

- Consider a lease stale when:
  - process pid no longer exists, or
  - heartbeat is older than lease expiry threshold
- Cleanup actions:
  - mark lease inactive
  - if no active leases remain for worktree, transition to cooldown

## Bind Failure Retry Algorithm

State lock and allocator cannot prevent external processes from taking ports after release of lock.

Retry policy:

1. Launch child.
2. Detect quick bind failure by exit code or stderr signature.
3. Acquire lock, release current lease/prefix if no other active services in same worktree.
4. Allocate next free prefix.
5. Relaunch child with updated env.
6. Stop after bounded attempts (for example 3), then return `CHILD_BIND_FAILED`.

## Cross-Repo Guard

- Prefix availability is global, not repo-local.
- This prevents repo B from receiving `31xx` while repo A still owns it.

## Invariants

- One active worktree can own exactly one active prefix.
- One service lease points to exactly one prefix+suffix derived port.
- No two active leases can share the same numeric port.
- Cooldown can reserve a prefix only for the worktree that just released it.
