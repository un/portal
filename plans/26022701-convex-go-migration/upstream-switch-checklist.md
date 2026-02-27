# Upstream Switch Checklist

Use this checklist when the Convex Go upstream module is finalized and publish-ready.

## Preconditions

- Upstream module path/version is stable and reachable by CI.
- Fork-only fixes from current pin are either merged upstream or intentionally dropped.

## Code/module changes

1. In `packages/control-backend/go.mod`, update the `replace github.com/get-convex/convex-go => ...` target from fork to upstream (or remove replace if upstream path/version fully matches).
2. Keep import paths unchanged (`github.com/get-convex/convex-go/convex`) unless upstream path changes require a mechanical import rewrite.
3. Re-run `go test ./...` in:
   - `packages/control-backend`
   - `apps/relay`
   - `apps/agent-cli`
4. Re-run CI-equivalent build checks (`go build ./...` for affected modules).
5. Update `plans/26022701-convex-go-migration/dependency-wiring.md` with final upstream pin.

## Acceptance

- No fork-specific replace assumptions remain.
- Migration tests (adapter/unit/contract/e2e/resilience) are still green.
- Dependency wiring docs reflect the upstream final state.
