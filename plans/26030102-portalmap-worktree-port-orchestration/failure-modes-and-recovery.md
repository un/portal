# Failure Modes and Recovery

## Purpose

Document known failure classes, expected behavior, and recovery steps to keep implementation deterministic.

## Failure Class: Lock Contention

Symptoms:

- run command hangs or times out waiting for lock

Behavior:

- retry with bounded exponential backoff
- after timeout, return `STATE_LOCK_TIMEOUT`

Recovery:

- `portalmap gc --lock-info`
- if stale lock detected, safe lock steal with event logged

## Failure Class: State Corruption

Symptoms:

- state JSON parse fails

Behavior:

- retry read once
- if still invalid, return `STATE_CORRUPT`

Recovery:

- recover from latest valid backup
- emit corruption diagnostics to operator

## Failure Class: Prefix Exhaustion

Symptoms:

- no prefix available in configured range

Behavior:

- return `PREFIX_POOL_EXHAUSTED` with active and cooldown usage summary

Recovery:

- stop stale sessions
- run `portalmap gc`
- expand prefix range in future version if needed

## Failure Class: Bind Race / Port Taken

Symptoms:

- child fails immediately with EADDRINUSE

Behavior:

- bounded reallocation and relaunch attempts

Recovery:

- if retries exhausted, return `CHILD_BIND_FAILED`
- include attempted prefixes and conflicting port details

## Failure Class: Zombie Leases

Symptoms:

- services shown active but process is gone

Behavior:

- cleanup during writer pass or explicit `gc`

Recovery:

- mark lease stale and transition worktree to cooldown/free as needed

## Failure Class: Navigator Alias Port Occupied

Symptoms:

- cannot bind alias listener (for example another service on `3000`)

Behavior:

- continue running navigator for other aliases
- mark conflicted aliases unavailable in status output

Recovery:

- free occupied alias port or choose alternate alias strategy in future version

## Failure Class: Config Drift

Symptoms:

- per-app suffix conflicts with root mapping

Behavior:

- precedence rules apply, but report drift warning in doctor output

Recovery:

- unify mapping in root config or script flags

## Required Logging for Incident Triage

- lock acquire/release timestamps
- state mutation summaries
- lease transitions
- allocator decisions
- retry attempts and outcomes

## Required Regression Tests

- forced lock contention
- corrupted state restore
- bind race retries
- stale lease cleanup
- cooldown reclaim and expiry
