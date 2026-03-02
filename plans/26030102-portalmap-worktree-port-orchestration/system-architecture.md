# System Architecture

## Purpose

Define the end-to-end architecture for `@un/portalmap` so each implementation track can build in parallel without contract drift.

## Language and Repository Boundaries

- All runtime implementation code is written in Go.
- Go module target path: `apps/portalmap`.
- Optional npm distribution wrapper path: `packages/portalmap-npm`.
- For this initiative, existing non-portalmap product code is not modified.

## Component Map

- `cli/`:
  - parses args
  - resolves config and identity
  - orchestrates state updates and child process lifecycle
- `state/`:
  - reads and validates global state snapshot
  - lock-safe writes with atomic replace
  - stale cleanup helpers
- `allocator/`:
  - selects or reclaims prefix blocks
  - computes ports from prefix + suffix
  - enforces cross-repo uniqueness
- `navigator/`:
  - manages dynamic alias listeners on `30xx`
  - serves chooser pages and redirects
- `env/`:
  - builds env injection map for current and sibling services
  - normalizes package names to safe variable names

## Runtime Artifacts

- Root repo config: `portalmap.config.json`
- Optional app config: `package.json` under `portalmap`
- Global runtime state JSON: machine-global file path
- Global lock file: adjacent to runtime state file

## Identity Model

- `repoId`:
  - derived from canonical `git rev-parse --git-common-dir`
  - ensures sibling worktrees share one repository identity
- `worktreeId`:
  - derived from canonical realpath of worktree root
  - branch is metadata, not identity key
- `serviceId`:
  - package name from nearest `package.json`

## Port Model

- Alias band: `3000..3099`, one alias per suffix
- Prefix band: `31..99` where each prefix maps to `prefix * 100 + suffix`
- Example:
  - prefix `31`, suffix `00` -> `3100`
  - prefix `31`, suffix `17` -> `3117`

## Lifecycle: `portalmap run`

1. Parse args and split wrapper args from child command (`--` separator).
2. Resolve cwd package and monorepo root.
3. Resolve suffix via precedence rules.
4. Acquire global lock.
5. Load and validate state snapshot.
6. Run stale lock/lease cleanup transitions.
7. Reclaim cooldown prefix for same worktree if eligible; else allocate next free prefix.
8. Upsert lease entry for service with pid placeholder and startup timestamps.
9. Build sibling service port map for env injection.
10. Write state snapshot atomically and release lock.
11. Launch child with injected env.
12. Update lease with real child pid and start heartbeats.
13. On child exit, acquire lock, close lease, transition worktree to cooldown if needed, release lock.

## Lifecycle: `portalmap nav`

1. Start coordinator loop that watches state snapshots.
2. Build active suffix set from active leases.
3. Ensure listeners exist only for active suffix aliases.
4. For each request:
   - parse alias suffix from local port
   - query active targets for suffix
   - render chooser page with links preserving path/query

## Concurrency Guarantees

- Any state mutation occurs only while lock is held.
- Readers never read temporary files.
- Writes use `state.tmp` then atomic rename to `state.json`.
- Navigator and status commands use read-only snapshots.

## Security Boundaries

- Alias server binds only to `127.0.0.1` and `::1`.
- Redirect targets are restricted to localhost and known allocated ports.
- No shell interpolation of user-controlled strings when launching child processes.

## Future-Proofing Hooks

- Include `schema_version` in state and config.
- Include `features` flags in config for future optional behaviors.
- Keep navigator rendering isolated from allocator internals.
