# System Boundaries (M1 Step 2)

This document defines non-overlapping responsibilities and interface ownership across the four primary systems.

## 1) Relay (Go)

### Responsibilities

- Authenticate and maintain agent sessions.
- Resolve mapping routes by canonical key `(org_id, network_id, server_node_id, remote_port)`.
- Broker and forward TCP streams between client and server agents.
- Enforce per-identity safety limits and isolation checks at stream-open time.
- Emit operational telemetry (open, close, errors, latency).

### Owned interfaces

- Data-plane tunnel protocol server implementation.
- Session and stream lifecycle semantics (open, data, close, drain).
- Route resolution and authorization enforcement call sites into `ControlBackend`.

### Explicit non-responsibilities

- Does not persist control state directly.
- Does not implement UI, enrollment UX, or policy authoring.

## 2) Agent Runtime (Go CLI)

### Responsibilities

- Run client mode (localhost bind + on-demand connect) and server mode (publish and forward).
- Keep local runtime state in sync with control updates via `ControlBackend`.
- Manage mapping connection lifecycle (`DISCONNECTED` -> `CONNECTING` -> `ACTIVE` -> `WARM_IDLE` -> `DRAINING`/`ERROR_BACKOFF`).
- Discover/publish eligible remote ports (server mode) and apply local bind policy (client mode).

### Owned interfaces

- Runtime state machine and port bind manager.
- CLI command surface for login/enroll/run/status.
- `ControlBackend` consumer behavior and retry/backoff handling.

### Explicit non-responsibilities

- Does not define canonical control schemas.
- Does not directly depend on Convex SDK from runtime core packages.

## 3) Control Plane + Go Client (Convex + adapter)

### Responsibilities

- Source of truth for tenancy, membership, policy, mapping, leases, and audit events.
- Provide query/mutation/subscription semantics used by runtime and relay via backend interfaces.
- Enforce auth and org/network isolation for all control-plane operations.
- Supply deterministic contract behavior through mock and Convex adapters.

### Owned interfaces

- `packages/control-backend` contracts, typed errors, and adapter boundaries.
- Convex schema + function contracts.
- Go client adapter that implements `ControlBackend` without leaking Convex details upward.

### Explicit non-responsibilities

- Does not own transport forwarding loops.
- Does not own operator UX presentation details.

## 4) Delivery Surfaces (Web + iOS)

### Responsibilities

- Web: login/onboarding/policy/monitoring workflows for operators.
- iOS: client-mode session UX within platform lifecycle constraints.
- Present status, diagnostics, and user actions mapped to control-plane APIs.

### Owned interfaces

- UI routes, view models, and platform-specific auth/session UX.
- Surface-level API contracts to control plane (no direct relay internals).

### Explicit non-responsibilities

- Does not own backend policy enforcement logic.
- Does not own tunnel protocol evolution.

## Cross-System Dependencies

- Relay depends on tunnel protocol and `ControlBackend` interfaces.
- Agent runtime depends on tunnel protocol and `ControlBackend` interfaces.
- Control plane depends on protocol/control contract versioning for compatibility gates.
- Delivery surfaces depend on control-plane contracts and auth flows.

## Interface Ownership Matrix

- `packages/protocol/*`: Foundation/Infra (with Relay + Runtime review).
- `packages/control-backend/*`: Foundation/Infra (with Control Plane + Runtime review).
- `apps/relay/*`: Relay Data Plane track.
- `apps/agent-cli/*`: Agent Runtime track.
- `apps/web/*`, `apps/ios-client/*`: Surfaces/Platform track.

## Conflict Resolution Rule

- If an interface change affects more than one boundary, the PR must include corresponding contract updates and at least one downstream compatibility test in the same change set.
