# Canary Execution Runbook

Use with `infra/ops/rollout/canary-rollout-plan.md`.

## Pre-stage command pack

Run these before Stage 0 and attach outputs in the release channel:

1. `bash scripts/cross-component-e2e.sh`
2. `bash scripts/security-regression-suite.sh`
3. `PERF_BENCH_COUNT=3 PERF_BENCHTIME=20x bash scripts/perf-harness.sh`
4. `bash scripts/validate-rollback.sh`

## Roles

- Incident commander: on-call SRE.
- Deploy operator: runtime/relay release owner.
- Observer: perf-ops owner watching dashboards and alerts.

## Stage execution checklist

1. Announce stage start in release channel with stage number and expected duration.
2. Record deployment ID, commit hash, and stage scope.
3. Start stage timer and pin dashboard to stage window.
4. Verify all success criteria every 10 minutes.
5. At end of window:
   - If all healthy, announce promotion and continue.
   - If any failure trigger fires, execute rollback procedure.

## Rollback procedure

1. Halt promotion and freeze canary percentage increases.
2. Redeploy last known good stable build.
3. Confirm alert recovery (latency/error/churn/deny).
4. Run `bash scripts/validate-rollback.sh`.
5. Publish incident note with trigger metric, timeline, and recovery status.

## Required evidence per stage

- Dashboard snapshots for latency, error ratio, reconnect churn, and deny rates.
- Alert history export for stage window.
- Decision log (`promote`, `hold`, or `rollback`) with timestamps.
- Reference to latest cross-component/perf/security artifacts used for the release.

## Communication template

`[canary] stage=<n> scope=<traffic%/tenant set> status=<start|promote|rollback> reason=<metric or all-green> commit=<sha>`
