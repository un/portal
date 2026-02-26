# Scope and SLO Lock (M1-M2 Baseline)

## Status

- Locked for implementation as of 2026-02-26.
- Applies to milestones M1-M2 and downstream design decisions.

## In Scope

- L4 TCP tunneling only.
- On-demand remote connect from local client traffic.
- Warm idle reuse window of 15 minutes per mapping key.
- Multi-tenant isolation by canonical key `(org_id, network_id, server_node_id, remote_port)`.

## SLO Targets

### First-connect latency

- Objective: `p95 <= 2.0s` for initial client-to-server tunnel open under normal network conditions.
- Measurement: time from first localhost SYN accepted by client agent to first successful upstream data byte through relay.
- Budget assumptions: authenticated identity already available and relay is healthy.

### Reliability

- Objective: `>= 99.9%` successful stream-open attempts per 30-day window for authorized mappings.
- Failure definition: any open attempt that ends in timeout, auth failure, route failure, or internal error.
- Scope exclusions: user misconfiguration (disabled policy, invalid mapping), host-local port conflict, and upstream service not listening.

## Out of Scope Boundaries (Phase 1)

- UDP and non-TCP transport.
- Public unauthenticated ingress routing.
- HTTP host/path-aware routing.
- Permanent always-open data channels.
- Global multi-region relay failover and zero-downtime traffic migration.

## Guardrails

- New protocol or control-plane changes that affect SLO semantics must update this file in the same PR.
- Any exception to `p95 <= 2.0s` must include benchmark evidence and explicit follow-up action.
