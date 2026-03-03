# portalmap operations runbook

This runbook covers day-2 operations for local state and diagnostics.

## Command quick reference

```sh
portalmap status
portalmap status --json
portalmap doctor
portalmap doctor --json
portalmap gc
portalmap gc --repair --dry-run
portalmap gc --repair
```

## `status`

Use for current topology visibility:

- repos/worktrees/services summary
- active vs cooldown worktrees
- alias availability per active suffix (`30xx` ports)
- service contract diagnostics payload (`service_contract` in JSON)

Operational usage:

- check whether a worktree stayed in cooldown before restart
- inspect active alias suffix list and target counts
- confirm expected service ports by suffix

## `doctor`

Use for deterministic preflight validation.

Important check IDs:

- `state_readable`
- `suffix_completeness`
- `suffix_conflicts`
- `env_collisions`
- `workspace_patterns`
- `env_payload_toggles`
- `diagnostics_discovery`

Exit behavior:

- exits `0` when overall status is `pass` or `warn`
- exits `1` when overall status is `fail`

Use `--json` for CI and automation.

## `gc` and repair basics

`portalmap gc` performs stale cleanup and repair diagnostics.

Recommended repair workflow:

1. Inspect without mutating:

   ```sh
   portalmap gc --repair --dry-run
   ```

2. If report shows valid backup and restore needed, execute restore:

   ```sh
   portalmap gc --repair
   ```

3. Re-check health:

   ```sh
   portalmap doctor --json
   portalmap status --json
   ```

## Common failure classes and remediation

### `STATE_CORRUPT`

- Meaning: state JSON is unreadable/invalid.
- Remediation:
  1. `portalmap gc --repair --dry-run`
  2. `portalmap gc --repair` when backup is valid
  3. rerun `doctor --json`

### `STATE_LOCK_TIMEOUT`

- Meaning: lock contention exceeded timeout.
- Remediation:
  1. retry command after short delay
  2. ensure no long-running/stuck process is repeatedly mutating state
  3. run `status --json` for current activity context

### `SUFFIX_UNRESOLVED`

- Meaning: no suffix could be resolved for current service.
- Remediation:
  1. pass `-s/--suffix`
  2. or set `package.json#portalmap.suffix`
  3. or set `portalmap.config.json#services.<package>.suffix`

### `SUFFIX_COLLISION`

- Meaning: duplicate suffixes or app/root mismatch.
- Remediation:
  1. ensure every service suffix is unique
  2. keep app and root suffix values consistent for same package
  3. verify with `doctor --json`

### `ENV_NAME_COLLISION`

- Meaning: normalized package names collide (`PORT_<TOKEN>` key clash).
- Remediation:
  1. rename colliding package names
  2. rerun `doctor --json` and check `service_contract.env_collisions`

### `CHILD_BIND_FAILED`

- Meaning: wrapped child process repeatedly failed to bind target port.
- Remediation:
  1. stop conflicting local process on assigned port
  2. rerun with default retry behavior (or remove `--no-retry`)
  3. inspect stderr for bind conflict traces

## Safe incident loop

```sh
portalmap status --json
portalmap doctor --json
portalmap gc --repair --dry-run
```

Escalate only after collecting the above outputs.
