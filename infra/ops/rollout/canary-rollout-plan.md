# Staged Rollout Plan (M8/Step88)

Release type: scaffold/demo productionization rollout across control-backend wiring, CLI runtime, relay pathing, and web operator surfaces.

## Preconditions

- `bash scripts/cross-component-e2e.sh` passes (or reports only documented safe skips).
- `bash scripts/security-regression-suite.sh` passes.
- `PERF_BENCH_COUNT=3 PERF_BENCHTIME=20x bash scripts/perf-harness.sh` produces a baseline artifact.
- `bash scripts/validate-rollback.sh` passes.
- `live-integration` CI lane is available and env-gated (`.github/workflows/ci.yml`).

## Baseline metrics (pre-rollout)

- Source: `.tmp/perf-harness/perf-harness-20260301T171503Z.txt`
- First-connect p95: `~305ms`
- Warm-idle reuse p95: `<=0.003ms`
- Relay throughput p95: `~15,123 MiB/s`
- Security gate status: `PASS` (`infra/ops/readiness/security-regression-evidence.md`)

## Stage sequence

1. **Stage 0 - Preflight (`0% traffic`, 15 min)**
   - Deploy release artifacts with traffic pinned to stable.
   - Validate probes and dashboard ingest.

2. **Stage 1 - Internal tenants (`5% traffic`, 30 min)**
   - Scope: internal staff/test tenants only.
   - Hold if any failure trigger appears.

3. **Stage 2 - Early adopters (`20% traffic`, 60 min)**
   - Scope: opted-in low-risk tenants.
   - Require full clean window before promotion.

4. **Stage 3 - Broad canary (`50% traffic`, 120 min)**
   - Include mixed tenant sizes and regions.
   - Require two consecutive healthy 30-minute windows.

5. **Stage 4 - General availability (`100% traffic`)**
   - Keep elevated watch for 24 hours.
   - Capture final evidence bundle for release sign-off.

## Promotion criteria (all stages)

- First-connect latency p95 `< 1.8s`.
- Warm-idle reuse latency p95 `< 0.2s`.
- Stream error ratio `< 2%` sustained.
- Reconnect churn increase `< 30%` versus baseline.
- Auth/session failure and diagnostics export failures remain at expected baseline.

## Failure triggers

- First-connect p95 `>= 2.0s` for 10 minutes.
- Stream error ratio `>= 2%` for 10 minutes.
- Reconnect churn `>= 25/sec` for 15 minutes.
- Unexplained policy deny spike `>= 5/sec` for 15 minutes.
- Auth/session failure rate `>= 2/sec` for 10 minutes.
- Subscription lag p95 `>= 5s` for 10 minutes.
- Diagnostics export failure rate `> 0` for 10 minutes.
- Any customer-visible `P1` incident attributed to this rollout.

## Rollback criteria

- Any trigger blocks promotion immediately.
- Trigger at Stage 2+ forces rollback to last known good release.
- After rollback: run `bash scripts/validate-rollback.sh` and confirm alert recovery before retry.

## Execution references

- Stage execution details: `infra/ops/rollout/canary-runbook.md`
- Scaffold cutover checklist: `infra/ops/rollout/scaffold-removal-cutover-checklist.md`
- Readiness evidence map: `plans/26022801-scaffold-demo-productionization/m8-handoff.md`
