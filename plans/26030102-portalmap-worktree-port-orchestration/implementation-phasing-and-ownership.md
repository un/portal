# Implementation Phasing and Ownership

## Phase Goals

This file translates milestones into concrete engineering slices and ownership expectations for parallel sub-agent work.

Global implementation constraints:

- Core runtime code must be written in Go.
- Product code changes are isolated to new portalmap surfaces only.
- Allowed code-write paths:
  - `apps/portalmap/**`
  - `packages/portalmap-npm/**` (distribution wrapper only)
  - `plans/26030102-portalmap-worktree-port-orchestration/**`
- Existing repo code outside those paths is read-only for this project unless explicit owner approval is recorded.

## Phase 1: Contract Lock (`M1`)

Owner track: `architecture-contracts`

Outputs:

- lock CLI surface
- lock config schema
- lock state schema and status enums
- lock environment naming rules

Gate:

- all contract docs reviewed and referenced from main plan

## Phase 2: State and Lock Foundation (`M2`)

Owner track: `state-locking`

Outputs:

- lock acquisition library
- deterministic state reader/writer
- schema validation and migration stub
- backup and repair command skeleton
- all outputs implemented as Go packages

Gate:

- concurrency tests pass for single-writer and multi-reader scenarios

## Phase 3: Allocator Core (`M3`)

Owner track: `allocator-leases`

Outputs:

- prefix allocator
- lease heartbeat updater
- stale cleanup and cooldown transitions
- reallocation APIs for bind failure retries

Gate:

- deterministic property tests for allocation invariants

## Phase 4: CLI Runtime (`M4`)

Owner track: `cli-runtime`

Outputs:

- run wrapper command
- identity and suffix resolution
- child launch, signal forwarding, exit code mirroring
- bind-failure retry logic
- all command and process lifecycle logic implemented in Go

Gate:

- wrapper works with at least one real framework command

## Phase 5: Navigator (`M5`)

Owner track: `navigator-http`

Outputs:

- dynamic alias listeners
- chooser page rendering
- state-driven target list updates

Gate:

- chooser flow validated for multiple worktrees same suffix

## Phase 6: Env Integration (`M6`)

Owner track: `env-integration`

Outputs:

- sibling env injection
- normalization and collision detection
- monorepo adoption guide and sample scripts

Gate:

- test repo proves frontend can discover backend sibling port deterministically

## Phase 7: Hardening (`M7`)

Owner track: `testing-release`

Outputs:

- failure-path and race tests
- stress tests for lock contention
- diagnostics quality checks

Gate:

- no state corruption under stress harness

## Phase 8: Release Readiness (`M8`)

Owner track: `testing-release`

Outputs:

- npm packaging readiness
- Go module release readiness
- API docs and migration docs
- release checklist and acceptance evidence

Gate:

- dry-run publish and smoke-install pass

## Cross-Track Handoffs

- `architecture-contracts` -> all tracks: locked schemas and error codes
- `state-locking` -> `allocator-leases`: atomic mutation API
- `allocator-leases` -> `cli-runtime`: allocation and retry interfaces
- `cli-runtime` -> `navigator-http`: state semantics for active targets
- `env-integration` -> `testing-release`: adoption fixtures and sample scripts

## No-Go Conditions

- any track diverges from locked schema without documented review
- cooldown reclaim behavior not deterministic for same worktree restart
- unresolved env collision strategy
