# Go Convex Client Parity Checklist

Target: match the Rust Convex client behavior required by the tunnel control-plane integration.

- [x] Query APIs implemented (`ValidateSession`, `QueryMapping`, `ListMappingsByNetwork`, `QueryPolicy`, `ListActivePorts`)
- [x] Mutation APIs implemented (`UpsertActivePort`, `DeleteActivePort`, `RenewLease`, `PublishPolicyChange`, `PublishTokenRevocation`)
- [x] Realtime subscription API implemented (`Subscribe(scope, cursor)`)
- [x] Auth behavior covered (token propagated on all requests and validated in tests)
- [x] Error behavior covered (typed error mapping from transport failures)
