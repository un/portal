# Plan: VPS Real-World Validation Environment

## Objective

Build a realistic development-stage validation environment using two VPS machines:

- Relay VPS: runs relay service and related control wiring.
- Remote VPS: runs remote-host workloads (four Next.js apps and database services).
- Local machine: runs client-side agent and operator test flows.

This plan is focused on proving real-world behavior before production rollout, while keeping deployment and debugging fast enough for iterative bug fixing.

## Why this approach

- Two VPS hosts provide realistic network behavior (latency, routing, firewall boundaries, TLS/mTLS behavior).
- Local client keeps operator workflows and logs accessible to development agents.
- Environment stays in "development mode" with scripted setup and controlled secrets.

## Target Topology

- Local machine
  - Runs client agent and validation scripts.
  - Stores collected logs/evidence artifacts.
- Relay VPS (`relay-vps`)
  - Runs relay service, metrics endpoint, audit/event logs.
  - Exposes only required public interfaces.
- Remote VPS (`remote-vps`)
  - Runs four Next.js apps on internal ports.
  - Runs database service (Postgres) and optional cache.
  - Exposes health endpoints only to trusted scope.

## Environment Principles

- Everything is scriptable and idempotent.
- All config is env-driven and versioned in templates.
- No manual-only setup steps for critical infrastructure.
- Every test run produces reproducible artifacts.
- Every bug includes repro steps, evidence, and fix verification.

## Deployment and Code Sync Strategy

- Primary: Git-driven deployment per host using pinned commit SHA.
- Secondary: Rsync hotfix path from local machine for rapid debugging.
- Each deploy writes a release manifest (commit, timestamp, host, config fingerprint).
- Rollback uses previous known-good manifest and restart script.

## Remote Workload Definition

- Monorepo scaffold on `remote-vps` with four Next.js instances:
  - `app-one` on `127.0.0.1:3001`
  - `app-two` on `127.0.0.1:3002`
  - `app-three` on `127.0.0.1:3003`
  - `app-four` on `127.0.0.1:3004`
- Database:
  - Postgres on `127.0.0.1:5432` with seeded data.
- Optional local reverse proxy only for remote-host ergonomics; tunnel tests should still validate direct per-port behavior.

## Relay Scope in this plan

- Full relay service deployment as managed service.
- Control-backend wiring and health validation.
- TLS and optional mTLS validation paths.
- Metrics and audit stream verification.

## What to Test

### Functional

- Tunnel open/forward/close for all four app ports.
- Tunnel access to Postgres with read/write operations.
- Policy allow/deny behavior and cross-tenant safety checks.
- Revocation handling and in-flight drain behavior.

### Reliability

- Relay restart recovery.
- Remote app restart recovery.
- Short network interruption recovery.
- Subscription replay and cursor continuity.

### Performance and Soak

- First-connect latency and warm-reuse behavior.
- Multi-port concurrent usage under load.
- Long-running session stability.

### Security and Operations

- Secret redaction in logs/diagnostics.
- TLS/mTLS failure and recovery paths.
- Alerting and runbook execution.
- Rollback drill from broken release to known-good release.

## Logging, Evidence, and Issue Workflow

- Every test run gets a run id and artifact folder.
- Artifacts include:
  - command transcript
  - relay logs
  - remote-host workload logs
  - local agent logs
  - metrics snapshots
  - pass/fail summary
- Bug tracking:
  - standardized issue template with repro, expected/actual, evidence links, and severity.
  - labels by area (`relay`, `runtime`, `web`, `db`, `network`, `ops`) and severity (`P0-P3`).
  - fixes must include failing test reproduction, patch, and proof of regression pass.

## Deliverables

- Infrastructure setup scripts and docs for both VPS hosts.
- Deployment and rollback scripts for relay and remote workloads.
- End-to-end validation suite and runbook.
- Observability dashboards, alerts, and incident playbooks.
- Bug triage and fix-loop operating model.
- Final go/no-go readiness packet with evidence.

## Exit Criteria

- Two VPS environment reproducibly provisioned by script.
- Four remote apps and database reachable through tunnel in stable runs.
- Policy/revoke/deny semantics verified in realistic network conditions.
- Observability and alerting actively support failure diagnosis.
- Bug process is operational, with at least one full detect->fix->verify cycle demonstrated.
- Rollback drill validated successfully.
