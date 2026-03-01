# Production Readiness Checklist (M8/S81)

Status: `READY WITH CANARY GUARDRAILS`

## Security

- [x] Cross-tenant deny behavior validated.
  - Evidence: relay tests (`TestOpenStreamHandlerAuditsCrossTenantDeny`, `TestOpenStreamHandlerAuditsPolicyBypassDeny`).
- [x] Revocation immediately denies new streams and transitions to drain.
  - Evidence: relay/runtime revocation tests and control-plane revocation tests in `packages/control-backend/convex`.
- [x] Policy deny reason codes remain explicit for operations.
  - Evidence: relay audit-deny tests and observability deny reason contract.
- [x] Threat model addendum covers auth, enrollment, diagnostics, and web API surfaces with residual risks.
  - Evidence: `infra/ops/readiness/threat-model-addendum.md`.

## Reliability and Performance

- [x] First-connect p95 remains under `2.0s` SLO budget.
  - Evidence: `scripts/perf-harness.sh` benchmark output.
- [x] Warm-idle reuse remains near-zero latency and avoids redial churn.
  - Evidence: `BenchmarkOnDemandWarmIdleReuseLatency` and warm lifecycle tests.
- [x] Throughput under load remains stable after tuning.
  - Evidence: `BenchmarkDataForwarderThroughput` in perf harness.
- [x] Relay/runtime liveness and readiness probes are available and documented.
  - Evidence: relay `/livez` + `/readyz`, `agent probe --type <liveness|readiness>`, and `infra/ops/readiness/probe-runbook.md`.

## Rollback Readiness

- [x] Rollback validation command exists and is repeatable.
  - Evidence: `scripts/validate-rollback.sh`.
- [x] Rollback candidate run executes security, reliability, and perf sanity checks.
  - Evidence: `infra/ops/readiness/rollback-validation.md` execution log.
- [x] Alert/runbook paths exist to trigger rollback decision.
  - Evidence: `infra/ops/observability/alerts-prometheus.yml` and `infra/ops/observability/runbook.md`.

## Incident Response

- [x] On-call runbook includes triage and rollback triggers.
- [x] Dashboard and alerts cover latency, errors, churn, and denies.
- [x] Evidence capture expectations documented for post-incident review.

## Risk Sign-off

- Date: `2026-02-27`
- Track: `perf-ops`
- Decision: proceed to staged canary rollout with rollback automation armed.
