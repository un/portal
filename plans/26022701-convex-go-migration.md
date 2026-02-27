# Plan: Convex Go Migration (Direct Refactor)

## Objective

Migrate the control-plane integration from the local legacy client (`external/convex-go-client`) to the new Convex Go package (`github.com/un/convex-go`) with a direct refactor approach.

Because this project is pre-release and unused in production, we will optimize for clean architecture over backward compatibility and remove obsolete code aggressively.

## Working Decisions

- Use a direct migration, not a compatibility bridge.
- Remove legacy client code and transport shims once replacement is in place.
- Refactor contracts and adapter layers if needed for better alignment with real Convex runtime semantics.
- Keep deterministic contract behavior where it adds value, but rewrite tests that only validated old transport internals.
- Depend on your fork during migration; support upstream switch later when published.

## Scope

- `packages/control-backend/convex` architecture and tests.
- Module wiring in `packages/control-backend/go.mod` and workspace-level Go dependency behavior.
- Realtime event pipeline and cursor/replay semantics.
- CI test coverage for adapter + contract + resilience paths.

## Out of Scope

- Web or iOS product behavior changes unrelated to control-plane access.
- Packaging/release pipeline changes beyond what is required for new Go dependencies.

## Migration Strategy

1. Lock desired behavior in explicit tests at the `ControlBackend` boundary.
2. Replace dependency wiring to point at your Convex Go fork.
3. Rewrite adapter implementation around real Convex Go APIs.
4. Rewrite realtime flow to preserve ordered replay semantics.
5. Delete legacy module and stale tests.
6. Re-run and stabilize all Go checks and smoke gates.

## Deliverables

- New migration step plan in `plans/26022701-convex-go-migration/steps.json`.
- Learning log for this migration in `plans/26022701-convex-go-migration/learnings.md`.
- Code changes (in later execution) that remove `external/convex-go-client` and replace adapter implementation.

## Exit Criteria

- No references remain to `github.com/portal/convex-go-client`.
- Convex adapter passes contract, e2e, and resilience tests.
- Go CI remains green with the new dependency wiring.
- Legacy external client folder is removed or explicitly archived with zero runtime dependency.
