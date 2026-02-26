# Control Backend Package

Backend-agnostic Go contracts and mock implementations for runtime/control integration.

## Current Scaffold

- `interfaces.go`: shared `ControlBackend` interface and core value types.
- `contracts.md`: method-level semantics and expected behavior.
- `errors.go`: typed backend error codes and retry categories.
- `error-model.md`: error mapping and retry policy reference.
- `connection_state.go`: shared transition validation for connection lifecycle states.
- `example_usage_test.go`: compile-checked usage example for runtime integration.
- `mock/`: deterministic in-memory storage foundation for mock adapter development.
- `contract/`: reusable backend adapter contract test suite.

## Example

```go
var backend controlbackend.ControlBackend

identity, err := backend.ValidateSession(ctx, token)
if err != nil {
    return err
}

route, err := backend.GetRoute(ctx, controlbackend.RouteKey{
    OrgID:        identity.OrgID,
    NetworkID:    "net_01",
    ServerNodeID: "node_01",
    RemotePort:   3000,
})
```
