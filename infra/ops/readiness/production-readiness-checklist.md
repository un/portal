# Production Readiness Checklist (M8/Step90)

Status: `READY WITH STAGED ROLLOUT GUARDRAILS`

## CI and release gates

- [x] Live integration CI lane exists and is env-gated.
  - Evidence: `.github/workflows/ci.yml` `live-integration` job.
- [x] Security regression gate is automated in CI.
  - Evidence: `.github/workflows/ci.yml` `security-regression` job + `scripts/security-regression-suite.sh`.
- [x] CLI output stability gate is enforced.
  - Evidence: `apps/agent-cli/cmd/status_diagnostics_golden_test.go` and goldens under `apps/agent-cli/cmd/testdata/`.

## Validation evidence

- [x] Cross-component deterministic e2e flow executed.
  - Evidence: `infra/ops/readiness/cross-component-e2e-evidence.md`.
- [x] Performance regression baseline executed and stored.
  - Evidence: `infra/ops/readiness/performance-regression-baseline.md`.
- [x] Security regression suite executed and stored.
  - Evidence: `infra/ops/readiness/security-regression-evidence.md`.
- [x] Rollback validation path executed with perf sanity.
  - Evidence: `infra/ops/readiness/rollback-validation.md`.

## Rollout readiness

- [x] Scaffold-removal cutover checklist is defined with owners and rollback checkpoints.
  - Evidence: `infra/ops/rollout/scaffold-removal-cutover-checklist.md`.
- [x] Staged rollout plan defines explicit stage boundaries and promotion/rollback criteria.
  - Evidence: `infra/ops/rollout/canary-rollout-plan.md`.
- [x] Stage execution runbook references current command pack.
  - Evidence: `infra/ops/rollout/canary-runbook.md`.

## Operator readiness

- [x] Migration notes document command and behavior changes.
  - Evidence: `infra/ops/readiness/operator-migration-notes.md`.
- [x] Existing incident/runbook docs remain linked from migration and rollout docs.
  - Evidence: `infra/ops/readiness/auth-enroll-incident-playbook.md`, `infra/ops/readiness/auth-provider-rollback-plan.md`, `infra/ops/readiness/control-plane-chaos-runbook.md`.

## Final sign-off

- Date: `2026-03-01`
- Track: `qa-release`
- Decision: proceed with staged rollout under canary guardrails
- Full evidence map: `plans/26022801-scaffold-demo-productionization/m8-handoff.md`
