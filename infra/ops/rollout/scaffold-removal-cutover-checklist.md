# Scaffold Removal Cutover Checklist (M8/Step87)

Use this checklist before and during production cutover to ensure scaffold/demo paths remain out of runtime-critical execution.

## Pre-cutover checks

- [ ] `qa-release`: run `bash scripts/cross-component-e2e.sh` and archive output.
- [ ] `qa-release`: run `bash scripts/security-regression-suite.sh` and archive output.
- [ ] `perf-ops`: run `PERF_BENCH_COUNT=3 PERF_BENCHTIME=20x bash scripts/perf-harness.sh` and attach artifact.
- [ ] `release-owner`: run `bash scripts/validate-rollback.sh` and confirm rollback script remains green.

## Runtime path checks (no scaffold fallback)

- [ ] `agent-cli-runtime`: verify `apps/agent-cli/cmd/root.go` only wires providers via `backendruntime.LoadConfig` and mode-gated live/mock providers.
- [ ] `agent-cli-runtime`: verify `apps/agent-cli/internal/runtime/client.go` remains fail-closed on control-plane outage (`TestClientRuntimeFailsWhenControlPlaneUnavailable`).
- [ ] `relay-data-plane`: verify `apps/relay/internal/relay/service.go` readiness reflects backend dependency failures (`/readyz` returns non-OK on outage).
- [ ] `web-surfaces`: verify no runtime imports of removed demo store helpers (`apps/web/src/lib/runtime-paths.test.ts`).

## CI gate checks

- [ ] `qa-release`: confirm `.github/workflows/ci.yml` `live-integration` job is present and env-gated.
- [ ] `qa-release`: confirm `.github/workflows/ci.yml` `security-regression` job is green.
- [ ] `qa-release`: confirm CLI output compatibility gate (`TestStatusDiagnosticsGoldenOutputs` + required-path tests) is green.

## Rollback checkpoints

- [ ] Stage boundary reached with no rollback trigger from `infra/ops/rollout/canary-rollout-plan.md`.
- [ ] `bash scripts/validate-rollback.sh` ready-to-run with same release artifact and environment.
- [ ] Auth rollback preflight available: `AUTH_ROLLBACK_ENABLED=1 bash scripts/auth-provider-rollback-check.sh`.

## Cutover execution and ownership

- Incident commander: SRE on-call.
- Deploy operator: runtime/relay release owner.
- Observer: perf-ops owner.
- Comms owner: release manager.

Execution flow references:

- `infra/ops/rollout/canary-rollout-plan.md`
- `infra/ops/rollout/canary-runbook.md`
- `infra/ops/readiness/rollback-validation.md`
