# Dependency Wiring Decision

## Selected mode

Use the import path expected by the Convex client API:

- Runtime imports: `github.com/get-convex/convex-go/convex`

Wire it to the fork for reproducibility during migration:

- `replace github.com/get-convex/convex-go => github.com/un/convex-go v0.0.0-20260227041341-96a246cb482f`

## Why this mode

- The fork currently publishes a module whose `go.mod` path remains `github.com/get-convex/convex-go`.
- Importing by canonical package path avoids churn in call sites.
- `replace` keeps local and CI builds pinned to a single tested fork revision.

## Reproducibility contract

- Pin exact pseudo-version in `packages/control-backend/go.mod`.
- Keep replace directive in module until upstream publication switch is complete.
- Document the exact replacement in migration plan docs and learnings.
