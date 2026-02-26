# High-Level Plan: Multi-Tenant L4 Tunnel Foundation

## Objective

Build a secure, multi-tenant L4 TCP tunnel platform where:

- A remote server agent publishes selected ports (for example `3000`, `3100`, `3200`, `3300`).
- A local client agent is always on, binds matching localhost ports, and relays traffic to the remote host.
- Data connections open on demand when localhost traffic appears, with sub-2-second cold connect acceptable.
- Once opened, idle connections are kept warm for up to 15 minutes before teardown.
- One relay supports many users, networks, servers, and clients.
- Initial client platforms are macOS and iOS, with Linux support added if complexity stays low.

## Scope (Phase 1)

- TCP tunneling only (no UDP in the first version).
- Explicit and Convex-driven dynamic port forwarding within policy allowlists.
- Always-on client process with on-demand remote connection establishment.
- Idle connection reuse with a 15-minute inactivity timeout.
- CLI login via web flow, token storage, and server enrollment flow.
- Multi-tenant isolation with strict network-level ACLs.
- Basic observability (connection state, active mappings, errors).

## Out of Scope (Phase 1)

- Public unauthenticated ingress to relay data ports.
- HTTP-specific routing features (host/path routing).
- Advanced zero-downtime upgrades and global multi-region routing.
- Full mobile always-on background guarantees on iOS.
- Permanent always-open data channels between client and server.

## Target Architecture

1. Convex Control Plane
   - User auth, org/network membership, policies, node enrollment, active port state, and realtime updates.
2. Relay Server (always up)
   - Accepts authenticated agents and brokers on-demand stream routing.
3. Server Agent (remote)
   - Marks active ports in Convex and forwards accepted streams to local services.
4. Client Agent (local)
   - Stays running, syncs active ports from Convex, and opens streams only when local traffic arrives.
5. CLI + Web App
   - CLI device login flow through web app, then local credential persistence.

## Language and Runtime Decisions

- Relay server: Go (compiled service binary).
- Remote server agent CLI: Go (compiled CLI binary).
- Local client agent CLI: Go (compiled CLI binary).
- Control-plane client for agents: Go Convex client library (built separately, then integrated).
- iOS client: Swift (native app/client mode), implementing the same tunnel protocol.
- Web app: TypeScript (Next.js) for login, enrollment, and admin flows.
- Control data platform: Convex for tenancy, policy, node, active-port, session, and audit state.

### Build and Platform Targets

- Go binaries target `darwin/arm64`, `darwin/amd64`, `linux/arm64`, and `linux/amd64`.
- macOS is the first-class launch target for both client and remote server agent CLIs.
- iOS ships as a native Swift client mode with constrained background behavior.
- Linux support follows after macOS stability milestone, reusing the same Go codebase.

### Protocol Compatibility Rule

- Maintain one versioned tunnel protocol spec shared across Go, Swift, and TypeScript components.
- Any protocol change must include backward-compatibility notes and version gating.

### Convex Client Integration Rule

- Agent runtime depends on an internal `ControlBackend` interface, not directly on Convex calls.
- Develop and test relay/agent behavior against a mock `ControlBackend` before Convex client integration.
- Integrate Go Convex adapter once the external Go client reaches Rust-library feature parity.
- Pin Convex Go client versions and run contract/parity tests before upgrading.

## Monorepo Strategy

- Use a single monorepo for relay, agents, web app, protocol specs, and shared tooling.
- Keep one source of truth for protocol definitions, policy schemas, and test fixtures.
- Standardize CI, lint, build, and release workflows across all components.

### Suggested Repository Layout

- `apps/relay` - Go relay service.
- `apps/agent-cli` - Go CLI for local client and remote server agent modes.
- `apps/web` - Next.js web app for login, enrollment, and admin UX.
- `apps/ios-client` - Swift iOS client project.
- `packages/protocol` - versioned protocol definitions and compatibility docs.
- `packages/schemas` - shared auth/policy/network schema contracts.
- `packages/control-backend` - Go interfaces, mocks, and adapter boundaries for control-plane access.
- `packages/test-fixtures` - integration fixtures and deterministic tunnel test data.
- `infra/` - deployment manifests and environment config templates.
- `scripts/` - developer and CI helper scripts.

### External Dependency Workspace

- Build the Go Convex client in a separate sibling folder on this machine until it is stable.
- Track parity checklist against the Rust Convex library (queries, mutations, subscriptions, auth, errors).
- Integrate as a versioned dependency when parity and reliability gates pass.

### Monorepo Rules

- Every cross-component contract change must update `packages/protocol` (and related tests) in the same PR.
- Every control-plane contract change must update `packages/control-backend` mocks/tests in the same PR.
- Enforce CODEOWNERS/review gates for protocol and security-sensitive paths.
- Require CI matrix checks for Go, TypeScript, and iOS-touching changes where applicable.

## Major Systems and Execution Tracks

The build is split into four major systems, each with explicit test gates:

- Relay data plane (Go): authenticated stream brokering, routing, lifecycle, limits, and observability.
- Agent runtime (Go CLI): client and server modes, localhost binding, on-demand connect, warm idle, and discovery.
- Convex control plane + Go Convex client: tenancy/policy/auth state, realtime updates, and adapter integration.
- User surfaces and platform delivery: web admin UX, iOS client mode, packaging, and rollout operations.

Detailed sequencing is tracked in `plans/26022501-l4-tunnel-multi-tenant-foundation/steps.json` with fine-grained implementation and verification steps, including unit, integration, e2e, performance, and security tests throughout delivery.

## Milestones and Parallel Assignment

Use milestone buckets to split work across multiple agents safely.

- `M1 Foundation and repo setup` - steps `1-12` - depends on: none.
- `M2 Contracts and mock backend` - steps `13-24` - depends on: `M1`.
- `M3 Relay data plane` - steps `25-38` - depends on: `M2`.
- `M4 Agent runtime` - steps `39-56` - depends on: `M2`.
- `M5 Convex and Go client integration` - steps `57-66` - depends on: `M2`.
- `M6 Security hardening` - steps `67-68` - depends on: `M3`, `M4`, `M5`.
- `M7 Surfaces and platform delivery` - steps `69-77` - depends on: `M4`, `M5`.
- `M8 Performance, ops, and rollout` - steps `78-82` - depends on: `M6`, `M7`.

Recommended parallel agent tracks:

- Foundation/Infra agent: `M1`, `M2`.
- Relay Data Plane agent: `M3`.
- Agent Runtime agent: `M4`.
- Control Plane agent: `M5`.
- Security hardening shared pass: `M6` with Relay/Runtime/Control collaboration.
- Surfaces/Platform agent: `M7`.
- Perf/Ops agent: `M8`.

## Learning Log Workflow

- Shared cross-track learnings: `plans/26022501-l4-tunnel-multi-tenant-foundation/learnings.md`.
- Per-track local learnings: `plans/26022501-l4-tunnel-multi-tenant-foundation/agents/*/learnings.md`.
- Collaboration guide: `plans/26022501-l4-tunnel-multi-tenant-foundation/agents/README.md`.
- Rule: if a learning affects another track or a shared contract, copy a summarized entry into the shared log.

## Connection State Machine

Client connection lifecycle is tracked per target mapping key:
`(org_id, network_id, server_node_id, remote_port)`.

- `DISCONNECTED`
  - No warm tunnel path exists for this mapping.
- `CONNECTING`
  - Client is opening an authenticated path via relay after local demand.
- `ACTIVE`
  - One or more local streams are currently flowing through the tunnel.
- `WARM_IDLE`
  - No active streams, but connection context remains warm; idle timer is running.
- `DRAINING`
  - Mapping is being removed (policy/Convex change/shutdown); no new streams accepted.
- `ERROR_BACKOFF`
  - Recent connect/open failure; retries follow bounded exponential backoff.

### State Transitions

- `DISCONNECTED -> CONNECTING`
  - Trigger: first local connection arrives on bound localhost port.
- `CONNECTING -> ACTIVE`
  - Trigger: relay/server path established and first stream opens successfully.
- `CONNECTING -> ERROR_BACKOFF`
  - Trigger: auth, route lookup, or connect/open failure.
- `ERROR_BACKOFF -> CONNECTING`
  - Trigger: backoff window expires and demand still exists.
- `ACTIVE -> WARM_IDLE`
  - Trigger: active stream count reaches zero.
- `WARM_IDLE -> ACTIVE`
  - Trigger: new local stream arrives before idle timeout.
- `WARM_IDLE -> DISCONNECTED`
  - Trigger: 15 minutes of inactivity (default `idle_timeout=15m`).
- `ACTIVE/WARM_IDLE -> DRAINING`
  - Trigger: mapping disabled in Convex, policy revoke, credential revoke, or client shutdown.
- `DRAINING -> DISCONNECTED`
  - Trigger: all streams close or drain deadline is reached.

### Runtime Rules

- First-use connect budget target is under 2 seconds in normal conditions.
- While `CONNECTING`, new local streams may wait briefly for path readiness; timeout is bounded.
- While `WARM_IDLE`, keep minimal lease/health updates so route stays reusable.
- Convex active-port sync changes are authoritative; deactivated mappings transition to `DRAINING` quickly.
- Retry strategy must cap max backoff to keep interactive localhost use responsive.

## Platform Plan

- macOS: primary first-class client and server agent target.
- iOS: initial client mode for app-driven connections and user-authenticated sessions.
- Linux: add parity after macOS path is stable, reusing the same Go networking core and protocol contracts.

## Security Baseline

- Authenticated control and data channels (mTLS or equivalent strong identity).
- Default-deny ACL policy at org/network/node/port levels.
- Local bind default `127.0.0.1` only.
- Short-lived access tokens, revocable refresh/session credentials.
- Audit events for login, enroll, publish, connect, and deny actions.

## Delivery Phases

### Phase A: Foundations

- Lock protocol envelope (`ACTIVE_PORT_UPDATE`, `OPEN_STREAM`, `DATA`, `CLOSE`, `LEASE_RENEW`).
- Define tenancy and policy model in Convex.
- Build minimal auth flow (CLI device login + token exchange).
- Define idle timeout policy default (`15m`) and per-network override rules.
- Define `ControlBackend` interface and mock implementation for early agent development.

### Phase B: MVP Data Path

- Implement single relay instance with authenticated on-demand stream brokering.
- Implement server agent active-port registration through `ControlBackend`.
- Implement client agent localhost port binding from control-plane-synced active mappings.
- Implement lazy stream open path on first local connection.
- Add idle connection pool/lease logic with 15-minute inactivity timeout.
- Validate multi-port mapping (`3000/3100/3200/3300`) end-to-end.

### Phase C: Convex Go Client Integration

- Complete external Go Convex client parity vs Rust library behavior.
- Add Go Convex adapter implementing `ControlBackend` in monorepo.
- Validate auth/session, query/mutation, and realtime subscription behavior end-to-end.
- Run contract/parity tests and lock initial dependency version.

### Phase D: Reliability + Dynamic Ports

- Add lease expiry, reconnect logic, and stale route cleanup for active port state.
- Add dynamic remote port discovery on server with allowlist filtering and debounce.
- Add conflict handling when local port is already occupied.
- Tune cold-start connect path to keep first connection latency under target.
- Tune idle teardown and reuse behavior to avoid reconnect churn for bursty local traffic.

### Phase E: Multi-Tenant Hardening

- Enforce per-network ACL authorization on every stream open.
- Add rate limits, concurrent stream caps, and abuse protections.
- Add observability dashboards and structured audit logs.

### Phase F: Platform Expansion

- macOS packaging and startup management.
- iOS client integration constraints and UX path.
- Linux client/server packaging and smoke tests.

## Exit Criteria for Phase 1

- Multiple users can concurrently run isolated networks on one relay.
- A user can map `localhost:3000` to their remote `:3000` and similarly for additional ports.
- Client remains running, updates local port bindings from Convex active-port state, and survives reconnects.
- First local connect can establish remote path on demand in under 2 seconds in normal conditions.
- Repeated local traffic within 15 minutes reuses warm connection state without frequent reconnects.
- Unauthorized cross-network access attempts are denied and logged.
- Go Convex client integration passes parity and reliability gates before production rollout.
- macOS path is production-ready; iOS is functional for defined session model.

## Key Risks

- iOS background networking limits may constrain always-on behavior.
- Dynamic port auto-publish can expose sensitive services if policy is weak.
- On-demand connect may add perceptible cold-start latency if routing/auth path is slow.
- Relay memory and backpressure handling can become bottlenecks under load.
- Go Convex client parity gaps may delay control-plane integration.
- Token handling and enrollment flow must be resistant to replay and theft.
