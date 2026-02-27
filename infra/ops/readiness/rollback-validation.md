# Rollback Validation (M8/S81)

## Validation command

`bash scripts/validate-rollback.sh`

## What it validates

1. Relay deny and policy-revocation behavior.
2. Runtime drain/reconnect stability paths.
3. Control-plane cross-tenant deny and token-revocation enforcement.
4. Post-rollback perf sanity via first-connect, warm-reuse, and throughput harness.

## Latest execution (local)

- Date: `2026-02-27`
- Result: `PASS`
- Perf artifact: `.tmp/perf-harness/perf-harness-20260227T062209Z.txt`

## Rollback decision trigger

Initiate rollback when either condition holds after deployment:

- First-connect latency p95 exceeds `2.0s` for 15 minutes.
- Stream error ratio remains above `2%` for 10 minutes.

After rollback, rerun `scripts/validate-rollback.sh` to confirm restored baseline.
