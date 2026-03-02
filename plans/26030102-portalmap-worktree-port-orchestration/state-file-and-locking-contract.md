# State File and Locking Contract

## Goals

- Support concurrent readers and single writer across all repos/worktrees.
- Prevent torn or partial writes.
- Recover safely from crashes.
- Keep implementation file-based and portable.

## State File Location

Recommended default path:

- `${XDG_STATE_HOME:-~/.local/state}/portalmap/portalmap.state.json`

Adjacent files:

- lock file: `portalmap.state.lock`
- temp write file: `portalmap.state.tmp`

## State Schema (v1)

```json
{
  "schema_version": 1,
  "updated_at": "2026-03-01T00:00:00.000Z",
  "repos": {
    "repo_abc": {
      "repo_id": "repo_abc",
      "git_common_dir": "/path/to/repo/.git",
      "package_name": "portal-monorepo",
      "worktrees": {
        "wt_123": {
          "worktree_id": "wt_123",
          "path": "/path/to/worktree",
          "branch": "feature/x",
          "prefix": 31,
          "status": "active",
          "hold_until": null,
          "updated_at": "2026-03-01T00:00:00.000Z"
        }
      },
      "services": {
        "svc_1": {
          "service_key": "wt_123|@portal/web",
          "worktree_id": "wt_123",
          "package_name": "@portal/web",
          "suffix": 0,
          "port": 3100,
          "pid": 12345,
          "pid_start_hint": "2026-03-01T00:00:00.000Z",
          "lease_status": "active",
          "last_heartbeat_at": "2026-03-01T00:00:10.000Z",
          "lease_expires_at": "2026-03-01T00:00:40.000Z"
        }
      }
    }
  }
}
```

## Locking Protocol

- Writer lock acquisition uses exclusive create (`O_EXCL`) of lock file.
- Lock content includes:
  - locker pid
  - host
  - command
  - started_at
- If lock exists:
  - read metadata
  - if pid dead or lock older than stale threshold, steal lock with warning
  - else retry with backoff until timeout

## Write Protocol

1. Acquire lock.
2. Read current state file (or initialize if absent).
3. Validate JSON schema.
4. Apply mutation.
5. Serialize with deterministic key order and spacing.
6. Write to temp file.
7. `fsync` temp file.
8. Atomic rename temp -> state file.
9. `fsync` state directory.
10. Release lock.

## Read Protocol

- Read state file without lock.
- If parse fails once, retry shortly in case reader hit rename edge.
- If still failing, report `STATE_CORRUPT` and surface recovery command.

## Cleanup Rules

- On any writer mutation pass:
  - expire stale service leases
  - transition empty worktree from active -> cooldown with `hold_until = now + 5m`
  - transition cooldown -> free when `hold_until < now`
  - prune long-dead worktrees and services

## Corruption Recovery

- Keep rolling backup copy (`portalmap.state.backup.json`) on successful writes.
- `portalmap gc --repair` may restore from backup if current file is invalid.
- Recovery action must never silently discard newer valid state.
