# Control Plane Learnings

Track scope: Convex schema/functions, Go Convex client parity, adapter integration, and realtime sync behavior.

Prepend new entries at the top.

## 2026-02-26 - Centralized membership enforcement primitive

- Context: Step 58 introduced Convex-side auth and membership enforcement helpers.
- Learning: A single authorizer path that verifies both tenant match and membership avoids drift between query and mutation access checks.
- Action taken: Added `MembershipAuthorizer` and auth tests in `packages/control-backend/convex`.
- Needs cross-track share: yes
- Follow-up: Adapter/query paths should call this authorizer before all org-scoped operations.

## 2026-02-26 - Canonical Convex schema shape

- Context: Step 57 modeled control-plane entities and lookup indexes from scratch.
- Learning: A stable `by_mapping` index shape on policies, active ports, and leases keeps route lookups and replay logic aligned on `(org_id, network_id, server_node_id, remote_port)`.
- Action taken: Added schema model plus validation tests under `controlplane/convex/schema`.
- Needs cross-track share: yes
- Follow-up: Relay/runtime tracks should use the same mapping-key field order in lookups and event payloads.

## YYYY-MM-DD - <short title>

- Context:
- Learning:
- Action taken:
- Needs cross-track share: yes/no
- Follow-up:
