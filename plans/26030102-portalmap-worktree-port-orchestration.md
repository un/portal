# Plan: Portalmap Worktree Port Orchestration

## Objective

Design and implement a Go-based `portalmap` CLI that gives deterministic, worktree-safe local ports for monorepo development, and publish it to npm as `@un/portalmap` distribution.

The package must prevent accidental cross-worktree service wiring while remaining simple to adopt in app scripts.

Primary command UX:

- `portalmap -s 00 -- next dev`
- `portalmap --suffix 00 -- next dev`

## Problem Statement

In monorepos, developers often rely on fixed defaults (`3000`, `3001`, and so on). With git worktrees, this causes one of two recurring failures:

- Only one worktree can run cleanly at a time.
- Multiple worktrees run on random or manually patched ports, causing one app to accidentally call another worktree's backend.

We need deterministic, per-worktree prefixes with stable per-service suffixes.

## Locked Product Decisions

- CLI and package name:
  - npm package: `@un/portalmap`
  - binary command: `portalmap`
- Implementation language and packaging:
  - runtime and core logic are written in Go
  - npm package distributes and launches the Go binary
- Root config file name: `portalmap.config.json` in monorepo root.
- Per-app config is also allowed in app `package.json`.
- No database. Runtime registry is file-based JSON with lock-safe writes.
- Registry is machine-global (shared across repos and worktrees).
- Port bands:
  - `30xx`: navigator alias ports
  - `31xx+`: allocated worktree prefixes
- Suffix range is `00..99`.
- Prefix reuse policy:
  - when a worktree has no active services, keep prefix in cooldown for 5 minutes
  - if the same worktree restarts inside cooldown, reclaim exact same prefix
  - after cooldown expires, prefix returns to free pool
- Navigator behavior:
  - dynamic listeners only for active alias suffixes
  - always show chooser for a suffix (no auto-redirect shortcut)
  - preserve path and query when generating target links
  - hash preservation is not required
  - redirect-based flow, not reverse proxy
- Cross-repo safety:
  - if prefix `31` is active or cooling down for repo A, repo B cannot claim `31`
- Environment injection:
  - inject `PORT`, `PORTALMAP_PREFIX`, `PORTALMAP_SUFFIX`
  - inject derived sibling variables for known services (for example `PORT_PORTAL_API`)

## Scope

### In Scope

- New standalone Go module under `apps/portalmap`.
- Optional npm wrapper package used only for distribution and bin entrypoint.
- CLI runtime wrapper for dev commands.
- Global state and locking subsystem.
- Prefix allocator, service lease handling, stale cleanup, cooldown handling.
- Navigator web server on alias band.
- Config parsing and precedence rules.
- Env var injection contract for current and sibling services.
- Doctor/status tooling and adoption guidance.

### Out of Scope

- Runtime HTTP proxy mode.
- Non-localhost multi-user security model.
- Cloud synchronization of state across machines.
- IDE plugins.

## High-Level Architecture

- Go core:
  - compile `portalmap` as a standalone Go CLI
  - keep parser, allocator, state engine, navigator, and env injection in Go packages
- npm distribution:
  - package wraps Go binary for npm install and `portalmap` bin execution

- `portalmap run` path:
  - discover repo/worktree/service identity
  - resolve suffix by precedence
  - acquire state lock, allocate or reclaim prefix, register lease
  - release lock
  - launch child command with injected env
  - heartbeat lease until child exits
  - on exit, mark lease closed and transition worktree to cooldown if no active services
- `portalmap nav` path:
  - read active state snapshot
  - bind alias listeners only for active suffixes
  - on request, render chooser page with links to active targets for suffix
  - preserve incoming request path/query on each generated link

## Key Contracts

Detailed contracts are split into discussion files in this plan folder:

- `system-architecture.md`
- `cli-and-config-contract.md`
- `state-file-and-locking-contract.md`
- `allocation-lease-and-cooldown-algorithms.md`
- `navigator-alias-http-contract.md`
- `env-injection-contract.md`
- `failure-modes-and-recovery.md`
- `language-and-repo-boundaries.md`
- `implementation-phasing-and-ownership.md`
- `test-matrix-and-acceptance.md`

## Milestones

- `M1 Contract and architecture lock` - steps `1-9`
- `M2 Global state and lock engine` - steps `10-18`
- `M3 Allocation lease cooldown core` - steps `19-27`
- `M4 CLI runtime wrapper` - steps `28-36`
- `M5 Navigator alias service` - steps `37-45`
- `M6 Env injection and monorepo integration` - steps `46-54`
- `M7 Hardening and failure-path validation` - steps `55-63`
- `M8 Packaging docs release readiness` - steps `64-72`

## Parallel Agent Tracks

- `architecture-contracts`: `M1`
- `state-locking`: `M2`
- `allocator-leases`: `M3`
- `cli-runtime`: `M4`
- `navigator-http`: `M5`
- `env-integration`: `M6`
- `testing-release`: `M7`, `M8`

## Working Rules for Sub-Agents

- Before starting any step, read:
  - shared learnings: `plans/26030102-portalmap-worktree-port-orchestration/learnings.md`
  - local track learnings: `plans/26030102-portalmap-worktree-port-orchestration/agents/<track>/learnings.md`
- After finishing a step:
  - prepend local learnings to your track file
  - copy cross-track learnings to shared learnings
- Do not change locked product decisions without explicit owner sign-off.
- If a step discovers a contract gap, document it in a new discussion file and link it from shared learnings.
- Code language rule:
  - implement product runtime code in Go only
- Repository isolation rule:
  - do not modify existing product surfaces outside portalmap scope
  - allowed code paths are limited to new portalmap directories and this plan folder
  - if a tooling exception is needed (for example wiring a workspace entry), document and request explicit owner approval first

## Deliverables

- Publishable package source and npm metadata.
- Go CLI source code for all runtime features.
- npm distribution wrapper for Go binary packaging.
- Locked config and state contracts.
- Implemented `portalmap` CLI subcommands and runtime wrapper.
- Implemented dynamic navigator alias server.
- Deterministic tests covering race, crash, and restart flows.
- Operator and adoption docs for monorepo integration.

## Exit Criteria

- Two worktrees of the same repo can run concurrently without service cross-wiring.
- Restarting a worktree within 5 minutes preserves identical assigned ports.
- After cooldown expiry, released prefixes are reusable by other repos/worktrees.
- Navigator chooser reliably links suffix aliases to active targets with path/query preserved.
- File state remains consistent under concurrent launches and process crashes.
- Package can be installed and used as a standalone npm dependency.
