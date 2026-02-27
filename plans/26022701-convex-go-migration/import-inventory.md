# Legacy Import Inventory

Import target: `github.com/portal/convex-go-client`

## Runtime code

- `packages/control-backend/convex/adapter.go`
- `packages/control-backend/convex/transport.go`
- `packages/control-backend/convex/transport_helpers.go`

## Test-only code

- `packages/control-backend/convex/adapter_test.go`
- `packages/control-backend/convex/contract_test.go`
- `packages/control-backend/convex/e2e_test.go`
- `packages/control-backend/convex/realtime_resilience_test.go`

## Module wiring

- `packages/control-backend/go.mod` (`require` + `replace`)
- `external/convex-go-client/go.mod` (legacy module root)

All runtime/test import locations are now enumerated for removal during migration.
